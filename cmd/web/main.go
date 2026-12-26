package main

import (
	"os"
	"log/slog"
	"net/http"
	"flag"
	"html/template"
	"database/sql"
	"time"
	"crypto/tls"
	"github.com/alexedwards/scs/mysqlstore" 
	"github.com/justinas/nosurf"
    "github.com/alexedwards/scs/v2"         
	"github.com/go-playground/form/v4"
	_"github.com/go-sql-driver/mysql"
	"github.com/Pradhyumna789/snippetBox/internal/models"
)

type application struct {
	logger *slog.Logger
	snippets *models.SnippetModel
	users *models.UserModel
	templateCache map[string]*template.Template
	formDecoder   *form.Decoder
	sessionManager *scs.SessionManager
}

func main() {
	// Allow the HTTP address to be overridden when starting the server.
	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "web:Omvwsuv200319@/snippetbox?parseTime=true", "MySQL data source name")
	flag.Parse()


	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	defer db.Close()

	templateCache, err := newTemplateCache()
    if err != nil {
        logger.Error(err.Error())
        os.Exit(1)
    }

	formDecoder := form.NewDecoder()

	sessionManager := scs.New()
	sessionManager.Store = mysqlstore.New(db)
	sessionManager.Lifetime = 12 * time.Hour
	sessionManager.Cookie.Secure = true

	tlsConfig := &tls.Config {
		MinVersion: tls.VersionTLS13,
	}

	app := &application{
		logger: logger,
		snippets: &models.SnippetModel{DB: db},
		users: &models.UserModel{DB: db},
		templateCache: templateCache,
		formDecoder:   formDecoder,
		sessionManager: sessionManager,
	}

	srv := &http.Server{
		Addr: *addr,
		Handler: app.routes(),
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		TLSConfig: tlsConfig,
	}

	logger.Info("starting server on", "addr", srv.Addr)

	// Start the server and terminate with an error if it cannot run.
	err = srv.ListenAndServeTLS("/home/shocker/code/snippetBox/assets/tls/cert.pem", "/home/shocker/code/snippetBox/assets/tls/key.pem") 
	logger.Error(err.Error())
	os.Exit(1)
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func preventCSRF(next http.Handler) http.Handler {
	csrfHandler := nosurf.New(next)
	csrfHandler.SetBaseCookie(http.Cookie{
		Path: "/",
		HttpOnly: true,
		Secure: true,
	})

	return csrfHandler
}
