# Практическое занятие №16 — интеграционное тестирование API

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

Интеграционное тестирование REST API на Go с реальной PostgreSQL. Проверяется связка «маршрут → хендлер → сервис → репозиторий → БД».

## Структура

```
pz16-integration/
  cmd/api/main.go
  internal/httpapi/handlers.go
  internal/service/service.go
  internal/repo/postgres.go
  internal/db/migrate.go
  internal/models/note.go
  integration/notes_integration_test.go
  docker-compose.yml
  .env.example
  go.mod
```

## Запуск API

```bash
go run ./cmd/api
```

## Запуск интеграционных тестов (вариант A — локальная PostgreSQL)

```bash
# 1. Убедиться, что PostgreSQL запущена на 5432
# 2. Создать БД: CREATE DATABASE pz16;
# 3. Запустить тесты с DSN:
DATABASE_URL="postgres://postgres:postgres@localhost:5432/pz16?sslmode=disable" go test -v ./integration/...
```

## Вариант B — Docker Compose (файл в репо, запуск вручную)

```bash
docker compose up -d
DATABASE_URL="postgres://postgres:postgres@localhost:5432/pz16?sslmode=disable" go test -v ./integration/...
docker compose down
```

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/notes` | создать (201) |
| GET | `/notes/{id}` | получить (200 / 404) |
| PUT | `/notes/{id}` | обновить (200 / 404) |
| DELETE | `/notes/{id}` | удалить (204 / 404) |
| GET | `/notes` | список (200) |

## Интеграционные тесты

- `TestCreateAndGetNote` — create → get → update → delete → get after delete (проверка кодов 201/200/404/200/204/404)
- `TestListNotes` — создание 3 заметок и получение списка (200, 3 элемента)

## Миграции

Применяются автоматически при старте (`db.MustApplyMigrations`): создаётся таблица `notes` и триггер `set_updated_at`.

Отчёт: `Готовые практики\Чебуреев Pr16\Отчёт_ПЗ16_Интеграционное_тестирование.docx`.
