@echo off
echo Starting Gin-Vue-Admin...

echo.
echo [1/2] Starting Gin Server (Port: 8880)...
start "Gin Server" cmd /k "cd admin\server && go run main.go"

echo.
echo [2/2] Starting Vue Web Frontend (Port: 8080)...
echo Please run 'npm run dev' in admin\web directory manually
echo.

echo Gin-Vue-Admin is starting...
echo.
echo Gin Server: http://localhost:8880
echo Vue Web: http://localhost:8080 (need to start manually)
echo.
pause
