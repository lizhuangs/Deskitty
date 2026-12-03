package main

import (
	"context"
	"encoding/binary"
	"fmt"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func mediaExtension(header []byte, video bool) (string, error) {
	if video && len(header) >= 12 && string(header[4:8]) == "ftyp" {
		return ".mp4", nil
	}
	if !video {
		if len(header) >= 8 && string(header[:8]) == "\x89PNG\r\n\x1a\n" {
			return ".png", nil
		}
		if len(header) >= 3 && string(header[:3]) == "\xff\xd8\xff" {
			return ".jpg", nil
		}
		if len(header) >= 12 && string(header[:4]) == "RIFF" && string(header[8:12]) == "WEBP" {
			return ".webp", nil
		}
	}
	return "", fmt.Errorf("unsupported media format")
}
func validateMediaFile(path string, video bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if !video {
		config, _, err := image.DecodeConfig(f)
		if err != nil {
			return err
		}
		if config.Width <= 0 || config.Height <= 0 || int64(config.Width) > 40_000_000/int64(config.Height) {
			return fmt.Errorf("image dimensions exceed supported limit")
		}
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		decoded, _, err := image.Decode(f)
		if err != nil {
			return err
		}
		if decoded.Bounds().Dx() <= 0 || decoded.Bounds().Dy() <= 0 {
			return fmt.Errorf("invalid image dimensions")
		}
		return nil
	}
	stat, err := f.Stat()
	if err != nil {
		return err
	}
	size := stat.Size()
	var offset int64
	var moov, mdat bool
	for offset < size {
		var h [16]byte
		if _, err = io.ReadFull(f, h[:8]); err != nil {
			return err
		}
		n := int64(binary.BigEndian.Uint32(h[:4]))
		header := int64(8)
		if n == 1 {
			if _, err = io.ReadFull(f, h[8:]); err != nil {
				return err
			}
			n = int64(binary.BigEndian.Uint64(h[8:]))
			header = 16
		}
		if n == 0 {
			n = size - offset
		}
		if n < header || n > size-offset {
			return fmt.Errorf("invalid MP4 box")
		}
		switch string(h[4:8]) {
		case "moov":
			moov = n > header
		case "mdat":
			mdat = n > header
		}
		offset += n
		if _, err = f.Seek(offset, io.SeekStart); err != nil {
			return err
		}
	}
	if !moov || !mdat {
		return fmt.Errorf("incomplete MP4 media")
	}
	return nil
}

type downloadProgressWriter struct {
	w        io.Writer
	n, total int64
	callback func(int64, int64)
}

func (w *downloadProgressWriter) Write(p []byte) (int, error) {
	n, err := w.w.Write(p)
	w.n += int64(n)
	if w.callback != nil {
		w.callback(w.n, w.total)
	}
	return n, err
}
func downloadMedia(ctx context.Context, client *http.Client, url, folder, name string, video bool, progress func(int64, int64)) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	transport := *client
	transport.Timeout = 10 * time.Minute
	resp, err := transport.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("media HTTP %d", resp.StatusCode)
	}
	if err = os.MkdirAll(folder, 0755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(folder, ".download-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	writer := &downloadProgressWriter{w: tmp, total: resp.ContentLength, callback: progress}
	if _, err = io.Copy(writer, resp.Body); err != nil {
		return "", err
	}
	if resp.ContentLength >= 0 && writer.n != resp.ContentLength {
		return "", fmt.Errorf("incomplete media download")
	}
	if err = tmp.Sync(); err != nil {
		return "", err
	}
	if err = tmp.Close(); err != nil {
		return "", err
	}
	f, err := os.Open(tmp.Name())
	if err != nil {
		return "", err
	}
	header := make([]byte, 32)
	n, _ := f.Read(header)
	f.Close()
	ext, err := mediaExtension(header[:n], video)
	if err != nil {
		return "", err
	}
	if err = validateMediaFile(tmp.Name(), video); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	target := filepath.Join(folder, name+ext)
	// 硬链接原子发布完整文件，目标存在时绝不覆盖。
	if err = os.Link(tmp.Name(), target); err != nil {
		if os.IsExist(err) && validateMediaFile(target, video) == nil {
			return target, nil
		}
		return "", err
	}
	return target, nil
}
