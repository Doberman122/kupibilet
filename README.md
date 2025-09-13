# Купибилет - Система бронирования авиабилетов

Микросервисная система для поиска, бронирования и управления авиабилетами.

## Архитектура

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Mobile App    │    │   Web Portal    │    │  Admin Panel    │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          └──────────────────────┼──────────────────────┘
                                 │
                    ┌─────────────┴─────────────┐
                    │      API Gateway          │
                    │        (Kong)             │
                    └─────────────┬─────────────┘
                                  │
        ┌─────────────────────────┼─────────────────────────┐
        │                         │                         │
┌───────▼───────┐    ┌───────────▼───────────┐    ┌───────▼───────┐
│ Flight Search │    │    Booking Service    │    │ Payment Svc   │
│    Service    │    │                       │    │               │
└───────┬───────┘    └───────────┬───────────┘    └───────┬───────┘
        │                        │                        │
        └────────────────────────┼────────────────────────┘
                                 │
        ┌─────────────────────────┼─────────────────────────┐
        │                         │                         │
┌───────▼───────┐    ┌───────────▼───────────┐    ┌───────▼───────┐
│   Amadeus     │    │      PostgreSQL       │    │     Redis     │
│   (Mock)      │    │                       │    │   (Cache)     │
└───────────────┘    └───────────────────────┘    └───────────────┘
```

## Микросервисы

- **api-gateway** - API Gateway на Kong
- **flight-search-service** - Поиск рейсов и интеграция с GDS
- **booking-service** - Управление бронированиями
- **payment-service** - Обработка платежей
- **notification-service** - Уведомления (email, SMS, push)
- **user-service** - Управление пользователями
- **admin-service** - Административная панель

## Технологический стек

- **Backend**: Go 1.21, Gin, gRPC
- **Database**: PostgreSQL
- **Cache**: Redis
- **Message Queue**: Kafka
- **API Gateway**: Kong
- **Monitoring**: Prometheus + Grafana
- **Logging**: ELK Stack
- **Containerization**: Docker + Docker Compose
- **Orchestration**: Kubernetes + Helm
- **CI/CD**: GitLab CI/CD

## Запуск проекта

```bash
# Запуск всех сервисов через Docker Compose
docker-compose up -d

# Или запуск в Kubernetes
kubectl apply -f k8s/
```

## API Документация

- Swagger UI: http://localhost:8080/docs
- API Gateway: http://localhost:8000
