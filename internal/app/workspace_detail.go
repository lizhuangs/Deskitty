package app

import (
	"context"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/video"
)

type discoveryDetail struct {
	item                      OnlineItem
	hot, similar              []OnlineItem
	loadingRelated, allHot    bool
	detailError, relatedError string
	cancel                    context.CancelFunc
	playTask                  *previewTask
	player                    *video.Player
	videoError                string
	image                     gfx.Bitmap
	imageError                bool
	resetScroll               bool
}

func (g *gallery) openDiscoveryDetail(item OnlineItem) {
	if item.ID == "" || g.detailPage != nil && item.ID == g.detailPage.item.ID {
		return
	}
	if g.detailPage != nil {
		g.detailTrail = append(g.detailTrail, g.detailPage.item)
	}
	g.loadDiscoveryDetail(item)
}

func (g *gallery) loadDiscoveryDetail(item OnlineItem) {
	// 释放原生播放器可能同步触发重绘，先切换页面，避免重复处理同一次点击。
	previous := g.detailPage
	page := &discoveryDetail{item: item, resetScroll: true, loadingRelated: g.client != nil}
	g.detailPage = page
	g.cancelDesktopPreview()
	previous.close()
	if g.detailPage != page || g.client == nil {
		return
	}
	ctx, cancel := context.WithCancel(g.lifetime)
	page.cancel = cancel
	g.startDetailVideo(ctx, page)
	manager := g.downloads
	go func() {
		detail, err := g.client.Detail(ctx, item.ID)
		if detail.Type == 0 {
			detail.Type = item.Type
		}
		if detail.CoverURL == "" {
			detail.CoverURL = item.CoverURL
		}
		if detail.Title == "" {
			detail.Title = item.Title
		}
		if len(detail.Tags) == 0 {
			detail.Tags = item.Tags
		}
		for key, url := range item.Resolutions {
			if detail.Resolutions == nil {
				detail.Resolutions = make(map[string]string)
			}
			if detail.Resolutions[key] == "" {
				detail.Resolutions[key] = url
			}
		}
		g.post(func() {
			if g.detailPage != page || ctx.Err() != nil {
				return
			}
			if err != nil {
				page.detailError = tr("详情加载失败：") + err.Error()
				return
			}
			page.item = detail
		})
		if manager != nil && detail.Type == 2 && ctx.Err() == nil {
			card := item
			card.Type = detail.Type
			g.loadDetailImage(ctx, page, manager, detail, card)
		}
	}()
	go func() {
		hot, similar, err := g.client.related(ctx, item.ID)
		g.post(func() {
			if g.detailPage != page || ctx.Err() != nil {
				return
			}
			page.loadingRelated = false
			if err != nil {
				page.relatedError = tr("推荐加载失败：") + err.Error()
				return
			}
			page.hot, page.similar = hot, similar
		})
	}()
}

func (g *gallery) leaveDiscoveryDetails() {
	previous := g.detailPage
	g.detailPage = nil
	g.detailTrail = nil
	g.lastGrid = nil
	g.cancelDesktopPreview()
	previous.close()
}

func (g *gallery) backDiscoveryDetail() {
	last := len(g.detailTrail) - 1
	if last < 0 {
		g.leaveDiscoveryDetails()
		return
	}
	item := g.detailTrail[last]
	g.detailTrail = g.detailTrail[:last]
	g.loadDiscoveryDetail(item)
}

func (g *gallery) discoveryDetailPage(c ui.C) {
	page := g.detailPage
	ui.Row(c).FillWidth().Items(ui.Center).Gap(10).Children(func() {
		if ui.Button(c, tr("返回")).Clicked() {
			g.backDiscoveryDetail()
		}
		ui.Text(c, tr("壁纸详情"))
		ui.Spacer(c).Grow(1)
		g.displayOptions(c)
	})
	if g.detailPage != page {
		return
	}
	width := onlineGridWidth(c.Bounds().Width)
	area := ui.Scroll(c.Key("detail-scroll:" + page.item.ID)).Grow(1).FillWidth().AlwaysScrollbars().ScrollbarSize(workspaceScrollbarWidth)
	if page.resetScroll {
		area.ScrollState().ScrollTo(0)
		page.resetScroll = false
		g.post(func() {})
	}
	area.Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			// 首帧就为热门推荐留出右栏，避免数据返回后主图突然缩小。
			if width >= 620 && (page.loadingRelated || len(page.hot) > 0) {
				side := (width - 14) / 4
				ui.Row(c).FillWidth().Gap(14).Children(func() {
					g.discoveryMain(c, page, width-side-14)
					g.discoveryHot(c, page, side, 1)
				})
			} else {
				g.discoveryMain(c, page, width)
				if len(page.hot) > 0 {
					g.discoveryHot(c, page, width, max(1, min(3, int(width/150))))
				}
			}
			if g.status != "" {
				ui.Wrap(c, g.status).Muted()
			}
			if page.detailError != "" || page.relatedError != "" {
				if page.detailError != "" {
					ui.Wrap(c, page.detailError)
				}
				if page.relatedError != "" {
					ui.Wrap(c, page.relatedError)
				}
				if ui.Button(c, tr("重新加载详情")).Clicked() {
					g.loadDiscoveryDetail(page.item)
				}
			}
			ui.Text(c, tr("更多相似壁纸"))
			switch {
			case page.loadingRelated:
				ui.Text(c, tr("正在加载推荐…")).Muted()
			case len(page.similar) == 0 && page.relatedError == "":
				ui.Text(c, tr("暂无相似壁纸")).Muted()
			default:
				columns, w := g.gridDimensions(c)
				for i := 0; i < len(page.similar); i += columns {
					ui.Row(c).Gap(10).Children(func() {
						for _, item := range page.similar[i:min(i+columns, len(page.similar))] {
							g.onlineCard(c, item, w)
						}
					})
				}
			}
		})
	})
	if area.ScrollState().Offset > 0 {
		if ui.Button(c, tr("回到顶部")).IconOnly().Icon(backToTopIcon).Tooltip(tr("回到顶部")).Size(42, 42).Radius(21).Absolute().Right(22).Bottom(16).Clicked() {
			area.ScrollState().ScrollTo(0)
			g.post(func() {})
		}
	}
}

