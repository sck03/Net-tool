@echo off
setlocal
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\build-portable.ps1"
set "buildResult=%errorlevel%"
if not "%buildResult%"=="0" echo Build failed. See the error above.
pause
exit /b %buildResult%
