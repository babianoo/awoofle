package router

import (
	"errors"
	"log"
	"math"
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
	case errors.Is(err, posts.ErrAddedTooMuch):
		writeError(w, http.StatusTooManyRequests, "You've added a lot today. Please come back tomorrow.")
	case errors.Is(err, posts.ErrNotFound): // the dog it's the same as
		writeError(w, http.StatusNotFound, "That dog isn't there anymore. Please choose again.")
	case errors.Is(err, posts.ErrNoAreaName):
		noAreaName(w, r, err)
	case err != nil:
		serverError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

// noAreaName answers when the service that names areas has trouble. That isn't
// the user's fault, but trying again usually helps, so say that.
func noAreaName(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusServiceUnavailable, "We couldn't look up that place right now. Please try again in a moment, or write what people call it.")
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
	case errors.Is(err, posts.ErrNoAreaName):
		noAreaName(w, r, err)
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
		writeError(w, http.StatusForbidden, "The dog's first nickname and first location can't be deleted.")
	case err != nil:
		serverError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// listPosts answers with one page of the feed. ?sort=best has the best ones
// first, and ?sort=unseen only has the dogs that nobody saw lately. For both,
// &skip=20 leaves out the first 20. Without ?sort, the newest come first, and
// ?before=<id> gets the ones after the post with that id.
func listPosts(w http.ResponseWriter, r *http.Request, _ auth.User) {
	// number reads a number from the address. ok is false if it's something
	// else, or negative.
	number := func(name string) (n int64, ok bool) {
		text := r.URL.Query().Get(name)
		if text == "" {
			return 0, true
		}
		n, err := strconv.ParseInt(text, 10, 64)
		return n, err == nil && n >= 0
	}

	var list []posts.Summary
	var more bool
	var err error
	switch sort := r.URL.Query().Get("sort"); sort {
	case "best", "unseen":
		skip, ok := number("skip")
		if !ok {
			writeError(w, http.StatusBadRequest, "\"skip\" has to be a number.")
			return
		}
		get := posts.Best
		if sort == "unseen" {
			get = posts.NotSeenLately
		}
		list, more, err = get(r.Context(), int(min(skip, math.MaxInt32)))
	case "", "newest":
		before, ok := number("before")
		if !ok {
			writeError(w, http.StatusBadRequest, "\"before\" has to be the id of a post.")
			return
		}
		list, more, err = posts.Newest(r.Context(), before)
	default:
		writeError(w, http.StatusBadRequest, "\"sort\" has to be \"best\", \"newest\" or \"unseen\".")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"posts": list, "more": more})
}

// nearPosts answers with the dogs near ?lat= and &lng=, for "Is this the same
// dog?". With ?id=, it's the ones near that dog.
func nearPosts(w http.ResponseWriter, r *http.Request, _ auth.User) {
	if text := r.URL.Query().Get("id"); text != "" {
		nearPost(w, r, text)
		return
	}
	lat, latErr := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, lngErr := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if latErr != nil || lngErr != nil {
		writeError(w, http.StatusBadRequest, "\"lat\" and \"lng\" have to be numbers.")
		return
	}
	near, err := posts.Near(r.Context(), lat, lng)
	var inputErr posts.InputError
	if errors.As(err, &inputErr) {
		writeError(w, http.StatusBadRequest, inputErr.Error())
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"posts": near})
}

func nearPost(w http.ResponseWriter, r *http.Request, idText string) {
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "\"id\" has to be the id of a post.")
		return
	}
	near, err := posts.NearPost(r.Context(), id)
	switch {
	case errors.Is(err, posts.ErrNotFound):
		writeError(w, http.StatusNotFound, "There is no such post.")
	case err != nil:
		serverError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"posts": near})
	}
}

// markSeen saves that the user saw a dog today, or with "seen": false that they
// didn't after all. It answers with when the dog was last seen.
func markSeen(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "This dog isn't there anymore.")
		return
	}
	// A pointer, so that forgetting it isn't mistaken for false.
	var form struct {
		Seen *bool `json:"seen"`
	}
	if !readJSON(w, r, &form) {
		return
	}
	if form.Seen == nil {
		writeError(w, http.StatusBadRequest, "\"seen\" has to be true or false.")
		return
	}

	seen, err := posts.MarkSeen(r.Context(), user.ID, id, *form.Seen)
	switch {
	case errors.Is(err, posts.ErrNotFound):
		writeError(w, http.StatusNotFound, "This dog isn't there anymore.")
	case errors.Is(err, posts.ErrSawTooMany):
		writeError(w, http.StatusTooManyRequests, "That's a lot of dogs for one day. Please come back tomorrow.")
	case err != nil:
		serverError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, seen)
	}
}

// listPins answers with the pins for the big map.
func listPins(w http.ResponseWriter, r *http.Request, _ auth.User) {
	pins, err := posts.Pins(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pins": pins})
}

// getPost answers with one post and everything in it.
func getPost(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "There is no such post.")
		return
	}
	// The answer says which votes are yours, so nobody may keep it and give
	// it to someone else.
	w.Header().Set("Cache-Control", "private, no-store")

	post, err := posts.Get(r.Context(), id, user.ID)
	if errors.Is(err, posts.ErrNotFound) {
		writeError(w, http.StatusNotFound, "There is no such post.")
		return
	}
	if err == nil {
		post.SameDog, err = posts.Suggestions(r.Context(), post.ID, user.ID)
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"post": post})
}
