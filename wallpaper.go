package main

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
)

func importWallpaper(path, dir string, apply func(string) error) error {
	source, err := os.Open(path)
	if err != nil {
		return err
	}
	defer source.Close()
	config, format, err := image.DecodeConfig(source)
	if err != nil {
		return err
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return fmt.Errorf("image dimensions exceed the supported limit")
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return err
	}
	extension := ".png"
	if format == "jpeg" {
		extension = ".jpg"
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "wallpaper-*"+extension)
	if err != nil {
		return err
	}
	retained := false
	defer func() {
		file.Close()
		if !retained {
			os.Remove(file.Name())
		}
	}()
	if format == "png" || format == "jpeg" {
		// 系统原生支持的格式直接复制，避免全尺寸解码和 PNG 压缩。
		_, err = io.Copy(file, source)
	} else {
		var decoded image.Image
		decoded, _, err = image.Decode(source)
		if err == nil {
			err = png.Encode(file, decoded)
		}
	}
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := apply(file.Name()); err != nil {
		return err
	}
	retained = true
	return nil
}
