package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/nuggetplum/snippetbox2/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		app.notFound(w)
		return
	}

	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplateData(r)
	data.Snippets = snippets

	app.render(w, http.StatusOK, "home.html", data) //page 145

}
func (app *application) timeHandler(w http.ResponseWriter, r *http.Request) {
	tm := time.Now().Format(time.RFC1123)
	w.Write([]byte("The time is: " + tm))
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1 {
		app.notFound(w)
		return

	}
	snippet, err := app.snippets.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}
	//page 129

	data := app.newTemplateData(r)
	data.Snippet = snippet

	app.render(w, http.StatusOK, "view.html", data)
	//

}

// page 105
func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		app.clientError(w, http.StatusMethodNotAllowed) // Use the clientError() helper.
		return
	}
	title := "O snail"
	content := "O snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n– Kobayashi Issa"
	expires := 7

	id, err := app.snippets.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/snippet/view?id=%d", id), http.StatusSeeOther)

	w.Write([]byte("Create a new snippet..."))
}

//prev versions
// for _, snippet := range snippets {
// 	fmt.Fprintf(w, "%+v\n", snippet)
// }

// files := []string{"/home/nuggetplum/snippetbox/ui/html/base.html",
// 	"/home/nuggetplum/snippetbox/ui/html/pages/home.html",
// 	"/home/nuggetplum/snippetbox/ui/html/partials/nav.html"}
// //http template part

// ts, err := template.ParseFiles(files...)
// if err != nil {
// 	app.serverError(w, err)
// 	return
// }

// data := &templateData{
// 	Snippets: snippets,
// }

// err = ts.ExecuteTemplate(w, "base", data)
// if err != nil {
// 	app.serverError(w, err)
// }
// // w.Write([]byte("Hello from Snippetbox"))

//files := []string{
// 	"/home/nuggetplum/snippetbox/ui/html/base.html",
// 	"/home/nuggetplum/snippetbox/ui/html/partials/nav.html",
// 	"/home/nuggetplum/snippetbox/ui/html/pages/view.html",
// }

// ts, err := template.ParseFiles(files...)
// if err != nil {
// 	app.serverError(w, err)
// 	return
// }

// data := &templateData{
// 	Snippet: snippet}
// err = ts.ExecuteTemplate(w, "base", data)
// if err != nil {
// 	app.serverError(w, err)
// 	return
// }

// // w.Write([]byte("Display a specific snippet with id %d...",))
// fmt.Fprintf(w, "%+v", snippet)
