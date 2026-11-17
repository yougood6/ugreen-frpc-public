# UGOS 应用一键打包（Windows）
# 用法:
#   powershell -ExecutionPolicy Bypass -File pack.ps1
#   powershell -ExecutionPolicy Bypass -File pack.ps1 -Build 13
#   powershell -ExecutionPolicy Bypass -File pack.ps1 -Build 0          # 交互输入或使用上次+1
#   powershell -ExecutionPolicy Bypass -File pack.ps1 -SkipWeb -SkipGo
#   powershell -ExecutionPolicy Bypass -File pack.ps1 -Arch amd64

param(
    [int]$Build = 0,
    [ValidateSet("all", "amd64", "arm64")]
    [string]$Arch = "all",
    [switch]$SkipWeb,
    [switch]$SkipGo,
    [switch]$NoPrompt
)

$ErrorActionPreference = "Stop"

$Root = $PSScriptRoot
$WebDir = Join-Path $Root "frpc-web"
$FrpcDir = Join-Path $Root "frpc"
$WwwDir = Join-Path $FrpcDir "rootfs_common\www"
$WebDist = Join-Path $WebDir "dist"
$BuildNumberFile = Join-Path $FrpcDir ".build-number"
$UpkDir = Join-Path $FrpcDir "build_dir\pkgs\upk"

function Write-Step([string]$Msg) {
    Write-Host ""
    Write-Host "==> $Msg" -ForegroundColor Cyan
}

function Get-LastBuildNumber {
    if (Test-Path $BuildNumberFile) {
        $raw = (Get-Content $BuildNumberFile -Raw).Trim()
        if ($raw -match '^\d+$') {
            return [int]$raw
        }
    }

    $max = 0
    if (Test-Path $UpkDir) {
        Get-ChildItem $UpkDir -Filter "*.upk" -File -ErrorAction SilentlyContinue | ForEach-Object {
            if ($_.Name -match '_(\d+)\.upk$') {
                $n = [int]$Matches[1]
                if ($n -gt $max) { $max = $n }
            } elseif ($_.BaseName -match '\.(\d+)$') {
                $n = [int]$Matches[1]
                if ($n -gt $max) { $max = $n }
            }
        }
    }

    $configPath = Join-Path $FrpcDir "build_dir\rootfs\config.json"
    if ($max -eq 0 -and (Test-Path $configPath)) {
        try {
            $cfg = Get-Content $configPath -Raw | ConvertFrom-Json
            if ($cfg.version.version -match '\.(\d+)$') {
                $max = [int]$Matches[1]
            }
        } catch {}
    }

    return $max
}

function Resolve-BuildNumber {
    param([int]$Requested)

    $last = Get-LastBuildNumber

    if ($Requested -gt 0) {
        Write-Host "    build number: $Requested (specified)" -ForegroundColor DarkGray
        return $Requested
    }

    $defaultNext = $last + 1
    if ($NoPrompt) {
        Write-Host "    build number: $defaultNext (auto, last=$last)" -ForegroundColor DarkGray
        return $defaultNext
    }

    $hint = if ($last -gt 0) { "last=$last, Enter=$defaultNext" } else { "Enter=$defaultNext" }
    $input = Read-Host "Build number ($hint)"
    if ($input -match '^\s*$') {
        return $defaultNext
    }
    if ($input -match '^\d+$') {
        return [int]$input
    }

    throw "invalid build number: $input"
}

function Save-BuildNumber([int]$Number) {
    Set-Content -Path $BuildNumberFile -Value $Number -Encoding ASCII -NoNewline
}

function Build-Web {
    Write-Step "build frontend -> frpc/rootfs_common/www"

    if (-not (Test-Path (Join-Path $WebDir "package.json"))) {
        throw "frpc-web/package.json not found"
    }

    Push-Location $WebDir
    try {
        if (Test-Path "pnpm-lock.yaml") {
            pnpm install --frozen-lockfile
            if ($LASTEXITCODE -ne 0) { throw "pnpm install failed" }
            pnpm run build
        } elseif (Test-Path "package-lock.json") {
            npm ci
            if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
            npm run build
        } else {
            npm install
            if ($LASTEXITCODE -ne 0) { throw "npm install failed" }
            npm run build
        }
        if ($LASTEXITCODE -ne 0) { throw "frontend build failed" }
    }
    finally {
        Pop-Location
    }

    if (-not (Test-Path $WebDist)) {
        throw "frpc-web/dist not found after build"
    }

    if (-not (Test-Path $WwwDir)) {
        New-Item -ItemType Directory -Path $WwwDir -Force | Out-Null
    }

    Get-ChildItem $WwwDir -Force | Remove-Item -Recurse -Force
    Copy-Item -Path (Join-Path $WebDist "*") -Destination $WwwDir -Recurse -Force

    $files = (Get-ChildItem $WwwDir -Recurse -File).Count
    Write-Host "    copied $files files to $WwwDir" -ForegroundColor Green
}

function Build-Go {
    Write-Step "build frpc-server -> frpc/rootfs_*/bin"
    $buildScript = Join-Path $Root "go\build.ps1"
    if (-not (Test-Path $buildScript)) {
        throw "go/build.ps1 not found"
    }
    & $buildScript
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
}

function Invoke-UgcliPack {
    param(
        [int]$BuildNumber,
        [string]$TargetArch
    )

    Write-Step "ugcli pack --arch $TargetArch --build $BuildNumber"

    $ugcli = Get-Command ugcli -ErrorAction SilentlyContinue
    if (-not $ugcli) {
        $localUgcli = Join-Path $env:LOCALAPPDATA "ugcli\ugcli.exe"
        if (Test-Path $localUgcli) {
            $ugcli = Get-Item $localUgcli
        }
    }
    if (-not $ugcli) {
        throw "ugcli not found. install UGOS developer tools and add ugcli to PATH, or place it at $env:LOCALAPPDATA\ugcli\ugcli.exe"
    }

    $ugcliPath = if ($ugcli.Path) { $ugcli.Path } else { $ugcli.FullName }

    Push-Location $FrpcDir
    try {
        & $ugcliPath pack --arch $TargetArch --build $BuildNumber
        if ($LASTEXITCODE -ne 0) { throw "ugcli pack failed (exit $LASTEXITCODE)" }
    }
    finally {
        Pop-Location
    }

    Save-BuildNumber $BuildNumber

    if (Test-Path $UpkDir) {
        Write-Host ""
        Write-Host "generated packages:" -ForegroundColor Green
        Get-ChildItem $UpkDir -Filter "*.upk" -File |
            Sort-Object LastWriteTime -Descending |
            Select-Object -First 5 |
            ForEach-Object {
                $kb = [math]::Round($_.Length / 1KB, 1)
                Write-Host "  $($_.FullName) ($kb KB)" -ForegroundColor Green
            }
    }
}

Write-Host "ugreen-frpc pack" -ForegroundColor White
Write-Host "  project: $FrpcDir" -ForegroundColor DarkGray

$buildNum = Resolve-BuildNumber -Requested $Build

if (-not $SkipWeb) { Build-Web } else { Write-Host "skip web build (-SkipWeb)" -ForegroundColor Yellow }
if (-not $SkipGo) { Build-Go } else { Write-Host "skip go build (-SkipGo)" -ForegroundColor Yellow }

Invoke-UgcliPack -BuildNumber $buildNum -TargetArch $Arch

Write-Host ""
Write-Host "done. build number saved to frpc/.build-number ($buildNum)" -ForegroundColor Green
