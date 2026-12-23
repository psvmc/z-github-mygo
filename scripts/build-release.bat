@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0.."

if "%~1"=="" (
    echo Building default platforms: windows/amd64,darwin/universal,linux/amd64
    call go tool mygo build -platform "windows/amd64,darwin/universal,linux/amd64"
) else (
    echo Building with custom arguments: %*
    call go tool mygo build %*
)
if errorlevel 1 (
    echo Build failed. See the errors above.
    exit /b 1
)
echo Build succeeded. Output is in the dist directory.
exit /b 0
