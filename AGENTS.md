# GitHub 自动发布

打包版本取最新正式 Git tag（`vMAJOR.MINOR.PATCH`，按版本号排序），先同步发布远程标签。不得从旧产物或开发版本推测版本；无标签时停止打包。使用 `scripts/release-version.sh` 解析版本。

跨平台打包、版本标签和首发验证记录见 [GitHub 自动构建和发布](docs/github-release.md)。

# Windows EXE 打包

需要安装向导、可选快捷方式和卸载入口时，按 [Windows 安装包打包说明](docs/windows-packaging.md) 生成 Deskitty-Setup-x64.exe。

用户要求打包 Deskitty Windows EXE 时，在仓库根目录使用以下命令。PowerShell 中显式设置目标为 Windows 64 位。

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
$version = bash scripts/release-version.sh
if ($LASTEXITCODE -ne 0) { throw 'Could not resolve release tag.' }
go build -ldflags "-H windowsgui -s -w -X main.version=$version" -o Deskitty.exe .
```

`-H windowsgui` 设置 GUI 子系统，`-s -w` 省略符号表和 DWARF 调试信息。产物为仓库根目录的 `Deskitty.exe`。
