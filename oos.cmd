@echo off
chcp 65001 >nul
where.exe oos.exe >nul 2>&1
if errorlevel 1 goto legacy
oos.exe %*
exit /b
:legacy
wsl.exe -e /root/.local/bin/oos %*
