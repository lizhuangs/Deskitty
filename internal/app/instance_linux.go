package app

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

var applicationLock *os.File

// 锁由主进程和背景守护进程共同持有，恢复结束前不能启动第二个实例。
func initializePlatform() (func(), error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(base) {
		var err error
		base, err = os.UserCacheDir()
		if err != nil {
			return nil, err
		}
	}
	dir := filepath.Join(base, "deskitty")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(dir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("Deskitty is already running or restoring the desktop: %w", err)
	}
	applicationLock = file
	return func() {
		desktopWorkers.Wait()
		drainDecoders()
		file.Close()
		applicationLock = nil
	}, nil
}
