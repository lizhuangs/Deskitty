package app

import (
	"fmt"
	"sort"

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
	gridGap                 = 14
	minCardSize             = 30
	maxCardSize             = 240
	maxOnlineGridColumns    = 15
	workspaceScrollbarWidth = 7
)

func cardWidth(size float32) float32 {
	return 140 + (size-minCardSize)*6
}

func (g *gallery) setMaximized(maximized bool) {
	g.maximized = maximized
	g.wake.Invalidate()
}

func (g *gallery) columnPreference() *int {
	if g.maximized || g.fullscreen {
		return &g.gridPrefs.Maximized
	}
	return &g.gridPrefs.Normal
}

func recommendedColumns(width float32) int {
	switch {
	case width < 500:
		return 1
	case width < 900:
		return 2
	case width < 1200:
		return 3
	case width < 1600:
		return 4
	case width < 2200:
		return 5
	default:
		return 6
	}
}

func (g *gallery) onlineColumns(width float32) (columns, least, most int) {
	available := onlineGridWidth(width)
	most = min(maxOnlineGridColumns, max(1, int((available+gridGap)/(cardWidth(minCardSize)+gridGap))))
	least = min(most, max(1, int((available+gridGap)/(cardWidth(maxCardSize)+gridGap))))
	columns = *g.columnPreference()
	if columns <= 0 {
		columns = recommendedColumns(width)
	}
	// 窗口临时变窄时只限制显示列数，不改写用户偏好。
	return min(most, max(least, columns)), least, most
}

