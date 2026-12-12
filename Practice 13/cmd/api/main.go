package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/pprof"

	"example.com/pprof-lab/internal/work"
)

func fmtInt(v int) string { return fmt.Sprintf("%d\n", v) }

func main() {
	mux := http.NewServeMux()

	// Эндпоинт, вызывающий “тяжёлую” работу (рекурсивный Фибоначчи).
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("Fib(38)")()
		n := 38
		res := work.Fib(n)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(fmtInt(res)))
	})

	// pprof маршруты (регистрируются вручную на chi роутере)
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.Handle("/debug/pprof/heap", pprof.Handler("heap"))
	mux.Handle("/debug/pprof/block", pprof.Handler("block"))
	mux.Handle("/debug/pprof/mutex", pprof.Handler("mutex"))

	log.Println("Server on :8080; pprof on /debug/pprof/")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
