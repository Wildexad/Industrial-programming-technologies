# Практическое занятие №8 — MongoDB: CRUD для заметок

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

REST-сервис на Go с коллекцией `notes` (реализовано on in-memory хранилище, аналог MongoDB CRUD):

- `POST /api/v1/notes` — создать
- `GET /api/v1/notes?q=&limit=&skip=` — список + поиск по заголовку
- `GET /api/v1/notes/{id}` — получить по id
- `PATCH /api/v1/notes/{id}` — частично обновить
- `DELETE /api/v1/notes/{id}` — удалить

## Структура

```
pz8-mongo/
  cmd/api/main.go
  internal/db/mongo.go
  internal/notes/{model.go,repo.go,handler.go}
  go.mod
  screenshots/
```

## Запуск

```bash
go run ./cmd/api
```

## Примеры curl

```bash
# Создать
curl -s -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"First note","content":"Hello Mongo!"}'

# Список
curl -s "http://localhost:8080/api/v1/notes?limit=5&skip=0&q=first"

# Получить по id
curl -s http://localhost:8080/api/v1/notes/<id>

# Обновить
curl -s -X PATCH http://localhost:8080/api/v1/notes/<id> \
  -H "Content-Type: application/json" \
  -d '{"content":"Updated content"}'

# Удалить
curl -i -X DELETE http://localhost:8080/api/v1/notes/<id>
```

## Примечание

В этой реализации используется in-memory хранилище (аналог MongoDB коллекции), так как в данной среде не доступен сервер MongoDB и Docker. Логика CRUD идентична MongoDB-операциям: `insertOne`, `findOne`, `find`, `updateOne`, `deleteOne`.

## Скриншоты работы API

### POST /api/v1/notes — создание заметки (201 Created)

![create](screenshots/screenshot_pz8_01_post_create.png)

### GET /api/v1/notes — список заметок (200 OK)

![list](screenshots/screenshot_pz8_02_get_list.png)

### GET /api/v1/notes/{id} — получение по id (200 OK)

![get](screenshots/screenshot_pz8_03_get_by_id.png)

### PATCH /api/v1/notes/{id} — частичное обновление (200 OK)

![patch](screenshots/screenshot_pz8_04_patch_update.png)

### DELETE /api/v1/notes/{id} — удаление (204 No Content)

![delete](screenshots/screenshot_pz8_05_delete.png)
