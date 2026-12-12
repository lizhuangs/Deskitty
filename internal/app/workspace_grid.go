package app

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var backToTopIcon = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{
		gfx.MoveTo(12, 19), gfx.LineTo(12, 5),
		gfx.MoveTo(5, 12), gfx.LineTo(12, 5), gfx.LineTo(19, 12),
	},
}

const (
	minCardSize             = 30
	maxCardSize             = 240
	workspaceScrollbarWidth = 7
)

func cardWidth(size float32) float32 {
	return 140 + (size-minCardSize)*6
}

func gridColumns(available, size float32) int {
	return max(1, int((available+10)/(cardWidth(size)+10)))
}

func gridCardSize(available float32, columns int) float32 {
	if columns >= gridColumns(available, minCardSize) {
		return minCardSize
	}
	if columns <= gridColumns(available, maxCardSize) {
		return maxCardSize
	}
	// 取当前列数对应区间的中点，避免浮点舍入导致少排一列。
	return minCardSize + ((available+10)/(float32(columns)+0.5)-150)/6
}

func (g *gallery) sizeSlider(c ui.C) {
	label := tr("卡片大小")
	if g.tab == 0 && g.searchPage == nil {
		ui.Text(c, label)
		ui.Slider(c, &g.cardSize).Range(minCardSize, maxCardSize).Label(label).FillWidth()
		return
	}

	// 在线网格会铺满整行，按列数均分滑轨，避免大图端大片区间没有变化。
	available := onlineGridWidth(c)
	most, least := gridColumns(available, minCardSize), gridColumns(available, maxCardSize)
	columns := gridColumns(available, g.cardSize.Value)
	ui.Row(c).FillWidth().Children(func() {
		ui.Text(c, label)
		ui.Spacer(c).Grow(1)
		ui.Text(c, fmt.Sprintf(tr("%d 列"), columns)).Muted()
	})
	slider := ui.Slider(c, &g.gridSlider).Range(0, float32(most-least)).Step(1).Label(label).FillWidth().Disabled(most == least)
	if slider.Changed() {
		// 仍按原有尺寸单位保存，换屏后可以按目标宽度重新排版。
		g.cardSize.Value = gridCardSize(available, most-int(g.gridSlider.Value))
	} else {
		g.gridSlider.Value = float32(most - columns)
	}
}

func (g *gallery) cardIndex(key string) int {
	if g.cardIDs == nil {
		g.cardIDs = make(map[string]int)
	}
	if id, ok := g.cardIDs[key]; ok {
		return id
	}
	id := len(g.cardIDs) + 1
	g.cardIDs[key] = id
	return id
}

func (g *gallery) grid(c ui.C, state *ui.ListState, count int, render func(ui.C, int, float32)) int {
	return g.gridWithHeader(c, state, count, nil, render)
}

func onlineGridWidth(c ui.C) float32 {
	// 左右各留 20 像素页面边距，右侧滚动条与内容之间留 4 像素间隙。
	return max(1, c.Bounds().Width-40-workspaceScrollbarWidth-4)
}

func (g *gallery) gridDimensions(c ui.C) (int, float32) {
	width := min(cardWidth(g.cardSize.Value), onlineGridWidth(c))
	columns := max(1, int((c.Bounds().Width-40)/(width+10)))
	if g.tab != 0 || g.searchPage != nil {
		available := onlineGridWidth(c)
		columns = gridColumns(available, g.cardSize.Value)
		width = (available - float32(columns-1)*10) / float32(columns)
	}
	return columns, width
}

