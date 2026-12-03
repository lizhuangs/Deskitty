# 0.2.2 静态壁纸设置性能

此前 importWallpaper 对所有图片完整解码，再用默认 PNG 压缩重新编码。
约 4.5 MB 的本机 PNG 仅准备文件就耗时 1.604 秒，尚未调用 DDE。

现在 PNG/JPEG 按实际内容识别格式，检查尺寸后直接复制原始文件；
其他已支持格式继续转换为 PNG。保留导入副本，避免原文件移动后壁纸失效。
失败清理和系统确认流程保持不变。

本机同一图片实测：

- 文件准备：约 1.2–1.6 毫秒。
- DDE 设置及路径确认：约 23 毫秒。
- 总计：约 25 毫秒，不包含桌面视觉过渡动画。

这些是单次本机测量，不保证所有图片和设备具有同样耗时。

可复测文件准备（不更改桌面）：

```bash
DESKITTY_TEST_IMAGE=/path/to/image.png scripts/go-linux.sh test -run '^TestWallpaperImportTiming$' -v -count=1 .
```

真实桌面测试临时应用图片并恢复原背景：

```bash
DESKITTY_TEST_DESKTOP=1 DESKITTY_TEST_IMAGE=/path/to/image.png scripts/go-linux.sh test -run '^TestNativeStaticWallpaperTiming$' -v -count=1 .
```
