// Package geocode turns a place on the map into a name that people know, like
// "Kote Marjanishvili Street" or "Vake", for the titles of posts.
//
// It asks Nominatim, OpenStreetMap's free lookup service. Volunteers pay for
// it, and it blocks sites that break its rules, so read them before changing
// anything here: https://operations.osmfoundation.org/policies/nominatim/
//
// The rules this package takes care of:
//   - At most 1 request per second. See waitForTurn.
//   - Say who is asking, in the User-Agent.
//   - Be able to switch to another service quickly: set GEOCODER_URL to the
//     address of any service that answers like Nominatim.
//
// The rules the rest of the code has to follow: save the results, never use
// this for suggestions while someone types, and show "© OpenStreetMap
// contributors" to visitors.
package geocode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	publicNominatim = "https://nominatim.openstreetmap.org"
	userAgent       = "Awoofle (+https://awoofle.vercel.app)"
	timeout         = 5 * time.Second
)

// ErrNoArea means there is nothing with a name there, such as in the sea.
var ErrNoArea = errors.New("geocode: no area at this place")

// areaKinds are the parts of an address that make a good name, best first:
// small enough to be useful, big enough that people know it. House numbers are
// left out, because the location is meant to be rough.
var areaKinds = []string{
	"road", "neighbourhood", "quarter", "suburb", "city_district", "borough",
	"village", "hamlet", "town", "city", "municipality", "county", "state", "country",
}

// Area returns the name of the nearest bigger street in English, or of the
// area if no street with a name is near. It returns ErrNoArea if there is
// neither. Any other error means that the service didn't answer properly, and
// that trying again may work.
func Area(ctx context.Context, lat, lng float64) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := waitForTurn(ctx); err != nil {
		return "", fmt.Errorf("geocode: wait for turn: %w", err)
	}

	base := os.Getenv("GEOCODER_URL")
	if base == "" {
		base = publicNominatim
	}
	query := url.Values{
		"format":          {"jsonv2"},
		"lat":             {strconv.FormatFloat(lat, 'f', -1, 64)},
		"lon":             {strconv.FormatFloat(lng, 'f', -1, 64)},
		"zoom":            {"16"}, // bigger streets, but no alleys or houses
		"accept-language": {"en"},
	}
	req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(base, "/")+"/reverse?"+query.Encode(), nil)
	if err != nil {
		return "", fmt.Errorf("geocode: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("geocode: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("geocode: the service answered %s", resp.Status)
	}

	var answer struct {
		Error   string         `json:"error"` // set when there is nothing there
		Address map[string]any `json:"address"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&answer); err != nil {
		return "", fmt.Errorf("geocode: read the answer: %w", err)
	}
	if answer.Error != "" {
		return "", ErrNoArea
	}
	for _, kind := range areaKinds {
		if name, _ := answer.Address[kind].(string); name != "" {
			return name, nil
		}
	}
	return "", ErrNoArea
}

var (
	turnMu   sync.Mutex
	nextTurn time.Time
)

// waitForTurn keeps a second between requests. Vercel can run several copies
// of the program at once, and they can't see each other's turns. That is
// fine for as long as posts are rare; if they ever aren't, move this to the
// database or to a paid service.
func waitForTurn(ctx context.Context) error {
	turnMu.Lock()
	now := time.Now()
	turn := nextTurn
	if turn.Before(now) {
		turn = now
	}
	nextTurn = turn.Add(time.Second)
	turnMu.Unlock()

	select {
	case <-time.After(time.Until(turn)):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
