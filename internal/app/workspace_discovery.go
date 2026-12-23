package app

import (
	"fmt"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

type discoveryHome struct {
	started, fullRank   bool
	useFeedHeroes       bool
	pending, rank, hero int
	expandedRankCard    int
	nextHero            time.Duration
	categories          []browseCategory
	heroes              []OnlineItem
	ranks               [2][]OnlineItem
	rankLists           [2]ui.ListState
	rankErrors          [2]string
	categoryError       string
}

func (h *discoveryHome) currentRank() []OnlineItem { return h.ranks[h.rank] }

// wallpaperCover 在目标尺寸内居中裁切封面，并保持原图比例。
func wallpaperCover(c ui.C, bitmap gfx.Bitmap, width, height float32) {
	wallpaperCoverZoom(c, bitmap, width, height, 1)
}

func wallpaperCoverZoom(c ui.C, bitmap gfx.Bitmap, width, height, zoom float32) {
	if bitmap.Width <= 0 || bitmap.Height <= 0 || width <= 0 || height <= 0 {
		return
	}
	sourceWidth, sourceHeight := float32(bitmap.Width), float32(bitmap.Height)
	scale := max(width/sourceWidth, height/sourceHeight) * zoom
	w, h := sourceWidth*scale, sourceHeight*scale
	ui.Column(c).Size(width, height).Clip().Children(func() {
		ui.Image(c, bitmap).Absolute().Size(w, h).Left((width - w) / 2).Top((height - h) / 2)
	})
}

func (g *gallery) loadDiscovery(tab int, refresh bool) {
	h := &g.feeds[tab].discovery
	if g.client == nil || h.pending != 0 || (h.started && !refresh) {
		return
	}
	if !h.started {
		h.rank = 1
	}
	h.started = true
	h.pending = 4
	ctx := g.lifetime
	go func() {
		categories, err := g.client.categories(ctx, tab)
		g.post(func() {
			h.pending--
			h.categoryError = ""
			if err != nil {
				h.categoryError = tr("分类加载失败")
				return
			}
			h.categories = categories
		})
	}()
	go func() {
		items, err := g.client.heroes(ctx, tab)
		g.post(func() {
			h.pending--
			if err == nil {
				h.heroes = items
				h.useFeedHeroes = len(items) == 0
				h.hero = 0
				h.nextHero = 0
			}
		})
	}()
	for rank := range h.ranks {
		go func() {
			items, err := g.client.rank(ctx, tab, rank == 1)
			g.post(func() {
				h.pending--
				h.rankErrors[rank] = ""
				if err != nil {
					h.rankErrors[rank] = tr("榜单加载失败")
					return
				}
				h.ranks[rank] = items
			})
		}()
	}
}

func (g *gallery) selectCategory(tab, id int) {
	f := &g.feeds[tab]
	f.favoritesOnly = false
	if id == -2 {
		f.discovery.fullRank = true
		return
	}
	f.discovery.fullRank = false
	id = max(0, id)
	if id != f.category {
		if f.cancel != nil {
			f.cancel()
		}
		f.generation++
		f.loading, f.loaded, f.hasMore = false, false, false
		f.cursor, f.err = "", ""
		f.emptyPages = 0
		f.items, f.viewed, f.reported = nil, nil, nil
		f.category = id
		f.lists[0] = ui.ListState{}
		delete(g.gridPositions, &f.lists[0])
		g.lastGrid = nil
	}
	if !f.loaded {
		g.loadOnline(tab, false)
	}
}

func (g *gallery) discoveryCategories(c ui.C, f *onlineFeed) {
	if f.discovery.categoryError != "" {
		g.discoveryRetry(c, f.discovery.categoryError)
	}
	categories := f.discovery.categories
	if len(categories) == 0 {
		categories = []browseCategory{{Name: tr("推荐")}}
	}
	const favoritesCategory = -3
	menus := make([]browseCategory, 0, len(categories)+1)
	at := min(2, len(categories))
	menus = append(menus, categories[:at]...)
	menus = append(menus, browseCategory{ID: favoritesCategory, Name: tr("收藏")})
	categories = append(menus, categories[at:]...)
	gap, padding := float32(6), float32(10)
	if c.Bounds().Width < 1000 {
		gap, padding = 2, 4
	}
	ui.Row(c).FillWidth().Gap(6).Items(ui.Start).Children(func() {
		ui.Flow(c).Grow(1).Gap(gap).LineGap(4).Children(func() {
			for i, category := range categories {
				if i == at+1 && c.Bounds().Width >= 1000 {
					ui.Column(c).Width(1).Height(32).Center().Children(func() { ui.Column(c).Size(1, 18).Background(c.Theme().Border) })
				}
				selected := (category.ID == -2 && f.discovery.fullRank) ||
					(!f.discovery.fullRank && max(0, category.ID) == f.category && category.ID != -2)
				button := ui.Button(c, categoryLabel(category.Name)).PadX(padding).FontSize(14).Radius(16)
				selected = selected && !f.favoritesOnly && category.ID != favoritesCategory
				if category.ID == favoritesCategory {
					button.Icon(favoriteIcon)
					selected = f.favoritesOnly
				}
				if category.ID == -2 {
					button.Icon(rankFlameIcon)
				}
				if !selected {
					button.Ghost().Color(c.Theme().Foreground.Mix(c.Theme().Background, .18))
				}
				if button.Clicked() {
					if category.ID == favoritesCategory {
						if !f.favoritesOnly {
							g.lastGrid = nil
						}
						f.favoritesOnly = true
						continue
					}
					g.selectCategory(g.tab, category.ID)
				}
			}
		})
		g.displayOptions(c)
	})
}

func (feed *onlineFeed) carouselItems() []OnlineItem {
	if feed.discovery.useFeedHeroes {
		return feed.items[:min(5, len(feed.items))]
	}
	return feed.discovery.heroes
}

func selectedHero(feed *onlineFeed) OnlineItem {
	h := &feed.discovery
	if items := feed.carouselItems(); len(items) > 0 {
		h.hero = min(h.hero, len(items)-1)
		return items[h.hero]
	}
	return OnlineItem{}
}

func (g *gallery) rankTabs(c ui.C, h *discoveryHome) {
	ui.Row(c).Gap(4).Children(func() {
		for i, label := range []string{tr("近期热门"), tr("新品飙升")} {
			ui.Column(c).Children(func() {
				button := ui.Button(c, label).Ghost().Height(30).PadX(5).FontSize(13)
				if i == 0 {
					button.Icon(rankFlameIcon)
				}
				if h.rank == i {
					button.Color(workspaceAccent(c.Theme())).Bold()
					ui.Column(c).Absolute().Bottom(0).Left(8).Right(8).Height(2).Radius(1).Background(workspaceAccent(c.Theme()))
				}
				if button.Clicked() && h.rank != i {
					h.expandedRankCard = 0
					h.rank = i
				}
			})
		}
	})
}

func (g *gallery) hoveredRank(hover, panel gfx.ID, items []OnlineItem, current int) int {
	// 跨过卡片间隙时保留当前项，离开榜单后恢复首项。
	if hover == panel && current < len(items) {
		return current
	}
	for i, item := range items {
		key := "rank:" + item.ID
		for _, prefix := range []string{"", "preview:", "apply:", "retry:"} {
			if hover == gfx.Item(g.cardIndex(prefix+key)+1) {
				return i
			}
		}
	}
	return 0
}

func (g *gallery) discoveryHeader(c ui.C, feed *onlineFeed, hero OnlineItem) {
	h := &feed.discovery
	width := onlineGridWidth(c.Bounds().Width)
	var row ui.Box
	rankWidth := (width - 2*gridGap) / 3
	heroWidth := width - gridGap - rankWidth
	stacked := width < 720
	if stacked {
		// 窄窗口中让图和榜单共用纵向滚动区域。
		row = ui.Column(c)
		heroWidth, rankWidth = width, width
	} else {
		row = ui.Row(c)
	}
	row.FillWidth().Gap(gridGap).Children(func() {
		if hero.ID != "" {
			heroHeight := heroWidth * 9 / 16
			ui.Column(c).Size(heroWidth, heroHeight).Children(func() {
				if feed.viewed == nil {
					feed.viewed = make(map[string]bool)
				}
				feed.viewed[hero.ID] = true
				g.onlineCardIn(c, hero, heroWidth, "home-hero")
				if count := len(feed.carouselItems()); count > 1 {
					id := gfx.Item(g.cardIndex("home-hero:online:"+hero.ID) + 1)
					h.carouselControls(c, count, heroHeight, id)
				}
			})
		} else if !stacked {
			coverSkeleton(c.Key("empty-hero"), heroWidth, heroWidth*9/16)
		}
		panelID := gfx.Item(g.cardIndex("discovery-rank-panel") + 1)
		ui.Column(c).Width(rankWidth).Gap(6).Background(c.Theme().Card).Hit(panelID, tr("发现榜单")).Children(func() {
			ui.Row(c).Height(32).Items(ui.Center).FillWidth().Children(func() {
				g.rankTabs(c, h)
				ui.Spacer(c).Grow(1)
				more := ui.Button(c, tr("查看更多")).Ghost().FontSize(12).PadX(3)
				if rankWidth < 300 {
					more.Icon(nextSlideIcon).IconOnly().Width(26).Tooltip(tr("查看更多"))
				}
				if more.Clicked() {
					h.fullRank = true
				}
			})
			items := h.currentRank()
			expandedHeight, stripHeight := rankWidth*9/16, float32(48)
			if !stacked && hero.ID != "" {
				// 标题栏和五处间距固定，窄屏优先保证列表的点击高度。
				available := heroWidth*9/16 - 32 - 5*6
				stripHeight = max(30, (available-expandedHeight)/4)
				expandedHeight = available - 4*stripHeight
			}
			items = items[:min(len(items), 5)]
			h.expandedRankCard = g.hoveredRank(c.Canvas().Hovered(), panelID, items, h.expandedRankCard)
			// 前一项收起时让出高度，后面的项向上展开，反向移动时则向下展开。
			for i, item := range items {
				var target float32
				if i == h.expandedRankCard {
					target = 1
				}
				id := gfx.Item(g.cardIndex("rank:"+item.ID) + 1)
				progress := c.Canvas().Animate(id, 0, target, gfx.DefaultMotion())
				height := stripHeight + (expandedHeight-stripHeight)*progress
				// 动画中留足两排操作的空间再切换到大图，避免按钮重叠。
				expanded := height >= 78 && progress > 0
				opacity := progress
				if !expanded {
					opacity = 1 - progress
				}
				g.drawRankCard(c, item, i+1, rankWidth, height, expanded, opacity)
			}
			g.rankStatus(c, h)
		})
	})
}

var previousSlideIcon = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{gfx.MoveTo(15, 5), gfx.LineTo(8, 12), gfx.LineTo(15, 19)},
}
var nextSlideIcon = gfx.Icon{
	ViewBox: 24, Stroke: 2, Cap: gfx.CapRound, Join: gfx.JoinRound,
	Commands: []gfx.PathCommand{gfx.MoveTo(9, 5), gfx.LineTo(16, 12), gfx.LineTo(9, 19)},
}

