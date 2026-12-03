package main

import (
	"context"
	"strings"
)

// ReportExposures 仅接收界面已实际展示的素材 ID，不能传入预取但未展示的整页。
// 默认推荐使用批次而非游标终止：上报浏览后再次以空游标请求 4665。
// 行为值来自官方客户端：5=Expose，7=Impression，scene=1=RecommendFeed。
func (c *OnlineClient) ReportExposures(ctx context.Context, ids []string) error {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	for start := 0; start < len(unique); start += 100 {
		end := start + 100
		if end > len(unique) {
			end = len(unique)
		}
		for _, action := range []int{5, 7} {
			if err := c.request(ctx, "4682", map[string]any{"content_ids": unique[start:end], "action": action, "scene": 1}, nil); err != nil {
				return err
			}
		}
	}
	return nil
}
