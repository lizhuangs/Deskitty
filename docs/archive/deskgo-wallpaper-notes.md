# DeskGo 壁纸保存与下载

以下结果来自本机 DeskGo 5.1.5.9 的应用数据、CEF 缓存，以及对腾讯列表、详情和文件地址的实际请求。

## 导出本机壁纸

1. 在企鹅桌面里预览静图，或应用壁纸以保存原图或完整视频。预览图的可用尺寸取决于网页缓存。
2. 双击 `E:\images\export_deskgo_wallpapers.bat`。它会调用同目录的 Python 脚本，结束后按任意键退出。
3. 到 `E:\images\wallpaper\static` 查看静图，到 `E:\images\wallpaper\dynamic` 查看视频。再次运行会跳过已导出的文件。

| 内容 | DeskGo 保存位置 | 导出目录 |
| --- | --- | --- |
| 高清静图 | `%APPDATA%\Tencent\DeskGo` 根目录 | `static` |
| 达到 1080p 的 CEF 缓存图片 | 下文的 `Cache_Data` | `static` |
| 动态壁纸 | `%APPDATA%\Tencent\DeskGo\DynamicWallPaper` | `dynamic` |
| DeskWP 视频 | `%APPDATA%\Tencent\DeskGo\DeskWP` | `dynamic\DeskWP` |

检查过的 5 张原图在 DeskGo 里都以 `.jpg` 命名，实际格式是 PNG。脚本按文件头添加正确后缀并保留原始字节。MP4 可以用视频播放器直接打开。导出脚本需要 Python 3.10 或更新版本以及 Pillow，可用 `python -m pip install Pillow` 安装 Pillow。

