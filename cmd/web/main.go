package main

import (
	"flag"
	"log"
	"net/http"
	"os"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP network address")

	// Need to call flag.Parse() before using addr otherwise it will always be default
	flag.Parse()

	logger := log.New(os.Stdout, "[Snippet] ", log.LstdFlags)
	fileServer := http.FileServer(http.Dir("./assets/static/"))

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	mux.HandleFunc("GET /snippet/create", snippetCreate)
	mux.HandleFunc("POST /snippet/create", snippetCreatePost(logger))

	logger.Printf("Starting server on %s\n", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		logger.Println(err.Error())
		os.Exit(1)
	}
}
