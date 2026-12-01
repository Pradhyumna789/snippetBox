package main

import (
	"os"
	"log/slog"
	"net/http"
	"flag"
)

type application struct {
	logger *slog.Logger
}

func main() {
	// Allow the HTTP address to be overridden when starting the server.
	addr := flag.String("addr", ":4000", "HTTP network address")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := &application{
		logger: logger,
	}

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

	logger.Info("starting server on", "addr", *addr)

	// Start the server and terminate with an error if it cannot run.
	err := http.ListenAndServe(*addr, mux)
	logger.Error(err.Error())
	os.Exit(1)
}

