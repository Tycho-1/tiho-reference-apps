// Package render parses the HTML templates and writes a page.
// layout.html defines head and foot, index.html is the page, partials.html
// holds the named pieces those templates call.
package render

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
)

// Renderer executes HTML templates.
type Renderer struct {
	templates *template.Template
}

// New parses every template in templates/.
func New(fsys fs.FS) (*Renderer, error) {
	funcs := template.FuncMap{
		"list": func(items ...string) []string {
			return items
		},
	}

	tmpl, err := template.New("").Funcs(funcs).ParseFS(fsys, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return &Renderer{templates: tmpl}, nil
}

// Page is the title and byline passed into the layout.
type Page struct {
	Title  string
	Author string
}

// Inputs are the five sidebar defaults from the 2016 Shiny app.
type Inputs struct {
	Spot   float64
	Strike float64
	Rate   float64
	Sigma  float64
	Time   float64
}

// IndexData is the option plot page.
type IndexData struct {
	Page
	Defaults Inputs
}

// DefaultInputs are the values the original app opened with.
func DefaultInputs() Inputs {
	return Inputs{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1}
}

// Index writes the option plot page.
func (r *Renderer) Index(w io.Writer, data IndexData) error {
	if err := r.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		return fmt.Errorf("execute template %q: %w", "index.html", err)
	}
	return nil
}
