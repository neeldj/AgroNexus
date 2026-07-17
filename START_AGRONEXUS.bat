@echo off
setlocal enabledelayedexpansion

title AgroNexus Launcher

set "REPO_ROOT=%~dp0"
if "%REPO_ROOT:~-1%"=="\" set "REPO_ROOT=%REPO_ROOT:~0,-1%"
cd /d "%REPO_ROOT%" || (echo ERROR: Cannot change to repository root & exit /b 1)

echo ============================================
echo       AgroNexus Platform Launcher
echo ============================================
echo.

where go >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo ERROR: Go is not installed or not on PATH.
    echo Install Go from https://go.dev/dl/
    exit /b 1
)
echo [OK] Go found

where npm >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo ERROR: npm is not installed or not on PATH.
    echo Install Node.js from https://nodejs.org/
    exit /b 1
)
echo [OK] npm found

set "LAUNCHER_DIR=backend\launcher"
set "LAUNCHER_BIN=%LAUNCHER_DIR%\bin\agronexus-launcher.exe"

if not exist "%LAUNCHER_BIN%" (
    echo Building launcher from source...
    if not exist "%LAUNCHER_DIR%\bin" mkdir "%LAUNCHER_DIR%\bin"
    pushd "%LAUNCHER_DIR%" || (echo ERROR: Cannot enter launcher directory & exit /b 1)
    go build -o "bin\agronexus-launcher.exe" ./cmd/
    if %ERRORLEVEL% neq 0 (
        popd
        echo ERROR: Launcher build failed.
        exit /b 1
    )
    popd
    echo [OK] Launcher built
)

echo Starting services...
echo.
"%REPO_ROOT%\%LAUNCHER_BIN%" %*
set "LAUNCHER_EXIT=%ERRORLEVEL%"

echo.
echo Launcher exited with code %LAUNCHER_EXIT%
exit /b %LAUNCHER_EXIT%
