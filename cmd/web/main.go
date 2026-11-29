package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// the file server handler will attach the url path to the folder path
	// http.StripPrefix() will intercept the request, remove the /static prefix from the url path before it reaches the handler
	fileServer := http.FileServer(http.Dir("/home/shocker/code/snippetBox/assets/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	mux.HandleFunc("GET /snippet/create", snippetCreate)
	mux.HandleFunc("POST /snippet/create", snippetCreatePost)

	log.Print("starting server on :4000")
	
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
