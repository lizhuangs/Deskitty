# Deskitty

Deskitty 是一款桌面壁纸管理器，可以集中浏览多个本地目录里的图片和视频，也可以搜索、预览和下载在线壁纸。你可以手动挑选桌面背景，也可以让 Deskitty 定时从收藏中换一张。

![中文动态壁纸发现页，展示分类、轮播壁纸和新品飙升榜](docs/screenshots/discover-zh.png)

![英文动态壁纸详情页，展示「宁静海岸小屋」的预览和相似壁纸推荐](docs/screenshots/wallpaper-detail-en.png)

## 安装与平台支持

从 [GitHub Releases](https://github.com/lizhuangs/Deskitty/releases) 下载对应平台的安装包。

| 平台 | 安装方式 | 桌面壁纸能力 |
| --- | --- | --- |
| Windows x64 | 运行 EXE 安装向导 | 设置静态图片，或在各显示器的桌面图标后独立循环播放同一段 MP4 |
| Deepin 25 x64（DDE、X11） | 使用 apt 安装本地 DEB 包 | 支持静态和动态壁纸。动态播放作用于当前工作区的主显示器，需要启用桌面合成并具备可用的 Vulkan 驱动 |
| macOS（Apple Silicon） | 打开 DMG，将 Deskitty.app 拖入「应用程序」 | 支持静态壁纸、视频预览和动态桌面。Deskitty 运行期间，视频可在各显示器的桌面图标下方静音循环播放 |

## 界面语言

打开「设置 → 语言」，可在 **简体中文、English、繁體中文、日本語、한국어** 之间切换。选择立即生效，下次启动时继续使用。默认选项为「跟随系统」；系统首选语言均未匹配时使用英语。

菜单、托盘操作、预览按钮和已收录的在线壁纸分类会随界面语言切换。壁纸标题、作者标签和本地文件名保留原文。开发与维护细节见[界面国际化实现与问题记录](docs/development/internationalization.md)。

## 使用

在「设置 → 壁纸切换」中可以关闭遮挡暂停。默认情况下，全屏或最大化窗口遮住桌面时，动态壁纸会暂停，桌面重新露出后恢复播放。Windows 和 macOS 按显示器分别判断，Deepin X11 只在主屏播放。锁屏暂停独立于此开关，Deepin 依赖系统通过 `loginctl` 提供锁屏状态。

- **浏览本地素材**　打开「本地目录」，选择存放 JPEG、PNG、WebP 或 MP4 的文件夹。Deskitty 会递归扫描子目录。可以继续添加其他目录，再按图片或视频筛选。
- **挑选在线壁纸**　在「动态壁纸」「静态壁纸」中浏览，或使用「壁纸搜索」查找素材。点击卡片可预览，右键可收藏或下载。下载默认保存在系统图片目录下的 `Wallpapers` 文件夹。
- **更换桌面背景**　右键壁纸卡片，选择「设为静态壁纸」或「设为动态壁纸」。在设置中开启「自动切换壁纸」后，可选择切换间隔，并从在线静态壁纸、动态壁纸或「我的收藏」中选取来源。
- **本地轮换**　在本地页展开目录列表，右键目录并选「用此文件夹轮换」，或通过「选择文件夹」「选择壁纸」组合多个目录或逐张点选。确认后立即切换；没有定时间隔时默认每 30 分钟切换。在设置的「壁纸来源 → 本地目录」可调整轮换文件夹或查看已选壁纸数量。逐张更改请回到本地页的「选择壁纸」。随机模式下，本轮播完才会重复。

### 快捷键

在主窗口中，将鼠标移到壁纸卡片上，或用键盘聚焦卡片。按 `Ctrl+D` 下载在线壁纸，按 `Ctrl+P` 预览，按 `Ctrl+Enter` 设为壁纸。进入详情页后，这些操作始终针对当前壁纸，按 `Esc` 可逐层返回。

在「设置 → 快捷键」中点击要修改的按键，再按下新组合即可保存。可以使用 `Esc`、`F1` 至 `F12`，或用 `Ctrl`、`Ctrl+Shift` 搭配字母、数字或 `Enter`。点击「恢复默认快捷键」可一次重置全部绑定。

要单独清除快捷键，点击对应的按键，再按 `Backspace` 或 `Del`。点击「未绑定」可重新设置。

## 技术栈

开发和维护可查阅[项目文档索引](docs/README.md)和[故障排查记录](docs/troubleshooting/README.md)。

| 部分 | 实现 |
| --- | --- |
| 应用与界面 | Go 1.26 和 Viva 桌面 UI 框架。程序入口在 [main.go](main.go)，界面和壁纸管理逻辑在 [internal/app](internal/app)。Viva 依赖固定到项目使用的分支提交，见 [go.mod](go.mod)。 |
| 本地素材库 | SQLite 通过纯 Go 驱动 `modernc.org/sqlite` 保存素材索引，`fsnotify` 监听目录变化。 |
| 系统集成 | Windows 通过 Win32 将视频窗口挂到 Explorer 桌面层。Deepin 使用 X11、DDE 和 FFmpeg 实现动态壁纸。macOS 通过 CGO 调用 AppKit 设置桌面背景，并用 AVFoundation 生成视频缩略图。 |
| 构建与发布 | GitHub Actions 按正式 Git 标签构建 Windows、Linux 和 macOS 安装包，同时发布 SHA-256 校验文件。 |

Linux 环境与依赖见 [Deepin 使用说明](docs/development/linux-usage.md)。本地打包与发布步骤见 [Windows 安装包打包说明](docs/packaging/windows-packaging.md) 和 [GitHub 自动构建和发布](docs/packaging/github-release.md)。
