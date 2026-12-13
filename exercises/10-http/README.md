# Week 7b — net/http

Implement `NewServer` in `server.go`, run `go test ./exercises/10-http/ -v`.

- Since Go 1.22, `http.ServeMux` supports methods and wildcards: `"GET /greet/{name}"` + `r.PathValue("name")`. For most APIs you don't need a router library.
- A handler is anything with `ServeHTTP(w, r)`; `http.HandlerFunc` adapts a plain function. Middleware is just `func(http.Handler) http.Handler`.
- `httptest.NewRecorder` + `httptest.NewRequest` test handlers with no network.
- Write a small `writeJSON(w, status, v)` helper. You'll reuse it in the REST API capstone.

**Try it live:** add a `cmd/hello/main.go` that calls `http.ListenAndServe(":8080", server.NewServer())`, then `curl localhost:8080/greet/you`.
