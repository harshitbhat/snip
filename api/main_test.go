package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// do sends one request to a fresh server and returns what the server wrote.
// No real network is involved: httptest records the response in memory.
func do(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	newServer().ServeHTTP(rec, req)
	return rec
}

// jsonBody checks the response is JSON and decodes it into a map.
func jsonBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not a JSON object: %q", rec.Body.String())
	}
	return body
}

func TestHealthz(t *testing.T) {
	rec := do(t, "GET", "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := jsonBody(t, rec)["status"]; got != "ok" {
		t.Errorf(`"status" = %v, want "ok"`, got)
	}
}

func TestHello(t *testing.T) {
	tests := []struct {
		name string // what this case checks
		in   string // the ?name= value; "" means no parameter at all
		want string // the expected "message"
	}{
		{"no name", "", "hello, world"},
		{"a name", "Asha", "hello, Asha"},
		{"spaces around", "  Asha  ", "hello, Asha"},
		{"only spaces", "   ", "hello, world"},
		{"exactly 50 letters", strings.Repeat("a", 50), "hello, " + strings.Repeat("a", 50)},
		{"50 letters that take 2 bytes each", strings.Repeat("é", 50), "hello, " + strings.Repeat("é", 50)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/hello"
			if tt.in != "" {
				path += "?name=" + url.QueryEscape(tt.in)
			}
			rec := do(t, "GET", path)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
			}
			if got := jsonBody(t, rec)["message"]; got != tt.want {
				t.Errorf(`"message" = %v, want %q`, got, tt.want)
			}
		})
	}
}

func TestHelloTooLong(t *testing.T) {
	rec := do(t, "GET", "/hello?name="+strings.Repeat("a", 51))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := jsonBody(t, rec)["error"]; got != "name must be at most 50 characters" {
		t.Errorf(`"error" = %v`, got)
	}
}

func TestWrongRouteOrMethod(t *testing.T) {
	if rec := do(t, "GET", "/nope"); rec.Code != http.StatusNotFound {
		t.Errorf("GET /nope: status = %d, want 404", rec.Code)
	}
	if rec := do(t, "POST", "/healthz"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /healthz: status = %d, want 405", rec.Code)
	}
}
