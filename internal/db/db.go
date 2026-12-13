// Package db owns the SQLite database: connection, schema and all SQL queries.
package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// DB wraps the connection pool so that only this package can run SQL.
type DB struct {
	conn *sql.DB
}

// Category is a topic that posts can be tagged with.
type Category struct {
	ID   int64
	Name string
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            TEXT PRIMARY KEY,
	email         TEXT NOT NULL UNIQUE COLLATE NOCASE,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
	id         TEXT PRIMARY KEY,
	user_id    TEXT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
	expires_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS posts (
	id         INTEGER PRIMARY KEY,
	user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	title      TEXT NOT NULL CHECK (length(trim(title)) > 0),
	content    TEXT NOT NULL CHECK (length(trim(content)) > 0),
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS post_categories (
	post_id     INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
	category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
	PRIMARY KEY (post_id, category_id)
);

CREATE TABLE IF NOT EXISTS comments (
	id         INTEGER PRIMARY KEY,
	post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
	user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	content    TEXT NOT NULL CHECK (length(trim(content)) > 0),
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS post_reactions (
	user_id TEXT    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
	value   INTEGER NOT NULL CHECK (value IN (1, -1)),
	PRIMARY KEY (user_id, post_id)
);

CREATE TABLE IF NOT EXISTS comment_reactions (
	user_id    TEXT    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	comment_id INTEGER NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
	value      INTEGER NOT NULL CHECK (value IN (1, -1)),
	PRIMARY KEY (user_id, comment_id)
);

CREATE INDEX IF NOT EXISTS idx_posts_user      ON posts(user_id);
CREATE INDEX IF NOT EXISTS idx_posts_created   ON posts(created_at);
CREATE INDEX IF NOT EXISTS idx_comments_post   ON comments(post_id);
CREATE INDEX IF NOT EXISTS idx_post_cat_cat    ON post_categories(category_id);
CREATE INDEX IF NOT EXISTS idx_post_react_post ON post_reactions(post_id);
CREATE INDEX IF NOT EXISTS idx_comments_user          ON comments(user_id);
CREATE INDEX IF NOT EXISTS idx_comment_react_comment  ON comment_reactions(comment_id);
`

const seedCategories = `
INSERT OR IGNORE INTO categories (name)
VALUES ('Go'), ('Web'), ('Databases'), ('DevOps'), ('Off-topic');
`

// Open opens (or creates) the SQLite file at path and makes sure the schema exists.
func Open(path string) (*DB, error) {
	dsn := fmt.Sprintf("file:%s?_foreign_keys=on&_busy_timeout=5000", path)

	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("connect db: %w", err)
	}

	if _, err := conn.Exec(schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}

	if _, err := conn.Exec(seedCategories); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed categories: %w", err)
	}

	return &DB{conn: conn}, nil
}

// Close releases the connection pool.
func (d *DB) Close() error {
	return d.conn.Close()
}

// ListCategories returns all categories in the order they were created.
func (d *DB) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := d.conn.QueryContext(ctx, "SELECT id, name FROM categories ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}

	return categories, nil
}
