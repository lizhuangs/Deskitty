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
function Sync-ReleaseAttachment {
    param([System.IO.FileInfo]$File)
    # 上传断连时服务端可能已经落盘。每次重试前先查询，避免重复上传。
    $maxAttempts = 1 + 20
    for ($attempt = 1; $attempt -le $maxAttempts; $attempt++) {
        try {
            $existing = Invoke-RestMethod $url -Headers $headers -OperationTimeoutSeconds 90
            $matchesByName = @($existing | Where-Object name -CEQ $File.Name)
            if ($matchesByName.Count) { return $matchesByName }
            Write-Host "Uploading $($File.Name) (attempt $attempt/$maxAttempts)"
            return Invoke-RestMethod $url -Headers $headers -Method Post -Form @{ file = $File } -OperationTimeoutSeconds 1200
        } catch {
            $code = [int]$_.Exception.Response.StatusCode
            if ($code -ge 400 -and $code -lt 500 -and $code -notin 408,409,429) {
                throw "Gitee sync failed for $($File.Name) (HTTP $code, attempt $attempt)."
            }
            if ($attempt -eq $maxAttempts) { break }
            Write-Warning "Gitee request interrupted for $($File.Name) (HTTP $code). Rechecking attachments."
            Start-Sleep -Seconds 5
        }
    }
    # 最后一次 POST 也可能已成功，只查询确认，不再上传。
    $existing = Invoke-RestMethod $url -Headers $headers -OperationTimeoutSeconds 90
    $matchesByName = @($existing | Where-Object name -CEQ $File.Name)
    if ($matchesByName.Count) { return $matchesByName }
    throw "Gitee upload did not complete for $($File.Name)."
}

foreach ($suffix in 'windows-amd64.exe','linux-amd64.deb','macos-arm64.dmg') {
    $sourcePath = Join-Path $Directory "Deskitty-$($Tag.Substring(1))-$suffix"
    $file = Copy-Item -LiteralPath $sourcePath -Destination (Join-Path $Directory "Deskitty-$suffix") -PassThru
    $attachment = @(Sync-ReleaseAttachment -File $file)
    if ($attachment.Count -ne 1 -or $attachment[0].size -ne $file.Length) {
        throw "Unexpected Gitee attachment for $($file.Name)."
    }
    $copy = Join-Path $Directory "gitee-$($file.Name)"
    curl --fail --silent --show-error --location --retry 4 --retry-all-errors --connect-timeout 20 --max-time 300 --output $copy -- $attachment[0].browser_download_url
    if ($LASTEXITCODE) { throw "Could not download $($file.Name) from Gitee for verification." }
    if ((Get-FileHash $copy).Hash -ne (Get-FileHash $file).Hash) { throw "Gitee checksum mismatch for $($file.Name)." }
    Write-Output "Verified $($file.Name)"
}
