# Практическое занятие №5 — подключение к PostgreSQL через database/sql (INSERT, SELECT)

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

Подключение к PostgreSQL через `database/sql` + драйвер `pgx/v5/stdlib`, параметризованные
INSERT/SELECT, пул соединений, context с таймаутами, транзакция (массовая вставка).

## Структура

```
pz5-db/
  main.go          # чтение DSN из .env/DATABASE_URL, демо: вставка, список, FindByID, ListDone
  db.go            # openDB: sql.Open("pgx"), пул, PingContext с таймаутом
  repository.go    # Repo: CreateTask, ListTasks, ListDone, FindByID, CreateMany (транзакция)
  .env             # DATABASE_URL=postgres://postgres:postgres@localhost:5432/todo?sslmode=disable
  go.mod
```

## Запуск

```bash
go run .
```

Ожидаемый вывод: `Connected to PostgreSQL`, `Inserted task id=...`, список задач,
`FindByID(2)`, счётчик невыполненных задач.

## Проверка в psql

```sql
SELECT id, title, done, created_at FROM tasks ORDER BY id;
```
