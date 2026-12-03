package main

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"sync"
)

type desktopBackgroundLease struct {
	Monitor             string
	Workspace           int
	Original, URI, Path string
	guard               *backgroundGuard
	opacity             desktopOpacityState
	refs                int
}

type desktopBackgroundKey struct {
	monitor   string
	workspace int
}

var desktopBackgrounds = struct {
	sync.Mutex
	leases map[desktopBackgroundKey]*desktopBackgroundLease
}{leases: make(map[desktopBackgroundKey]*desktopBackgroundLease)}

func acquireDesktopBackground(monitor string, workspace int, rect desktopRect, x *wallpaperX11, host uint32) (*desktopBackgroundLease, error) {
	desktopBackgrounds.Lock()
	defer desktopBackgrounds.Unlock()
	key := desktopBackgroundKey{monitor, workspace}
	if err := reapDesktopBackgrounds(); err != nil {
		return nil, err
	}
	for other := range desktopBackgrounds.leases {
		if other != key {
			return nil, fmt.Errorf("stop the existing dynamic wallpaper before changing workspace or monitor")
		}
	}
	current, err := readWorkspaceBackground(monitor, workspace)
	if err != nil {
		return nil, err
	}
	if lease := desktopBackgrounds.leases[key]; lease != nil {
		if !sameBackground(current, lease.URI) {
			return nil, fmt.Errorf("Deepin wallpaper changed while loading video")
		}
		lease.refs++
		return lease, nil
	}
	pngPath, err := makeTransparentWallpaper(rect)
	if err != nil {
		return nil, err
	}
	uri := (&url.URL{Scheme: "file", Path: pngPath}).String()
	opacity, err := x.desktopOpacityState(host)
	if err != nil {
		os.Remove(pngPath)
		return nil, err
	}
	guard, err := startBackgroundGuard(monitor, workspace, current, uri, opacity)
	if err != nil {
		os.Remove(pngPath)
		return nil, err
	}
	lease := &desktopBackgroundLease{Monitor: monitor, Workspace: workspace, Original: current, URI: uri, Path: pngPath, guard: guard, opacity: opacity, refs: 1}
	if err = x.applyDesktopOpacity(opacity); err == nil {
		err = setWorkspaceBackground(uri, monitor, workspace)
	}
	if err != nil {
		if restoreErr := lease.restore(); restoreErr != nil {
			lease.refs = 0
			desktopBackgrounds.leases[key] = lease
			log.Printf("Restore Deepin wallpaper after failed setup: %v", restoreErr)
		}
		return nil, err
	}
	desktopBackgrounds.leases[key] = lease
	return lease, nil
}

func (lease *desktopBackgroundLease) release() error {
	desktopBackgrounds.Lock()
	defer desktopBackgrounds.Unlock()
	lease.refs--
	if lease.refs != 0 {
		return nil
	}
	if err := lease.restore(); err != nil {
		return err
	}
	delete(desktopBackgrounds.leases, desktopBackgroundKey{lease.Monitor, lease.Workspace})
	return nil
}

func (lease *desktopBackgroundLease) restore() error {
	current, err := readWorkspaceBackground(lease.Monitor, lease.Workspace)
	if err == nil && sameBackground(current, lease.URI) {
		err = setWorkspaceBackground(lease.Original, lease.Monitor, lease.Workspace)
	}
	err = errors.Join(err, restoreDesktopOpacity(lease.opacity))
	if err != nil {
		lease.guard.stop(false)
		return err
	}
	lease.guard.stop(true)
	_ = os.Remove(lease.Path)
	return nil
}
