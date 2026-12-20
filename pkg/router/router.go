// Package router decides which code handles which /api/... path.
//
// Both the Vercel function (api/index.go) and the local dev server
// (cmd/dev) use this same router, so the backend behaves the same in both.
package router

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/babianoo/awoofle/pkg/db"
)

// mux is built once, when the program starts.
var mux = build()

// Mux returns the router.
func Mux() http.Handler {
	return mux
}

func build() *http.ServeMux {
	m := http.NewServeMux()

	m.HandleFunc("GET /api/health", health)

	// Anything under /api/ that no route above matched.
	m.HandleFunc("/api/", notFound)

	return m
}

// health reports that the backend is running and whether the database
// answers. It also returns the path it received, to check what Vercel
// passes on after the rewrite in vercel.json.
//
// "db" is "ok", "not configured" (no DATABASE_URL) or "error". The error
// itself only goes to the logs, since anyone can open this page.
func health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	status := http.StatusOK
	dbState := "ok"
	if err := db.Ping(ctx); err != nil {
		status = http.StatusServiceUnavailable
		dbState = "error"
		if errors.Is(err, db.ErrNotConfigured) {
			dbState = "not configured"
		}
		log.Printf("health: %v", err)
	}

	writeJSON(w, status, map[string]any{
		"ok":   status == http.StatusOK,
		"db":   dbState,
		"path": r.URL.Path,
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]any{
		"error": "not found",
		"path":  r.URL.Path,
	})
}

// writeJSON sends v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
