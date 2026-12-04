# GitHub 自动构建和发布

Deskitty 在 GitHub Actions 上构建。向 GitHub 的 `main` 分支推送代码会运行各平台测试并生成 Actions 制品。推送 `vMAJOR.MINOR.PATCH` 格式的标签后，所有构建成功才会创建 Release 和上传附件。发布任务使用 GitHub 提供的 `GITHUB_TOKEN`。

| 平台 | Release 附件 |
| --- | --- |
| Windows x64 | `Deskitty-Setup-x64.exe`，带中文 Inno Setup 安装向导 |
| Deepin 25 X11 x64 | `deskitty_<版本>_amd64.deb` |
| macOS Apple Silicon | `Deskitty-macos-arm64.dmg` |
| macOS Intel | `Deskitty-macos-amd64.dmg` |
| 全部附件 | `SHA256SUMS.txt` |

打开 macOS DMG 后，将 `Deskitty.app` 拖到镜像里的「应用程序」快捷方式。macOS 版本支持静态壁纸、视频预览、视频缩略图和系统废纸篓，设置动态桌面壁纸时会提示暂不支持。macOS 应用使用临时签名，未配置 Developer ID 签名和 Apple 公证。Windows 安装包未配置数字签名。

发布前确认 [Actions](https://github.com/lizhuangs/Deskitty/actions) 中目标提交的构建通过，然后用实际版本号创建和推送标签。此例假设当前分支已包含要发布的提交，且 GitHub 远程名为 `github`。

~~~powershell
git push github HEAD:main
git tag -a v1.0.2 -m "Deskitty v1.0.2"
git push github v1.0.2
~~~

完成后到 [Releases](https://github.com/lizhuangs/Deskitty/releases) 查看产物。Windows 本地打包步骤参见 [Windows 安装包打包说明](windows-packaging.md)。
