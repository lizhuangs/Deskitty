//go:build !windows && !darwin

package app

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

func trashLocalFile(path string) error {
	absolute, err := localFileActionPath(path)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "gio", "trash", "--", absolute).CombinedOutput()
	if err != nil {
		return fmt.Errorf(tr("移入回收站失败（文件不会自动永久删除）: %w %s"), err, strings.TrimSpace(string(output)))
	}
	return nil
}

func removeLocalFilePlatform(path string) error {
	// unlink 不会像 os.Remove 那样在遇到目录时尝试 rmdir。
	return syscall.Unlink(path)
}
