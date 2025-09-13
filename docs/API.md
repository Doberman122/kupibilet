# Купибилет API Документация

## Обзор

API Купибилет предоставляет RESTful интерфейс для поиска, бронирования и управления авиабилетами. Все сервисы доступны через API Gateway на порту 8000.

**Base URL**: `https://api.kupibitlet.com`

## Аутентификация

API использует JWT токены для аутентификации. Получите токен через endpoint `/api/v1/auth/login` и передавайте его в заголовке `Authorization: Bearer <token>`.

## Сервисы

### 1. Flight Search Service (Поиск рейсов)

**Base URL**: `http://flight-search-service:8080`

#### Поиск рейсов
```http
GET /api/v1/search?origin=SVO&destination=LED&departure_date=2024-01-15&passengers=1
```

**Параметры:**
- `origin` (обязательный) - код аэропорта отправления
- `destination` (обязательный) - код аэропорта назначения  
- `departure_date` (обязательный) - дата вылета (YYYY-MM-DD)
- `return_date` (опциональный) - дата возврата (YYYY-MM-DD)
- `passengers` (опциональный) - количество пассажиров (по умолчанию 1)

**Ответ:**
```json
{
  "flights": [
    {
      "id": "FL001",
      "airline": "Аэрофлот",
      "flight_number": "SU123",
      "origin": "SVO",
      "destination": "LED",
      "departure_time": "2024-01-15T10:30:00Z",
      "arrival_time": "2024-01-15T14:45:00Z",
      "duration": "4h 15m",
      "price": 25000,
      "currency": "RUB",
      "available_seats": 15,
      "aircraft": "Boeing 737"
    }
  ],
  "search_params": {
    "origin": "SVO",
    "destination": "LED",
    "departure_date": "2024-01-15",
    "passengers": 1
  }
}
```

#### Получение аэропортов
```http
GET /api/v1/airports
```

#### Получение авиакомпаний
```http
GET /api/v1/airlines
```

#### Получение правил тарифа
```http
GET /api/v1/fares/{fare_id}
```

### 2. Booking Service (Бронирование)

**Base URL**: `http://booking-service:8080`

#### Создание бронирования
```http
POST /api/v1/bookings
Content-Type: application/json

{
  "user_id": 1,
  "flights": [
    {
      "flight_id": "FL001",
      "class": "economy",
      "seat": "12A"
    }
  ],
  "passengers": [
    {
      "first_name": "Иван",
      "last_name": "Иванов",
      "email": "ivan@example.com",
      "phone": "+7900123456",
      "passport": "1234567890"
    }
  ],
  "total_amount": 25000,
  "currency": "RUB"
}
```

#### Получение бронирования
```http
GET /api/v1/bookings/{booking_id}
```

#### Получение бронирований пользователя
```http
GET /api/v1/bookings/user/{user_id}
```

#### Отмена бронирования
```http
PUT /api/v1/bookings/{booking_id}/cancel
```

#### Запрос на обмен билета
```http
POST /api/v1/bookings/{booking_id}/exchange
Content-Type: application/json

{
  "reason": "Изменение планов",
  "new_flight_id": "FL002"
}
```

#### Запрос на возврат билета
```http
POST /api/v1/bookings/{booking_id}/refund
Content-Type: application/json

{
  "reason": "Отмена поездки"
}
```

### 3. Payment Service (Платежи)

**Base URL**: `http://payment-service:8080`

#### Создание платежа
```http
POST /api/v1/payments
Content-Type: application/json

{
  "booking_id": 1,
  "amount": 25000,
  "currency": "RUB",
  "method": "card",
  "provider": "stripe"
}
```

#### Обработка платежа
```http
POST /api/v1/payments/{payment_id}/process
```

#### Получение платежа
```http
GET /api/v1/payments/{payment_id}
```

#### Получение методов оплаты пользователя
```http
GET /api/v1/payment-methods/user/{user_id}
```

#### Добавление метода оплаты
```http
POST /api/v1/payment-methods
Content-Type: application/json

{
  "user_id": 1,
  "type": "card",
  "provider": "stripe",
  "last_four": "1234",
  "expiry_month": 12,
  "expiry_year": 2025,
  "is_default": true
}
```

#### Создание возврата
```http
POST /api/v1/refunds
Content-Type: application/json

{
  "payment_id": 1,
  "amount": 20000,
  "reason": "Отмена бронирования"
}
```

