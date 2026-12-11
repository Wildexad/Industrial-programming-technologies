# Практическое занятие №4 — маршрутизация с chi, CRUD-сервис «Список задач»

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования
**Преподаватель:** Адышкин Сергей Сергеевич
**Семестр:** 1 семестр, 2025–2026 гг.
**Ветка:** `Practice4`

REST API «ToDo» на роутере `github.com/go-chi/chi/v5`: CRUD-операции над задачами,
хранение в памяти с сохранением в JSON-файл, middleware логирования и CORS,
валидация, пагинация, фильтр по `done`, версионирование API.

## Структура

```
pz4-todo/
  go.mod
  go.sum
  main.go                     # сборка приложения: роутер, middleware, запуск :8080
  internal/
    task/
      model.go                # модель Task (id, title, done, created_at, updated_at)
      repo.go                 # in-memory хранилище + сохранение в data/tasks.json
      handler.go              # CRUD-обработчики, валидация, пагинация, фильтр
  pkg/
    middleware/
      logger.go               # логирование метода, пути и времени запроса
      cors.go                 # CORS-заголовки и preflight OPTIONS
```

## Запуск

```bash
go run .            # слушает :8080
go build -o pz4-todo.exe .
```

## Маршруты

| Метод | Путь | Описание | Успешный ответ |
|-------|------|----------|----------------|
| GET | `/health` | проверка живости | `200 OK` |
| GET | `/api/tasks` | список задач (`?done=true|false`, `?page=N&limit=M`) | `200` + массив |
| POST | `/api/tasks` | создать задачу `{"title":"..."}` | `201` + задача |
| GET | `/api/tasks/{id}` | одна задача | `200` + задача |
| PUT | `/api/tasks/{id}` | обновить `{"title":"...","done":true}` | `200` + задача |
| DELETE | `/api/tasks/{id}` | удалить | `204` без тела |
| GET | `/api/v1/tasks...` | то же самое, версия API | как выше |

Ошибки — JSON `{"error":"..."}`: `400` (невалидный id/json/title вне 3–100 символов), `404` (задача не найдена).

## Примеры запросов (curl)

```bash
curl -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" -d '{"title":"Выучить chi"}'
curl http://localhost:8080/api/tasks
curl http://localhost:8080/api/tasks/1
curl -X PUT http://localhost:8080/api/tasks/1 -H "Content-Type: application/json" -d '{"title":"Выучить chi глубже","done":true}'
curl -X DELETE http://localhost:8080/api/tasks/1
curl "http://localhost:8080/api/tasks?done=true"
curl "http://localhost:8080/api/tasks?page=1&limit=10"
curl http://localhost:8080/api/v1/tasks/2
```
