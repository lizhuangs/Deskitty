param(
    [Parameter(Mandatory)][ValidatePattern('^v[0-9]+\.[0-9]+\.[0-9]+$')][string]$Tag,
    [Parameter(Mandatory)][string]$Directory
)

$ErrorActionPreference = 'Stop'
if (!$env:GITEE_TOKEN) { throw 'Configure the GITEE_TOKEN repository secret.' }
$headers = @{ Authorization = "Bearer $env:GITEE_TOKEN" }
$base = 'https://gitee.com/api/v5/repos/lizhuang/Deskitty/releases'
$ref = "refs/tags/$Tag"
$github = 'https://github.com/lizhuangs/Deskitty.git'
$source = git ls-remote --exit-code $github $ref
if ($LASTEXITCODE) { throw "Missing GitHub tag $Tag." }
$target = git ls-remote --exit-code https://gitee.com/lizhuang/Deskitty.git $ref
if ($LASTEXITCODE -eq 2) {
    $tagObject = ($source -split '\s+')[0]
    git fetch --no-tags $github $ref
    if ($LASTEXITCODE) { throw "Could not fetch GitHub tag $Tag." }
    $fetched = git rev-parse --verify FETCH_HEAD
    if ($LASTEXITCODE -or $fetched -cne $tagObject) { throw "GitHub tag $Tag changed during synchronization." }
    $credential = '!f() { if [ "$1" = get ]; then printf "username=lizhuang\npassword=%s\n" "$GITEE_TOKEN"; fi; }; f'
    git -c credential.helper= -c "credential.helper=$credential" push https://gitee.com/lizhuang/Deskitty.git "${tagObject}:$ref"
    if ($LASTEXITCODE) { throw "Could not publish tag $Tag to Gitee." }
    $target = git ls-remote --exit-code https://gitee.com/lizhuang/Deskitty.git $ref
}
if ($LASTEXITCODE -or $target -cne $source) { throw "Sync the matching tag $Tag to Gitee first." }

$release = Invoke-RestMethod "$base/tags/$Tag" -Headers $headers -SkipHttpErrorCheck -StatusCodeVariable status
if ($status -notin 200,404) { throw "Gitee release lookup returned HTTP $status." }
if ($status -eq 404 -or !$release) {
    $payload = @{
        tag_name = $Tag
        name = "Deskitty $Tag"
        target_commitish = $Tag
        body = Get-Content (Join-Path $Directory 'notes.md') -Raw
    }
    $release = Invoke-RestMethod $base -Headers $headers -Method Post -ContentType 'application/json' -Body ($payload | ConvertTo-Json)
}
if (!$release.id) { throw 'Missing Gitee release ID.' }
$url = "$base/$($release.id)/attach_files"
$existing = Invoke-RestMethod $url -Headers $headers
foreach ($suffix in 'windows-amd64.exe','linux-amd64.deb','macos-arm64.dmg') {
    $sourcePath = Join-Path $Directory "Deskitty-$($Tag.Substring(1))-$suffix"
    $file = Copy-Item -LiteralPath $sourcePath -Destination (Join-Path $Directory "Deskitty-$suffix") -PassThru
    $attachment = @($existing | Where-Object name -CEQ $file.Name)
    if (!$attachment.Count) {
        $attachment = @(Invoke-RestMethod $url -Headers $headers -Method Post -Form @{ file = $file })
    }
    if ($attachment.Count -ne 1 -or $attachment[0].size -ne $file.Length) {
        throw "Unexpected Gitee attachment for $($file.Name)."
    }
    $copy = Join-Path $Directory "gitee-$($file.Name)"
    curl --fail --silent --show-error --location --retry 4 --retry-all-errors --connect-timeout 20 --max-time 300 --output $copy -- $attachment[0].browser_download_url
    if ($LASTEXITCODE) { throw "Could not download $($file.Name) from Gitee for verification." }
    if ((Get-FileHash $copy).Hash -ne (Get-FileHash $file).Hash) { throw "Gitee checksum mismatch for $($file.Name)." }
    Write-Output "Verified $($file.Name)"
}
