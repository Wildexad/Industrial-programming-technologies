package integration

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"example.com/pz16-integration/internal/db"
	"example.com/pz16-integration/internal/httpapi"
	"example.com/pz16-integration/internal/repo"
	"example.com/pz16-integration/internal/service"
)

func newServer(t *testing.T, dsn string) *httptest.Server {
	t.Helper()

	dbx, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	db.MustApplyMigrations(dbx)

	t.Cleanup(func() {
		db.TruncateTables(dbx)
		dbx.Close()
	})

	r := chi.NewRouter()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)

	return httptest.NewServer(r)
}

func doRequest(t *testing.T, method, url, body string) (*http.Response, string) {
	t.Helper()
	var r io.Reader = nil
	if body != "" {
		r = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(respBody)
}

func TestCreateAndGetNote(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set (run with DATABASE_URL=postgres://postgres:postgres@localhost:5432/pz16?sslmode=disable)")
	}

	srv := newServer(t, dsn)
	defer srv.Close()

	// 1) Create → 201
	resp, body := doRequest(t, http.MethodPost, srv.URL+"/notes", `{"title":"Hello","content":"World"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: status %d != 201, body: %s", resp.StatusCode, body)
	}
	var created map[string]any
	_ = json.Unmarshal([]byte(body), &created)
	id := int64(created["id"].(float64))
	if id <= 0 {
		t.Fatalf("create: id <= 0: %v", created)
	}

	// 2) Get → 200
	resp, body = doRequest(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, id), "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: status %d != 200, body: %s", resp.StatusCode, body)
	}
	var got map[string]any
	_ = json.Unmarshal([]byte(body), &got)
	if got["title"] != "Hello" || got["content"] != "World" {
		t.Fatalf("get: unexpected content: %v", got)
	}

	// 3) Get missing → 404
	resp, _ = doRequest(t, http.MethodGet, fmt.Sprintf("%s/notes/999999", srv.URL), "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get missing: status %d != 404", resp.StatusCode)
	}

	// 4) Update → 200
	resp, body = doRequest(t, http.MethodPut, fmt.Sprintf("%s/notes/%d", srv.URL, id), `{"title":"Updated","content":"Updated content"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update: status %d != 200, body: %s", resp.StatusCode, body)
	}

	// 5) Delete → 204
	resp, _ = doRequest(t, http.MethodDelete, fmt.Sprintf("%s/notes/%d", srv.URL, id), "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: status %d != 204", resp.StatusCode)
	}

	// 6) Get after delete → 404
	resp, _ = doRequest(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, id), "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete: status %d != 404", resp.StatusCode)
	}

	t.Logf("All integration checks passed for note id=%d", id)
}

func TestListNotes(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set")
	}

	srv := newServer(t, dsn)
	defer srv.Close()

	// Create 3 notes
	for i := 1; i <= 3; i++ {
		body := fmt.Sprintf(`{"title":"Note %d","content":"Content %d"}`, i, i)
		resp, _ := doRequest(t, http.MethodPost, srv.URL+"/notes", body)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create note %d: status %d != 201", i, resp.StatusCode)
		}
	}

	// List → 200 with 3 items
	resp, body := doRequest(t, http.MethodGet, srv.URL+"/notes?limit=100", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list: status %d != 200", resp.StatusCode)
	}
	var list []map[string]any
	_ = json.Unmarshal([]byte(body), &list)
	if len(list) != 3 {
		t.Fatalf("list: expected 3 notes, got %d", len(list))
	}

	t.Logf("List integration check passed: %d notes returned", len(list))
}
