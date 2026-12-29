package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
)

type application struct {
	logger *slog.Logger
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP network address")

	// Need to call flag.Parse() before using addr otherwise it will always be default
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	// logger := log.New(os.Stdout, "[Snippet] ", log.LstdFlags)
	
	app := &application{
		logger: logger,
	}
	
	mux := http.NewServeMux()
	
	fileServer := http.FileServer(http.Dir("./assets/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /snippet/view/{id}", app.snippetView)
	mux.HandleFunc("GET /snippet/create", app.snippetCreate)
	mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)

	logger.Info("Starting server", "addr", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
