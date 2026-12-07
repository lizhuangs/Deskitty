package app

import (
	"context"
	"encoding/json"
)

type browseCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type wallpaperTag struct {
	ID   int64  `json:"tag_id"`
	Name string `json:"name"`
}

// 匿名展示接口沿用发布版无登录会话时的默认标识；用户行为仍使用自己的标识。
func (c *OnlineClient) publicCatalog() OnlineClient {
	catalog := *c
	catalog.Guid = "test_12345678"
	return catalog
}

func (c *OnlineClient) categories(ctx context.Context, kind int) ([]browseCategory, error) {
	var data struct {
		Tree []struct {
			ID       int              `json:"id"`
			Children []browseCategory `json:"children"`
		} `json:"tree"`
	}
	if err := c.request(ctx, "4697", struct{}{}, &data); err != nil {
		return nil, err
	}
	for _, node := range data.Tree {
		// 分类树以 0 表示动态、1 表示静态；列表接口分别使用 1 和 2。
		if node.ID == kind-1 {
			return node.Children, nil
		}
	}
	return nil, nil
}

func (c *OnlineClient) heroes(ctx context.Context, kind int) ([]OnlineItem, error) {
	var data struct {
		Cards []struct {
			ID        json.Number    `json:"target_content_id"`
			Kind      int            `json:"target_type"`
			Title     string         `json:"title"`
			MediaURL  string         `json:"hero_image_url"`
			Thumbnail string         `json:"thumbnail_url"`
			Tags      []wallpaperTag `json:"tags"`
		} `json:"cards"`
	}
	catalog := c.publicCatalog()
	err := catalog.request(ctx, "4663", map[string]int{"type": kind, "category_l1_id": 0, "category_l2_id": 0}, &data)
	if err != nil {
		return nil, err
	}
	var items []OnlineItem
	for _, card := range data.Cards {
		item := OnlineItem{ID: card.ID.String(), Title: card.Title, Type: card.Kind, CoverURL: card.Thumbnail, Tags: card.Tags}
		if item.Type == 0 {
			item.Type = kind
		}
		if kind == 2 {
			item.CoverURL = card.MediaURL
		} else if item.Type == 1 {
			item.PreviewURL = card.MediaURL
		} else if card.MediaURL != "" {
			item.CoverURL = card.MediaURL
		}
		if item.CoverURL != "" {
			items = append(items, item)
		}
	}
	return AppendOnlineItems(nil, items), nil
}

func (c *OnlineClient) rank(ctx context.Context, kind int, rising bool) ([]OnlineItem, error) {
	endpoint := "4891"
	if rising {
		endpoint = "4892"
	}
	var data OnlinePage
	if err := c.request(ctx, endpoint, map[string]int{"type": kind, "limit": 30}, &data); err != nil {
		return nil, err
	}
	return AppendOnlineItems(nil, data.Items), nil
}

func (c *OnlineClient) related(ctx context.Context, id string) (hot, similar []OnlineItem, err error) {
	var data struct {
		Hot     []OnlineItem `json:"hot_in_category"`
		Similar []OnlineItem `json:"similar_by_tags"`
	}
	if err := c.request(ctx, "4669", map[string]string{"content_id": id}, &data); err != nil {
		return nil, nil, err
	}
	return AppendOnlineItems(nil, data.Hot), AppendOnlineItems(nil, data.Similar), nil
}
