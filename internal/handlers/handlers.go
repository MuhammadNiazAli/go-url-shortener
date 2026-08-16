// Package handlers implements the HTTP handlers for the URL shortener API.
package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"url-shortener/internal/shortcode"
	"url-shortener/internal/store"
)

// API bundles dependencies needed by the HTTP handlers.
type API struct {
	Store   *store.Store
	BaseURL string // e.g. "http://localhost:8080"
}

type shortenRequest struct {
	URL        string `json:"url"`
	CustomCode string `json:"custom_code,omitempty"`
}

type shortenResponse struct {
	Code      string    `json:"code"`
	ShortURL  string    `json:"short_url"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type statsResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write json response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func isValidURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// Shorten handles POST /api/shorten
func (a *API) Shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.URL = strings.TrimSpace(req.URL)

	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "field 'url' is required")
		return
	}
	if !isValidURL(req.URL) {
		writeError(w, http.StatusBadRequest, "field 'url' must be a valid absolute http(s) URL")
		return
	}

	code := strings.TrimSpace(req.CustomCode)
	if code != "" {
		if len(code) < 3 || len(code) > 32 {
			writeError(w, http.StatusBadRequest, "custom_code must be between 3 and 32 characters")
			return
		}
		rec, err := a.Store.Create(code, req.URL)
		if errors.Is(err, store.ErrCodeTaken) {
			writeError(w, http.StatusConflict, "custom_code already in use")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "could not save short URL")
			return
		}
		a.respondShortened(w, rec)
		return
	}

	// Auto-generate a code, retrying on the rare collision.
	for attempt := 0; attempt < 5; attempt++ {
		generated, err := shortcode.Generate(shortcode.DefaultLength)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not generate short code")
			return
		}
		rec, err := a.Store.Create(generated, req.URL)
		if errors.Is(err, store.ErrCodeTaken) {
			continue
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "could not save short URL")
			return
		}
		a.respondShortened(w, rec)
		return
	}
	writeError(w, http.StatusInternalServerError, "could not generate a unique short code, try again")
}

func (a *API) respondShortened(w http.ResponseWriter, rec *store.Record) {
	writeJSON(w, http.StatusCreated, shortenResponse{
		Code:      rec.Code,
		ShortURL:  strings.TrimRight(a.BaseURL, "/") + "/" + rec.Code,
		URL:       rec.URL,
		CreatedAt: rec.CreatedAt,
	})
}

// Redirect handles GET /{code} and redirects to the original URL.
func (a *API) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	rec, err := a.Store.Resolve(code)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "short code not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not resolve short code")
		return
	}
	http.Redirect(w, r, rec.URL, http.StatusFound)
}

// Stats handles GET /api/stats/{code}
func (a *API) Stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	rec, err := a.Store.Get(code)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "short code not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch stats")
		return
	}
	writeJSON(w, http.StatusOK, statsResponse{
		Code:      rec.Code,
		URL:       rec.URL,
		Clicks:    rec.Clicks,
		CreatedAt: rec.CreatedAt,
	})
}

// List handles GET /api/urls — a simple listing, handy for an admin view.
func (a *API) List(w http.ResponseWriter, r *http.Request) {
	records := a.Store.All()
	out := make([]statsResponse, 0, len(records))
	for _, rec := range records {
		out = append(out, statsResponse{
			Code:      rec.Code,
			URL:       rec.URL,
			Clicks:    rec.Clicks,
			CreatedAt: rec.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// Health handles GET /api/health
func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
