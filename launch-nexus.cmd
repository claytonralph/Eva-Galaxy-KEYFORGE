@echo off
setlocal
cd /d "%~dp0"
set PYTHONDONTWRITEBYTECODE=1
py -3 -m nexus.app
if errorlevel 1 pause
