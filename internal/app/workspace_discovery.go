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
	if bitmap.Width <= 0 || bitmap.Height <= 0 || width <= 0 || height <= 0 {
		return
	}
	sourceWidth, sourceHeight := float32(bitmap.Width), float32(bitmap.Height)
	scale := max(width/sourceWidth, height/sourceHeight)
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
	ui.Row(c).FillWidth().Gap(6).Items(ui.Start).Children(func() {
		ui.Flow(c).Grow(1).Gap(3).LineGap(4).Children(func() {
			for _, category := range categories {
				selected := (category.ID == -2 && f.discovery.fullRank) ||
					(!f.discovery.fullRank && max(0, category.ID) == f.category && category.ID != -2)
				button := ui.Button(c, categoryLabel(category.Name)).PadX(7).Radius(14)
				selected = selected && !f.favoritesOnly && category.ID != favoritesCategory
				if category.ID == favoritesCategory {
					selected = f.favoritesOnly
				}
				if category.ID == -2 {
					button.Icon(rankFlameIcon)
				}
				if !selected {
					button.Ghost()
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
			button := ui.Button(c, label).PadX(7).Radius(14)
			if i == 0 {
				button.Icon(rankFlameIcon)
			}
			if h.rank != i {
				button.Ghost()
			}
			if button.Clicked() {
				if h.rank != i {
					h.expandedRankCard = 0
				}
				h.rank = i
			}
		}
	})
}

func (g *gallery) discoveryHeader(c ui.C, feed *onlineFeed, hero OnlineItem) {
	h := &feed.discovery
	width := onlineGridWidth(c.Bounds().Width)
	var row ui.Box
	heroWidth := max(1, (width-12)*2/3)
	stacked := width < 720
	if stacked {
		// 窄窗口中让图和榜单共用纵向滚动区域。
		row = ui.Column(c)
		heroWidth = width
	} else {
		row = ui.Row(c)
	}
	row.FillWidth().Gap(12).Children(func() {
		if hero.ID != "" {
			heroHeight := heroWidth * 9 / 16
			ui.Column(c).Size(heroWidth, heroHeight).Children(func() {
				if feed.viewed == nil {
					feed.viewed = make(map[string]bool)
				}
				feed.viewed[hero.ID] = true
				g.onlineCardIn(c, hero, heroWidth, "home-hero")
				if count := len(feed.carouselItems()); count > 1 {
					h.carouselControls(c, count, heroHeight)
				}
			})
		} else if !stacked {
			wallpaperPanel(c.Key("empty-hero"), heroWidth, heroWidth*9/16, 16, c.Theme().Card)
		}
		rankWidth := width
		if !stacked {
			rankWidth = width - 12 - heroWidth
		}
		panelID := gfx.Item(g.cardIndex("discovery-rank-panel") + 1)
		ui.Column(c).Width(rankWidth).Pad(8).Gap(6).Radius(10).Background(c.Theme().Card).Hit(panelID, tr("发现榜单")).Children(func() {
			ui.Row(c).Items(ui.Center).FillWidth().Children(func() {
				g.rankTabs(c, h)
				ui.Column(c).Grow(1)
				if ui.Button(c, tr("查看更多")).Ghost().PadX(4).Clicked() {
					h.fullRank = true
				}
			})
			items := h.currentRank()
			cardWidth := max(1, rankWidth-16)
			firstHeight := cardWidth * 9 / 16
			stripHeight := float32(36)
			if !stacked && hero.ID != "" {
				// 标题栏、内边距与行间距占据其余空间，让五项榜单与左侧封面等高。
				stripHeight = max(25, (heroWidth*9/16-firstHeight-78)/4)
			}
			items = items[:min(len(items), 5)]
			expanded := 0
			hover := c.Canvas().Hovered()
			if hover == panelID && h.expandedRankCard < len(items) {
				expanded = h.expandedRankCard
			}
			for i, item := range items {
				key := "rank:" + item.ID
				if hover == gfx.Item(g.cardIndex(key)+1) || hover == gfx.Item(g.cardIndex("preview:"+key)+1) || hover == gfx.Item(g.cardIndex("apply:"+key)+1) {
					expanded = i
					break
				}
			}
			h.expandedRankCard = expanded
			for i, item := range items {
				var target float32
				if i == expanded {
					target = 1
				}
				id := gfx.Item(g.cardIndex("rank:"+item.ID) + 1)
				progress := c.Canvas().Animate(id, 0, target, gfx.DefaultMotion())
				height := stripHeight + (firstHeight-stripHeight)*progress
				g.rankCoverCard(c, item, i+1, cardWidth, height, i == expanded)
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

func (h *discoveryHome) carouselControls(c ui.C, count int, height float32) {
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
	arrow := func(label string, icon gfx.Icon) ui.Box {
		return ui.Button(c.Key(label), label).Icon(icon).IconOnly().Absolute().Top((height-arrowSize)/2).
			Size(arrowSize, arrowSize).Pad(0).Radius(arrowSize / 2).
			Color(ui.RGB(255, 255, 255)).Background(gfx.RGBA(18, 26, 29, .72))
	}
	if arrow(tr("上一张"), previousSlideIcon).Left(8).Clicked() {
		selectHero((h.hero + count - 1) % count)
	}
	if arrow(tr("下一张"), nextSlideIcon).Right(8).Clicked() {
		selectHero((h.hero + 1) % count)
	}
	ui.Row(c).Absolute().Right(8).Bottom(6).Items(ui.Center).Radius(12).PadX(4).Background(gfx.RGBA(18, 26, 29, .55)).Children(func() {
		for i := range count {
			width, color := float32(6), gfx.RGBA(255, 255, 255, .65)
			if i == h.hero {
				width, color = 18, ui.RGB(255, 203, 28)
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
	key := "online:" + item.ID
	card := wallpaperPanel(c.Key("rank:"+item.ID), width, height, 8, c.Theme().Card).Background(ui.RGB(43, 48, 60))
	card.Hit(gfx.Item(g.cardIndex("rank:"+item.ID)+1), item.Title).Tooltip(item.Title)
	card.Children(func() {
		if bitmap := g.thumbnails[key]; bitmap.Pix != nil {
			wallpaperCover(c, bitmap, width, height)
		}
		if expanded {
			ui.Text(c, fmt.Sprintf("TOP %d", position)).Absolute().Left(10).Top(0).Pad(5).Bold().Background(ui.RGB(255, 195, 61)).Color(ui.RGB(49, 36, 8))
			ui.Row(c).Absolute().Left(0).Bottom(0).Width(width).Pad(6).Gap(6).Items(ui.Center).Background(ui.RGBA(0, 0, 0, .56)).Children(func() {
				ui.Text(c, item.Title).Width(0).Color(ui.RGB(255, 255, 255)).Bold().Ellipsis().Grow(1)
				if height >= 60 {
					id := gfx.Item(g.cardIndex("apply:rank:"+item.ID) + 1)
					button, _ := coverApplyButton(c, id, width-40, 26)
					if button.Shrink(0).Disabled(g.wallpaperBusy(item.ID)).Clicked() {
						g.startOnlineDownload(item, true)
					}
				}
			})
		} else {
			ui.Row(c).Absolute().Left(0).Top(0).Size(width, height).PadLeft(10).PadRight(44).Items(ui.Center).Gap(8).Background(ui.RGBA(0, 0, 0, .52)).Children(func() {
				ui.Text(c, fmt.Sprint(position)).Width(16).Bold().Color(ui.RGB(255, 212, 111))
				ui.Text(c, item.Title).Color(ui.RGB(255, 255, 255)).Ellipsis().Grow(1)
			})
		}
		buttonHeight := min(float32(24), height-4)
		ui.Row(c).Absolute().Right(6).Top(min(float32(6), (height-buttonHeight)/2)).Children(func() {
			available := float32(30)
			if expanded {
				available = width - 72
			}
			if g.coverPreviewButton(c, "rank:"+item.ID, available, buttonHeight).Clicked() {
				g.previewOnDesktop(item)
			}
		})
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
		ui.Text(c, text).Muted()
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
