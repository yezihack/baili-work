@echo off
REM workbench 开发/构建启动脚本（双击入口）
REM 优先用 pwsh（PowerShell 7，原生 UTF-8）；找不到再回退 powershell
REM （dev.ps1 已带 UTF-8 BOM，即使回退到 Windows PowerShell 5.1 也能正确读取中文）

REM 默认模式为 dev，可以通过参数指定 build
REM 用法：
REM   .\dev.cmd           （开发模式）
REM   .\dev.cmd dev       （开发模式）
REM   .\dev.cmd build     （构建模式）
REM   .\dev.cmd build run （构建后运行）
REM   .\dev.cmd build nsis（构建并生成 NSIS 安装包，需 makensis）

set "PS_BIN="
where pwsh >nul 2>nul && set "PS_BIN=pwsh"
if not defined PS_BIN set "PS_BIN=powershell"

set "MODE=%~1"
set "EXTRA_ARG=%~2"

if "%MODE%"=="" set "MODE=dev"

if /i "%EXTRA_ARG%"=="run" (
    "%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1" -Mode %MODE% -Run
    goto :eof
)
if /i "%EXTRA_ARG%"=="nsis" (
    "%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1" -Mode %MODE% -Nsis
    goto :eof
)
"%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1" -Mode %MODE%
