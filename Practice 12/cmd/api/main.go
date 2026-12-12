package main

// Package main Notes API server.
//
// @title           Notes API
// @version         1.0
// @description     Учебный REST API для заметок (CRUD).
// @contact.name    Backend Course
// @contact.email   example@university.ru
// @BasePath        /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <token>

import (
	"log"
	"net/http"

	"example.com/notes-api/internal/core/service"
	"example.com/notes-api/internal/http"
	"example.com/notes-api/internal/http/handlers"
	"example.com/notes-api/internal/repo"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	noteRepo := repo.NewNoteRepoMem()
	noteSvc := service.NewNoteService(noteRepo)
	h := &handlers.Handler{Svc: noteSvc}

	r := httpx.NewRouter(h)

	// Swagger UI
	r.Get("/docs/*", httpSwagger.WrapHandler)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
