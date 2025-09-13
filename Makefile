# Купибилет - Makefile для разработки

.PHONY: help build test clean docker-build docker-up docker-down k8s-deploy k8s-delete

# Переменные
DOCKER_COMPOSE = docker-compose
KUBECTL = kubectl
HELM = helm

# Цвета для вывода
GREEN = \033[0;32m
YELLOW = \033[1;33m
RED = \033[0;31m
NC = \033[0m # No Color

help: ## Показать справку
	@echo "$(GREEN)Купибилет - Система бронирования авиабилетов$(NC)"
	@echo ""
	@echo "$(YELLOW)Доступные команды:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Разработка
build: ## Собрать все сервисы
	@echo "$(GREEN)Сборка всех сервисов...$(NC)"
	@cd services/flight-search-service && go build -o bin/main .
	@cd services/booking-service && go build -o bin/main .
	@cd services/payment-service && go build -o bin/main .
	@cd services/notification-service && go build -o bin/main .
	@cd services/user-service && go build -o bin/main .

build-user: ## Собрать только user-service
	@echo "$(GREEN)Сборка user-service...$(NC)"
	@cd services/user-service && go build -o bin/main .

build-flight: ## Собрать только flight-search-service
	@echo "$(GREEN)Сборка flight-search-service...$(NC)"
	@cd services/flight-search-service && go build -o bin/main .

build-booking: ## Собрать только booking-service
	@echo "$(GREEN)Сборка booking-service...$(NC)"
	@cd services/booking-service && go build -o bin/main .

build-payment: ## Собрать только payment-service
	@echo "$(GREEN)Сборка payment-service...$(NC)"
	@cd services/payment-service && go build -o bin/main .

build-notification: ## Собрать только notification-service
	@echo "$(GREEN)Сборка notification-service...$(NC)"
	@cd services/notification-service && go build -o bin/main .

test: ## Запустить тесты
	@echo "$(GREEN)Запуск тестов...$(NC)"
	@cd services/flight-search-service && go test -v ./...
	@cd services/booking-service && go test -v ./...
	@cd services/payment-service && go test -v ./...
	@cd services/notification-service && go test -v ./...
	@cd services/user-service && go test -v ./...

test-coverage: ## Запустить тесты с покрытием
	@echo "$(GREEN)Запуск тестов с покрытием...$(NC)"
	@cd services/flight-search-service && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html
	@cd services/booking-service && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html
	@cd services/payment-service && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html
	@cd services/notification-service && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html
	@cd services/user-service && go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html

lint: ## Запустить линтеры
	@echo "$(GREEN)Запуск линтеров...$(NC)"
	@cd services/flight-search-service && golangci-lint run
	@cd services/booking-service && golangci-lint run
	@cd services/payment-service && golangci-lint run
	@cd services/notification-service && golangci-lint run
	@cd services/user-service && golangci-lint run

clean: ## Очистить собранные файлы
	@echo "$(GREEN)Очистка...$(NC)"
	@rm -rf services/*/bin/
	@rm -rf services/*/coverage.out
	@rm -rf services/*/coverage.html

# Docker
docker-build: ## Собрать Docker образы
	@echo "$(GREEN)Сборка Docker образов...$(NC)"
	@docker build -t kupibitlet/flight-search-service:latest services/flight-search-service/
	@docker build -t kupibitlet/booking-service:latest services/booking-service/
	@docker build -t kupibitlet/payment-service:latest services/payment-service/
	@docker build -t kupibitlet/notification-service:latest services/notification-service/
	@docker build -t kupibitlet/user-service:latest services/user-service/

docker-up: ## Запустить все сервисы через Docker Compose
	@echo "$(GREEN)Запуск сервисов через Docker Compose...$(NC)"
	@$(DOCKER_COMPOSE) up -d

docker-down: ## Остановить все сервисы
	@echo "$(GREEN)Остановка сервисов...$(NC)"
	@$(DOCKER_COMPOSE) down

docker-logs: ## Показать логи всех сервисов
	@echo "$(GREEN)Логи сервисов...$(NC)"
	@$(DOCKER_COMPOSE) logs -f

docker-restart: ## Перезапустить все сервисы
	@echo "$(GREEN)Перезапуск сервисов...$(NC)"
	@$(DOCKER_COMPOSE) restart

# Kubernetes
k8s-deploy: ## Деплой в Kubernetes
	@echo "$(GREEN)Деплой в Kubernetes...$(NC)"
	@$(KUBECTL) apply -f k8s/namespace.yaml
	@$(KUBECTL) apply -f k8s/configmap.yaml
	@$(KUBECTL) apply -f k8s/secrets.yaml
	@$(KUBECTL) apply -f k8s/postgres-deployment.yaml
	@$(KUBECTL) apply -f k8s/redis-deployment.yaml
	@$(KUBECTL) apply -f k8s/flight-search-service.yaml
	@$(KUBECTL) apply -f k8s/booking-service.yaml
	@$(KUBECTL) apply -f k8s/payment-service.yaml
	@$(KUBECTL) apply -f k8s/notification-service.yaml
	@$(KUBECTL) apply -f k8s/user-service.yaml

k8s-delete: ## Удалить из Kubernetes
	@echo "$(GREEN)Удаление из Kubernetes...$(NC)"
	@$(KUBECTL) delete -f k8s/

k8s-status: ## Показать статус подов
	@echo "$(GREEN)Статус подов...$(NC)"
	@$(KUBECTL) get pods -n kupibitlet

k8s-logs: ## Показать логи подов
	@echo "$(GREEN)Логи подов...$(NC)"
	@$(KUBECTL) logs -f -l app=flight-search-service -n kupibitlet

# Helm
helm-install: ## Установить через Helm
	@echo "$(GREEN)Установка через Helm...$(NC)"
	@$(HELM) install kupibitlet helm/kupibitlet/ -n kupibitlet --create-namespace

helm-upgrade: ## Обновить через Helm
	@echo "$(GREEN)Обновление через Helm...$(NC)"
	@$(HELM) upgrade kupibitlet helm/kupibitlet/ -n kupibitlet

helm-uninstall: ## Удалить через Helm
	@echo "$(GREEN)Удаление через Helm...$(NC)"
	@$(HELM) uninstall kupibitlet -n kupibitlet

# Мониторинг
monitoring-up: ## Запустить мониторинг
	@echo "$(GREEN)Запуск мониторинга...$(NC)"
	@$(DOCKER_COMPOSE) up -d prometheus grafana

monitoring-down: ## Остановить мониторинг
	@echo "$(GREEN)Остановка мониторинга...$(NC)"
	@$(DOCKER_COMPOSE) stop prometheus grafana

# База данных
db-migrate: ## Запустить миграции
	@echo "$(GREEN)Запуск миграций...$(NC)"
	@$(DOCKER_COMPOSE) exec postgres psql -U postgres -d kupibitlet -f /docker-entrypoint-initdb.d/init.sql

db-backup: ## Создать бэкап базы данных
	@echo "$(GREEN)Создание бэкапа...$(NC)"
	@$(DOCKER_COMPOSE) exec postgres pg_dump -U postgres kupibitlet > backup_$(shell date +%Y%m%d_%H%M%S).sql

db-restore: ## Восстановить базу данных из бэкапа
	@echo "$(GREEN)Восстановление из бэкапа...$(NC)"
	@$(DOCKER_COMPOSE) exec -T postgres psql -U postgres kupibitlet < backup_$(shell date +%Y%m%d_%H%M%S).sql

# Разработка
dev-setup: ## Настройка окружения для разработки
	@echo "$(GREEN)Настройка окружения для разработки...$(NC)"
	@go mod download
	@$(DOCKER_COMPOSE) up -d postgres redis kafka
	@echo "$(YELLOW)Ожидание запуска сервисов...$(NC)"
	@sleep 10
	@make db-migrate

dev-start: ## Запустить сервисы для разработки
	@echo "$(GREEN)Запуск сервисов для разработки...$(NC)"
	@make dev-setup
	@echo "$(YELLOW)Сервисы запущены. Для остановки используйте: make dev-stop$(NC)"

dev-stop: ## Остановить сервисы разработки
	@echo "$(GREEN)Остановка сервисов разработки...$(NC)"
	@$(DOCKER_COMPOSE) down

# Утилиты
logs: ## Показать логи всех сервисов
	@echo "$(GREEN)Логи всех сервисов...$(NC)"
	@$(DOCKER_COMPOSE) logs -f

status: ## Показать статус всех сервисов
	@echo "$(GREEN)Статус сервисов...$(NC)"
	@$(DOCKER_COMPOSE) ps

health: ## Проверить здоровье сервисов
	@echo "$(GREEN)Проверка здоровья сервисов...$(NC)"
	@curl -s http://localhost:8081/health | jq .
	@curl -s http://localhost:8082/health | jq .
	@curl -s http://localhost:8083/health | jq .
	@curl -s http://localhost:8084/health | jq .
	@curl -s http://localhost:8085/health | jq .

# Полная установка
install: ## Полная установка проекта
	@echo "$(GREEN)Полная установка проекта Купибилет...$(NC)"
	@make clean
	@make docker-build
	@make docker-up
	@echo "$(YELLOW)Проект установлен!$(NC)"
	@echo "$(YELLOW)API Gateway: http://localhost:8000$(NC)"
	@echo "$(YELLOW)Grafana: http://localhost:3000 (admin/admin)$(NC)"
	@echo "$(YELLOW)Prometheus: http://localhost:9090$(NC)"
