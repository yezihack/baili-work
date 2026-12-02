<#
.SYNOPSIS
    百里觅码一键打包脚本（Windows）：安装版 + 绿色版 + 可双击单文件 exe。

.DESCRIPTION
    构建 Windows amd64 / arm64 双架构，产物统一输出到 dist/：
      - bailiwork-windows-<arch>-setup.exe    NSIS 安装包
      - bailiwork-windows-<arch>-portable.zip 绿色版（exe + 使用说明 + 配置模板）
      - bailiwork-windows-<arch>.exe          单文件 exe，双击即可运行

    数据目录沿用 %USERPROFILE%\.bailiwork，与安装版共用；发布包不含本地数据。

    用法：
      .\package.cmd                 双击运行，版本号取 git 最新 tag
      .\package.cmd 0.2.0           指定版本号
      .\package.ps1 -Version 0.2.0  PowerShell 中调用
      .\package.ps1 -Version 0.2.0 -Arch dual  一次性构建双架构（arm64 交叉编译可能挂起）

.PARAMETER Version
    发布版本号（不含 v 前缀）。默认取 git 最近 tag，去掉前导 v。
.PARAMETER Arch
    构建架构：amd64（默认）、arm64、dual（两者）。生产双架构产物由 GitHub Actions 产出。
#>
param(
    [Parameter(Position = 0)]
    [string]$Version,

    [Parameter()]
    [ValidateSet('amd64', 'arm64', 'dual')]
    [string]$Arch = 'amd64'
)

$ErrorActionPreference = 'Stop'
trap {
    Write-Host "`n[打包失败] $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "请查看上方错误信息，按任意键退出 ..." -ForegroundColor DarkGray
    $null = [Console]::ReadKey($true)
    exit 1
}

$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition
Set-Location $ProjectRoot

function Write-Step($msg) {
    Write-Host "`n==> $msg" -ForegroundColor Cyan
}

