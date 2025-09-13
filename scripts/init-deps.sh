#!/bin/bash

# Скрипт для инициализации зависимостей

echo "Инициализация зависимостей для всех сервисов..."

# Переходим в корневую директорию
cd "$(dirname "$0")/.."

# Инициализируем go mod для каждого сервиса
echo "Инициализация user-service..."
cd services/user-service
go mod tidy
cd ../..

echo "Инициализация flight-search-service..."
cd services/flight-search-service
go mod tidy
cd ../..

echo "Инициализация booking-service..."
cd services/booking-service
go mod tidy
cd ../..

echo "Инициализация payment-service..."
cd services/payment-service
go mod tidy
cd ../..

echo "Инициализация notification-service..."
cd services/notification-service
go mod tidy
cd ../..

echo "Инициализация корневого модуля..."
go mod tidy

echo "Зависимости инициализированы!"
