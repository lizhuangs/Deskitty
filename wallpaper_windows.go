package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32            = windows.NewLazySystemDLL("ole32.dll")
	coInitialize     = ole32.NewProc("CoInitializeEx")
	coUninitialize   = ole32.NewProc("CoUninitialize")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
	coTaskMemFree    = ole32.NewProc("CoTaskMemFree")
	wallpaperClass   = windows.GUID{Data1: 0xc2cf3110, Data2: 0x460e, Data3: 0x4fc1, Data4: [8]byte{0xb9, 0xd0, 0x8a, 0x1c, 0x0c, 0x9c, 0xc4, 0xbd}}
	wallpaperIID     = windows.GUID{Data1: 0xb92b56a9, Data2: 0x8b55, Data3: 0x4e14, Data4: [8]byte{0x9a, 0x89, 0x01, 0x99, 0xbb, 0xb6, 0xf9, 0x3b}}
)

type desktopWallpaper struct {
	vtable *struct {
		query, addRef, release                   uintptr
		setWallpaper, getWallpaper               uintptr
		getMonitorPath, getMonitorCount, getRect uintptr
	}
}

type monitorRect struct{ left, top, right, bottom int32 }

func checkHRESULT(operation string, result uintptr) error {
	if int32(result) < 0 {
		return fmt.Errorf("%s failed (HRESULT 0x%08X)", operation, uint32(result))
	}
	return nil
}

func setDesktopWallpaper(path string) error {
	value, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return withPrimaryWallpaperMonitor(func(desktop *desktopWallpaper, monitor *uint16) error {
		result, _, _ := syscall.SyscallN(desktop.vtable.setWallpaper, uintptr(unsafe.Pointer(desktop)),
			uintptr(unsafe.Pointer(monitor)), uintptr(unsafe.Pointer(value)))
		return checkHRESULT("SetWallpaper", result)
	})
}

func withPrimaryWallpaperMonitor(action func(*desktopWallpaper, *uint16) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	result, _, _ := coInitialize.Call(0, 2)
	if err := checkHRESULT("CoInitializeEx", result); err != nil {
		return err
	}
	defer coUninitialize.Call()

	var desktop *desktopWallpaper
	result, _, _ = coCreateInstance.Call(uintptr(unsafe.Pointer(&wallpaperClass)), 0, 23,
		uintptr(unsafe.Pointer(&wallpaperIID)), uintptr(unsafe.Pointer(&desktop)))
	if err := checkHRESULT("CoCreateInstance", result); err != nil {
		return err
	}
	defer syscall.SyscallN(desktop.vtable.release, uintptr(unsafe.Pointer(desktop)))
	var count uint32
	result, _, _ = syscall.SyscallN(desktop.vtable.getMonitorCount, uintptr(unsafe.Pointer(desktop)), uintptr(unsafe.Pointer(&count)))
	if err := checkHRESULT("GetMonitorDevicePathCount", result); err != nil {
		return err
	}
	for index := uint32(0); index < count; index++ {
		var monitor *uint16
		result, _, _ = syscall.SyscallN(desktop.vtable.getMonitorPath, uintptr(unsafe.Pointer(desktop)), uintptr(index), uintptr(unsafe.Pointer(&monitor)))
		if err := checkHRESULT("GetMonitorDevicePathAt", result); err != nil {
			return err
		}
		defer coTaskMemFree.Call(uintptr(unsafe.Pointer(monitor)))
		var bounds monitorRect
		result, _, _ = syscall.SyscallN(desktop.vtable.getRect, uintptr(unsafe.Pointer(desktop)), uintptr(unsafe.Pointer(monitor)), uintptr(unsafe.Pointer(&bounds)))
		if err := checkHRESULT("GetMonitorRECT", result); err != nil {
			return err
		}
		// Windows 主显示器的桌面坐标原点是 (0, 0)。
		if bounds.left == 0 && bounds.top == 0 && bounds.right > 0 && bounds.bottom > 0 {
			return action(desktop, monitor)
		}
	}
	return fmt.Errorf("primary monitor was not found")
}

func applyStaticWallpaper(path string) error {
	base, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	return importWallpaper(path, filepath.Join(base, "Deskitty", "wallpapers"), setDesktopWallpaper)
}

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