func (g *gallery) sizeSlider(c ui.C) {
	label := tr("卡片大小")
	if g.tab == 0 && g.searchPage == nil {
		ui.Text(c, label)
		ui.Slider(c, &g.cardSize).Range(minCardSize, maxCardSize).Label(label).FillWidth()
		return
	}

	// 在线网格会铺满整行，按列数均分滑轨，避免大图端大片区间没有变化。
	columns, least, most := g.onlineColumns(c.Bounds().Width)
	ui.Row(c).FillWidth().Children(func() {
		ui.Text(c, label)
		ui.Spacer(c).Grow(1)
		ui.Text(c, fmt.Sprintf(tr("%d 列"), columns)).Muted()
	})
	slider := ui.Slider(c, &g.gridSlider).Range(0, float32(most-least)).Step(1).Label(label).FillWidth().Disabled(most == least)
	if slider.Changed() {
		*g.columnPreference() = most - int(g.gridSlider.Value)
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

func onlineGridWidth(width float32) float32 {
	// 左右各留 20 像素页面边距，右侧滚动条与内容之间留 4 像素间隙。
	return max(1, width-40-workspaceScrollbarWidth-4)
}

func (g *gallery) gridDimensions(c ui.C) (int, float32) {
	available := onlineGridWidth(c.Bounds().Width)
	if g.tab != 0 || g.searchPage != nil {
		columns, _, _ := g.onlineColumns(c.Bounds().Width)
		return columns, (available - float32(columns-1)*gridGap) / float32(columns)
	}
	width := min(cardWidth(g.cardSize.Value), available)
	return max(1, int((c.Bounds().Width-40)/(width+gridGap))), width
}

type gridLayout struct {
	columns, headers, groups, rows int
	width                          float32
}

func newGridLayout(count, columns int, width float32, header, collection bool) gridLayout {
	l := gridLayout{columns: columns, width: width}
	if header {
		l.headers = 1
	}
	if (header || collection) && columns >= 3 {
		l.groups = count / (3*columns - 3)
		count %= 3*columns - 3
	}
	l.rows = l.headers + 2*l.groups + (count+columns-1)/columns
	return l
}

// 混排每组有一行普通卡片和一行大小图，尾部不足一组时恢复普通行。
func (l gridLayout) firstItem(row int) int {
	row -= l.headers
	groups := min(row/2, l.groups)
	return groups*(3*l.columns-3) + (row-2*groups)*l.columns
}

func (l gridLayout) itemRow(item int) int {
	return sort.Search(l.rows, func(row int) bool { return l.firstItem(row) > item }) - 1
}

func (l gridLayout) lowerCard(row, item int) bool {
	index := row - l.headers
	if index < 0 || index >= 2*l.groups || index%2 == 0 {
		return false
	}
	slot := item - l.firstItem(row)
	// 大图交替放在左端和右端，去掉它后，奇数位是下方的小图。
	if index/2%2 == 1 {
		slot--
	}
	return slot >= 0 && slot%2 == 1
}

type gridPosition struct {
	layout   gridLayout
	offset   float32
	viewport float32
	anchor   int
	anchored bool
	alignEnd bool
}

func (p *gridPosition) reflow(state *ui.ListState, next gridLayout, count int) bool {
	old := p.layout
	p.layout = next
	if old.columns == 0 || old.headers != next.headers || count == 0 {
		p.anchored = false
		return false
	}
	if old.columns == next.columns && old.width == next.width {
		return false
	}
	if !p.anchored {
		// Visible 包含预渲染行，用行顶坐标跳过视口上方的行。
		row, last := state.Visible()
		for row < last && state.RowOffset(row+1) <= p.offset+0.5 {
			row++
		}
		if p.offset <= 0 || row < old.headers || row > last {
			return false
		}
		p.anchor = old.firstItem(row)
		if old.lowerCard(row, p.anchor+1) && p.offset-state.RowOffset(row) >= old.width*9/16 {
			p.anchor++
		}
		p.anchored = true
	}
	// 连续缩放时复用最初的素材序号，避免每次向行首取整而逐渐漂移。
	item := min(p.anchor, count-1)
	row := next.itemRow(item)
	p.alignEnd = next.lowerCard(row, item) && (2*next.width+gridGap)*9/16+gridGap > p.viewport
	if p.alignEnd {
		state.ScrollTo(row, ui.ListEnd)
	} else {
		state.ScrollTo(row, ui.ListStart)
	}
	return true
}

func (g *gallery) gridWithHeader(c ui.C, state *ui.ListState, count int, header func(ui.C), render func(ui.C, int, float32)) int {
	columns, width := g.gridDimensions(c)
	collection := g.searchPage != nil && state == &g.searchPage.list && g.searchPage.tagID != 0
	layout := newGridLayout(count, columns, width, header != nil, collection)
	rows := layout.rows
	if g.gridPositions == nil {
		g.gridPositions = make(map[*ui.ListState]gridPosition)
	}
	position := g.gridPositions[state]
	reflow := position.reflow(state, layout, count)
	ui.Column(c.Key(fmt.Sprintf("gallery-grid-%d-%t", g.tab, g.feeds[g.tab].favoritesOnly))).Grow(1).FillWidth().Children(func() {
		area := ui.List(c, state, rows, func(row ui.ListRow) {
			index := row.Index
			if header != nil {
				if index == 0 {
					row.Element.PadBottom(gridGap).Children(func() { header(row.C) })
					return
				}
				index--
			}
			row.Element.Gap(gridGap).PadBottom(gridGap).Children(func() {
				start := layout.firstItem(row.Index)
				if index < 2*layout.groups && index%2 == 1 {
					renderDiscoveryGroup(row.C, start, columns, width, index/2%2 == 1, render)
					return
				}
				for i := start; i < min(count, start+columns); i++ {
					render(row.C, i, width)
				}
			})
		}).Grow(1).FillWidth().AlwaysScrollbars().ScrollbarSize(workspaceScrollbarWidth).ScrollbarLabels(tr("素材列表滚动条"), "")
		scroll := area.ScrollState()
		position.viewport = scroll.Viewport
		if g.lastGrid != state && !reflow {
			scroll.ScrollTo(position.offset)
			g.post(func() {})
		} else {
			if position.anchored && !reflow && scroll.Offset != position.offset {
				row := layout.itemRow(position.anchor)
				target := state.RowOffset(row)
				if position.alignEnd {
					target = state.RowOffset(row+1) - scroll.Viewport
				}
				target = min(scroll.Max(), max(0, target))
				if scroll.Offset < target-1 || scroll.Offset > target+1 {
					position.anchored = false
				}
			}
			position.offset = scroll.Offset
		}
		g.lastGrid = state
		g.gridPositions[state] = position
		if area.ScrollState().Offset > 0 {
			if ui.Button(c, tr("回到顶部")).IconOnly().Icon(backToTopIcon).Tooltip(tr("回到顶部")).Size(42, 42).Radius(21).Absolute().Right(22).Bottom(16).Clicked() {
				state.ScrollTo(0, ui.ListStart)
				area.ScrollState().ScrollTo(0)
				delete(g.gridPositions, state)
				g.post(func() {})
			}
		}
	})
	return rows
}

func renderDiscoveryGroup(c ui.C, start, columns int, width float32, largeFirst bool, render func(ui.C, int, float32)) {
	largeWidth := width*2 + gridGap
	if largeFirst {
		render(c, start, largeWidth)
		start++
	}
	for range columns - 2 {
		// 封面固定为 16:9，两张小图加间距后与大图等高。
		ui.Column(c).Width(width).Gap(gridGap * 9.0 / 16).Children(func() {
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
		workspaceEmpty(c, folderTabIcon, tr("没有匹配的素材。"))
		return
	}
	g.grid(c, &g.localList, len(visible), func(c ui.C, index int, width float32) {
		g.localPictureCard(c, visible[index], width)
	})
}

func localThumbnailKey(p picture) string { return fmt.Sprintf("%s:%d:%d", p.path, p.size, p.modified) }

func (g *gallery) localPictureCard(c ui.C, p picture, width float32) {
	if g.thumbContext != nil {
		key := localThumbnailKey(p)
		g.scheduleThumbnail(thumbnailJob{key: key, path: p.path, video: p.isVideo, limit: thumbnailLimit(width * c.Canvas().PixelScale())})
	}
	g.card(c, g.cardIndex(p.path), p, width)
}
