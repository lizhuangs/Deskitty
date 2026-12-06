package app

import (
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/app"
)

func TestLocalDesktopPreviewConfirmationUsesLocalWallpaper(t *testing.T) {
	g := workspaceTestGallery(t)
	g.application = &app.Application{}
	g.active = "original.png"
	// 用正在执行的应用任务保留待处理请求，测试不修改系统桌面。
	g.applying = true
	path := filepath.Join(t.TempDir(), "local.png")
	writeLibraryTestPNG(t, path)
	g.previewLocalOnDesktop(picture{path: path})
	first := g.desktopTrial
	if first == nil || g.waitingApply != nil {
		t.Fatal("local preview did not start independently of download services")
	}
	g.finishDesktopTrial(first, nil)
	if g.desktopTrial != nil || g.intent != 0 || g.active != "original.png" {
		t.Fatal("exiting preview changed the wallpaper")
	}

	g.previewLocalOnDesktop(picture{path: path})
	stale := g.desktopTrial
	video := picture{path: filepath.Join(t.TempDir(), "clip.mp4"), isVideo: true}
	g.previewLocalOnDesktop(video)
	current := g.desktopTrial
	g.finishDesktopTrial(stale, stale.confirm)
	if g.desktopTrial != current || g.waitingApply != nil {
		t.Fatal("superseded preview affected current trial")
	}
	g.finishDesktopTrial(current, current.confirm)
	if g.waitingApply == nil || g.waitingApply.path != video.path || !g.waitingApply.video || g.waitingApply.source != video.path || g.intent != 1 {
		t.Fatalf("confirmation did not queue local video: %+v", g.waitingApply)
	}
}
