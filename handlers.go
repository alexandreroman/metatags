package main

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// cacheMaxAge is how long clients may cache successful /api/v1/title
// and /api/v1/image responses.
const cacheMaxAge = time.Hour

// cacheControlValue is precomputed from cacheMaxAge for the Cache-Control header.
var cacheControlValue = "public, max-age=" + strconv.Itoa(int(cacheMaxAge.Seconds()))

// newMux wires up all routes using net/http method+path patterns.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/title", handleTitle)
	mux.HandleFunc("GET /api/v1/image", handleImage)
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /{$}", handleIndex)
	return mux
}

func handleTitle(w http.ResponseWriter, r *http.Request) {
	pageURL, ok := parsePageURL(w, r)
	if !ok {
		return
	}

	title, _, err := fetchMetaTags(r.Context(), pageURL)
	if err != nil {
		writeFetchError(w, err)
		return
	}
	if title == "" {
		http.Error(w, "no title found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", cacheControlValue)
	_, _ = w.Write([]byte(title))
}

func handleImage(w http.ResponseWriter, r *http.Request) {
	pageURL, ok := parsePageURL(w, r)
	if !ok {
		return
	}

	_, image, err := fetchMetaTags(r.Context(), pageURL)
	if err != nil {
		writeFetchError(w, err)
		return
	}
	if image == "" {
		http.Error(w, "no image found", http.StatusNotFound)
		return
	}

	w.Header().Set("Cache-Control", cacheControlValue)
	http.Redirect(w, r, image, http.StatusFound)
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func handleIndex(w http.ResponseWriter, _ *http.Request) {
	const usage = `metatags - extract metadata from a remote HTML page

GET /api/v1/title?url=<page-url>   page title as text/plain
GET /api/v1/image?url=<page-url>   302 redirect to the page image
GET /healthz                       health check
`
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(usage))
}

// writeFetchError maps a fetchMetaTags failure to an HTTP response. A blocked
// target (SSRF protection) is the caller's fault, so it is a 400; anything else
// is treated as an upstream failure and reported as a 502.
func writeFetchError(w http.ResponseWriter, err error) {
	if errors.Is(err, errBlockedAddress) {
		http.Error(w, "target host is not allowed", http.StatusBadRequest)
		return
	}
	http.Error(w, "failed to fetch upstream page", http.StatusBadGateway)
}

// parsePageURL reads and validates the required "url" query parameter. On
// failure it writes a 400 response and returns ok=false.
func parsePageURL(w http.ResponseWriter, r *http.Request) (*url.URL, bool) {
	raw := r.URL.Query().Get("url")
	if raw == "" {
		http.Error(w, "missing required query parameter: url", http.StatusBadRequest)
		return nil, false
	}

	pageURL, err := validatePageURL(raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return nil, false
	}
	return pageURL, true
}

// validatePageURL ensures raw is an absolute http or https URL.
func validatePageURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid url")
	}
	if !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return nil, errors.New("url must be an absolute http or https URL")
	}
	return u, nil
}
