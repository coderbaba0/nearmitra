@echo off
rem Compatibility entry; manual signing/release still requires maintainer approval.
call "%~dp0..\..\..\scripts\windows\build-installer.bat" %*
exit /b %errorlevel%
