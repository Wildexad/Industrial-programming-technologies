package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"example.com/pz3-http/internal/storage"
)

const (
	minTitleLen = 3
	maxTitleLen = 140
)

// Handlers — HTTP-обработчики, работающие с хранилищем.
type Handlers struct {
	Store *storage.MemoryStore
}

func NewHandlers(store *storage.MemoryStore) *Handlers {
	return &Handlers{Store: store}
}

// ListTasks обрабатывает GET /tasks; поддерживает фильтр ?q=text.
func (h *Handlers) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.Store.List()

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q != "" {
		filtered := make([]*storage.Task, 0, len(tasks))
		for _, t := range tasks {
			if strings.Contains(strings.ToLower(t.Title), strings.ToLower(q)) {
				filtered = append(filtered, t)
			}
		}
		tasks = filtered
	}

	JSON(w, http.StatusOK, tasks)
}

type createTaskRequest struct {
	Title string `json:"title"`
}

// CreateTask обрабатывает POST /tasks: читает JSON-тело, валидирует, создаёт задачу.
func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "application/json") {
		BadRequest(w, "Content-Type must be application/json")
		return
	}

	var req createTaskRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		BadRequest(w, "invalid json: "+err.Error())
		return
	}
	req.Title = strings.TrimSpace(req.Title)

	// Пустой title — это ошибка запроса (400).
	if req.Title == "" {
		BadRequest(w, "title is required")
		return
	}

	// Валидация длины title (звёздочка): 3..140 символов — иначе 422
	if l := len([]rune(req.Title)); l < minTitleLen {
		UnprocessableEntity(w, "title must be at least 3 characters")
		return
	} else if l > maxTitleLen {
		UnprocessableEntity(w, "title must be at most 140 characters")
		return
	}

	t := h.Store.Create(req.Title)
	JSON(w, http.StatusCreated, t)
}

// GetTask обрабатывает GET /tasks/{id} (простой path-парсер без стороннего роутера).
func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTaskID(w, r)
	if !ok {
		return
	}

	t, err := h.Store.Get(id)
	if err != nil {
		respondStoreError(w, err)
		return
	}
	JSON(w, http.StatusOK, t)
}

type updateTaskRequest struct {
	Done bool `json:"done"`
}

// UpdateTask обрабатывает PATCH /tasks/{id} — отметка Done (звёздочка).
func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTaskID(w, r)
	if !ok {
		return
	}

	var req updateTaskRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		BadRequest(w, "invalid json: "+err.Error())
		return
	}

	t, err := h.Store.Update(id, req.Done)
	if err != nil {
		respondStoreError(w, err)
		return
	}
	JSON(w, http.StatusOK, t)
}

// DeleteTask обрабатывает DELETE /tasks/{id} (звёздочка).
func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := parseTaskID(w, r)
	if !ok {
		return
	}

	if err := h.Store.Delete(id); err != nil {
		respondStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseTaskID разбирает путь вида /tasks/{id}; при ошибке сам пишет ответ.
func parseTaskID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 {
		NotFound(w, "invalid path")
		return 0, false
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		BadRequest(w, "invalid id")
		return 0, false
	}
	return id, true
}

// respondStoreError преобразует ошибку хранилища в HTTP-ответ.
func respondStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, storage.ErrNotFound) {
		NotFound(w, "task not found")
		return
	}
	Internal(w, "unexpected error")
}
