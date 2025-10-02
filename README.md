# Друзья рекомендуют

Система рекомендаций отелей на основе оценок друзей из ВКонтакте. Пользователи могут просматривать отели с рейтингами,
оставлять отзывы и получать персонализированные рекомендации на основе мнений друзей с учетом взвешенного графа
социальных связей. Для админа есть возможность добавлять отели и банить/разбанить отзывы, а также дашборд для
мониторинга.
Рекомендация отеля считается на основе взвешенного графа из дружеских связей и отзывов, оставленных всеми пользователями.
Для оптимизации и историчности, рейтинг считается в фоне и заносится в промежуточную таблицу

- ссылка на видео-скринкаст: https://disk.yandex.ru/i/ksEDKihKvyX-tg

## Быстрый старт

```bash
git clone https://github.com/ostrovok-hackathon-2025/gofer-kupil-goban
cd gofer-kupil-goban
cp .env.example .env
# заполнение переменных окружения
# для генерации ключа шифрования токенов ВК:
make keygen
make build && make up
# открыть http://localhost/
```

> !!ПОРТ 80 из-за требований интеграции с VK!!

## Зависимости и переменные окружения

Рекомендованные ресурсы:

- 2 CPU cores
- 4GB RAM

Зависимости:

- PostgreSQL 17 (в `docker-compose.yml` как `postgres`)
- MinIO S3 хранилище (в `docker-compose.yml` как `minio`)
- Traefik v3.3 (в `docker-compose.yml` как `traefik`)
- Prometheus + Grafana для мониторинга

Переменные окружения:

- `POSTGRES_DB` - Имя базы данных (по умолчанию `hotel_recommendations`)
- `POSTGRES_USER` - Пользователь PostgreSQL (по умолчанию `postgres`)
- `POSTGRES_PASSWORD` - Пароль PostgreSQL
- `DB_URL` - Connection string (пример:
  `host=postgres port=5432 user=postgres password=password dbname=hotel_recommendations sslmode=disable`)
- `MINIO_ROOT_USER` - Логин MinIO (по умолчанию `admin`)
- `MINIO_ROOT_PASSWORD` - Пароль MinIO
- `MINIO_BUCKET` - Название bucket (по умолчанию `hotel-images`)
- `VK_TOKEN_SECRET` - Секрет для шифрования VK токенов (генерация: `openssl rand -hex 32`)
- `JWT_SECRET` - Секрет для подписи JWT токенов
- `ADMINS` - ID администраторов через точку с запятой (брать id профиля VK) (пример: `<ID1>;<ID2>`)
- `OPENAI_API_URL` - URL OpenAI API
- `OPENAI_API_KEY` - API ключ OpenAI
- `OPENAI_MODEL` - Модель OpenAI (пример: `gpt-4o-mini`)
- `DEMO_MODE` - Режим демонстрации (по умолчанию `false`)
- `VK_APP_ID` - id приложения в VK ID для авторизации (наше приложение - 54185562)

## Сидирование

Миграции применяются автоматически при запуске. Демо-данные загружаются из миграций, фразы отзывов - из файла
`backend/demo_ratings.json`

Для режима демонстрации:

```bash
# Установить в .env:
DEMO_MODE=true
```

При `DEMO_MODE=true` первые 10 друзей пользователя из ВКонтакте автоматически оставляют случайные отзывы при первом
входе.

При старте контейнеров выполняются стандартные миграции и загружаются фикстуры.

## Маршруты/доступ

- `/` - UI (фронтенд приложения)
- `/api/v1/health` - Health check endpoint
- `/metrics/d/cezs1odr6c6wwc/hotel-recommendations-api` - Grafana
  dashboard (http://localhost/metrics/d/cezs1odr6c6wwc/hotel-recommendations-api)
- `/api/v1/` - REST API (документация в `openapi.yml`)

Дополнительные сервисы:

- Swagger UI: http://localhost:8082/
- Adminer: http://localhost:8081/
- Prometheus: http://localhost:9090/

## Метрики
- HTTP Requests Total - графики запросов на разные ручки апи
- HTTP Request Duration - графики длительности запросов на разные ручки апи
- Database Connections - кол-во соединений
- Go Goroutines - кол-во горутин (нахуя?)
- Memory Usage - использование памяти
- Service Status - поднят ли сервис
- Hotels Count - общее кол-во отелей в системе
- Users Count - кол-во пользователей в системе
- Ratings Count - кол-во оставленных отзывов
- Hotel Views - просмотры отелей (график)
- Rating Creations - рейтинги и их оценки
- Authentication Attempts - входы пользователей
- Database Queries - кол-во запросов к БД по методам

- Hotels Count - общее кол-во отелей в системе
- Users Count - кол-во пользователей в системе
- Ratings Count - кол-во оставленных отзывов
- Hotel Views - просмотры отелей (график)
- Rating Creations - рейтинги и их оценки
- Authentication Attempts - входы пользователей