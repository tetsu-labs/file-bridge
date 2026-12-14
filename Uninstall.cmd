@echo off
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Install.ps1" -Uninstall
set "RC=%ERRORLEVEL%"
if not "%RC%"=="0" echo Uninstall failed.
pause
exit /b %RC%
