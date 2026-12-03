package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"os"
)

func resolutionLabel(width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	return fmt.Sprintf("%d×%d", width, height)
}

func mediaSizeLabel(size int64) string {
	return fmt.Sprintf("%.2f MB", float64(size)/1_000_000)
}

func localMediaResolution(path string, video bool) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	if !video {
		config, _, err := image.DecodeConfig(file)
		if err != nil {
			return ""
		}
		return resolutionLabel(config.Width, config.Height)
	}
	info, err := file.Stat()
	if err != nil {
		return ""
	}
	moov := findMP4Box(file, 0, info.Size(), "moov")
	for offset := moov.payload; offset < moov.end; {
		track := findMP4Box(file, offset, moov.end, "trak")
		if track.end == 0 {
			break
		}
		offset = track.end
		header := findMP4Box(file, track.payload, track.end, "tkhd")
		var version [1]byte
		if header.end-header.payload < 84 {
			continue
		}
		if _, err := file.ReadAt(version[:], header.payload); err != nil {
			continue
		}
		var dimensionsOffset int64
		switch version[0] {
		case 0:
			dimensionsOffset = 76
		case 1:
			dimensionsOffset = 88
		default:
			continue
		}
		if header.end-header.payload < dimensionsOffset+8 {
			continue
		}
		var dimensions [8]byte
		if _, err := file.ReadAt(dimensions[:], header.payload+dimensionsOffset); err != nil {
			continue
		}
		width := int(binary.BigEndian.Uint32(dimensions[:4]) >> 16)
		height := int(binary.BigEndian.Uint32(dimensions[4:]) >> 16)
		if label := resolutionLabel(width, height); label != "" {
			return label
		}
	}
	return ""
}

type mp4Box struct {
	kind         string
	payload, end int64
}

func readMP4Box(r io.ReaderAt, offset, limit int64) (mp4Box, error) {
	var header [16]byte
	if limit-offset < 8 {
		return mp4Box{}, io.ErrUnexpectedEOF
	}
	if _, err := r.ReadAt(header[:8], offset); err != nil {
		return mp4Box{}, err
	}
	size, headerSize := uint64(binary.BigEndian.Uint32(header[:4])), uint64(8)
	switch size {
	case 0:
		size = uint64(limit - offset)
	case 1:
		if limit-offset < 16 {
			return mp4Box{}, io.ErrUnexpectedEOF
		}
		if _, err := r.ReadAt(header[8:], offset+8); err != nil {
			return mp4Box{}, err
		}
		size, headerSize = binary.BigEndian.Uint64(header[8:]), 16
	}
	if size < headerSize || size > uint64(limit-offset) {
		return mp4Box{}, fmt.Errorf("invalid MP4 box")
	}
	return mp4Box{string(header[4:8]), offset + int64(headerSize), offset + int64(size)}, nil
}

func findMP4Box(r io.ReaderAt, offset, limit int64, kind string) mp4Box {
	for offset < limit {
		box, err := readMP4Box(r, offset, limit)
		if err != nil {
			break
		}
		if box.kind == kind {
			return box
		}
		offset = box.end
	}
	return mp4Box{}
}
