package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

func newFFmpegDecoder(path string, limit int) (*ffmpegDecoder, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || limit < 1 {
		return nil, errors.New("invalid video file or size")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height:stream_side_data=rotation:format=duration", "-of", "json", abs).Output()
	if err != nil {
		return nil, fmt.Errorf("inspect video (ffprobe): %w", err)
	}
	var probe struct {
		Streams []struct {
			Width, Height int
			SideData      []struct{ Rotation int } `json:"side_data_list"`
		}
		Format struct{ Duration string }
	}
	if err := json.Unmarshal(output, &probe); err != nil {
		return nil, err
	}
	if len(probe.Streams) == 0 {
		return nil, errors.New("no video stream")
	}
	w, h := probe.Streams[0].Width, probe.Streams[0].Height
	for _, side := range probe.Streams[0].SideData {
		if side.Rotation%180 != 0 {
			w, h = h, w
		}
	}
	seconds, err := strconv.ParseFloat(probe.Format.Duration, 64)
	if err != nil || seconds <= 0 || math.IsInf(seconds, 0) || math.IsNaN(seconds) || seconds > 86400 {
		return nil, errors.New("unsupported video duration")
	}
	if w < 1 || h < 1 || w > 16384 || h > 16384 {
		return nil, errors.New("unsupported video dimensions")
	}
	if largest := max(w, h); largest > limit {
		w, h = max(1, w*limit/largest), max(1, h*limit/largest)
	}
	return &ffmpegDecoder{path: abs, width: w, height: h, duration: time.Duration(seconds * float64(time.Second))}, nil
}

func ffmpegFrameArgs(path string, at time.Duration, width, height int) []string {
	return []string{"-nostdin", "-xerror", "-v", "error", "-threads", "2", "-ss", fmt.Sprintf("%.6f", at.Seconds()),
		"-i", path, "-map", "0:v:0", "-an", "-sn", "-dn", "-vf", fmt.Sprintf("fps=30,scale=%d:%d", width, height),
		"-filter_threads", "1", "-pix_fmt", "bgra", "-f", "rawvideo", "pipe:1"}
}
