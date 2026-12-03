package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func readWorkspaceBackground(monitor string, workspace int) (string, error) {
	output, err := runWallpaperBusctl("call", ddeAppearanceService, ddeAppearanceObject, ddeAppearanceService,
		"GetWorkspaceBackgroundForMonitor", "is", strconv.Itoa(workspace), monitor)
	if err != nil {
		return "", fmt.Errorf("read Deepin wallpaper for workspace %d on %s: %w", workspace, monitor, err)
	}
	var reply struct {
		Type string   `json:"type"`
		Data []string `json:"data"`
	}
	if err := json.Unmarshal(output, &reply); err != nil {
		return "", fmt.Errorf("decode Deepin workspace wallpaper: %w", err)
	}
	if reply.Type != "s" || len(reply.Data) != 1 || reply.Data[0] == "" {
		return "", fmt.Errorf("unexpected Deepin workspace wallpaper response")
	}
	return reply.Data[0], nil
}

func setWorkspaceBackground(uri, monitor string, workspace int) error {
	_, err := runWallpaperBusctl("call", ddeAppearanceService, ddeAppearanceObject, ddeAppearanceService,
		"SetWorkspaceBackgroundForMonitor", "iss", strconv.Itoa(workspace), monitor, uri)
	if err != nil {
		return fmt.Errorf("set Deepin wallpaper for workspace %d on %s: %w", workspace, monitor, err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		current, err := readWorkspaceBackground(monitor, workspace)
		if err != nil {
			return err
		}
		if sameBackground(current, uri) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Deepin did not confirm the wallpaper change for workspace %d on %s", workspace, monitor)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func sameBackground(a, b string) bool {
	path := func(raw string) string {
		if !strings.HasPrefix(raw, "file://") {
			return raw
		}
		if u, err := url.Parse(raw); err == nil && u.Host == "" {
			return "/" + strings.TrimLeft(u.Path, "/")
		}
		return raw
	}
	return path(a) == path(b)
}
