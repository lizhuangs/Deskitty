package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestMain(m *testing.M) {
	// 子进程模拟安装包，只记录收到的参数。
	if marker := os.Getenv("DESKITTY_TEST_INSTALL_MARKER"); marker != "" && len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "/DIR=") {
		if err := os.WriteFile(marker, []byte(strings.Join(os.Args[1:], "\n")), 0600); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestInstallerWaitsForExitSignal(t *testing.T) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(event)
	if err := windows.SetHandleInformation(event, windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "安装 目录")
	marker := filepath.Join(t.TempDir(), "installer-args")
	cmd := installerWaitCommand(system, event, exe, dir)
	cmd.Env = append(cmd.Env, "DESKITTY_TEST_INSTALL_MARKER="+marker)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		t.Fatalf("helper exited early: %v", err)
	case <-time.After(1500 * time.Millisecond):
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("installer started before exit signal")
	}
	if err := windows.SetEvent(event); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("update helper timed out")
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if data, err := os.ReadFile(marker); err == nil && string(data) == "/DIR="+dir+"\n/SILENT\n/NORESTART" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("installer did not receive expected arguments")
}
