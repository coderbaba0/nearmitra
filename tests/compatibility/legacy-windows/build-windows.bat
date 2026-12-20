@echo off
rem Compatibility entry; the canonical source lives in apps/windows.
call "%~dp0..\..\..\scripts\windows\build-windows.bat" %*
exit /b %errorlevel%
