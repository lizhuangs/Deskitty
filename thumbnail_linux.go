package main

import "github.com/vivaui/viva/gfx"

func videoThumbnail(path string, limit int) (gfx.Bitmap, error) {
	d, err := newFFmpegDecoder(path, limit)
	if err != nil {
		return gfx.Bitmap{}, err
	}
	defer d.Close()
	if err := d.Rewind(); err != nil {
		return gfx.Bitmap{}, err
	}
	frame, err := d.Next()
	if err != nil {
		return gfx.Bitmap{}, err
	}
	return gfx.Bitmap{Pix: frame.Pix, Width: frame.Width, Height: frame.Height,
		Stride: frame.Stride, ID: bitmapID.Add(1)}, nil
}
