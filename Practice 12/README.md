# Практическое занятие №12 — Swagger/OpenAPI для notes-api

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

REST-сервис для заметок с автогенерацией документации OpenAPI (Swagger) через подход code-first (swaggo/swag + http-swagger).

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/docs/index.html` | Swagger UI |
| GET | `/docs/swagger.json` | Спецификация OpenAPI |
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
  internal/dto/dto.go
  api/openapi.yaml
  docs/{docs.go,swagger.json,swagger.yaml}
  go.mod
  screenshots/
```

## Запуск

```bash
go run ./cmd/api
```

Затем откройте в браузере: `http://localhost:8080/docs/index.html`

## Генерация документации

```bash
go get github.com/swaggo/http-swagger
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs
```

## Проверка через curl

```bash
# Swagger UI
curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/docs/index.html

# Спецификация
curl -s http://localhost:8080/docs/swagger.json

# Создать заметку
curl -X POST http://localhost:8080/api/v1/notes -H "Content-Type: application/json" -d '{"title":"Тест","content":"Контент"}'

# Список
curl http://localhost:8080/api/v1/notes
```

## Скриншоты

### Запуск сервера

![server](screenshots/screenshot_pz12_01_server_start.png)

### Swagger UI доступен (GET /docs/index.html → 200)

![swagger-ui](screenshots/screenshot_pz12_02_swagger_ui.png)

### Спецификация OpenAPI (GET /docs/swagger.json)

![swagger-json](screenshots/screenshot_pz12_03_swagger_json.png)

### POST /api/v1/notes — создание заметки (201 Created)

![create](screenshots/screenshot_pz12_04_create.png)

### GET /api/v1/notes — список заметок (200 OK)

![list](screenshots/screenshot_pz12_05_list.png)
