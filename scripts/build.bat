@echo off
setlocal enabledelayedexpansion

:: Scripts live in scripts/; always operate from the repository root.
cd /d "%~dp0.."

set FLAVOR=%1
if "%FLAVOR%"=="" (
    set CURRENT_BRANCH=dev
    for /f %%b in ('git branch --show-current 2^>nul') do set CURRENT_BRANCH=%%b
    echo !CURRENT_BRANCH! | findstr /i "no-modem" >nul
    if !errorlevel! equ 0 (
        set FLAVOR=nomodem
    ) else (
        set FLAVOR=full
    )
)

echo ========================================================
echo  BFR-WEBUI-GO Builder [Target Flavor: %FLAVOR%]
echo ========================================================

echo 1. Compiling frontend (Svelte 5 + Vite)...
cd frontend
where bun >nul 2>nul
if %errorlevel% equ 0 (
    call bun run build
) else (
    call npm run build
)
if %errorlevel% neq 0 (
    echo [ERROR] Frontend build failed.
    cd ..
    exit /b %errorlevel%
)
cd ..

echo 2. Building Go binary for Android ARM64...
set GOOS=android
set GOARCH=arm64
set CGO_ENABLED=1
set ANDROID_API=21
if not defined ANDROID_NDK_VERSION set ANDROID_NDK_VERSION=27.0.12077973
if not defined ANDROID_NDK_ROOT if defined ANDROID_NDK_HOME set ANDROID_NDK_ROOT=%ANDROID_NDK_HOME%
if not defined ANDROID_NDK_ROOT if defined ANDROID_SDK_ROOT set ANDROID_NDK_ROOT=%ANDROID_SDK_ROOT%\ndk\%ANDROID_NDK_VERSION%
if not defined ANDROID_NDK_ROOT if defined ANDROID_HOME set ANDROID_NDK_ROOT=%ANDROID_HOME%\ndk\%ANDROID_NDK_VERSION%
if not defined ANDROID_NDK_ROOT (
    echo [ERROR] Android NDK not found. Set ANDROID_NDK_HOME or ANDROID_SDK_ROOT.
    exit /b 1
)
set CC=%ANDROID_NDK_ROOT%\toolchains\llvm\prebuilt\windows-x86_64\bin\aarch64-linux-android%ANDROID_API%-clang.cmd
if not exist "%CC%" (
    echo [ERROR] Android NDK compiler not found: %CC%
    exit /b 1
)

set BUILD_TAGS=
if /i "%FLAVOR%"=="nomodem" (
    echo [INFO] Applying build tag: nomodem (zero vendor modem code)
    set BUILD_TAGS=-tags nomodem
) else (
    echo [INFO] Full private build (all vendor baseband tools included)
)

go build %BUILD_TAGS% -ldflags "-s -w" -o bfr-webui-android-arm64 .
if %errorlevel% neq 0 (
    echo [ERROR] Go build failed.
    exit /b %errorlevel%
)

echo [SUCCESS] Build successful: bfr-webui-android-arm64 (%FLAVOR%)
endlocal
