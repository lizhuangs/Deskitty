package main

import (
	"image/png"
	"os"
)

func importWallpaper(path, dir string, apply func(string) error) error {
	source, err := decodeImage(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "wallpaper-*.png")
	if err != nil {
		return err
	}
	if err := png.Encode(file, source); err != nil {
		file.Close()
		os.Remove(file.Name())
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(file.Name())
		return err
	}
	if err := apply(file.Name()); err != nil {
		os.Remove(file.Name())
		return err
	}
	return nil
}
