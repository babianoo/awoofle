package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/babianoo/awoofle/pkg/auth"
)

// These tests cover the answers that don't need a database. To make sure
// they never touch a real one, DATABASE_URL is emptied.

func TestAccountRoutes(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	tests := []struct {
		name, method, path, body string
		wantStatus               int
		wantBody                 string // part of the answer
	}{
		{"nobody is logged in", "GET", "/api/me", "", 200, `{"user":null}`},
		{"log out when not logged in", "POST", "/api/logout", "", 204, ""},
		{"sign up with a bad username", "POST", "/api/signup",
			`{"email":"a@x.com","username":"a b","password":"good dog 123"}`, 400, "Usernames are"},
		{"sign up with a bad email", "POST", "/api/signup",
			`{"email":"nope","username":"saba","password":"good dog 123"}`, 400, "email address"},
		{"sign up with a short password", "POST", "/api/signup",
			`{"email":"a@x.com","username":"saba","password":"short"}`, 400, "at least 8"},
		{"sign up with nothing", "POST", "/api/signup", `{}`, 400, "Usernames are"},
		{"not JSON", "POST", "/api/login", `hello`, 400, "valid JSON"},
		{"empty request", "POST", "/api/login", "", 400, "valid JSON"},
		{"far too much text", "POST", "/api/login",
			`{"login":"` + strings.Repeat("a", maxFormBytes) + `"}`, 413, "too much"},
		{"log in with an impossible name", "POST", "/api/login",
			`{"login":"a b","password":"good dog 123"}`, 401, "Wrong email/username or password"},
		{"our own problems stay in the logs", "POST", "/api/login",
			`{"login":"saba","password":"good dog 123"}`, 500, "Something went wrong on our side"},
		{"logging in by opening a link", "GET", "/api/login", "", 404, "not found"},
		{"upload link without logging in", "POST", "/api/uploads",
			`{"type":"image/jpeg","size":1000}`, 401, "log in first"},
		{"posting without logging in", "POST", "/api/posts", `{}`, 401, "log in first"},
		{"commenting without logging in", "POST", "/api/posts/1/contributions", `{"kind":"comment"}`, 401, "log in first"},
		{"deleting without logging in", "DELETE", "/api/contributions/1", "", 401, "log in first"},
		{"voting without logging in", "PUT", "/api/posts/1/vote", `{"vote":1}`, 401, "log in first"},
		{"voting on a comment without logging in", "PUT", "/api/contributions/1/vote", `{"vote":1}`, 401, "log in first"},
		{"a post that can't exist", "GET", "/api/posts/buddy", "", 404, "no such post"},
		{"near nowhere", "GET", "/api/posts/near", "", 400, "numbers"},
		{"near NaN", "GET", "/api/posts/near?lat=NaN&lng=1", "", 400, "isn't on the map"},
		{"an unknown order of the feed", "GET", "/api/posts?sort=worst", "", 400, "best"},
		{"a bad page of the best", "GET", "/api/posts?sort=best&skip=-1", "", 400, "skip"},
		{"a bad page of the feed", "GET", "/api/posts?before=x", "", 400, "id of a post"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			Mux().ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if w.Code != tt.wantStatus || !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s; want %d with %q", w.Code, w.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestOtherWebsitesAreBlocked(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	for site, want := range map[string]int{
		"same-origin": http.StatusNoContent,
		"cross-site":  http.StatusForbidden,
	} {
		r := httptest.NewRequest("POST", "/api/logout", nil)
		r.Header.Set("Sec-Fetch-Site", site) // browsers send this by themselves
		w := httptest.NewRecorder()
		Mux().ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", site, w.Code, want)
		}
	}
}

func TestSessionCookie(t *testing.T) {
	w := httptest.NewRecorder()
	setSessionCookie(w, "token", 60)
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 60 {
		t.Errorf("the cookie isn't safe: %s", c)
	}
}

func TestRequireUserRefusesVisitors(t *testing.T) {
	route := requireUser(func(http.ResponseWriter, *http.Request, auth.User) {
		t.Error("the route ran without a logged-in user")
	})
	w := httptest.NewRecorder()
	route(w, httptest.NewRequest("POST", "/", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d, want 401", w.Code)
	}
}
