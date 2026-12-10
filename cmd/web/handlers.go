package main

import (
	"errors"
	"strconv"
	"fmt"
	// "html/template"
	"net/http"
	"github.com/Pradhyumna789/snippetBox/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")

	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	for _, snippet := range snippets {
		fmt.Fprintf(w, "%+v\n", snippet)
	}

	// files := []string{
	// 	"/home/shocker/code/snippetBox/assets/html/pages/base.tmpl.html",
	// 	"/home/shocker/code/snippetBox/assets/html/pages/home.tmpl.html",
	// 	"/home/shocker/code/snippetBox/assets/html/pages/partials/nav.tmpl.html",
	// }

	// ts, err := template.ParseFiles(files...)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// 	return
	// }

	// err = ts.ExecuteTemplate(w, "base", nil)
	// if err != nil {
	// 	app.serverError(w, r, err)
	// }
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id")) 
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	s, err := app.snippets.Get(id)
	if err != nil {
		switch {
			case errors.Is(err, models.ErrNoRecord):
				http.NotFound(w, r)
			default:
				app.serverError(w, r, err)
		}
	}

	fmt.Fprintf(w, "%+v", s)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a form for creating a new snippet"))
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	// w.Header().Add("Server", "Go")
	// w.WriteHeader(http.StatusCreated)
	// w.Write([]byte("Saving a new snippet"))

	title := "O snail"
    content := "O snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n– Kobayashi Issa"
    expires := 7

	id, err := app.snippets.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}