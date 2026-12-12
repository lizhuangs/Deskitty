package app

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestReleaseProxyConnectionFailure(t *testing.T) {
	client := &http.Client{Transport: onlineRoundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, &net.OpError{Op: "proxyconnect", Net: "tcp", Err: fmt.Errorf("connection refused")}
	})}
	if got := latestRelease(client, "0.0.15").message; got != "无法连接代理，请检查代理是否已开启。" {
		t.Fatalf("unexpected message: %q", got)
	}
}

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

func TestReleasePageFallback(t *testing.T) {
	for _, tc := range []struct {
		status                                   int
		current, location, message, downloadPage string
	}{
		{403, "0.0.17", releasesURL + "/tag/v0.0.17", "当前已是最新版本", ""},
		{429, "0.0.14", releasesURL + "/tag/v0.0.17", "发现新版本", releasesURL + "/tag/v0.0.17"},
		{403, "0.0.17", "https://example.com/tag/v0.0.17", "HTTP 403", ""},
	} {
		client := &http.Client{Transport: onlineRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			resp := &http.Response{Request: r, Body: http.NoBody, StatusCode: tc.status}
			if r.URL.String() == releasesURL+"/latest" && r.Method == http.MethodHead {
				resp.StatusCode = http.StatusFound
				resp.Header = http.Header{"Location": {tc.location}}
			}
			return resp, nil
		})}
		got := latestRelease(client, tc.current)
		if !strings.Contains(got.message, tc.message) || got.downloadPage != tc.downloadPage || got.notes != "" {
			t.Errorf("%+v: got %+v", tc, got)
		}
	}
}

func TestReleaseInvalidInstallerMetadata(t *testing.T) {
	for _, metadata := range []string{`"size":10`, `"size":10,"digest":"sha256:bad"`, `"size":0,"digest":"` + strings.Repeat("a", 64) + `"`, `"size":536870913,"digest":"` + strings.Repeat("a", 64) + `"`} {
		client := &http.Client{Transport: onlineRoundTripFunc(func(*http.Request) (*http.Response, error) {
			body := fmt.Sprintf(`{"tag_name":"v1.2.3","assets":[{"name":"%s","browser_download_url":"%s/download/v1.2.3/%s",%s}]}`, installerName, releasesURL, installerName, metadata)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		got := latestRelease(client, "1.0.0")
		if got.asset.URL != "" || got.downloadPage != releasesURL+"/tag/v1.2.3" {
			t.Errorf("invalid metadata %s: %+v", metadata, got)
		}
	}
}

func TestReleaseInstallerNames(t *testing.T) {
	for name, valid := range map[string]bool{
		"Deskitty-1.2.3-windows-amd64.exe": true,
		"Deskitty-1.2.2-windows-amd64.exe": false,
		"Deskitty-Setup-v1.2.3-x64.exe":    true,
		"Deskitty-Setup-x64.exe":           true,
		"Deskitty-Setup-v1.2.2-x64.exe":    false,
	} {
		client := &http.Client{Transport: onlineRoundTripFunc(func(*http.Request) (*http.Response, error) {
			body := fmt.Sprintf(`{"tag_name":"v1.2.3","assets":[{"name":%q,"browser_download_url":"https://github.com/lizhuangs/Deskitty/releases/download/v1.2.3/%s","size":10,"digest":"sha256:%x"}]}`, name, name, sha256.Sum256(nil))
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		selected := latestRelease(client, "1.0.0").asset.Name == name
		if selected != (runtime.GOOS == "windows" && valid) {
			t.Errorf("installer %q selected = %t", name, selected)
		}
	}
}

func TestDownloadInstallerIntegrity(t *testing.T) {
	const data = "test installer"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, data) }))
	defer server.Close()
	asset := releaseAsset{URL: server.URL, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data)))}
	path, err := downloadInstaller(server.Client(), asset, func(downloadProgress) {})
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(path))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != data {
		t.Fatalf("download: %q %v", got, err)
	}
	asset.Digest = "sha256:" + strings.Repeat("0", 64)
	if _, err := downloadInstaller(server.Client(), asset, func(downloadProgress) {}); err == nil {
		t.Fatal("accepted incorrect checksum")
	}
}

func TestUpdateProxy(t *testing.T) {
	for _, bad := range []string{"localhost:7890", "http://user:secret@example.org", "ftp://localhost", "https://localhost/path"} {
		if _, err := updateHTTPClient(bad, 0); err == nil {
			t.Errorf("accepted invalid proxy")
		}
	}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "update.invalid" {
			t.Errorf("unexpected proxy target %s", r.URL.Host)
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer proxy.Close()
	client, err := updateHTTPClient(proxy.URL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	_, err = downloadInstaller(client, releaseAsset{URL: "http://update.invalid/file", Size: 1, Digest: strings.Repeat("0", 64)}, func(downloadProgress) {})
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") || !strings.Contains(err.Error(), "第 1 次") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestDownloadReconnect(t *testing.T) {
	const data = "12345678"
	for _, resume := range []bool{true, false} {
		t.Run(fmt.Sprint(resume), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") == "" {
					w.Header().Set("Content-Length", "8")
					io.WriteString(w, data[:3])
					return
				}
				if got := r.Header.Get("Range"); got != "bytes=3-" {
					t.Errorf("unexpected range %s", got)
				}
				if resume {
					w.Header().Set("Content-Range", "bytes 3-7/8")
					w.WriteHeader(206)
					io.WriteString(w, data[3:])
					return
				}
				io.WriteString(w, data)
			}))
			defer server.Close()
			retried, complete := false, false
			path, err := downloadInstaller(server.Client(), releaseAsset{URL: server.URL, Size: 8, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data)))}, func(p downloadProgress) {
				retried = retried || strings.Contains(p.message, "重试") && p.bytes == 3
				complete = complete || p.bytes == 8 && p.speed > 0
			})
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(filepath.Dir(path))
			if !retried || !complete {
				t.Fatalf("retry=%v complete=%v", retried, complete)
			}
		})
	}
}

func TestDownloadRetryLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		var last time.Time
		client := &http.Client{Transport: onlineRoundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			if !last.IsZero() {
				if delay := time.Since(last); delay < 5*time.Second || delay > 10*time.Second {
					t.Errorf("retry delay %v", delay)
				}
			}
			last = time.Now()
			return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
		})}
		_, err := downloadInstaller(client, releaseAsset{URL: "https://update.invalid/file", Size: 8, Digest: strings.Repeat("0", 64)}, func(downloadProgress) {})
		if calls != 11 || err == nil || !strings.Contains(err.Error(), "HTTP 503") {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
	})
}
