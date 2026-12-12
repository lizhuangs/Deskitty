package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/vivaui/viva/ui"
)

type searchResults struct {
	tagID                                      int64
	query, cursor, err                         string
	kind, total                                int
	only4K, loaded, loading, hasMore, autoPage bool
	items                                      []OnlineItem
	readCursors                                map[string]bool
	list                                       ui.ListState
	cancel                                     context.CancelFunc
}

func (g *gallery) startSearch(query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		return
	}
	g.leaveDiscoveryDetails()
	g.replaceSearch(query, 0, false)
}

func (g *gallery) replaceSearch(query string, kind int, only4K bool) {
	g.openResults(&searchResults{query: query, kind: kind, only4K: only4K})
}

func (g *gallery) openResults(page *searchResults) {
	g.closeSearch()
	page.readCursors = make(map[string]bool)
	g.searchPage = page
	g.loadSearchPage(page)
}

func (g *gallery) closeSearch() {
	p := g.searchPage
	if p == nil {
		return
	}
	if p.cancel != nil {
		p.cancel()
	}
	delete(g.gridPositions, &p.list)
	if g.lastGrid == &p.list {
		g.lastGrid = nil
	}
	g.searchPage = nil
}

func (g *gallery) loadSearchPage(p *searchResults) {
	if p != g.searchPage || p.loading || (p.loaded && !p.hasMore) {
		return
	}
	if g.client == nil {
		p.err = tr("在线搜索暂不可用")
		return
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	query, kind, only4K, cursor := p.query, p.kind, p.only4K, p.cursor
	p.cancel, p.loading, p.err = cancel, true, ""
	go func() {
		defer cancel()
		var result searchResponse
		var err error
		if p.tagID != 0 {
			result, err = g.client.collection(ctx, p.tagID, kind, cursor)
		} else {
			result, err = g.client.search(ctx, query, kind, only4K, cursor)
		}
		g.post(func() {
			if p != g.searchPage {
				return
			}
			p.cancel, p.loading = nil, false
			if err != nil {
				p.err = tr("搜索失败：") + err.Error()
				return
			}
			before := len(p.items)
			p.items = AppendOnlineItems(p.items, result.Items)
			p.readCursors[cursor] = true
			p.total, p.loaded = result.Total, true
			p.cursor = result.NextCursor
			p.hasMore = result.HasMore && !p.readCursors[result.NextCursor]
			// 未取得新内容时仍可手动继续，避免滚动触发连续空请求。
			p.autoPage = len(p.items) > before
		})
	}()
}

func (g *gallery) searchResultsPage(c ui.C) {
	p := g.searchPage
	ui.Row(c).Items(ui.Center).Gap(8).FillWidth().Children(func() {
		if ui.Button(c, tr("返回")).Outline().Clicked() {
			g.closeSearch()
		}
		title := p.query
		if p.tagID == 0 {
			title = fmt.Sprintf(tr("“%s”的搜索结果"), p.query)
		}
		ui.Text(c, title).Bold().Ellipsis()
		if p.loaded {
			ui.Text(c, fmt.Sprintf(tr("共 %d 张"), p.total)).Muted()
		}
	})
	if g.searchPage != p {
		return
	}
	if p.tagID == 0 {
		ui.Row(c).Gap(6).Items(ui.Center).Children(func() {
			for kind, label := range []string{tr("全部"), tr("动态"), tr("静态")} {
				button := ui.Button(c, label)
				if kind != p.kind {
					button.Ghost()
				}
				if button.Clicked() && kind != p.kind {
					g.replaceSearch(p.query, kind, p.only4K)
				}
			}
			if ui.Checkbox(c, &p.only4K, tr("仅看 4K")).Changed() {
				g.replaceSearch(p.query, p.kind, p.only4K)
			}
		})
	}
	if g.searchPage != p {
		return
	}
	rows := 0
	if len(p.items) > 0 {
		rows = g.grid(c.Key("search-grid"), &p.list, len(p.items), func(c ui.C, index int, width float32) {
			g.onlineCardIn(c, p.items[index], width, "search")
		})
	}
	switch {
	case p.err != "":
		ui.Wrap(c, p.err)
		if ui.Button(c, tr("重试")).Outline().Radius(10).Clicked() {
			g.loadSearchPage(p)
		}
	case p.loading:
		if len(p.items) == 0 {
			g.loadingRow(c)
		}
		feedStatus(c, tr("正在加载搜索结果…"), true)
	case p.hasMore:
		if ui.Button(c, tr("加载更多")).Clicked() {
			g.loadSearchPage(p)
		}
		_, last := p.list.Visible()
		if p.autoPage && rows > 0 && (p.list.AtEnd() || last >= rows-2) {
			g.post(func() {
				if g.detailPage == nil && p.err == "" && p.autoPage {
					g.loadSearchPage(p)
				}
			})
		}
	case p.loaded && len(p.items) == 0:
		workspaceEmpty(c, searchIcon, tr("没有找到符合条件的壁纸"))
	}
}
