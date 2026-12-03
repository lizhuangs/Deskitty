package main

import (
	"errors"
	"image"
	"image/png"
	"os"
)

func makeTransparentWallpaper(rect desktopRect) (string, error) {
	if int64(rect.width)*int64(rect.height) > 32_000_000 {
		return "", errors.New("monitor geometry exceeds the supported wallpaper size")
	}
	f, err := os.CreateTemp("", "deskitty-transparent-*.png")
	if err != nil {
		return "", err
	}
	transparent := image.NewNRGBA(image.Rect(0, 0, rect.width, rect.height))
	if err := errors.Join(png.Encode(f, transparent), f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
