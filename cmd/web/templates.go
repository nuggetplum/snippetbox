package main

import (
	"html/template"
	"path/filepath"

	"github.com/nuggetplum/snippetbox2/internal/models"
)

type templateData struct {
	Snippet     *models.Snippet
	Snippets    []*models.Snippet
	CurrentYear int
}

func newTemplateCache() (map[string]*template.Template, error) { //page 144-145

	cache := map[string]*template.Template{}

	pages, err := filepath.Glob("/home/nuggetplum/snippetbox/ui/html/pages/*.html")

	if err != nil {
		return nil, err
	}

	for _, page := range pages {

		name := filepath.Base(page)

		ts, err := template.ParseFiles("/home/nuggetplum/snippetbox/ui/html/base.html")
		if err != nil {
			return nil, err
		}

		ts, err = ts.ParseGlob("/home/nuggetplum/snippetbox/ui/html/partials/*.html")
		if err != nil {
			return nil, err
		}

		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}

		cache[name] = ts

	}
	return cache, nil

}
