package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"deskitty/internal/desktopinstance"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type gallery struct {
	workspaceState
	detailPage   *discoveryDetail
	detailTrail  []OnlineItem
	application  *app.Application
	wake         app.Invalidator
	cancel       context.CancelFunc
	directory    string
	picking      bool
	pictures     []picture
	thumbnails   map[string]gfx.Bitmap
	status       string
	scanning     bool
	ascending    bool
	cardSize     ui.SliderState
	preview      *app.Window
	previewImage func(string)
	previewVideo func(string)
	openSettings func()
	filter       int
	dynamic      *desktopVideo
	pending      *desktopVideo
	stopped      bool
	applying     bool
	active       string
	apply        func(string) error
}

func (g *gallery) requestDirectory() {
	if g.picking {
		return
	}
	g.picking = true
	// 原生模态窗口会处理嵌套消息。等当前 Viva 点击事件结束再打开它。
	if !g.wake.Post(func() {
		defer func() { g.picking = false }()
		g.chooseDirectory()
	}) {
		g.picking = false
	}
}

func (g *gallery) chooseDirectory() {
	initial := g.directory
	if initial == "" {
		if info, err := os.Stat(sampleDirectory); err == nil && info.IsDir() {
			initial = sampleDirectory
		}
	}
	path, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: "选择壁纸目录", InitialDirectory: initial})
	if errors.Is(err, app.ErrCanceled) {
		return
	}
	if err != nil {
		g.status = "无法打开目录选择器。"
		return
	}
	if g.library != nil {
		g.selectLocalDirectory(path)
	} else {
		g.scan(path)
	}
}

func (g *gallery) scan(path string) {
	if g.cancel != nil {
		g.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	g.cancel = cancel
	g.directory = path
	g.scanning = true
	g.pictures = nil
	g.thumbnails = make(map[string]gfx.Bitmap)
	g.status = ""
	go func() {
		pictures, err := scanMedia(ctx, path)
		if ctx.Err() != nil {
			return
		}
		if !g.wake.Post(func() {
			if ctx.Err() != nil {
				return
			}
			g.pictures = pictures
			g.scanning = false
			if err != nil {
				g.status = "目录读取不完整，请检查文件夹权限。"
			}
		}) {
			return
		}
		for _, picture := range pictures {
			if ctx.Err() != nil {
				return
			}
			var bitmap gfx.Bitmap
			var err error
			if picture.isVideo {
				bitmap, err = videoThumbnail(picture.path, 640)
			} else {
				bitmap, err = loadBitmap(picture.path, 640)
			}
			if err == nil {
				g.wake.Post(func() {
					if ctx.Err() == nil {
						g.thumbnails[picture.path] = bitmap
					}
				})
			}
		}
	}()
}

func (g *gallery) setWallpaper(path string) {
	if g.applying {
		return
	}
	g.applying = true
	g.status = "正在设置静态壁纸…"
	go func() {
		err := g.apply(path)
		g.wake.Post(func() {
			g.applying = false
			if err != nil {
				log.Printf("Set static wallpaper: %v", err)
				g.status = "设置壁纸失败：" + err.Error()
				return
			}
			g.active = path
			g.dynamic.close()
			g.dynamic = nil
			g.status = "已设置静态壁纸：" + filepath.Base(path)
		})
	}()
}

func (g *gallery) setDynamicWallpaper(path string) {
	if g.applying {
		return
	}
	g.applying = true
	g.status = "正在加载动态壁纸…"
	g.application.Post(func() {
		if g.stopped {
			return
		}
		g.startDesktopVideo(path, func(err error) {
			g.applying = false
			if err != nil {
				log.Printf("Set dynamic wallpaper: %v", err)
				g.status = "无法设置动态壁纸：" + err.Error()
				return
			}
			g.status = "已设置动态壁纸：" + filepath.Base(path)
		})
	})
}

func (g *gallery) startDesktopVideo(path string, done func(error)) {
	g.prepareDesktopVideoSwitch(func() { g.loadDesktopVideo(path, done) })
}

func (g *gallery) loadDesktopVideo(path string, done func(error)) {
	session, err := openDesktopVideo(g.application, path)
	if err != nil {
		done(err)
		g.wake.Invalidate()
		return
	}
	g.pending = session
	session.waitAndAttach(g.application, func(err error) {
		if g.stopped || g.pending != session {
			session.close()
			return
		}
		g.pending = nil
		if err != nil {
			session.close()
		} else {
			g.dynamic.close()
			g.dynamic = session
			g.active = path
			g.watchDesktopVideo(session, path)
		}
		done(err)
		g.wake.Invalidate()
	})
}

func (g *gallery) watchDesktopVideo(session *desktopVideo, path string) {
	g.application.PostAfter(time.Second, func() {
		if g.stopped || g.dynamic != session {
			return
		}
		if g.applying || session.healthy() {
			g.watchDesktopVideo(session, path)
			return
		}
		if session.backgroundOverridden() {
			g.stopDynamicWallpaper()
			g.status = "系统背景已更改，已停止动态壁纸。"
			return
		}
		session.close()
		g.dynamic = nil
		g.applying = true
		g.status = "正在恢复动态壁纸…"
		g.wake.Invalidate()
		g.retryDesktopVideo(path, 3)
	})
}

func (g *gallery) retryDesktopVideo(path string, attempts int) {
	g.application.PostAfter(time.Second, func() {
		if g.stopped {
			return
		}
		g.startDesktopVideo(path, func(err error) {
			switch {
			case err == nil:
				g.status = "已恢复动态壁纸：" + filepath.Base(path)
			case attempts > 1:
				g.retryDesktopVideo(path, attempts-1)
				return
			default:
				g.active = ""
				g.status = "动态壁纸恢复失败，已显示系统静态背景。"
			}
			g.applying = false
		})
	})
}

func (g *gallery) matches(picture picture) bool {
	return g.filter == 0 || (g.filter == 2) == picture.isVideo
}

func (g *gallery) page(c ui.C) { g.workspacePage(c) }

func (g *gallery) cards(c ui.C) {
	width := min(140+(g.cardSize.Value-30)*420/70, max(1, c.Bounds().Width-56))
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Grid(c, width).FillWidth().Gap(10).Children(func() {
			count := 0
			for index := range g.pictures {
				if g.ascending {
					index = len(g.pictures) - 1 - index
				}
				picture := g.pictures[index]
				if g.matches(picture) {
					g.card(c, index, picture, width)
					count++
				}
			}
			if count == 0 {
				ui.Text(c, "没有匹配的素材。").Muted()
			}
		})
	})
}

