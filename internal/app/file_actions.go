package app

import (
	"fmt"
	"os"
	"path/filepath"
)

// localFileActionPath 只接受普通文件，链接本身和链接目标都不会被删除。
func localFileActionPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(absolute)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf(tr("只能删除普通文件: %s"), absolute)
	}
	return absolute, nil
}

// permanentlyDeleteLocalFile 由界面完成明确确认后调用，绝不递归删除。
func permanentlyDeleteLocalFile(path string) error {
	absolute, err := localFileActionPath(path)
	if err != nil {
		return err
	}
	return removeLocalFilePlatform(absolute)
}
