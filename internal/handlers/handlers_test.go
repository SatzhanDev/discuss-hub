package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"discuss-hub/internal/auth"
	"discuss-hub/internal/db"
)

// newTestApp builds the full app on a temp database, with the real templates and static files.
func newTestApp(t *testing.T) (http.Handler, *db.DB) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	app, err := New(database, "../../templates", "../../static")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app, database
}

func TestRoutes(t *testing.T) {
	app, _ := newTestApp(t)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
		wantAllow  string
	}{
		{"home page lists categories", http.MethodGet, "/", http.StatusOK, "DevOps", ""},
		{"unknown path", http.MethodGet, "/no-such-page", http.StatusNotFound, "Not Found", ""},
		{"wrong method on home", http.MethodPost, "/", http.StatusMethodNotAllowed, "Method Not Allowed", "GET"},
		{"stylesheet", http.MethodGet, "/static/css/style.css", http.StatusOK, "", ""},
		{"missing static file", http.MethodGet, "/static/css/nope.css", http.StatusNotFound, "", ""},
		{"no directory listing", http.MethodGet, "/static/css/", http.StatusNotFound, "Not Found", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			app.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body does not contain %q", tt.wantBody)
			}
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}

func TestDatabaseFailureGives500(t *testing.T) {
	app, database := newTestApp(t)
	database.Close() // simulate a broken database: every query now fails

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Internal Server Error") {
		t.Error("500 page should be rendered from error.html")
	}
}

func TestMissingTemplatesDirFailsFast(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if _, err := New(database, "no-such-dir", "../../static"); err == nil {
		t.Error("New with a missing templates dir must return an error")
	}
}

func TestLayoutShowsCurrentUser(t *testing.T) {
	app, _ := newTestApp(t)

	t.Run("guest sees Login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		if !strings.Contains(rec.Body.String(), "Login") {
			t.Error("guest page has no Login link")
		}
	})

	t.Run("user sees username and Logout", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req = req.WithContext(auth.WithUser(req.Context(), &db.User{ID: "u1", Username: "alice"}))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)

		body := rec.Body.String()
		if !strings.Contains(body, "alice") || !strings.Contains(body, "Logout") {
			t.Error("logged-in page has no username or Logout")
		}
	})
}

func TestRequireAuth(t *testing.T) {
	h := &Handler{}
	protected := h.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("secret"))
	})

	t.Run("guest is redirected to login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		protected(rec, httptest.NewRequest("POST", "/post/create", nil))

		if rec.Code != http.StatusSeeOther {
			t.Errorf("status = %d, want 303", rec.Code)
		}
		if got := rec.Header().Get("Location"); got != "/login" {
			t.Errorf("Location = %q, want /login", got)
		}
	})

	t.Run("user gets through", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/post/create", nil)
		req = req.WithContext(auth.WithUser(req.Context(), &db.User{ID: "u1"}))
		rec := httptest.NewRecorder()
		protected(rec, req)

		if rec.Code != http.StatusOK || rec.Body.String() != "secret" {
			t.Errorf("got %d %q, want 200 \"secret\"", rec.Code, rec.Body.String())
		}
	})
}