function Test-Command($name) {
    return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

# 版本号
if (-not $Version) {
    $tag = (& git describe --tags --abbrev=0 2>$null).Trim()
    if ($LASTEXITCODE -ne 0 -or -not $tag) {
        $Version = '0.0.0-dev'
    }
    else {
        $Version = $tag -replace '^v', ''
    }
}
$Commit = (& git rev-parse --short HEAD).Trim()
if ($LASTEXITCODE -ne 0) { $Commit = 'unknown' }
$BuildTime = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
$LDFlags = "-X github.com/yezihack/baili-work/internal/version.Version=$Version " +
           "-X github.com/yezihack/baili-work/internal/version.Commit=$Commit " +
           "-X github.com/yezihack/baili-work/internal/version.BuildTime=$BuildTime"

Write-Host "版本: $Version  提交: $Commit  时间: $BuildTime" -ForegroundColor Green

# 依赖检查
Write-Step '检查构建依赖 ...'
foreach ($tool in @('go', 'wails', 'npm.cmd', 'makensis')) {
    if (-not (Test-Command $tool)) {
        throw "未找到 $tool。请先安装：$tool（NSIS 可用 scoop install nsis 安装）"
    }
    Write-Host "  [OK] $tool" -ForegroundColor Green
}
$FrontendDir = Join-Path $ProjectRoot 'frontend'
if (-not (Test-Path (Join-Path $FrontendDir 'node_modules'))) {
    Write-Host '前端依赖不存在，执行 npm ci ...' -ForegroundColor Yellow
    Push-Location $FrontendDir
    try {
        & npm.cmd ci
        if ($LASTEXITCODE -ne 0) { throw "npm ci 失败（退出码 $LASTEXITCODE）" }
    }
    finally { Pop-Location }
}

$BinDir = Join-Path $ProjectRoot 'build\bin'
$DistDir = Join-Path $ProjectRoot 'dist'
if (Test-Path $DistDir) { Remove-Item -LiteralPath $DistDir -Recurse -Force }
New-Item -ItemType Directory -Path $DistDir -Force | Out-Null

# 清理旧产物，避免单架构构建复用了上一次带架构后缀的陈旧 exe / installer
foreach ($stale in @(
    'bailiwork.exe', 'bailiwork-installer.exe',
    'bailiwork-amd64.exe', 'bailiwork-amd64-installer.exe',
    'bailiwork-arm64.exe', 'bailiwork-arm64-installer.exe'
)) {
    $stalePath = Join-Path $BinDir $stale
    if (Test-Path $stalePath) { Remove-Item -LiteralPath $stalePath -Force }
}

# 构建指定架构 + NSIS 安装包（默认 amd64；arm64 交叉编译在本机可能长时间挂起，生产环境请用 CI）
$Platforms = if ($Arch -eq 'dual') { 'windows/amd64,windows/arm64' } else { "windows/$Arch" }
Write-Step "构建 Windows $Arch（含 NSIS 安装包）..."
& wails build -platform $Platforms -ldflags $LDFlags -nsis
if ($LASTEXITCODE -ne 0) { throw "wails build 失败（退出码 $LASTEXITCODE）" }

# 使用说明（UTF-8 BOM，兼容 Windows 记事本）
$ReadmeLines = @(
    "百里觅码（bailiwork）$Version 使用说明",
    '========================================',
    '',
    '1. 运行：双击 bailiwork.exe 即可启动，无需安装。',
    '2. 系统要求：Windows 10 / 11；依赖 WebView2 Runtime（Win11 自带，Win10 请安装 Microsoft Edge WebView2 Runtime）。',
    '3. 数据位置：所有数据保存在 %USERPROFILE%\.bailiwork，与安装版共用；绿色版不会把数据写入程序目录。',
    '4. 配置：首次启动自动生成配置文件；如需自定义，参考 config.example.yaml，放到 %USERPROFILE%\.bailiwork\config.yaml。',
    '5. 卸载：安装版可通过系统设置卸载；绿色版直接删除所在文件夹即可。',
    ''
)
$ReadmeTmp = Join-Path $DistDir 'README.txt.tmp'
$ReadmePath = Join-Path $DistDir 'README.txt'
[System.IO.File]::WriteAllText($ReadmeTmp, ($ReadmeLines -join "`r`n"), (New-Object System.Text.UTF8Encoding($true)))
Move-Item -LiteralPath $ReadmeTmp -Destination $ReadmePath -Force

$ConfigTemplate = Join-Path $ProjectRoot 'internal\config\config.example.yaml'
$ConfigCopy = Join-Path $DistDir 'config.example.yaml'
if (Test-Path $ConfigTemplate) { Copy-Item -LiteralPath $ConfigTemplate -Destination $ConfigCopy -Force }

$ArchList = if ($Arch -eq 'dual') { @('amd64', 'arm64') } else { @($Arch) }
foreach ($arch in $ArchList) {
    Write-Step "整理 $arch 产物 ..."
    $exe = Join-Path $BinDir "bailiwork-$arch.exe"
    if (-not (Test-Path $exe)) { $exe = Join-Path $BinDir 'bailiwork.exe' }
    $installer = Join-Path $BinDir "bailiwork-$arch-installer.exe"
    if (-not (Test-Path $installer)) { $installer = Join-Path $BinDir 'bailiwork-installer.exe' }
    if (-not (Test-Path $exe)) { throw "未找到构建产物：$exe" }

    # 单文件 exe（双击运行）
    Copy-Item -LiteralPath $exe -Destination (Join-Path $DistDir "bailiwork-windows-$arch.exe") -Force
    # 安装包
    if (Test-Path $installer) {
        Copy-Item -LiteralPath $installer -Destination (Join-Path $DistDir "bailiwork-windows-$arch-setup.exe") -Force
    }
    else {
        Write-Host "  [!] 未找到安装包：$installer" -ForegroundColor Yellow
    }

    # 绿色版：统一命名 exe + 使用说明 + 配置模板
    $stage = Join-Path $DistDir "stage-$arch"
    New-Item -ItemType Directory -Path $stage -Force | Out-Null
    Copy-Item -LiteralPath $exe -Destination (Join-Path $stage 'bailiwork.exe') -Force
    Copy-Item -LiteralPath $ReadmePath -Destination (Join-Path $stage 'README.txt') -Force
    if (Test-Path $ConfigCopy) { Copy-Item -LiteralPath $ConfigCopy -Destination (Join-Path $stage 'config.example.yaml') -Force }
    $filesToZip = @(
        (Join-Path $stage 'bailiwork.exe'),
        (Join-Path $stage 'README.txt')
    )
    if (Test-Path (Join-Path $stage 'config.example.yaml')) {
        $filesToZip += (Join-Path $stage 'config.example.yaml')
    }
    $zip = Join-Path $DistDir "bailiwork-windows-$arch-portable.zip"
    if (Test-Path $zip) { Remove-Item -LiteralPath $zip -Force }
    Compress-Archive -LiteralPath $filesToZip -DestinationPath $zip -CompressionLevel Optimal
    Remove-Item -LiteralPath $stage -Recurse -Force
    Write-Host "  [OK] $zip" -ForegroundColor Green
}

Write-Host "`n打包完成，产物目录：$DistDir" -ForegroundColor Green
Get-ChildItem -LiteralPath $DistDir -File | Sort-Object Name | Format-Table Name, @{ L = 'Size(MB)'; E = { [math]::Round($_.Length / 1MB, 1) } } -AutoSize
