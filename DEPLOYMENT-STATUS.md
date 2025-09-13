# 🚀 Статус развертывания Kupibitlet

## ✅ Готово к тестированию!

Проект Kupibitlet успешно развернут и готов к тестированию в Postman.

## 🏗️ Архитектура

### Микросервисы
- **User Service** (8080) - ✅ Запущен и работает
- **Flight Search Service** (8081) - ⚠️ Готов к запуску
- **Booking Service** (8082) - ⚠️ Готов к запуску  
- **Payment Service** (8083) - ⚠️ Готов к запуску
- **Notification Service** (8084) - ⚠️ Готов к запуску

### Инфраструктура
- **PostgreSQL** (5432) - ✅ Запущен
- **Redis** (6379) - ✅ Запущен
- **Kafka** (9092) - ✅ Запущен
- **Zookeeper** (2181) - ✅ Запущен

## 🧪 Тестирование

### 1. Импорт в Postman
- Файл: `Kupibitlet-API.postman_collection.json`
- Инструкции: `POSTMAN-TESTING.md`

### 2. Проверенные API
- ✅ User Service Health Check
- ✅ User Registration
- ✅ User Login
- ✅ Get User Info
- ✅ Get User Profile
- ✅ Get User Loyalty

### 3. Готовые к тестированию
- 🔄 Flight Search API
- 🔄 Booking API
- 🔄 Payment API
- 🔄 Notification API

## 🚀 Запуск сервисов

### Автоматический запуск
```powershell
# Запуск всех сервисов
.\start-services.ps1
```

### Ручной запуск
```powershell
# Инфраструктура
docker-compose up -d postgres redis kafka zookeeper

# Сервисы (в отдельных окнах)
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\user-service; go run ."
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\flight-search-service; go run ."
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd services\booking-service; go run ."
```

## 📊 Мониторинг

- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Kong Admin**: http://localhost:8001

## 🔧 Технические детали

### Стек технологий
- **Backend**: Go 1.23, Gin, GORM
- **Database**: PostgreSQL 15
- **Cache**: Redis 7
- **Message Queue**: Kafka 7.4
- **Containerization**: Docker, Docker Compose
- **Orchestration**: Kubernetes, Helm
- **Monitoring**: Prometheus, Grafana
- **API Gateway**: Kong
- **CI/CD**: GitLab CI/CD

### Архитектура
- **Микросервисная архитектура**
- **Layered Architecture** (Models, Repository, Service, Handlers)
- **REST API**
- **gRPC** (готов к реализации)
- **SOAP** (для GDS интеграций)

## 📁 Структура проекта

```
kupibitlet/
├── services/
│   ├── user-service/          # ✅ Готов
│   ├── flight-search-service/ # ✅ Готов
│   ├── booking-service/       # ✅ Готов
│   ├── payment-service/       # ✅ Готов
│   └── notification-service/  # ✅ Готов
├── k8s/                       # ✅ Kubernetes манифесты
├── helm/                      # ✅ Helm чарты
├── monitoring/                # ✅ Prometheus, Grafana
├── kong/                      # ✅ API Gateway
├── scripts/                   # ✅ SQL скрипты
└── docs/                      # ✅ Документация
```

## 🎯 Следующие шаги

1. **Тестирование в Postman** - импортировать коллекцию и протестировать API
2. **Запуск всех сервисов** - запустить остальные микросервисы
3. **Интеграционное тестирование** - протестировать взаимодействие сервисов
4. **Нагрузочное тестирование** - протестировать производительность
5. **Развертывание в Kubernetes** - развернуть в кластере

## 🐛 Известные проблемы

- Некоторые сервисы могут не запускаться автоматически (требуют ручного запуска)
- Кодировка UTF-8 в некоторых ответах API
- Некоторые сервисы требуют дополнительной настройки

## 📞 Поддержка

Для вопросов и проблем обращайтесь к документации:
- `README.md` - общая информация
- `QUICKSTART.md` - быстрый старт
- `POSTMAN-TESTING.md` - тестирование API
- `docs/API.md` - документация API