func (g *gallery) card(c ui.C, index int, picture picture, width float32) {
	preview := g.previewImage
	kind, action := "图片", "设为静态壁纸"
	if picture.isVideo {
		preview = g.previewVideo
		kind, action = "动态", "设为动态壁纸"
	}
	card := ui.Column(c.Key(picture.path)).Width(width).Gap(6).Pad(8).Radius(8).Background(c.Theme().Card)
	card.Hit(gfx.Item(index+1), "预览 "+picture.name)
	card.Children(func() {
		bitmap := g.thumbnails[picture.path]
		imageWidth := max(1, width-16)
		imageHeight := imageWidth * 9 / 16
		ui.Column(c).FillWidth().Height(imageHeight).Center().Children(func() {
			if bitmap.Pix != nil {
				showImage(c, bitmap, imageWidth, imageHeight)
			} else {
				ui.Text(c, kind).Muted()
			}
			title := thumbnailTitle(c, picture.name, imageWidth)
			if title.Hit(ui.ID(c.Key(picture.path).Part("title")), picture.name).Clicked() {
				preview(picture.path)
			}
		})
		label := mediaSizeLabel(picture.size)
		if resolution := g.mediaLabels[picture.path]; resolution != "" {
			label = resolution + " · " + label
		}
		if picture.isVideo {
			label = "动态 · " + label
		}
		if picture.path == g.active {
			label += " · 当前壁纸"
		}
		thumbnailBadge(c, label, imageWidth)
	})
	if card.Clicked() {
		preview(picture.path)
	}
	ui.ContextMenu(c, card, func(menu *ui.MenuItems) {
		if menu.Item(action).Clicked() {
			g.intent++
			g.requestSet(picture.path, picture.isVideo, g.intent)
		}
		if menu.Item("删除…").Clicked() && !g.deleting {
			g.deleteTarget = picture
			g.permanentDelete = false
			g.deleteError = ""
			g.deleteOpen = true
		}
	})
}

func thumbnailTitle(c ui.C, title string, width float32) ui.Box {
	return ui.Text(c, title).Absolute().Left(10).Bottom(8).MaxWidth(max(1, width-20)).Bold().Color(ui.RGB(255, 255, 255)).Ellipsis()
}

func thumbnailBadge(c ui.C, label string, width float32) {
	ui.Row(c).Absolute().Left(12).Top(12).MaxWidth(max(1, width-8)).Pad(3).Radius(4).Background(c.Theme().Card).Children(func() {
		ui.Text(c, label).FontSize(12).Ellipsis()
	})
}

func showImage(c ui.C, bitmap gfx.Bitmap, maxWidth, maxHeight float32) {
	width, height := float32(bitmap.Width), float32(bitmap.Height)
	scale := min(maxWidth/width, maxHeight/height)
	ui.Image(c, bitmap).Width(width * scale).Height(height * scale)
}

