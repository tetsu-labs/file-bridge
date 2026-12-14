@echo off
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Install.ps1" %*
set "RC=%ERRORLEVEL%"
if not "%RC%"=="0" echo Installation failed.
pause
exit /b %RC%
