# Makefile для управления системой рекомендаций отелей

# Переменные
COMPOSE_FILE = docker-compose.yml
DB_NAME = hotel_recommendations
DB_USER = postgres
DB_PASSWORD = password
DB_PORT = 5432
ADMINER_PORT = 8080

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
	@echo "  $(YELLOW)test$(NC)      - Запустить тестовые запросы"
	@echo "  $(YELLOW)playbook-system$(NC) - Подготовить хост для развертывания"
	@echo "  $(YELLOW)playbook-compose$(NC) - Развернуть Docker контейнеры"

# Собрать контейнеры
build:
	@echo "$(GREEN)Сборка контейнеров...$(NC)"
	docker-compose -f $(COMPOSE_FILE) build

# Запустить контейнеры
up:
	@echo "$(GREEN)Запуск контейнеров...$(NC)"
	docker-compose -f $(COMPOSE_FILE) up -d
	@echo "$(GREEN)Контейнеры запущены!$(NC)"
	@echo "$(YELLOW)PostgreSQL: localhost:$(DB_PORT)$(NC)"
	@echo "$(YELLOW)Adminer: http://localhost:$(ADMINER_PORT)$(NC)"

# Остановить контейнеры
down:
	@echo "$(YELLOW)Остановка контейнеров...$(NC)"
	docker-compose -f $(COMPOSE_FILE) down

# Перезапустить контейнеры
restart: down up

# Показать логи
logs:
	docker-compose -f $(COMPOSE_FILE) logs -f

# Подключиться к контейнеру PostgreSQL
shell:
	@echo "$(GREEN)Подключение к контейнеру PostgreSQL...$(NC)"
	docker exec -it hotel_recommendations_db /bin/sh

# Подключиться к базе данных через psql
psql:
	@echo "$(GREEN)Подключение к базе данных...$(NC)"
	docker exec -it hotel_recommendations_db psql -U $(DB_USER) -d $(DB_NAME)

# Удалить контейнеры и volumes
clean:
	@echo "$(RED)Удаление контейнеров и volumes...$(NC)"
	docker-compose -f $(COMPOSE_FILE) down -v --remove-orphans
	docker system prune -f

# Полный сброс
reset: clean up
	@echo "$(GREEN)Полный сброс завершен!$(NC)"

# Запустить тестовые запросы
test:
	@echo "$(GREEN)Запуск тестовых запросов...$(NC)"
	docker exec -i hotel_recommendations_db psql -U $(DB_USER) -d $(DB_NAME) < sql/05_usage_examples.sql

# Проверить статус контейнеров
status:
	@echo "$(GREEN)Статус контейнеров:$(NC)"
	docker-compose -f $(COMPOSE_FILE) ps

# Показать информацию о подключении
info:
	@echo "$(GREEN)Информация о подключении:$(NC)"
	@echo "$(YELLOW)База данных:$(NC) $(DB_NAME)"
	@echo "$(YELLOW)Пользователь:$(NC) $(DB_USER)"
	@echo "$(YELLOW)Пароль:$(NC) $(DB_PASSWORD)"
	@echo "$(YELLOW)Порт PostgreSQL:$(NC) $(DB_PORT)"
	@echo "$(YELLOW)Порт Adminer:$(NC) $(ADMINER_PORT)"
	@echo ""	
	@echo "$(YELLOW)Строка подключения:$(NC)"
	@echo "postgresql://$(DB_USER):$(DB_PASSWORD)@localhost:$(DB_PORT)/$(DB_NAME)"

# Выполнить Ansible playbook для подготовки системы
playbook-system:
	@echo "$(GREEN)Выполнение Ansible playbook для подготовки системы...$(NC)"
	ansible-playbook -i inventory.yml playbook-system.yml

# Выполнить Ansible playbook для развертывания контейнеров
playbook-compose:
	@echo "$(GREEN)Выполнение Ansible playbook для развертывания контейнеров...$(NC)"
	ansible-playbook -i inventory.yml playbook-compose.yml

sqlc:
	@echo "$(GREEN)Генерация кода с помощью sqlc...$(NC)"
	sqlc generate

# Для локальной разработки
initdb:
	psql -U postgres -c "DROP DATABASE IF EXISTS hotel_recommendations"
	psql -U postgres -c "CREATE DATABASE hotel_recommendations"
	goose  -dir sql/migrations postgres "user=postgres password=postgres dbname=hotel_recommendations sslmode=disable" up
	make sqlc

lint:
	@echo "$(GREEN)Запуск golangci-lint...$(NC)"
	cd backend && golangci-lint run -c .golangci.yml
