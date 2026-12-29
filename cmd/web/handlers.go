package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	w.Write([]byte("Hello from Snippetbox"))
}

func snippetView(w http.ResponseWriter, r *http.Request) {
	// log.Printf("PathValue: %+v", strings.Split(r.PathValue("id"),"/"))
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	msg := fmt.Sprintf("Display a sepcific snippet for ID %d...", id)
	fmt.Fprint(w, msg)
}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a form for creting a new snippet"))
}

func snippetCreatePost(logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// w.Header().Add("X-XSS-Protection", "1; mode=block")
		w.Header()["X-XSS-Protection"] = []string{"1; mode=block"}
		w.WriteHeader(http.StatusCreated)
		bytes, _ := w.Write([]byte("Save a new snippet"))
		logger.Printf("written bytes: %d\n", bytes)
	}
}
