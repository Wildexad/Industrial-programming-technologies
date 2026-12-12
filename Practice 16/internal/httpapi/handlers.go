package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"example.com/pz16-integration/internal/models"
	"example.com/pz16-integration/internal/service"
)

type Router struct {
	Svc *service.Service
}

func (rt Router) Register(r chi.Router) {
	r.Post("/notes", rt.createNote)
	r.Get("/notes/{id}", rt.getNote)
	r.Put("/notes/{id}", rt.updateNote)
	r.Delete("/notes/{id}", rt.deleteNote)
	r.Get("/notes", rt.listNotes)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (rt Router) createNote(c http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Title == "" {
		writeJSON(c, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	n := models.Note{Title: in.Title, Content: in.Content}
	if err := rt.Svc.Create(r.Context(), &n); err != nil {
		writeJSON(c, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(c, http.StatusCreated, n)
}

func (rt Router) getNote(c http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	n, err := rt.Svc.Get(r.Context(), id)
	if err != nil {
		writeJSON(c, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(c, http.StatusOK, n)
}

func (rt Router) updateNote(c http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(c, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	n, err := rt.Svc.Update(r.Context(), id, in.Title, in.Content)
	if err != nil {
		writeJSON(c, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(c, http.StatusOK, n)
}

func (rt Router) deleteNote(c http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := rt.Svc.Delete(r.Context(), id); err != nil {
		writeJSON(c, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	c.WriteHeader(http.StatusNoContent)
}

func (rt Router) listNotes(c http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	notes, err := rt.Svc.List(r.Context(), limit)
	if err != nil {
		writeJSON(c, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(c, http.StatusOK, notes)
}
