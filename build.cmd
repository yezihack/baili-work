@echo off
REM baili-work one-click build entry (double-click).
REM Delegates to dev.cmd / dev.ps1 (pure-Go build, no CGO dependency).
REM
REM Usage:
REM   build.cmd             build only
REM   build.cmd run         build, then run bailiwork.exe
REM   build.cmd installer   build and produce Inno Setup installer (needs iscc)

setlocal

set "EXTRA_ARG=%~1"

echo.
echo ========================================
echo   baili-work build
echo ========================================
echo.

if /i "%EXTRA_ARG%"=="run" (
    call "%~dp0dev.cmd" build run
    goto :result
)
if /i "%EXTRA_ARG%"=="installer" (
    call "%~dp0dev.cmd" build installer
    goto :result
)
call "%~dp0dev.cmd" build

:result
set "EXIT_CODE=%ERRORLEVEL%"

if %EXIT_CODE% neq 0 (
    echo.
    echo [ERROR] build failed: %EXIT_CODE%
    echo Press any key to exit ...
    pause >nul
    exit /b %EXIT_CODE%
)

echo.
echo [OK] build finished.
echo.
if /i not "%EXTRA_ARG%"=="run" (
    echo Press any key to exit ...
    pause >nul
)

endlocal
