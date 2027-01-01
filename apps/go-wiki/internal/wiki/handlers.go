package wiki

import (
	"html/template"
	"net/http"
	"regexp"
	"sort"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

var validPath = regexp.MustCompile("^/(edit|save|view)/([a-zA-Z0-9]+)$")

var templates *template.Template

func InitTemplates(t *template.Template) {
	templates = t
}

func makeHandler(fn func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := validPath.FindStringSubmatch(r.URL.Path)
		if m == nil {
			http.NotFound(w, r)
			return
		}
		fn(w, r, m[2])
	}
}

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	if templates == nil {
		http.Error(w, "templates not initialized", http.StatusInternalServerError)
		return
	}
	err := templates.ExecuteTemplate(w, tmpl+".html", p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func ViewHandler(w http.ResponseWriter, r *http.Request, title string) {
	ctx, span := otel.Tracer("gowiki").Start(r.Context(), "wiki.view")
	defer span.End()
	span.SetAttributes(attribute.String("page.title", title))
	p, err := LoadPage(ctx, title)
	if err != nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}
	renderTemplate(w, "view", p)
}

func EditHandler(w http.ResponseWriter, r *http.Request, title string) {
	ctx, span := otel.Tracer("gowiki").Start(r.Context(), "wiki.edit")
	defer span.End()
	span.SetAttributes(attribute.String("page.title", title))
	p, err := LoadPage(ctx, title)
	if err != nil {
		p = &Page{Title: title}
	}
	renderTemplate(w, "edit", p)
}

func SaveHandler(w http.ResponseWriter, r *http.Request, title string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx, span := otel.Tracer("gowiki").Start(r.Context(), "wiki.save")
	defer span.End()
	span.SetAttributes(attribute.String("page.title", title))
	body := r.FormValue("body")
	p := &Page{Title: title, Body: []byte(body)}
	if err := p.Save(ctx); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	ctx, span := otel.Tracer("gowiki").Start(r.Context(), "wiki.index")
	defer span.End()
	titles, err := ListPages(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sort.Strings(titles)
	if templates == nil {
		http.Error(w, "templates not initialized", http.StatusInternalServerError)
		return
	}
	err = templates.ExecuteTemplate(w, "index.html", titles)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ValidTitle matches allowed page titles (alphanumeric only).
var ValidTitle = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

func NewFormHandler(w http.ResponseWriter, r *http.Request) {
	_, span := otel.Tracer("gowiki").Start(r.Context(), "wiki.new")
	defer span.End()
	if r.Method == http.MethodPost {
		title := r.FormValue("title")
		if title == "" || !ValidTitle.MatchString(title) {
			http.Error(w, "invalid page name (use only letters and numbers)", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}
	if templates == nil {
		http.Error(w, "templates not initialized", http.StatusInternalServerError)
		return
	}
	_ = templates.ExecuteTemplate(w, "new.html", nil)
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", IndexHandler)
	mux.HandleFunc("/new", NewFormHandler)
	mux.HandleFunc("/view/", makeHandler(ViewHandler))
	mux.HandleFunc("/edit/", makeHandler(EditHandler))
	mux.HandleFunc("/save/", makeHandler(SaveHandler))
}
