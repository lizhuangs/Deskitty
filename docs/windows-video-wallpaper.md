# Windows 动态壁纸实现

Deskitty 可以用 Go 和 Viva 播放本地 MP4，再把播放窗口挂到 Explorer 的桌面背景层。Viva 负责解码、循环和提交帧。Windows 后端负责寻找桌面宿主、创建子窗口和在 Explorer 重启后恢复挂载。

## DeskGo 5.1.6.11 的实现线索

1. `QMWallPaper64.exe` 下载或复用本地 MP4，并通过 IPC 把壁纸 ID 和本地路径交给管理器。普通动态壁纸保存在 `%APPDATA%\Tencent\DeskGo\DynamicWallPaper`。此前验证过一份本地 MP4 与 CDN 原文件的 SHA-256 相同。
2. `WallPaperMgrCore.dll` 的诊断字符串显示，管理器等待 `DeskDynamicWallpaper64.exe` 发出 `READY`，再发送带本地路径的 `PLAY`。`ConFile.dat` 中可见 `CFG_CURDYNWALLPATH` 和 `CFG_DESKPAPER_IS_DYNAMIC`，对应路径和模式的保存线索。
3. `DynamicWallpaper64.dll` 会查找 `Progman`、`SHELLDLL_DefView` 和 `WorkerW`。诊断字符串显示两种候选布局，即 `Progman` 下的子 `WorkerW`，以及承载 `SHELLDLL_DefView` 的顶层窗口之后的兄弟 `WorkerW`。创建渲染窗口后，它调用 `SetParent`，并检查实际父窗口是否为预期的 `WorkerW`。
4. 播放器 DLL 中的 `MFCreateSourceReaderFromURL`、`MFDecoder` 和 `D3D11Renderer` 线索指向 Media Foundation 读取视频、D3D11 渲染帧的链路。诊断信息还涵盖渲染窗口失效、脱离父窗口和重新绑定。

以上挂载和播放顺序来自静态线索。当前 Windows 上的实际窗口树、唤起 `WorkerW` 的消息编号和运行时调用顺序尚未实测。Explorer 的内部窗口结构需要按 Windows 版本验证。 [Microsoft SetParent](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setparent) · [Microsoft Media Foundation Source Reader](https://learn.microsoft.com/en-us/windows/win32/api/mfreadwrite/nf-mfreadwrite-mfcreatesourcereaderfromurl)

## Viva 中可以复用的部分

本地 Viva 源码位于 `E:\workspace\opensource\viva`，检查时的提交为 `c2a8373`。Windows 视频后端使用 `IMFMediaEngine`，已有 GPU 视频渲染链路。可参考 `examples/guides/video/main.go`，用 `ui/video` 加载本地文件。

```go
player, err := video.Open(mp4Path)
if err != nil {
    return err
}
defer player.Close() // 放在拥有播放器、直到窗口退出才返回的函数里。
player.Fit(video.Cover)
player.SetMuted(true)
player.SetLoop(true)
player.Play()

// 在 Viva 页面回调中，用实际的 ui.C 调用。
video.View(c, "Wallpaper", player).Fill()
```

代码入口见 [视频示例](https://github.com/vivaui/viva/blob/c2a8373/examples/guides/video/main.go) 和 [Windows 媒体后端](https://github.com/vivaui/viva/blob/c2a8373/internal/media/mf_windows.go)。

## Windows 桌面窗口接入

1. **定位背景宿主。** 枚举 Explorer 的顶层和子窗口，定位包含 `SHELLDLL_DefView` 的图标层，再核对附近的 `WorkerW` 候选。记录候选 HWND、类名、父窗口和矩形。找不到有效候选时，返回可诊断的错误。
2. **创建壁纸专用子窗口。** Viva 的 `internal/platform/windows/window_windows.go` 中，`OpenWindow` 当前用父窗口参数 `0` 调用 `CreateWindowExW`，随后用该 HWND 初始化渲染器。壁纸模式可在创建时直接传入选中的宿主 HWND，使用 `WS_CHILD`、无边框样式和不激活的显示路径。如果改为先建窗口再调用 `SetParent`，需同步调整 `WS_POPUP` 和 `WS_CHILD`，并检查挂载结果。 [Viva Windows 窗口后端](https://github.com/vivaui/viva/blob/c2a8373/internal/platform/windows/window_windows.go) · [Microsoft SetParent](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setparent)
3. **设置大小并呈现视频。** 首版按宿主客户区设置窗口尺寸，使用 `video.Cover` 填满。扩展到多屏时，每个渲染窗口按对应显示器的矩形布局，并把屏幕坐标映射到宿主客户区，覆盖负坐标和混合 DPI 的布局。
4. **恢复桌面挂载。** 将选中的 MP4 路径与当前渲染窗口分别管理。Explorer 重启、宿主失效或窗口脱离父级时，重新定位宿主并重建渲染窗口，再恢复播放。应用退出时释放自己的播放器和窗口。

## 验证顺序

1. 先创建单屏纯色子窗口，确认它位于图标后方，桌面图标可点击、任务栏可用，窗口没有抢焦点或出现在任务栏。
2. 换成 Viva 播放本地 MP4，验证铺满、静音、循环和退出清理。
3. 验证 Explorer 重启后重新挂载。引入多屏后，再检查切换主屏、拔插显示器和 DPI 变化。

## Deskitty 当前实现

Deskitty 先以不激活的小窗口启动 Viva 播放器，等画布产生视频纹理后才切换窗口样式，将其挂到通过校验的 `WorkerW`，再铺满主显示器。图库的 MP4 缩略图由后台线程使用 Windows Shell 生成。视频预览与桌面壁纸各自持有播放器。 [Microsoft IShellItemImageFactory::GetImage](https://learn.microsoft.com/en-us/windows/win32/api/shobjidl_core/nf-shobjidl_core-ishellitemimagefactory-getimage)

本机 Windows 构建 26300 已验证原生视频缩略图、桌面宿主挂载、挂载后的视频纹理提交、循环播放和退出清理。宿主失效时应用会重试挂载，真实 Explorer 重启和多显示器布局仍待实测。
