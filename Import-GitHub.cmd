@echo off
setlocal
cd /d "%~dp0"
where git >nul 2>&1 || (echo Install Git for Windows first. & pause & exit /b 1)
where py >nul 2>&1 || (echo Install Python 3 for Windows first. & pause & exit /b 1)
py -3 import_github.py
if errorlevel 1 (pause & exit /b 1)
choice /M "Commit and push to private tetsu-labs/file-bridge"
if errorlevel 2 exit /b 0
py -3 import_github.py --push
pause
