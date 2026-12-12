package app

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"golang.org/x/sys/windows"
)

const desktopPreviewLabel = "桌面预览"

// IShellDispatch 的布局由 Windows SDK ShlDisp.h 定义。
type previewShellDispatch struct {
	vtable *struct {
		query, addRef, release, getTypeInfoCount, getTypeInfo, getIDsOfNames, invoke uintptr
		application, parent, nameSpace, browseForFolder, windows, open, explore      uintptr
		minimizeAll, undoMinimizeAll                                                 uintptr
	}
}

func togglePreviewDesktop(restore bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	result, _, _ := coInitialize.Call(0, 2)
	// Viva 的 UI 线程可能已选择另一种 COM apartment，此时沿用现有模式。
	if uint32(result) != 0x80010106 {
		if err := checkHRESULT("CoInitializeEx", result); err != nil {
			return err
		}
		defer coUninitialize.Call()
	}
	class := windows.GUID{Data1: 0x13709620, Data2: 0xc279, Data3: 0x11ce, Data4: [8]byte{0xa4, 0x9e, 0x44, 0x45, 0x53, 0x54, 0, 0}}
	iid := windows.GUID{Data1: 0xd8f015c0, Data2: 0xc278, Data3: 0x11ce, Data4: class.Data4}
	var shell *previewShellDispatch
	result, _, _ = coCreateInstance.Call(uintptr(unsafe.Pointer(&class)), 0, 5, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&shell)))
	if err := checkHRESULT("Create Shell.Application", result); err != nil {
		return err
	}
	self := uintptr(unsafe.Pointer(shell))
	defer syscall.SyscallN(shell.vtable.release, self)
	method := shell.vtable.minimizeAll
	if restore {
		method = shell.vtable.undoMinimizeAll
	}
	result, _, _ = syscall.SyscallN(method, self)
	return checkHRESULT("Shell desktop visibility", result)
}

func (g *gallery) previewOnDesktop(item OnlineItem) {
	if g.downloads == nil || item.ID == "" {
		return
	}
	manager := g.downloads
	g.startDesktopPreview(item.Type == 1, func(ctx context.Context) (string, func(), error) {
		path := manager.FullPath(item)
		var err error
		if path == "" {
			path, err = manager.Fetch(ctx, item, "preview", nil)
		}
		if err != nil {
			return "", nil, err
		}
		return path, manager.Pin(path), nil
	}, func() { g.startOnlineDownload(item, true) })
}

func (g *gallery) previewLocalOnDesktop(p picture) {
	if p.path == "" {
		return
	}
	g.startDesktopPreview(p.isVideo, func(context.Context) (string, func(), error) {
		return p.path, nil, nil
	}, func() { g.startLocalWallpaper(p.path, p.isVideo) })
}

