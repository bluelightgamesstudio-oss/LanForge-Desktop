@echo off
setlocal
cd /d "%~dp0"

where go >nul 2>nul
if errorlevel 1 (
    echo Go was not found in PATH. Install Go from https://go.dev/dl/
    pause
    exit /b 1
)

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

echo Building LanForge.exe...
go build -trimpath -ldflags="-s -w" -o LanForge.exe .
if errorlevel 1 (
    echo.
    echo Build failed.
    pause
    exit /b 1
)

echo.
echo Build complete: %CD%\LanForge.exe
pause
