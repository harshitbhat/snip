package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"time"
)

const baseURL = "http://localhost:8080"

type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
}

type server struct {
	links map[string]Link
}

func main() {
	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newServer()))
}

func newServer() http.Handler {
	s := &server{links: make(map[string]Link)}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST /api/links", s.createLink)
	mux.HandleFunc("GET /{code}", s.redirect)
	mux.HandleFunc("GET /api/links/{code}", s.getURL)
	mux.HandleFunc("GET /api/links", s.getAllLinks)
	mux.HandleFunc("DELETE /api/links/{code}", s.deleteLink)
	return mux
}

func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type createLinkRequest struct {
	URL string `json:"url"`
}

type linkResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	ShortURL  string    `json:"shortUrl"`
	CreatedAt time.Time `json:"createdAt"`
}

func toResponse(l Link) linkResponse {
	return linkResponse{
		Code:      l.Code,
		URL:       l.URL,
		ShortURL:  baseURL + "/" + l.Code,
		CreatedAt: l.CreatedAt,
	}
}

func (s *server) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	link, ok := s.links[code]

	if !ok {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	http.Redirect(w, r, link.URL, http.StatusFound)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) getURL(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	link, ok := s.links[code]
	if !ok {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	writeJSON(w, http.StatusOK, toResponse(link))
}

func (s *server) getAllLinks(w http.ResponseWriter, r *http.Request) {
	list := make([]Link, 0, len(s.links))

	for _, link := range s.links {
		list = append(list, link)
	}

	slices.SortFunc(list, func(a, b Link) int {
		return b.CreatedAt.Compare(a.CreatedAt)
	})

	writeJSON(w, http.StatusOK, list)
}

func (s *server) deleteLink(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	if _, exists := s.links[code]; !exists {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	delete(s.links, code)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) createLink(w http.ResponseWriter, r *http.Request) {
	var req createLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	l := Link{
		Code:      newCode(),
		URL:       req.URL,
		CreatedAt: time.Now().UTC(),
	}

	s.links[l.Code] = l
	writeJSON(w, http.StatusCreated, toResponse(l))
}

const alphabet = "ABCDEFGHIJKLMNOPQESTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

func newCode() string {
	b := make([]byte, 7)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[b[i]&63]
	}
	return string(b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("error encoding JSON: ", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
