# Windows 下交叉编译 Linux 版 frpc-server
# 用法:
#   powershell -ExecutionPolicy Bypass -File go\build.ps1
#   或在 go 目录: .\build.ps1
# 可选参数:
#   -Windows   额外编译本机 Windows 调试版 frpc-server.exe

param(
    [switch]$Windows
)

$ErrorActionPreference = "Stop"

# UGOS sets GODEBUG=tlskyber=0. Go 1.27 removed that setting and exits at
# startup, so keep production builds on the last compatible toolchain.
if (-not $env:GOTOOLCHAIN) {
    $env:GOTOOLCHAIN = "go1.26.4"
}

$GoDir = $PSScriptRoot
$Root = Split-Path $GoDir -Parent
$OutAmd64 = Join-Path $Root "frpc\rootfs_amd64\bin\frpc-server"
$OutArm64 = Join-Path $Root "frpc\rootfs_arm64\bin\frpc-server"

function Build-Linux {
    param(
        [string]$Arch,
        [string]$Out
    )

    $dir = Split-Path $Out -Parent
    if (-not (Test-Path $dir)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
    }

    Write-Host "==> build frpc-server (linux/$Arch)" -ForegroundColor Cyan
    Push-Location $GoDir
    try {
        $env:GOOS = "linux"
        $env:GOARCH = $Arch
        $env:CGO_ENABLED = "0"
        go build -trimpath -ldflags="-s -w" -o $Out .
        if ($LASTEXITCODE -ne 0) { throw "go build failed for linux/$Arch" }
    }
    finally {
        Pop-Location
        Remove-Item Env:GOOS -ErrorAction SilentlyContinue
        Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
        Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
    }

    $item = Get-Item $Out
    Write-Host "    -> $($item.FullName) ($([math]::Round($item.Length / 1KB, 1)) KB)" -ForegroundColor Green
}

Build-Linux -Arch "amd64" -Out $OutAmd64
Build-Linux -Arch "arm64" -Out $OutArm64

if ($Windows) {
    $OutWin = Join-Path $GoDir "frpc-server.exe"
    Write-Host "==> build frpc-server (windows/amd64)" -ForegroundColor Cyan
    Push-Location $GoDir
    try {
        Remove-Item Env:GOOS -ErrorAction SilentlyContinue
        Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
        $env:CGO_ENABLED = "0"
        go build -trimpath -ldflags="-s -w" -o $OutWin .
        if ($LASTEXITCODE -ne 0) { throw "go build failed for windows" }
    }
    finally {
        Pop-Location
        Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
    }
    $item = Get-Item $OutWin
    Write-Host "    -> $($item.FullName) ($([math]::Round($item.Length / 1KB, 1)) KB)" -ForegroundColor Green
}

Write-Host ""
Write-Host "done. remember to copy frpc client binary to:" -ForegroundColor Yellow
Write-Host "  frpc\rootfs_amd64\bin\frpc"
Write-Host "  frpc\rootfs_arm64\bin\frpc"
Write-Host ""
Write-Host "note: frpc-server auto-chmods frpc on first run if needed." -ForegroundColor Yellow
Write-Host "      on Linux builds, build.sh sets +x on packaged binaries."
