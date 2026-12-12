# 本地开发阶段 本地素材库与在线壁纸验证

日期：2026-12-03。Linux 验收平台：Deepin 25 amd64 / DDE X11。

## 已实现

- 顶部动态壁纸、静态壁纸、本地目录三入口。
- 多目录素材合并、跨启动恢复、仅最新选择目录的递归事件监听与增量扫描。
- 历史目录手动刷新、不可用目录记录保留、在线下载索引登记。
- 在线列表/详情、底部分页、失败重试、各入口推荐/收藏的独立滚动位置。
- 在线卡片点击预览，右键设置壁纸、下载及本机收藏。
- 正式下载与预览缓存分离，默认图片原图、视频完整1080p，下载完成才应用。
- 同项任务复用、关闭后重开预览、最后一次设置意图优先。
- 本地删除确认、系统回收站、另行确认的永久删除、预览/播放句柄释放。
- 图片预览和视频探测在后台执行，图库仅渲染可见网格行。
- 窗口位置、大小、最大化恢复，以及 Linux 高 DPI 坐标换算。
- 图片预览立即复用已有卡片缓存，高清图在同一窗口后台替换。
- 列表溢出时常显可拖动滚动条，向下滚动后右下角显示纯箭头回顶部按钮。

## 自动化验收

若推荐列表滚动两次后请求超过 3 批，参见 [Viva 推荐分页回归排查](../.workflow/knowhow/RCP-20261212-1802.md)。

`go test`、`go test -race`、`go vet` 与 Windows amd64 测试交叉编译。

新增正常流程测试覆盖：

- 多目录合并、父子目录去重、启动恢复、最新目录自动发现、下载索引对账。
- 并发配置保存、收藏持久化、已取消预览任务后的有效新请求。
- 本地 HTTP 服务分页、原图下载与预览区分、缓存复用和 Pin 淘汰保护。
- UI 三入口切换、右键收藏不触发预览、滚动触底下一页。
- 推荐/收藏/动态/静态的独立滚动位置恢复。
- 删除取消保留文件、确认后仅删除临时目录的指定文件。
- 10,000 项网格每帧声明不超过 100 张卡片。
- 下载后调用壁纸设置并登记本地索引；A 慢 B 快时仅应用最后选择的 B。

## 原生与真实接口

`TestNativeWorkspaceOnlineBrowsing` 使用隔离配置/缓存目录和真实 X11 窗口，
点击动态、静态、本地入口，确认实际封面加载及切换响应。
0.3.1 修正推荐接口语义：`has_more=false` 和空游标仅结束当前推荐批次。
按官方客户端协议上报已展示卡片后，以空游标继续请求下一批并按 ID 去重。
真实界面滚动测试中，动态和静态分别从首批 24 项增长到 76 项。
正常游标分页与无游标推荐续批均有本地 HTTP/UI 回归测试。
协议核对来源：[DeskGo 推荐页客户端](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-C7EqvrNs.js)、
[浏览上报客户端](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperMediaVideo-sjjwhTb0.js)。

窗口位置、大小及最大化状态保存到配置目录 `Deskitty/window.json`。
Linux 原生四阶段测试覆盖移动缩放后重开、最大化后重开，并确认标题栏没有累积偏移。
100% 与 `VIVA_SCALE=2`（200%）分别实测通过；边框和工作区统一换算为逻辑坐标。
显示器变化时将窗口约束到当前可用工作区；关闭事件循环后同步保存。

原有静态设置、动态帧推进、动态/静态切换、播放期间主窗口点击回归通过。
测试结束恢复原桌面，常规测试默认不改变桌面。

## 滚动导航修复阶段 追加验证

- `TestImagePreviewShowsCachedBitmapImmediately`：首帧绘制缓存图片，高清替换后保留图片。
- `TestNativeProgressivePreviewKeepsWindow`：延迟高清读取时预览已打开，完成后原生窗口 ID 不变。
- `TestWorkspaceScrollbarAndBackToTop`：本地、动态、静态三入口可拖动 12 像素滚动条，点击返回首行。
- 图标修复阶段 补充绘制文本断言，确认按钮不绘制“回到顶部”，而是使用 `IconOnly` 矢量箭头。
- 该断言在旧实现失败，图标修复后通过；控件可访问名称与悬停提示继续保留。
- 0.3.2 真实在线分页回归：动态 75 项、静态 74 项，说明滚动导航改动没有阻止续批。
- 0.3.2 通过 Linux race、vet、Windows 测试交叉编译；图标修复阶段 通过 Linux 全量测试与 Windows 构建。
- 两版均完成 `.deb` 打包和本机升级；当前安装版本应以 `dpkg-query -W deskitty` 为准。

## 平台及交付限制

Windows 已交叉编译，原生 Shell 回收站、目录监听和壁纸设置仍需 Windows 真机验收。
Linux 仅承诺当前 Deepin X11 范围，不新增 Wayland 或其他桌面支持。
在线接口由第三方提供，其返回条数与后续可用性不由本程序保证。
收藏仅保存在本机，无账号与云同步；退出后不自动重新启动动态壁纸。

## 复测入口

```bash
scripts/go-linux.sh test ./...
scripts/go-linux.sh test -race ./...
scripts/go-linux.sh vet ./...
DESKITTY_TEST_ONLINE=1 scripts/go-linux.sh test -run '^TestNativeWorkspaceOnlineBrowsing$' -v .
```

真实桌面播放验收使用 `DESKITTY_TEST_DESKTOP=1`；不要与用户正在进行的桌面操作并发执行。