func (g *gallery) discoveryMain(c ui.C, page *discoveryDetail, width float32) {
	item := page.item
	key := "online:" + item.ID
	height := width * 9 / 16
	ui.Column(c).Width(width).Gap(8).Children(func() {
		panelKey := "detail-main:" + item.ID
		panel := wallpaperPanel(c.Key(panelKey), width, height, 16, c.Theme().Background).Background(c.Theme().Card).Center()
		var previewTarget ui.Box
		panel.Children(func() {
			if page.player != nil && page.player.Err() == nil {
				video.View(c, tr("动态壁纸播放"), page.player).Width(width).Height(height)
			} else if page.image.Pix != nil {
				showImage(c, page.image, width, height)
			} else if image := g.thumbnails[key]; image.Pix != nil {
				showImage(c, image, width, height)
			} else {
				ui.Text(c, tr("壁纸封面")).Muted()
			}
			// 视频控件有独立的命中区域，在媒体上方统一处理左右键。
			previewTarget = ui.Column(c.Key(panelKey+"-input")).Absolute().Left(0).Top(0).Size(width, height).
				Hit(gfx.Item(g.cardIndex(panelKey)+1), tr("壁纸大图 ")+item.Title)
		})
		if page.imageError {
			ui.Text(c, tr("高清图加载失败")).Muted()
			if ui.Button(c, tr("重试高清图")).Clicked() {
				g.loadDiscoveryDetail(item)
			}
		}
		if page.videoError != "" || page.player != nil && page.player.Err() != nil {
			ui.Text(c, tr("动态预览加载失败")).Muted()
			if ui.Button(c, tr("重试播放")).Clicked() {
				g.loadDiscoveryDetail(item)
			}
		}
		g.wallpaperActionBar(c, &page.item)
		item.quality = page.item.quality
		if previewTarget.Clicked() {
			g.requestOnlinePreview(item)
		}
		g.onlineCardMenu(c, previewTarget, item, "detail-main")
		if len(item.Tags) > 0 {
			ui.Flow(c).FillWidth().Gap(6).Children(func() {
				for _, tag := range item.Tags {
					if tag.Name != "" {
						ui.Text(c, tag.Name).Pad(5).Radius(12).Background(c.Theme().Card)
					}
				}
			})
		}
		g.wallpaperFeedback(c, item.ID)
	})
	g.scheduleThumbnail(thumbnailJob{key: key, path: key, item: &item, limit: thumbnailLimit(width * c.Canvas().PixelScale())})
}

func (item *OnlineItem) qualityOptions() []string {
	var options []string
	for _, key := range []string{"url_4k", "url_2k", "url_1080p"} {
		if item.Resolutions[key] != "" {
			options = append(options, key)
		}
	}
	if len(options) > 0 && item.quality == "" {
		item.quality = options[0]
	}
	return options
}

func (g *gallery) wallpaperActionBar(c ui.C, item *OnlineItem) {
	ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Children(func() {
		ui.Wrap(c, item.Title)
		if options := item.qualityOptions(); len(options) > 0 {
			ui.Select(c, &item.quality, options, func(key string) string {
				return strings.ToUpper(strings.TrimPrefix(key, "url_"))
			}).Width(85).Label(tr("分辨率"))
		}
		ui.Spacer(c).Grow(1)
		if ui.Button(c, tr(desktopPreviewLabel)).Clicked() {
			g.previewOnDesktop(*item)
		}
		if ui.Button(c, tr("设为壁纸")).Disabled(g.wallpaperBusy(item.ID)).Clicked() {
			g.startOnlineDownload(*item, true)
		}
	})
}

func (g *gallery) discoveryHot(c ui.C, page *discoveryDetail, width float32, columns int) {
	ui.Column(c).Width(width).Gap(6).Children(func() {
		ui.Text(c, tr("热门壁纸推荐"))
		count := len(page.hot)
		if !page.allHot {
			count = min(3, count)
		}
		cardWidth := (width - 6*float32(columns-1)) / float32(columns)
		for i := 0; i < count; i += columns {
			ui.Row(c).Gap(6).Children(func() {
				for _, item := range page.hot[i:min(i+columns, count)] {
					g.onlineCardIn(c, item, cardWidth, "detail-hot")
				}
			})
		}
		if len(page.hot) > 3 {
			label := tr("展开热门推荐")
			if page.allHot {
				label = tr("收起热门推荐")
			}
			if ui.Button(c, label).Ghost().Clicked() {
				page.allHot = !page.allHot
			}
		}
	})
}
