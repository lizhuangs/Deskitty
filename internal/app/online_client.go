package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type OnlineItem struct {
	Tags []wallpaperTag `json:"tags,omitempty"`
	// 仅由本地收藏库填充，网络响应无法指定本机文件。
	localPath   string
	quality     string
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	CoverURL    string            `json:"cover_url"`
	PreviewURL  string            `json:"preview_url"`
	CosURL      string            `json:"cos_url"`
	Width       int               `json:"width"`
	Height      int               `json:"height"`
	Type        int               `json:"type"`
	Resolutions map[string]string `json:"resolutions"`
}

func (i *OnlineItem) UnmarshalJSON(b []byte) error {
	type plain OnlineItem
	var raw struct {
		ID           json.RawMessage `json:"id"`
		Cover        string          `json:"cover"`
		CoverImg     string          `json:"cover_img"`
		Thumbnail    string          `json:"thumbnail"`
		ThumbnailURL string          `json:"thumbnail_url"`
		Thumbnail480 string          `json:"thumbnail_url_480p"`
		*plain
	}
	raw.plain = (*plain)(i)
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if len(raw.ID) > 0 {
		if raw.ID[0] == '"' {
			if err := json.Unmarshal(raw.ID, &i.ID); err != nil {
				return err
			}
		} else {
			i.ID = string(raw.ID)
		}
	}
	if i.CoverURL == "" {
		for _, s := range []string{raw.Thumbnail480, raw.ThumbnailURL, raw.Cover, raw.CoverImg, raw.Thumbnail} {
			if s != "" {
				i.CoverURL = s
				break
			}
		}
	}
	if i.PreviewURL == "" {
		i.PreviewURL = i.Resolutions["url_preview"]
	}
	return nil
}

type OnlinePage struct {
	Items      []OnlineItem `json:"items"`
	NextCursor string       `json:"next_cursor"`
	HasMore    bool         `json:"has_more"`
}

type OnlineClient struct {
	BaseURL string
	HTTP    *http.Client
	Guid    string
}

func NewOnlineClient() *OnlineClient {
	var id [16]byte
	_, _ = rand.Read(id[:])
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &OnlineClient{BaseURL: "https://jprx.m.qq.com/api/v1/", Guid: hex.EncodeToString(id[:]), HTTP: &http.Client{Transport: transport, Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many redirects")
		}
		return nil
	}}}
}

func (c *OnlineClient) request(ctx context.Context, endpoint string, payload any, out any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Guid", c.Guid)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API HTTP %d", resp.StatusCode)
	}
	var envelope struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&envelope); err != nil {
		return err
	}
	if envelope.Code != 0 {
		return fmt.Errorf("API %d: %s", envelope.Code, envelope.Msg)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(envelope.Data, out)
}

func (c *OnlineClient) List(ctx context.Context, kind int, cursor string) (OnlinePage, error) {
	return c.categoryPage(ctx, kind, 0, cursor)
}

func (c *OnlineClient) categoryPage(ctx context.Context, kind, category int, cursor string) (OnlinePage, error) {
	var p OnlinePage
	err := c.request(ctx, "4665", map[string]any{"type": kind, "category_l1_id": category, "category_l2_id": 0, "cursor": cursor, "page_size": 24}, &p)
	for n := range p.Items {
		p.Items[n].Type = kind
	}
	p.Items = AppendOnlineItems(nil, p.Items)
	if p.NextCursor == "" || p.NextCursor == cursor {
		p.HasMore = false
	}
	return p, err
}
func (c *OnlineClient) Detail(ctx context.Context, id string) (OnlineItem, error) {
	var data struct {
		Detail OnlineItem `json:"detail"`
	}
	err := c.request(ctx, "4668", map[string]string{"content_id": id}, &data)
	data.Detail.ID = id
	return data.Detail, err
}

func (c *OnlineClient) downloadSize(ctx context.Context, item OnlineItem) int64 {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	url := fullWallpaperURL(item, item)
	if url == "" {
		detail, err := c.Detail(ctx, item.ID)
		if err != nil {
			return 0
		}
		url = fullWallpaperURL(detail, item)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return 0
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength <= 0 {
		return 0
	}
	return resp.ContentLength
}
func AppendOnlineItems(existing, incoming []OnlineItem) []OnlineItem {
	seen := make(map[string]bool, len(existing))
	for _, i := range existing {
		seen[i.ID] = true
	}
	for _, i := range incoming {
		if i.ID != "" && !seen[i.ID] {
			existing = append(existing, i)
			seen[i.ID] = true
		}
	}
	return existing
}