// Run 解析启动参数并运行桌面应用。
func Run(version string) {
	showVersion := flag.Bool("version", false, "Print application version")
	directory := flag.String("directory", "", "Open a media directory")
	flag.Parse()
	if *showVersion {
		fmt.Println("Deskitty " + version)
		return
	}
	var showRequested atomic.Pointer[string]
	var activeApplication atomic.Pointer[app.Application]
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Print(err)
		return
	}
	if *directory != "" {
		if absolute, err := filepath.Abs(*directory); err == nil {
			*directory = absolute
		}
	}
	var reopen atomic.Pointer[func(string)]
	release, err := desktopinstance.Hold(filepath.Join(configDir, "Deskitty"), *directory, func(path string) {
		showRequested.Store(&path)
		if application := activeApplication.Load(); application != nil {
			application.Post(func() {
				if show := reopen.Load(); show != nil {
					if request := showRequested.Swap(nil); request != nil {
						(*show)(*request)
					}
				}
			})
		}
	})
	if err != nil {
		log.Print(err)
		return
	}
	if release == nil {
		return
	}
	defer release()
	cleanup, err := initializePlatform()
	if err != nil {
		log.Print(err)
		return
	}
	defer cleanup()
	stopDiagnostics := startMemoryDiagnostics()
	defer stopDiagnostics()
	g := &gallery{cardSize: ui.SliderState{Value: 60}, apply: applyStaticWallpaper}
	tray := &desktopTray{gallery: g, version: version}
	defer func() {
		g.stopped = true
		tray.schedule.stop()
		g.closeWorkspace()
		g.dynamic.close()
		g.pending.close()
		if g.cancel != nil {
			g.cancel()
		}
		if g.preview != nil {
			g.preview.Close()
		}
	}()
	config := app.Config{
		Title: "Deskitty — 壁纸", Class: "deskitty", Width: 920, Height: 640,
		MinWidth: 460, MinHeight: 420, Invalidator: &g.wake,
	}
	windowState, stateErr := openWindowState("")
	if stateErr != nil {
		log.Printf("Load window state: %v", stateErr)
	}
	tray.theme = initialWindowTheme(windowState)
	tray.saved = windowState
	tray.palette = tray.theme.palette()
	if windowState != nil {
		defer func() {
			if err := windowState.Save(); err != nil {
				log.Printf("Save window state: %v", err)
			}
		}()
	}
	if err := app.RunApplication(func(application *app.Application) error {
		if windowState != nil {
			windowState.Configure(&config)
		}
		g.application = application
		openPreview := func(path string, open func(*app.Application, string, ...func()) (*app.Window, error)) {
			g.previewPath = path
			g.previewIntent++
			if g.previewCancel != nil {
				g.previewCancel()
			}
			application.Post(func() {
				if g.stopped {
					return
				}
				window, err := open(application, path)
				if err != nil {
					log.Printf("Open media preview: %v", err)
					g.status = "无法打开素材预览窗口。"
					g.wake.Invalidate()
					return
				}
				if g.preview != nil {
					g.preview.Close()
				}
				g.preview = window
			})
		}
		g.previewImage = func(path string) {
			seed := g.thumbnails[path]
			openPreview(path, func(application *app.Application, path string, onClose ...func()) (*app.Window, error) {
				return openImagePreviewSeed(application, path, seed, onClose...)
			})
		}
		g.previewVideo = func(path string) { openPreview(path, openVideoPreview) }
		g.openSettings = tray.openSettings
		g.initializeWorkspace()
		if g.library != nil {
			tray.schedule.preferences = g.library.Settings().Wallpaper
		}
		tray.register()
		config.OnCloseRequest = func(allow func()) {
			if tray.item != nil {
				tray.main.Hide()
			} else {
				application.Quit()
			}
		}
		mainWake := &app.Invalidator{}
		tray.showMain = func() error {
			page := tray.windowPage(&config)
			window, err := ui.OpenWindow(application, config, page)
			if err == nil {
				tray.main = window
			}
			return err
		}
		launch := tray.schedule.preferences.Launch
		if launch == "tray" && tray.item != nil {
			// 使用透明的预览窗口维持事件循环，主窗口按需创建。
			keeper, err := application.OpenWindow(app.Config{
				Title: "Deskitty background", Class: "deskitty", Width: 1, Height: 1,
				WindowMode: app.WindowNotification - 1, Transparent: true,
				Invalidator: &g.wake, OnWake: func() { mainWake.Invalidate() },
			}, new(gfx.Canvas))
			if err == nil {
				keeper.Hide()
				config.Invalidator = mainWake
			} else {
				log.Printf("Start tray-only mode: %v", err)
				launch = ""
			}
		} else if launch == "tray" {
			launch = ""
		}
		if launch != "tray" {
			if err := tray.showMain(); err != nil {
				return err
			}
			if launch == "minimized" {
				application.Post(func() { tray.minimizeAtStartup(config.Title, 8) })
			}
		}
		if *directory != "" {
			g.selectLocalDirectory(*directory)
		}
		tray.schedule.start(g, true)
		show := func(directory string) {
			tray.openMain()
			if directory != "" {
				g.selectLocalDirectory(directory)
			}
		}
		reopen.Store(&show)
		activeApplication.Store(application)
		if request := showRequested.Swap(nil); request != nil {
			show(*request)
		}
		g.wake.Invalidate()
		return nil
	}); err != nil {
		log.Print(err)
	}
}