func (h *discoveryHome) carouselControls(c ui.C, count int, height float32, heroID gfx.ID) {
	const interval = 5 * time.Second
	now := c.Canvas().Now()
	if h.nextHero == 0 {
		h.nextHero = now + interval
	}
	selectHero := func(index int) {
		h.hero = index
		h.nextHero = now + interval
		c.Canvas().RequestFrame()
	}
	if now >= h.nextHero {
		selectHero((h.hero + 1) % count)
	}
	const arrowSize = 32
	var opacity float32
	if heroID == c.Canvas().Hovered() || heroID == c.Canvas().Focused() {
		opacity = 1
	}
	visible := ui.Look{}.Opacity(1)
	arrow := func(label string, icon gfx.Icon) ui.Box {
		return ui.Button(c.Key(label), label).Icon(icon).IconOnly().Absolute().Top((height-arrowSize)/2).
			Size(arrowSize, arrowSize).Opacity(opacity).Hover(visible).Focus(visible).Pad(0).Radius(arrowSize / 2).
			Color(ui.RGB(255, 255, 255)).Background(gfx.RGBA(18, 26, 29, .72))
	}
	if arrow(tr("上一张"), previousSlideIcon).Left(8).Clicked() {
		selectHero((h.hero + count - 1) % count)
	}
	if arrow(tr("下一张"), nextSlideIcon).Right(8).Clicked() {
		selectHero((h.hero + 1) % count)
	}
	ui.Row(c).Absolute().Right(18).Bottom(18).Items(ui.Center).Children(func() {
		for i := range count {
			width, color := float32(6), gfx.RGBA(255, 255, 255, .65)
			if i == h.hero {
				width, color = 18, ui.RGB(255, 255, 255)
			}
			label := fmt.Sprintf(tr("切换到第 %d 张"), i+1)
			button := ui.Button(c.Key(label), "").Ghost().Label(label).Pad(0).Size(width+8, 20).Center()
			button.Children(func() { ui.Column(c).Size(width, 6).Radius(3).Background(color) })
			if button.Clicked() {
				selectHero(i)
			}
		}
	})
	c.Canvas().RequestFrameIn(h.nextHero - now)
}

