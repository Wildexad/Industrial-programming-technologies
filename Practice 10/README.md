# Практическое занятие №10 — JWT-аутентификация

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

Реализована JWT-аутентификация с HS256, middleware-аутентификация (AuthN) и авторизация (AuthZ, RBAC).

## Эндпоинты

- `POST /api/v1/login` — выдаёт JWT по email+password (публичный)
- `GET /api/v1/me` — профиль пользователя (защищённый, role: user/admin)
- `GET /api/v1/admin/stats` — статистика (только role: admin)

## Структура

```
pz10-auth/
  cmd/server/main.go
  internal/httpapi/router.go
  internal/httpapi/middleware/authn.go
  internal/httpapi/middleware/authz.go
  internal/core/service.go
  internal/core/user.go
  internal/repo/user_mem.go
  internal/platform/jwt/jwt.go
  internal/platform/config/config.go
  go.mod
  screenshots/
```

## Переменные окружения

- `JWT_SECRET` — секретный ключ для подписи JWT (обязательный)
- `JWT_TTL` — время жизни токена (по умолчанию `24h`)
- `APP_PORT` — порт сервера (по умолчанию `8080`)

## Запуск

```bash
export JWT_SECRET="dev-secret"
export JWT_TTL="2h"
export APP_PORT="8080"
go run ./cmd/server
```

## Проверка через curl

```bash
# Вход админа
curl -s -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"Email":"admin@example.com","Password":"secret123"}'

# Профиль (с токеном)
curl -s http://localhost:8080/api/v1/me -H "Authorization: Bearer $TOKEN"

# Админская статистика (админ)
curl -s http://localhost:8080/api/v1/admin/stats -H "Authorization: Bearer $TOKEN"

# Админская статистика (пользователь) → 403
curl -i -s http://localhost:8080/api/v1/admin/stats -H "Authorization: Bearer $USER_TOKEN"

# Вход с неверным паролем → 401
curl -i -s -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"Email":"admin@example.com","Password":"wrong"}'
```

## Скриншоты работы API

### POST /api/v1/login — админ получает JWT (200 OK)

![login](screenshots/screenshot_pz10_01_login_admin.png)

### GET /api/v1/me — профиль админа (200 OK)

![me](screenshots/screenshot_pz10_02_me_admin.png)

### GET /api/v1/admin/stats — админская статистика (200 OK)

![stats](screenshots/screenshot_pz10_03_admin_stats.png)

### GET /api/v1/admin/stats — пользователь получает 403 Forbidden

![403](screenshots/screenshot_pz10_04_admin_403.png)

### POST /api/v1/login — неверный пароль (401 Unauthorized)

![401](screenshots/screenshot_pz10_05_login_401.png)
