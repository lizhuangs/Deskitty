package main

import (
	"fmt"
	"os"
)

// 调用方持有租约锁；守护完成之前不允许新会话接管同一桌面的透明度。
func reapDesktopBackgrounds() error {
	for key, lease := range desktopBackgrounds.leases {
		if lease.refs != 0 {
			continue
		}
		select {
		case <-lease.guard.done:
			if lease.guard.err != nil {
				if err := lease.restore(); err != nil {
					return fmt.Errorf("restore previous desktop background before retrying: %w", err)
				}
			}
			_ = os.Remove(lease.Path)
			delete(desktopBackgrounds.leases, key)
		default:
			return fmt.Errorf("previous desktop background is still being restored; retry shortly")
		}
	}
	return nil
}
