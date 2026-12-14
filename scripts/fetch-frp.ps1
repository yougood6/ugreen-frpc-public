param(
    [string]$Version = "0.72.1"
)

$ErrorActionPreference = "Stop"

$Root = Split-Path $PSScriptRoot -Parent
$Cache = Join-Path $env:TEMP "frp-$Version"
New-Item -ItemType Directory -Force -Path $Cache | Out-Null

function Get-FrpAsset([string]$Name) {
    $file = Join-Path $Cache $Name
    if (-not (Test-Path $file)) {
        $url = "https://github.com/fatedier/frp/releases/download/v$Version/$Name"
        Write-Host "downloading $url"
        curl.exe -L --fail --retry 3 -o $file $url
        if ($LASTEXITCODE -ne 0) {
            throw "download failed: $Name"
        }
    }
    return $file
}

function Copy-LinuxFrpc([string]$Arch) {
    $tarName = "frp_${Version}_linux_$Arch.tar.gz"
    $tarPath = Get-FrpAsset $tarName
    $extractDir = Join-Path $Cache "linux-$Arch"
    New-Item -ItemType Directory -Force -Path $extractDir | Out-Null
    tar -xzf $tarPath -C $extractDir
    $frpc = Get-ChildItem $extractDir -Recurse -Filter frpc | Select-Object -First 1
    if (-not $frpc) {
        throw "frpc not found in $tarName"
    }
    $target = Join-Path $Root "frpc\rootfs_$Arch\bin\frpc"
    Copy-Item -LiteralPath $frpc.FullName -Destination $target -Force
    Write-Host "  -> $target"
}

function Copy-WindowsFrpc() {
    $zipName = "frp_${Version}_windows_amd64.zip"
    $zipPath = Get-FrpAsset $zipName
    $extractDir = Join-Path $Cache "windows-amd64"
    New-Item -ItemType Directory -Force -Path $extractDir | Out-Null
    Expand-Archive -Path $zipPath -DestinationPath $extractDir -Force
    $frpc = Get-ChildItem $extractDir -Recurse -Filter frpc.exe | Select-Object -First 1
    if (-not $frpc) {
        throw "frpc.exe not found in $zipName"
    }
    $target = Join-Path $Root "go\frpc.exe"
    Copy-Item -LiteralPath $frpc.FullName -Destination $target -Force
    Write-Host "  -> $target"
}

Write-Host "frp version: $Version"
Copy-LinuxFrpc "amd64"
Copy-LinuxFrpc "arm64"
Copy-WindowsFrpc

Write-Host ""
Write-Host "done. verify with: .\go\frpc.exe --version"
