# Практическое занятие №9 — регистрация и вход с bcrypt

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

Минимальный сервис аутентификации с эндпоинтами:

- `POST /auth/register` — регистрация (email + password), bcrypt-хэш, запись в PostgreSQL.
- `POST /auth/login` — проверка email+password, возврат `ok`.

## Структура

```
pz9-auth/
  cmd/api/main.go
  internal/http/handlers/auth.go
  internal/core/user.go
  internal/repo/postgres.go
  internal/repo/user_repo.go
  internal/platform/config/config.go
  go.mod
```

## Переменные окружения

- `DB_DSN` — строка подключения к PostgreSQL
  Пример: `postgres://postgres:postgres@localhost:5432/pz9?sslmode=disable`
- `BCRYPT_COST` — стоимость bcrypt (по умолчанию 12)
- `APP_ADDR` — адрес сервера (по умолчанию `:8080`)

## Запуск

```bash
go run ./cmd/api
```

## Проверка через curl

```bash
# Регистрация (201 Created)
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Повторная регистрация (409 Conflict)
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"AnotherPass"}'

# Вход верный (200 OK)
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Вход неверный (401 Unauthorized)
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"wrong"}'
```

## Безопасность

- Пароли хранятся только как bcrypt-хэши (соль встроена в bcrypt).
- Сообщения об ошибках общие: `invalid_credentials` без уточнений.
- Логи не содержат паролей и хэшей.

## Примечание

В этой реализации используется GORM с AutoMigrate для создания таблицы `users`.
