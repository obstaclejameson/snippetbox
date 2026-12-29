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

	logger.Info("Starting server", "addr", *addr)
	if err := http.ListenAndServe(*addr, app.routes()); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
