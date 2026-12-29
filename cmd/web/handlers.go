package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")

	files := []string{
		"./assets/html/base.html",
		"./assets/html/partials/nav.html",
		"./assets/html/pages/home.html",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.logger.Error(err.Error(), "method", r.Method, "url", r.URL.RequestURI())
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logger.Error(err.Error(), "method", r.Method, "url", r.URL.RequestURI())
		http.Error(w, "Internal Server error", http.StatusInternalServerError)
	}
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	// log.Printf("PathValue: %+v", strings.Split(r.PathValue("id"),"/"))
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	msg := fmt.Sprintf("Display a sepcific snippet for ID %d...", id)
	fmt.Fprint(w, msg)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a form for creting a new snippet"))
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	// w.Header().Add("X-XSS-Protection", "1; mode=block")
	w.Header()["X-XSS-Protection"] = []string{"1; mode=block"}
	w.WriteHeader(http.StatusCreated)
	bytes, _ := w.Write([]byte("Save a new snippet"))
	app.logger.Info("written bytes", "len", bytes)
}
