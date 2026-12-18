<#
.SYNOPSIS
    baili-work 开发/构建启动脚本
.DESCRIPTION
    检查依赖（Go / Wails CLI / 前端依赖）后根据模式启动：
      - dev:   启动 `wails dev`，带前端热重载
      - build: 构建生产版本 `wails build`
      - run:   构建后运行（仅在 build 模式下可用）

    针对本项目已知的几个坑做了处理：
      1. Wails v2.16 要求 CLI 版本与 go.mod 中的 wails 库版本一致；
      2. Windows 上用 npm.cmd（而非 npm）调用，规避 PowerShell 执行策略 / 沙箱拦截；
      3. 纯 Go 构建，无 CGO 依赖，直接 `wails build` 即可，
         工作台库与配置统一存放在用户目录 ~/.bailiwork/；
      4. 构建完成后在产物目录生成 SHA256SUMS.txt，供 Release 与应用内更新器校验。

    用法：
      .\dev.cmd                 （双击，默认 dev 模式）
      .\dev.cmd dev             （开发模式）
      .\dev.cmd build           （构建模式）
      .\dev.cmd build run       （构建后运行）
      .\dev.cmd build installer （构建并生成 Inno Setup 安装包）
      或 PowerShell 中：
      .\dev.ps1 dev
      .\dev.ps1 build
      .\dev.ps1 build -Run
      .\dev.ps1 build -Installer
.PARAMETER Mode
    运行模式：dev（开发）或 build（构建），默认 dev
.PARAMETER Run
    构建后是否运行（仅 build 模式有效）
.PARAMETER Installer
    是否额外生成 Inno Setup 安装包（仅 build 模式有效，需安装 Inno Setup / iscc）
#>

param(
    [Parameter(Position = 0)]
    [ValidateSet('dev', 'build')]
    [string]$Mode = 'dev',

    [Parameter()]
    [switch]$Run,

    [Parameter()]
    [switch]$Installer
)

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

function New-ChecksumFile([string]$dir) {
    if (-not (Test-Path $dir)) { return }
    $script = Join-Path $ProjectRoot 'scripts\generate-sha256.mjs'
    $output = Join-Path $dir 'SHA256SUMS.txt'
    & node $script $output $dir
    if ($LASTEXITCODE -ne 0) { throw "生成校验清单失败：$dir" }
}

function Write-Step($msg) {
    Write-Host "`n==> $msg" -ForegroundColor Cyan
}

function Test-Command($name) {
    return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

# ---------------------------------------------------------------------------
# 1. 检查配置与用户数据目录（与 Go internal/config.Load 查找顺序一致）
# ---------------------------------------------------------------------------
Write-Step "检查配置与数据目录 ..."
$userHome = if ($env:USERPROFILE) { $env:USERPROFILE } else { [Environment]::GetFolderPath('UserProfile') }
$userDataDir = Join-Path $userHome '.bailiwork'
$userConfigPath = Join-Path $userDataDir 'config.yaml'
$configCandidates = @(
    $userConfigPath,
    (Join-Path $ProjectRoot 'config.yaml'),
    (Join-Path $ProjectRoot 'configs\config.yaml')
)
$activeConfig = $configCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if ($activeConfig) {
    Write-Host "配置文件：$activeConfig" -ForegroundColor Green
    $legacyCfg = Join-Path $ProjectRoot 'configs\config.yaml'
    if ($activeConfig -eq $userConfigPath -and (Test-Path $legacyCfg)) {
        Write-Host "提示：已优先使用用户目录配置；项目内旧路径 configs\config.yaml 不会被加载。" -ForegroundColor DarkGray
    }
}
else {
    Write-Host "未找到已有配置文件，启动时将自动在用户目录生成默认配置：$userConfigPath" -ForegroundColor Yellow
}
Write-Host "数据目录：$userDataDir" -ForegroundColor Green

# ---------------------------------------------------------------------------
# 2. Go 工具链
# ---------------------------------------------------------------------------
Write-Step "检查 Go 工具链 ..."
if (-not (Test-Command go)) {
    Write-Host "未找到 go 命令，请先安装 Go 1.26+ 并加入 PATH。" -ForegroundColor Red
    exit 1
}
Write-Host "go 就绪：$(go version 2>&1 | Select-Object -First 1)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# 3. Wails CLI
# ---------------------------------------------------------------------------
Write-Step "检查 Wails CLI ..."
if (-not (Test-Command wails)) {
    Write-Host "未找到 wails 命令。" -ForegroundColor Red
    Write-Host "请先安装：go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0" -ForegroundColor Red
    Write-Host "并确保 %GOPATH%\bin 在 PATH 中。" -ForegroundColor Red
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
        Write-Host "    Wails v2.16 要求 CLI 与库同版本，否则构建可能异常。" -ForegroundColor Yellow
        Write-Host "    请升级 CLI：go install github.com/wailsapp/wails/v2/cmd/wails@v$wailsLibVer" -ForegroundColor Yellow
        $reply = Read-Host "是否仍要以当前 CLI 继续？(y/N)"
        if ($reply -notmatch '^[yY]') { exit 1 }
    }
}

