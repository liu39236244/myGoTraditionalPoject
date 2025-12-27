@echo off
echo Testing Go-Zero Services...

echo.
echo [1/3] Testing API Gateway (Port: 8888)...
curl -s http://localhost:8888/health
echo.

echo.
echo [2/3] Testing Data Parser Service (Port: 8001)...
curl -s -X POST http://localhost:8001/parse -H "Content-Type: application/json" -d "{\"dataType\":\"json\",\"data\":\"{\\\"test\\\":\\\"value\\\"}\"}"
echo.

echo.
echo [3/3] Testing Data Receiver Service (Port: 8002)...
curl -s -X POST http://localhost:8002/receive -H "Content-Type: application/json" -d "{\"source\":\"test\",\"data\":\"sample data\"}"
echo.

echo.
echo All tests completed!
pause
