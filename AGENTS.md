# 项目知识库

- 开发前查阅 [文档索引](docs/README.md)，了解已有设计和技术约束。
- 修复问题前，按症状、平台或报错检索 [故障排查记录](docs/troubleshooting/README.md)。
- 遇到非显而易见的问题，修复后记录现象、根因、解决方案、回归测试和关联 Git 提交。区分已验证的结论和仍需真机验证的判断。
- 优先更新已有文档。新增文档使用含义明确的英文文件名，并同步维护对应目录的索引。

# 界面国际化

新增或修改页面时，必须在同一提交中同步维护简体中文、英语、繁体中文、日语和韩语。此要求也适用于托盘菜单、对话框、提示信息、错误信息和无障碍标签等用户可见文案。

界面使用 `tr("简体中文源文案")`。优先复用含义一致的词条；新增或修改词条时，在 `internal/app/i18n*.go` 的对应词表中按英语、繁体中文、日语、韩语的顺序补齐译文，并保留格式占位符。提交前运行 `go test ./internal/app -run 'TestTranslationCatalog|TestWorkspaceLocalizedNavigation|TestSettingsLanguagePicker'`，并检查本次变更涉及的页面在五种语言下的显示效果。

# GitHub 自动发布

打包版本取最新正式 Git tag（`vMAJOR.MINOR.PATCH`，按版本号排序），先同步发布远程标签。不得从旧产物或开发版本推测版本；无标签时停止打包。使用 `scripts/release-version.sh` 解析版本。

跨平台打包、版本标签和首发验证记录见 [GitHub 自动构建和发布](docs/packaging/github-release.md)。

# Windows EXE 打包

需要安装向导、可选快捷方式和卸载入口时，按 [Windows 安装包打包说明](docs/packaging/windows-packaging.md) 生成 Deskitty-Setup-x64.exe。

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
