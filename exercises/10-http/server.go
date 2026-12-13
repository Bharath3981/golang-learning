// Package server covers Week 7: net/http, routing with Go 1.22+ patterns,
// JSON encoding, and handler testing with httptest.
package server

import "net/http"

// NewServer returns the app's HTTP handler with these routes:
//
//	GET  /health        -> 200 {"status":"ok"}
//	GET  /greet/{name}  -> 200 {"message":"Hello, <name>!"}
//	POST /echo          -> 200 echoes the JSON body {"text": "..."} back
//	                       400 {"error":"invalid JSON"} if the body isn't valid
//	                       JSON or "text" is empty
//
// All responses set Content-Type: application/json.
// Wrong methods (e.g. POST /health) should get 405 — ServeMux does this
// for you when you register "GET /health".
//
// Hints: mux.HandleFunc("GET /greet/{name}", ...), r.PathValue("name"),
// json.NewDecoder(r.Body).Decode(&v), json.NewEncoder(w).Encode(v).
func NewServer() http.Handler {
	mux := http.NewServeMux()
	// TODO: register handlers
	return mux
}
