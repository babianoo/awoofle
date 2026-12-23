// Package router decides which code handles which path. That's everything
// under /api/, and the page of a dog at /post/. A path outside /api/ only gets
// here if vercel.json and cmd/dev send it here too.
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
	"github.com/babianoo/awoofle/pkg/posts"
	"github.com/babianoo/awoofle/pkg/votes"
)

// mux is built once, when the program starts.
var mux = build()

// Mux returns the router.
func Mux() http.Handler {
	return mux
}

func build() http.Handler {
	m := http.NewServeMux()

	m.HandleFunc("GET /api/health", health)

	m.HandleFunc("POST /api/signup", signup)
	m.HandleFunc("POST /api/login", login)
	m.HandleFunc("POST /api/logout", logout)
	m.HandleFunc("GET /api/me", me)

	m.HandleFunc("POST /api/uploads", requireUser(newUpload))

	// Everything about the dogs needs an account, also reading it: these are
	// real dogs, and not everyone who comes across the site should find them.
	m.HandleFunc("POST /api/posts", requireUser(createPost))
	m.HandleFunc("GET /api/posts", requireUser(listPosts))
	m.HandleFunc("GET /api/posts/near", requireUser(nearPosts))
	m.HandleFunc("GET /api/posts/{id}", requireUser(getPost))
	m.HandleFunc("POST /api/posts/{id}/contributions", requireUser(addToPost))
	m.HandleFunc("GET /api/pins", requireUser(listPins))

	m.HandleFunc("PUT /api/posts/{id}/vote", voteOn(votes.OnPost))
	m.HandleFunc("PUT /api/posts/{id}/same-dog", requireUser(voteSameDog))
	m.HandleFunc("PUT /api/posts/{id}/seen", requireUser(markSeen))
	m.HandleFunc("PUT /api/contributions/{id}/vote", voteOn(posts.VoteOnContribution))
	m.HandleFunc("DELETE /api/contributions/{id}", requireUser(removeFromPost))

	// Without the second one, Go would send /post to /post/ with a redirect.
	// Vercel opens pages both ways, so do the same.
	m.HandleFunc("GET /post/{$}", postPage)
	m.HandleFunc("GET /post", postPage)

	// Anything under /api/ that no route above matched.
	m.HandleFunc("/api/", notFound)

	return limitTime(blockOtherSites(m))
}

// blockOtherSites refuses requests that another website makes in a visitor's
// browser. Without it, a page on some other site could post or vote as
// whoever visits it. GET requests are always let through, so a GET route
// must never change anything.
func blockOtherSites(next http.Handler) http.Handler {
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusForbidden, "This request came from another website.")
	}))
	return protection.Handler(next)
}

// limitTime gives up on database work after 10 seconds, so a visitor gets an
// error instead of a page that loads forever.
func limitTime(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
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
