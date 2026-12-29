package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "[Snippet] ", log.LstdFlags)
	fileServer := http.FileServer(http.Dir("./assets/static/"))

	mux := http.NewServeMux()
	
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	mux.HandleFunc("GET /snippet/create", snippetCreate)
	mux.HandleFunc("POST /snippet/create", snippetCreatePost(logger))

	logger.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		logger.Println(err.Error())
		os.Exit(1)
	}
}
