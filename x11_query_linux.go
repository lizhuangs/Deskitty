package main

import (
	"slices"
	"unsafe"
)

func (x *wallpaperX11) atom(name string) uint32 {
	return x.internAtom(name, true)
}

func (x *wallpaperX11) internAtom(name string, onlyExisting bool) uint32 {
	flag := uint8(0)
	if onlyExisting {
		flag = 1
	}
	reply := x.atomReply(x.conn, x.intern(x.conn, flag, uint16(len(name)), name), nil)
	if reply == nil {
		return 0
	}
	defer x.free(reply)
	return *(*uint32)(unsafe.Add(reply, 8))
}

func (x *wallpaperX11) composited() bool {
	if x.compositor == 0 {
		return false
	}
	reply := x.selectionReply(x.conn, x.selection(x.conn, x.compositor), nil)
	if reply == nil {
		return false
	}
	defer x.free(reply)
	return *(*uint32)(unsafe.Add(reply, 8)) != 0
}

func (x *wallpaperX11) property(window, property uint32) (uint8, []byte) {
	if property == 0 {
		return 0, nil
	}
	reply := x.propertyReply(x.conn, x.getProperty(x.conn, 0, window, property, 0, 0, 4096), nil)
	if reply == nil {
		return 0, nil
	}
	defer x.free(reply)
	format := *(*uint8)(unsafe.Add(reply, 1))
	length := *(*uint32)(unsafe.Add(reply, 16)) * uint32(format/8)
	return format, slices.Clone(unsafe.Slice((*byte)(unsafe.Add(reply, 32)), length))
}

func (x *wallpaperX11) windowList(window, property uint32) []uint32 {
	format, value := x.property(window, property)
	if format != 32 || len(value) == 0 {
		return nil
	}
	return unsafe.Slice((*uint32)(unsafe.Pointer(&value[0])), len(value)/4)
}

func (x *wallpaperX11) tree(window uint32) (uint32, []uint32) {
	reply := x.treeReply(x.conn, x.queryTree(x.conn, window), nil)
	if reply == nil {
		return 0, nil
	}
	defer x.free(reply)
	parent := *(*uint32)(unsafe.Add(reply, 12))
	count := *(*uint16)(unsafe.Add(reply, 16))
	return parent, slices.Clone(unsafe.Slice((*uint32)(unsafe.Add(reply, 32)), count))
}

func (x *wallpaperX11) windowFlags(window uint32) (visible, override bool) {
	reply := x.attributesReply(x.conn, x.attributes(x.conn, window), nil)
	if reply == nil {
		return false, false
	}
	defer x.free(reply)
	return *(*byte)(unsafe.Add(reply, 26)) == 2, *(*byte)(unsafe.Add(reply, 27)) == 1
}

func (x *wallpaperX11) desktopHost() (window, frame uint32) {
	desktopType := x.atom("_NET_WM_WINDOW_TYPE_DESKTOP")
	typeProperty := x.atom("_NET_WM_WINDOW_TYPE")
	for _, id := range x.windowList(x.root, x.atom("_NET_CLIENT_LIST_STACKING")) {
		if !slices.Contains(x.windowList(id, typeProperty), desktopType) {
			continue
		}
		if !x.isDDEDesktop(id) {
			continue
		}
		if visible, _ := x.windowFlags(id); !visible {
			continue
		}
		frame = id
		for i := 0; i < 16; i++ {
			parent, _ := x.tree(frame)
			if parent == x.root {
				return id, frame
			}
			if parent == 0 {
				break
			}
			frame = parent
		}
	}
	return 0, 0
}

func (x *wallpaperX11) currentWorkspace() int {
	ws := x.windowList(x.root, x.atom("_NET_CURRENT_DESKTOP"))
	if len(ws) != 1 {
		return 0
	}
	return int(ws[0]) + 1
}
