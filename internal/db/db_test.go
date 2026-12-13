package db

import (
	"context"
	"path/filepath"
	"testing"
)

// newTestDB opens a fresh database in a temp dir that is removed after the test.
func newTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestOpenCreatesTables(t *testing.T) {
	d := newTestDB(t)
	tables := []string{"users", "sessions", "categories", "posts",
		"post_categories", "comments", "post_reactions", "comment_reactions"}

	for _, name := range tables {
		var got string
		err := d.conn.QueryRow(
			"SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", name,
		).Scan(&got)
		if err != nil {
			t.Errorf("table %q not found: %v", name, err)
		}
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	for i := 0; i < 2; i++ {
		d, err := Open(path)
		if err != nil {
			t.Fatalf("Open #%d: %v", i+1, err)
		}
		d.Close()
	}

	d := newTestDBAt(t, path)
	var n int
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM categories").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Errorf("categories = %d, want 5", n)
	}
}

func TestConstraints(t *testing.T) {
	d := newTestDB(t)
	mustExec(t, d, "INSERT INTO users (id, email, username, password_hash) VALUES ('u1', 'a@x.com', 'alice', 'h')")
	mustExec(t, d, "INSERT INTO posts (user_id, title, content) VALUES ('u1', 'hi', 'text')")

	tests := []struct {
		name  string
		query string
	}{
		{"duplicate email ignoring case", "INSERT INTO users (id, email, username, password_hash) VALUES ('u2', 'A@X.COM', 'bob', 'h')"},
		{"post by unknown user (FK)", "INSERT INTO posts (user_id, title, content) VALUES ('ghost', 't', 'c')"},
		{"blank title", "INSERT INTO posts (user_id, title, content) VALUES ('u1', '   ', 'c')"},
		{"reaction value out of range", "INSERT INTO post_reactions (user_id, post_id, value) VALUES ('u1', 1, 5)"},
		{"second session for same user", "INSERT INTO sessions (id, user_id, expires_at) VALUES ('s1', 'u1', '2030-01-01'), ('s2', 'u1', '2030-01-01')"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := d.conn.Exec(tt.query); err == nil {
				t.Errorf("expected constraint error, got nil")
			}
		})
	}

	t.Run("like and dislike same post", func(t *testing.T) {
		mustExec(t, d, "INSERT INTO post_reactions (user_id, post_id, value) VALUES ('u1', 1, 1)")
		if _, err := d.conn.Exec("INSERT INTO post_reactions (user_id, post_id, value) VALUES ('u1', 1, -1)"); err == nil {
			t.Error("second reaction on same post must fail")
		}
	})
}

func newTestDBAt(t *testing.T, path string) *DB {
	t.Helper()
	d, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func mustExec(t *testing.T, d *DB, query string) {
	t.Helper()
	if _, err := d.conn.Exec(query); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func TestListCategories(t *testing.T) {
	d := newTestDB(t)

	got, err := d.ListCategories(context.Background())
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("got %d categories, want 5", len(got))
	}
	if got[0].Name != "Go" || got[0].ID == 0 {
		t.Errorf("first category = %+v, want Go with non-zero ID", got[0])
	}
}
