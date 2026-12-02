@echo off
cd /d "%~dp0"
go build -ldflags "-H=windowsgui -s -w" -o FlappyScreen.exe .
if errorlevel 1 (
    echo Echec de la compilation.
    pause
    exit /b 1
)
echo FlappyScreen.exe compile.
