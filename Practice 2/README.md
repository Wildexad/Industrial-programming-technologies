# myapp — структура Go-проекта (ПЗ2)

Учебный скелет Go-проекта по практикам сообщества project-layout: входная точка в `cmd/myapp/`, приватная логика в `internal/`, общие утилиты (логгер, JSON-ответы) в `utils/`. Минимальный HTTP-сервер поднимает три ручки: `/` (текст), `/ping` (JSON, обработчик в `internal/app/handlers/`) и `/fail` (единый формат JSON-ошибок); middleware прокидывает заголовок `X-Request-Id`.

## Запуск

```bash
go mod tidy
go run ./cmd/myapp
# или сборка бинарника:
go build -o bin/myapp.exe ./cmd/myapp
.\bin\myapp.exe
```

Проверка:

```bash
curl -i http://localhost:8080/
curl -i http://localhost:8080/ping
curl -i -H "X-Request-Id: demo-123" http://localhost:8080/ping
curl -i http://localhost:8080/fail
```

Сервер слушает :8080 и печатает в терминал лог каждого запроса (время, адрес, метод, путь).
