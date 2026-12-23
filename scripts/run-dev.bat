@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0.."
call go tool mygo dev %*
exit /b %errorlevel%
