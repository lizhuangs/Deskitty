# Windows 视频内存诊断

## 当前结论

2026-12-05 收到反馈：静态壁纸约 400 MB，播放本地 MP4 后约 2–3.3 GB，
偶发超过 5 GB；切回静态壁纸后占用不会立即回落，并出现过暂时黑屏。
这些现象尚不能区分解码器峰值、驱动缓存、Go 堆保留和资源泄漏。

代码检查确认，Windows 视频预览原来在后台 goroutine 创建、释放播放器，
与 Viva 播放器的 UI 线程使用约束不符。现在创建和关闭清理在 UI 线程执行，
关闭完成信号仍在播放器释放和资源回调之后发出。
此修正尚未在用户的 Windows 视频样本上验证，不能视为高内存问题已解决。

连续切换还有一处确定的资源重叠：原实现先启动新播放器，首帧就绪后
才异步关闭旧窗口，下一次切换也不等待窗口销毁。
Windows 现改为先关闭旧动态壁纸，等原生窗口销毁及播放器 Close 返回，
再在下一次 UI 调度中创建新播放器。动态→静态→动态同样等待先前的清理。
因此切换过程中可能短暂显示系统静态背景；新视频加载失败时保留系统静态背景。
此改动减少播放器重叠，不能保证驱动立即归还全部内存，也不代表已解释单播放器的高占用。

## 采样步骤

各平台设置页的「内存诊断」区域提供「记录内存诊断日志」开关，默认开启。
修改开关后点击「保存」立即生效，并保存到设置中；关闭后停止采样和写入，
重启也不会重新开启。现有日志保留，便于需要时查看。

同一区域显示完整日志路径。「清除诊断日志」立即删除当前和上一份轮转日志，
与后台写入互斥；诊断仍开启时，后续采样或播放器事件会重新生成日志。
如需清除后保持无日志，先关闭诊断，再点击「清除诊断日志」。

Linux 默认路径为 `~/.cache/Deskitty/diagnostics/memory.jsonl`（遵循 `XDG_CACHE_HOME`），
记录 Go runtime、进程 RSS 和虚拟内存；播放器计数目前仅在 Windows 提供。
其他平台记录 Go runtime 指标。设置页显示本机实际路径。

1. 在设置中确认「记录内存诊断日志」已勾选。
2. 先使用静态壁纸等待 30 秒，获得基线。
3. 关闭自动切换，应用问题视频，保持播放至少 2 分钟。
4. 手动切到静态壁纸，继续等待至少 2 分钟。
5. 如果出现黑屏或明显内存峰值，记下时间。
6. 退出程序，收集 `%LOCALAPPDATA%\Deskitty\diagnostics\memory.jsonl`。
   一并保留同目录的编号归档（如 `memory.jsonl.1`）和旧版的 `memory.jsonl.previous`。当前日志达到 1 MiB 后，下次写入时轮转。含当前日志最多保留 30 份，超出时删除最早的归档。

诊断按 15 秒间隔采样，并在视频打开前、首帧就绪及关闭后记录。
日志只保存在本机，包含素材文件名，不记录视频内容；不开放网络诊断端口。
每份日志约 1 MiB 时轮转，最多保留当前和上一份。

## 字段解读

- `private_bytes`：Windows 进程私有提交内存；包含 Go 之外的原生分配。
- `working_set`：Windows 进程工作集，含共享页，不等同任务管理器默认列。
- `go_heap_alloc`、`go_heap_inuse`：Go 对象和 Go 堆使用量。
- `go_heap_idle`、`go_heap_released`：空闲 Go 堆及其中已归还系统的部分。
- `go_sys`：Go runtime 从系统取得的内存，不代表进程总内存。
- `gc_count`、`goroutines`：垃圾回收次数和 goroutine 数量。
- `desktop_players`、`preview_players`：已成功打开但尚未完成 Close 调用的播放器数。
- `video_ready` 的 `width`、`height`：播放器报告的视频尺寸。
- `video_closed`、`preview_closed`：已执行对应播放器关闭调用。

如果进程内存远高于 Go 堆，需要进一步检查 Media Foundation、D3D 和显卡驱动；
单靠 Go heap profile 无法解释这部分。日志不直接测量专用或共享 GPU 内存。
不要用强制 GC 或清空工作集代替定位原因。

## 切换详情时窗口无响应

若日志出现 `ui_unresponsive`，请先查看 `go_stacks`。如果同一 UI 线程在播放器释放期间再次进入 `previewTask.close`，可按[播放器重复关闭死锁排查步骤](../.workflow/knowhow/RCP-20261212-1515.md)核对调用栈并执行回归测试。

## 本地构建

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build \
  -ldflags "-H windowsgui -s -w -X main.version=$(bash scripts/release-version.sh)" \
  -o Deskitty.exe .
```

Linux 上运行测试和 Windows 交叉编译，只验证通用逻辑和编译正确性；
原生播放内存、黑屏及资源释放必须在 Windows 上验证。
