package main

import (
	"encoding/json"
	"fmt"
	"time"
)

func ddeBackground(monitor string) (string, error) {
	return readDDEBackground(monitor, runWallpaperBusctl)
}

func setDDEBackground(uri, monitor string) error {
	return changeDDEBackground(uri, monitor, runWallpaperBusctl)
}

func readDDEBackground(monitor string, run func(...string) ([]byte, error)) (string, error) {
	output, err := run("call", ddeAppearanceService, ddeAppearanceObject, ddeAppearanceService,
		"GetCurrentWorkspaceBackgroundForMonitor", "s", monitor)
	if err != nil {
		return "", fmt.Errorf("read Deepin wallpaper for %s: %w", monitor, err)
	}
	var reply struct {
		Type string   `json:"type"`
		Data []string `json:"data"`
	}
	if err := json.Unmarshal(output, &reply); err != nil {
		return "", fmt.Errorf("decode Deepin wallpaper for %s: %w", monitor, err)
	}
	if reply.Type != "s" || len(reply.Data) != 1 {
		return "", fmt.Errorf("unexpected Deepin wallpaper reply for %s", monitor)
	}
	return reply.Data[0], nil
}

func changeDDEBackground(uri, monitor string, run func(...string) ([]byte, error)) error {
	_, err := run("call", ddeAppearanceService, ddeAppearanceObject, ddeAppearanceService,
		"SetCurrentWorkspaceBackgroundForMonitor", "ss", uri, monitor)
	if err != nil {
		return fmt.Errorf("set Deepin wallpaper for %s: %w", monitor, err)
	}
	// DDE 异步更新壁纸，读取到新路径后才确认设置成功。
	deadline := time.Now().Add(3 * time.Second)
	for {
		current, err := readDDEBackground(monitor, run)
		if err != nil {
			return err
		}
		if sameBackground(current, uri) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Deepin did not confirm the wallpaper change for %s", monitor)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
