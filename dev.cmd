@echo off
REM workbench 开发启动脚本（双击入口）
REM 优先用 pwsh（PowerShell 7，原生 UTF-8）；找不到再回退 powershell
REM （dev.ps1 已带 UTF-8 BOM，即使回退到 Windows PowerShell 5.1 也能正确读取中文）
set "PS_BIN="
where pwsh >nul 2>nul && set "PS_BIN=pwsh"
if not defined PS_BIN set "PS_BIN=powershell"
"%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1"
