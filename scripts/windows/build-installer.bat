@echo off
setlocal
rem Manual release/build entry preserved; do not invoke from untrusted CI.
cd /d "%~dp0..\.."
set GOOS=windows
set GOARCH=amd64
set "GO_EXE=%NEARMITRA_GO%"
if not defined GO_EXE set "GO_EXE=%CD%\build\p7-tools\go1.26.12\go\bin\go.exe"
if not exist "%GO_EXE%" (
  echo Set NEARMITRA_GO to the approved Go 1.26.12 executable.
  exit /b 1
)
set "RELEASE_DIR=%CD%\build\windows-release"
if not exist "%RELEASE_DIR%" mkdir "%RELEASE_DIR%"
echo Building NearMitra Desktop...
"%GO_EXE%" build -trimpath -ldflags="-H windowsgui -s -w" -o "%RELEASE_DIR%\NearMitra.exe" ./apps/windows
if errorlevel 1 exit /b 1
call "%~dp0sign-release.bat" "%RELEASE_DIR%\NearMitra.exe"
if errorlevel 1 exit /b 1
copy /Y "%RELEASE_DIR%\NearMitra.exe" apps\windows\installer\NearMitra.exe >nul
if errorlevel 1 exit /b 1
echo Building NearMitra Setup 2.1.23...
"%GO_EXE%" build -trimpath -ldflags="-H windowsgui -s -w" -o "%RELEASE_DIR%\NearMitra_Setup_2.1.23_x64.exe" ./apps/windows/installer
if errorlevel 1 exit /b 1
call "%~dp0sign-release.bat" "%RELEASE_DIR%\NearMitra_Setup_2.1.23_x64.exe"
if errorlevel 1 exit /b 1
echo Setup ready: %RELEASE_DIR%\NearMitra_Setup_2.1.23_x64.exe
endlocal
