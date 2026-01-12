@echo off
REM Git Tool Installation Script for Windows

setlocal enabledelayedexpansion

echo Git Tool (gt) Installation Script for Windows
echo.

REM Detect architecture
if "%PROCESSOR_ARCHITECTURE%"=="AMD64" (
    set ARCH=amd64
) else if "%PROCESSOR_ARCHITECTURE%"=="x86" (
    set ARCH=386
) else (
    echo Unsupported architecture: %PROCESSOR_ARCHITECTURE%
    exit /b 1
)

set BINARY=gt-windows-!ARCH!.exe
echo Detected architecture: !ARCH!
echo Binary to install: !BINARY!
echo.

REM Check if binary exists
if not exist "build\!BINARY!" (
    echo Binary not found in build directory. Please run: make build-all
    exit /b 1
)

REM Default install location
set INSTALL_DIR=%USERPROFILE%\bin

REM Create install directory if it doesn't exist
if not exist "%INSTALL_DIR%" mkdir "%INSTALL_DIR%"

REM Copy binary
echo Installing to %INSTALL_DIR%\gt.exe
copy /Y "build\!BINARY!" "%INSTALL_DIR%\gt.exe" >nul

if errorlevel 1 (
    echo Installation failed!
    exit /b 1
)

echo Installation successful!
echo.
echo Run 'gt --help' to get started
echo.

REM Check if install directory is in PATH
echo %PATH% | find /i "%INSTALL_DIR%" >nul
if errorlevel 1 (
    echo Warning: %INSTALL_DIR% is not in your PATH
    echo To add it, run this command in PowerShell as Administrator:
    echo [Environment]::SetEnvironmentVariable("Path", $env:Path + ";%INSTALL_DIR%", "User"^)
    echo.
    echo Or add it manually through System Properties ^> Environment Variables
)

pause
