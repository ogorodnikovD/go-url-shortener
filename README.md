# go-url-shortener

HTTP-сервис для сокращения ссылок, написанный на Go. Принимает длинный URL, возвращает короткий код, по короткому коду отдаёт исходный URL.

## Что делает сервис

- Принимает оригинальный URL, валидирует и нормализует его (схема http/https, нижний регистр host, пустой path заменяется на `/`).
- Генерирует короткий код длиной 10 символов из алфавита `[a-zA-Z0-9_]` через `crypto/rand`.
- Сохраняет пару `short → original` в выбранное хранилище. При коллизии короткого кода повторяет генерацию (до 5 попыток).
- Если оригинальный URL уже сокращён — возвращает существующий короткий код (идемпотентность).
- По короткому коду возвращает оригинальный URL.
- Корректно завершает работу по `SIGINT`/`SIGTERM` с таймаутом graceful shutdown 10 секунд.

## Архитектура

Проект следует Clean Architecture:

```
cmd/app                  — точка входа
config/                  — загрузка конфигурации
internal/
  controller/http        — HTTP-хендлеры и роутинг (net/http, Go 1.22+ pattern routing)
  usecase                — бизнес-логика (Shortener)
  domain                 — модель URL, доменные ошибки, валидация
  dto                    — input/output структуры между слоями
  repository/memory      — in-memory хранилище (sync.RWMutex + 2 map для двунаправленного поиска)
  repository/postgres    — реализация на pgx/v5 через database/sql
  shortener              — генератор коротких кодов
pkg/
  httpserver             — HTTP-сервер с настраиваемыми таймаутами
  render                 — JSON-ответы
```

Зависимости направлены внутрь — к слою бизнес-логики: `controller → usecase ← repository`. Интерфейс `Repository` объявлен в пакете `usecase`, а конкретные реализации (`memory`, `postgres`) его имплементируют (Dependency Inversion). Use case ничего не знает ни о конкретном хранилище, ни о транспорте.

## HTTP API

Все ошибки возвращаются в едином формате:

```json
{ "error": "human-readable message" }
```

### `POST /shorten`

Создаёт короткий URL.

Запрос:
```json
{ "url": "https://example.com/some/long/path" }
```

Ответ `201 Created`:
```json
{ "short_url": "aB3kZ_pq91" }
```

Ошибки:
- `400 Bad Request` — некорректное тело запроса или невалидный URL (`domain.ErrInvalidURL`).
- `500 Internal Server Error` — внутренняя ошибка (логируется через `slog`).

### `GET /{shortURL}`

Возвращает оригинальный URL по короткому коду.

Ответ `200 OK`:
```json
{ "original_url": "https://example.com/some/long/path" }
```

Ошибки:
- `400 Bad Request` — невалидный короткий код (не проходит валидацию `alphanum,max=10`).
- `404 Not Found` — короткий код не найден.
- `500 Internal Server Error` — внутренняя ошибка.

## Хранилища

Выбор хранилища задаётся переменной окружения `STORAGE_KIND`:

- `memory` (по умолчанию) — in-memory map, потокобезопасный. Данные теряются при рестарте. Подходит для локальной разработки и тестов.
- `postgres` — PostgreSQL через `pgx/v5`. Требуется DSN в `STORAGE_DSN`.

Схема таблицы для PostgreSQL:

```sql
CREATE TABLE urls (
    short_url    TEXT PRIMARY KEY,
    original_url TEXT NOT NULL UNIQUE
);
```

Уникальный индекс на `original_url` обеспечивает идемпотентность; нарушение уникальности (`SQLSTATE 23505`) преобразуется в доменную ошибку `ErrAlreadyExists`.

## Запуск

### Требования

- Go 1.25+ (см. `go.mod`)
- Docker и Docker Compose — если нужен PostgreSQL

### Локально с in-memory хранилищем

```sh
go run ./cmd/app
```

Сервис стартует на порту `8080` с `STORAGE_KIND=memory` по умолчанию.

### Локально с PostgreSQL

Поднять только базу через docker compose:

```sh
docker compose up -d postgres
```

Применить миграцию (создать таблицу `urls`):

```sh
docker exec -i $(docker compose ps -q postgres) \
    psql -U shortener -d shortener -c \
    "CREATE TABLE IF NOT EXISTS urls (short_url TEXT PRIMARY KEY, original_url TEXT NOT NULL UNIQUE);"
```

Запустить приложение:

```sh
STORAGE_KIND=postgres \
STORAGE_DSN="postgres://shortener:shortener@localhost:5432/shortener?sslmode=disable" \
    go run ./cmd/app
```

### Полностью в Docker

```sh
docker compose up --build
```

Поднимется PostgreSQL и приложение, приложение будет доступно на `http://localhost:8080`.

## Конфигурация

Все параметры задаются через переменные окружения. Теги по умолчанию заданы в `config.Config` и `httpserver.Config`.

### Хранилище

| Переменная     | Назначение                          | Default  |
|----------------|-------------------------------------|----------|
| `STORAGE_KIND` | `memory` или `postgres`             | `memory` |
| `STORAGE_DSN`  | DSN для PostgreSQL (только `pgx/v5`) | —        |

### HTTP-сервер

| Переменная                  | Назначение                       | Default |
|-----------------------------|----------------------------------|---------|
| `HTTP_PORT`                 | порт                             | `8080`  |
| `HTTP_READ_HEADER_TIMEOUT`  | таймаут чтения заголовков        | `5s`    |
| `HTTP_READ_TIMEOUT`         | таймаут чтения запроса           | `10s`   |
| `HTTP_WRITE_TIMEOUT`        | таймаут записи ответа            | `10s`   |
| `HTTP_IDLE_TIMEOUT`         | keep-alive idle                  | `60s`   |

## Примеры использования

```sh
# создать короткую ссылку
curl -X POST http://localhost:8080/shorten \
    -H "Content-Type: application/json" \
    -d '{"url":"https://github.com/ogorodnikovD/go-url-shortener"}'
# {"short_url":"aB3kZ_pq91"}

# получить оригинал
curl http://localhost:8080/aB3kZ_pq91
# {"original_url":"https://github.com/ogorodnikovD/go-url-shortener"}
```

## Тесты

Покрыты все слои: domain (валидация и нормализация URL), usecase (логика создания/получения с моками репозитория), controller (HTTP-хендлеры), repository (in-memory).

```sh
go test ./...
```

## Стек

- `net/http` (стандартный роутер с pattern matching из Go 1.22)
- `log/slog` — структурированное логирование 5xx-ошибок
- `github.com/jackc/pgx/v5` — драйвер PostgreSQL
- `github.com/go-playground/validator/v10` — валидация структур
- `crypto/rand` — криптостойкая генерация коротких кодов
