<#
.SYNOPSIS
    workbench 开发/构建启动脚本
.DESCRIPTION
    检查依赖（Go / Wails CLI / 前端依赖 / C 工具链）后根据模式启动：
      - dev:   启动 `wails dev`，带前端热重载
      - build: 构建生产版本 `wails build`
      - run:   构建后运行（仅在 build 模式下可用）
    
    针对本项目已知的几个坑做了处理：
      1. Wails v2.13+ 要求 CLI 版本与 go.mod 中的 wails 库版本一致；
      2. Windows 上用 npm.cmd（而非 npm）调用，规避 PowerShell 执行策略 / 沙箱拦截；
      3. DuckDB 绑定是 CGO 依赖——优先用项目根目录的 duckdb.dll/.lib 走动态库，
         其次检测 gcc（≤15 走静态库），再不行退化为 stub 构建（榜单只能走 JSON 快照模式）；
      4. 动态库模式下，dev / build / NSIS 三种产物都把 duckdb.dll 部署到 exe 同目录，
         避免双击 exe 时因 PATH 里没有 DLL 目录而报 0xc0000135。
    
    用法：
      .\dev.cmd            （双击，默认 dev 模式）
      .\dev.cmd dev        （开发模式）
      .\dev.cmd build      （构建模式）
      .\dev.cmd build run  （构建后运行）
      .\dev.cmd build nsis（构建并生成 NSIS 安装包）
      或 PowerShell 中：
      .\dev.ps1 dev
      .\dev.ps1 build
      .\dev.ps1 build -Run
      .\dev.ps1 build -Nsis
.PARAMETER Mode
    运行模式：dev（开发）或 build（构建），默认 dev
.PARAMETER Run
    构建后是否运行（仅 build 模式有效）
.PARAMETER Nsis
    是否额外生成 NSIS 安装包（仅 build 模式有效，需安装 makensis）
#>

