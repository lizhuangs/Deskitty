package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/vivaui/viva/app"
	"golang.org/x/sys/windows"
)

const desktopWindowClass = "Deskitty.Desktop"

func runningWindowIcon(id string) app.WindowIcon {
	icon := logoArt(id).window
	if exe, err := os.Executable(); err == nil {
		path := filepath.Join(filepath.Dir(exe), "Deskitty-desktop.ico")
		if _, err := os.Stat(path); err == nil {
			icon.ResourcePath = path
		}
	}
	return icon
}

func syncDesktopLogo(id string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(exe), "Deskitty-desktop.ico")
	data, err := brandFiles.ReadFile("brandicons/" + id + ".ico")
	if err != nil {
		return err
	}
	changed, err := updateDesktopIconFile(path, data)
	if !changed || err != nil {
		return err
	}

	notify := shell32.NewProc("SHChangeNotify")
	// 刷新图标缓存，并通知桌面和开始菜单重新读取现有快捷方式。
	iconPath, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	var info struct {
		icon       uintptr
		index      int32
		attributes uint32
		name       [260]uint16
		kind       [80]uint16
	}
	if list, _, _ := shell32.NewProc("SHGetFileInfoW").Call(uintptr(unsafe.Pointer(iconPath)), 0,
		uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0x4000); list != 0 {
		shell32.NewProc("SHUpdateImageW").Call(uintptr(unsafe.Pointer(iconPath)), 0, 0, uintptr(info.index))
	}
	notify.Call(0x08000000, 0, 0, 0)
	for _, folder := range []*windows.KNOWNFOLDERID{windows.FOLDERID_PublicDesktop, windows.FOLDERID_Desktop, windows.FOLDERID_CommonPrograms, windows.FOLDERID_Programs} {
		base, err := windows.KnownFolderPath(folder, 0)
		if err != nil {
			continue
		}
		paths := []string{filepath.Join(base, "Deskitty.lnk")}
		if folder == windows.FOLDERID_CommonPrograms || folder == windows.FOLDERID_Programs {
			paths = append(paths, filepath.Join(base, "Deskitty", "Deskitty.lnk"))
		}
		for _, path := range paths {
			if _, err := os.Stat(path); err != nil {
				continue
			}
			link, err := windows.UTF16PtrFromString(path)
			if err == nil {
				notify.Call(0x00002000, 0x0005, uintptr(unsafe.Pointer(link)), 0)
			}
		}
	}
	return nil
}

func updateDesktopIconFile(path string, data []byte) (bool, error) {
	// 便携运行时没有安装器提供的共享图标文件。
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	file := os.NewFile(uintptr(handle), path)
	defer file.Close()
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return false, err
	}
	if info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.NumberOfLinks != 1 {
		return false, errors.New(tr("安装图标文件不是独立的普通文件"))
	}
	if info.FileSizeHigh == 0 && uint64(info.FileSizeLow) == uint64(len(data)) {
		current := make([]byte, len(data))
		if _, err := file.ReadAt(current, 0); err != nil {
			return false, err
		}
		if bytes.Equal(current, data) {
			return false, nil
		}
	}
	if _, err := file.WriteAt(data, 0); err != nil {
		return false, err
	}
	if err := file.Truncate(int64(len(data))); err != nil {
		return false, err
	}
	return true, file.Sync()
}