func (g *gallery) rankCoverCard(c ui.C, item OnlineItem, position int, width, height float32, expanded bool) {
	g.drawRankCard(c, item, position, width, height, expanded, 1)
}

func rankColors(p *gfx.Theme, position int) (badge, ink, number gfx.Color) {
	switch position {
	case 1:
		badge = gfx.RGB24(0xffd363)
	case 2:
		badge = gfx.RGB24(0xd4dfed)
	case 3:
		badge = gfx.RGB24(0xf2b28a)
	default:
		return gfx.RGBA(14, 23, 35, .74), gfx.RGB24(0xffffff), p.CardForeground.Mix(p.Card, .32)
	}
	return badge, gfx.RGB24(0x252537), badge.Mix(p.CardForeground, .5)
}

func (g *gallery) drawRankCard(c ui.C, item OnlineItem, position int, width, height float32, expanded bool, opacity float32) {
	badge, ink, number := rankColors(c.Theme(), position)
	key := "online:" + item.ID
	id := gfx.Item(g.cardIndex("rank:"+item.ID) + 1)
	applyID := gfx.Item(g.cardIndex("apply:rank:"+item.ID) + 1)
	active := g.cardActive(c, &item, id, applyID, gfx.Item(g.cardIndex("preview:rank:"+item.ID)+1))
	bitmap := g.thumbnails[key]
	bg := c.Theme().Card
	var card ui.Box
	if expanded {
		card = wallpaperPanel(c.Key("rank:"+item.ID), width, height, 12, c.Theme().Card).Background(ui.RGB(43, 48, 60))
	} else {
		card = ui.Row(c.Key("rank:"+item.ID)).Size(width, height).Items(ui.Center).Gap(8).PadX(5).Radius(8)
		if active {
			bg = c.Theme().Muted
			card.Background(bg)
		}
	}
	card.Hit(id, item.Title).Opacity(.6 + .4*opacity)
	card.Children(func() {
		if !expanded {
			ui.Text(c, fmt.Sprintf("%02d", position)).Width(20).FontSize(13).Bold().Color(number)
			h := min(float32(60), height-4)
			w := h * 16 / 9
			wallpaperPanel(c, w, h, 6, bg).Background(c.Theme().Muted).Children(func() {
				if bitmap.Pix != nil {
					wallpaperCover(c, bitmap, w, h)
				}
			})
			ui.Text(c, item.Title).Width(0).Grow(1).FontSize(14).Ellipsis()
			if opacity == 1 && c.Canvas().TextWidthWeight(item.Title, 14, 400) > width-w-84 {
				card.Tooltip(item.Title)
			}
			if g.coverPreviewButton(c, "rank:"+item.ID, 30, min(26, height-4)).Ghost().Background(bg).Color(c.Theme().MutedForeground).Hover(ui.Look{}.Color(workspaceAccent(c.Theme())).Background(bg.Mix(workspaceAccent(c.Theme()), .14))).Clicked() {
				g.previewOnDesktop(item)
			}
			return
		}
		thumbnailCover(c, id, bitmap, width, height, 1)
		coverShade(c, min(height, 78))
		if bitmap.Pix == nil && height >= 110 {
			g.thumbnailRetry(c, "rank:"+item.ID, key, width, height)
		}
		ui.Text(c, fmt.Sprintf("TOP %d", position)).Absolute().Left(10).Top(8).PadX(7).PadY(3).Radius(6).FontSize(12).Bold().Background(badge).Color(ink)
		ui.Row(c).Absolute().Left(0).Bottom(0).Width(width).Pad(8).Gap(6).Items(ui.Center).Children(func() {
			ui.Text(c, item.Title).Width(0).FontSize(15).Color(ui.RGB(255, 255, 255)).Bold().Ellipsis().Grow(1)
			button, buttonWidth := coverApplyButton(c, applyID, width-40, 26)
			if opacity == 1 && c.Canvas().TextWidthWeight(item.Title, 15, 700) > width-buttonWidth-22 {
				card.Tooltip(item.Title)
			}
			if button.Shrink(0).Disabled(g.wallpaperBusy(item.ID)).Clicked() {
				g.startOnlineDownload(item, true)
			}
		})
		if g.coverPreviewButton(c, "rank:"+item.ID, width-72, 24).Absolute().Right(8).Top(8).Clicked() {
			g.previewOnDesktop(item)
		}
	})
	g.scheduleThumbnail(thumbnailJob{key: key, path: key, item: &item, limit: thumbnailLimit(width * c.Canvas().PixelScale())})
	if card.Clicked() {
		g.openDiscoveryDetail(item)
	}
}

