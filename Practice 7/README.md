# Практическое занятие №7 — Redis (set/get, TTL), простой кэш

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

HTTP-сервис поверх Redis через `go-redis/v9`: сохранение ключа со временем жизни (TTL),
чтение, просмотр оставшегося TTL, удаление. Ключ «протухает» автоматически — после истечения
TTL `GET` возвращает ошибку (в нашем API — 404).

## Структура

```
pz7-redis/
  cmd/server/main.go     # ручки /set /get /ttl /del на :8080
  internal/cache/cache.go # обёртка над redis.Client: Set/Get/TTL/Del
  go.mod
```

## Запуск

```bash
docker run --name redis -p 6379:6379 redis   # или локальный redis-server на 6379
go run ./cmd/server
```

## Проверка

```bash
curl "http://localhost:8080/set?key=test&value=hello"   # OK: test=hello (TTL 10s)
curl "http://localhost:8080/get?key=test"               # VALUE: test=hello
curl "http://localhost:8080/ttl?key=test"               # TTL for test: 10s (убывает)
# через 10+ секунд:
curl "http://localhost:8080/get?key=test"               # 404 key not found (expired or missing)
```

## Скриншоты

### Запуск сервера

![server](screenshots/screenshot_pz7_01_server_start.png)

### GET /set?key=test&value=hello

![set](screenshots/screenshot_pz7_02_curl_set.png)

### GET /get?key=test

![get](screenshots/screenshot_pz7_03_curl_get.png)

### GET /ttl?key=test

![ttl](screenshots/screenshot_pz7_04_curl_ttl.png)

### После истечения TTL (10+ секунд)

![expired](screenshots/screenshot_pz7_05_curl_expired.png)
