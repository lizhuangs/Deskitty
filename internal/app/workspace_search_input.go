package app

import (
	"context"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
)

type searchInput struct {
	field       ui.Field
	editor      *text.Editor
	observed    string
	suggestions []string
	cancel      context.CancelFunc
	timer       *time.Timer
}

const suggestionDelay = 300 * time.Millisecond

var searchClearIcon = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound,
	Commands: []gfx.PathCommand{gfx.MoveTo(6, 6), gfx.LineTo(18, 18), gfx.MoveTo(18, 6), gfx.LineTo(6, 18)},
}

var searchIcon = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(17, 10), gfx.CubicTo(17, 14, 14, 17, 10, 17), gfx.CubicTo(6, 17, 3, 14, 3, 10),
		gfx.CubicTo(3, 6, 6, 3, 10, 3), gfx.CubicTo(14, 3, 17, 6, 17, 10), gfx.ClosePath(),
		gfx.MoveTo(15, 15), gfx.LineTo(21, 21),
	},
}

func (s *searchInput) dismiss() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.suggestions = nil
}

func (g *gallery) clearSearchInput() {
	s := &g.searchBox
	s.dismiss()
	if s.editor != nil {
		s.field.SetText("")
	}
	s.observed = ""
}

func (g *gallery) submitSearchText(value string) {
	query := strings.TrimSpace(value)
	if query == "" {
		return
	}
	s := &g.searchBox
	s.dismiss()
	s.field.SetText(query)
	s.observed = query
	g.startSearch(query)
}

func (g *gallery) updateSuggestions(query string) {
	s := &g.searchBox
	if s.observed == query {
		return
	}
	s.dismiss()
	s.observed = query
	if query == "" || g.client == nil {
		return
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	s.cancel = cancel
	client := g.client
	s.timer = time.AfterFunc(suggestionDelay, func() {
		if ctx.Err() != nil {
			return
		}
		items, err := client.suggest(ctx, query)
		if err != nil || ctx.Err() != nil {
			return
		}
		g.post(func() {
			if ctx.Err() == nil {
				s.suggestions = items[:min(len(items), 5)]
			}
		})
	})
}

func (g *gallery) searchInputBar(c ui.C, width float32) {
	border := c.Theme().Muted
	if g.searchBox.field.ID != (gfx.ID{}) && c.Canvas().Focused() == g.searchBox.field.ID {
		border = workspaceAccent(c.Theme())
	}
	ui.Row(c).Width(width).Radius(18).PadX(3).Items(ui.Center).
		Background(c.Theme().Muted).Border(1, border).Children(func() {
		g.searchControls(c, width)
	})
}

func (g *gallery) searchControls(c ui.C, width float32) {
	s := &g.searchBox
	if s.editor == nil {
		s.editor = text.NewEditor("")
		s.field.Bind(s.editor)
	}
	placeholder := tr("搜索想要的壁纸")
	if c.Canvas().TextWidth(placeholder, 14) > width-64 {
		placeholder = tr("搜索")
	}
	field := ui.TextField(c.Key("wallpaper-search"), &s.field, tr("壁纸搜索"), placeholder).
		Width(0).Grow(1).Radius(16).Background(c.Theme().Muted).Border(0, c.Theme().Muted).Shadow(gfx.ShadowNone)
	value := s.field.Text()
	_, composing := s.editor.Composition()
	if value != "" {
		field.Action(searchClearIcon, tr("清除搜索"))
	}
	if field.ActionClicked() {
		g.clearSearchInput()
		value, composing = "", false
	}
	// 输入法候选尚未确认时，保留编辑器的组词过程，不发送拼音或提交搜索。
	if composing {
		s.dismiss()
		s.observed = ""
	} else if c.Canvas().Focused() == s.field.ID {
		g.updateSuggestions(strings.TrimSpace(value))
	}
	enter := field.Submitted()
	clicked := ui.Button(c, tr("搜索")).IconOnly().Icon(searchIcon).Ghost().Size(30, 30).Radius(15).Disabled(strings.TrimSpace(value) == "" || composing).Clicked()
	if !composing && (enter || clicked) {
		g.submitSearchText(value)
	}
}

func (g *gallery) searchSuggestions(c ui.C) {
	s := &g.searchBox
	keep := c.Canvas().Focused() == s.field.ID
	if len(s.suggestions) == 0 {
		if !keep && s.cancel != nil {
			s.dismiss()
			s.observed = ""
		}
		return
	}
	ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
		ui.Column(c.Key("search-suggestions")).Width(min(float32(310), c.Bounds().Width-40)).Radius(8).Pad(4).Background(c.Theme().Card).Children(func() {
			for _, item := range s.suggestions {
				button := ui.Button(c.Key(item), item).Ghost().FillWidth()
				id := button.N().ID
				keep = keep || c.Canvas().Focused() == id || c.Canvas().Pressed() == id
				if button.Clicked() {
					g.submitSearchText(item)
					return
				}
			}
		})
	})
	if !keep && s.cancel != nil {
		s.dismiss()
		s.observed = ""
	}
}