func (g *gallery) discoveryRetry(c ui.C, message string) {
	ui.Row(c).Items(ui.Center).Children(func() {
		ui.Text(c, message).Muted()
		if ui.Button(c.Key(message), tr("重试")).Ghost().Clicked() {
			g.loadDiscovery(g.tab, true)
		}
	})
}

func (g *gallery) rankStatus(c ui.C, h *discoveryHome) {
	if msg := h.rankErrors[h.rank]; msg != "" {
		g.discoveryRetry(c, msg)
	} else if len(h.currentRank()) == 0 {
		text := tr("暂无榜单壁纸")
		if h.pending > 0 {
			text = tr("正在加载榜单…")
		}
		feedStatus(c, text, h.pending > 0)
	}
}

func (g *gallery) fullRankPage(c ui.C, feed *onlineFeed) {
	h := &feed.discovery
	ui.Row(c).Gap(10).Children(func() {
		if ui.Button(c, tr("返回列表")).Outline().Clicked() {
			h.fullRank = false
		}
		g.rankTabs(c, h)
	})
	g.rankStatus(c, h)
	items := h.currentRank()
	if len(items) > 0 {
		g.grid(c, &h.rankLists[h.rank], len(items), func(c ui.C, i int, width float32) {
			g.onlineCard(c, items[i], width)
		})
	}
}
