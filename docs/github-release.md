# GitHub 自动构建和发布

工作流定义在 [release.yml](../.github/workflows/release.yml)。日常构建和正式发版使用同一套打包步骤，触发方式决定产物显示在哪里。

| 触发方式 | 产物位置 |
| --- | --- |
| 推送 GitHub 的 `main` 分支，或在 Actions 页面选择分支后手动运行 | 测试与打包产物在该次 Actions 运行的 **Artifacts** 区域，构建版本取最新正式 Git tag（按版本号排序）。 |
| 向 GitHub 推送 `v主版本.次版本.修订号` 格式的标签 | 所有平台通过后，发布任务将安装包与 `SHA256SUMS.txt` 上传到 **Releases**。安装包版本取标签去掉 `v` 后的三段数字。 |

标签由发布者创建并推送。看到 Actions 构建成功、Releases 和 Tags 仍为空时，先检查这次运行是由分支推送还是标签推送触发。发布任务复用 GitHub 提供的 `GITHUB_TOKEN`，其 `contents: write` 权限仅在发布任务中启用。

## 平台与产物

| 平台 | Release 附件 | 构建方式 |
| --- | --- | --- |
| Windows x64 | `Deskitty-<版本>-windows-amd64.exe` | 在 Windows runner 上运行 `scripts/build-windows.ps1`。脚本下载并核验 Inno Setup 编译器，再生成中文安装向导。 |
| Deepin 25 X11 x64 | `Deskitty-<版本>-linux-amd64.deb` | 在 Ubuntu x64 runner 上安装 FFmpeg 测试依赖，再运行 `scripts/build-deb.sh`。 |
| macOS Apple Silicon | `Deskitty-<版本>-macos-arm64.dmg` | 在 Apple Silicon runner 上开启 CGO 原生构建，由 `scripts/build-macos.sh` 创建并挂载验证 DMG。 |

打开 macOS DMG 后，将 `Deskitty.app` 拖到镜像里的「应用程序」快捷方式。macOS 版本支持静态壁纸、视频预览、视频缩略图和系统废纸篓，设置动态桌面壁纸时会提示暂不支持。macOS 应用使用临时签名，未配置 Developer ID 签名和 Apple 公证。Windows 安装包未配置数字签名。

## 发版步骤

推送正式标签后，发布工作流会读取从上一个可达正式版本到当前标签的提交标题和正文，按功能、修复、性能和其他改进生成中文 Release 说明。首个版本从仓库历史起点生成。提交正文可以补充操作入口、行为变化和平台限制，这些细节也会出现在用户看到的说明中。「关于」页在检查版本时读取同一份 GitHub Release 正文。

在仓库根目录确认 GitHub 远程名为 `github`，地址为 `git@github.com:lizhuangs/Deskitty.git`。当前仓库的 `origin` 指向 Gitee，以下发布命令显式使用 `github`。

1. 用 `git push github HEAD:main` 将待发布提交推送到 GitHub，在 [Actions](https://github.com/lizhuangs/Deskitty/actions) 中确认该提交的构建通过。
2. 将示例版本号替换为实际版本号，确保当前 `HEAD` 就是通过验证的提交，再创建并推送标签。

   ~~~powershell
   git tag -a v0.0.2 -m "Deskitty v0.0.2"
   git push github refs/tags/v0.0.2
   ~~~

3. 打开对应标签的 Actions 运行，确认 Windows、Linux、macOS Apple Silicon 以及 `release` 任务均通过。随后在 [Releases](https://github.com/lizhuangs/Deskitty/releases) 检查三个安装包与 `SHA256SUMS.txt`。

## 同步到 Gitee

在 GitHub 仓库的 Settings → Secrets and variables → Actions 中保存仓库 Secret `GITEE_TOKEN`。令牌所属 Gitee 账号需要有权推送标签、创建发行版和上传附件。令牌轮换时更新同名 Secret。

正式发布成功后，`gitee` 任务从该 GitHub Release 下载三个安装包，用 `SHA256SUMS.txt` 校验，补齐 Gitee 标签、发行说明和缺失的附件，再下载附件核对 SHA-256。已有同名标签或附件内容冲突时，任务会报错。同步中断后可以在 Actions 中重跑失败任务，或手动运行 **Sync release to Gitee** 并输入已发布的标签。

## 首次发布记录

首发标签为 `v0.0.1`，指向提交 `1c2e97d`。对应的标签构建完成后自动发布了 Windows EXE、Deepin DEB、两份 macOS DMG 和 `SHA256SUMS.txt`。两种 DMG 都通过挂载验证，四个安装包的 GitHub SHA-256 记录都与校验文件一致。 [首发构建记录](https://github.com/lizhuangs/Deskitty/actions/runs/47367768246) · [v0.0.1 Release](https://github.com/lizhuangs/Deskitty/releases/tag/v0.0.1)

Windows 本地构建命令和打包工具下载来源见 [Windows 安装包打包说明](windows-packaging.md)。

## 本地打包版本

先从发布远程同步标签：`git fetch git@github.com:lizhuangs/Deskitty.git --tags`。
运行 `bash scripts/build-deb.sh`、`bash scripts/build-macos.sh` 或 `pwsh -File scripts/build-windows.ps1`，默认使用最新 `vMAJOR.MINOR.PATCH` 标签。显式版本参数必须对应已有标签；没有标签时停止打包。
普通 `go build` 的版本为 `dev`；正式打包通过 `-X main.version` 写入标签版本。打包当前工作区代码，Debian 构建记录同时记录版本标签、源码提交和修改状态。
