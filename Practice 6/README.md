# Практическое занятие №6 — ORM (GORM): модели, миграции, связи 1:N и M:N

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

REST-сервис заметок на GORM + PostgreSQL: AutoMigrate создаёт таблицы `users`, `notes`, `tags`
и связующую таблицу `note_tags`; связи 1:N (User → Notes) и M:N (Note ↔ Tags) подгружаются
через `Preload("User").Preload("Tags")`.

## Структура

```
pz6-gorm/
  cmd/server/main.go        # подключение к БД, AutoMigrate, запуск :8080
  internal/db/postgres.go   # GORM-подключение (DSN из DB_DSN), пул соединений
  internal/models/models.go # User, Note, Tag (связи 1:N и many2many:note_tags)
  internal/httpapi/router.go
  internal/httpapi/handlers.go
  go.mod
```

## Запуск

```powershell
# БД: CREATE DATABASE pz6_gorm;
$env:DB_DSN="host=127.0.0.1 user=postgres password=postgres dbname=pz6_gorm port=5432 sslmode=disable"
go run ./cmd/server
```

## Маршруты

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/health` | `{"status":"ok"}` |
| POST | `/users` | создать пользователя `{"name","email"}` → 201 (409 при дубле email) |
| GET | `/users` | список пользователей с их заметками (Preload Notes) |
| POST | `/notes` | создать заметку `{"title","content","userId","tags":[...]}` → 201 с автором и тегами |
| GET | `/notes` | список заметок с автором и тегами |
| GET | `/notes/{id}` | заметка с автором и тегами, 404 если нет |

## Примеры

```bash
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice","email":"alice@example.com"}'
curl -X POST http://localhost:8080/notes -H "Content-Type: application/json" -d '{"title":"Первая заметка","content":"Текст...","userId":1,"tags":["go","gorm"]}'
curl http://localhost:8080/notes/1
```

## Скриншоты

### Запуск сервера

![server](screenshots/screenshot_pz6_01_server_start.png)

### POST /users — создание пользователя

![create user](screenshots/screenshot_pz6_02_curl_create_user.png)

### POST /notes — создание заметки с тегами

![create note](screenshots/screenshot_pz6_03_curl_create_note.png)

### GET /notes/1 — получение заметки с автором и тегами

![get note](screenshots/screenshot_pz6_04_curl_get_note.png)

### psql: схема БД (`\dt` и `\d note_tags`)

![schema](screenshots/screenshot_pz6_05_psql_schema.png)
