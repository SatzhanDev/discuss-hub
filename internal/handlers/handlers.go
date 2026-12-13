// Package handlers is the HTTP layer: routing, reading requests and rendering pages and errors.
package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"discuss-hub/internal/db"
)

// Handler holds everything the HTTP handlers depend on.
type Handler struct {
	db        *db.DB
	templates map[string]*template.Template
	staticDir string
	mux       *http.ServeMux
}

// New loads the templates, registers the routes and returns the app ready to serve.
func New(database *db.DB, templatesDir, staticDir string) (http.Handler, error) {
	templates, err := loadTemplates(templatesDir)
	if err != nil {
		return nil, err
	}

	h := &Handler{
		db:        database,
		templates: templates,
		staticDir: staticDir,
		mux:       http.NewServeMux(),
	}
	h.routes()

	return logRequests(h.recoverPanic(h.mux)), nil
}

func (h *Handler) routes() {
	h.mux.HandleFunc("GET /{$}", h.index)
	h.mux.Handle("GET /static/", h.static())
	h.mux.HandleFunc("/", h.fallback)
}

type indexData struct {
	pageData
	Categories []db.Category
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	categories, err := h.db.ListCategories(r.Context())
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.render(w, http.StatusOK, "index.html", indexData{
		pageData:   h.page(r),
		Categories: categories,
	})
}

// static serves files from staticDir under /static/, without directory listings.
func (h *Handler) static() http.Handler {
	files := http.StripPrefix("/static/", http.FileServer(http.Dir(h.staticDir)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			h.renderError(w, r, http.StatusNotFound, "")
			return
		}
		files.ServeHTTP(w, r)
	})
}

// fallback receives every request that no other route matched
// and decides whether it is 404 (unknown path) or 405 (known path, wrong method).
func (h *Handler) fallback(w http.ResponseWriter, r *http.Request) {
	var allowed []string
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		probe := r.Clone(r.Context())
		probe.Method = method
		if _, pattern := h.mux.Handler(probe); pattern != "/" {
			allowed = append(allowed, method)
		}
	}

	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		h.renderError(w, r, http.StatusMethodNotAllowed, "")
		return
	}
	h.renderError(w, r, http.StatusNotFound, "")
}
