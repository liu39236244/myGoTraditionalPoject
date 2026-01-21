@echo off
echo Starting Gin-Vue-Admin...

echo.
echo [1/2] Starting Gin Server (Port: 8880)...
start "Gin Server" cmd /k "cd admin\server && go run main.go"

echo.
echo [2/2] Starting Vue Web Frontend (Port: 8080)...
start "Vue Web" cmd /k "cd admin\web && npm run dev"
echo.

echo Gin-Vue-Admin is starting...
echo.
echo Gin Server: http://localhost:8880
echo Vue Web: http://localhost:8080
echo.
pause
