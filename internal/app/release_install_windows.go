package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

// 等待原进程句柄，确保窗口、托盘、播放器和可执行文件都已释放后才请求安装授权。
const installAfterExit = `
$ErrorActionPreference = 'Stop'
try {
    $wait = [Threading.ManualResetEvent]::new($false)
    $wait.SafeWaitHandle = [Microsoft.Win32.SafeHandles.SafeWaitHandle]::new([IntPtr]::new([long]$env:DESKITTY_EXIT_HANDLE), $true)
    try {
        if (!$wait.WaitOne(60000)) { throw $env:DESKITTY_EXIT_TIMEOUT }
    } finally { $wait.Dispose() }
    $options = '/DIR="' + $env:DESKITTY_INSTALL_DIR + '" /SILENT /NORESTART'
    Start-Process -FilePath $env:DESKITTY_INSTALLER -ArgumentList $options -ErrorAction Stop
} catch {
    Add-Type -AssemblyName System.Windows.Forms
    [void][Windows.Forms.MessageBox]::Show($_.Exception.Message, $env:DESKITTY_UPDATE_FAILED)
    exit 1
}
`

func startInstaller(path string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE, true, uint32(os.Getpid()))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(parent)
	cmd := installerWaitCommand(system, parent, path, filepath.Dir(exe))
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func installerWaitCommand(system string, parent windows.Handle, path, dir string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", installAfterExit)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, AdditionalInheritedHandles: []syscall.Handle{syscall.Handle(parent)}}
	cmd.Env = append(os.Environ(), fmt.Sprintf("DESKITTY_EXIT_HANDLE=%d", parent), "DESKITTY_INSTALLER="+path, "DESKITTY_INSTALL_DIR="+dir,
		"DESKITTY_EXIT_TIMEOUT="+tr("Deskitty 未能在 60 秒内退出。请从托盘退出后重试。"), "DESKITTY_UPDATE_FAILED="+tr("Deskitty 更新失败"))
	return cmd
}

func matchesInstaller(name, version string) bool {
	return name == "Deskitty-"+version+"-windows-amd64.exe" ||
		name == "Deskitty-Setup-v"+version+"-x64.exe" || name == installerName
}
