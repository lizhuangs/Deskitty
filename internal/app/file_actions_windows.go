package app

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var fileActionOle = windows.NewLazySystemDLL("ole32.dll")
var fileActionShell = windows.NewLazySystemDLL("shell32.dll")

type fileActionCOM struct{ table *[23]uintptr }

func (object *fileActionCOM) call(method int, args ...uintptr) error {
	params := append([]uintptr{uintptr(unsafe.Pointer(object))}, args...)
	result, _, _ := syscall.SyscallN(object.table[method], params...)
	if int32(result) < 0 {
		return fmt.Errorf("Windows Shell HRESULT 0x%08x", uint32(result))
	}
	return nil
}

func removeLocalFilePlatform(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.DeleteFile(name)
}

func trashLocalFile(path string) error {
	absolute, err := localFileActionPath(path)
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	result, _, _ := fileActionOle.NewProc("CoInitializeEx").Call(0, 2)
	if int32(result) < 0 {
		return fmt.Errorf(tr("初始化回收站接口失败: 0x%08x"), uint32(result))
	}
	defer fileActionOle.NewProc("CoUninitialize").Call()
	class, _ := windows.GUIDFromString("{3AD05575-8857-4850-9277-11B85BDB8E09}")
	iface, _ := windows.GUIDFromString("{947AAB5F-0A5C-4C13-B4D6-4BF7836FC9F8}")
	var operation *fileActionCOM
	result, _, _ = fileActionOle.NewProc("CoCreateInstance").Call(
		uintptr(unsafe.Pointer(&class)), 0, 1, uintptr(unsafe.Pointer(&iface)), uintptr(unsafe.Pointer(&operation)))
	if int32(result) < 0 {
		return fmt.Errorf(tr("创建回收站接口失败: 0x%08x"), uint32(result))
	}
	defer operation.call(2)
	// RECYCLEONDELETE + WANTNUKEWARNING 防止回收站不可用时静默永久删除。
	// EARLYFAILURE + NOERRORUI 让失败交由应用显示，NORECURSION 禁止递归。
	const flags = 0x00080000 | 0x4000 | 0x00100000 | 0x0400 | 0x1000 | 0x0004 | 0x0010
	if err := operation.call(5, flags); err != nil {
		return err
	}
	item, err := fileActionShellItem(absolute)
	if err != nil {
		return err
	}
	defer item.call(2)
	if err := operation.call(18, uintptr(unsafe.Pointer(item)), 0); err != nil {
		return err
	}
	if err := operation.call(21); err != nil {
		return fmt.Errorf(tr("移入回收站失败: %w"), err)
	}
	var aborted int32
	if err := operation.call(22, uintptr(unsafe.Pointer(&aborted))); err != nil {
		return err
	}
	if aborted != 0 {
		return errors.New(tr("移入回收站已取消或未完成"))
	}
	return nil
}

func fileActionShellItem(path string) (*fileActionCOM, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	iface, _ := windows.GUIDFromString("{43826D1E-E718-42EE-BC55-A1E261C37BFE}")
	var item *fileActionCOM
	result, _, _ := fileActionShell.NewProc("SHCreateItemFromParsingName").Call(
		uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iface)), uintptr(unsafe.Pointer(&item)))
	if int32(result) < 0 {
		return nil, fmt.Errorf(tr("定位回收站文件失败: 0x%08x"), uint32(result))
	}
	return item, nil
}
