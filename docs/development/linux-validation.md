# Linux 0.2.0 验证记录

日期：2026-12-03。环境：Deepin 25、amd64、DDE/X11、KWin、1920×1080 主显示器。
Go：1.26.11。Viva：`1ae779f95d3daab7593d2b8b3d80e9748230f111`，已固定在 `go.mod`。

## 自动化检查

| 检查 | 结果 |
| --- | --- |
| `go test ./...` | 通过，涵盖扫描、筛选、界面操作、图片、视频定位和守护协议。 |
| `go test -race ./...` | 通过。 |
| `go vet ./...` | 通过。 |
| Windows amd64 `go test -c` | 通过，未在 Windows 桌面运行。 |
| `desktop-file-validate packaging/deskitty.desktop` | 通过。 |
| `git diff --check` | 通过。 |

## 真实桌面验证

- `TestNativeStaticWallpaper`：带中文及空格的数据目录可以导入并设置图片，原壁纸恢复成功。
- `TestNativeDesktopVideo`：视频帧和播放位置推进，不改变输入焦点，窗口位于 DDE 下方，退出后窗口消失。
- 原生动态测试退出后验证壁纸 URI 和原始桌面不透明度属性均已恢复。
- `DESKITTY_TEST_DESKTOP_VISUAL=1`：真实合成截图中视频、图标和 Dock 同时可见。
- 已记录一次合成验收：约 188 万红色视频像素、7.7 万图标匹配像素及 7600 个 Dock 匹配像素。
- KWin 原始 override-redirect 方案会遮挡图标，已替换为受管理的 desktop 类型窗口。
- 透明背景本身不足以触发 KWin 正确合成；播放时临时使用 99% 桌面不透明度，结束恢复原值。
- 配置确认不代表背景过渡动画完成；视觉测试等待 3 秒再检查画面，避免在切换中途截帧。
- `TestNativeDesktopWallpaperSwitching`：动态 A→动态 B→静态→动态 C→停止全部通过，最后恢复用户原壁纸。
- 素材库实际渲染截图确认：中文名称、图片缩略图、视频预览帧、筛选、排序和卡片滑块均正常显示。
- orca-computer-use 在本机会话无法访问 AT-SPI；界面操作由 Viva Driver 测试验证，图像由 X11 截图检查。

原生测试必须在关闭其他 Deskitty 实例的空闲桌面执行，避免用户同时操作影响测试。
常规测试默认跳过原生桌面操作；视觉测试额外需要 ImageMagick 的 `import`。

## 安装包

- `bash scripts/build-deb.sh 0.2.0` 成功生成 `dist/deskitty_0.2.0_amd64.deb`。
- apt 模拟安装的依赖解析成功；随后已在本机实际安装，`dpkg-query` 返回 `install ok installed 0.2.0`。
- `/usr/bin/deskitty --version` 返回 `Deskitty 0.2.0`；已观察到安装版本的主窗口运行。
- 桌面入口、图标和依赖许可已包含在包内；包内文件归属 root，二进制权限为 0755。
- 卸载只执行了 `apt-get -s remove deskitty` 模拟检查，确认只移除 Deskitty；保留本机已安装的应用。
- 最终源码提交、Go/Viva 版本、构建系统及 SHA-256 随安装包放在 `dist/`，包内亦含构建信息。

## 交付边界

支持 Deepin 25 amd64 X11，不宣称支持 Wayland、其他 Linux 桌面或 ARM64。
视频采用 FFmpeg 软件解码，限制长边 1920 像素、30 FPS，静音。
本次未做 Windows 原生桌面回归、长期功耗测试或系统重启验收。
崩溃恢复以独立守护进程和管道 EOF 实现；其协议有自动化测试，正常退出恢复已实测，但未强杀用户会话验证。
安装包不包含在线素材、自动启动或自动升级功能。
