# discuss-hub

A server-rendered web forum in Go: users register, write posts with categories,
comment, like and dislike, filter posts, and see a rule-based **insights** page
(keyword sentiment and engagement stats computed from SQLite).

> **Status: work in progress.** The skeleton, database schema and HTTP layer are done.
> The team plan for the remaining features is in [docs/TEAM_PLAN.md](docs/TEAM_PLAN.md).
> This README will be rewritten with full feature and usage docs before submission.

## Tech stack

- Go standard library (`net/http`, `html/template`, `database/sql`)
- SQLite via [`github.com/mattn/go-sqlite3`](https://github.com/mattn/go-sqlite3) (requires CGO)
- No frontend frameworks

## Run locally

Requirements: Go 1.27+, a C compiler (Xcode Command Line Tools on macOS, `gcc` on Linux).

```bash
go run ./cmd/server
```

Open <http://localhost:8080>. Run the server from the project root so it can find
`templates/` and `static/`. The database file `forum.db` is created on first start.

## Tests

```bash
go test ./...
```

## Project structure

```
cmd/server/          entry point: opens the database, builds handlers, starts the server
internal/db/         SQLite connection, schema and all SQL queries
internal/handlers/   HTTP layer: routes, templates, error pages, middleware
internal/auth/       passwords, sessions, current user (planned)
internal/insights/   sentiment analysis and forum stats (planned)
templates/           HTML templates (layout + one file per page)
static/css/          stylesheet
docs/TEAM_PLAN.md    who does what next
```
