package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type searchResponse struct {
	Items      []OnlineItem
	Total      int
	NextCursor string
	HasMore    bool
}

func (c *OnlineClient) search(ctx context.Context, query string, kind int, only4K bool, cursor string) (searchResponse, error) {
	types := []int{kind}
	if kind == 0 {
		types = []int{1, 2}
	}
	body := map[string]any{
		"query": strings.TrimSpace(query), "types": types, "only_4k": only4K, "cursor": cursor, "page_size": 20,
	}
	return c.resultPage(ctx, "4671", body, cursor)
}

func (c *OnlineClient) collection(ctx context.Context, tagID int64, kind int, cursor string) (searchResponse, error) {
	catalog := c.publicCatalog()
	return catalog.resultPage(ctx, "4667", map[string]any{"tag_id": tagID, "type": kind, "only_4k": false, "cursor": cursor, "page_size": 24}, cursor)
}

func (c *OnlineClient) resultPage(ctx context.Context, endpoint string, body any, cursor string) (searchResponse, error) {
	var data struct {
		OnlinePage
		Total json.Number `json:"total"`
	}
	if err := c.request(ctx, endpoint, body, &data); err != nil {
		return searchResponse{}, err
	}
	total := 0
	if data.Total != "" {
		var err error
		if total, err = strconv.Atoi(data.Total.String()); err != nil || total < 0 {
			return searchResponse{}, fmt.Errorf("invalid search total %q", data.Total)
		}
	}
	return searchResponse{
		Items: AppendOnlineItems(nil, data.Items), Total: total, NextCursor: data.NextCursor,
		HasMore: data.HasMore && data.NextCursor != "" && data.NextCursor != cursor,
	}, nil
}

func (c *OnlineClient) suggest(ctx context.Context, query string) ([]string, error) {
	var data struct {
		Suggestions []struct {
			Text string `json:"source_text"`
		} `json:"suggestions"`
	}
	if err := c.request(ctx, "4670", map[string]string{"query": strings.TrimSpace(query)}, &data); err != nil {
		return nil, err
	}
	var results []string
	seen := make(map[string]bool)
	for _, suggestion := range data.Suggestions {
		text := strings.TrimSpace(suggestion.Text)
		if text != "" && !seen[text] {
			results = append(results, text)
			seen[text] = true
		}
	}
	return results, nil
}
