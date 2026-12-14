@echo off
setlocal
cd /d "%~dp0frontend" || exit /b 1
if not exist node_modules (call bun install || exit /b 1)
call bun run build || exit /b 1
cd /d "%~dp0"
go build -trimpath -ldflags "-H windowsgui -s -w" -o latte.exe ./cmd/latte || exit /b 1
go build -trimpath -ldflags "-H windowsgui -s -w" -o latte-ai-studio.exe ./cmd/studio || exit /b 1
if /i "%~1"=="tools" (go build -o latte-tools.exe ./cmd/tools || exit /b 1)
echo built latte.exe
