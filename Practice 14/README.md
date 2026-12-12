# Практическое занятие №14 — оптимизация запросов к БД, connection pool

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

REST-сервис заметок на Go + PostgreSQL с оптимизацией запросов:
- connection pool (SetMaxOpenConns/SetMaxIdleConns/SetConnMaxLifetime/SetConnMaxIdleTime)
- подготовленные запросы (db.PrepareContext)
- keyset-пагинация (вместо OFFSET)
- батчинг (WHERE id = ANY($1::bigint[]))
- индексы: B-Tree на (created_at, id), GIN на to_tsvector(title)

## Структура

```
pz14-dbopt/
  cmd/api/main.go
  internal/db/postgres.go
  internal/repo/note_repo.go
  internal/notes/handler.go
  internal/model/note.go
  go.mod
  screenshots/
```

## Переменные окружения

- `DATABASE_URL` — строка подключения к PostgreSQL (по умолчанию `postgres://postgres:postgres@localhost:5432/pz14?sslmode=disable`)
- `APP_ADDR` — адрес сервера (по умолчанию `:8080`)

## Запуск

```bash
go run ./cmd/api
```

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/health` | проверка работоспособности |
| POST | `/api/v1/notes` | создать заметку |
| GET | `/api/v1/notes/{id}` | получить по id |
| GET | `/api/v1/notes?limit=&cursor_id=&cursor_created_at=` | keyset-пагинация |
| GET | `/api/v1/notes/batch?ids=1,2,3` | батч-получение по ids |
| PUT | `/api/v1/notes/{id}` | обновить |
| DELETE | `/api/v1/notes/{id}` | удалить |

## SQL индексы (выполнить в psql)

```sql
CREATE TABLE IF NOT EXISTS notes (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notes_title_gin ON notes USING GIN (to_tsvector('simple', title));
CREATE INDEX IF NOT EXISTS idx_notes_created_id ON notes (created_at, id);
```

## Скриншоты работы API

### Запуск сервера

![server](screenshots/screenshot_pz14_01_server_start.png)

### POST /api/v1/notes — создание заметки (201 Created)

![create](screenshots/screenshot_pz14_02_create.png)

### GET /api/v1/notes/{id} — получение по id (200 OK)

![get](screenshots/screenshot_pz14_03_get_by_id.png)

### GET /api/v1/notes — список с keyset-пагинацией (200 OK)

![list](screenshots/screenshot_pz14_04_list.png)

### GET /api/v1/notes/batch — батч-получение (200 OK)

![batch](screenshots/screenshot_pz14_05_batch.png)

### DELETE /api/v1/notes/{id} — удаление (204 No Content)

![delete](screenshots/screenshot_pz14_06_delete.png)

## Настройка connection pool (в коде)

```go
db.SetMaxOpenConns(20)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(30 * time.Minute)
db.SetConnMaxIdleTime(5 * time.Minute)
```

Отчёт по работе: `Готовые практики\Чебуреев Pr14\Отчёт_ПЗ14_Оптимизация_BD_connection_pool.docx`.
