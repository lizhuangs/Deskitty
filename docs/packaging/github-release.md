# GitHub 自动构建和发布

工作流定义在 [release.yml](../../.github/workflows/release.yml)。日常构建和正式发版使用同一套打包步骤，触发方式决定产物显示在哪里。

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

打开 macOS DMG 后，将 `Deskitty.app` 拖到镜像里的「应用程序」快捷方式。macOS 版本支持静态壁纸、视频动态桌面、视频预览、视频缩略图和系统废纸篓。动态壁纸由运行中的 Deskitty 静音循环播放，停止播放或退出后显示系统壁纸。macOS 应用使用临时签名，未配置 Developer ID 签名和 Apple 公证。Windows 安装包未配置数字签名。

## 发版步骤

推送正式标签后，发布工作流会读取从上一个可达正式版本到当前标签的提交标题和正文，按功能、修复、性能和其他改进生成中文 Release 说明。首个版本从仓库历史起点生成。提交正文可以补充操作入口、行为变化和平台限制，这些细节也会出现在用户看到的说明中。「关于」页在检查版本时读取同一份 GitHub Release 正文。

在仓库根目录用 `git remote -v` 确认 GitHub 远程地址为 `git@github.com:lizhuangs/Deskitty.git`。以下命令假设 GitHub 远程名为 `origin`，Gitee 远程名为 `gitee`。