### 4. Notification Service (Уведомления)

**Base URL**: `http://notification-service:8080`

#### Отправка уведомления
```http
POST /api/v1/notifications
Content-Type: application/json

{
  "user_id": 1,
  "type": "email",
  "title": "Подтверждение бронирования",
  "message": "Ваше бронирование ABC123 подтверждено",
  "channel": "email"
}
```

#### Получение уведомлений пользователя
```http
GET /api/v1/notifications/user/{user_id}?limit=20&offset=0
```

#### Получение шаблонов уведомлений
```http
GET /api/v1/templates
```

#### Создание шаблона
```http
POST /api/v1/templates
Content-Type: application/json

{
  "name": "booking_confirmation",
  "subject": "Подтверждение бронирования",
  "body": "Ваше бронирование {{booking_id}} подтверждено",
  "type": "email"
}
```

#### Получение настроек пользователя
```http
GET /api/v1/preferences/user/{user_id}
```

#### Обновление настроек пользователя
```http
PUT /api/v1/preferences/user/{user_id}
Content-Type: application/json

{
  "email_enabled": true,
  "sms_enabled": false,
  "push_enabled": true
}
```

### 5. User Service (Пользователи)

**Base URL**: `http://user-service:8080`

#### Регистрация пользователя
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "ivan@example.com",
  "phone": "+7900123456",
  "first_name": "Иван",
  "last_name": "Иванов",
  "password": "securepassword123"
}
```

#### Вход пользователя
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "ivan@example.com",
  "password": "securepassword123"
}
```

#### Выход пользователя
```http
POST /api/v1/auth/logout
Authorization: Bearer <token>
```

#### Обновление токена
```http
POST /api/v1/auth/refresh
Authorization: Bearer <token>
```

#### Получение пользователя
```http
GET /api/v1/users/{user_id}
Authorization: Bearer <token>
```

#### Обновление пользователя
```http
PUT /api/v1/users/{user_id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "first_name": "Иван",
  "last_name": "Петров",
  "phone": "+7900123456"
}
```

#### Получение профиля пользователя
```http
GET /api/v1/users/{user_id}/profile
Authorization: Bearer <token>
```

#### Обновление профиля пользователя
```http
PUT /api/v1/users/{user_id}/profile
Authorization: Bearer <token>
Content-Type: application/json

{
  "date_of_birth": "1990-01-01",
  "gender": "male",
  "nationality": "RU",
  "passport": "1234567890",
  "address": "Москва, ул. Примерная, д. 1",
  "city": "Москва",
  "country": "Россия",
  "postal_code": "123456"
}
```

#### Получение информации о лояльности
```http
GET /api/v1/users/{user_id}/loyalty
Authorization: Bearer <token>
```

#### Начисление бонусных баллов
```http
POST /api/v1/users/{user_id}/loyalty/earn
Authorization: Bearer <token>
Content-Type: application/json

{
  "amount": 1000,
  "description": "Бонус за бронирование",
  "booking_id": 1
}
```

#### Списание бонусных баллов
```http
POST /api/v1/users/{user_id}/loyalty/redeem
Authorization: Bearer <token>
Content-Type: application/json

{
  "amount": 500,
  "description": "Оплата части стоимости билета"
}
```

#### Получение истории лояльности
```http
GET /api/v1/users/{user_id}/loyalty/history
Authorization: Bearer <token>
```

## Коды ответов

- `200 OK` - Успешный запрос
- `201 Created` - Ресурс успешно создан
- `400 Bad Request` - Неверный запрос
- `401 Unauthorized` - Требуется аутентификация
- `403 Forbidden` - Доступ запрещен
- `404 Not Found` - Ресурс не найден
- `409 Conflict` - Конфликт (например, пользователь уже существует)
- `422 Unprocessable Entity` - Ошибка валидации
- `500 Internal Server Error` - Внутренняя ошибка сервера

## Ограничения скорости

- Flight Search: 100 запросов в минуту, 1000 в час
- Booking: 50 запросов в минуту, 500 в час  
- Payment: 30 запросов в минуту, 300 в час
- Notification: 100 запросов в минуту, 1000 в час
- User: 100 запросов в минуту, 1000 в час

## Поддержка

Для получения поддержки обращайтесь:
- Email: support@kupibitlet.com
- Документация: https://docs.kupibitlet.com
- Статус API: https://status.kupibitlet.com
