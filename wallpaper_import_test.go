package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestImportPreservesNativeImage(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			picture.SetRGBA(x, y, color.RGBA{uint8(x * 3), uint8(y * 3), 80, 255})
		}
	}
	for _, format := range []string{"png", "jpg"} {
		t.Run(format, func(t *testing.T) {
			var original bytes.Buffer
			var err error
			if format == "png" {
				encoder := png.Encoder{CompressionLevel: png.BestSpeed}
				err = encoder.Encode(&original, picture)
			} else {
				err = jpeg.Encode(&original, picture, &jpeg.Options{Quality: 90})
			}
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			// 扩展名不可信：按文件内容识别原图格式。
			source := filepath.Join(root, "source.webp")
			if err := os.WriteFile(source, original.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			err = importWallpaper(source, filepath.Join(root, "imported"), func(path string) error {
				copied, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				if !bytes.Equal(copied, original.Bytes()) {
					t.Error("native image was re-encoded")
				}
				if filepath.Ext(path) != "."+format {
					t.Errorf("unexpected extension: %s", path)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
