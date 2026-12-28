package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"

	"deskitty/internal/desktopinstance"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type gallery struct {
	shortcuts      shortcutBindings
	shortcutTarget *OnlineItem
	tray           *desktopTray
	rotationEditor rotationEditor
	workspaceState
	searchBox    searchInput
	searchPage   *searchResults
	infoDialog   *wallpaperInfoDialog
	desktopTrial *desktopPreviewTrial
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
	history      wallpaperHistory
	waitingApply *wallpaperRequest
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
	path, err := app.OpenDirectory(app.OpenDirectoryOptions{Title: tr("选择壁纸目录"), InitialDirectory: initial})
	if errors.Is(err, app.ErrCanceled) {
		return
	}
	if err != nil {
		g.status = tr("无法打开目录选择器。")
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
	g.status = ""
	go func() {
		pictures, err := scanMedia(ctx, path)
		if ctx.Err() != nil {
			return
		}
		g.wake.Post(func() {
			if ctx.Err() != nil {
				return
			}
			g.pictures = pictures
			g.scanning = false
			if err != nil {
				g.status = tr("目录读取不完整，请检查文件夹权限。")
			}
		})
	}()
}

func (g *gallery) setDynamicWallpaper(path string) {
	g.requestSet(path, true, g.intent)
}

func (g *gallery) startDesktopVideo(path string, done func(error)) {
	var previous string
	if g.dynamic != nil {
		previous = g.active
	}
	g.prepareDesktopVideoSwitch(func() {
		g.loadDesktopVideo(path, func(err error) {
			// Windows 切换前会释放旧播放器。其他平台失败后仍保留原会话。
			if err == nil || previous == "" || g.dynamic != nil || g.stopped || g.waitingApply != nil {
				done(err)
				return
			}
			g.prepareDesktopVideoSwitch(func() {
				g.loadDesktopVideo(previous, func(restoreErr error) {
					done(errors.Join(err, restoreErr))
				})
			})
		})
	})
}

func (g *gallery) loadDesktopVideo(path string, done func(error)) {
	g.openDesktopAsync(path, func(session *desktopVideo, err error) {
		g.attachDesktopVideo(path, session, err, done)
	})
}

func (g *gallery) attachDesktopVideo(path string, session *desktopVideo, err error, done func(error)) {
	if g.stopped {
		session.close()
		return
	}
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
			previous := g.dynamic
			g.dynamic = session
			g.active = path
			previous.close()
			g.updatePlaybackVisibility(session)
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
			if !g.applying {
				g.updatePlaybackVisibility(session)
			}
			g.watchDesktopVideo(session, path)
			return
		}
		if session.backgroundOverridden() {
			g.stopDynamicWallpaper()
			g.status = tr("系统背景已更改，已停止动态壁纸。")
			return
		}
		g.dynamic = nil
		g.applying = true
		session.close()
		g.status = tr("正在恢复动态壁纸…")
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
				g.status = tr("已恢复动态壁纸：") + filepath.Base(path)
			case attempts > 1:
				g.retryDesktopVideo(path, attempts-1)
				return
			default:
				g.active = ""
				g.status = tr("动态壁纸恢复失败，已显示系统静态背景。")
			}
			g.applying = false
			g.applyWaitingWallpaper()
		})
	})
}

func (g *gallery) matches(picture picture) bool {
	return (g.filter == 0 || (g.filter == 2) == picture.isVideo) &&
		(!g.localFavoritesOnly || g.favorites != nil && g.favorites.Contains(localFavoriteItem(picture).ID))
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
				ui.Text(c, tr("没有匹配的素材。")).Muted()
			}
		})
	})
}

func localFavoriteItem(p picture) OnlineItem {
	kind := 2
	if p.isVideo {
		kind = 1
	}
	return OnlineItem{ID: "local:" + filepath.Clean(p.path), Title: p.name, Type: kind, localPath: p.path}
}

func (g *gallery) card(c ui.C, index int, picture picture, width float32) {
	preview := g.previewImage
	action := tr("设为静态壁纸")
	if picture.isVideo {
		preview = g.previewVideo
		action = tr("设为动态壁纸")
	}
	set := func() { g.startLocalWallpaper(picture.path, picture.isVideo) }
	desktop := func() { g.previewLocalOnDesktop(picture) }
	if e := &g.rotationEditor; e.selected != nil && !e.folders {
		title := picture.name
		if e.selected[picture.path] {
			title = "✓ " + title
		}
		card := g.coverCard(c, picture.path, gfx.Item(index+1), title, width, g.thumbnails[picture.path], picture.isVideo, downloadStatus{}, nil, nil, nil, "")
		card.Label(tr("选择壁纸") + " " + title)
		if card.Clicked() {
			e.toggle(picture.path)
		}
		return
	}
	favorite := localFavoriteItem(picture)
	card := g.coverCard(c, picture.path, gfx.Item(index+1), picture.name, width, g.thumbnails[picture.path], picture.isVideo, g.wallpaperState(picture.path), set, desktop, &favorite, localThumbnailKey(picture))
	if card.Clicked() {
		preview(picture.path)
	}
	ui.ContextMenu(c, card, func(menu *ui.MenuItems) {
		if menu.Item(tr("预览")).Clicked() {
			preview(picture.path)
		}
		if desktopPreviewLabel != "预览" && menu.Item(tr(desktopPreviewLabel)).Clicked() {
			desktop()
		}
		if menu.Item(action).Clicked() {
			set()
		}
		g.favoriteMenuItem(menu, favorite)
		if menu.Item(tr("删除…")).Clicked() && !g.deleting {
			g.deleteTarget = picture
			g.permanentDelete = false
			g.deleteError = ""
			g.deleteOpen = true
		}
		if menu.Item(tr("详情")).Clicked() {
			g.openLocalWallpaperInfo(picture)
		}
	})
}

