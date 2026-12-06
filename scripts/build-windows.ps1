param(
    [ValidatePattern('^[0-9]+\.[0-9]+\.[0-9]+$')]
    [string] $Version
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$resolvedVersion = & bash (Join-Path $PSScriptRoot 'release-version.sh') $Version
if ($LASTEXITCODE -ne 0) { throw 'Could not resolve release tag.' }
$Version = $resolvedVersion.Trim()
$stage = Join-Path $root '.build/windows-x64'
$dist = Join-Path $root 'dist'
New-Item -Force -ItemType Directory -Path $stage, $dist | Out-Null

$compiler = Join-Path $stage 'innosetup-6.5.4.exe'
$innoDir = Join-Path $stage 'inno'
$iscc = Join-Path $innoDir 'ISCC.exe'
$translation = Join-Path $stage 'ChineseSimplified.isl'
Invoke-WebRequest 'https://github.com/jrsoftware/issrc/releases/download/is-6_5_4/innosetup-6.5.4.exe' -OutFile $compiler
$signature = Get-AuthenticodeSignature -LiteralPath $compiler
if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch 'Pyrsys B\.V\.') {
    throw 'Unexpected Inno Setup compiler signature.'
}
$installOptions = '/PORTABLE=1 /CURRENTUSER /VERYSILENT /SUPPRESSMSGBOXES /NORESTART /NOICONS /DIR="{0}"' -f $innoDir
$process = Start-Process -FilePath $compiler -ArgumentList $installOptions -WindowStyle Hidden -Wait -PassThru
if ($process.ExitCode -ne 0 -or !(Test-Path -LiteralPath $iscc)) {
    throw "Inno Setup compiler installation failed (exit code $($process.ExitCode))."
}
Invoke-WebRequest 'https://raw.githubusercontent.com/jrsoftware/issrc/is-6_5_4/Files/Languages/Unofficial/ChineseSimplified.isl' -OutFile $translation

Push-Location $root
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$Version" -o (Join-Path $stage 'Deskitty.exe') .
    if ($LASTEXITCODE -ne 0) { throw 'Deskitty Windows build failed.' }
} finally {
    Pop-Location
}

$installerScript = Join-Path $stage 'deskitty.iss'
Copy-Item -LiteralPath (Join-Path $root 'packaging/repair-shortcut-icons.ps1') -Destination $stage
Copy-Item -LiteralPath (Join-Path $root 'internal/app/brandicons/02.ico') -Destination (Join-Path $stage 'Deskitty-desktop.ico')
Copy-Item -LiteralPath (Join-Path $root 'packaging/deskitty.iss') -Destination $installerScript
& $iscc /Qp "/DReleaseVersion=$Version" "/O$dist" $installerScript
if ($LASTEXITCODE -ne 0) { throw 'Deskitty installer build failed.' }
Get-Item -LiteralPath (Join-Path $dist 'Deskitty-Setup-x64.exe')
