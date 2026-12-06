param(
    [Parameter(Mandatory)]
    [ValidateSet('Common', 'User')]
    [string] $Scope,
    [string] $InstallDir = $PSScriptRoot
)

$ErrorActionPreference = 'Stop'
$target = Join-Path $InstallDir 'Deskitty.exe'
$icon = Join-Path $InstallDir 'Deskitty-desktop.ico'
if (!(Test-Path -LiteralPath $icon -PathType Leaf)) { throw 'Installed Deskitty icon is missing.' }
$desktopFolder, $programsFolder = if ($Scope -eq 'Common') {
    'CommonDesktopDirectory', 'CommonPrograms'
} else {
    'DesktopDirectory', 'Programs'
}
$desktop = [Environment]::GetFolderPath($desktopFolder)
$programs = [Environment]::GetFolderPath($programsFolder)
$shell = New-Object -ComObject WScript.Shell
foreach ($path in @("$desktop\Deskitty.lnk", "$programs\Deskitty.lnk", "$programs\Deskitty\Deskitty.lnk")) {
    if (!(Test-Path -LiteralPath $path -PathType Leaf)) { continue }
    $link = $shell.CreateShortcut($path)
    if ($link.TargetPath -ieq $target -and $link.IconLocation -ine "$icon,0") {
        $link.IconLocation = "$icon,0"
        $link.Save()
    }
}
