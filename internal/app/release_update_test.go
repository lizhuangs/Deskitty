package app

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseVersionStatus(t *testing.T) {
	client := &http.Client{Transport: onlineRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != releaseAPI {
			t.Fatalf("unexpected endpoint %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tag_name":"v0.10.0","body":"第一段\n\n第二段"}`))}, nil
	})}
	for current, want := range map[string]string{"0.9.9": "发现新版本", "0.10.0": "当前已是最新版本", "1.0.0": "当前已是最新版本", "dev": "开发版本"} {
		if got := latestRelease(client, current); !strings.Contains(got.message, want) || got.notes != "第一段\n\n第二段" || got.tag != "v0.10.0" {
			t.Errorf("%s: %s", current, got.message)
		}
	}
}

func TestDownloadInstallerIntegrity(t *testing.T) {
	const data = "test installer"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, data) }))
	defer server.Close()
	asset := releaseAsset{URL: server.URL, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data)))}
	path, err := downloadInstaller(asset)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(path))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != data {
		t.Fatalf("download: %q %v", got, err)
	}
	asset.Digest = "sha256:" + strings.Repeat("0", 64)
	if _, err := downloadInstaller(asset); err == nil {
		t.Fatal("accepted incorrect checksum")
	}
}
