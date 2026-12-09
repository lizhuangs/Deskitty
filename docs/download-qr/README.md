# 制作带橘猫 Logo 的安装包下载二维码

对外分享最新版二维码。扫码直接访问 Gitee 的 `releases/download/latest/Deskitty-<平台和架构>.<扩展名>`。每个发行版使用相同的附件名，后续发版可以复用这三张图片。新发行版上传附件期间，对应链接可能短暂返回 404。[Windows 二维码](latest/windows.png) · [Linux 二维码](latest/linux.png) · [macOS 二维码](latest/macos.png) · [发版和附件校验](../github-release.md#同步到-gitee)

## 运行脚本

长期张贴或转发时用 `latest/` 目录里的图；需要复现旧版或分发指定版本时，用对应标签目录里的图。已经发出的旧图仍指向原来的安装包，改为分发最新版时需换发一次新版图。[固定附件名的由来](../github-release.md#新版为什么使用固定附件名)

| 平台 | 最新版二维码实际编码的下载地址 |
| --- | --- |
| Windows x64 | [Deskitty-windows-amd64.exe](https://gitee.com/lizhuang/Deskitty/releases/download/latest/Deskitty-windows-amd64.exe) |
| Linux amd64 | [Deskitty-linux-amd64.deb](https://gitee.com/lizhuang/Deskitty/releases/download/latest/Deskitty-linux-amd64.deb) |
| macOS Apple Silicon | [Deskitty-macos-arm64.dmg](https://gitee.com/lizhuang/Deskitty/releases/download/latest/Deskitty-macos-arm64.dmg) |

在仓库根目录运行以下命令。脚本完成 18 次解码比对后，将三张 PNG 写入 `docs/download-qr/latest/`。需要复现使用带版本号附件名的历史二维码时，可显式传入 `v0.0.14`。[Python 脚本](../../scripts/download-qr.py)

```powershell
python -m pip install qrcode Pillow zxing-cpp
python scripts/download-qr.py
```

## 历史版本的固定下载地址

从对应 Gitee 发行版复制三个附件的下载地址，保留标签里的 `v` 和文件名里的平台、架构、扩展名。以 `v0.0.14` 为例，地址前缀是 `https://gitee.com/lizhuang/Deskitty/releases/download/v0.0.14/`。

| 平台 | 拼接到前缀后的附件名 | 已验证的成品 |
| --- | --- | --- |
| Windows x64 | `Deskitty-0.0.14-windows-amd64.exe` | [windows.png](v0.0.14/windows.png) |
| Linux amd64 | `Deskitty-0.0.14-linux-amd64.deb` | [linux.png](v0.0.14/linux.png) |
| macOS Apple Silicon | `Deskitty-0.0.14-macos-arm64.dmg` | [macos.png](v0.0.14/macos.png) |

## 编码与合成

使用 Python 的 `qrcode` 编码，Pillow 裁图和合成，`zxing-cpp` 独立解码。可在 Python 虚拟环境中运行 `python -m pip install qrcode Pillow zxing-cpp`。

1. 每个完整 URL 单独传给 `QRCode.add_data()`。设置 `error_correction=ERROR_CORRECT_H`、`box_size=16`、`border=4`，输出黑码白底的 RGB 图片。本版三张图均为 976 × 976 像素。四周保留 4 个模块的白边，供扫码器定位。
2. 读取项目默认的[橘猫午睡原图](../../assets/brand/02.png)，把透明区域合成到白底上。用蓝色通道值小于 195 的像素确定猫的范围，原图对应的 Pillow 裁剪框为 `(146, 147, 1077, 1147)`。
3. 裁剪后临时扩展 1 像素白边，从左上角用 `ImageDraw.floodfill` 选出相连的近白背景（`thresh=85`），生成猫的轮廓蒙版，保留猫内部的浅色细节。移除临时边缘，将主体等比缩放到 250 × 250 像素以内。
4. 将蒙版四周扩展 4 像素，再用 `MaxFilter(9)` 外扩轮廓。先在二维码中心按外扩轮廓贴白色，再按原轮廓贴猫图。这样猫周围只有约 4 像素描边，四角仍可显示二维码模块。
5. 分平台保存为 `windows.png`、`linux.png` 和 `macos.png`。分享时标明平台，使用历史目录的图片时也标明版本。

## 扫码验收

对每张图测试原始尺寸、320 × 320 和 240 × 240 像素。每种尺寸分别验证 PNG 和质量参数为 65 的 JPEG；用 `zxingcpp.read_barcode(image)` 解码，逐字比较返回的 `text` 和该平台的完整下载 URL。三张图片共做 18 次比对。更换链接或调整 Logo 大小时重新验证，某个尺寸解码失败就缩小中央 Logo 后再测。
