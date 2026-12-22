package router

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Like in accounts_test.go, there is no database here.
func TestPostPageWithoutAPost(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	for path, wantStatus := range map[string]int{
		"/post/?id=1":     200, // nobody is logged in, so it's the page without the dog
		"/post?id=1":      200,
		"/post/":          404,
		"/post/?id=buddy": 404,
		"/post/buddy":     404,
	} {
		w := httptest.NewRecorder()
		Mux().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != wantStatus {
			t.Errorf("%s: got %d, want %d", path, w.Code, wantStatus)
		}
		if path == "/post/buddy" {
			continue // not a page
		}
		if !strings.Contains(w.Body.String(), `src="/js/post.js"`) {
			t.Errorf("%s: didn't get the page", path)
		}
		// Otherwise Vercel would give visitors a page made for someone who is
		// logged in.
		if got := w.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control is %q, want no-store", path, got)
		}
	}
}
