@echo off
REM bailiwork one-click release packaging (double-click).
REM Produces: NSIS installer + portable zip + double-clickable single exe in dist\.
REM IMPORTANT: keep this file pure ASCII with CRLF line endings.
REM
REM Usage:
REM   package.cmd           version from latest git tag
REM   package.cmd 0.2.0     explicit version

setlocal
cd /d "%~dp0"

set "PS_BIN="
where pwsh >nul 2>nul && set "PS_BIN=pwsh"
if not defined PS_BIN set "PS_BIN=powershell"

set "VERSION_ARG=%~1"

echo.
echo ========================================
echo   baili-work release packaging
echo ========================================
echo.

if "%VERSION_ARG%"=="" (
    "%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0package.ps1"
) else (
    "%PS_BIN%" -ExecutionPolicy Bypass -NoProfile -File "%~dp0package.ps1" "%VERSION_ARG%"
)

set "EXIT_CODE=%ERRORLEVEL%"
if %EXIT_CODE% neq 0 (
    echo.
    echo [ERROR] packaging failed: %EXIT_CODE%
    echo Press any key to exit ...
    pause >nul
    exit /b %EXIT_CODE%
)

echo.
echo [OK] packaging finished. See dist\ folder.
echo Press any key to exit ...
pause >nul
endlocal
