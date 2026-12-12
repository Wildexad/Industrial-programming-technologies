package main

import (
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/go-chi/chi/v5"

	"example.com/pz14-dbopt/internal/db"
	"example.com/pz14-dbopt/internal/notes"
	"example.com/pz14-dbopt/internal/repo"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/pz14?sslmode=disable"
	}

	deps, err := db.Connect(dsn)
	if err != nil {
		log.Fatal("db connect:", err)
	}
	defer deps.Close()

	r := repo.NewRepo(deps)
	h := notes.NewHandler(r)

	mux := chi.NewRouter()
	mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.Mount("/api/v1/notes", h.Routes())

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
