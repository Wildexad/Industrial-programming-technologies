# Практическое занятие №15 — Unit-тестирование (testing, testify)

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

Unit-тесты на Go: табличные тесты, `t.Run`, проверка ошибок, testify (assert/require), тестирование сервиса с даблом репозитория, покрытие кода.

## Структура

```
pz15-tests/
  internal/mathx/
    mathx.go          # Sum, Divide
    mathx_test.go     # табличные тесты, проверка ошибок (testing + testify)
  internal/stringsx/
    stringsx.go       # Clip
    stringsx_test.go  # t.Run, граничные случаи
  internal/service/
    repo.go           # интерфейс UserRepo
    service.go        # Service с FindIDByEmail
    service_test.go   // тест с stubRepo (изоляция от БД)
  go.mod
  go.sum
```

## Запуск тестов

```bash
# Все тесты
go test ./...

# Подробный вывод
go test -v ./...

# Покрытие кода
go test -cover ./...

# HTML-отчёт покрытия
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Бенчмарк (опционально)
go test -bench=. ./internal/mathx/
```

## Ожидаемый результат

```
ok  	example.com/pz15-tests/internal/mathx	0.001s	coverage: 100.0% of statements
ok  	example.com/pz15-tests/internal/stringsx	0.001s	coverage: 100.0% of statements
ok  	example.com/pz15-tests/internal/service	0.001s	coverage: 100.0% of statements
```
