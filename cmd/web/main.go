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

	logger.Info("starting server on", "addr", *addr)

	// Start the server and terminate with an error if it cannot run.
	err := http.ListenAndServe(*addr, app.routes())
	logger.Error(err.Error())
	os.Exit(1)
}

