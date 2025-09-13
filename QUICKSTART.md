# Быстрый старт - Купибилет

## 🚀 Запуск проекта

### 1. Инициализация зависимостей

```powershell
# Windows PowerShell
.\scripts\init-deps.ps1

# Или вручную для каждого сервиса:
cd services\user-service
go mod tidy
cd ..\..\services\flight-search-service
go mod tidy
# и так далее...
```

### 2. Запуск через Docker Compose

```bash
# Запуск всех сервисов
docker-compose up -d

# Проверка статуса
docker-compose ps

# Просмотр логов
docker-compose logs -f
```

### 3. Запуск отдельных сервисов для разработки

```bash
# Сначала запустите инфраструктуру
docker-compose up -d postgres redis kafka

# Затем запустите сервисы по отдельности
cd services\user-service
go run main.go

# В другом терминале
cd services\flight-search-service
go run main.go
```

## 📁 Структура проекта

```
kupibitlet/
├── services/
│   ├── user-service/
│   │   ├── models/          # Модели данных
│   │   ├── repository/      # Слой доступа к данным
│   │   ├── service/         # Бизнес-логика
│   │   ├── handlers/        # HTTP обработчики
│   │   ├── middleware/      # Middleware
│   │   └── main.go
│   ├── flight-search-service/
│   │   ├── models/
│   │   ├── repository/
│   │   ├── service/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   └── main.go
│   └── ... (другие сервисы)
├── k8s/                     # Kubernetes манифесты
├── helm/                    # Helm чарты
├── kong/                    # Kong конфигурация
├── monitoring/              # Prometheus/Grafana
└── scripts/                 # Скрипты
```

## 🔧 Полезные команды

```bash
# Сборка всех сервисов
make build

# Сборка конкретного сервиса
make build-user
make build-flight

# Запуск тестов
make test

# Запуск в Kubernetes
make k8s-deploy

# Установка через Helm
make helm-install
```

## 🌐 Доступные сервисы

После запуска будут доступны:

- **API Gateway**: http://localhost:8000
- **Flight Search Service**: http://localhost:8081
- **Booking Service**: http://localhost:8082
- **Payment Service**: http://localhost:8083
- **Notification Service**: http://localhost:8084
- **User Service**: http://localhost:8085
- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090

## 📝 Тестирование API

```bash
# Поиск рейсов
curl "http://localhost:8081/api/v1/search?origin=SVO&destination=LED&departure_date=2024-01-15"

# Регистрация пользователя
curl -X POST http://localhost:8085/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","first_name":"Test","last_name":"User"}'

# Получение аэропортов
curl http://localhost:8081/api/v1/airports
```

## 🐛 Решение проблем

### Ошибки импорта модулей
```bash
# Очистите кэш Go
go clean -modcache

# Переинициализируйте модули
.\scripts\init-deps.ps1
```

### Проблемы с Docker
```bash
# Очистите контейнеры и образы
docker-compose down -v
docker system prune -a

# Пересоберите образы
docker-compose build --no-cache
```

### Проблемы с базой данных
```bash
# Проверьте подключение к PostgreSQL
docker-compose exec postgres psql -U postgres -d kupibitlet -c "SELECT 1;"

# Выполните миграции
docker-compose exec postgres psql -U postgres -d kupibitlet -f /docker-entrypoint-initdb.d/init.sql
```
