package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, method, path, body string) (*httptest.ResponseRecorder, map[string]string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	NewServer().ServeHTTP(rec, req)
	var out map[string]string
	if rec.Code != http.StatusMethodNotAllowed {
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s %s Content-Type = %q, want application/json", method, path, ct)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Errorf("%s %s body %q is not a JSON object: %v", method, path, rec.Body.String(), err)
		}
	}
	return rec, out
}

func TestHealth(t *testing.T) {
	rec, body := do(t, "GET", "/health", "")
	if rec.Code != 200 || body["status"] != "ok" {
		t.Errorf("GET /health = %d %v", rec.Code, body)
	}
	if rec, _ := do(t, "POST", "/health", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /health = %d, want 405", rec.Code)
	}
}

func TestGreet(t *testing.T) {
	rec, body := do(t, "GET", "/greet/Gopher", "")
	if rec.Code != 200 || body["message"] != "Hello, Gopher!" {
		t.Errorf("GET /greet/Gopher = %d %v", rec.Code, body)
	}
}

func TestEcho(t *testing.T) {
	rec, body := do(t, "POST", "/echo", `{"text":"hi there"}`)
	if rec.Code != 200 || body["text"] != "hi there" {
		t.Errorf("POST /echo = %d %v", rec.Code, body)
	}
	for _, bad := range []string{`not json`, `{"text":""}`, ``} {
		rec, body := do(t, "POST", "/echo", bad)
		if rec.Code != 400 || body["error"] != "invalid JSON" {
			t.Errorf("POST /echo %q = %d %v, want 400 invalid JSON", bad, rec.Code, body)
		}
	}
}
