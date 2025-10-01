# Мониторинг Hotel Recommendations API

## Обзор

В проект добавлено простое инструментирование Prometheus метриками для мониторинга:

- **HTTP метрики**: количество запросов, время выполнения
- **БД метрики**: количество запросов к БД, время выполнения
- **Прикладные метрики**: аутентификация, просмотры отелей, создание рейтингов

## Запуск

1. Запустите все сервисы:
```bash
docker-compose up -d
```

2. Доступные сервисы:
- **API**: http://localhost:8080
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3001 (admin/admin)

## Метрики

### HTTP метрики
- `http_requests_total` - общее количество HTTP запросов
- `http_request_duration_seconds` - время выполнения HTTP запросов

### БД метрики
- `db_queries_total` - количество запросов к БД
- `db_query_duration_seconds` - время выполнения запросов к БД
- `db_connections_active` - активные соединения с БД
- `db_connections_idle` - неактивные соединения с БД

### Прикладные метрики
- `auth_attempts_total` - попытки аутентификации (success/failure)
- `hotel_views_total` - просмотры отелей
- `rating_creations_total` - создание рейтингов
- `hotels_total` - общее количество отелей
- `ratings_total` - общее количество рейтингов
- `users_total` - общее количество пользователей

## Endpoints

- `/metrics` - Prometheus метрики API
- `/api/v1/health` - health check

## Grafana Dashboard

В Grafana автоматически загружается дашборд "Hotel Recommendations API" с основными метриками:
- HTTP запросы и время выполнения
- БД запросы
- Аутентификация
- Просмотры отелей
- Создание рейтингов

## Конфигурация

- `prometheus.yml` - конфигурация Prometheus
- `grafana/provisioning/` - автоматическая настройка Grafana
- `grafana/dashboards/` - дашборды Grafana