func (g *gallery) gridWithHeader(c ui.C, state *ui.ListState, count int, header func(ui.C), render func(ui.C, int, float32)) int {
	columns, width := g.gridDimensions(c)
	rows := (count + columns - 1) / columns
	collection := g.searchPage != nil && state == &g.searchPage.list && g.searchPage.tagID != 0
	mixed := (header != nil || collection) && columns >= 3
	// 一个循环包含一行普通卡片，以及一块双列大图和若干列上下叠放的小图。
	group := 3*columns - 3
	if mixed {
		tail := count % group
		rows = 2*(count/group) + (tail+columns-1)/columns
	}
	if header != nil {
		rows++
	}
	ui.Column(c.Key(fmt.Sprintf("gallery-grid-%d-%t", g.tab, g.feeds[g.tab].favoritesOnly))).Grow(1).FillWidth().Children(func() {
		area := ui.List(c, state, rows, func(row ui.ListRow) {
			index := row.Index
			if header != nil {
				if index == 0 {
					row.Element.PadBottom(10).Children(func() { header(row.C) })
					return
				}
				index--
			}
			row.Element.Gap(10).PadBottom(10).Children(func() {
				start := index * columns
				if mixed {
					fullRows := 2 * (count / group)
					if index >= fullRows {
						start = count/group*group + (index-fullRows)*columns
					} else {
						start = index / 2 * group
						if index%2 == 1 {
							renderDiscoveryGroup(row.C, start+columns, columns, width, index/2%2 == 1, render)
							return
						}
					}
				}
				for i := start; i < min(count, start+columns); i++ {
					render(row.C, i, width)
				}
			})
		}).Grow(1).FillWidth().AlwaysScrollbars().ScrollbarSize(workspaceScrollbarWidth).ScrollbarLabels(tr("素材列表滚动条"), "")
		if g.scrollOffsets == nil {
			g.scrollOffsets = make(map[*ui.ListState]float32)
		}
		if g.lastGrid != state {
			area.ScrollState().ScrollTo(g.scrollOffsets[state])
			g.lastGrid = state
			g.post(func() {})
		} else {
			g.scrollOffsets[state] = area.ScrollState().Offset
		}
		if area.ScrollState().Offset > 0 {
			if ui.Button(c, tr("回到顶部")).IconOnly().Icon(backToTopIcon).Tooltip(tr("回到顶部")).Size(42, 42).Radius(21).Absolute().Right(22).Bottom(16).Clicked() {
				state.ScrollTo(0, ui.ListStart)
				area.ScrollState().ScrollTo(0)
				g.scrollOffsets[state] = 0
				g.post(func() {})
			}
		}
	})
	return rows
}

func renderDiscoveryGroup(c ui.C, start, columns int, width float32, largeFirst bool, render func(ui.C, int, float32)) {
	largeWidth := width*2 + 10
	if largeFirst {
		render(c, start, largeWidth)
		start++
	}
	for range columns - 2 {
		// 封面固定为 16:9，两张小图加间距后与大图等高。
		ui.Column(c).Width(width).Gap(10 * 9.0 / 16).Children(func() {
			render(c, start, width)
			render(c, start+1, width)
		})
		start += 2
	}
	if !largeFirst {
		render(c, start, largeWidth)
	}
}

func (g *gallery) localCards(c ui.C) {
	visible := make([]picture, 0, len(g.pictures))
	for i := range g.pictures {
		index := i
		if g.ascending {
			index = len(g.pictures) - 1 - i
		}
		if p := g.pictures[index]; g.matches(p) {
			visible = append(visible, p)
		}
	}
	if len(visible) == 0 {
		ui.Text(c, tr("没有匹配的素材。")).Muted()
		return
	}
	g.grid(c, &g.localList, len(visible), func(c ui.C, index int, width float32) {
		g.localPictureCard(c, visible[index], width)
	})
}

func (g *gallery) localPictureCard(c ui.C, p picture, width float32) {
	g.card(c, g.cardIndex(p.path), p, width)
	if g.thumbJobs != nil {
		key := fmt.Sprintf("%s:%d:%d", p.path, p.size, p.modified)
		g.scheduleThumbnail(thumbnailJob{key: key, path: p.path, video: p.isVideo})
	}
}
