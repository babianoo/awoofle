package posts

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/babianoo/awoofle/pkg/storage"
)

// InputError is a broken rule about something the user typed or picked. Its
// text is a sentence written for the user, so it's safe to show on the page.
type InputError string

func (e InputError) Error() string { return string(e) }

const (
	maxNickname   = 40
	maxPlace      = 60
	maxBreed      = 60
	maxTendency   = 80
	maxTendencies = 10
	maxNotes      = 2000
	maxFiles      = 6 // photos and videos together
	maxVideos     = 1 // one can be as big as a hundred photos
)

// earTags are the ear tags a dog can have. Dogs in Georgia get one when they
// are vaccinated and neutered, and the color depends on who did it.
//
// js/ear-tags.js has the same list with the names to show.
var earTags = []string{"none", "yellow", "green", "blue", "red", "orange", "black", "white"}

// Form is what the "New post" page sends.
type Form struct {
	// ID is a random UUID that the page makes once per form. Sending the
	// same form twice makes only one post.
	ID       string `json:"formId"`
	Nickname string `json:"nickname"`
	// Pointers, so that a missing location isn't mistaken for 0, 0, which is
	// a real place in the sea near Africa.
	Lat        *float64 `json:"lat"`
	Lng        *float64 `json:"lng"`
	Place      string   `json:"place"` // what people call the place, or empty
	Breed      string   `json:"breed"`
	EarTag     string   `json:"earTag"` // one of earTags, or empty for "not sure"
	Tendencies []string `json:"tendencies"`
	Notes      string   `json:"notes"`
	Files      []string `json:"files"` // the keys that POST /api/uploads gave out
	// SameAs is the id of the dog that this is, if it's there already. Then
	// the form is added to that one, and doesn't need a nickname. 0 for a new
	// dog.
	SameAs int64 `json:"sameAs"`
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// clean tidies up the form and checks it against the rules. It returns an
// InputError for the first rule that's broken.
func (f *Form) clean() error {
	if !uuidPattern.MatchString(f.ID) {
		return InputError("Something is wrong with this form. Please reload the page.")
	}

	f.Nickname = oneLine(f.Nickname)
	if !hasVisibleText(f.Nickname) {
		if f.SameAs == 0 {
			return InputError("Give the dog a nickname.")
		}
		f.Nickname = ""
	}
	if err := checkLength("The nickname", f.Nickname, maxNickname); err != nil {
		return err
	}

	var err error
	if f.Lat, f.Lng, f.Place, err = cleanLocation(f.Lat, f.Lng, f.Place); err != nil {
		return err
	}

	f.Breed = oneLine(f.Breed)
	if err := checkLength("The breed", f.Breed, maxBreed); err != nil {
		return err
	}

	if f.EarTag != "" && !slices.Contains(earTags, f.EarTag) {
		return InputError("Pick one of the ear tag colors.")
	}

	var tendencies []string
	for _, tendency := range f.Tendencies {
		tendency = oneLine(tendency)
		if err := checkLength("Each tendency", tendency, maxTendency); err != nil {
			return err
		}
		if hasVisibleText(tendency) {
			tendencies = append(tendencies, tendency)
		}
	}
	if len(tendencies) > maxTendencies {
		return InputError(fmt.Sprintf("A post can have up to %d tendencies.", maxTendencies))
	}
	f.Tendencies = tendencies

	f.Notes = strings.TrimSpace(removeControls(f.Notes))
	if err := checkLength("The notes", f.Notes, maxNotes); err != nil {
		return err
	}

	return checkFiles(len(f.Files), countVideos(f.Files))
}

// checkFiles checks how many files one person adds to a dog. videos is how many
// of them are videos.
func checkFiles(files, videos int) error {
	if files > maxFiles {
		return InputError(fmt.Sprintf("You can add up to %d photos and videos to a dog.", maxFiles))
	}
	if videos > maxVideos {
		return InputError("You can add only one video to a dog.")
	}
	return nil
}

func countVideos(files []string) (videos int) {
	for _, key := range files {
		if storage.IsVideo(key) {
			videos++
		}
	}
	return videos
}

// mediaKind returns the kind of contribution that a file makes.
func mediaKind(key string) string {
	if storage.IsVideo(key) {
		return "video"
	}
	return "photo"
}

// cleanLocation checks a location and makes it rough, and tidies up what the
// user calls the place. If they didn't say, the name is empty, and has to be
// looked up.
func cleanLocation(lat, lng *float64, place string) (*float64, *float64, string, error) {
	if lat == nil || lng == nil {
		return nil, nil, "", InputError("Pick the dog's location on the map.")
	}
	if !onMap(*lat, *lng) {
		return nil, nil, "", InputError("That location isn't on the map.")
	}
	roughLat, roughLng := roughLocation(*lat, *lng)

	place = oneLine(place)
	if !hasVisibleText(place) {
		place = ""
	}
	return &roughLat, &roughLng, place, checkLength("The name of the place", place, maxPlace)
}

// roughLocation rounds a location to 3 decimals, which is about 100 meters.
// An exact spot could help someone who wants to hurt the dog.
//
// Other people see even less: only the middle of the grid square (see blur).
// This is as rough as "Is this the same dog?" can work with.
func roughLocation(lat, lng float64) (float64, float64) {
	// A map that was dragged around the world gives longitudes like 404
	// instead of 44.
	lng = math.Mod(math.Mod(lng+180, 360)+360, 360) - 180
	return math.Round(lat*1000) / 1000, math.Round(lng*1000) / 1000
}

// oneLine puts text on one line, with single spaces.
func oneLine(text string) string {
	return strings.Join(strings.Fields(removeControls(text)), " ")
}

// removeControls removes characters that aren't text, except line breaks and
// tabs. One of them, the zero character, can't be saved in Postgres at all.
func removeControls(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}

// hasVisibleText is false for empty text, and also for text made only of
// characters that show nothing.
func hasVisibleText(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsGraphic(r) && !unicode.IsSpace(r)
	})
}

// checkLength counts characters, not bytes: a Georgian letter is 3 bytes.
func checkLength(what, text string, most int) error {
	if utf8.RuneCountInString(text) > most {
		return InputError(fmt.Sprintf("%s can have up to %d characters.", what, most))
	}
	return nil
}
