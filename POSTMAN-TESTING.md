# Тестирование API Kupibitlet в Postman

## 🚀 Быстрый старт

### 1. Запуск сервисов

```powershell
# Запуск инфраструктуры (PostgreSQL, Redis, Kafka)
docker-compose up -d postgres redis kafka zookeeper

# Запуск сервисов (в отдельных окнах PowerShell)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\user-service; go run ."
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\flight-search-service; go run ."
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\booking-service; go run ."
```

### 2. Импорт коллекции в Postman

1. Откройте Postman
2. Нажмите "Import"
3. Выберите файл `Kupibitlet-API.postman_collection.json`
4. Коллекция будет импортирована со всеми готовыми запросами

## 📋 Доступные сервисы

| Сервис | Порт | Описание |
|--------|------|----------|
| User Service | 8080 | Аутентификация, пользователи, лояльность |
| Flight Search Service | 8081 | Поиск рейсов, GDS интеграции |
| Booking Service | 8082 | Бронирование, обмен, возврат |
| Payment Service | 8083 | Платежи |
| Notification Service | 8084 | Уведомления |

## 🧪 Тестирование API

### User Service (http://localhost:8080)

#### 1. Health Check
- **GET** `/health`
- Проверяет работоспособность сервиса

#### 2. Регистрация пользователя
- **POST** `/api/v1/auth/register`
- **Body:**
```json
{
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Иван",
    "last_name": "Иванов",
    "phone": "+7-999-123-45-67"
}
```

#### 3. Вход в систему
- **POST** `/api/v1/auth/login`
- **Body:**
```json
{
    "email": "test@example.com",
    "password": "password123"
}
```

#### 4. Получение информации о пользователе
- **GET** `/api/v1/users/{id}`

#### 5. Получение профиля пользователя
- **GET** `/api/v1/users/{id}/profile`

#### 6. Получение информации о лояльности
- **GET** `/api/v1/users/{id}/loyalty`

### Flight Search Service (http://localhost:8081)

#### 1. Health Check
- **GET** `/health`

#### 2. Поиск рейсов
- **POST** `/api/v1/flights/search`
- **Body:**
```json
{
    "origin": "MOW",
    "destination": "LED",
    "departure_date": "2024-12-25",
    "return_date": "2024-12-30",
    "passengers": 1,
    "class": "economy"
}
```

#### 3. Получение деталей рейса
- **GET** `/api/v1/flights/{id}`

### Booking Service (http://localhost:8082)

#### 1. Health Check
- **GET** `/health`

#### 2. Создание бронирования
- **POST** `/api/v1/bookings`
- **Body:**
```json
{
    "user_id": 1,
    "total_amount": 15000,
    "currency": "RUB",
    "passengers": [
        {
            "first_name": "Иван",
            "last_name": "Иванов",
            "email": "test@example.com",
            "phone": "+7-999-123-45-67",
            "passport": "1234567890"
        }
    ],
    "flights": [
        {
            "flight_id": "SU123",
            "airline": "Аэрофлот",
            "flight_number": "SU123",
            "origin": "MOW",
            "destination": "LED",
            "departure": "2024-12-25T10:00:00Z",
            "arrival": "2024-12-25T12:00:00Z",
            "class": "economy",
            "seat": "12A"
        }
    ]
}
```

#### 3. Получение бронирования
- **GET** `/api/v1/bookings/{id}`

#### 4. Получение бронирований пользователя
- **GET** `/api/v1/bookings/user/{user_id}`

#### 5. Отмена бронирования
- **PUT** `/api/v1/bookings/{id}/cancel`

## 🔧 Устранение неполадок

### Сервис не отвечает
1. Проверьте, что сервис запущен: `netstat -an | findstr :8080`
2. Проверьте логи в окне PowerShell с сервисом
3. Убедитесь, что база данных запущена: `docker ps`

### Ошибка подключения к базе данных
1. Запустите PostgreSQL: `docker-compose up -d postgres`
2. Подождите 10-15 секунд для инициализации
3. Перезапустите сервис

### Ошибка 500 Internal Server Error
1. Проверьте логи сервиса
2. Убедитесь, что все зависимости установлены
3. Проверьте подключение к базе данных

## 📊 Мониторинг

- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Kong Admin**: http://localhost:8001

## 🎯 Примеры тестирования

### Полный цикл бронирования

1. **Регистрация пользователя** → User Service
2. **Поиск рейсов** → Flight Search Service  
3. **Создание бронирования** → Booking Service
4. **Получение бронирования** → Booking Service
5. **Отмена бронирования** → Booking Service

### Тестирование лояльности

1. **Регистрация пользователя** → User Service
2. **Получение информации о лояльности** → User Service
3. **Начисление бонусов** → User Service
4. **Списание бонусов** → User Service
5. **История операций** → User Service
