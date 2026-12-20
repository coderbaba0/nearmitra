@echo off
rem Existing manual signing entry, forwarded without changing arguments.
call "%~dp0..\..\..\scripts\windows\sign-release.bat" %*
exit /b %errorlevel%
