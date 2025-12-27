@echo off
echo Installing dependencies for all services...

echo.
echo [1/3] Installing API Gateway dependencies...
cd services\api-gateway
go mod tidy
cd ..\..

echo.
echo [2/3] Installing Data Parser dependencies...
cd services\data-parser
go mod tidy
cd ..\..

echo.
echo [3/3] Installing Data Receiver dependencies...
cd services\data-receiver
go mod tidy
cd ..\..

echo.
echo All dependencies installed successfully!
pause
