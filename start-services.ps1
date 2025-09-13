# Скрипт для запуска всех сервисов Kupibitlet

Write-Host "Запуск сервисов Kupibitlet..." -ForegroundColor Green

# Запуск User Service
Write-Host "Запуск User Service на порту 8085..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\user-service; go run ."
Start-Sleep -Seconds 2

# Запуск Flight Search Service
Write-Host "Запуск Flight Search Service на порту 8081..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\flight-search-service; go run ."
Start-Sleep -Seconds 2

# Запуск Booking Service
Write-Host "Запуск Booking Service на порту 8082..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\booking-service; go run ."
Start-Sleep -Seconds 2

# Запуск Payment Service
Write-Host "Запуск Payment Service на порту 8083..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\payment-service; go run ."
Start-Sleep -Seconds 2

# Запуск Notification Service
Write-Host "Запуск Notification Service на порту 8084..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\notification-service; go run ."

Write-Host "Все сервисы запущены!" -ForegroundColor Green
Write-Host "User Service: http://localhost:8085" -ForegroundColor Cyan
Write-Host "Flight Search Service: http://localhost:8081" -ForegroundColor Cyan
Write-Host "Booking Service: http://localhost:8082" -ForegroundColor Cyan
Write-Host "Payment Service: http://localhost:8083" -ForegroundColor Cyan
Write-Host "Notification Service: http://localhost:8084" -ForegroundColor Cyan
