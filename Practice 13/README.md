# Практическое занятие №13 — Профилирование Go-приложения (pprof)

**Студент:** Чебуреев Дмитрий Владиславович, группа ЭФМО-02-26
**Дисциплина:** Технологии индустриального программирования, 1 семестр 2025–2026

Мини-сервер на Go с встроенным HTTP-профилировщиком pprof (`net/http/pprof`) и “тяжёлой” функцией Фибоначчи для демонстрации CPU- и Heap-профилей.

## Структура

```
pprof-lab/
  cmd/api/main.go        # HTTP-сервер с /work и /debug/pprof/*
  internal/work/slow.go  # Fib (рекурсивный), FibFast (итеративный), TimeIt
  internal/work/slow_test.go  # бенчмарки BenchmarkFib / BenchmarkFibFast
  go.mod
```

## Запуск

```bash
go run ./cmd/api
```

Сервер слушает на `:8080`, pprof доступен на `http://localhost:8080/debug/pprof/`.

## Эндпоинты

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/work` | вычисляет Fib(38) рекурсивно (CPU-нагрузка) |
| GET | `/debug/pprof/` | индекс профилей |
| GET | `/debug/pprof/profile?seconds=30` | CPU-профиль (30 сек) |
| GET | `/debug/pprof/heap` | Heap-профиль |
| GET | `/debug/pprof/goroutine` | профиль горутин |

## Нагрузка

В другом терминале:
```bash
hey -n 200 -c 8 http://localhost:8080/work
```
или curl в цикле.

## Профили (вет браузере или командой)

```bash
# CPU-профиль 30 секунд
curl http://localhost:8080/debug/pprof/profile?seconds=30 -o cpu.prof

# Анализ
go tool pprof -top cpu.prof
go tool pprof -list Fib cpu.prof

# Веб-интерфейс
go tool pprof -http=:9999 cpu.prof
```

## Бенчмарки (до/после оптимизации)

```bash
go test -bench=. -benchmem ./internal/work/
```

Ожидается: BenchmarkFibFast значительно быстрее BenchmarkFib (итеративный vs рекурсивный).

Отчёт: `Готовые практики\Чебуреев Pr13\Отчёт_ПЗ13_pprof.docx`.
