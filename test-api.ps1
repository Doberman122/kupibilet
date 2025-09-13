# Скрипт для тестирования API Kupibitlet

Write-Host "Тестирование API Kupibitlet..." -ForegroundColor Green

# Тест User Service
Write-Host "`n=== Тестирование User Service ===" -ForegroundColor Yellow
Write-Host "Health Check:"
Invoke-RestMethod -Uri "http://localhost:8080/health" -Method GET

Write-Host "`nРегистрация пользователя:"
$userData = @{
    email = "test@example.com"
    password = "password123"
    first_name = "Иван"
    last_name = "Иванов"
    phone = "+7-999-123-45-67"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" -Method POST -Body $userData -ContentType "application/json"
    Write-Host "Успешно зарегистрирован пользователь:" -ForegroundColor Green
    $response | ConvertTo-Json -Depth 3
} catch {
    Write-Host "Ошибка регистрации: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n=== Тестирование Flight Search Service ===" -ForegroundColor Yellow
Write-Host "Health Check:"
try {
    Invoke-RestMethod -Uri "http://localhost:8081/health" -Method GET
} catch {
    Write-Host "Flight Search Service не доступен" -ForegroundColor Red
}

Write-Host "`n=== Тестирование Booking Service ===" -ForegroundColor Yellow
Write-Host "Health Check:"
try {
    Invoke-RestMethod -Uri "http://localhost:8082/health" -Method GET
} catch {
    Write-Host "Booking Service не доступен" -ForegroundColor Red
}
