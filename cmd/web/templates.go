package main

import (
	"html/template"
	"log"
	"path/filepath"
	"time"

	"github.com/obstaclejameson/snippetbox/internal/models"
)

type tempplateData struct {
	CurrentYear int
	Snippet     models.Snippet
	Snippets    []models.Snippet
}

func humanDate(t time.Time) string {
	return t.Format("02 Jan 2006 at 15:04")
}

var functions = template.FuncMap{
	"humanDate": humanDate,
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	// Get the slic of all filepath that matches the pattern
	pages, err := filepath.Glob("./assets/html/pages/*.html")
	if err != nil {
		return nil, err
	}

	log.Printf("Paths: %+v", pages)

	// Loop through the pages filepaths one-by-one
	for _, page := range pages {
		// Exract the file name (ex. home.html) from the filepath
		name := filepath.Base(page)

		// Parse the base template file in the template set.
		ts, err := template.New(name).Funcs(functions).ParseFiles("./assets/html/base.html")
		if err != nil {
			return nil, err
		}
		// Call ParseGlob on the the template set to add any partials
		ts, err = ts.ParseGlob("./assets/html/partials/*.html")
		if err != nil {
			return nil, err
		}

		// Call the Parsefiles() on the template set to add the page template.
		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	return cache, nil
}
