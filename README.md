# Chat Service

Микросервис для управления чатами, комнатами и сообщениями, реализованный на Go с использованием gRPC и HTTP Gateway.

## Возможности

- Управление комнатами чата (создание, получение, обновление, удаление)
- Управление участниками комнат (добавление, удаление, получение списка)
- Отправка и управление сообщениями (создание, получение, обновление, удаление)
- Валидация прав доступа (только участники комнаты могут отправлять сообщения)
- Кэширование данных в Redis
- Pub/Sub для событий сообщений через Redis
- gRPC streaming для real-time коммуникации
- HTTP REST API через gRPC Gateway
- Миграции базы данных

## Технологии

- **Go 1.24+** - основной язык программирования
- **PostgreSQL** - основная база данных
- **Redis** - кэширование и Pub/Sub
- **gRPC** - межсервисная коммуникация
- **Protocol Buffers** - сериализация данных
- **Docker & Docker Compose** - контейнеризация
- **Zap** - структурированное логирование

## Структура проекта

```
chat-service/
├── api/                    # Protocol Buffer определения
│   ├── chat.proto
│   └── google/
├── cmd/
│   ├── migrate/            # Миграции БД
│   └── server/             # Точка входа сервиса
├── internal/
│   ├── config/             # Конфигурация
│   ├── migrations/         # Логика миграций
│   ├── models/             # Модели данных
│   ├── repository/         # Слой доступа к данным
│   │   └── redisclient/    # Redis клиент и кэш
│   ├── service/            # Бизнес-логика
│   └── transport/          # Транспортный слой
│       ├── grpc/           # gRPC сервер
│       ├── http/            # HTTP Gateway
│       └── middleware/      # Middleware
├── pkg/
│   ├── api/                # Сгенерированные protobuf файлы
│   └── logger/             # Логирование
├── migrations/             # SQL миграции
├── Dockerfile
├── Dockerfile.migrate
├── docker-compose.yml
└── go.mod
```

## Быстрый старт

### Требования

- Docker и Docker Compose
- Go 1.24+ (для локальной разработки)

### Запуск с Docker Compose

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd chat-service
```

2. Запустите все сервисы:
```bash
docker-compose up -d
```

Это запустит:
- PostgreSQL на порту 5432
- Redis на порту 6379
- Миграции БД
- Chat Service на портах 8080 (HTTP) и 50051 (gRPC)

3. Проверьте статус:
```bash
docker-compose ps
```

4. Просмотрите логи:
```bash
docker-compose logs -f server
```

### Локальная разработка

1. Установите зависимости:
```bash
go mod download
```

2. Настройте переменные окружения (создайте `.env` файл):
```env
ENV=development
PORT=8080
GRPC_PORT=50051
HTTP_TIMEOUT=30s

POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=chatapp

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
CACHE_TTL=1h
```

3. Запустите PostgreSQL и Redis (через Docker или локально):
```bash
docker-compose up -d postgres redis
```

4. Примените миграции:
```bash
go run cmd/migrate/main.go
```

5. Запустите сервер:
```bash
go run cmd/server/main.go
```

## API Endpoints

### HTTP REST API (порт 8080)

Все эндпоинты доступны через HTTP Gateway на `http://localhost:8080`

#### Комнаты

- `GET /v1/rooms` - Получить все комнаты
- `GET /v1/rooms/{room_id}` - Получить комнату по ID
- `POST /v1/rooms` - Создать комнату
  ```json
  {
    "name": "General Chat"
  }
  ```

#### Участники

- `GET /v1/rooms/{room_id}/members` - Получить участников комнаты
- `POST /v1/rooms/{room_id}/members` - Добавить участника
  ```json
  {
    "user_id": "user-123"
  }
  ```
- `DELETE /v1/rooms/{room_id}/members/{user_id}` - Удалить участника

#### Сообщения

