package app

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReleaseLinuxInstaller(t *testing.T) {
	const name = "Deskitty-0.1.1-linux-amd64.deb"
	if runtime.GOARCH != "amd64" {
		t.Skip("requires amd64")
	}
	for _, tool := range []string{pkexecPath, aptPath, debPath} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(err)
		}
	}
	client := &http.Client{Transport: onlineRoundTripFunc(func(*http.Request) (*http.Response, error) {
		body := fmt.Sprintf(`{"tag_name":"v0.1.1","assets":[{"name":%q,"browser_download_url":"%s/download/v0.1.1/%s","size":10,"digest":"sha256:%x"}]}`, name, releasesURL, name, sha256.Sum256(nil))
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	if got := latestRelease(client, "0.0.14"); got.asset.Name != name {
		t.Fatalf("unexpected installer: %+v", got)
	}
}

func TestReleaseLiveDebUpgrade(t *testing.T) {
	if os.Getenv("DESKITTY_TEST_DEB_UPDATE") != "1" {
		t.Skip("requires GitHub access and a Debian desktop")
	}
	client, err := updateHTTPClient("", 90*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	update := latestRelease(client, "0.0.14")
	if update.asset.URL == "" {
		t.Fatal(update.message)
	}
	path, err := downloadInstaller(client, update.asset, func(downloadProgress) {})
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(path))
	err = installDeb(path, func(cmd *exec.Cmd) error {
		if cmd.Path != pkexecPath || cmd.Args[1] != aptPath {
			t.Fatal("unexpected installation command")
		}
		// 使用普通用户模拟同一组安装参数，不调用 pkexec。
		args := append([]string{"--simulate"}, cmd.Args[2:]...)
		output, err := exec.Command(aptPath, args...).CombinedOutput()
		t.Logf("%s: %s", update.asset.Name, output)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatalf("installer directory was not removed: %v", err)
	}
}

func TestReleaseLinuxRestartAfterInstall(t *testing.T) {
	tray := &desktopTray{gallery: &gallery{}}
	tray.installerStarted()
	if tray.restartPath != "/usr/bin/deskitty" {
		t.Fatalf("unexpected upgrade executable %q", tray.restartPath)
	}
}
