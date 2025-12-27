@echo off
echo Installing dependencies for Gin-Vue-Admin...

echo.
echo [1/2] Installing Gin Server dependencies...
cd admin\server
go mod tidy
cd ..\..

echo.
echo [2/2] Installing Vue Web dependencies...
cd admin\web
call npm install
cd ..\..

echo.
echo All dependencies installed successfully!
pause
