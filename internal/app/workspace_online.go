package app

import (
	"context"
	"fmt"

	"github.com/vivaui/viva/ui"
)

func (g *gallery) onlineItems(tab int) []OnlineItem {
	if g.feeds[tab].favoritesOnly && g.favorites != nil {
		return g.favorites.List(tab)
	}
	if g.feeds[tab].discovery.fullRank {
		return g.feeds[tab].discovery.currentRank()
	}
	return g.feeds[tab].items
}

func (g *gallery) loadOnline(tab int, refresh bool) {
	if g.client == nil || tab == 0 {
		return
	}
	feed := &g.feeds[tab]
	if feed.loading {
		return
	}
	g.loadDiscovery(tab, false)
	if !refresh && feed.loaded && !feed.hasMore {
		return
	}
	if refresh {
		g.thumbFailed = make(map[string]bool)
	}
	feed.generation++
	generation := feed.generation
	category := feed.category
	ctx, cancel := context.WithCancel(g.lifetime)
	feed.cancel = cancel
	cursor := feed.cursor
	if refresh {
		cursor = ""
	}
	feed.retryRefresh = refresh
	feed.loading = true
	feed.err = ""
	var viewed []string
	for id := range feed.viewed {
		if !feed.reported[id] {
			viewed = append(viewed, id)
		}
	}
	go func() {
		err := g.client.ReportExposures(ctx, viewed)
		var page OnlinePage
		if err == nil {
			page, err = g.client.categoryPage(ctx, tab, category, cursor)
		}
		g.post(func() {
			defer cancel()
			if generation != feed.generation {
				return
			}
			feed.loading = false
			if err != nil {
				if ctx.Err() == nil {
					feed.err = tr("加载失败：") + err.Error()
				}
				return
			}
			if feed.reported == nil {
				feed.reported = make(map[string]bool)
			}
			for _, id := range viewed {
				feed.reported[id] = true
			}
			if refresh {
				feed.items = nil
				feed.viewed = nil
				feed.reported = nil
				feed.emptyPages = 0
				feed.lists[0].ScrollTo(0, ui.ListStart)
				delete(g.gridPositions, &feed.lists[0])
			}
			seen := make(map[string]bool, len(feed.items))
			for _, item := range feed.items {
				seen[item.ID] = true
			}
			added := 0
			for _, item := range page.Items {
				if !seen[item.ID] {
					feed.items = append(feed.items, item)
					seen[item.ID] = true
					added++
				}
			}
			if added == 0 {
				feed.emptyPages++
			} else {
				feed.emptyPages = 0
			}
			feed.loaded = true
			feed.cursor = ""
			if page.HasMore && page.NextCursor != cursor {
				feed.cursor = page.NextCursor
			}
			// 推荐流的空游标仅表示当前批次结束，仍可请求下一批推荐。
			feed.hasMore = len(page.Items) > 0 && feed.emptyPages < 3
			if category != 0 {
				feed.hasMore = page.HasMore && feed.cursor != "" && feed.emptyPages < 3
			}
		})
	}()
}

func (g *gallery) onlineCards(c ui.C) {
	tab := g.tab
	feed := &g.feeds[tab]
	if feed.discovery.fullRank && !feed.favoritesOnly {
		g.fullRankPage(c, feed)
		return
	}
	items := g.onlineItems(tab)
	listIndex := 0
	if feed.favoritesOnly {
		listIndex = 1
	}
	state := &feed.lists[listIndex]
	rows := 0
	var header func(ui.C)
	heroIndex := -1
	if feed.discovery.started && feed.category == 0 && !feed.favoritesOnly {
		hero := selectedHero(feed)
		if !feed.discovery.useFeedHeroes {
			for i, item := range items {
				if hero.ID == item.ID {
					heroIndex = i
					break
				}
			}
		}
		header = func(c ui.C) { g.discoveryHeader(c, feed, hero) }
	}
	count := len(items)
	if heroIndex >= 0 {
		count--
	}
	if count > 0 || header != nil {
		rows = g.gridWithHeader(c, state, count, header, func(c ui.C, i int, w float32) {
			if heroIndex >= 0 && i >= heroIndex {
				i++
			}
			if !feed.favoritesOnly {
				if feed.viewed == nil {
					feed.viewed = make(map[string]bool)
				}
				feed.viewed[items[i].ID] = true
			}
			item := items[i]
			if feed.favoritesOnly && item.localPath != "" {
				g.localPictureCard(c, picture{path: item.localPath, name: item.Title, isVideo: item.Type == 1}, w)
			} else if !feed.favoritesOnly {
				g.onlineCardIn(c, item, w, "home-list")
			} else {
				g.onlineCard(c, item, w)
			}
		})
	} else if feed.favoritesOnly {
		workspaceEmpty(c, favoriteIcon, tr("还没有收藏。将鼠标移到壁纸上，点击爱心或右键添加。"))
	} else if feed.loading {
		g.loadingRow(c)
	} else if feed.err == "" && feed.loaded {
		workspaceEmpty(c, imageTabIcon, tr("暂无素材"))
	}
	if feed.favoritesOnly {
		return
	}
	if feed.err != "" {
		ui.Wrap(c, feed.err)
		if ui.Button(c, tr("重试")).Outline().Radius(10).Clicked() {
			g.loadOnline(tab, feed.retryRefresh)
		}
		return
	}
	if feed.loading {
		feedStatus(c, tr("加载中…"), true)
		return
	}
	if feed.loaded && !feed.hasMore {
		if count > 0 {
			feedStatus(c, tr("已全部加载"), false)
		}
		return
	}
	_, last := state.Visible()
	// 追加数据时 AtEnd 仍可能指向上一批末尾，按当前行数判断可见范围。
	if !feed.loaded || last >= rows-2 {
		generation := feed.generation
		g.post(func() {
			if g.tab == tab && feed.generation == generation {
				g.loadOnline(tab, false)
			}
		})
	}
}

func (g *gallery) toggleFavorite(item OnlineItem, showStatus bool) {
	if g.favorites == nil {
		return
	}
	next := !g.favorites.Contains(item.ID)
	go func() {
		err := g.favorites.Set(item, next)
		g.post(func() {
			if err != nil {
				g.status = tr("收藏保存失败：") + err.Error()
			} else if showStatus {
				g.status = fmt.Sprintf(tr("已更新收藏：%s"), item.Title)
			}
		})
	}()
}
