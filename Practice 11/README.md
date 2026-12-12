# Практическое занятие №11 — REST API для заметок

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

REST-сервис для заметок на Go со слоистой архитектурой (handler → service → repository). In-memory хранилище.

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/v1/notes` | Создать заметку (201) |
| GET | `/api/v1/notes` | Список заметок (200) |
| GET | `/api/v1/notes/{id}` | Получить по id (200) |
| PATCH | `/api/v1/notes/{id}` | Частично обновить (200) |
| DELETE | `/api/v1/notes/{id}` | Удалить (204) |

## Структура

```
notes-api/
  cmd/api/main.go
  internal/http/router.go
  internal/http/handlers/notes.go
  internal/core/note.go
  internal/core/service/note_service.go
  internal/repo/note_mem.go
  api/openapi.yaml
  go.mod
  screenshots/
```

## Запуск

```bash
go run ./cmd/api
```

## Проверка через curl

```bash
# Создать
curl -X POST http://localhost:8080/api/v1/notes -H "Content-Type: application/json" -d '{"title":"Первая заметка","content":"Это тест"}'

# Список
curl http://localhost:8080/api/v1/notes

# Получить по id
curl http://localhost:8080/api/v1/notes/1

# Обновить
curl -X PATCH http://localhost:8080/api/v1/notes/1 -H "Content-Type: application/json" -d '{"title":"Обновлённая"}'

# Удалить
curl -i -X DELETE http://localhost:8080/api/v1/notes/1
```

## Скриншоты работы API

### POST /api/v1/notes — создание заметки (201 Created)

![create](screenshots/screenshot_pz11_01_create.png)

### GET /api/v1/notes — список заметок (200 OK)

![list](screenshots/screenshot_pz11_02_list.png)

### GET /api/v1/notes/{id} — получение по id (200 OK)

![get](screenshots/screenshot_pz11_03_get.png)

### PATCH /api/v1/notes/{id} — частичное обновление (200 OK)

![patch](screenshots/screenshot_pz11_04_patch.png)

### DELETE /api/v1/notes/{id} — удаление (204 No Content)

![delete](screenshots/screenshot_pz11_05_delete.png)

### GET /api/v1/notes/{id} после удаления — 404 Not Found

![404](screenshots/screenshot_pz11_06_get_404.png)
