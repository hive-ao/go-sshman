@echo off
setlocal

set "APP_NAME=sshman"
set "BUILD_DIR=dist"

rem ── Go 실행 파일 찾기 ──────────────────────────────────────
where go >nul 2>&1
if not errorlevel 1 (
    set "GO=go"
    goto :found_go
)
if exist "C:\Program Files\Go\bin\go.exe" (
    set "GO=C:\Program Files\Go\bin\go.exe"
    goto :found_go
)
if exist "C:\Go\bin\go.exe" (
    set "GO=C:\Go\bin\go.exe"
    goto :found_go
)
echo [ERROR] go.exe 를 찾을 수 없습니다. https://go.dev 에서 Go 를 설치하세요.
exit /b 1

:found_go
"%GO%" version
echo.

rem ── dist 폴더 생성 ─────────────────────────────────────────
if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"

rem ── macOS arm64 (Apple Silicon) ────────────────────────────
echo [1/3] darwin/arm64  (macOS Apple Silicon)
set GOOS=darwin
set GOARCH=arm64
"%GO%" build -ldflags="-s -w" -o "%BUILD_DIR%\%APP_NAME%-darwin-arm64" .\cmd\
if errorlevel 1 goto :error

rem ── macOS amd64 (Intel) ────────────────────────────────────
echo [2/3] darwin/amd64  (macOS Intel)
set GOOS=darwin
set GOARCH=amd64
"%GO%" build -ldflags="-s -w" -o "%BUILD_DIR%\%APP_NAME%-darwin-amd64" .\cmd\
if errorlevel 1 goto :error

rem ── Windows amd64 ─────────────────────────────────────────
echo [3/3] windows/amd64 (Windows 64-bit)
set GOOS=windows
set GOARCH=amd64
"%GO%" build -ldflags="-s -w" -o "%BUILD_DIR%\%APP_NAME%-windows-amd64.exe" .\cmd\
if errorlevel 1 goto :error

echo.
echo ==============================
echo  Build complete
echo ==============================
dir /b "%BUILD_DIR%"
echo.
echo  설치 (Windows):
echo    copy %BUILD_DIR%\%APP_NAME%-windows-amd64.exe C:\Windows\System32\sshman.exe
echo.
echo  설치 (macOS Apple Silicon):
echo    cp %BUILD_DIR%/%APP_NAME%-darwin-arm64 /usr/local/bin/sshman
echo    chmod +x /usr/local/bin/sshman
goto :end

:error
echo.
echo [ERROR] 빌드 실패. 위 오류 메시지를 확인하세요.
exit /b 1

:end
endlocal
