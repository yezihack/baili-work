<#
.SYNOPSIS
    workbench 开发启动脚本
.DESCRIPTION
    检查依赖（Go / Wails CLI / 前端依赖）后启动 `wails dev`，带前端热重载。
    针对本项目已知的两个坑做了处理：
      1. Wails v2.13+ 要求 CLI 版本与 go.mod 中的 wails 库版本一致；
      2. Windows 上用 npm.cmd（而非 npm）调用，规避 PowerShell 执行策略 / 沙箱拦截。
    用法：
      .\dev.cmd            （双击，自动绕过执行策略）
      或 PowerShell 中：.\dev.ps1
#>

$ErrorActionPreference = 'Stop'

# 任何致命错误都不要静默关窗：打印错误并等待按键，方便排查
trap {
    Write-Host "`n[启动失败] $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "请查看上方错误信息，按任意键退出 ..." -ForegroundColor DarkGray
    $null = [Console]::ReadKey($true)
    exit 1
}

# 脚本所在目录即项目根目录，保证从任意位置执行都正确
$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Definition
Set-Location $ProjectRoot

function Write-Step($msg) {
    Write-Host "`n==> $msg" -ForegroundColor Cyan
}

function Test-Command($name) {
    return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

# ---------------------------------------------------------------------------
# 1. Go 工具链
# ---------------------------------------------------------------------------
Write-Step "检查 Go 工具链 ..."
if (-not (Test-Command go)) {
    Write-Host "未找到 go 命令，请先安装 Go 1.25+ 并加入 PATH。" -ForegroundColor Red
    exit 1
}
Write-Host "go 就绪：$(go version 2>&1 | Select-Object -First 1)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# 2. Wails CLI
# ---------------------------------------------------------------------------
Write-Step "检查 Wails CLI ..."
if (-not (Test-Command wails)) {
    Write-Host "未找到 wails 命令。" -ForegroundColor Red
    Write-Host "请先安装：go install github.com/wailsapp/wails/v2/cmd/wails@latest" -ForegroundColor Red
    Write-Host "并确保 wails 所在目录（本项目依赖 D:\gopath\bin）在 PATH 中。" -ForegroundColor Red
    exit 1
}

# 校验 CLI 版本与 go.mod 一致（项目硬性约束）
$cliVerRaw = (& wails version 2>&1 | Select-Object -First 1)
$cliVer = ($cliVerRaw -replace '[^0-9.]').Trim()
$wailsLibVer = $null
if (Test-Path go.mod) {
    $goMod = Get-Content go.mod -Raw
    if ($goMod -match 'wailsapp/wails/v2\s+v([0-9]+\.[0-9]+\.[0-9]+)') {
        $wailsLibVer = $matches[1]
    }
}
Write-Host "Wails CLI: v$cliVer" -ForegroundColor Green
if ($wailsLibVer) {
    Write-Host "go.mod 要求 wails 库版本: v$wailsLibVer" -ForegroundColor Green
    if ($cliVer -ne $wailsLibVer) {
        Write-Host "  [!] 版本不一致：CLI 为 v$cliVer，go.mod 要求 v$wailsLibVer。" -ForegroundColor Yellow
        Write-Host "    Wails v2.13+ 要求 CLI 与库同版本，否则构建可能异常。" -ForegroundColor Yellow
        Write-Host "    请升级 CLI：go install github.com/wailsapp/wails/v2/cmd/wails@v$wailsLibVer" -ForegroundColor Yellow
        $reply = Read-Host "是否仍要以当前 CLI 继续？(y/N)"
        if ($reply -notmatch '^[yY]') { exit 1 }
    }
}

# ---------------------------------------------------------------------------
# 3. 前端依赖
# ---------------------------------------------------------------------------
Write-Step "检查前端依赖 ..."
$frontendDir = Join-Path $ProjectRoot 'frontend'
$nodeModules = Join-Path $frontendDir 'node_modules'
if (-not (Test-Path $nodeModules)) {
    Write-Host "未检测到 frontend/node_modules，先安装依赖 ..." -ForegroundColor Yellow
    Push-Location $frontendDir
    try {
        & npm.cmd install
        if ($LASTEXITCODE -ne 0) { throw "npm install 失败（退出码 $LASTEXITCODE）" }
    }
    finally {
        Pop-Location
    }
    Write-Host "前端依赖安装完成。" -ForegroundColor Green
}
else {
    Write-Host "前端依赖已存在，跳过安装。" -ForegroundColor Green
}

# ---------------------------------------------------------------------------
# 4. 启动开发模式
# ---------------------------------------------------------------------------
Write-Step "启动 wails dev（前端热重载）..."
Write-Host "提示：修改 Go 导出方法后运行 'wails generate module' 刷新 TS 绑定。" -ForegroundColor DarkGray
& wails dev
if ($LASTEXITCODE -ne 0) {
    Write-Host "wails dev 退出码 $LASTEXITCODE" -ForegroundColor Red
    Write-Host "按任意键退出 ..." -ForegroundColor DarkGray
    $null = [Console]::ReadKey($true)
    exit $LASTEXITCODE
}

