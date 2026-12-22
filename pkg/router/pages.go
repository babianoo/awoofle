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

	"github.com/babianoo/awoofle/pkg/auth"
	"github.com/babianoo/awoofle/pkg/pages"
	"github.com/babianoo/awoofle/pkg/posts"
)

// postPage answers with a dog's page, like /post/?id=12. The post is only
// needed for the card that apps show when someone shares the link; the page
// itself gets it from /api/posts/{id}. So if we can't load the post, send the
// page anyway: it shows a message, and works if the problem is gone by then.
//
// Only logged-in users can see a dog. Everyone else, also the apps that make
// cards, gets the page without anything about the dog in it, and js/post.js
// sends them to log in.
func postPage(w http.ResponseWriter, r *http.Request) {
	// The page isn't the same for everyone, so nobody may keep it. Vercel would
	// give a visitor the one it made for someone who is logged in.
	w.Header().Set("Cache-Control", "no-store")

	status := http.StatusOK
	post, err := postForCard(r)
	if errors.Is(err, posts.ErrNotFound) {
		status = http.StatusNotFound
	} else if err != nil && !errors.Is(err, auth.ErrNoSession) {
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	}

	// The post was merged into an older one, so go there. js/post.js uses
	// "from" to say why this is another dog than in the link.
	if asked, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64); post != nil && asked != post.ID {
		address := fmt.Sprintf("/post/?id=%d&from=%d", post.ID, asked)
		http.Redirect(w, r, address, http.StatusMovedPermanently)
		return
	}

	var page bytes.Buffer
	if err := pages.WritePost(&page, post); err != nil {
		serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.WriteTo(w)
}

// postForCard returns the post that ?id= asks for, or auth.ErrNoSession if
// nobody is logged in. If there is an error, the post is nil.
func postForCard(r *http.Request) (*posts.Post, error) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		return nil, posts.ErrNotFound
	}
	// The visitor sees nothing until this is done, so don't wait too long.
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	if _, err := currentUser(r.WithContext(ctx)); err != nil {
		return nil, err
	}
	post, err := posts.Get(ctx, id, 0) // 0: the card doesn't show anyone's votes
	if err != nil {
		return nil, err
	}
	return &post, nil
}
