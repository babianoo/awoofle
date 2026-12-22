package geocode

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// These tests talk to a pretend service, never to the real Nominatim: its
// rules don't allow automatic requests.
func pretendService(t *testing.T, status int, answer string) *http.Request {
	t.Helper()
	var got http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = *r
		w.WriteHeader(status)
		fmt.Fprint(w, answer)
	}))
	t.Cleanup(server.Close)
	t.Setenv("GEOCODER_URL", server.URL+"/")
	nextTurn = time.Time{} // don't make each test wait a second
	return &got
}

func TestArea(t *testing.T) {
	for _, tt := range []struct{ name, answer, want string }{
		{"a street", `{"address":{"road":"Kote Marjanishvili Street","quarter":"Kveda Chugureti","suburb":"Chugureti District","city":"Tbilisi"}}`, "Kote Marjanishvili Street"},
		{"a village", `{"address":{"village":"Dzegvi","county":"Mtskheta","country":"Georgia"}}`, "Dzegvi"},
		{"a path without a name", `{"address":{"quarter":"Vake","suburb":"Vake District","city":"Tbilisi"}}`, "Vake"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pretendService(t, 200, tt.answer)
			got, err := Area(t.Context(), 41.71, 44.75)
			if got != tt.want || err != nil {
				t.Errorf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestAreaFollowsTheRules(t *testing.T) {
	request := pretendService(t, 200, `{"address":{"suburb":"Vake"}}`)
	if _, err := Area(t.Context(), 41.71, 44.75); err != nil {
		t.Fatal(err)
	}
	if got := request.UserAgent(); got != userAgent {
		t.Errorf("User-Agent is %q, so they can't tell who is asking", got)
	}
	q := request.URL.Query()
	if request.URL.Path != "/reverse" || q.Get("lat") != "41.71" || q.Get("lon") != "44.75" {
		t.Errorf("asked for %s", request.URL)
	}

	start := time.Now()
	if _, err := Area(t.Context(), 41.71, 44.75); err != nil {
		t.Fatal(err)
	}
	if waited := time.Since(start); waited < 900*time.Millisecond {
		t.Errorf("the second request came after %v, want 1 second", waited)
	}
}

func TestAreaProblems(t *testing.T) {
	pretendService(t, 200, `{"error":"Unable to geocode"}`)
	if _, err := Area(t.Context(), 0, 0); !errors.Is(err, ErrNoArea) {
		t.Errorf("in the sea: got %v, want ErrNoArea", err)
	}
	// Being blocked or a broken answer is not the user's fault, so it must
	// not look like "there's nothing there".
	for status, answer := range map[int]string{429: "", 200: "<html>"} {
		pretendService(t, status, answer)
		if _, err := Area(t.Context(), 0, 0); err == nil || errors.Is(err, ErrNoArea) {
			t.Errorf("status %d: got %v, want another error", status, err)
		}
	}
}
