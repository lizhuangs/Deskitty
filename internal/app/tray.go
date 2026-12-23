package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const minimizeRetryDelay = 50 * time.Millisecond

type desktopTray struct {
	restartPath      string
	logo             string
	logoChoice       string
	showReleaseNotes bool
	logoMessage      string
	version          string
	saved            *windowState
	update           releaseUpdate
	gallery          *gallery
	schedule         wallpaperSchedule
	item             *app.StatusItem
	main, settings   *app.Window
	mainConfig       *app.Config
	theme            windowTheme
	palette          gfx.Theme
	settingsTab      string
	settingsWake     app.Invalidator
	flushProxy       func()
	showMain         func() error
}

func (t *desktopTray) register() {
	application := t.gallery.application
	if t.gallery.library != nil {
		t.logo = knownLogo(t.gallery.library.Settings().Logo)
	}
	if err := syncDesktopLogo(knownLogo(t.logo)); err != nil {
		t.logoMessage = tr("桌面图标同步失败：") + err.Error()
	}
	icon, err := application.AddStatusItem(app.StatusItemConfig{
		Tooltip: "Deskitty",
		Icon:    logoArt(t.logo).tray,
		OnClick: func(click app.StatusClick) {
			if click.Button == gfx.PointerButtonPrimary {
				t.openMain()
			}
		},
		Menu: t.menu,
	})
	if err != nil {
		log.Printf("Create system tray: %v", err)
		return
	}
	t.item = icon
}

func (t *desktopTray) menu() []app.MenuItem {
	application := t.gallery.application
	return []app.MenuItem{
		{Title: tr("显示主窗口"), OnSelect: t.openMain},
		{Title: tr("上一张"), Disabled: !t.gallery.history.canMove(-1), OnSelect: func() { t.schedule.navigate(t.gallery, -1) }},
		{Title: tr("下一张"), OnSelect: func() { t.schedule.navigate(t.gallery, 1) }},
		{Title: tr("设置…"), OnSelect: t.openSettings},
		{Title: tr("重启"), Disabled: t.update.busy, OnSelect: t.restart},
		{Title: tr("检查更新"), OnSelect: func() { t.openAbout(true) }},
		{Title: tr("关于"), OnSelect: func() { t.openAbout(false) }},
		{Separator: true},
		{Title: tr("退出"), OnSelect: application.Quit},
	}
}

