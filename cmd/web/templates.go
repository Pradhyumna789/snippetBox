package main

import (
	"github.com/Pradhyumna789/snippetBox/internal/models"
	"html/template"
    "path/filepath"
    "time"
    "io/fs"
    "github.com/Pradhyumna789/snippetBox/assets"
)

type templateData struct {
    CurrentYear int
    Snippet     models.Snippet
	Snippets    []models.Snippet
    Form        any
    Flash       string
    IsAuthenticated bool
    CSRFToken       string
}

// A humanDate function which returns a nicely formatted string
// representation of a time.Time value.
func humanDate(t time.Time) string {
    if t.IsZero() {
        return ""
    }

    return t.UTC().Format("02 Jan 2006 at 15:04")
}

// Initialize a template.FuncMap value and store it in a global variable.
var functions = template.FuncMap{
    "humanDate": humanDate,
}

func newTemplateCache() (map[string]*template.Template, error) {
    cache := map[string]*template.Template{}

    pages, err := fs.Glob(assets.Files, "html/pages/*.tmpl.html")
    if err != nil {
        return nil, err
    }

    for _, page := range pages {
        name := filepath.Base(page)

        patterns := []string{
            "html/base.tmpl.html",
            "html/partials/*.tmpl.html",
            page,
        }

        // Use ParseFS() instead of ParseFiles() to parse the template files 
        // from the assets.Files embedded filesystem.
        ts, err := template.New(name).Funcs(functions).ParseFS(assets.Files, patterns...)
        if err != nil {
            return nil, err
        }

        // Add the template set to the map as normal...
        cache[name] = ts
    }

    return cache, nil
}