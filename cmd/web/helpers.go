package main

import (
	"bytes"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"
)

// serverError helper writes a log entry at Error level (including the request
// method and URL as attributes), then sends a generic 500 internal Server Error
// response.
func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
		trace  = string(debug.Stack())
	)
	app.logger.Error(err.Error(), "method", method, "uri", uri, "trace", trace)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

// clentError helper sends a specific status code and corresponding description
// to the user. We'll use this later in the book to send responses like 400 "Bad
// Request" when there's a problem with the request that the user sent.
func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

func (app *application) render(w http.ResponseWriter, r *http.Request, status int, page string, data tempplateData) error {
	// Retrieve the appropriate template set from the cache base on the page
	// name (eg. home.html). If no entry exists in the cache with the name provided
	// then create new error and call the serverError() - created above
	ts, ok := app.templateCache[page]
	if !ok {
		return fmt.Errorf("the template %s does not exist in the cache", page)
	}

	buf := new(bytes.Buffer)

	// Write template first into a buffer, if there's an error return error else wrtie to ResponseWriter
	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		return err
	}

	// Write the provided status code
	w.WriteHeader(status)

	_, err = buf.WriteTo(w)
	return err
}

// newTemplateData returns a templateData struct initialized with the current year.
func (app *application) newTemplateData(r *http.Request) tempplateData {
	return tempplateData{CurrentYear: time.Now().Year()}
}
