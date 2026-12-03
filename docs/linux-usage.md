# Deskitty Linux 使用说明

## 支持环境

首版目标：Deepin 25、amd64、DDE、X11，主显示器、当前工作区。
动态壁纸需要启用桌面合成和可用的 Vulkan 驱动；不支持 Wayland 或其他桌面环境。
应用管理本地 JPEG、PNG、WebP 和 MP4，并内置在线动态/静态壁纸浏览、下载和本机收藏。
视频通过系统 FFmpeg 解码为 BGRA 帧，最高按 1920 像素长边、30 FPS 播放，静音。
使用软件解码，大分辨率视频会增加 CPU 占用；建议使用 1080p 素材。

## 安装和启动

在安装包所在目录运行：

```bash
sudo apt install ./deskitty_0.3.2_amd64.deb
deskitty
```

也可以在应用菜单中打开 Deskitty。安装时由 apt 解析 FFmpeg、Vulkan、文本渲染和桌面服务依赖。
确认版本：`deskitty --version`。直接浏览目录：`deskitty --directory "$HOME/Pictures"`。

## 使用

1. 在「本地目录」点击「选择目录…」，递归添加素材；多个目录合并保留，退出后自动记忆。
2. 使用类型筛选、大小排序和卡片大小滑块浏览素材。
3. 点击图片或视频卡片打开预览；视频支持暂停和进度调整，Esc 关闭预览。
4. 右键卡片，选择「设为静态壁纸」或「设为动态壁纸」。
5. 动态播放时可点击「停止动态壁纸」，恢复原有系统背景；关闭应用也会恢复。

本地只自动监听最后选择的目录，历史目录在启动或手动刷新时同步。
「目录管理」可筛选或移除目录；移除目录不删除文件。
在线「动态壁纸 / 静态壁纸」滚动接近底部加载下一页；服务端返回结束时显示已全部加载。
在线右键可设为壁纸、收藏或下载，点击卡片放大预览；下载默认存入系统图片目录下 Wallpapers。
本地右键「删除…」确认后移入回收站；失败时需另行确认才永久删除。
收藏只保存在本机，取消收藏不会删除已下载文件。

关闭预览不影响动态壁纸。最小化主窗口时继续播放，退出应用时停止。
动态播放会临时设置当前工作区的透明背景，将独立视频层放在图标下方；图标和任务栏继续由 DDE 管理。
Deepin 25 的 KWin 需要将桌面图标层临时设为 99% 不透明度才能合成下方视频，图标颜色会有极轻微变化；停止后恢复原值。
跨工作区或切换主显示器后，先停止现有动态壁纸，再在目标工作区重新设置。
同一用户只允许一个 Deskitty 实例，后台恢复完成前重复启动会退出并在终端提示。
检测到用户从系统设置更换背景后，应用停止动态播放并保留新背景。
正常退出和主进程异常终止时均尝试恢复原壁纸；恢复需要用户会话 D-Bus 服务仍可用。
首次设置会有视频读取和桌面准备时间，未成功时界面显示具体原因。

## 数据与卸载

配置、目录索引和收藏保存于 `${XDG_CONFIG_HOME:-$HOME/.config}/Deskitty/`；预览缓存保存于系统用户缓存目录。
独立 Python 下载脚本仍可使用，GUI 在线功能不依赖 Python。
静态图片副本保存在 `${XDG_DATA_HOME:-$HOME/.local/share}/deskitty/wallpapers`，删除源图不影响已设置的静态壁纸。
卸载前先关闭应用：

```bash
sudo apt remove deskitty
```

卸载不删除用户的壁纸副本，不更改系统静态背景。
如果准备手动清理用户数据，先在系统设置中换用其他壁纸。

## 从源码构建

需要 Linux amd64、Go 1.26.0 或更新版本、Git、Python 3、`dpkg-deb`、FFmpeg 和前述运行时依赖。
`go.mod` 固定 Viva 来源及提交，无需相邻的 `../viva` 目录。

```bash
scripts/go-linux.sh test ./...
bash scripts/build-deb.sh 0.3.2
```

可通过 `GO_BIN=/path/to/go` 指定 Go。输出在 `dist/`，包含 `.deb`、SHA-256 和构建记录。
需要代理时按本机网络配置设置 `HTTPS_PROXY`、`GOPROXY`，不要修改仓库中的依赖版本绕过下载问题。
包内 `/usr/share/doc/deskitty/build-info.txt` 记录源码、Go 和 Viva 版本，`licenses/` 保存依赖许可。

## 验证与排查

常规 `scripts/go-linux.sh test ./...` 不改系统背景。原生桌面测试需显式设置环境开关并在可交互的 DDE/X11 会话运行。
`DESKITTY_TEST_DESKTOP=1 scripts/go-linux.sh test -run '^TestNative' -v .` 会短暂更改并恢复背景。
追加 `DESKITTY_TEST_DESKTOP_VISUAL=1` 可截图验证视频、图标和任务栏层级，需系统 `import`（ImageMagick）命令；测试会临时切换到显示桌面并恢复原状态。
启动失败时从终端运行 `deskitty` 查看日志；先检查 Vulkan 驱动、桌面合成以及会话 D-Bus。
视频失败时检查文件是否可由 `ffprobe` 读取和 `ffmpeg` 解码。
本版本面向上述 Deepin 环境，Debian 包格式不代表所有 Debian/Ubuntu 桌面均已适配。

Linux 源码运行请使用 `scripts/go-linux.sh run .`。该入口在 `.build/` 中为固定的 Viva 依赖应用事件调度补丁，避免持续视频帧阻塞其他窗口输入；打包脚本自动使用相同补丁。直接 `go run .` 不包含此修复。
