@echo off
REM Baili-work dev/build launcher (double-click entry point).
REM IMPORTANT: keep this file pure ASCII with CRLF line endings.
REM cmd.exe parses .cmd files with the system ANSI code page (GBK on zh-CN
REM Windows). UTF-8 Chinese bytes here get paired with the ASCII characters
REM that follow them, which tears REM lines apart into bogus commands such as
REM 's1', 'ild' or '.cmd'. Chinese notes live in dev.ps1 (UTF-8 with BOM).
REM
REM Usage:
REM   dev.cmd                 dev mode (default)
REM   dev.cmd dev             dev mode
REM   dev.cmd build           build mode
REM   dev.cmd build run         build, then run
REM   dev.cmd build installer   build + Inno Setup installer (needs iscc)
REM
REM Prefers pwsh (PowerShell 7, native UTF-8); falls back to powershell 5.1.

setlocal
cd /d "%~dp0"

set "PS_BIN="
where pwsh >nul 2>nul && set "PS_BIN=pwsh"
if not defined PS_BIN set "PS_BIN=powershell"

set "MODE=%~1"
set "EXTRA_ARG=%~2"
if "%MODE%"=="" set "MODE=dev"

if /i "%EXTRA_ARG%"=="run" (
    "%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1" -Mode %MODE% -Run
    goto :result
)
if /i "%EXTRA_ARG%"=="installer" (
    "%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1" -Mode %MODE% -Installer
    goto :result
)
"%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0dev.ps1" -Mode %MODE%

:result
set "EXIT_CODE=%ERRORLEVEL%"
if %EXIT_CODE% neq 0 (
    echo.
    echo [ERROR] dev.cmd failed: %EXIT_CODE%
    echo Press any key to exit ...
    pause >nul
    exit /b %EXIT_CODE%
)
endlocal