# ---------------------------------------------------------------------------
# 4. 前端依赖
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
# 5. 执行对应模式
# ---------------------------------------------------------------------------
if ($Mode -eq 'dev') {
    Write-Step "启动 wails dev（前端热重载）..."
    Write-Host "提示：修改 Go 导出方法后运行 'wails generate module' 刷新 TS 绑定。" -ForegroundColor DarkGray
    & wails dev
    if ($LASTEXITCODE -ne 0) {
        Write-Host "wails dev 退出码 $LASTEXITCODE" -ForegroundColor Red
        Write-Host "按任意键退出 ..." -ForegroundColor DarkGray
        $null = [Console]::ReadKey($true)
        exit $LASTEXITCODE
    }
}
elseif ($Mode -eq 'build') {
    Write-Step "构建生产版本 ..."
    $buildDir = Join-Path $ProjectRoot 'build\bin'

    # 版本元数据：以 frontend/package.json 为版本源，Commit 取当前 Git 提交，构建时间取 UTC。
    # 与 CI（build.yml）注入方式保持一致，避免本地构建显示 dev/unknown。
    $appVersion = (Get-Content (Join-Path $ProjectRoot 'frontend\package.json') -Raw | ConvertFrom-Json).version
    $commit = (& git -C $ProjectRoot rev-parse --short HEAD 2>$null)
    if (-not $commit) { $commit = 'dev' }
    $buildTime = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
    $pkg = 'github.com/yezihack/baili-work/internal/version'
    $ldflags = "-X $pkg.Version=$appVersion -X $pkg.Commit=$commit -X $pkg.BuildTime=$buildTime"
    Write-Host "版本 $appVersion · 提交 $commit · 构建时间 $buildTime" -ForegroundColor DarkGray

    & wails build -ldflags $ldflags

    if ($LASTEXITCODE -ne 0) {
        Write-Host "wails build 失败（退出码 $LASTEXITCODE）" -ForegroundColor Red
        Write-Host "按任意键退出 ..." -ForegroundColor DarkGray
        $null = [Console]::ReadKey($true)
        exit $LASTEXITCODE
    }

    Write-Host "构建完成！输出目录：$buildDir" -ForegroundColor Green
    New-ChecksumFile $buildDir

    if ($Installer) {
        Write-Step "生成 Inno Setup 安装包 ..."
        if (-not (Test-Command iscc)) {
            Write-Host "未找到 iscc 命令，请先安装 Inno Setup 6 并加入 PATH。" -ForegroundColor Red
            exit 1
        }
        & iscc /DMyAppVersion=$appVersion (Join-Path $ProjectRoot 'build\installer.iss')
        if ($LASTEXITCODE -ne 0) {
            throw "Inno Setup 打包失败（退出码 $LASTEXITCODE）"
        }
        New-ChecksumFile (Join-Path $ProjectRoot 'build\Output')
    }

    # 如果指定了 -Run，运行构建产物
    if ($Run) {
        Write-Step "运行构建产物 ..."
        $exePath = Join-Path $buildDir 'bailiwork.exe'
        if (Test-Path $exePath) {
            & $exePath
        }
        else {
            Write-Host "未找到可执行文件：$exePath" -ForegroundColor Red
            exit 1
        }
    }
}