- `GET /v1/rooms/{room_id}/messages?limit=50&offset=0` - Получить сообщения
- `POST /v1/rooms/{room_id}/messages` - Отправить сообщение
  ```json
  {
    "sender_id": "user-123",
    "content": "Hello, world!"
  }
  ```
- `PUT /v1/messages/{message_id}` - Обновить сообщение
  ```json
  {
    "content": "Updated message"
  }
  ```
- `DELETE /v1/messages/{message_id}` - Удалить сообщение

### gRPC API (порт 50051)

Сервис реализует следующие gRPC методы:

- `GetRooms` - Получить все комнаты
- `GetRoom` - Получить комнату по ID
- `CreateRoom` - Создать комнату
- `GetRoomMembers` - Получить участников комнаты
- `AddRoomMember` - Добавить участника
- `RemoveRoomMember` - Удалить участника
- `GetMessages` - Получить сообщения
- `SendMessage` - Отправить сообщение
- `UpdateMessage` - Обновить сообщение
- `DeleteMessage` - Удалить сообщение
- `Connect` - Streaming соединение для real-time событий

## Переменные окружения

| Переменная | Описание | По умолчанию |
|-----------|----------|--------------|
| `ENV` | Окружение (development/production) | `development` |
| `PORT` | HTTP порт | `8080` |
| `GRPC_PORT` | gRPC порт | `50051` |
| `HTTP_TIMEOUT` | Таймаут HTTP запросов | `30s` |
| `POSTGRES_HOST` | Хост PostgreSQL | `localhost` |
| `POSTGRES_PORT` | Порт PostgreSQL | `5432` |
| `POSTGRES_USER` | Пользователь PostgreSQL | `postgres` |
| `POSTGRES_PASSWORD` | Пароль PostgreSQL | `postgres` |
| `POSTGRES_DB` | Имя базы данных | `postgres` |
| `REDIS_ADDR` | Адрес Redis | `localhost:6379` |
| `REDIS_PASSWORD` | Пароль Redis | `` |
| `REDIS_DB` | Номер БД Redis | `0` |
| `CACHE_TTL` | TTL кэша | `1h` |

## Генерация protobuf файлов

Если вы изменили `.proto` файлы, сгенерируйте код:

```bash
# Установите необходимые инструменты
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest

# Сгенерируйте код
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
  api/chat.proto
```

## Тестирование

### С помощью curl

```bash
# Создать комнату
curl -X POST http://localhost:8080/v1/rooms \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Room"}'

# Получить все комнаты
curl http://localhost:8080/v1/rooms

# Добавить участника
curl -X POST http://localhost:8080/v1/rooms/{room_id}/members \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-123"}'

# Отправить сообщение
curl -X POST http://localhost:8080/v1/rooms/{room_id}/messages \
  -H "Content-Type: application/json" \
  -d '{"sender_id": "user-123", "content": "Hello!"}'
```

### С помощью gRPC клиента

Используйте инструменты вроде [grpcurl](https://github.com/fullstorydev/grpcurl) или [BloomRPC](https://github.com/uw-labs/bloomrpc).

## Архитектура

Сервис следует принципам чистой архитектуры:

- **Transport Layer** - gRPC и HTTP handlers
- **Service Layer** - бизнес-логика и валидация
- **Repository Layer** - доступ к данным (PostgreSQL + Redis)
- **Models** - доменные модели

### Кэширование

Сервис использует паттерн Cache-Aside:
- При чтении: сначала проверяется Redis, при промахе - запрос к БД
- При записи: обновление БД, затем обновление/инвалидация кэша

### Безопасность

- Валидация участников перед отправкой сообщений
- Проверка существования комнат перед операциями
- Graceful shutdown для корректного завершения работы

## Разработка

### Добавление новой миграции

1. Создайте файл в `migrations/` с именем `XXXX_description.sql`
2. Миграции применяются автоматически при запуске через Docker Compose

### Логирование

Сервис использует структурированное логирование через Zap. Логи включают:
- Request ID для трейсинга запросов
- Метрики времени выполнения
- Контекстные данные

## Лицензия

MIT



