package main

import (
	"context"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/vivaui/viva/gfx"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type picture struct {
	path     string
	name     string
	size     int64
	modified int64
	isVideo  bool
}

func scanMedia(ctx context.Context, root string) ([]picture, error) {
	var pictures []picture
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
		if path == root && !entry.IsDir() {
			return errors.New("selected path is not a directory")
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		extension := strings.ToLower(filepath.Ext(path))
		switch extension {
		case ".jpg", ".jpeg", ".png", ".webp", ".mp4":
			info, err := entry.Info()
			if err != nil {
				return err
			}
			pictures = append(pictures, picture{path: path, name: entry.Name(), size: info.Size(), modified: info.ModTime().UnixNano(), isVideo: extension == ".mp4"})
		}
		return nil
	})
	slices.SortFunc(pictures, func(a, b picture) int {
		if a.size == b.size {
			return strings.Compare(a.path, b.path)
		}
		if a.size > b.size {
			return -1
		}
		return 1
	})
	return pictures, err
}

func decodeImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, err
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return nil, errors.New("image dimensions exceed the supported limit")
	}
	if _, err := file.Seek(0, 0); err != nil {
		return nil, err
	}
	decoded, _, err := image.Decode(file)
	return decoded, err
}

var bitmapID atomic.Uint64

func loadBitmap(path string, limit int) (gfx.Bitmap, error) {
	if limit < 1 {
		return gfx.Bitmap{}, errors.New("invalid bitmap size limit")
	}
	source, err := decodeImage(path)
	if err != nil {
		return gfx.Bitmap{}, err
	}
	return bitmapFromImage(source, limit), nil
}

func bitmapFromImage(source image.Image, limit int) gfx.Bitmap {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	largest := max(width, height)
	if largest > limit {
		width = max(1, width*limit/largest)
		height = max(1, height*limit/largest)
	}
	output := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.ApproxBiLinear.Scale(output, output.Bounds(), source, bounds, draw.Src, nil)
	// Viva 位图使用预乘 BGRA，image.RGBA 已预乘，只需交换红蓝通道。
	for i := 0; i < len(output.Pix); i += 4 {
		output.Pix[i], output.Pix[i+2] = output.Pix[i+2], output.Pix[i]
	}
	return gfx.Bitmap{Pix: output.Pix, Width: width, Height: height, Stride: output.Stride, ID: bitmapID.Add(1)}
}
