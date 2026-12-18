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

	dynamic := alice.New(app.sessionManager.LoadAndSave)

	// Register handlers for the application routes.
	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home))
	mux.Handle("GET /snippet/view/{id}", dynamic.ThenFunc(app.snippetView))
	mux.Handle("GET /snippet/create", dynamic.ThenFunc(app.snippetCreate))
	mux.Handle("POST /snippet/create", dynamic.ThenFunc(app.snippetCreatePost))

	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders);

	return standard.Then(mux)
}
