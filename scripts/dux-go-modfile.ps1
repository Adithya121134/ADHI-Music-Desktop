# Generates .mygo/dux-go/go.mod with the Windows dux-go lyrics compatibility patch applied,
# mirroring scripts/dux-go-modfile.sh for Windows PowerShell without requiring bash/patch.exe.
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $env:GOFLAGS = ""
    & go mod download github.com/duxlabs-dev/dux-go | Out-Null
    $module = (& go list -m -f "{{.Dir}}" github.com/duxlabs-dev/dux-go).Trim()
    if (-not $module -or -not (Test-Path $module)) {
        throw "Cannot find github.com/duxlabs-dev/dux-go in module cache"
    }

    $out = Join-Path $root ".mygo\dux-go"
    $modOut = Join-Path $out "module"
    if (Test-Path $out) {
        Remove-Item -Recurse -Force $out
    }
    New-Item -ItemType Directory -Force -Path $modOut | Out-Null
    Copy-Item -Path (Join-Path $module "*") -Destination $modOut -Recurse -Force

    # Make copied files writable
    Get-ChildItem -Path $modOut -Recurse -File | ForEach-Object { $_.IsReadOnly = $false }

    # Apply the exact changes from patches/dux_go_lyrics_windows.patch to lyrics/command.go
    $cmdPath = Join-Path $modOut "lyrics\command.go"
    $cmdText = Get-Content -Path $cmdPath -Raw
    $cmdText = $cmdText -replace "\t`"syscall`"\r?\n", ""
    $cmdText = $cmdText -replace "\t\tcmd\.SysProcAttr = &syscall\.SysProcAttr\{Setpgid: true\}\r?\n\t\tcmd\.Cancel = func\(\) error \{ return syscall\.Kill\(-cmd\.Process\.Pid, syscall\.SIGKILL\) \}", "`t`tkillProcessGroupOnCancel(cmd)"
    Set-Content -Path $cmdPath -Value $cmdText -NoNewline

    $otherCode = @"
//go:build !unix

package lyrics

import "os/exec"

// killProcessGroupOnCancel keeps exec's default cancel, which kills only cmd:
// process groups are a Unix feature.
func killProcessGroupOnCancel(*exec.Cmd) {}
"@
    Set-Content -Path (Join-Path $modOut "lyrics\command_other.go") -Value $otherCode

    $unixCode = @"
//go:build unix

package lyrics

import (
	"os/exec"
	"syscall"
)

// killProcessGroupOnCancel runs cmd in its own process group and kills the
// whole group on cancel, so a script's children do not outlive the timeout.
func killProcessGroupOnCancel(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
"@
    Set-Content -Path (Join-Path $modOut "lyrics\command_unix.go") -Value $unixCode

    Copy-Item -Path (Join-Path $root "go.mod") -Destination (Join-Path $out "go.mod") -Force
    Copy-Item -Path (Join-Path $root "go.sum") -Destination (Join-Path $out "go.sum") -Force

    $modOutForward = $modOut -replace "\\", "/"
    $goModOut = Join-Path $out "go.mod"
    & go mod edit -modfile="$goModOut" -replace="github.com/duxlabs-dev/dux-go=$modOutForward"
    Write-Output ($goModOut -replace "\\", "/")
} finally {
    Pop-Location
}
