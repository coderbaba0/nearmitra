@echo off
setlocal
cd /d "%~dp0..\.."
set GOOS=windows
set GOARCH=amd64
set "GO_EXE=%NEARMITRA_GO%"
if not defined GO_EXE set "GO_EXE=%CD%\build\p7-tools\go1.26.12\go\bin\go.exe"
if not exist "%GO_EXE%" (
  echo Set NEARMITRA_GO to the approved Go 1.26.12 executable.
  exit /b 1
)
set "OUTPUT=%CD%\nearmitra-windows-app\build\current"
if not exist "%OUTPUT%" mkdir "%OUTPUT%"
"%GO_EXE%" build -trimpath -ldflags="-H windowsgui -s -w" -o "%OUTPUT%\NearMitra.exe" ./apps/windows
exit /b %errorlevel%
