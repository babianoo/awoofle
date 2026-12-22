package posts

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func goodForm() Form {
	lat, lng := 41.70949, 44.75512
	return Form{ID: "3f2504e0-4f89-41d3-9a0c-0305e82c3301", Nickname: "Buddy", Lat: &lat, Lng: &lng}
}

func TestCleanTidiesUp(t *testing.T) {
	f := goodForm()
	f.Nickname = "  Big \n Buddy\x00 "
	f.Place = " \u200b "
	f.Tendencies = []string{" barks at cars ", "", "   "}
	f.Notes = "\n Limps a bit.\r\n\nFriendly! \n"
	if err := f.clean(); err != nil {
		t.Fatal(err)
	}
	if f.Nickname != "Big Buddy" {
		t.Errorf("nickname is %q", f.Nickname)
	}
	if f.Place != "" {
		t.Errorf("place is %q, so it won't be looked up", f.Place)
	}
	if !slices.Equal(f.Tendencies, []string{"barks at cars"}) {
		t.Errorf("tendencies are %q", f.Tendencies)
	}
	if f.Notes != "Limps a bit.\n\nFriendly!" {
		t.Errorf("notes are %q", f.Notes)
	}
	if *f.Lat != 41.709 || *f.Lng != 44.755 {
		t.Errorf("the location isn't rough: %v, %v", *f.Lat, *f.Lng)
	}
}

func TestCleanAccepts(t *testing.T) {
	for name, change := range map[string]func(*Form){
		"only what's required": func(f *Form) {},
		"a Georgian nickname":  func(f *Form) { f.Nickname = strings.Repeat("ბ", 40) },
		"an emoji nickname":    func(f *Form) { f.Nickname = "🐕" },
		"an ear tag":           func(f *Form) { f.EarTag = "green" },
		"no ear tag":           func(f *Form) { f.EarTag = "none" },
		"no nickname for a dog that's there already": func(f *Form) { f.Nickname, f.SameAs = " ", 12 },
		"everything at the max": func(f *Form) {
			f.Notes = strings.Repeat("ა", 2000)
			f.Tendencies = make10("x")
			f.Files = make([]string, 6)
		},
	} {
		f := goodForm()
		change(&f)
		if err := f.clean(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCleanRefuses(t *testing.T) {
	for name, change := range map[string]func(*Form){
		"no form id":             func(f *Form) { f.ID = "" },
		"a bad form id":          func(f *Form) { f.ID = "1234" },
		"no nickname":            func(f *Form) { f.Nickname = " " },
		"an invisible nickname":  func(f *Form) { f.Nickname = "\u200b\u200b" },
		"a long nickname":        func(f *Form) { f.Nickname = strings.Repeat("a", 41) },
		"no location":            func(f *Form) { f.Lat = nil },
		"a location off the map": func(f *Form) { f.Lat = number(91) },
		"two videos":             func(f *Form) { f.Files = []string{"tmp/1/a.mp4", "tmp/1/b.mov"} },
		"a long place":           func(f *Form) { f.Place = strings.Repeat("a", 61) },
		"a long breed":           func(f *Form) { f.Breed = strings.Repeat("a", 61) },
		"an unknown ear tag":     func(f *Form) { f.EarTag = "purple" },
		"a long tendency":        func(f *Form) { f.Tendencies = []string{strings.Repeat("a", 81)} },
		"too many tendencies":    func(f *Form) { f.Tendencies = append(make10("x"), "y") },
		"long notes":             func(f *Form) { f.Notes = strings.Repeat("a", 2001) },
		"too many photos":        func(f *Form) { f.Files = make([]string, 7) },
	} {
		f := goodForm()
		change(&f)
		var inputErr InputError
		if err := f.clean(); !errors.As(err, &inputErr) {
			t.Errorf("%s: got %v, want an InputError", name, err)
		}
	}
}

func TestRoughLocationAroundTheWorld(t *testing.T) {
	for typed, want := range map[float64]float64{44.7551: 44.755, 404.7551: 44.755, -315.2449: 44.755, -73.9654: -73.965} {
		if _, got := roughLocation(0, typed); got != want {
			t.Errorf("longitude %v became %v, want %v", typed, got, want)
		}
	}
}

func make10(text string) []string {
	return slices.Repeat([]string{text}, 10)
}

func number(n float64) *float64 { return &n }
