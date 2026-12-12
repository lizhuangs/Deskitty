# Windows 应用图标维护与验收

用户在「设置 → 关于 → 应用图标」切换 Logo 后，关于页、桌面快捷方式、开始菜单、通知区域托盘和运行中的任务栏按钮都应显示新图标，重启后保留选择。默认 Logo 是 `02`（橘猫午睡），14 套原图保存在 [assets/brand](../../assets/brand)，程序内嵌对应的[多尺寸 ICO](../../internal/app/brandicons)。

## 每个位置从哪里取图

| 位置 | 创建及切换机制 | 出现旧图标时先查什么 |
| --- | --- | --- |
| 关于页 | 用所选 ICO 解码的位图绘制；`settings.json` 的 `logo` 字段保存选择 | 切换后读回配置，再重启核对。缺失或未知 ID 回退至 `02` |
| 桌面快捷方式 | 安装器为桌面的 `Deskitty.lnk` 设置 `IconFilename`，指向安装目录的 `Deskitty-desktop.ico` | 查看实际快捷方式的 `IconLocation`。空值或 `,0` 会让 Windows 从目标 EXE 取默认图标 |
| 开始菜单快捷方式 | 新建入口同样引用共享 ICO；升级时分别检查公共和当前用户的 Programs 目录 | 根目录和 `Deskitty` 子目录可能同时存在同名入口，要逐个检查其目标和图标路径 |
| 通知区域托盘 | 注册托盘时提供 32 × 32 RGBA；切换时调用 `StatusItem.SetIcon` | 展开任务栏右侧的隐藏图标，观察实际托盘图像 |
| 运行中的任务栏按钮 | 主窗口、设置窗口创建时设置 `Config.Icon`，预览窗口打开后设置图标；切换时对已打开的窗口调用 `Window.SetIcon` | 同时检查窗口图标和任务栏分组。Windows 窗口类与新快捷方式的 `AppUserModelID` 均为 `Deskitty.Desktop`，安装模式下 `WindowIcon.ResourcePath` 指向共享 ICO |

切换入口 `selectLogo` 会先更新运行窗口、托盘和共享 ICO，再持久化选择；应用或写入配置失败时会尝试恢复原图标。[选择与回退逻辑](../../internal/app/brand.go) · [窗口创建](../../internal/app/app.go) · [托盘注册与设置窗口](../../internal/app/tray.go)

## 安装、升级与缓存

安装器始终安装 `{app}\Deskitty-desktop.ico`，即使用户只选了开始菜单快捷方式。该文件初始为橘猫，允许普通用户修改；覆盖安装时保留已有文件。便携运行缺少这份文件时，程序跳过共享 ICO 更新。验证安装行为应使用 Setup 创建的入口。[打包脚本](../../scripts/build-windows.ps1) · [安装配置](../../packaging/deskitty.iss)

升级脚本分别以公共范围和原用户范围检查已存在的快捷方式。只有目标指向本次安装目录的 `Deskitty.exe` 才修复 `IconLocation`。下面的 PowerShell 只读检查可一次列出两种桌面位置及四种开始菜单位置，便于发现重复入口。[快捷方式迁移脚本](../../packaging/repair-shortcut-icons.ps1)

```powershell
$shell = New-Object -ComObject WScript.Shell
foreach ($folder in 'DesktopDirectory', 'CommonDesktopDirectory', 'Programs', 'CommonPrograms') {
    $root = [Environment]::GetFolderPath($folder)
    $names = if ($folder -like '*Programs') { 'Deskitty.lnk', 'Deskitty\Deskitty.lnk' } else { 'Deskitty.lnk' }
    foreach ($name in $names) {
        $path = Join-Path $root $name
        if (Test-Path -LiteralPath $path) {
            $link = $shell.CreateShortcut($path)
            [pscustomobject]@{ Link = $path; Target = $link.TargetPath; Icon = $link.IconLocation }
        }
    }
}
```

如果路径正确但仍显示旧图，先核对共享 ICO 与所选资源的 SHA-256。文件变更后，程序用 `SHGetFileInfoW` 查找系统图像列表索引，调用 `SHUpdateImageW` 刷新缓存，再用 `SHChangeNotify` 通知 Shell 和已存在的快捷方式。若只有运行中的分组按钮没变，还需核对窗口和快捷方式的应用标识，以及 `ResourcePath` 是否指向同一份持续存在的 ICO。[Windows 图标同步实现](../../internal/app/brand_windows.go)

## 修复记录与回归验收

| 提交 | 当时暴露的问题 |
| --- | --- |
| `b9421f3` | 接入了 14 个 Logo 和托盘切换。隔离测试使用了预先指向 ICO 的快捷方式，漏掉了真实旧安装中的默认 EXE 图标 |
| `c21fe68` | 实机发现公共桌面、公共开始菜单和用户开始菜单各有一个旧入口，全部仍引用 EXE。修复了安装资源、旧入口迁移和 Shell 缓存刷新 |
| `f462413` | 快捷方式和托盘都更新后，运行中的任务栏按钮仍可能显示通用窗口图标。补齐了窗口图标、任务栏分组标识和共享 ICO 路径 |

1. **首次安装和旧版升级分别测试。** 首次安装覆盖「仅开始菜单」和「同时创建桌面快捷方式」；升级使用保留旧快捷方式的安装目录。通过上面的命令核对所有实际入口。
2. **运行中切换。** 同时打开主窗口和设置窗口，从「日光沙漏」切到「午睡猫 · 薄荷绿」。逐一观察关于页、桌面、开始菜单、展开后的托盘和屏幕底部的运行中分组按钮；另打开预览窗口检查图标。两款图形轮廓和颜色都明显不同，便于识别缓存旧图。
3. **重启核对。** 完全退出并重新启动，核对上次选择、托盘、任务栏和快捷方式。另测仅托盘启动后再打开主窗口的情况。
4. **保留可复核证据。** 自动化测试见[品牌资源与界面选择测试](../../internal/app/brand_test.go)和[共享 ICO 写入测试](../../internal/app/brand_windows_test.go)。实机验收另记录快捷方式路径、切换前后的图标和真实任务栏截图；仅凭设置页截图或 ICO 哈希无法确认 Explorer 最终显示的效果。
