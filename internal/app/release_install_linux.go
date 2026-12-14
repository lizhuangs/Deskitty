package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	pkexecPath = "/usr/bin/pkexec"
	aptPath    = "/usr/bin/apt-get"
	debPath    = "/usr/bin/dpkg-deb"
)

func matchesInstaller(name, version string) bool {
	if runtime.GOARCH != "amd64" || name != "Deskitty-"+version+"-linux-amd64.deb" {
		return false
	}
	for _, name := range []string{pkexecPath, aptPath, debPath} {
		if _, err := exec.LookPath(name); err != nil {
			return false
		}
	}
	return true
}

func debInstallCommand(path string) (*exec.Cmd, error) {
	// 校验包内字段，避免把同名但内容不符的附件交给管理员安装。
	for field, want := range map[string]string{
		"Package": "deskitty", "Architecture": "amd64",
		"Version": strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "Deskitty-"), "-linux-amd64.deb"),
	} {
		data, err := exec.Command(debPath, "--field", path, field).Output()
		if err != nil || strings.TrimSpace(string(data)) != want {
			return nil, errors.New(tr("安装包信息与发布版本不符。"))
		}
	}
	return exec.Command(pkexecPath, aptPath, "--yes", "--no-remove", "install", path), nil
}

func startInstaller(path string) error {
	return installDeb(path, (*exec.Cmd).Run)
}

func installDeb(path string, run func(*exec.Cmd) error) error {
	// APT 返回前仍会读取文件。返回后只清理本次下载的包及空目录。
	defer func() {
		_ = os.Remove(path)
		_ = os.Remove(filepath.Dir(path))
	}()
	cmd, err := debInstallCommand(path)
	if err != nil {
		return err
	}
	// 等待系统授权和安装完成。取消授权时保留当前进程和重试入口。
	if err := run(cmd); err != nil {
		return errors.New(tr("未完成安装，请检查系统授权或手动下载。"))
	}
	return nil
}