网页预览缓存位于 `%LOCALAPPDATA%\Tencent\DeskGo\cef_cache_qmwallpaper64\Default\Cache\Cache_Data`。其中完整的 WebP 图片可以复制出来并添加 `.webp` 后缀。本机观察到部分视频仅缓存了一段，只有缓存条目覆盖完整文件时才能按偏移重组。优先从应用数据目录或下面的远程地址取得完整视频。 [Chromium 分片缓存实现](https://raw.githubusercontent.com/chromium/chromium/main/net/disk_cache/blockfile/sparse_control.cc)

脚本只导出短边至少 1080 像素且长边至少 1920 像素的图片，横竖图适用同一规则。符合要求的预览图也保存到 `static`。脚本识别独立 `f_*` 缓存文件中的 PNG、JPEG 和 WebP，并按 SHA-256 跳过已保存到 `static` 的相同内容。

这次整理后，`static` 有 28 张符合尺寸要求的图片，`dynamic` 及其子目录有 16 个视频。旧版导出的缓存图片和移出的低分辨率静图保存在 `E:\images\DeskGo\previous-static-export-ublwftrn`。

## 远程资源地址

列表与详情由 `jprx.m.qq.com` 提供，媒体文件由 `wallpaper.m.qq.com` 提供。以下两个原版文件均已下载验证，SHA-256 与本机保存的对应文件一致。

| 壁纸 ID | 资源 |
| --- | --- |
| `916796720139264` | [原始 PNG](https://wallpaper.m.qq.com/images/origin/916796720139264/0bE9DJKJxUZcNuts1TlJsV.png) |
| `904419046670592` | [原始 MP4](https://wallpaper.m.qq.com/videos/origin/904419046670592/4NR6BkKogqRoGJRmMoEHsH.mp4) · [1080p](https://wallpaper.m.qq.com/videos/1080p/904419046670592/4NR6BkKogqRoGJRmMoEHsH.mp4) · [预览](https://wallpaper.m.qq.com/videos/preview/904419046670592/4NR6BkKogqRoGJRmMoEHsH.mp4) |

## 请求列表和翻页

向 `https://jprx.m.qq.com/api/v1/4665` 发送 JSON POST。`type = 1` 为动态壁纸，`type = 2` 为静态壁纸。初次请求的 `cursor` 为空字符串。使用响应中 `data.next_cursor` 的原值请求下一页，保持分类和 `X-Guid` 一致。列表在 `data.items`，`data.has_more` 为 `false` 时停止。客户端滚动接近底部时自动加载，通常每页请求 24 条。匿名请求已实测可用。 [腾讯客户端接口代码](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/index-Bo5Y95Ht.js) · [滚动加载逻辑](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-C7EqvrNs.js)

```powershell
$headers = @{ 'X-Guid' = [guid]::NewGuid().ToString('N') }
$request = @{
    type = 2
    category_l1_id = 0
    category_l2_id = 0
    cursor = ''
    page_size = 2
}

for ($page = 0; $page -lt 2; $page++) {
    $response = Invoke-RestMethod 'https://jprx.m.qq.com/api/v1/4665' `
        -Method Post -Headers $headers -ContentType 'application/json' `
        -Body ($request | ConvertTo-Json -Compress)

    if ($response.code -ne 0) { throw $response.msg }
    $response.data.items | Select-Object id, title, resolutions
    if (-not $response.data.has_more -or -not $response.data.next_cursor) { break }
    $request.cursor = $response.data.next_cursor
}
```

## 取原始地址并下载

向 `https://jprx.m.qq.com/api/v1/4668` 发送 JSON POST，请求体包含字符串形式的 `content_id`。以上两个样本的原始文件地址在 `data.detail.cos_url`。可从 `data.detail.resolutions` 选择 `url_4k`、`url_2k` 或 `url_1080p`。实测静态样本的三个档位指向同一个 PNG，动态样本返回不同版本。下载时对完整地址发送 GET，保留已有的查询参数。

在上面的 PowerShell 示例之后，可以继续运行以下命令下载动态样本。优先使用 `url_4k`，该字段缺失或为空时使用原始视频地址 `cos_url`。

```powershell
$response = Invoke-RestMethod 'https://jprx.m.qq.com/api/v1/4668' `
    -Method Post -Headers $headers -ContentType 'application/json' `
    -Body '{"content_id":"904419046670592"}'
if ($response.code -ne 0) { throw $response.msg }
$detail = $response.data.detail
$url = $detail.resolutions.url_4k
if ([string]::IsNullOrWhiteSpace($url)) { $url = $detail.cos_url }
New-Item -ItemType Directory -Force 'E:\images\wallpaper\dynamic' | Out-Null
curl.exe --fail --location --output 'E:\images\wallpaper\dynamic\904419046670592.mp4' $url
```

## Linux / Windows 一键下载

仓库提供独立脚本 [download_wallpapers.py](../../scripts/download_wallpapers.py)，
需要 Python 3.9 或更新版本，无需安装第三方包。
每次运行下载 **5 张原始图片和 5 个动态视频**；视频优先使用 1080p。

Linux：

```bash
python3 scripts/download_wallpapers.py
```

Windows（在仓库根目录打开终端）：

```powershell
py -3 scripts/download_wallpapers.py
```

也可以只复制该 Python 文件到其他机器运行。
Windows 使用系统 Pictures 文件夹（支持中文名称、OneDrive 重定向）；
Linux 优先使用 XDG 图片目录。无法识别系统目录时，使用家目录下已有的
`Pictures` 或 `图片`，都不存在则创建 `Pictures`。
素材分别放在该目录下的 `Wallpapers/static`、`Wallpapers/dynamic`。

自定义保存根目录：

```bash
python3 scripts/download_wallpapers.py --output ~/Pictures/Wallpapers
```

```powershell
py -3 scripts/download_wallpapers.py --output "D:\Wallpapers"
```

脚本按文件名中的素材 ID 跳过已有文件，自动翻页补足数量，不覆盖已有素材。
图片根据文件头保存为 PNG/JPEG/WebP；视频保存为 MP4。
下载校验文件头和服务器提供的 Content-Length，不依赖 FFmpeg。
网络失败或可用素材不足时保留已完成文件、清理临时文件，并以非零状态退出。
重新运行会跳过已保存的素材，并重新尝试下载本次要求的 5 张图片和 5 个视频。
单类最多检查 100 页，以免服务端重复返回数据导致无限请求。
