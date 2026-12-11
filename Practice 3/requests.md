# Тестовые запросы (ПЗ3)

Сервер: `go run ./cmd/server` (порт 8080, переопределяется переменной окружения PORT).

## 1. GET /health — проверка живости

```bash
curl -i http://localhost:8080/health
```

Ожидаемо: 200 OK, `{"status":"ok"}`.

## 2. POST /tasks — создать задачу

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary @body.json
# body.json: {"title":"Купить молоко"}
```

Ожидаемо: 201 Created, JSON с id и `"done":false`.

## 3. POST /tasks — вторая задача

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary @body.json
# body.json: {"title":"Сделать отчёт по практике"}
```

Ожидаемо: 201 Created.

## 4. GET /tasks — список всех

```bash
curl -i http://localhost:8080/tasks
```

Ожидаемо: 200 OK, массив задач, отсортированный по id.

## 5. GET /tasks?q=... — фильтр по подстроке

```bash
curl -i "http://localhost:8080/tasks?q=%D0%BC%D0%BE%D0%BB%D0%BE%D0%BA%D0%BE"
# q=молоко в URL-кодировке
```

Ожидаемо: 200 OK, только задачи, содержащие подстроку в title (регистронезависимо).

## 6. GET /tasks/1 — одна задача

```bash
curl -i http://localhost:8080/tasks/1
```

Ожидаемо: 200 OK, задача с id=1.

## 7. PATCH /tasks/1 — отметить выполненной (звёздочка)

```bash
curl -i -X PATCH http://localhost:8080/tasks/1 -H "Content-Type: application/json" -d '{"done":true}'
```

Ожидаемо: 200 OK, задача с `"done":true`.

## 8. DELETE /tasks/2 — удалить (звёздочка)

```bash
curl -i -X DELETE http://localhost:8080/tasks/2
```

Ожидаемо: 204 No Content.

## 9. Ошибки

### POST /tasks без title → 400 Bad Request

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{}'
```

Ожидаемо: 400, `{"error":"title is required"}`.

### POST /tasks со слишком коротким title → 422 Unprocessable Entity

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"ab"}'
```

Ожидаемо: 422, `{"error":"title must be at least 3 characters"}`.

### POST /tasks с битым JSON → 400

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{title: 42}'
```

Ожидаемо: 400 Bad Request, `invalid json: ...`.

### GET /tasks/abc — нечисловой id → 400

```bash
curl -i http://localhost:8080/tasks/abc
```

Ожидаемо: 400 Bad Request, `{"error":"invalid id"}`.

### GET /tasks/9999 — несуществующая задача → 404

```bash
curl -i http://localhost:8080/tasks/9999
```

Ожидаемо: 404 Not Found, `{"error":"task not found"}`.

### POST /tasks с неправильным Content-Type → 400

```bash
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: text/plain" -d 'hello'
```

Ожидаемо: 400 Bad Request, `Content-Type must be application/json`.
