package platform

import (
	"html/template"
	"net/http"

	"vulnotp/web"
)

type renderer struct{ t *template.Template }

func newRenderer() (*renderer, error) {
	t, err := template.ParseFS(web.Templates(), "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &renderer{t: t}, nil
}

// view is the data passed to every template.
type view struct {
	Title  string
	Player *Player
	Flash  string
	D      map[string]any
}

func (rn *renderer) render(w http.ResponseWriter, name string, v view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := rn.t.ExecuteTemplate(w, name, v); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}
