package main

import (
	"github.com/Pradhyumna789/snippetBox/internal/models"
	"html/template"
    "path/filepath"
    "time"
)

type templateData struct {
    CurrentYear int
    Snippet     models.Snippet
	Snippets    []models.Snippet
    Form        any
    Flash       string
    IsAuthenticated bool
}

// A humanDate function which returns a nicely formatted string
// representation of a time.Time value.
func humanDate(t time.Time) string {
    return t.Format("02 Jan 2006 at 15:04")
}

// Initialize a template.FuncMap value and store it in a global variable.
var functions = template.FuncMap{
    "humanDate": humanDate,
}

func newTemplateCache() (map[string]*template.Template, error) {
    cache := map[string]*template.Template{}

    pages, err := filepath.Glob("/home/shocker/code/snippetBox/assets/html/pages/*.tmpl.html")
    if err != nil {
        return nil, err
    }

    for _, page := range pages {
        name := filepath.Base(page)

        // Parse the base template file into a template set.
        ts, err := template.New(name).Funcs(functions).ParseFiles("/home/shocker/code/snippetBox/assets/html/base.tmpl.html")
        if err != nil {
            return nil, err
        }

        // Call the ParseGlob() method **on this template set** to add any partials.
        ts, err = ts.ParseGlob("/home/shocker/code/snippetBox/assets/html/partials/*.tmpl.html")
        if err != nil {
            return nil, err
        }

        // Call the ParseFiles() method **on this template set** to add the page template.
        ts, err = ts.ParseFiles(page)
        if err != nil {
            return nil, err
        }

        // Add the template set to the map as normal...
        cache[name] = ts
    }

    return cache, nil
}