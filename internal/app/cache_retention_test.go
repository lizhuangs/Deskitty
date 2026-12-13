package app

import (
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func oldCacheFile(t *testing.T, dir, name string, age int) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("cached"), 0600); err != nil {
		t.Fatal(err)
	}
	when := time.Now().Add(-time.Duration(age) * time.Minute)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkCacheFile(t *testing.T, path string, want bool) {
	t.Helper()
	_, err := os.Stat(path)
	if (want && err != nil) || (!want && !os.IsNotExist(err)) {
		t.Fatalf("%s: want present=%v, stat error=%v", path, want, err)
	}
}

func TestWallpaperRetention(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(t.TempDir(), "source.png")
	f, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	other := oldCacheFile(t, dir, "wallpaper-personal.png", 99)
	for i := 1; i <= 6; i++ {
		oldCacheFile(t, dir, fmt.Sprintf("wallpaper-%d.png", i), i+2)
	}
	rejected := errors.New("rejected")
	fail := func(string) error { return rejected }
	if err := importWallpaper(source, dir, fail); err != rejected {
		t.Fatal(err)
	}
	checkCacheFile(t, filepath.Join(dir, "wallpaper-6.png"), true)
	var applied string
	for range 2 {
		err := importWallpaper(source, dir, func(path string) error {
			if applied != "" && path != applied {
				t.Fatal("identical wallpaper was duplicated")
			}
			applied = path
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := importWallpaper(source, dir, fail); err != rejected {
		t.Fatal(err)
	}
	checkCacheFile(t, applied, true)
	checkCacheFile(t, other, true)
	checkCacheFile(t, filepath.Join(dir, "wallpaper-4.png"), true)
	checkCacheFile(t, filepath.Join(dir, "wallpaper-5.png"), false)
	checkCacheFile(t, filepath.Join(dir, "wallpaper-6.png"), false)
}

func TestWallpaperConversionAndInvalidSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(t.TempDir(), "source.gif")
	apply := func(target string) error {
		f, err := os.Open(target)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = png.Decode(f)
		return err
	}
	if err := importWallpaper(path, dir, apply); !os.IsNotExist(err) {
		t.Fatalf("missing source: %v", err)
	}
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := importWallpaper(path, dir, apply); err == nil {
		t.Fatal("accepted invalid image")
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := importWallpaper(path, dir, apply); err != nil {
		t.Fatal(err)
	}
	if err := importWallpaper(path, path, apply); err == nil {
		t.Fatal("accepted a file as cache directory")
	}
}

func TestMediaCacheRetryAfterBurst(t *testing.T) {
	m := NewDownloadManager(nil, t.TempDir(), t.TempDir())
	dir := filepath.Join(m.CacheDir, "preview-hd", "dynamic", "url_1080p")
	for i := range 21 {
		oldCacheFile(t, dir, fmt.Sprintf("wallpaper_%d.mp4", i), 0)
	}
	m.trimMediaCache()
	m.trimMediaCache()
	if m.cacheMu.retry == nil {
		t.Fatal("missing deferred cache trim")
	}
	defer m.cacheMu.retry.Stop()
	path := filepath.Join(dir, "wallpaper_0.mp4")
	checkCacheFile(t, path, true)
	old := time.Now().Add(-2 * time.Minute)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	m.cacheMu.retry.Reset(0)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("deferred trim did not remove expired preview")
}

func TestMediaCacheRetention(t *testing.T) {
	m := NewDownloadManager(nil, t.TempDir(), t.TempDir())
	for _, tc := range []struct {
		purpose string
		count   int
		ext     string
	}{{"preview-hd", 20, ".mp4"}, {"cover", 256, ".webp"}} {
		dir := filepath.Join(m.CacheDir, tc.purpose, "dynamic")
		for i := 1; i <= tc.count; i++ {
			oldCacheFile(t, dir, fmt.Sprintf("wallpaper_%d%s", i, tc.ext), i+2)
		}
		pinned := oldCacheFile(t, dir, "wallpaper_0"+tc.ext, 600)
		release := m.Pin(pinned)
		m.TrimCache(512 << 20)
		checkCacheFile(t, pinned, true)
		checkCacheFile(t, filepath.Join(dir, fmt.Sprintf("wallpaper_%d%s", tc.count, tc.ext)), false)
		checkCacheFile(t, filepath.Join(dir, "wallpaper_1"+tc.ext), true)
		release()
	}
	part := oldCacheFile(t, m.CacheDir+"/preview-hd", "download.part", 5)
	fresh := oldCacheFile(t, m.CacheDir+"/cover", "new.jpg", 0)
	full := oldCacheFile(t, m.DownloadDir, "full.mp4", 100)
	m.TrimCache(0)
	for _, path := range []string{part, fresh, full} {
		checkCacheFile(t, path, true)
	}
	checkCacheFile(t, filepath.Join(m.CacheDir, "preview-hd", "dynamic", "wallpaper_0.mp4"), false)
}
