# News Hub

Персональный агрегатор новостей и технических статей (RSS-ридер) с фоновой обработкой лент, кэшированием, real-time обновлениями через WebSockets и встроенным SPA-интерфейсом.

## Возможности

- **Авторизация и изоляция данных:** регистрация и вход по JWT, защита от IDOR (каждый пользователь видит только свои вкладки и источники).
- **Асинхронный парсинг RSS:** постановка задач в RabbitMQ, фоновая обработка отдельным сервисом-воркером и автоматическое обновление по расписанию.
- **Кэширование статей (Cache-Aside):** горячие статьи отдаются из Redis с TTL без лишних запросов к PostgreSQL.
- **Real-time обновления:** воркер уведомляет API через Redis Pub/Sub, а API мгновенно пушит событие `feed_updated` в браузер через WebSockets.
- **Встроенный интерфейс:** минималистичный SPA (`web/index.html`) вшит в бинарник Go через `//go:embed` — никаких отдельных фронтенд-серверов.
- **Полный CRUD для вкладок и источников:** создание, просмотр списка источников по вкладке, инлайн-редактирование и удаление с защитой от IDOR.
- **Автономный запуск:** весь стек (API, Worker, PostgreSQL, RabbitMQ, Redis) поднимается одной командой в Docker Compose.

## Стек технологий

- **Backend:** Go (`net/http`, `gorilla/websocket`, `pgx/v5`)
- **Database:** PostgreSQL 16
- **Message Broker:** RabbitMQ 3
- **Cache & Pub/Sub:** Redis 7
- **Frontend:** Vanilla HTML / CSS / JavaScript (embedded SPA)
- **DevOps & Testing:** Docker, Multi-stage build, Docker Compose, Unit-тесты (table-driven, Stub/Spy)

## Архитектура

```mermaid
flowchart LR
    Browser["Browser (SPA + WS)"] <-->|HTTP / WebSocket| API["cmd/api (Go)"]
    API <-->|SQL| PG[("PostgreSQL")]
    API <-->|Cache-Aside| Redis[("Redis")]
    API -->|Publish Task| RMQ["RabbitMQ"]
    RMQ -->|Consume Task| Worker["cmd/worker (Go)"]
    Worker -->|Parse RSS| Web["External RSS Feeds"]
    Worker -->|Save Articles| PG
    Worker -->|Publish feed_updated| Redis
    Redis -.->|Pub/Sub| API
```

## Скриншоты

### Сетка новостей и вкладки
![News Hub Grid](docs/images/grid.png)

### Reader Mode
![News Hub Reader Mode](docs/images/reader_mode.png)

### Управление источниками (CRUD)
![News Hub Sources](docs/images/sources.png)

## Быстрый запуск (Docker Compose)

1. Клонируйте репозиторий:
   ```bash
   git clone https://github.com/xHUGx/news-hub.git
   cd news-hub
   ```

2. Создайте файл `.env` на основе `.env.example` и заполните переменные:
   ```bash
   cp .env.example .env
   ```

   Пример содержимого `.env`:
   ```env
   POSTGRES_USER=newshub_user
   POSTGRES_PASSWORD=newshub_password
   POSTGRES_DB=newshub_db

   RABBITMQ_USER=newshub_user
   RABBITMQ_PASS=newshub_password

   JWT_SECRET=your_super_secret_key

   # Для локального запуска из IDE
   DATABASE_URL=postgres://newshub_user:newshub_password@localhost:15432/newshub_db?sslmode=disable
   RABBITMQ_URL=amqp://newshub_user:newshub_password@localhost:5672/
   REDIS_ADDR=localhost:16379
   ```

3. Соберите и запустите все сервисы:
   ```bash
   docker compose up -d --build
   ```
   Таблицы в PostgreSQL создадутся автоматически при первом старте через `./migrations/000001_init.up.sql`.

4. Откройте в браузере:
    - **Web UI:** `http://localhost:8080/`
    - **RabbitMQ Management:** `http://localhost:15672/`

## Запуск тестов

```bash
go test -v ./internal/service/...
```

## Структура проекта

```text
cmd/
  api/        # Точка входа HTTP API и WebSocket-сервера
  worker/     # Фоновый воркер парсинга RSS и планировщик
internal/
  broker/     # Клиент RabbitMQ
  cache/      # Redis (Cache-Aside и Pub/Sub)
  domain/     # Сущности и доменные ошибки
  parser/     # Загрузка и парсинг RSS-лент
  repository/ # Слой работы с PostgreSQL (pgx/v5)
  service/    # Бизнес-логика и unit-тесты
  transport/  # HTTP-хендлеры, JWT middleware и WebSocket Hub
migrations/   # SQL-миграции
web/          # SPA-интерфейс (embedded в бинарник API)
```
