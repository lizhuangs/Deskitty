package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalWallpaperInfoVerifiesSource(t *testing.T) {
	library, err := openLocalLibrary(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer library.Close()
	path := filepath.Join(t.TempDir(), "乡间小楼_123.png")
	original := workspaceDownloadPNG(t, 15)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := library.RegisterFile(path); err != nil {
		t.Fatal(err)
	}
	p := library.Snapshot("@downloads")[0]
	ctx := context.Background()
	imported := localWallpaperInfo(ctx, library, p)
	if imported.ID != "未知" || imported.Downloaded != "无下载记录" || imported.Title != filepath.Base(path) ||
		imported.Resolution != "3×3" || imported.Size != mediaSizeLabel(int64(len(original))) {
		t.Fatalf("imported wallpaper: %+v", imported)
	}
	source := OnlineItem{ID: "123", Type: 2, Title: "乡间小楼"}
	if err := library.registerOnlineFile(path, source); err != nil {
		t.Fatal(err)
	}
	info := localWallpaperInfo(ctx, library, p)
	if info.ID != source.ID || info.Title != source.Title || info.Downloaded != time.Unix(0, p.modified).Local().Format(time.DateTime) {
		t.Fatalf("registered wallpaper: %+v", info)
	}
	// 替换后的文件即使恢复旧修改时间，也不能继承旧下载记录。
	if err := os.WriteFile(path, workspaceDownloadPNG(t, 16), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Unix(0, p.modified)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if replaced := localWallpaperInfo(ctx, library, p); replaced.ID != "未知" || replaced.Title != filepath.Base(path) || replaced.Downloaded != "无下载记录" {
		t.Fatalf("replaced wallpaper: %+v", replaced)
	}
}

func TestLocalWallpaperInfoMissingFile(t *testing.T) {
	info := localWallpaperInfo(context.Background(), nil, picture{path: filepath.Join(t.TempDir(), "missing.png")})
	if info.Title != "missing.png" || info.Size != "未知" || info.Resolution != "未知" || info.ID != "未知" || info.Downloaded != "无下载记录" {
		t.Fatalf("missing file: %+v", info)
	}
}
