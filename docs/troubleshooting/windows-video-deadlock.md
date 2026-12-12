# Windows 切换动态壁纸详情时播放器重复关闭死锁

## 适用场景

从动态壁纸详情页点击推荐卡片后，窗口持续无响应。2026-12-12 的案例中，桌面预览在 14:52:17 已关闭，应用在 14:52:28 记录了 `ui_unresponsive`，Windows 在 14:53:18 记录了事件 1002。

## 如何确认

1. 在 Windows 应用程序事件日志中核对进程和时间。事件 1001 的 `AppHangB1` 和事件 1002 可以确认挂起，具体原因需要结合调用栈判断。
2. 在 `%LOCALAPPDATA%\Deskitty\diagnostics\memory.jsonl` 或轮转文件 `memory.jsonl.previous` 中找到同一进程、同一时段的 `ui_unresponsive`，展开 `go_stacks`。
3. 检查同一个 UI goroutine 中是否两次出现相同地址的 `previewTask.close`。从栈底向上看，外层通过 `previewTask.finish` 进入 `Player.Close`，原生调用触发同步重绘，内层再次进入 `loadDiscoveryDetail` 和 `previewTask.close`，最终停在 `sync.Once.doSlow` 等锁。

外层清理必须等重绘返回才能完成，内层却在等外层完成。即使只有一次点击，也能形成这个循环等待。

## 修复与验证

- 在 [preview.go](../../internal/app/preview.go) 的互斥锁内检查并设置 `closed`，重复关闭直接返回。仅靠 `sync.Once` 无法防止同一线程重入等待。保留 Windows UI 线程清理约束，播放器和回调全部完成后再关闭 `done`。
- 在 [workspace_detail.go](../../internal/app/workspace_detail.go) 中先切换或清空当前页面，再取消桌面预览并关闭旧页。清理返回后再次核对当前页面，避免启动已经过期的加载。
- 运行以下回归测试，确认重入关闭只清理一次，重绘时看到新页面，导航历史没有重复项。

```powershell
go test ./internal/app -run 'TestPreviewWorkReentrantClose|TestDiscoveryDetailSwitchDuringPlayerCleanup' -count=100
```

在交互式 Windows 桌面上，将 `DESKITTY_TEST_DESKTOP` 设为 `1`，将 `DESKITTY_TEST_LIBRARY` 指向含有 `dynamic/*.mp4` 的媒体库根目录。运行 `go test ./internal/app -run '^TestNativeDiscoveryDetailVideoPlayback$' -count=1 -v`，确认测试实际执行，连续切换 4 次后播放进度仍能推进，退出后播放器计数恢复到初始值。

修复和回归测试见提交 `acef7d7`。相关日志字段见 [Windows 视频内存诊断](windows-memory-diagnostics.md)。