func (t *desktopTray) restart() {
	if t.update.busy {
		return
	}
	path, err := os.Executable()
	if err != nil {
		log.Printf("Resolve executable for restart: %v", err)
		return
	}
	t.restartPath = path
	t.gallery.application.Quit()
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

func (t *desktopTray) openAbout(check bool) {
	if t.settingsTab == "高级" && t.flushProxy != nil {
		t.flushProxy()
	}
	t.settingsTab = "关于"
	t.showReleaseNotes = false
	t.openSettings()
	if t.settings != nil {
		if !t.update.busy && (check || t.update.message == "") {
			t.checkRelease()
		}
		t.settingsWake.Invalidate()
	}
}

func (t *desktopTray) openSettings() {
	if t.settings != nil {
		t.settings.Show()
		return
	}
	config := app.Config{
		Title: tr("Deskitty — 设置"), Class: desktopWindowClass, Width: 800, Height: 620,
		Icon:     runningWindowIcon(t.logo),
		MinWidth: 580, MinHeight: 360, Invalidator: &t.settingsWake,
		OnClosed: func() { t.settings = nil; t.flushProxy = nil; t.settingsTab = "" },
	}
	configureWindowAppearance(&config, &t.palette)
	page := t.settingsPage("Deskitty — 设置")
	config.OnDeactivate = func() gfx.EventResult {
		t.flushProxy()
		return gfx.EventResult{}
	}
	config.OnCloseRequest = func(allow func()) {
		t.flushProxy()
		allow()
	}
	window, err := ui.OpenWindow(t.gallery.application, config, page)
	if err != nil {
		log.Printf("Open settings: %v", err)
		return
	}
	t.settings = window
}

func (t *desktopTray) settingsPage(title string) ui.PageConfig {
	var settings appSettings
	if t.gallery != nil && t.gallery.library != nil {
		settings = t.gallery.library.Settings()
	}
	proxy := settings.UpdateProxy
	shortcuts := shortcutEditor{bindings: settings.Shortcuts.normalized(), recording: shortcutNone}
	language := settings.Language
	proxyEnabled := proxy != "" && !settings.UpdateProxyDisabled
	draft := t.schedule.preferences
	observed := draft
	var editor rotationEditor
	diagnosticsEnabled := !draft.DiagnosticsDisabled
	pauseWhenCovered := !draft.KeepPlayingWhenCovered
	enabled := draft.Interval != ""
	if !enabled {
		draft.Interval = "30m"
	}
	intervals := make([]string, 0, len(scheduleIntervals))
	for _, option := range scheduleIntervals[1:] {
		intervals = append(intervals, option.id)
	}
	message := ""
	appliedProxy, appliedEnabled := proxy, proxyEnabled
	t.flushProxy = func() {
		if proxy == appliedProxy && proxyEnabled == appliedEnabled || proxyEnabled && proxy == "" && appliedProxy == "" {
			return
		}
		if err := t.saveProxy(proxy, proxyEnabled); err != nil {
			message = tr("代理设置未生效：") + err.Error()
			proxy, proxyEnabled = appliedProxy, appliedEnabled
		} else {
			appliedProxy, appliedEnabled = proxy, proxyEnabled
			message = ""
		}
		t.settingsWake.Invalidate()
	}
	if t.settingsTab == "" {
		t.settingsTab = "壁纸切换"
	}
	return ui.PageConfig{Theme: &t.palette, View: func(c ui.C) {
		if current := t.schedule.preferences; current != observed {
			draft, observed = current, current
			enabled = current.Interval != ""
			if !enabled {
				draft.Interval = "30m"
			}
			diagnosticsEnabled = !current.DiagnosticsDisabled
			pauseWhenCovered = !current.KeepPlayingWhenCovered
			editor = rotationEditor{}
		}
		proxyFocused := false
		ui.Column(c).Fill().Children(func() {
			windowTitlebar(c, tr(title), nil)
			ui.Row(c).Grow(1).FillWidth().Children(func() {
				t.settingsSidebar(c)
				if t.settingsTab != "快捷键" {
					shortcuts.recording = shortcutNone
					shortcuts.message = ""
				}
				if t.settingsTab == "关于" && t.showReleaseNotes && t.update.tag != "" {
					ui.Column(c).Width(0).Grow(1).FillHeight().Pad(16).Gap(8).Children(func() { t.about(c) })
					return
				}
				ui.Scroll(c.Key(t.settingsTab)).Grow(1).FillWidth().Children(func() {
					if t.settingsTab == "关于" {
						ui.Column(c).FillWidth().MinHeight(c.Bounds().Height - windowTitlebarHeight).Pad(16).Gap(8).Children(func() { t.about(c) })
						return
					}
					ui.Column(c).FillWidth().Pad(18).Gap(12).Children(func() {
						heading := tr(t.settingsTab)
						switch t.settingsTab {
						case "主题":
							heading = tr("外观主题")
						case "语言":
							heading = tr("界面语言")
						case "下载目录":
							heading = tr("壁纸下载目录")
						}
						settingsHeading(c, heading)
						switch t.settingsTab {
						case "快捷键":
							shortcuts.view(c, t)
						case "语言":
							settingsCard(c).FocusGroup(ui.FocusBoth).Gap(4).Children(func() {
								for _, choice := range languageChoices {
									option := ui.Radio(c, &language, choice, languageName(choice)).FillWidth().Height(36).PadX(10).Radius(8)
									settingsChoice(c, option, language == choice)
								}
							})
							if language != settings.Language {
								if err := t.saveLanguage(language); err != nil {
									message = tr("设置未生效：") + err.Error()
									language = settings.Language
								} else {
									settings.Language = language
									message = ""
								}
								t.settingsWake.Invalidate()
							}
						case "下载目录":
							settingsCard(c).Children(func() {
								if t.gallery != nil && t.gallery.downloads != nil {
									ui.Row(c).FillWidth().Pad(10).Radius(8).Gap(10).Items(ui.Center).Background(c.Theme().Muted).Children(func() {
										ui.Icon(c, folderTabIcon).Size(20, 20).Color(c.Theme().Primary)
										ui.Wrap(c, t.gallery.downloads.DownloadDir).Width(0).Grow(1)
									})
									if ui.Button(c, tr("更改目录…")).Radius(8).Transition().Clicked() {
										t.settingsWake.Post(func() {
											if err := t.gallery.chooseDownloadDirectory(); err != nil {
												message = err.Error()
											} else {
												message = ""
											}
											t.settingsWake.Invalidate()
										})
									}
								}
							})
						case "高级":
							settingsCard(c).Children(func() {
								ui.Checkbox(c, &proxyEnabled, tr("启用更新代理"))
								field := ui.TextField(c, &proxy, tr("代理地址"), "http://127.0.0.1:7890").FillWidth().Radius(8).Focus(ui.Look{}.Border(c.Theme().Ring)).Transition().Disabled(!proxyEnabled)
								proxyFocused = proxyEnabled && field.GetF().Focused(field.N())
								ui.Wrap(c, tr("支持 HTTP、HTTPS 和 SOCKS5。离开输入框后用于版本检查和安装包下载。关闭后保留代理地址。")).Muted()
							})
						case "主题":
							t.themePreviews(c)
						case "诊断":
							memoryDiagnosticsSettings(c, &diagnosticsEnabled, &message, t.settingsWake.Post)
						case "壁纸切换":
							settingsCard(c).Children(func() {
								ui.Checkbox(c, &enabled, tr("自动切换壁纸"))
								ui.Row(c).Items(ui.Center).Gap(12).Children(func() {
									ui.Text(c, tr("切换频率")).Width(112).FontSize(13).Muted()
									ui.Select(c, &draft.Interval, intervals, func(id string) string {
										for _, option := range scheduleIntervals {
											if option.id == id {
												return tr(option.label)
											}
										}
										return tr("不启用")
									}).Grow(1).Label(tr("切换频率")).Disabled(!enabled)
								})
								ui.Row(c).Items(ui.Center).Gap(12).Children(func() {
									ui.Text(c, tr("壁纸来源")).Width(112).FontSize(13).Muted()
									ui.Flow(c).Width(0).Grow(1).FocusGroup(ui.FocusBoth).Gap(8).LineGap(6).Children(func() {
										ui.Radio(c, &draft.Source, sourceOnline, tr("在线"))
										ui.Radio(c, &draft.Source, sourceLocal, tr("本地目录"))
										ui.Radio(c, &draft.Source, sourceAll, tr("全部"))
									})
								})
								if draft.Source == sourceLocal && t.gallery != nil && t.gallery.library != nil {
									if draft.Selection != nil && !draft.Selection.Folders {
										ui.Wrap(c, fmt.Sprintf(tr("已选 %d 张壁纸，可在首页的本地目录中更改。"), len(draft.Selection.Paths)))
									} else {
										ui.Wrap(c, rotationSummary(draft))
									}
									ui.Row(c).Gap(4).Children(func() {
										if draft.Selection != nil && ui.Button(c, tr("全部目录")).Outline().Clicked() {
											draft.Selection = nil
											editor = rotationEditor{}
										}
										editor.folderButton(c, t.gallery.library, draft)
									})
									editor.view(c, draft.selectLocalRotation)
								}
								ui.Row(c).Items(ui.Center).Gap(12).Children(func() {
									ui.Text(c, tr("壁纸类型")).Width(112).FontSize(13).Muted()
									ui.Flow(c).Width(0).Grow(1).Gap(10).LineGap(6).Children(func() {
										ui.Checkbox(c, &draft.Dynamic, tr("动态壁纸"))
										ui.Checkbox(c, &draft.Static, tr("静态壁纸"))
									})
								})
								ui.Checkbox(c, &draft.Favorites, tr("包含在线收藏")).Disabled(!draft.includesOnline())
							})
							settingsCard(c).Children(func() {
								label := tr("全屏或最大化窗口遮住桌面时暂停动态壁纸")
								ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Children(func() {
									ui.Checkbox(c, &pauseWhenCovered, "").Label(label)
									if ui.Wrap(c, label).Width(0).Grow(1).Hit(gfx.Item(1), label).Clicked() {
										pauseWhenCovered = !pauseWhenCovered
									}
								})
							})
							settingsCard(c).Children(func() {
								ui.Text(c, tr("启动")).Bold()
								ui.Checkbox(c, &draft.Autostart, tr("登录后自动启动"))
								ui.Row(c).Items(ui.Center).Gap(12).Children(func() {
									ui.Text(c, tr("启动显示方式")).Width(112).FontSize(13).Muted()
									ui.Select(c, &draft.Launch, []string{"", "minimized", "tray"}, func(id string) string {
										switch id {
										case "minimized":
											return tr("最小化")
										case "tray":
											return tr("仅托盘")
										default:
											return tr("正常显示")
										}
									}).Grow(1).Label(tr("启动显示方式"))
								})
							})
						}
					})
				})
			})
			if !proxyFocused {
				t.flushProxy()
			}
			if enabled && t.schedule.preferences.Interval == "" && !draft.Dynamic && !draft.Static && !(draft.includesOnline() && draft.Favorites) {
				draft.Static = true
			}
			if draft.Source == sourceLocal && observed.Source != sourceLocal && !draft.Static && !draft.Dynamic {
				draft.Static = true
			}
			next := draft
			next.DiagnosticsDisabled = !diagnosticsEnabled
			next.KeepPlayingWhenCovered = !pauseWhenCovered
			if !enabled {
				next.Interval = ""
			}
			if next != t.schedule.preferences {
				if err := t.saveWallpaper(next); err != nil {
					message = tr("设置未生效：") + err.Error()
					draft = t.schedule.preferences
					enabled = draft.Interval != ""
					if !enabled {
						draft.Interval = "30m"
					}
					diagnosticsEnabled = !draft.DiagnosticsDisabled
					pauseWhenCovered = !draft.KeepPlayingWhenCovered
				} else {
					draft.Selection = t.schedule.preferences.Selection
					message = ""
				}
				t.settingsWake.Invalidate()
			}
			if message != "" {
				ui.Wrap(c, message).FillWidth()
			}
			observed = t.schedule.preferences
		})
	}}
}

func (t *desktopTray) saveLanguage(language string) error {
	if t.gallery == nil || t.gallery.library == nil {
		return errors.New(tr("设置存储不可用"))
	}
	if err := t.gallery.library.UpdatePreferences(func(s *appSettings) { s.Language = language }); err != nil {
		return err
	}
	setLanguage(language)
	if t.mainConfig != nil {
		t.mainConfig.Title = tr("Deskitty — 壁纸")
	}
	if t.main != nil {
		if err := t.main.SetTitle(tr("Deskitty — 壁纸")); err != nil {
			log.Printf("Update main window title: %v", err)
		}
	}
	if t.settings != nil {
		if err := t.settings.SetTitle(tr("Deskitty — 设置")); err != nil {
			log.Printf("Update settings window title: %v", err)
		}
	}
	t.gallery.wake.Invalidate()
	return nil
}

func (t *desktopTray) saveProxy(proxy string, proxyEnabled bool) error {
	address, err := parseUpdateProxy(proxy)
	if err != nil {
		return err
	}
	if proxyEnabled && address == nil {
		return errors.New(tr("请填写代理地址"))
	}
	proxy = ""
	if address != nil {
		proxy = address.String()
	}
	if t.gallery == nil || t.gallery.library == nil {
		return errors.New(tr("设置存储不可用"))
	}
	return t.gallery.library.UpdatePreferences(func(s *appSettings) {
		s.UpdateProxy = proxy
		s.UpdateProxyDisabled = !proxyEnabled
	})
}

func (t *desktopTray) saveWallpaper(prefs wallpaperPreferences) error {
	if t.gallery == nil || t.gallery.library == nil {
		return errors.New(tr("设置存储不可用"))
	}
	if err := prefs.validate(); err != nil {
		return err
	}
	previous := t.schedule.preferences
	if current, next := previous.Selection, prefs.Selection; current != nil && next != nil &&
		current.Folders == next.Folders && slices.Equal(current.Paths, next.Paths) {
		prefs.Selection = current
	}
	if prefs.Autostart != previous.Autostart {
		if err := setLoginStartup(prefs.Autostart); err != nil {
			return err
		}
	}
	if err := t.gallery.library.UpdatePreferences(func(s *appSettings) {
		s.Wallpaper = prefs
	}); err != nil {
		if prefs.Autostart != previous.Autostart {
			if restoreErr := setLoginStartup(previous.Autostart); restoreErr != nil {
				log.Printf("Restore login startup: %v", restoreErr)
			}
		}
		return err
	}
	t.schedule.preferences = prefs
	setMemoryDiagnosticsEnabled(!prefs.DiagnosticsDisabled)
	sourceChanged := prefs.Selection != previous.Selection || prefs.Source != previous.Source ||
		prefs.Static != previous.Static || prefs.Dynamic != previous.Dynamic
	if sourceChanged {
		t.schedule.remaining = nil
		t.gallery.rotationEditor = rotationEditor{}
	}
	if sourceChanged || prefs.Interval != previous.Interval || prefs.Favorites != previous.Favorites {
		t.schedule.start(t.gallery, false)
	}
	t.gallery.wake.Invalidate()
	t.settingsWake.Invalidate()
	return nil
}
