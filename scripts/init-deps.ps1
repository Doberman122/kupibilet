# PowerShell скрипт для инициализации зависимостей

Write-Host "Инициализация зависимостей для всех сервисов..." -ForegroundColor Green

# Переходим в корневую директорию
Set-Location $PSScriptRoot\..

# Инициализируем go mod для каждого сервиса
Write-Host "Инициализация user-service..." -ForegroundColor Yellow
Set-Location services\user-service
go mod tidy
Set-Location ..\..

Write-Host "Инициализация flight-search-service..." -ForegroundColor Yellow
Set-Location services\flight-search-service
go mod tidy
Set-Location ..\..

Write-Host "Инициализация booking-service..." -ForegroundColor Yellow
Set-Location services\booking-service
go mod tidy
Set-Location ..\..

Write-Host "Инициализация payment-service..." -ForegroundColor Yellow
Set-Location services\payment-service
go mod tidy
Set-Location ..\..

Write-Host "Инициализация notification-service..." -ForegroundColor Yellow
Set-Location services\notification-service
go mod tidy
Set-Location ..\..

Write-Host "Инициализация корневого модуля..." -ForegroundColor Yellow
go mod tidy

Write-Host "Зависимости инициализированы!" -ForegroundColor Green
