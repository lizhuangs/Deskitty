# 企鹅桌面壁纸导出

1. 在企鹅桌面里预览静图，或应用壁纸以保存原图或完整视频。预览图需要达到下方的尺寸要求才会导出。
2. 在资源管理器中打开 `E:\images`，双击 `export_deskgo_wallpapers.bat`。
3. 查看窗口中的统计结果。按任意键关闭窗口。

| 保存内容 | 输出目录 |
| --- | --- |
| 达到 1080p 的静态壁纸和缓存预览图 | `E:\images\wallpaper\static` |
| 动态壁纸 | `E:\images\wallpaper\dynamic` |
| 来自 DeskWP 的动态壁纸 | `E:\images\wallpaper\dynamic\DeskWP` |

脚本读取当前 Windows 用户的 `%APPDATA%\Tencent\DeskGo`。静图按实际格式添加后缀，MP4 直接复制。可以反复双击运行，目标目录中已有同名文件时会跳过，原文件保留在企鹅桌面的应用数据目录。

所有静态图片都要求短边至少 1080 像素且长边至少 1920 像素，符合要求的预览图也会导出到 `static`。脚本从 CEF 的 `Cache_Data` 导出 PNG、JPEG 和 WebP，按内容去重。窗口中的 `Cached images saved` 显示本次新增的缓存图片数，`below 1080p` 显示因尺寸不足而跳过的数量。

窗口中的 `Saved` 表示本次新增，`already saved` 表示已存在并跳过，`errors` 表示处理失败。如果提示找不到 `python`，请确认 Python 3.10 或更高版本已安装，并且 `python` 命令可以在终端中运行。批处理文件与同名的 `.py` 文件需要放在同一目录。

脚本用 Pillow 读取图片尺寸。如果提示缺少 `PIL`，在终端运行 `python -m pip install Pillow`。

旧版导出的缓存图片和移出的低分辨率静图保存在 `E:\images\DeskGo\previous-static-export-ublwftrn`。远程列表翻页和原文件下载方法见同目录的 [README.md](README.md)。
