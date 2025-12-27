@echo off
echo ========================================
echo Starting Gin-Vue-Admin Backend Server
echo ========================================
echo.

cd /d "%~dp0admin\server"

echo [Step 1] Installing dependencies...
go mod tidy
if %errorlevel% neq 0 (
    echo Failed to install dependencies!
    pause
    exit /b 1
)

echo.
echo [Step 2] Starting server on port 8888...
echo Server will be available at: http://localhost:8888
echo.
echo Press Ctrl+C to stop the server
echo.

go run main.go

pause
