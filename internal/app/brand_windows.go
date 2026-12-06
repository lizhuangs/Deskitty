package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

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
	// 重新载入缓存的图标，再刷新安装向导创建的公共桌面快捷方式。
	notify.Call(0x08000000, 0, 0, 0)
	if desktop, err := windows.KnownFolderPath(windows.FOLDERID_PublicDesktop, 0); err == nil {
		link, err := windows.UTF16PtrFromString(filepath.Join(desktop, "Deskitty.lnk"))
		if err == nil {
			notify.Call(0x00002000, 0x0005, uintptr(unsafe.Pointer(link)), 0)
		}
	}
	return nil
}

func updateDesktopIconFile(path string, data []byte) (bool, error) {
	// 只有选装桌面快捷方式时安装器才创建这个文件。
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
		return false, errors.New("安装图标文件不是独立的普通文件")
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
