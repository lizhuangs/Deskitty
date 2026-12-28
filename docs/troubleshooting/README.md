# 故障排查

按现象选择排查记录。可在仓库根目录运行 `rg -n '关键词' docs/troubleshooting` 检索日志事件、函数名和测试名。

| 现象 | 适用范围 | 排查记录 |
|---|---|---|
| 仅托盘模式下登录和完全退出后重开都弹出首页 | Linux X11 | [无合成器时仅托盘启动](#无合成器时仅托盘启动) |
| 选择仅托盘后登录仍弹出主窗口 | Deepin | [登录时重复启动](#登录时重复启动) |
| Windows、Linux 或 macOS 未取得运行器，发布步骤被跳过 | GitHub Actions | [运行器分配失败](#运行器分配失败) |
| 发现新版后只能反复检查、Gitee 上传报 Broken pipe | Linux、GitHub Actions | [发布同步与客户端更新](#发布同步与客户端更新) |
| 轮换后壁纸副本重复，浏览后封面或预览缓存持续增长 | 跨平台逻辑，Windows 已验证 | [壁纸副本与媒体缓存增长](#壁纸副本与媒体缓存增长) |
| 切换主题后按钮文字或输入提示看不清 | 跨平台配色，Windows 已验证 | [主题文字对比度不足](#主题文字对比度不足) |
| 进入动态或静态壁纸详情时主图先铺满再缩小 | Windows 已验证 | [推荐加载时主图缩小](#推荐加载时主图缩小) |
| 切换动态壁纸详情后窗口无响应 | Windows | [播放器重复关闭死锁](windows-video-deadlock.md) |
| 视频播放时进程内存升高或黑屏 | Windows | [视频内存诊断](windows-memory-diagnostics.md) |
| 播放动态壁纸时主窗口点击无响应 | Linux | [多窗口输入问题](linux-input-fix.md) |
| 设置静态壁纸耗时较长 | Linux | [静态壁纸性能排查](linux-static-performance.md) |
| 滚动两次却请求多批推荐数据 | 跨平台 | [Viva 推荐分页回归测试](viva-pagination.md) |

维护记录时，请写明复现条件、判断根因的证据、修复方法、回归测试命令和对应的 Git 提交。相同问题优先补充原文，并标明验证过的平台。

## 无合成器时仅托盘启动

Deepin 25 X11 上，若登录和手动冷启动都弹出首页，运行 `journalctl --user -b -g 'Start tray-only mode|Create system tray'`。0.1.4 实测三次均记录 `platform: a transparent drag preview is unsupported`。当时 X11 的 `_NET_WM_CM_S0` 没有所有者，Viva 无法创建透明预览窗口，程序随即回退到显示首页。

提交 `e9c2cd1` 改用无需合成器的通知窗口维持 Linux 事件循环。由于 Hide 异步执行，`scripts/go-linux.sh` 还会跳过专用窗口类 `deskitty-tray-keeper` 的首次映射。直接运行未打补丁的 Go 构建无法保证后台窗口从未映射。

运行 `DESKITTY_TEST_TRAY=1 xvfb-run -a bash scripts/go-linux.sh test ./internal/app -run TestTrayKeeperWithoutCompositor -count=1 -timeout 20s`。已用无合成器的 Xvfb 和独立配置验证完整程序，冷启动只有未映射的后台窗口，再次启动可打开首页。真实桌面重新登录和点击托盘图标仍需验证。

## 登录时重复启动

如果手动从完全退出状态启动能进入托盘，登录桌面却弹出主窗口，先用 `journalctl --user -b | grep -i deskitty` 检查登录时是否同时拉起了 `deskitty` 和 `deskitty-login`。本机日志显示两者在同一秒启动，且 `~/.config/autostart/` 下两个入口均指向同一个程序。第二次启动会请求已有实例显示主窗口。

提交 `e664d24` 在注册和迁移登录项时识别 Deepin 已启用的同一程序入口，保留系统生成的 `deskitty.desktop`，仅清理符合程序模板的重复 `deskitty-login.desktop`。如需关闭保留的系统入口，在 Deepin 启动管理中操作。若登录时只有一个进程，还应检查日志中的 `Create system tray`，托盘不可用时程序会显示主窗口。

运行 `go test ./internal/app ./internal/desktopinstance -run 'TestDeepinLoginStartup|TestDesktopInstanceActivatesExistingProcess'` 验证去重和单实例唤起。仍需在真实桌面重新登录，确认只有一次启动、托盘图标可点击且主窗口保持隐藏。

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

## 发布同步与客户端更新

在提交 `c5c8da2`（v0.1.1）的[发布任务](https://github.com/lizhuangs/Deskitty/actions/runs/49116398210)中，GitHub 已发布三端安装包和 SHA256SUMS.txt。Gitee 同步已校验 Windows 和 Linux，上传 macOS 时连接中断，日志在 `scripts/sync-gitee.ps1` 的 POST 请求处显示 `Broken pipe`。仅凭该日志无法判断哪一端关闭了连接。

客户端从 GitHub 查询版本。Linux 0.0.14 只有 Windows 安装包匹配逻辑，点击「检查更新」会再次查询同一版本。修复后，Deepin amd64 匹配带版本号的 DEB，验证来源、大小、SHA-256 和包内字段后再请求授权。缺少摘要或仅能取得标签时保留手动下载入口。

- 在已安装旧版的 Deepin 上运行 `DESKITTY_TEST_DEB_UPDATE=1 bash scripts/go-linux.sh test -count=1 -v ./internal/app -run TestReleaseLiveDebUpgrade`。已通过真实下载和 APT 模拟升级（0.0.14 → 0.1.1），不调用管理员授权。
- 运行 `go test ./internal/app -run 'TestRelease|TestAbout|TestDownloadInstaller'` 验证版本选择、五语操作入口和摘要校验。
- Gitee 的重试先查询同名附件。模拟验证了断连后服务端已保存、未保存及已有附件三种情况。2026-12-14 使用原标签脚本[重跑失败任务](https://github.com/lizhuangs/Deskitty/actions/runs/49116398210/attempts/2)，已补齐 macOS 附件并通过三端 SHA-256 校验。新脚本的自动重试仅经本地模拟验证。

## 运行器分配失败

[v0.1.3](https://github.com/lizhuangs/Deskitty/actions/runs/51126456605/attempts/1) 和 [v0.1.4](https://github.com/lizhuangs/Deskitty/actions/runs/51396481663/attempts/1) 的 macOS 任务没有执行步骤，结论为 cancelled。检查注解包含 `The job was not acquired by Runner` 和 `capacity constraints`。Windows 和 Linux 已完成，发布任务因依赖未满足而跳过。

从默认分支的 [自动重试工作流](../../.github/workflows/retry.yml) 检查判定结果。使用 `python3 -B -m unittest discover -s scripts -p test_retry_actions.py` 回归等待时间、次数和手动重跑优先级。[v0.1.4 第 4 次运行](https://github.com/lizhuangs/Deskitty/actions/runs/51396481663/attempts/4)由自动重试触发并发布成功。原策略（`a265bb5`）仅识别 macOS 运行器分配失败。Windows、Ubuntu 的同类故障已用模拟注解验证。
