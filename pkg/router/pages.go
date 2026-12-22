package router

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/babianoo/awoofle/pkg/pages"
	"github.com/babianoo/awoofle/pkg/posts"
)

// postPage answers with a dog's page, like /post/?id=12. The post is only
// needed for the card that apps show when someone shares the link; the page
// itself gets it from /api/posts/{id}. So if we can't load the post, send the
// page anyway: it shows a message, and works if the problem is gone by then.
func postPage(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	post, err := postForCard(r)
	if errors.Is(err, posts.ErrNotFound) {
		status = http.StatusNotFound
	} else if err != nil {
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	}

	// The post was merged into an older one, so go there. js/post.js uses
	// "from" to say why this is another dog than in the link. The apps that
	// make cards follow this too.
	if asked, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64); post != nil && asked != post.ID {
		w.Header().Set("Vercel-CDN-Cache-Control", "max-age=300")
		w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
		address := fmt.Sprintf("/post/?id=%d&from=%d", post.ID, asked)
		http.Redirect(w, r, address, http.StatusMovedPermanently)
		return
	}

	var page bytes.Buffer
	if err := pages.WritePost(&page, post); err != nil {
		serverError(w, r, err)
		return
	}

	if post != nil {
		// Vercel keeps the page for 5 minutes, so a popular post doesn't run
		// this code and wake up the database for every visitor. Browsers
		// don't keep it. The page is the same for everyone: js/header.js
		// finds out who is logged in.
		w.Header().Set("Vercel-CDN-Cache-Control", "max-age=300")
		w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.WriteTo(w)
}

// postForCard returns the post that ?id= asks for. If there is an error, the
// post is nil.
func postForCard(r *http.Request) (*posts.Post, error) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		return nil, posts.ErrNotFound
	}
	// The visitor sees nothing until this is done, so don't wait too long.
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	post, err := posts.Get(ctx, id, 0) // 0: this page is the same for everyone
	if err != nil {
		return nil, err
	}
	return &post, nil
}
