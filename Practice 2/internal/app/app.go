package app

import (
	"fmt"
	"net/http"

	"github.com/Wildexad/myapp/internal/app/handlers"
	"github.com/Wildexad/myapp/utils"
)

// Run создаёт маршруты и запускает HTTP-сервер.
func Run() {
	mux := http.NewServeMux()

	// Корневой маршрут
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		utils.LogRequest(r)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "Hello, Go project structure!")
	})

	// JSON-ручка /ping; Упр. C: обработчик вынесен в internal/app/handlers
	mux.HandleFunc("/ping", handlers.Ping)

	// Упр. B: маршрут с ошибкой в едином JSON-формате
	mux.HandleFunc("/fail", func(w http.ResponseWriter, r *http.Request) {
		utils.LogRequest(r)
		utils.WriteErr(w, http.StatusBadRequest, "bad_request_example")
	})

	// Упр. A: middleware с request-id
	handler := withRequestID(mux)

	utils.LogInfo("Server is starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		utils.LogError("server error: " + err.Error())
	}
}

// withRequestID берёт X-Request-Id из заголовка запроса, а если его нет —
// генерирует свой, и прокидывает id в ответ (Упр. A).
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = utils.NewID16()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r)
	})
}
