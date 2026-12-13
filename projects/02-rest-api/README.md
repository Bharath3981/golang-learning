# Capstone 2 — Bookmarks REST API (Week 7)

A JSON API for saving and tagging bookmarks, using only the standard library.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/bookmarks?tag=go` | list (optional tag filter) |
| `POST` | `/bookmarks` | create `{url, title, tags[]}` → `201` + `Location` header |
| `GET` | `/bookmarks/{id}` | fetch one, `404` if missing |
| `PUT` | `/bookmarks/{id}` | replace |
| `DELETE` | `/bookmarks/{id}` | delete → `204` |
| `GET` | `/health` | liveness |

## Requirements
- Routing with `http.ServeMux` method + wildcard patterns.
- A `Store` **interface** (`Get(ctx, id)`, `List(ctx, tag)`, `Create(ctx, b)`, ...) with an in-memory implementation guarded by `sync.RWMutex`. Handlers depend on the interface.
- Validation errors → `400` with `{"error": "..."}`; use `errors.Is(err, ErrNotFound)` to map to `404`.
- Middleware: request logging with `log/slog` (method, path, status, duration) and panic recovery.
- Config from env vars (`PORT`, default `8080`).
- **Graceful shutdown**: on SIGINT/SIGTERM (`signal.NotifyContext`), call `srv.Shutdown(ctx)` with a timeout.
- Handler tests with `httptest`; store tests separately.

## Suggested layout
```
projects/02-rest-api/
  cmd/api/main.go
  internal/bookmark/bookmark.go     # type + validation
  internal/store/memory.go          # in-memory Store
  internal/httpapi/handlers.go      # handlers + routes
  internal/httpapi/middleware.go
  internal/httpapi/handlers_test.go
```
(`internal/` packages can't be imported from outside this module — Go-enforced encapsulation.)

## Stretch
- Swap in a SQLite store (`modernc.org/sqlite`, pure Go) behind the same interface. Handlers shouldn't change.
- Add pagination (`?limit=&cursor=`).
- Add a `Dockerfile` with a multi-stage build producing a tiny static binary.
