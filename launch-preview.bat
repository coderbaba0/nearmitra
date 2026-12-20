@echo off
setlocal
cd /d "%~dp0"
set "PREVIEW_GO=%~dp0build\p7-tools\go1.26.12\go\bin\go.exe"
set "PREVIEW_DIR=%~dp0build\windows\preview"
if not exist "%PREVIEW_GO%" (
  echo The approved Go 1.26.12 compiler is missing: %PREVIEW_GO%
  echo No compiler will be downloaded or installed automatically.
  pause
  exit /b 1
)
if not exist "%PREVIEW_DIR%" mkdir "%PREVIEW_DIR%"
set "GOENV=off"
set "GOROOT=%~dp0build\p7-tools\go1.26.12\go"
set "GOTOOLCHAIN=local"
set "GOWORK=off"
set "GOPROXY=off"
set "GOSUMDB=off"
set "GOTELEMETRY=off"
set "CGO_ENABLED=0"
set "GOEXPERIMENT="
set "GODEBUG="
set "GOMAXPROCS=4"
set "GOFLAGS=-mod=readonly"
rem Reuse the normal per-user cache; do not grow another cache on the project drive.
if defined LOCALAPPDATA set "GOCACHE=%LOCALAPPDATA%\go-build"
echo Building the current Windows P8 UI with the existing approved Go compiler...
if /i "%~1"=="--layout-only" goto layoutpreview
if exist "%PREVIEW_DIR%\NearMitra-Desktop-Preview.exe" (
  rem Port presence only selects the attach attempt. The executable still
  rem verifies the existing same-user bootstrap owner before opening a window.
  netstat -ano -p tcp | findstr /R /C:"127.0.0.1:43880 .*LISTENING" >nul
  if not errorlevel 1 (
    echo An existing runtime is running; attaching without rebuilding.
    echo To apply source changes, first use NearMitra tray - Exit and launch again.
    goto attachpreview
  )
)
"%PREVIEW_GO%" build -trimpath -o "%PREVIEW_DIR%\NearMitra-Desktop-Preview.exe" ./apps/windows
if errorlevel 1 (
  echo P8 preview build failed. Existing production binaries were not changed.
  pause
  exit /b 1
)
:attachpreview
echo.
echo Opening http://127.0.0.1:43880/p8.html with the existing desktop runtime.
echo Keep this console open. Press Ctrl+C here to stop this preview.
echo Normal configured startup services and schedules apply, as approved.
echo The default production entry and existing binaries are not replaced.
"%PREVIEW_DIR%\NearMitra-Desktop-Preview.exe" --p8-home
set "PREVIEW_RESULT=%ERRORLEVEL%"
if not "%PREVIEW_RESULT%"=="0" pause
exit /b %PREVIEW_RESULT%
:layoutpreview
"%PREVIEW_GO%" build -trimpath -o "%PREVIEW_DIR%\NearMitra-Home-Preview.exe" ./apps/windows/cmd/nearmitra-preview
if errorlevel 1 (
  echo Layout preview build failed. Close its previous console before rebuilding.
  pause
  exit /b 1
)
echo Opening the layout-only host at http://127.0.0.1:43881/p8.html
"%PREVIEW_DIR%\NearMitra-Home-Preview.exe"
set "PREVIEW_RESULT=%ERRORLEVEL%"
if not "%PREVIEW_RESULT%"=="0" pause
exit /b %PREVIEW_RESULT%
