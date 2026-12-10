# helloapi — минимальный HTTP-сервис на Go

Учебный проект (Практическое занятие №1, дисциплина «Технологии индустриального программирования»):
минимальный HTTP-сервис на стандартной библиотеке `net/http` с внешним зависимостями
[`github.com/google/uuid`](https://github.com/google/uuid) для генерации UUID.

## Требования

- Go 1.22+ (проверено на go1.27.4)
- Git

## Структура проекта

```
helloapi/
  cmd/
    server/
      main.go      # точка входа: HTTP-сервер
  go.mod           # паспорт модуля (имя и зависимости)
  go.sum           # фиксация точных версий зависимостей
  helloapi.exe     # собранный бинарник (не коммитится)
  README.md
```

## Запуск

```powershell
# из корня проекта
 go run ./cmd/server
```

В логе появится `Starting on :8080 ...`.

## Сборка бинарника

```powershell
go build -o helloapi.exe ./cmd/server
.\helloapi.exe
```

## Эндпоинты

| Метод | Путь     | Ответ |
|-------|----------|-------|
| GET   | `/hello` | текст `Hello, world!` |
| GET   | `/user`  | JSON с реальным UUID |
| GET   | `/health`| JSON `{"status":"ok","time":"<RFC3339>"}` |

### Примеры запросов

```powershell
curl http://localhost:8080/hello
# Hello, world!

curl http://localhost:8080/user
# {"id":"3f1c1c5c-9a1b-4a6a-8a26-7b3f2f7d8b0b","name":"Gopher"}

curl http://localhost:8080/health
# {"status":"ok","time":"2026-12-10T23:25:39+03:00"}
```

## Конфигурация

Порт настраивается переменной окружения `APP_PORT` (по умолчанию `8080`):

```powershell
$env:APP_PORT="8081"
go run ./cmd/server
# сервер слушает :8081
```

## Зависимости

```powershell
go get github.com/google/uuid@latest
go mod tidy
```

UUID используется в обработчике `/user` (`uuid.NewString()`); точные версии зафиксированы в `go.sum`.

## Проверки качества

```powershell
go fmt ./...
go vet ./...
```

## Скриншоты выполнения

Проверка версий окружения (введены команды `go version` и `git --version`):

![Проверка версий](screenshots/01_go_version_git_version.png)

Запуск сервера (введена команда `helloapi.exe`, в логе старт и обработка запросов):

![Запуск сервера](screenshots/02_server_start.png)

Проверка эндпоинтов через curl (`/hello`, `/user`, `/health` — все 200 OK):

![Проверка эндпоинтов](screenshots/03_curl_hello_user_health.png)
