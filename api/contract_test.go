package main

import (
	"encoding/json"
	"testing"
)

// TestListMatchesCreate checks that every endpoint returns a link in the same
// JSON shape. Keys are compared exactly: "url" and "URL" are different keys.
func TestListMatchesCreate(t *testing.T) {
	srv := newServer()
	created := create(t, srv, "https://go.dev")

	rec := do(t, srv, "GET", "/api/links", "")
	var raw []map[string]any
	decode(t, rec, &raw)
	if len(raw) != 1 {
		t.Fatalf("got %d links, want 1", len(raw))
	}
	for _, key := range []string{"code", "url", "shortUrl", "createdAt"} {
		if _, ok := raw[0][key]; !ok {
			t.Errorf("list item has no %q key; got %v", key, raw[0])
		}
	}

	var listed []apiLink
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed[0] != created {
		t.Errorf("list gave %+v, want what create returned: %+v", listed[0], created)
	}
}

// TestAlphabet checks the code alphabet has 64 different characters, so every
// character is equally likely.
func TestAlphabet(t *testing.T) {
	if len(alphabet) != 64 {
		t.Errorf("alphabet has %d characters, want 64", len(alphabet))
	}
	seen := map[rune]bool{}
	for _, c := range alphabet {
		if seen[c] {
			t.Errorf("%q appears more than once in the alphabet", c)
		}
		seen[c] = true
	}
}
