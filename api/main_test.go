package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// do sends one request to srv and returns what it wrote. Use the same srv
// for several calls when a test needs the server to remember things.
func do(t *testing.T, srv http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

// decode checks the response is JSON and decodes it into dst.
func decode(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatalf("can't decode body %q: %v", rec.Body.String(), err)
	}
}

// wantError checks the status and the {"error": "..."} message.
func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, msg string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, status, rec.Body)
	}
	var body map[string]string
	decode(t, rec, &body)
	if body["error"] != msg {
		t.Errorf(`"error" = %q, want %q`, body["error"], msg)
	}
}

// apiLink is the JSON contract for one link. The tests check JSON, not your Go types.
type apiLink struct {
	Code      string `json:"code"`
	URL       string `json:"url"`
	ShortURL  string `json:"shortUrl"`
	CreatedAt string `json:"createdAt"`
}

// create makes a link and fails the test if that doesn't return 201.
func create(t *testing.T, srv http.Handler, url string) apiLink {
	t.Helper()
	rec := do(t, srv, "POST", "/api/links", `{"url":"`+url+`"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create %s: status = %d, want 201 (body %s)", url, rec.Code, rec.Body)
	}
	var l apiLink
	decode(t, rec, &l)
	return l
}

func TestHealthz(t *testing.T) {
	rec := do(t, newServer(), "GET", "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestWrongMethod(t *testing.T) {
	if rec := do(t, newServer(), "POST", "/healthz", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /healthz: status = %d, want 405", rec.Code)
	}
}

func TestCreateLink(t *testing.T) {
	l := create(t, newServer(), "https://www.zeptonow.com")

	if len(l.Code) != 7 || strings.Trim(l.Code, alphabet) != "" {
		t.Errorf("code = %q, want 7 characters from the alphabet", l.Code)
	}
	if l.URL != "https://www.zeptonow.com" {
		t.Errorf("url = %q", l.URL)
	}
	if l.ShortURL != "http://localhost:8080/"+l.Code {
		t.Errorf("shortUrl = %q", l.ShortURL)
	}
	created, err := time.Parse(time.RFC3339Nano, l.CreatedAt)
	if err != nil || time.Since(created) > time.Minute {
		t.Errorf("createdAt = %q, want the current time in RFC 3339 format", l.CreatedAt)
	}
}

func TestCreateLinkBadInput(t *testing.T) {
	srv := newServer()
	wantError(t, do(t, srv, "POST", "/api/links", `{`), http.StatusBadRequest, "invalid JSON body")
	wantError(t, do(t, srv, "POST", "/api/links", `{}`), http.StatusBadRequest, "url is required")
}

func TestCodesAreUnique(t *testing.T) {
	srv := newServer()
	seen := map[string]bool{}
	for range 200 {
		code := create(t, srv, "https://go.dev").Code
		if seen[code] {
			t.Fatalf("code %q was handed out twice", code)
		}
		seen[code] = true
	}
}

func TestRedirect(t *testing.T) {
	srv := newServer()
	l := create(t, srv, "https://go.dev/doc")

	rec := do(t, srv, "GET", "/"+l.Code, "")
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302 Found", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "https://go.dev/doc" {
		t.Errorf("Location = %q, want https://go.dev/doc", got)
	}
}

func TestRedirectUnknownCode(t *testing.T) {
	wantError(t, do(t, newServer(), "GET", "/nope123", ""), http.StatusNotFound, "link not found")
}

func TestGetLink(t *testing.T) {
	srv := newServer()
	l := create(t, srv, "https://go.dev")

	rec := do(t, srv, "GET", "/api/links/"+l.Code, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	var got apiLink
	decode(t, rec, &got)
	if got != l {
		t.Errorf("got %+v, want the same link that create returned: %+v", got, l)
	}

	wantError(t, do(t, srv, "GET", "/api/links/nope123", ""), http.StatusNotFound, "link not found")
}

func TestListLinksEmpty(t *testing.T) {
	rec := do(t, newServer(), "GET", "/api/links", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != "[]\n" {
		t.Errorf("body = %q, want %q (an empty list, not null)", got, "[]\n")
	}
}

func TestListLinksNewestFirst(t *testing.T) {
	srv := newServer()
	for _, u := range []string{"https://a.com", "https://b.com", "https://c.com"} {
		create(t, srv, u)
		time.Sleep(2 * time.Millisecond) // so each link has a different createdAt
	}

	rec := do(t, srv, "GET", "/api/links", "")
	var got []apiLink
	decode(t, rec, &got)
	if len(got) != 3 {
		t.Fatalf("got %d links, want 3", len(got))
	}
	for i, want := range []string{"https://c.com", "https://b.com", "https://a.com"} {
		if got[i].URL != want {
			t.Errorf("link %d is %s, want %s (newest first)", i, got[i].URL, want)
		}
	}
}

func TestDeleteLink(t *testing.T) {
	srv := newServer()
	l := create(t, srv, "https://go.dev")

	rec := do(t, srv, "DELETE", "/api/links/"+l.Code, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("delete: body = %q, want no body", rec.Body)
	}

	wantError(t, do(t, srv, "GET", "/api/links/"+l.Code, ""), http.StatusNotFound, "link not found")
	wantError(t, do(t, srv, "GET", "/"+l.Code, ""), http.StatusNotFound, "link not found")
	wantError(t, do(t, srv, "DELETE", "/api/links/"+l.Code, ""), http.StatusNotFound, "link not found")
}