func (g *gallery) startDesktopPreview(video bool, resolve func(context.Context) (string, func(), error), confirm func()) {
	if g.stopped || g.application == nil {
		return
	}
	g.cancelDesktopPreview()
	if g.desktopTrial != nil || g.stopped {
		return
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	trial := &desktopPreviewTrial{cancel: cancel, confirm: confirm}
	g.desktopTrial = trial
	g.status = tr("正在准备桌面预览…")
	go func() {
		path, release, err := resolve(ctx)
		if release == nil {
			release = func() {}
		}
		if ctx.Err() != nil {
			release()
			return
		}
		var bitmap gfx.Bitmap
		if err == nil && !video {
			bitmap, err = loadBitmap(path, 3840)
		}
		g.application.Post(func() {
			if g.desktopTrial != trial || g.stopped || ctx.Err() != nil {
				release()
				return
			}
			fail := func(err error) {
				if g.desktopTrial == trial {
					g.cancelDesktopPreview()
					g.status = tr("桌面预览失败：") + err.Error()
					g.wake.Invalidate()
				}
			}
			if err != nil {
				release()
				fail(err)
				return
			}
			ready := func(err error) {
				if g.desktopTrial != trial || g.stopped {
					return
				}
				if err == nil {
					err = g.showTrialControls(trial)
				}
				if err != nil {
					fail(err)
				}
			}
			if video {
				session, err := openDesktopVideo(g.application, path)
				if err != nil {
					release()
					fail(err)
					return
				}
				if !g.adoptTrialWindow(trial, &trial.closeLayer, func() { session.close(); release() }) {
					return
				}
				session.waitAndAttach(g.application, ready)
				return
			}
			release()
			host := desktopHost()
			if host == 0 {
				fail(fmt.Errorf("Explorer background WorkerW was not found"))
				return
			}
			title := fmt.Sprintf("Deskitty desktop preview %d:%d", os.Getpid(), desktopWindowID.Add(1))
			layer, err := ui.OpenWindow(g.application, app.Config{
				Title: title, Width: 1, Height: 1, WindowMode: app.WindowNotification,
			}, ui.PageConfig{View: func(c ui.C) {
				wallpaperCover(c, bitmap, c.Bounds().Width, c.Bounds().Height)
			}})
			if err != nil {
				fail(err)
				return
			}
			if !g.adoptTrialWindow(trial, &trial.closeLayer, layer.Close) {
				return
			}
			width, _, _ := getMetric.Call(0)
			height, _, _ := getMetric.Call(1)
			ready(attachDesktopWindow(namedWindow("", title), host, monitorRect{right: int32(width), bottom: int32(height)}))
		})
	}()
}

func (g *gallery) showTrialControls(trial *desktopPreviewTrial) error {
	if err := togglePreviewDesktop(false); err != nil {
		return err
	}
	if g.desktopTrial != trial || g.stopped {
		if g.desktopTrial == nil || g.desktopTrial.restore == nil {
			return togglePreviewDesktop(true)
		}
		return nil
	}
	trial.restore = func() error { return togglePreviewDesktop(true) }
	until := time.Now().Add(desktopPreviewDuration)
	var wake app.Invalidator
	finish := func(apply bool) {
		g.application.Post(func() {
			var confirm func()
			if apply && time.Now().Before(until) {
				confirm = trial.confirm
			}
			g.finishDesktopTrial(trial, confirm)
		})
	}
	title := fmt.Sprintf("Deskitty preview controls %d:%d", os.Getpid(), desktopWindowID.Add(1))
	control, err := ui.OpenWindow(g.application, app.Config{
		Title: title, Width: 322, Height: 94, WindowMode: app.WindowNotification, Invalidator: &wake,
		OnClosed: func() { finish(false) },
	}, ui.PageConfig{View: func(c ui.C) {
		ui.Column(c).Fill().Center().Gap(8).Background(c.Theme().Card).Children(func() {
			ui.Text(c, fmt.Sprintf(tr("预览倒计时（%d 秒）"), desktopPreviewSeconds(until, time.Now())))
			ui.Row(c).Gap(10).Children(func() {
				if ui.Button(c, tr("退出预览")).Background(ui.RGB(40, 40, 44)).Color(ui.RGB(255, 255, 255)).Clicked() {
					finish(false)
				}
				if ui.Button(c, tr("设为壁纸")).Background(ui.RGB(255, 201, 27)).Color(ui.RGB(28, 26, 18)).Clicked() {
					finish(true)
				}
			})
		})
	}})
	if err != nil {
		return err
	}
	if !g.adoptTrialWindow(trial, &trial.closeControl, control.Close) {
		return nil
	}
	positionTrialControl(namedWindow("", title))
	if g.desktopTrial != trial {
		return nil
	}
	g.status = ""
	var tick func()
	tick = func() {
		if g.desktopTrial != trial {
			return
		}
		left := time.Until(until)
		if left <= 0 {
			g.finishDesktopTrial(trial, nil)
			return
		}
		wake.Invalidate()
		g.application.PostAfter(min(time.Second, left), tick)
	}
	tick()
	return nil
}

func positionTrialControl(hwnd uintptr) {
	var rect, work monitorRect
	ok, _, _ := user32.NewProc("GetWindowRect").Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if ok == 0 {
		return
	}
	ok, _, _ = user32.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	if ok != 0 {
		x := (work.left + work.right - (rect.right - rect.left)) / 2
		y := work.bottom - (rect.bottom - rect.top) - 20
		setWindowPos.Call(hwnd, ^uintptr(0), uintptr(x), uintptr(y), 0, 0, 0x11)
	}
}
