package router

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/babianoo/awoofle/pkg/auth"
	"github.com/babianoo/awoofle/pkg/posts"
)

// createPost makes a post out of the "New post" form and answers with its id.
func createPost(w http.ResponseWriter, r *http.Request, user auth.User) {
	var form posts.Form
	if !readJSON(w, r, &form) {
		return
	}

	id, err := posts.Create(r.Context(), user.ID, form)
	var inputErr posts.InputError
	switch {
	case errors.As(err, &inputErr):
		writeError(w, http.StatusBadRequest, inputErr.Error())
	case errors.Is(err, posts.ErrTooMany):
		writeError(w, http.StatusTooManyRequests, "You've made a lot of posts today. Please come back tomorrow.")
	case errors.Is(err, posts.ErrNoAreaName):
		// Not the user's fault, but trying again usually helps, so say that.
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		writeError(w, http.StatusServiceUnavailable, "We couldn't look up that place right now. Please try again in a moment.")
	case err != nil:
		serverError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

// addToPost adds something to a post, like a comment or a photo, and answers
// with it.
func addToPost(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "There is no such post.")
		return
	}
	var addition posts.Addition
	if !readJSON(w, r, &addition) {
		return
	}

	added, isNew, err := posts.Add(r.Context(), user.ID, id, addition)
	var inputErr posts.InputError
	switch {
	case errors.As(err, &inputErr):
		writeError(w, http.StatusBadRequest, inputErr.Error())
	case errors.Is(err, posts.ErrNotFound):
		writeError(w, http.StatusNotFound, "This dog isn't there anymore.")
	case errors.Is(err, posts.ErrAddedTooMuch):
		writeError(w, http.StatusTooManyRequests, "You've added a lot today. Please come back tomorrow.")
	case err != nil:
		serverError(w, r, err)
	case isNew:
		writeJSON(w, http.StatusCreated, map[string]any{"contribution": added})
	default: // it was already there
		writeJSON(w, http.StatusOK, map[string]any{"contribution": added})
	}
}

// removeFromPost deletes something the user added to a post.
func removeFromPost(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "This isn't there anymore.")
		return
	}
	err = posts.Remove(r.Context(), user.ID, id)
	switch {
	case errors.Is(err, posts.ErrNotFound):
		writeError(w, http.StatusNotFound, "This isn't there anymore.")
	case errors.Is(err, posts.ErrNotYours):
		writeError(w, http.StatusForbidden, "Only the person who added this can delete it.")
	case errors.Is(err, posts.ErrNeeded):
		writeError(w, http.StatusForbidden, "The dog's first nickname and its location can't be deleted.")
	case err != nil:
		serverError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// listPosts answers with the newest posts. ?before=<id> gets the ones after
// the post with that id.
func listPosts(w http.ResponseWriter, r *http.Request) {
	var before int64
	if text := r.URL.Query().Get("before"); text != "" {
		var err error
		before, err = strconv.ParseInt(text, 10, 64)
		if err != nil || before < 1 {
			writeError(w, http.StatusBadRequest, "\"before\" has to be the id of a post.")
			return
		}
	}

	list, more, err := posts.List(r.Context(), before)
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"posts": list, "more": more})
}

// listPins answers with the pins for the big map.
func listPins(w http.ResponseWriter, r *http.Request) {
	pins, err := posts.Pins(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pins": pins})
}

// getPost answers with one post and everything in it.
func getPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "There is no such post.")
		return
	}
	// The answer says which votes are yours, so nobody may keep it and give
	// it to someone else.
	w.Header().Set("Cache-Control", "private, no-store")

	user, err := currentUser(r) // user.ID stays 0 for visitors
	if err != nil && !errors.Is(err, auth.ErrNoSession) {
		serverError(w, r, err)
		return
	}
	post, err := posts.Get(r.Context(), id, user.ID)
	if errors.Is(err, posts.ErrNotFound) {
		writeError(w, http.StatusNotFound, "There is no such post.")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"post": post})
}
