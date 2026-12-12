# Viva 推荐列表滚动两次却请求多批数据的排查方法

## 识别现象

在仓库根目录运行推荐分页测试。测试使用本地模拟服务，每次请求 `/4665` 返回 24 张新卡片。首批加载完成后滚动两次，预期共请求 3 批，列表依次达到 48、72 张，且 `hasMore=true`。修复前曾出现 `batches=5` 或 `batches=7`。

```powershell
go test ./internal/app -run '^TestWorkspaceRecommendationBatches$' -count=100 -failfast
```

## 区分两种触发原因

1. 在 [onlineCards](../../internal/app/workspace_online.go#L196) 决定加载下一批的位置记录 `feed.generation`、`len(items)`、当前网格行数 `rows`、`state.Visible()` 返回的末行 `last` 和 `state.AtEnd()`。在模拟服务端单独统计 `/4665` 请求次数，排除曝光上报和榜单请求。
2. 如果行数已增加，`last` 离新末尾还很远，但 `AtEnd()` 仍为真，检查分页条件。它可能沿用上一帧的末尾状态。保留加载中、错误和无更多数据的检查，再用 `!feed.loaded || last >= rows-2` 判断是否需要加载。
3. 如果没有再次滚动，`last` 却跟随新末行从 8 跳到 16、24、32，检查测试驱动。项目固定的 Viva 版本在多帧布局收敛期间会重新计算 `ScrollToEnd()` 的目标。新数据返回得足够快时，同一次滚动会继续追踪新增内容。

## 固定本次滚动的目标

在[分页回归测试](../../internal/app/workspace_recommendation_test.go#L36)中，每次滚动前先完成一次绘制，再按当前网格末行定位。网格可能含页头和多列卡片，素材数量不能直接用作行号。

```go
if err := driver.Paint(); err != nil {
    t.Fatal(err)
}
list := &g.feeds[2].lists[0]
list.ScrollTo(g.gridPositions[list].layout.rows-1, ui.ListEnd)
```

每次滚动后继续驱动绘制，等目标数量达到且加载完成，再发起下一次滚动。保留总请求数恰好为 3 的断言。仅增加等待时间或放宽请求次数会掩盖重复加载。

修复见提交 `d92d8ed`。升级 [Viva 依赖](../../go.mod) 时可核对其 `base/list.go` 中的 `ScrollToEnd`、`scrollTarget` 和 `AtEnd`，再重复运行上面的测试。
