@echo off
echo Starting Go-Zero Microservices...

echo.
echo [1/3] Starting API Gateway (Port 8888)...
start "API Gateway" cmd /k "cd services\api-gateway && go run api-gateway.go -f etc/api-gateway.yaml"

timeout /t 3 /nobreak

echo.
echo [2/3] Starting Data Parser Service (Port 8001)...
start "Data Parser" cmd /k "cd services\data-parser && go run data-parser.go -f etc/data-parser.yaml"

timeout /t 3 /nobreak

echo.
echo [3/3] Starting Data Receiver Service (Port 8002)...
start "Data Receiver" cmd /k "cd services\data-receiver && go run data-receiver.go -f etc/data-receiver.yaml"

echo.
echo All services are starting...
echo.
echo API Gateway: http://localhost:8888
echo Data Parser: http://localhost:8001
echo Data Receiver: http://localhost:8002
echo.
echo Press any key to exit...
pause
