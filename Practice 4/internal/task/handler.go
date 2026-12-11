package task

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// Handler — HTTP-обработчики CRUD для задач.
type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

// Routes собирает маршруты /tasks (монтируются на /api/tasks).
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)          // GET    /api/tasks
	r.Post("/", h.create)       // POST   /api/tasks
	r.Get("/{id}", h.get)       // GET    /api/tasks/{id}
	r.Put("/{id}", h.update)    // PUT    /api/tasks/{id}
	r.Delete("/{id}", h.delete) // DELETE /api/tasks/{id}
	return r
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := h.repo.List()

	// Фильтр по done=true|false (доп. задание 2).
	if s := q.Get("done"); s != "" {
		done, err := strconv.ParseBool(s)
		if err != nil {
			httpError(w, http.StatusBadRequest, "invalid done: use true or false")
			return
		}
		filtered := items[:0]
		for _, t := range items {
			if t.Done == done {
				filtered = append(filtered, t)
			}
		}
		items = filtered
	}

	// Фильтр по подстроке в title (доп. задание: поиск).
	if s := strings.ToLower(q.Get("q")); s != "" {
		filtered := items[:0]
		for _, t := range items {
			if strings.Contains(strings.ToLower(t.Title), s) {
				filtered = append(filtered, t)
			}
		}
		items = filtered
	}

	// Пагинация page/limit (доп. задание 1).
	page, limit := 1, 0
	if s := q.Get("page"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			httpError(w, http.StatusBadRequest, "invalid page: positive integer required")
			return
		}
		page = n
	}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			httpError(w, http.StatusBadRequest, "invalid limit: integer 1..100 required")
			return
		}
		limit = n
	}
	if limit > 0 {
		start := (page - 1) * limit
		if start >= len(items) {
			items = nil
		} else {
			end := start + limit
			if end > len(items) {
				end = len(items)
			}
			items = items[start:end]
		}
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, bad := parseID(w, r)
	if bad {
		return
	}
	t, err := h.repo.Get(id)
	if err != nil {
		httpError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, t)
}

type createReq struct {
	Title string `json:"title"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		httpError(w, http.StatusBadRequest, "invalid json: require non-empty title")
		return
	}
	if msg := validateTitle(req.Title); msg != "" {
		httpError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	t := h.repo.Create(req.Title)
	writeJSON(w, http.StatusCreated, t)
}

type updateReq struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, bad := parseID(w, r)
	if bad {
		return
	}
	var req updateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		httpError(w, http.StatusBadRequest, "invalid json: require non-empty title")
		return
	}
	if msg := validateTitle(req.Title); msg != "" {
		httpError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	t, err := h.repo.Update(id, req.Title, req.Done)
	if err != nil {
		httpError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, bad := parseID(w, r)
	if bad {
		return
	}
	if err := h.repo.Delete(id); err != nil {
		httpError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// helpers

// validateTitle — доп. задание: длина title от 3 до 100 символов.
func validateTitle(title string) string {
	n := len([]rune(title))
	if n < 3 || n > 100 {
		return "invalid title: length must be 3..100 characters"
	}
	return ""
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		httpError(w, http.StatusBadRequest, "invalid id")
		return 0, true
	}
	return id, false
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
