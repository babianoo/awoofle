package router

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/babianoo/awoofle/pkg/auth"
)

// sessionCookie is the name of the cookie that holds the session token.
const sessionCookie = "session"

// maxFormBytes is the most a request with a form may send. The biggest form
// is a new post: with every field full of letters that take 4 bytes each, it
// needs about 12 KB. Files don't count, because they go straight to R2.
const maxFormBytes = 32 << 10 // 32 KB

// signup creates an account and logs the new user in.
func signup(w http.ResponseWriter, r *http.Request) {
	var form struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &form) {
		return
	}

	user, err := auth.CreateUser(r.Context(), form.Email, form.Username, form.Password)
	var inputErr auth.InputError
	switch {
	case errors.As(err, &inputErr):
		writeError(w, http.StatusBadRequest, inputErr.Error())
		return
	case errors.Is(err, auth.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "That username is taken.")
		return
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(w, http.StatusConflict, "There is already an account with that email.")
		return
	case err != nil:
		serverError(w, r, err)
		return
	}
	logIn(w, r, user, http.StatusCreated)
}

// login checks an email or username and a password, and logs the user in.
func login(w http.ResponseWriter, r *http.Request) {
	var form struct {
		Login    string `json:"login"` // an email or a username
		Password string `json:"password"`
	}
	if !readJSON(w, r, &form) {
		return
	}

	user, err := auth.CheckLogin(r.Context(), form.Login, form.Password)
	if errors.Is(err, auth.ErrWrongLogin) {
		writeError(w, http.StatusUnauthorized, "Wrong email/username or password.")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	logIn(w, r, user, http.StatusOK)
}

// logIn starts a session, puts its token in the cookie and answers with the
// user.
func logIn(w http.ResponseWriter, r *http.Request, user auth.User, status int) {
	token, err := auth.CreateSession(r.Context(), user.ID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	setSessionCookie(w, token, int(auth.SessionLife/time.Second))
	writeJSON(w, status, map[string]any{"user": user})
}

// logout ends this browser's session. It's fine if there isn't one.
func logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := auth.DeleteSession(r.Context(), cookie.Value); err != nil {
			serverError(w, r, err)
			return
		}
	}
	setSessionCookie(w, "", -1) // -1 tells the browser to delete it
	w.WriteHeader(http.StatusNoContent)
}

// me tells a page who is logged in. "user" is null if nobody is, which is a
// normal answer and not an error.
func me(w http.ResponseWriter, r *http.Request) {
	// The answer changes when you log in or out, so never reuse an old one.
	w.Header().Set("Cache-Control", "no-store")

	user, err := currentUser(r)
	if errors.Is(err, auth.ErrNoSession) {
		writeJSON(w, http.StatusOK, map[string]any{"user": nil})
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

// requireUser makes a route that only logged-in users can use. The route
// gets the user as an extra argument, so it can't forget to check:
//
//	m.HandleFunc("POST /api/posts", requireUser(createPost))
func requireUser(next func(http.ResponseWriter, *http.Request, auth.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := currentUser(r)
		if errors.Is(err, auth.ErrNoSession) {
			writeError(w, http.StatusUnauthorized, "You need to log in first.")
			return
		}
		if err != nil {
			serverError(w, r, err)
			return
		}
		next(w, r, user)
	}
}

// currentUser returns the logged-in user, or auth.ErrNoSession.
func currentUser(r *http.Request) (auth.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return auth.User{}, auth.ErrNoSession
	}
	return auth.UserByToken(r.Context(), cookie.Value)
}

func setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:   sessionCookie,
		Value:  token,
		Path:   "/",
		MaxAge: maxAge, // in seconds
		// The page's JavaScript can't read it, so a script that sneaks into
		// a page can't steal it.
		HttpOnly: true,
		// Only sent over HTTPS. Browsers make an exception for localhost,
		// so this also works with cmd/dev (except in Safari).
		Secure: true,
		// Not sent when another website makes a request to us.
		SameSite: http.SameSiteLaxMode,
	})
}

// readJSON reads the request's JSON into form. If it can't, it answers the
// request itself and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, form any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	err := json.NewDecoder(r.Body).Decode(form)
	if err == nil {
		return true
	}
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		writeError(w, http.StatusRequestEntityTooLarge, "That's too much text.")
	} else {
		writeError(w, http.StatusBadRequest, "The request isn't valid JSON.")
	}
	return false
}

// writeError answers with a sentence that the page can show to the user.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message})
}

// serverError is for problems that are our fault. The details only go to the
// logs, because they mean nothing to users and can help attackers.
func serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusInternalServerError, "Something went wrong on our side. Please try again.")
}
