package main

import (
	"net/http"
	"github.com/justinas/alice"
)

func (app *application) routes() http.Handler {
	// Create a request multiplexer to route incoming HTTP requests.
	mux := http.NewServeMux() 

	// Serve files from assets/static. Strip the /static URL prefix so that
	// the remaining path matches the file structure on disk.
	fileServer := http.FileServer(http.Dir("/home/shocker/code/snippetBox/assets/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	// Register handlers for the application routes.
	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /snippet/view/{id}", app.snippetView)
	mux.HandleFunc("GET /snippet/create", app.snippetCreate)
	mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders);

	return standard.Then(mux)
}
