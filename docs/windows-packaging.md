# Deskitty Windows 安装包打包说明

安装包中的共享 ICO、旧快捷方式迁移和运行中任务栏图标的验收步骤见 [Windows 应用图标维护与验收](windows-icons.md)。

分发文件为 **Deskitty-Setup-x64.exe**。它使用 Inno Setup 提供中文安装向导，以管理员权限安装到系统的 64 位 Program Files 目录，通常为 C:\Program Files\Deskitty。用户可以修改安装目录，也可以分别选择开始菜单和桌面快捷方式。开始菜单默认勾选，桌面默认不勾选。卸载入口位于 Windows「已安装的应用」。

## 双击安装包时出现「Windows 已保护你的电脑」

从 GitHub 下载 `v0.0.4` 的 `Deskitty-Setup-x64.exe` 后，在文件资源管理器中双击，安装向导启动前出现蓝色弹窗，提示 Microsoft Defender SmartScreen 阻止了无法识别的应用启动。该提示来自「检查应用和文件」的信誉检查。这个版本的安装包未签名，下载副本带有 Windows 互联网来源标记（`Zone.Identifier` 中的 `ZoneId=3`）。

本次先核对了下载文件的 SHA-256，结果为 `E9918B8E56E34535AD1EF5FA811B6F8A15670C4FB3C8B3BFBBFED4E677814D80`，与 GitHub 发布附件的摘要一致。随后仅对该副本执行了 `Unblock-File`，并确认来源标记已移除。此操作只影响这一个文件。[Deskitty v0.0.4 发布页](https://github.com/lizhuangs/Deskitty/releases/tag/v0.0.4)

为使设置也适用于今后下载的安装包，随后使用 Orca 在 Windows 安全中心的「应用和浏览器控制」→「基于声誉的保护设置」中关闭「检查应用和文件」，并确认系统设置值为 `Off`。用户随后调整了同页的其他选项。最终截图中可见的设置如下。

| 设置 | 本机状态 | 作用范围 |
| --- | --- | --- |
| 检查应用和文件 | 关 | 从资源管理器启动下载的应用和文件，对应本次蓝色弹窗 |
| 适用于 Microsoft Edge 的 SmartScreen | 关 | Edge 中的网站和下载 |
| 网络钓鱼防护 | 关 | Windows 登录密码的钓鱼、重用及不安全存储提醒 |
| 适用于 Microsoft Store 应用的 SmartScreen | 关 | Microsoft Store 应用使用的 Web 内容 |

后三项记录的是这台电脑的配置，安装 Deskitty 无需调整。此次核验覆盖了文件标记和系统开关，尚未复测双击启动。安装向导请求管理员权限时，Windows 仍可能显示独立的用户账户控制（UAC）提示。

## 本次缺少并下载的工具

打包机已有 Go、PowerShell 和 .NET SDK 10.0.102。打包工具和语言文件放在独立的临时目录，终端用户无需下载这些工具。

| 用途 | 实际下载项 | 来源与使用方式 |
| --- | --- | --- |
| 编译 EXE 安装包 | `innosetup-6.5.4.exe` | 从 [JRSoftware 官方 GitHub 发布页](https://github.com/jrsoftware/issrc/releases/tag/is-6_5_4) 下载。核验 Authenticode 签名有效、签名者为 Pyrsys B.V. 后，以 `/PORTABLE=1` 解包到临时目录，调用其中的 `ISCC.exe`。 |
| 简体中文安装界面 | `ChineseSimplified.isl` | 从 [Inno Setup 6.5.4 官方源码仓库](https://raw.githubusercontent.com/jrsoftware/issrc/is-6_5_4/Files/Languages/Unofficial/ChineseSimplified.isl) 单独下载，放在安装脚本旁。 |
| 编译历史 MSI | WiX CLI 4.0.6 | 通过 .NET CLI 从 [NuGet](https://www.nuget.org/packages/wix/4.0.6) 下载到临时工具目录。执行时设置 `DOTNET_ROLL_FORWARD=Major`，使用本机已有的 .NET 10 运行时。 |
| 给历史 MSI 增加目录选择页 | WixToolset.UI.wixext 4.0.6 | 通过 WiX CLI 从 [NuGet](https://www.nuget.org/packages/WixToolset.UI.wixext/4.0.6) 下载。`WixUI_InstallDir` 提供目标文件夹选择页和浏览按钮。 |

## 构建 EXE 安装包

手动双击安装包升级时，安装向导在替换文件前按目标 EXE 的完整路径识别正在运行的 Deskitty，通过 Viva 的应用事件循环请求退出，并等待进程释放文件。主窗口可见和仅在托盘运行都支持。维护 Viva 依赖时需复测这两种状态，尤其是托盘窗口类名和应用退出消息。超时会停在准备阶段，可重试安装。

在仓库根目录运行 `pwsh -File scripts/build-windows.ps1`，即可使用仓库中的 `packaging/deskitty.iss` 构建。安装包生成在 `dist/Deskitty-Setup-x64.exe`。以下保留手动步骤，便于检查编译器下载和安装配置。

在仓库根目录用 PowerShell 构建 Windows x64 应用，并把工具下载到同一个临时打包目录。

~~~powershell
$pack = New-Item -ItemType Directory -Path (Join-Path $env:TEMP ('DeskittyPackage-' + [guid]::NewGuid().ToString('N')))
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
$version = bash scripts/release-version.sh
if ($LASTEXITCODE -ne 0) { throw 'Could not resolve release tag.' }
go build -ldflags "-H windowsgui -s -w -X main.version=$version" -o (Join-Path $pack.FullName 'Deskitty.exe') .
if ($LASTEXITCODE -ne 0) { throw 'Deskitty build failed.' }

$compiler = Join-Path $pack.FullName 'innosetup-6.5.4.exe'
Invoke-WebRequest 'https://github.com/jrsoftware/issrc/releases/download/is-6_5_4/innosetup-6.5.4.exe' -OutFile $compiler
Invoke-WebRequest 'https://raw.githubusercontent.com/jrsoftware/issrc/is-6_5_4/Files/Languages/Unofficial/ChineseSimplified.isl' -OutFile (Join-Path $pack.FullName 'ChineseSimplified.isl')

$signature = Get-AuthenticodeSignature -LiteralPath $compiler
if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch 'Pyrsys B\.V\.') {
    throw 'Unexpected Inno Setup compiler signature.'
}
$innoDir = Join-Path $pack.FullName 'inno'
$arguments = '/PORTABLE=1 /CURRENTUSER /VERYSILENT /SUPPRESSMSGBOXES /NORESTART /NOICONS /DIR="{0}"' -f $innoDir
$process = Start-Process -FilePath $compiler -ArgumentList $arguments -WindowStyle Hidden -Wait -PassThru
if ($process.ExitCode -ne 0) { throw 'Inno Setup compiler installation failed.' }
~~~

将以下内容保存为临时目录中的 `Deskitty.iss`，使用 UTF-8 编码。后续发布可更新 `AppVersion`，保留 `AppId` 以识别已有的 EXE 安装。

~~~ini
[Setup]
AppId={{71499819-2E5F-431B-A35B-A242CCE2111B}
AppName=Deskitty
AppVersion=1.0.1
DefaultDirName={autopf}\Deskitty
DisableDirPage=no
DisableProgramGroupPage=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=admin
UninstallDisplayIcon={app}\Deskitty.exe
OutputDir=.
OutputBaseFilename=Deskitty-Setup-x64
WizardStyle=modern

[Languages]
Name: "zhcn"; MessagesFile: "ChineseSimplified.isl"

[Tasks]
Name: "startmenu"; Description: "创建开始菜单快捷方式"
Name: "desktopicon"; Description: "创建桌面快捷方式"; Flags: unchecked

[Files]
Source: "Deskitty.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Deskitty\Deskitty"; Filename: "{app}\Deskitty.exe"; WorkingDir: "{app}"; Tasks: startmenu
Name: "{autodesktop}\Deskitty"; Filename: "{app}\Deskitty.exe"; WorkingDir: "{app}"; Tasks: desktopicon
~~~

~~~powershell
Push-Location $pack.FullName
try {
    & '.\inno\ISCC.exe' /Qp Deskitty.iss
    if ($LASTEXITCODE -ne 0) { throw 'Deskitty installer build failed.' }
    Get-Item -LiteralPath '.\Deskitty-Setup-x64.exe'
    Get-FileHash -LiteralPath '.\Deskitty-Setup-x64.exe'
} finally {
    Pop-Location
}
~~~

安装包生成在临时目录。本次分发的副本位于仓库根目录。Inno Setup 编译器带有厂商签名，本次生成的 Deskitty 安装包未签名。

## MSI 试制记录

- 第一版 `Deskitty-Setup-x64.msi` 使用当前用户安装，默认位置为 `%LOCALAPPDATA%\Programs\Deskitty`。它包含卸载入口和开始菜单图标，但缺少安装向导，因此双击时可能只短暂显示进度条。本机检查确认程序和快捷方式已生成。
- 随后的 `Deskitty-Setup-x64-Wizard.msi` 引入 WiX UI 扩展，加入简体中文向导和目录选择页，保留当前用户安装范围。此版仍自动创建开始菜单快捷方式，没有桌面快捷方式选项。
- MSI 的自选安装目录写入 `HKCU\Software\Deskitty\Installer`，卸载时读取该值。本次用独立测试包验证了自选目录的安装与卸载。此前装过 MSI 的用户若要换用 EXE，可先从 Windows「已安装的应用」卸载旧 MSI，避免出现两个 Deskitty 安装条目。

## 本次 EXE 验证

通过命令行在临时目录分别执行两次安装，一次同时选中桌面和开始菜单快捷方式，另一次两项都取消。两次均核对了安装文件的 SHA-256、快捷方式状态和卸载后的清理结果。现有 MSI 安装未被改动。