func showImage(c ui.C, bitmap gfx.Bitmap, maxWidth, maxHeight float32) {
	width, height := float32(bitmap.Width), float32(bitmap.Height)
	scale := min(maxWidth/width, maxHeight/height)
	ui.Image(c, bitmap).Width(width * scale).Height(height * scale)
}

func trayKeeperConfig(wake, mainWake *app.Invalidator) app.Config {
	config := app.Config{
		Title: "Deskitty background", Class: desktopWindowClass, Width: 1, Height: 1,
		Invalidator: wake, OnWake: func() { mainWake.Invalidate() },
	}
	if runtime.GOOS == "linux" {
		// 通知窗口不抢焦点、不进任务栏，也无需 X11 合成器。
		// scripts/go-linux.sh 按专用窗口类跳过首次映射。
		config.Class = "deskitty-tray-keeper"
		config.WindowMode = app.WindowNotification
	} else {
		config.WindowMode = app.WindowNotification - 1
		config.Transparent = true
	}
	return config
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
	tray := &desktopTray{version: version}
	// 先注册重启，确保退出清理和单实例锁释放后再启动新进程。
	defer func() {
		if tray.restartPath == "" {
			return
		}
		cmd := exec.Command(tray.restartPath, os.Args[1:]...)
		if err := cmd.Start(); err != nil {
			log.Printf("Restart Deskitty: %v", err)
			return
		}
		_ = cmd.Process.Release()
	}()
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
	tray.gallery = g
	g.tray = tray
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
		Class: desktopWindowClass, Width: 920, Height: 640,
		MinWidth: 460, MinHeight: 420, Invalidator: &g.wake,
		OnMaximize:   g.setMaximized,
		OnFullscreen: func(fullscreen bool) { g.fullscreen = fullscreen },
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
	watchContext, stopWatch := context.WithCancel(context.Background())
	defer stopWatch()
	if err := app.RunApplication(func(application *app.Application) error {
		go watchUIResponsiveness(watchContext, application.Post)
		g.application = application
		openPreview := func(path string, isVideo bool) {
			g.previewPath = path
			g.previewIntent++
			if g.previewCancel != nil {
				g.previewCancel()
			}
			application.Post(func() {
				if g.stopped {
					return
				}
				footer := g.localPreviewFooter(picture{path: path, name: filepath.Base(path), isVideo: isVideo})
				var window *app.Window
				var err error
				if isVideo {
					window, err = openVideoPreviewWithFooter(application, path, footer)
				} else {
					window, err = openImagePreviewSeed(application, path, g.thumbnails[path], footer)
				}
				if err != nil {
					log.Printf("Open media preview: %v", err)
					g.status = tr("无法打开素材预览窗口。")
					g.wake.Invalidate()
					return
				}
				if g.preview != nil {
					g.preview.Close()
				}
				g.preview = window
				if icon := runningWindowIcon(tray.logo); icon.Size != 0 {
					if err := window.SetIcon(icon); err != nil {
						log.Printf("Set preview window icon: %v", err)
					}
				}
			})
		}
		g.previewImage = func(path string) { openPreview(path, false) }
		g.previewVideo = func(path string) { openPreview(path, true) }
		g.openSettings = tray.openSettings
		g.initializeWorkspace()
		config.Title = tr("Deskitty — 壁纸")
		tray.mainConfig = &config
		if windowState != nil {
			windowState.Configure(&config)
			g.maximized = config.Maximized
		}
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
			config.Icon = runningWindowIcon(tray.logo)
			page := tray.windowPage(&config)
			window, err := ui.OpenWindow(application, config, page)
			if err == nil {
				tray.main = window
			}
			return err
		}
		launch := tray.schedule.preferences.Launch
		if launch == "tray" && tray.item != nil {
			// 维持事件循环，主窗口按需创建。
			keeper, err := application.OpenWindow(trayKeeperConfig(&g.wake, mainWake), new(gfx.Canvas))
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