param(
    [Parameter(Position = 0)]
    [ValidateSet('dev', 'build')]
    [string]$Mode = 'dev',
    
    [Parameter()]
    [switch]$Run,

    [Parameter()]
    [switch]$Nsis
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

function Write-Step($msg) {
    Write-Host "`n==> $msg" -ForegroundColor Cyan
}

function Test-Command($name) {
    return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

# ---------------------------------------------------------------------------
# 1. 加载配置文件
# ---------------------------------------------------------------------------
Write-Step "加载配置文件 ..."
$configPath = Join-Path $ProjectRoot 'configs\config.yaml'
if (-not (Test-Path $configPath)) {
    Write-Host "未找到配置文件：$configPath" -ForegroundColor Red
    Write-Host "请确保 configs/config.yaml 文件存在。" -ForegroundColor Red
    exit 1
}
Write-Host "配置文件：$configPath" -ForegroundColor Green

# 确保 data 目录存在
$dataDir = Join-Path $ProjectRoot 'data'
if (-not (Test-Path $dataDir)) {
    New-Item -ItemType Directory -Path $dataDir -Force | Out-Null
    Write-Host "已创建 data 目录：$dataDir" -ForegroundColor Green
}

# ---------------------------------------------------------------------------
# 2. Go 工具链
# ---------------------------------------------------------------------------
Write-Step "检查 Go 工具链 ..."
if (-not (Test-Command go)) {
    Write-Host "未找到 go 命令，请先安装 Go 1.25+ 并加入 PATH。" -ForegroundColor Red
    exit 1
}
Write-Host "go 就绪：$(go version 2>&1 | Select-Object -First 1)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# 3. Wails CLI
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
# 5. C 工具链（DuckDB 需要 CGO）
# ---------------------------------------------------------------------------
# DuckDB 的 Go 绑定是 CGO 依赖（见 internal/duckdb/duckdb_cgo.go），
# 没有 C 编译器时 `wails dev` 会退化为 stub 构建——榜单更新只能走 JSON 快照模式，
# 历史天数与名次对比不完整。故此处检测工具链：有则带 -tags duckdb 启动。
#
# 查找顺序：PATH → 常见的本地 MinGW 安装位置。
# 逐个探测是为了不污染系统 PATH：把工具链装到下列任一目录即可被自动识别。
$gccCandidates = @(
    'D:\tools\mingw64\bin',                    # 便携版（解压后改名 mingw64）
    'D:\msys64\ucrt64\bin',                   # MSYS2 UCRT64 环境（推荐，ucrt 运行时与系统一致）
    'D:\msys64\mingw64\bin',                  # MSYS2 MINGW64 环境
    'C:\msys64\ucrt64\bin',
    'C:\msys64\mingw64\bin',
    'C:\ProgramData\mingw64\mingw64\bin',     # WinLibs 官方安装器默认位置
    'C:\mingw64\bin'
)
$gcc = Get-Command gcc -ErrorAction SilentlyContinue
if (-not $gcc) {
    foreach ($cand in $gccCandidates) {
        if (Test-Path (Join-Path $cand 'gcc.exe')) {
            $env:PATH = "$cand;$env:PATH"
            $gcc = Get-Command gcc -ErrorAction SilentlyContinue
            if ($gcc) { break }
        }
    }
}
$useDuckDB = $false
$duckdbTags = ''
$duckdbDllDir = ''

# DuckDB 的两种链接方式：
#
#   静态库（默认）  -tags duckdb
#       产物是单个 exe，无运行时依赖。但官方预编译的 Windows 静态库
#       （go.duckdb.org/libduckdb/windows-amd64）需要旧版 gcc 的 libstdc++
#       （用到 __emutls_v 符号，GCC 16 已移除），故要求 gcc ≤ 15。
#
#   动态库          -tags "duckdb duckdb_use_lib"
#       链接 DuckDB 官方 DLL（MSVC 编译），任何 gcc 都能链接；
#       代价是运行时需要 duckdb.dll 在 exe 同目录或 PATH 里。
#
# 检测顺序：项目根目录（随项目自带，优先）→ 本机外部目录 → 再看 gcc 版本（≤15 用静态库）。
# 根目录需同时放 duckdb.dll（运行时）与 duckdb.lib（链接期），两者不入库，见 .gitignore。
$duckdbCandidates = @(
    $ProjectRoot,
    'D:\tools\duckdb-dll',
    'D:\duckdb',
    "$env:LOCALAPPDATA\duckdb"
)
foreach ($cand in $duckdbCandidates) {
    if ($cand -and (Test-Path (Join-Path $cand 'duckdb.dll'))) {
        $duckdbDllDir = $cand
        break
    }
}

if ($duckdbDllDir) {
    # 动态库模式：任何 gcc 都能链接 MSVC 编译的 DLL。
    $useDuckDB = $true
    $duckdbTags = 'duckdb duckdb_use_lib'
    $env:CGO_LDFLAGS = "-L$($duckdbDllDir -replace '\\','/') -lduckdb"
    # 运行时能找到 DLL（go test 的 exe 在临时目录，必须靠 PATH）
    $env:PATH = "$duckdbDllDir;$env:PATH"
    Write-Host "检测到 DuckDB 动态库：$duckdbDllDir" -ForegroundColor Green
}
elseif ($gcc) {
    $gccVer = (& gcc -dumpversion 2>$null)
    $gccMajor = 0
    try { $gccMajor = [int](($gccVer -split '\.')[0]) } catch { $gccMajor = 0 }
    if ($gccMajor -ge 1 -and $gccMajor -le 15) {
        $useDuckDB = $true
        $duckdbTags = 'duckdb'
        Write-Host "检测到 C 工具链：$($gcc.Source)（gcc $gccVer）" -ForegroundColor Green
    }
    else {
        Write-Host "检测到 C 工具链：$($gcc.Source)（gcc $gccVer）" -ForegroundColor Yellow
        Write-Host "  → gcc 16 移除了 DuckDB 官方静态库所需的 __emutls_v 符号，无法链接静态库。" -ForegroundColor Yellow
        Write-Host "  → 改用动态库模式即可（见 docs/c-toolchain.md）。" -ForegroundColor Yellow
    }
}

if (-not $useDuckDB) {
    Write-Host "未检测到可用的 DuckDB 链接方式。" -ForegroundColor Yellow
    Write-Host "  → 本次以 stub 构建启动，榜单更新会退化为 JSON 快照模式（历史天数/名次对比不完整）。" -ForegroundColor Yellow
    Write-Host "  → 两种解法（任选其一）：" -ForegroundColor Yellow
    Write-Host "       A) 动态库（推荐，任何 gcc 均可）：" -ForegroundColor Yellow
    Write-Host "          下载 https://install.duckdb.org/v2.0.0/duckdb-shared-libs-windows-amd64.tar.gz" -ForegroundColor Yellow
    Write-Host "          解压后把 duckdb.dll + duckdb.lib 放到项目根目录（或 D:\tools\duckdb-dll）" -ForegroundColor Yellow
    Write-Host "       B) 静态库（需 gcc ≤ 15）：" -ForegroundColor Yellow
    Write-Host "          MSYS2：pacman -S mingw-w64-ucrt-x86_64-gcc（注意版本需 ≤ 15）" -ForegroundColor Yellow
    Write-Host "          或便携版 MinGW-w64：放到 D:\tools\mingw64" -ForegroundColor Yellow
    Write-Host "  → 详细说明见 docs/c-toolchain.md" -ForegroundColor Yellow
}

# ---------------------------------------------------------------------------
# 5b. 部署 DuckDB 运行时 DLL 到 exe 同目录
# ---------------------------------------------------------------------------
# Windows 加载 CGO 动态库时只搜索「exe 所在目录 → 系统目录 → PATH」。
# 上面把 $duckdbDllDir 加进 $env:PATH 只对「由本脚本启动」的进程有效；
# 用户双击 build/bin/*.exe 时 PATH 里没有该目录，会弹 0xc0000135（截图中的报错）。
# 因此无论 DLL 来自项目根目录还是外部兜底目录、无论 dev 还是 build，
# 都必须把 duckdb.dll 落到 exe 同目录（build/bin）。
function Install-DuckDBRuntimeDll {
    if (-not $duckdbDllDir) { return }   # 静态库 / stub 模式没有外部 DLL

    $dllSource = Join-Path $duckdbDllDir 'duckdb.dll'
    if (-not (Test-Path $dllSource)) {
        throw "DuckDB 动态库不存在：$dllSource"
    }

    $targetDir = Join-Path $ProjectRoot 'build\bin'
    if (-not (Test-Path $targetDir)) {
        New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
    }
    $dllTarget = Join-Path $targetDir 'duckdb.dll'

    $src = Get-Item $dllSource
    $dst = Get-Item $dllTarget -ErrorAction SilentlyContinue
    if ($dst -and $dst.Length -eq $src.Length -and $dst.LastWriteTimeUtc -eq $src.LastWriteTimeUtc) {
        Write-Host "duckdb.dll 已就位：$dllTarget" -ForegroundColor DarkGray
        return
    }

    try {
        Copy-Item $dllSource $dllTarget -Force -ErrorAction Stop
    }
    catch {
        # 已有副本且正被运行中的 exe 占用时，允许沿用旧副本，不打断启动
        if (Test-Path $dllTarget) {
            Write-Host "  [!] duckdb.dll 被占用，沿用已有副本：$($_.Exception.Message)" -ForegroundColor Yellow
            return
        }
        throw "复制 duckdb.dll 到 $targetDir 失败：$($_.Exception.Message)"
    }
    Write-Host "已部署 duckdb.dll 到 exe 同目录：$dllTarget" -ForegroundColor Green
}

# ---------------------------------------------------------------------------
# 6. 执行对应模式
# ---------------------------------------------------------------------------
if ($Mode -eq 'dev') {
    Write-Step "启动 wails dev（前端热重载）..."
    Write-Host "提示：修改 Go 导出方法后运行 'wails generate module' 刷新 TS 绑定。" -ForegroundColor DarkGray
    # wails dev 生成的 workbench-dev.exe 同样落在 build/bin，双击时不继承脚本的 PATH
    if ($useDuckDB -and $duckdbTags -match 'duckdb_use_lib') {
        Install-DuckDBRuntimeDll
    }
    if ($useDuckDB) {
        $env:CGO_ENABLED = '1'
        Write-Host "构建模式：含 DuckDB（-tags $duckdbTags）" -ForegroundColor DarkGray
        & wails dev -tags $duckdbTags
    }
    else {
        & wails dev
    }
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
    # NSIS 在 wails build 内部编译安装包，编译期就要能读到 DLL，故构建前先部署一次
    if ($useDuckDB -and $duckdbTags -match 'duckdb_use_lib') {
        Install-DuckDBRuntimeDll
    }
    if ($useDuckDB) {
        $env:CGO_ENABLED = '1'
        Write-Host "构建模式：含 DuckDB（-tags $duckdbTags）" -ForegroundColor DarkGray
        if ($Nsis) {
            & wails build -nsis -tags $duckdbTags
        }
        else {
            & wails build -tags $duckdbTags
        }
    }
    else {
        Write-Host "构建模式：stub（不含 DuckDB）" -ForegroundColor Yellow
        if ($Nsis) {
            & wails build -nsis
        }
        else {
            & wails build
        }
    }
    
    if ($LASTEXITCODE -ne 0) {
        Write-Host "wails build 失败（退出码 $LASTEXITCODE）" -ForegroundColor Red
        Write-Host "按任意键退出 ..." -ForegroundColor DarkGray
        $null = [Console]::ReadKey($true)
        exit $LASTEXITCODE
    }
    
    Write-Host "构建完成！输出目录：$buildDir" -ForegroundColor Green

    # 构建后再部署一次（幂等）：防止 wails 清理过 build/bin，
    # 也修掉历史 bug——DLL 在项目根目录时被误判为「不用复制」。
    if ($useDuckDB -and $duckdbTags -match 'duckdb_use_lib') {
        Install-DuckDBRuntimeDll
    }
    
    # 如果指定了 -Run，运行构建产物
    if ($Run) {
        Write-Step "运行构建产物 ..."
        $exePath = Join-Path $buildDir 'workbench.exe'
        if (Test-Path $exePath) {
            & $exePath
        }
        else {
            Write-Host "未找到可执行文件：$exePath" -ForegroundColor Red
            exit 1
        }
    }
}

