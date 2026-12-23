package app

import (
	"slices"
	"strconv"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/keymap"
	"github.com/vivaui/viva/ui"
)

type shortcutAction int

// 顺序对应配置文件中的快捷键数组。
const (
	shortcutDownload shortcutAction = iota
	shortcutPreview
	shortcutWallpaper
	shortcutBack
	shortcutCount
	shortcutNone shortcutAction = -1
)

type shortcutBindings [shortcutCount]string

// 空值表示旧配置未指定快捷键，显式清除需与空值区分。
const shortcutDisabled = "disabled"

var defaultShortcuts = shortcutBindings{"Ctrl+D", "Ctrl+P", "Ctrl+Enter", "Esc"}

// 设置页和主窗口共用同一组可识别的按键，避免绑定普通打字键。
var shortcutChoices = func() map[string]keymap.Chord {
	choices := make(map[string]keymap.Chord)
	add := func(mod gfx.Modifiers, name string) {
		if chord, ok := keymap.Parse(mod, name); ok {
			choices[chord.Label()] = chord
		}
	}
	add(0, "escape")
	for i := 1; i <= 12; i++ {
		add(0, "f"+strconv.Itoa(i))
	}
	for _, mod := range []gfx.Modifiers{ui.Ctrl, ui.Ctrl | ui.Shift} {
		add(mod, "enter")
		for _, key := range "abcdefghijklmnopqrstuvwxyz0123456789" {
			add(mod, string(key))
		}
	}
	return choices
}()

func (b shortcutBindings) normalized() shortcutBindings {
	for i, name := range b {
		if name == shortcutDisabled {
			continue
		}
		if _, ok := shortcutChoices[name]; !ok || slices.Contains(b[:i], name) {
			return defaultShortcuts
		}
	}
	return b
}

func (g *gallery) workspaceShortcuts(c ui.C) {
	typing := !g.searchBox.field.ID.IsZero() && c.Canvas().Focused() == g.searchBox.field.ID
	if typing || g.picking || g.infoDialog != nil || g.deleteOpen || g.displayOpen || g.directoryPickerOpen {
		return
	}
	for i, name := range g.shortcuts.normalized() {
		if name == shortcutDisabled {
			continue
		}
		chord := shortcutChoices[name]
		if ui.Shortcut(c.Key(name), chord.Modifiers, chord.Name()) {
			g.runShortcut(shortcutAction(i))
			return
		}
	}
}

var keyboardIcon = gfx.Icon{ViewBox: 24, Stroke: 1.7, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
	gfx.MoveTo(2, 5), gfx.LineTo(22, 5), gfx.LineTo(22, 19), gfx.LineTo(2, 19), gfx.ClosePath(),
	gfx.MoveTo(6, 9), gfx.LineTo(7, 9), gfx.MoveTo(11, 9), gfx.LineTo(13, 9), gfx.MoveTo(17, 9), gfx.LineTo(18, 9),
	gfx.MoveTo(7, 15), gfx.LineTo(17, 15),
}}

type shortcutEditor struct {
	bindings  shortcutBindings
	recording shortcutAction
	message   string
}

func (e *shortcutEditor) save(t *desktopTray, next shortcutBindings) {
	g := t.gallery
	if g == nil || g.library == nil {
		e.message = tr("设置存储不可用")
		return
	}
	if err := g.library.UpdatePreferences(func(s *appSettings) { s.Shortcuts = next }); err != nil {
		e.message = tr("设置未生效：") + err.Error()
		return
	}
	g.shortcuts, e.bindings = next, next
	e.recording, e.message = shortcutNone, ""
	g.wake.Invalidate()
}

func (e *shortcutEditor) view(c ui.C, t *desktopTray) {
	if e.recording != shortcutNone && (ui.Shortcut(c, 0, "backspace") || ui.Shortcut(c, 0, "delete")) {
		next := e.bindings
		next[e.recording] = shortcutDisabled
		e.save(t, next)
	} else if e.recording != shortcutNone {
		for name, chord := range shortcutChoices {
			if !ui.Shortcut(c.Key(name), chord.Modifiers, chord.Name()) {
				continue
			}
			next := e.bindings
			next[e.recording] = name
			if next.normalized() != next {
				e.message = tr("快捷键已被占用，请换一个。")
			} else {
				e.save(t, next)
			}
			break
		}
	}
	settingsCard(c).Pad(10).Gap(6).Children(func() {
		for i, label := range []string{tr("下载"), tr("预览"), tr("设为壁纸"), tr("详情页返回")} {
			ui.Row(c).FillWidth().Items(ui.Center).Gap(6).Children(func() {
				ui.Wrap(c, label).Width(0).Grow(1)
				active := e.recording == shortcutAction(i)
				text := e.bindings[i]
				if active {
					text = tr("取消")
				} else if text == shortcutDisabled {
					text = tr("未绑定")
				}
				button := ui.Button(c.Key(label), text).Width(148).Height(32).Radius(8)
				if !active {
					button.Outline()
				}
				if button.Clicked() {
					e.message = ""
					e.recording = shortcutAction(i)
					if active {
						e.recording = shortcutNone
					}
				}
			})
		}
	})
	if e.message != "" {
		ui.Wrap(c, e.message).FillWidth()
	}
	if e.recording == shortcutNone {
		ui.Wrap(c, tr("点击快捷键后，按新组合修改，按 Backspace 或 Del 清除。")).FillWidth().Muted()
	} else {
		ui.Wrap(c, tr("按 Backspace 或 Del 清除当前快捷键。")).FillWidth()
		ui.Wrap(c, tr("请按 Esc、F1–F12，或 Ctrl / Ctrl+Shift 加字母、数字或 Enter。")).FillWidth()
	}
	if ui.Button(c, tr("恢复默认快捷键")).Radius(8).Clicked() {
		e.save(t, defaultShortcuts)
	}
}
