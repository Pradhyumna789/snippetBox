package main

import (
	"log"
	"net/http"
	"flag"
)

func main() {
	// Allow the HTTP address to be overridden when starting the server.
	addr := flag.String("addr", ":4000", "HTTP network address")
	flag.Parse()

	// Create a request multiplexer to route incoming HTTP requests.
	mux := http.NewServeMux()

	// Serve files from assets/static. Strip the /static URL prefix so that
	// the remaining path matches the file structure on disk.
	fileServer := http.FileServer(http.Dir("/home/shocker/code/snippetBox/assets/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	// Register handlers for the application routes.
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	mux.HandleFunc("GET /snippet/create", snippetCreate)
	mux.HandleFunc("POST /snippet/create", snippetCreatePost)

	log.Printf("starting server on %s", *addr)

	// Start the server and terminate with an error if it cannot run.
	err := http.ListenAndServe(*addr, mux)
	log.Fatal(err)
}
