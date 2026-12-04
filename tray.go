package main

import (
	"errors"
	"log"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const minimizeRetryDelay = 50 * time.Millisecond

type desktopTray struct {
	gallery        *gallery
	schedule       wallpaperSchedule
	item           *app.StatusItem
	main, settings *app.Window
	theme          windowTheme
	palette        gfx.Theme
	settingsWake   app.Invalidator
	showMain       func() error
}

func (t *desktopTray) register() {
	application := t.gallery.application
	icon, err := application.AddStatusItem(app.StatusItemConfig{
		Tooltip: "Deskitty",
		Icon:    trayIcon(),
		OnClick: func(click app.StatusClick) {
			if click.Button == gfx.PointerButtonPrimary {
				t.openMain()
			}
		},
		Menu: func() []app.MenuItem {
			return []app.MenuItem{
				{Title: "显示主窗口", OnSelect: t.openMain},
				{Title: "设置…", OnSelect: t.openSettings},
				{Separator: true},
				{Title: "退出", OnSelect: application.Quit},
			}
		},
	})
	if err != nil {
		log.Printf("Create system tray: %v", err)
		return
	}
	t.item = icon
}

func trayIcon() app.StatusIcon {
	const size = 32
	pixels := make([]byte, size*size*4)
	for y := 4; y < 28; y++ {
		for x := 3; x < 29; x++ {
			color := [4]byte{39, 94, 172, 255}
			if y > 24-x/2 && y > 9+x/3 {
				color = [4]byte{126, 219, 190, 255}
			}
			if (x-22)*(x-22)+(y-11)*(y-11) <= 9 {
				color = [4]byte{255, 222, 145, 255}
			}
			copy(pixels[(y*size+x)*4:], color[:])
		}
	}
	return app.StatusIcon{Size: size, RGBA: pixels}
}

func (t *desktopTray) openMain() {
	if t.main != nil {
		t.main.Show()
		return
	}
	if err := t.showMain(); err != nil {
		log.Printf("Open main window: %v", err)
		return
	}
	t.main.Show()
}

func (t *desktopTray) minimizeAtStartup(title string, attempts int) {
	if !t.gallery.stopped && t.main != nil && !t.main.Closed() && !t.main.Hidden() &&
		!minimizeMainWindow(title) && attempts > 1 {
		t.gallery.application.PostAfter(minimizeRetryDelay, func() {
			t.minimizeAtStartup(title, attempts-1)
		})
	}
}

func (t *desktopTray) openSettings() {
	if t.settings != nil {
		t.settings.Show()
		return
	}
	draft := t.schedule.preferences
	enabled := draft.Interval != ""
	if !enabled {
		draft.Interval = "30m"
	}
	intervals := make([]string, 0, len(scheduleIntervals))
	for _, option := range scheduleIntervals[1:] {
		intervals = append(intervals, option.id)
	}
	message := ""
	config := app.Config{
		Title: "Deskitty — 设置", Class: "deskitty", Width: 470, Height: 500,
		MinWidth: 420, MinHeight: 480, Invalidator: &t.settingsWake,
		OnClosed: func() { t.settings = nil },
	}
	configureWindowAppearance(&config, &t.palette)
	window, err := ui.OpenWindow(t.gallery.application, config, ui.PageConfig{Theme: &t.palette, View: func(c ui.C) {
		ui.Column(c).Fill().Children(func() {
			windowTitlebar(c, config.Title, nil)
			ui.Column(c).Fill().Pad(20).Gap(12).Children(func() {
				ui.Checkbox(c, &enabled, "自动切换壁纸")
				ui.Select(c, &draft.Interval, intervals, func(id string) string {
					for _, option := range scheduleIntervals {
						if option.id == id {
							return option.label
						}
					}
					return "关闭"
				}).Label("切换频率").Disabled(!enabled)
				ui.Text(c, "壁纸来源")
				ui.Row(c).FocusGroup(ui.FocusBoth).Gap(12).Disabled(!enabled).Children(func() {
					ui.Radio(c, &draft.Source, sourceOnline, "在线")
					ui.Radio(c, &draft.Source, sourceLocal, "本地目录")
					ui.Radio(c, &draft.Source, sourceAll, "全部")
				})
				ui.Text(c, "壁纸类型")
				ui.Row(c).Gap(12).Children(func() {
					ui.Checkbox(c, &draft.Dynamic, "动态壁纸").Disabled(!enabled)
					ui.Checkbox(c, &draft.Static, "静态壁纸").Disabled(!enabled)
				})
				ui.Checkbox(c, &draft.Favorites, "包含在线收藏").Disabled(!enabled || !draft.includesOnline())
				ui.Text(c, "启动")
				ui.Checkbox(c, &draft.Autostart, "登录后自动启动")
				ui.Select(c, &draft.Launch, []string{"", "minimized", "tray"}, func(id string) string {
					switch id {
					case "minimized":
						return "最小化"
					case "tray":
						return "仅托盘"
					default:
						return "正常显示"
					}
				}).Label("启动显示方式")
				if message != "" {
					ui.Wrap(c, message)
				}
				if ui.Button(c, "保存").Clicked() {
					next := draft
					if !enabled {
						next.Interval = ""
					}
					t.gallery.application.Post(func() {
						if err := t.save(next); err != nil {
							message = "保存失败：" + err.Error()
							t.settingsWake.Invalidate()
						} else if t.settings != nil {
							t.settings.Close()
						}
					})
				}
			})
		})
	}})
	if err != nil {
		log.Printf("Open settings: %v", err)
		return
	}
	t.settings = window
}

func (t *desktopTray) save(prefs wallpaperPreferences) error {
	if t.gallery.library == nil {
		return errors.New("设置存储不可用")
	}
	if err := prefs.validate(); err != nil {
		return err
	}
	previous := t.schedule.preferences
	if prefs.Autostart != previous.Autostart {
		if err := setLoginStartup(prefs.Autostart); err != nil {
			return err
		}
	}
	if err := t.gallery.library.UpdatePreferences(func(s *appSettings) { s.Wallpaper = prefs }); err != nil {
		if prefs.Autostart != previous.Autostart {
			if restoreErr := setLoginStartup(previous.Autostart); restoreErr != nil {
				log.Printf("Restore login startup: %v", restoreErr)
			}
		}
		return err
	}
	t.schedule.preferences = prefs
	t.schedule.start(t.gallery, false)
	return nil
}
