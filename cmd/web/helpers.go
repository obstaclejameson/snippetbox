package main

import (
	"net/http"
	"runtime/debug"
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
func (app *application) clentError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}
