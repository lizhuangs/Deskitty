# 故障排查

按现象选择排查记录。可在仓库根目录运行 `rg -n '关键词' docs/troubleshooting` 检索日志事件、函数名和测试名。

| 现象 | 适用范围 | 排查记录 |
|---|---|---|
| 轮换后壁纸副本重复，浏览后封面或预览缓存持续增长 | 跨平台逻辑，Windows 已验证 | [壁纸副本与媒体缓存增长](#壁纸副本与媒体缓存增长) |
| 切换主题后按钮文字或输入提示看不清 | 跨平台配色，Windows 已验证 | [主题文字对比度不足](#主题文字对比度不足) |
| 进入动态或静态壁纸详情时主图先铺满再缩小 | Windows 已验证 | [推荐加载时主图缩小](#推荐加载时主图缩小) |
| 切换动态壁纸详情后窗口无响应 | Windows | [播放器重复关闭死锁](windows-video-deadlock.md) |
| 视频播放时进程内存升高或黑屏 | Windows | [视频内存诊断](windows-memory-diagnostics.md) |
| 播放动态壁纸时主窗口点击无响应 | Linux | [多窗口输入问题](linux-input-fix.md) |
| 设置静态壁纸耗时较长 | Linux | [静态壁纸性能排查](linux-static-performance.md) |
| 滚动两次却请求多批推荐数据 | 跨平台 | [Viva 推荐分页回归测试](viva-pagination.md) |

维护记录时，请写明复现条件、判断根因的证据、修复方法、回归测试命令和对应的 Git 提交。相同问题优先补充原文，并标明验证过的平台。

## 壁纸副本与媒体缓存增长

在 Windows 上检查 `%LOCALAPPDATA%\Deskitty`。一次实测中，`wallpapers` 的 106 张图片按 SHA-256 分组只有 58 种内容。旧版每次设置静态壁纸都会生成随机文件名并保留成功副本。另一次检查中，`preview-hd/dynamic` 的 36 个视频和 `cover/dynamic` 的 925 张封面各自内容都不同。原清理流程漏掉了高清预览，封面只有容量限制。

提交 `c2acf47` 按源文件内容复用静态副本。成功应用后保留本次副本和最近的 4 个历史副本，旧版随机数字文件名也计入。设置失败时保留已有历史。启动或成功写入缓存后，按最近使用时间清理，整个 `cover` 最多保留 256 个文件，整个 `preview-hd` 最多保留 20 个文件，两者和 `preview` 共用 512 MiB。下载中的临时文件、已绑定的预览和最近一分钟内使用的文件受保护，超限时一分钟后再检查一次。永久下载目录不参与清理。

Windows amd64 已通过 `go test ./...` 和 `go build ./...`。可用 `go test ./internal/app -run 'TestWallpaperRetention|TestWallpaperConversionAndInvalidSource|TestMediaCache|TestDownloadDirectory'` 回归。自动化测试使用临时目录和模拟的桌面设置回调。多显示器切换、Linux 和 macOS 的真实桌面轮换仍需真机验证。

## 主题文字对比度不足

切换到磷光终端等深色主题时，浅色按钮上的文字也接近白色。旧配色只覆盖主色，沿用了 Viva 深色预设的浅色按钮文字。磷光终端的按钮前景与背景对比度仅为 1.22:1。浅色主题的部分输入提示也因沿用默认灰色而难以辨认。

提交 `020dcfe` 将按钮文字、选区文字和辅助文字与背景配套设置。新增主题时，在 Windows amd64 上运行 `go test ./internal/app -run 'TestWindowThemeContrast|TestSettingsThemePreviews'` 检查配色并逐项切换。对比度测试检查主题定义中的颜色，禁用控件的透明度和各平台实际字体渲染仍需真机确认。

## 推荐加载时主图缩小

从首页打开在线壁纸详情时，热门推荐异步返回。原布局用热门列表是否为空决定是否分栏。在宽度为 920 的测试窗口中，动态和静态壁纸的主图宽度都从 869 缩到 641。

提交 `f86d0ac` 在创建详情页时就标记推荐加载状态，避免关闭旧播放器触发同步重绘时漏掉首帧。内容宽度达到 620 时，加载期间预留右栏。推荐为空或请求失败后恢复全宽，窄窗口始终使用单栏。

在 Windows amd64 上运行 `go test ./internal/app -run TestDetailPreviewBoundsWhileLoadingRecommendations`，检查五种语言下推荐返回前后的主图位置和尺寸，以及缩窄窗口后的单栏宽度。测试使用 UI 驱动，原生视频播放时的视觉效果仍需真机确认。

[返回项目文档索引](../README.md)
