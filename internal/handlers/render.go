package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"discuss-hub/internal/auth"
	"discuss-hub/internal/db"
)

// pageData is embedded in every page's data so the layout can show the current user.
type pageData struct {
	CurrentUser *db.User
}

// page returns the data every page needs: for now, who is logged in (nil for a guest).
func (h *Handler) page(r *http.Request) pageData {
	user, _ := auth.UserFromContext(r.Context())
	return pageData{CurrentUser: user}
}

// loadTemplates parses every page in dir together with layout.html.
// Each page gets its own template set, so their "content" blocks do not overwrite each other.
func loadTemplates(dir string) (map[string]*template.Template, error) {
	pages, err := filepath.Glob(filepath.Join(dir, "*.html"))
	if err != nil {
		return nil, fmt.Errorf("find templates: %w", err)
	}

	layout := filepath.Join(dir, "layout.html")
	templates := make(map[string]*template.Template)

	for _, page := range pages {
		name := filepath.Base(page)
		if name == "layout.html" {
			continue
		}
		t, err := template.ParseFiles(layout, page)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", name, err)
		}
		templates[name] = t
	}

	if _, ok := templates["error.html"]; !ok {
		return nil, fmt.Errorf("templates dir %q: error.html not found", dir)
	}
	return templates, nil
}

// render executes a page into a buffer first, so a template error never sends half a page.
func (h *Handler) render(w http.ResponseWriter, status int, page string, data any) {
	t, ok := h.templates[page]
	if !ok {
		log.Printf("render: template %q not found", page)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("render %s: %v", page, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

type errorData struct {
	pageData
	Status     int
	StatusText string
	Message    string
}

// renderError shows the error page. Use it for 400/401/403/404/405 and always return after it.
func (h *Handler) renderError(w http.ResponseWriter, r *http.Request, status int, message string) {
	h.render(w, status, "error.html", errorData{
		pageData:   h.page(r),
		Status:     status,
		StatusText: http.StatusText(status),
		Message:    message,
	})
}

// serverError logs the real cause and shows the user a generic 500 page.
func (h *Handler) serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("internal error: %v", err)
	h.renderError(w, r, http.StatusInternalServerError, "")
}
