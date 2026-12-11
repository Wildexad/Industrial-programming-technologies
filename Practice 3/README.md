# Практическое занятие №3 — HTTP-сервер на net/http (GET/POST)

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26  
**Дисциплина:** Технологии индустриального программирования  
**Преподаватель:** Адышкин Сергей Сергеевич  
**Семестр:** 1 семестр, 2025–2026 гг.

Отчёт: [Отчёт_ПЗ3_HTTP-сервер_net-http.docx](Отчёт_ПЗ3_HTTP-сервер_net-http.docx)

Учебный REST API для управления задачами на стандартной библиотеке `net/http` без сторонних фреймворков: маршрутизация через `http.ServeMux`, обработка GET/POST/PATCH/DELETE, query- и path-параметры, JSON-тела, единый helper для ответов и ошибок, middleware-логирование и CORS.

## Структура

```
pz3-http/  (корень репозитория в ветке Practice-3)
  cmd/server/main.go        # точка входа: маршруты, запуск, graceful shutdown
  internal/api/handlers.go  # обработчики (GET/POST/PATCH/DELETE)
  internal/api/middleware.go # Logging, CORS
  internal/api/responses.go # единые JSON-ответы и ошибки, PORT
  internal/storage/memory.go # in-memory хранилище задач (sync.RWMutex)
  go.mod
```

## Запуск

```bash
go run ./cmd/server            # порт по умолчанию 8080
PORT=9090 go run ./cmd/server  # свой порт (переменная окружения PORT)
```

Сборка бинарника (Windows):

```powershell
go build -o .\bin\server.exe .\cmd\server
.\bin\server.exe
```

## Маршруты

| Метод | Путь | Ответ |
|-------|------|-------|
| GET | `/health` | `{"status":"ok"}` |
| GET | `/tasks?q=text` | список задач, фильтр по подстроке |
| POST | `/tasks` | 201 + задача (`{"title":"..."}`) |
| GET | `/tasks/{id}` | одна задача или 404 |
| PATCH | `/tasks/{id}` | отметка `done` (`{"done":true}`) |
| DELETE | `/tasks/{id}` | 204 без тела |

Валидация title: 3–140 символов, иначе 422; пустой title — 400. Ошибки — в едином формате `{"error":"..."}`.

Тестовые запросы: [requests.md](requests.md). Скрипты сборки/запуска: [Makefile](Makefile) / [tasks.ps1](tasks.ps1).

## Скриншоты

Реальные снимки окна терминала с результатами работы сервера:

### 1. Запуск сервера и журнал middleware-логирования

![Запуск сервера](screenshots/01_server_start.png)

*Рисунок 1 — запуск сервера на :8080, журнал запросов (метод, путь, статус, время)*

### 2. Успешные запросы

![Успешные запросы](screenshots/02_requests_ok.png)

*Рисунок 2 — GET /health → 200, POST /tasks → 201 Created (кириллица в title), GET /tasks → список задач*

### 3. Обработка ошибок и дополнительные методы

![Ошибки, PATCH и DELETE](screenshots/03_errors_patch_delete.png)

*Рисунок 3 — GET /tasks/abc → 400, GET /tasks/9999 → 404, POST без title → 400, PATCH → 200, DELETE → 204*

Отчёт с теми же скриншотами: [Отчёт_ПЗ3_HTTP-сервер_net-http.docx](Отчёт_ПЗ3_HTTP-сервер_net-http.docx)
