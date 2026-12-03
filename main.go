package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type gallery struct {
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
	g.scan(path)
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

func (g *gallery) page(c ui.C) {
	ui.Column(c).Fill().Pad(20).Gap(12).Children(func() {
		ui.Row(c).Items(ui.Center).Gap(12).Children(func() {
			if ui.Button(c, "选择目录…").Clicked() {
				g.requestDirectory()
			}
			ui.Text(c, g.directory).Grow(1).Ellipsis().Muted()
		})
		ui.Row(c).Gap(8).Children(func() {
			for i, label := range []string{"全部", "图片", "视频"} {
				button := ui.Button(c, label)
				if i != g.filter {
					button.Outline()
				}
				if button.Clicked() {
					g.filter = i
				}
			}
			if g.dynamic != nil && ui.Button(c, "停止动态壁纸").Disabled(g.applying).Clicked() {
				g.stopDynamicWallpaper()
			}
		})
		ui.Row(c).Items(ui.Center).Gap(12).Children(func() {
			sortLabel := "大小：从大到小"
			if g.ascending {
				sortLabel = "大小：从小到大"
			}
			if ui.Button(c, sortLabel).Outline().Clicked() {
				g.ascending = !g.ascending
			}
			ui.Text(c, fmt.Sprintf("%d 个素材", len(g.pictures))).Grow(1).Muted()
			ui.Text(c, "卡片大小")
			ui.Slider(c, &g.cardSize).Range(30, 100).Step(10).Width(130).Label("卡片大小")
		})
		if g.status != "" {
			ui.Wrap(c, g.status)
		}
		switch {
		case g.scanning:
			ui.Text(c, "正在扫描目录…").Muted()
		case g.directory == "":
			ui.Text(c, "选择包含图片或视频的目录。").Muted()
		case len(g.pictures) == 0:
			ui.Text(c, "未找到 JPEG、PNG、WebP 或 MP4 文件。").Muted()
		default:
			g.cards(c)
		}
	})
}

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
	set := g.setWallpaper
	if picture.isVideo {
		preview = g.previewVideo
		kind, action = "视频", "设为动态壁纸"
		set = g.setDynamicWallpaper
	}
	card := ui.Column(c).FillWidth().Gap(6).Pad(8).Radius(8).Background(c.Theme().Card)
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
		})
		if ui.Button(c, picture.name).Ghost().FillWidth().Clicked() {
			preview(picture.path)
		}
		label := fmt.Sprintf("%.2f MB", float64(picture.size)/1_000_000)
		if picture.isVideo {
			label = "▶ 视频 · " + label
		}
		if picture.path == g.active {
			label += " · 当前壁纸"
		}
		ui.Text(c, label).Muted()
	})
	if card.Clicked() {
		preview(picture.path)
	}
	ui.ContextMenu(c, card, func(menu *ui.MenuItems) {
		if menu.Item(action).Clicked() {
			set(picture.path)
		}
	})
}

func showImage(c ui.C, bitmap gfx.Bitmap, maxWidth, maxHeight float32) {
	width, height := float32(bitmap.Width), float32(bitmap.Height)
	scale := min(maxWidth/width, maxHeight/height)
	ui.Image(c, bitmap).Width(width * scale).Height(height * scale)
}

func main() {
	showVersion := flag.Bool("version", false, "Print application version")
	directory := flag.String("directory", "", "Open a media directory")
	flag.Parse()
	if *showVersion {
		fmt.Println("Deskitty " + version)
		return
	}
	cleanup, err := initializePlatform()
	if err != nil {
		log.Print(err)
		return
	}
	defer cleanup()
	g := &gallery{cardSize: ui.SliderState{Value: 60}, apply: applyStaticWallpaper}
	config := app.Config{
		Title: "Deskitty — 本地壁纸", Class: "deskitty", Width: 920, Height: 640,
		MinWidth: 460, MinHeight: 420, Invalidator: &g.wake,
		OnClosed: func() {
			g.stopped = true
			g.dynamic.close()
			g.pending.close()
			if g.cancel != nil {
				g.cancel()
			}
			if g.preview != nil {
				g.preview.Close()
			}
		},
	}
	if err := app.RunApplication(func(application *app.Application) error {
		g.application = application
		openPreview := func(path string, open func(*app.Application, string) (*app.Window, error)) {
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
		g.previewImage = func(path string) { openPreview(path, openImagePreview) }
		g.previewVideo = func(path string) { openPreview(path, openVideoPreview) }
		_, err := ui.OpenWindow(application, config, ui.PageConfig{View: g.page})
		if err == nil && *directory != "" {
			g.scan(*directory)
		}
		return err
	}); err != nil {
		log.Print(err)
	}
}
