package notes

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"example.com/pz14-dbopt/internal/repo"
)

type Handler struct {
	repo *repo.Repo
}

func NewHandler(r *repo.Repo) *Handler {
	return &Handler{repo: r}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.create)
	r.Get("/{id}", h.get)
	r.Get("/", h.list)
	r.Get("/batch", h.batch)
	r.Put("/{id}", h.update)
	r.Delete("/{id}", h.del)
	return r
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Title == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid_json_or_title"})
		return
	}
	n, err := h.repo.Create(r.Context(), in.Title, in.Content)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, n)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "bad_id"})
		return
	}
	n, err := h.repo.Get(r.Context(), id)
	if errors.Is(err, repo.ErrNotFound) {
		writeJSON(w, 404, map[string]string{"error": "not_found"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, n)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cursorIDStr := r.URL.Query().Get("cursor_id")
	cursorCreatedAtStr := r.URL.Query().Get("cursor_created_at")

	var cursorID *int64
	var cursorCreatedAt *time.Time
	if cursorIDStr != "" {
		if v, err := strconv.ParseInt(cursorIDStr, 10, 64); err == nil {
			cursorID = &v
		}
	}
	if cursorCreatedAtStr != "" {
		if v, err := time.Parse(time.RFC3339, cursorCreatedAtStr); err == nil {
			cursorCreatedAt = &v
		}
	}

	items, err := h.repo.List(r.Context(), cursorCreatedAt, cursorID, limit)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}

func (h *Handler) batch(w http.ResponseWriter, r *http.Request) {
	idsParam := r.URL.Query().Get("ids")
	if idsParam == "" {
		writeJSON(w, 400, map[string]string{"error": "ids_required"})
		return
	}
	var ids []int64
	for _, part := range splitStr(idsParam, ",") {
		if v, err := strconv.ParseInt(part, 10, 64); err == nil {
			ids = append(ids, v)
		}
	}
	if len(ids) == 0 {
		writeJSON(w, 400, map[string]string{"error": "no_valid_ids"})
		return
	}
	items, err := h.repo.BatchGet(r.Context(), ids)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "bad_id"})
		return
	}
	var in struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_json"})
		return
	}
	title := in.Title
	content := in.Content
	if title == nil && content == nil {
		writeJSON(w, 400, map[string]string{"error": "nothing_to_update"})
		return
	}
	t := ""
	if title != nil {
		t = *title
	}
	c := ""
	if content != nil {
		c = *content
	}
	n, err := h.repo.Update(r.Context(), id, t, c)
	if errors.Is(err, repo.ErrNotFound) {
		writeJSON(w, 404, map[string]string{"error": "not_found"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, n)
}

func (h *Handler) del(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]string{"error": "bad_id"})
		return
	}
	if err := h.repo.Delete(r.Context(), id); errors.Is(err, repo.ErrNotFound) {
		writeJSON(w, 404, map[string]string{"error": "not_found"})
		return
	} else if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(204)
}

func splitStr(s, sep string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == sep[0] {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}
