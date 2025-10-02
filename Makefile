# Makefile для управления системой рекомендаций отелей

# Переменные
COMPOSE_FILE = docker-compose.yml
DB_NAME = hotel_recommendations
DB_USER = postgres
DB_PASSWORD = password

# Цвета для вывода
GREEN = \033[0;32m
YELLOW = \033[1;33m
RED = \033[0;31m
NC = \033[0m # No Color

.PHONY: help build up down restart logs shell psql adminer clean reset test playbook-system playbook-compose

# Показать справку
help:
	@echo "$(GREEN)Доступные команды:$(NC)"
	@echo "  $(YELLOW)build$(NC)     - Собрать контейнеры"
	@echo "  $(YELLOW)up$(NC)        - Запустить контейнеры"
	@echo "  $(YELLOW)down$(NC)      - Остановить контейнеры"
	@echo "  $(YELLOW)restart$(NC)   - Перезапустить контейнеры"
	@echo "  $(YELLOW)logs$(NC)      - Показать логи"
	@echo "  $(YELLOW)shell$(NC)     - Подключиться к контейнеру PostgreSQL"
	@echo "  $(YELLOW)psql$(NC)      - Подключиться к базе данных через psql"
	@echo "  $(YELLOW)adminer$(NC)   - Открыть Adminer в браузере"
	@echo "  $(YELLOW)clean$(NC)     - Удалить контейнеры и volumes"
	@echo "  $(YELLOW)reset$(NC)     - Полный сброс (clean + up)"

# Собрать контейнеры
build:
	@echo "$(GREEN)Сборка контейнеров...$(NC)"
	docker compose -f $(COMPOSE_FILE) build

# Запустить контейнеры
up:
	@echo "$(GREEN)Запуск контейнеров...$(NC)"
	docker compose -f $(COMPOSE_FILE) up -d
	@echo "$(GREEN)Контейнеры запущены!$(NC)"

# Остановить контейнеры
down:
	@echo "$(YELLOW)Остановка контейнеров...$(NC)"
	docker compose -f $(COMPOSE_FILE) down

# Перезапустить контейнеры
restart: down up

# Показать логи
logs:
	docker compose -f $(COMPOSE_FILE) logs -f

# Удалить контейнеры и volumes
clean:
	@echo "$(RED)Удаление контейнеров и volumes...$(NC)"
	docker compose -f $(COMPOSE_FILE) down -v --remove-orphans
	docker system prune -f

# Полный сброс
reset: clean up
	@echo "$(GREEN)Полный сброс завершен!$(NC)"

# Проверить статус контейнеров
status:
	@echo "$(GREEN)Статус контейнеров:$(NC)"
	docker compose -f $(COMPOSE_FILE) ps

sqlc:
	@echo "$(GREEN)Генерация кода с помощью sqlc...$(NC)"
	sqlc generate

keygen:
	openssl rand -hex 32

# Для локальной разработкe
initdb:
	psql -U postgres -c "DROP DATABASE IF EXISTS hotel_recommendations"
	psql -U postgres -c "CREATE DATABASE hotel_recommendations"
	goose  -dir sql/migrations postgres "user=postgres password=postgres dbname=hotel_recommendations sslmode=disable" up
	make sqlc

lint:
	@echo "$(GREEN)Запуск golangci-lint...$(NC)"
	cd backend && golangci-lint run -c .golangci.yml
