@echo off
setlocal
cd /d "%~dp0"
py -3.13 -B scripts\developer_check.py
exit /b %ERRORLEVEL%