1. 用 `git push origin HEAD:main` 将待发布提交推送到 GitHub，在 [Actions](https://github.com/lizhuangs/Deskitty/actions) 中确认该提交的构建通过。
2. 将示例版本号替换为实际版本号，确保当前 `HEAD` 就是通过验证的提交，再创建并推送标签。

   ~~~powershell
   git tag -a v0.0.2 -m "Deskitty v0.0.2"
   git push origin refs/tags/v0.0.2
   ~~~

3. 打开对应标签的 Actions 运行，确认 Windows、Linux、macOS Apple Silicon 以及 `release` 任务均通过。随后在 [Releases](https://github.com/lizhuangs/Deskitty/releases) 检查三个安装包与 `SHA256SUMS.txt`。

## 自动重试

[自动重试工作流](../../.github/workflows/retry.yml)监听本仓库推送触发的 Build and release 和 Cross-platform tests。工作流失败且全部失败项都符合重试条件时，调用 GitHub 的 `rerun-failed-jobs`，复用成功任务的产物。无需配置额外的令牌。

- Windows、Linux（Ubuntu）和 macOS 任务未取得运行器，且 GitHub 注解确认容量不足或分配失败时，等待 5 分钟，最多重试 20 次。
- 依赖下载或网络传输出现可识别的临时错误时，等待 1 分钟，最多重试 5 次。
- 两种情况同时出现时，采用较长等待时间。按原运行 ID 和原因分别计数，手动重跑同类失败也计入上限。等待结束前已有新一轮运行时跳过。
- 编译或测试失败、手动取消、无法确认原因、PR 及手动触发的工作流不自动重跑。Gitee 同步任务未取得运行器时也按上述规则重试。任务启动后的上传重试由同步脚本处理。

## 同步到 Gitee

在 GitHub 仓库的 Settings → Secrets and variables → Actions 中保存仓库 Secret `GITEE_TOKEN`。令牌所属 Gitee 账号需要有权推送标签、创建发行版和上传附件。令牌轮换时更新同名 Secret。

### 安装包从哪里来

三个平台各构建一次。GitHub Release 发布成功后，`gitee` 任务启动一台 Ubuntu runner，用 GitHub 提供的只读令牌下载该标签的发布说明、`SHA256SUMS.txt` 和三个安装包。runner 核对每个文件的 SHA-256，再用 `GITEE_TOKEN` 上传到 Gitee。整个过程在 GitHub Actions 内完成，无需本机在线或开通 Gitee 流水线。[同步工作流](../../.github/workflows/gitee-release.yml)

### 历史流程：按版本号同步附件

`v0.0.14` 最初使用 GitHub Release 的原文件名，在 Gitee 的同名发行版中上传三个带版本号的安装包。例如 Windows 的标签为 `v0.0.14`，附件名为 `Deskitty-0.0.14-windows-amd64.exe`。二维码记录完整的附件地址，适合需要下载指定版本的用户。[历史同步脚本](https://github.com/lizhuangs/Deskitty/blob/4d85da1/scripts/sync-gitee.ps1) · [原版 Windows 下载](https://gitee.com/lizhuang/Deskitty/releases/download/v0.0.14/Deskitty-0.0.14-windows-amd64.exe)

### 新版为什么使用固定附件名

长期张贴的二维码需要在每次发版后继续有效，并让用户全程从 Gitee 下载。Gitee 的 `latest` 可以定位最新发行版，但仍会按 URL 末尾的文件名查找附件。如果只把标签换成 `latest`，文件名中写死的 `0.0.14` 仍会让后续版本的下载失败。

GitHub 使用带版本号的安装包文件名。上传到 Gitee 时，同步脚本将已经校验的文件复制为 `Deskitty-windows-amd64.exe`、`Deskitty-linux-amd64.deb` 和 `Deskitty-macos-arm64.dmg`。每个发行版各有一组同名附件，所以长期分享的二维码可以指向 Gitee 的 `releases/download/latest/<附件名>`。`v0.0.14` 同时保留原有带版本号的附件，以便此前发出的二维码继续使用。

迁移时已从三个平台的 `latest` 直链实际下载文件，逐一核对 SHA-256，均与 GitHub 上的 `v0.0.14` 原件一致。后续正式发版时，待三个附件全部上传并验证后再对外宣布新版；如果 Gitee 已将 `latest` 指向新发行版，尚未上传的附件可能短暂返回 404。

### Gitee 如何创建发行版和附件

1. 对比 GitHub 和 Gitee 的同名标签。Gitee 缺标签时，脚本推送本次发布的标签。两端标签指向不同对象时，任务报错。
2. 在 Gitee API 路径 `/api/v5/repos/lizhuang/Deskitty/releases` 下，用 `GET /tags/{tag}` 查询发行版。已有发行版直接复用；缺失时向发行版集合发送 `POST`，标题为 `Deskitty {tag}`，正文取自 GitHub Release。
3. 用 `GET /{release_id}/attach_files` 列出附件，对缺少的 EXE、DEB、DMG 逐个向同一路径发送 `POST`。文件放入 multipart 表单的 `file` 字段，API 认证使用 Bearer 令牌。
4. 对每个目标文件检查同名附件数量和字节数，再从 Gitee 返回的下载地址取回文件，与已校验的 GitHub 安装包逐个比对 SHA-256。三个文件都输出 `Verified` 后，即可使用各自的地址制作二维码。[同步脚本](../../scripts/sync-gitee.ps1) · [下载二维码制作](../download-qr/README.md)

### 重试与核验

上传中断时，脚本会先重新查询附件再按需补传，首次失败后每隔 5 秒重试，最多重试 20 次。每个文件最多上传 21 次，最后再查询一次。权限等不可重试的 HTTP 错误会立即终止。若仍未完成，在 Actions 中重跑失败任务，或手动运行 **Sync release to Gitee**，输入已发布的完整标签，例如 `v0.0.14`。任务会复用已有附件、补传缺项并重新校验。遇到标签或附件内容冲突，先核对两端发行版；令牌失效时，更新同名 Secret 后重跑。

`v0.0.14` 首次补传时，Windows 使用本机下载的 EXE，Linux 和 macOS 从 GitHub 下载，三个文件均按 GitHub 公布的摘要校验后上传。随后用同一标签实测了 Actions 重跑，成功识别并回读验证全部已有附件。[Actions 验证记录](https://github.com/lizhuangs/Deskitty/actions/runs/48327101565) · [Gitee 发行版](https://gitee.com/lizhuang/Deskitty/releases/tag/v0.0.14)

## 首次发布记录

首发标签为 `v0.0.1`，指向提交 `1c2e97d`。对应的标签构建完成后自动发布了 Windows EXE、Deepin DEB、两份 macOS DMG 和 `SHA256SUMS.txt`。两种 DMG 都通过挂载验证，四个安装包的 GitHub SHA-256 记录都与校验文件一致。 [首发构建记录](https://github.com/lizhuangs/Deskitty/actions/runs/47367768246) · [v0.0.1 Release](https://github.com/lizhuangs/Deskitty/releases/tag/v0.0.1)

Windows 本地构建命令和打包工具下载来源见 [Windows 安装包打包说明](windows-packaging.md)。

## 本地打包版本

先从发布远程同步标签：`git fetch git@github.com:lizhuangs/Deskitty.git --tags`。
运行 `bash scripts/build-deb.sh`、`bash scripts/build-macos.sh` 或 `pwsh -File scripts/build-windows.ps1`，默认使用最新 `vMAJOR.MINOR.PATCH` 标签。显式版本参数必须对应已有标签；没有标签时停止打包。
普通 `go build` 的版本为 `dev`；正式打包通过 `-X main.version` 写入标签版本。打包当前工作区代码，Debian 构建记录同时记录版本标签、源码提交和修改状态。
