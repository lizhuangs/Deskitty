package main

import (
	"encoding/json"
	"fmt"
	"slices"
)

type desktopRect struct {
	x, y, width, height int
}

func readDesktopRect(run func(...string) ([]byte, error)) (desktopRect, error) {
	output, err := run("get-property", ddeDisplayService, ddeDisplayObject, ddeDisplayService, "PrimaryRect")
	if err != nil {
		return desktopRect{}, fmt.Errorf("read Deepin primary monitor geometry: %w", err)
	}
	var property struct {
		Type string `json:"type"`
		Data []int  `json:"data"`
	}
	if err := json.Unmarshal(output, &property); err != nil {
		return desktopRect{}, fmt.Errorf("decode Deepin primary monitor geometry: %w", err)
	}
	if property.Type != "(nnqq)" || len(property.Data) != 4 || property.Data[2] <= 0 || property.Data[3] <= 0 {
		return desktopRect{}, fmt.Errorf("Deepin did not report a valid primary monitor geometry")
	}
	return desktopRect{property.Data[0], property.Data[1], property.Data[2], property.Data[3]}, nil
}

func (x *wallpaperX11) findPlaybackWindow(title string) uint32 {
	name := x.atom("_NET_WM_NAME")
	_, children := x.tree(x.root)
	for _, id := range children {
		_, value := x.property(id, name)
		if string(value) != title {
			continue
		}
		if visible, override := x.windowFlags(id); visible && override {
			return id
		}
	}
	return 0
}

func windowBelow(children []uint32, window, sibling uint32) bool {
	index := slices.Index(children, window)
	return index >= 0 && index < slices.Index(children, sibling)
}
