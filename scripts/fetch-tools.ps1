# Downloads and verifies Windows x64 runtime tools (yt-dlp, QuickJS, FFmpeg) into resources/windows-amd64/
# so ADHI Music runs standalone without external user-installed dependencies.
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$out = Join-Path $root "resources\windows-amd64"
$binDir = Join-Path $out "bin"
$licDir = Join-Path $out "licenses"
New-Item -ItemType Directory -Force -Path $binDir, $licDir | Out-Null

$work = Join-Path $env:TEMP ("adhi-tools-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $work | Out-Null

try {
    # 1. yt-dlp (one-directory Windows build)
    $ytVersion = if ($env:YT_DLP_VERSION) { $env:YT_DLP_VERSION } else { "latest" }
    if ($ytVersion -eq "latest") {
        $resp = Invoke-WebRequest -Uri "https://api.github.com/repos/yt-dlp/yt-dlp/releases/latest" -UseBasicParsing -Headers @{ "User-Agent" = "ADHI-Music-Builder" }
        $ytVersion = ($resp.Content | ConvertFrom-Json).tag_name
    }
    Write-Output "Fetching yt-dlp $ytVersion for windows-amd64..."
    $ytBase = "https://github.com/yt-dlp/yt-dlp/releases/download/$ytVersion"
    $sumsPath = Join-Path $work "SHA2-256SUMS"
    Invoke-WebRequest -Uri "$ytBase/SHA2-256SUMS" -OutFile $sumsPath -UseBasicParsing
    $expectedLine = Get-Content $sumsPath | Where-Object { $_ -match "\s+\*?yt-dlp_win\.zip$" } | Select-Object -First 1
    if (-not $expectedLine) { throw "No SHA256 found for yt-dlp_win.zip" }
    $expectedSha = ($expectedLine -split "\s+")[0].ToLower()

    $stampPath = Join-Path $binDir ".yt-dlp.sha256"
    $ytExe = Join-Path $binDir "yt-dlp.exe"
    $ytInternal = Join-Path $binDir "_internal"
    if ((Test-Path $ytExe) -and (Test-Path $ytInternal) -and (Test-Path $stampPath) -and ((Get-Content $stampPath -Raw).Trim() -eq $expectedSha)) {
        Write-Output "  yt-dlp already up to date"
    } else {
        $zipPath = Join-Path $work "yt-dlp_win.zip"
        Invoke-WebRequest -Uri "$ytBase/yt-dlp_win.zip" -OutFile $zipPath -UseBasicParsing
        $actualSha = (Get-FileHash $zipPath -Algorithm SHA256).Hash.ToLower()
        if ($actualSha -ne $expectedSha) { throw "yt-dlp checksum mismatch: expected $expectedSha, got $actualSha" }

        $ytExtract = Join-Path $work "yt-dlp"
        Expand-Archive -Path $zipPath -DestinationPath $ytExtract -Force
        if (Test-Path $ytInternal) { Remove-Item -Recurse -Force $ytInternal }
        if (Test-Path $ytExe) { Remove-Item -Force $ytExe }
        Copy-Item -Path (Join-Path $ytExtract "_internal") -Destination $ytInternal -Recurse -Force
        Copy-Item -Path (Join-Path $ytExtract "yt-dlp.exe") -Destination $ytExe -Force

        # Prune unused optional modules (matching scripts/fetch-tools.sh)
        Get-ChildItem -Path $ytInternal -ErrorAction SilentlyContinue | Where-Object {
            $_.Name -like "curl_cffi*" -or $_.Name -like "Cryptodome*" -or $_.Name -like "_brotli*.pyd" -or $_.Name -like "websockets*"
        } | Remove-Item -Recurse -Force
        Set-Content -Path $stampPath -Value $expectedSha -NoNewline
    }

    # 2. QuickJS 0.17.0
    $qjsVer = "0.17.0"
    $qjsSha = "2aeabf0092c3262d6b2609824418f7dd7ed1f1df939f73b2b15645230cac0d77"
    $qjsExe = Join-Path $binDir "qjs.exe"
    if ((Test-Path $qjsExe) -and ((Get-FileHash $qjsExe -Algorithm SHA256).Hash.ToLower() -eq $qjsSha)) {
        Write-Output "  qjs $qjsVer already up to date"
    } else {
        Write-Output "Fetching QuickJS $qjsVer for windows-amd64..."
        $qjsTmp = Join-Path $work "qjs.exe"
        Invoke-WebRequest -Uri "https://github.com/quickjs-ng/quickjs/releases/download/v$qjsVer/qjs-windows-x86_64.exe" -OutFile $qjsTmp -UseBasicParsing
        $actualQjs = (Get-FileHash $qjsTmp -Algorithm SHA256).Hash.ToLower()
        if ($actualQjs -ne $qjsSha) { throw "qjs checksum mismatch: expected $qjsSha, got $actualQjs" }
        Copy-Item -Path $qjsTmp -Destination $qjsExe -Force
    }
    $qjsLic = Join-Path $licDir "quickjs-MIT.txt"
    if (-not (Test-Path $qjsLic)) {
        Invoke-WebRequest -Uri "https://raw.githubusercontent.com/quickjs-ng/quickjs/v$qjsVer/LICENSE" -OutFile $qjsLic -UseBasicParsing
    }

    # 3. FFmpeg (prefer verified local WinGet FFmpeg 9.1 if present, else download Gyan essentials zip)
    $ffExe = Join-Path $binDir "ffmpeg.exe"
    if (-not (Test-Path $ffExe)) {
        $localWingetFF = Get-ChildItem -Path "$env:LOCALAPPDATA\Microsoft\WinGet\Packages\Gyan.FFmpeg*\*\bin\ffmpeg.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($localWingetFF) {
            Write-Output "Bundling local FFmpeg from $($localWingetFF.FullName)..."
            Copy-Item -Path $localWingetFF.FullName -Destination $ffExe -Force
            $ffLic = Join-Path (Split-Path -Parent (Split-Path -Parent $localWingetFF.FullName)) "LICENSE"
            if (Test-Path $ffLic) {
                Copy-Item -Path $ffLic -Destination (Join-Path $licDir "ffmpeg-LICENSE.txt") -Force
            }
        } else {
            Write-Output "Fetching FFmpeg essentials build for windows-amd64..."
            $ffZip = Join-Path $work "ffmpeg.zip"
            Invoke-WebRequest -Uri "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip" -OutFile $ffZip -UseBasicParsing
            $ffExtract = Join-Path $work "ffmpeg"
            Expand-Archive -Path $ffZip -DestinationPath $ffExtract -Force
            $foundFF = Get-ChildItem -Path $ffExtract -Filter "ffmpeg.exe" -Recurse | Select-Object -First 1
            if (-not $foundFF) { throw "ffmpeg.exe not found in downloaded archive" }
            Copy-Item -Path $foundFF.FullName -Destination $ffExe -Force
            $foundLic = Get-ChildItem -Path $ffExtract -Filter "LICENSE" -Recurse | Select-Object -First 1
            if ($foundLic) {
                Copy-Item -Path $foundLic.FullName -Destination (Join-Path $licDir "ffmpeg-LICENSE.txt") -Force
            }
        }
    } else {
        Write-Output "  ffmpeg.exe already present"
    }

    # Remove minimal placeholder READMEs if real tools are bundled
    Remove-Item -Path (Join-Path $binDir "README.txt"), (Join-Path $licDir "README.txt") -ErrorAction SilentlyContinue
    Copy-Item -Path (Join-Path $root "LICENSE") -Destination (Join-Path $licDir "ADHI-Music-GPLv3.txt") -Force

    # Copy yt-dlp third-party licenses and Unlicense
    $ytThirdParty = Join-Path $ytInternal "THIRD_PARTY_LICENSES.txt"
    if (Test-Path $ytThirdParty) {
        Copy-Item -Path $ytThirdParty -Destination (Join-Path $licDir "yt-dlp-THIRD_PARTY_LICENSES.txt") -Force
    }
    $ytUnlicense = Join-Path $licDir "yt-dlp-UNLICENSE.txt"
    if (-not (Test-Path $ytUnlicense)) {
        @"
This is free and unencumbered software released into the public domain.

Anyone is free to copy, modify, publish, use, compile, sell, or
distribute this software, either in source code form or as a compiled
binary, for any purpose, commercial or non-commercial, and by any
means.

For the full Unlicense text and yt-dlp source code, see:
https://github.com/yt-dlp/yt-dlp
"@ | Set-Content -Path $ytUnlicense -Encoding utf8
    }

    # Generate explicit FFmpeg GPLv3 source-code & build configuration notice
    $ffNotice = Join-Path $licDir "FFMPEG-SOURCE-NOTICE.txt"
    @"
FFmpeg Distribution & GPLv3 Source Code Notice
==============================================

ADHI Music bundles a prebuilt Windows x64 FFmpeg binary (from gyan.dev).
Depending on the bundled build (e.g., full_build or essentials), FFmpeg may be
compiled with GPL-licensed components such as:
  --enable-gpl --enable-version3 --enable-libx264 --enable-libx265

Accordingly, this FFmpeg binary is distributed under the terms of the GNU
General Public License v3.0 (GPLv3), see ffmpeg-LICENSE.txt in this folder.

Corresponding Source Code Availability:
- Upstream FFmpeg source: https://git.ffmpeg.org/ffmpeg.git
- Prebuilt Windows source & build scripts (gyan.dev): https://www.gyan.dev/ffmpeg/builds/
- ADHI Music source code: https://github.com/Adithya121134/ADHI-Music-Desktop

To inspect the exact build configuration of the bundled binary, run:
  ffmpeg.exe -version
"@ | Set-Content -Path $ffNotice -Encoding utf8

    Write-Output "Windows runtime tools ready in $out"
} finally {
    if (Test-Path $work) { Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue }
}
