package posts

import (
	"errors"
	"strings"
	"testing"
)

func TestCleanComment(t *testing.T) {
	for _, tt := range []struct{ name, body, want string }{
		{"spaces around it", "  So cute! \n", "So cute!"},
		{"line breaks stay", "Saw him today.\nHe was sleeping.\n\nSo cute!", "Saw him today.\nHe was sleeping.\n\nSo cute!"},
		{"but not a hundred of them", "a" + strings.Repeat("\n", 100) + "b", "a\n\nb"},
		{"also with spaces in between", "a\n \n\t\n \nb", "a\n\nb"},
		{"characters that can't be saved", "a\x00b", "ab"},
		{"Georgian at the max", strings.Repeat("ძ", 1000), strings.Repeat("ძ", 1000)},
	} {
		a := Addition{Kind: "comment", Body: tt.body}
		if err := a.clean(); err != nil || a.Body != tt.want {
			t.Errorf("%s: got %q, %v", tt.name, a.Body, err)
		}
	}
}

func TestCleanAddition(t *testing.T) {
	for _, tt := range []struct{ kind, body, want string }{
		{"nickname", "  Big \n Leo ", "Big Leo"},
		{"breed", "Mixed", "Mixed"},
		{"tendency", "loves\tkids", "loves kids"},
		{"ear_tag", "yellow", "yellow"},
		{"ear_tag", "none", "none"},
		{"notes", " Limps.\n\n\n\nFriendly ", "Limps.\n\nFriendly"},
	} {
		a := Addition{Kind: tt.kind, Body: tt.body, File: "tmp/1/a.jpg"}
		if err := a.clean(); err != nil || a.Body != tt.want || a.File != "" {
			t.Errorf("%s: got %+v, %v", tt.kind, a, err)
		}
	}
	photo := Addition{Kind: "photo", Body: "x", File: "tmp/1/a.jpg"}
	if err := photo.clean(); err != nil || photo.Body != "" {
		t.Errorf("photo: got %+v, %v", photo, err)
	}
}

func TestCleanFile(t *testing.T) {
	for file, want := range map[string]string{
		"tmp/1/a.jpg": "photo", "tmp/1/a.mp4": "video", "tmp/1/a.mov": "video", "tmp/1/a.webm": "video",
	} {
		for _, kind := range []string{"photo", "video"} { // what the page calls it doesn't matter
			a := Addition{Kind: kind, File: file}
			if err := a.clean(); err != nil || a.Kind != want {
				t.Errorf("%s as a %s: got a %s, %v", file, kind, a.Kind, err)
			}
		}
	}
}

func TestCleanLocation(t *testing.T) {
	a := Addition{Kind: "location", Body: "  Turtle \n Lake ", Lat: number(41.70049), Lng: number(404.75251)}
	if err := a.clean(); err != nil || a.Body != "Turtle Lake" || *a.Lat != 41.7 || *a.Lng != 44.753 {
		t.Errorf("got %q at %v, %v, %v", a.Body, *a.Lat, *a.Lng, err)
	}
	unnamed := Addition{Kind: "location", Body: " \u200b ", Lat: number(41.7), Lng: number(44.8)}
	if err := unnamed.clean(); err != nil || unnamed.Body != "" {
		t.Errorf("without a name: got %q, %v, so it won't be looked up", unnamed.Body, err)
	}
	nickname := Addition{Kind: "nickname", Body: "Leo", Lat: number(41.7), Lng: number(44.8)}
	if err := nickname.clean(); err != nil || nickname.Lat != nil || nickname.Lng != nil {
		t.Errorf("a nickname has a location: %+v, %v", nickname, err)
	}
}

func TestCleanAdditionRefuses(t *testing.T) {
	for name, a := range map[string]Addition{
		"an empty comment":       {Kind: "comment"},
		"only spaces":            {Kind: "comment", Body: " \n "},
		"an invisible comment":   {Kind: "comment", Body: "\u200b"},
		"a long comment":         {Kind: "comment", Body: strings.Repeat("a", 1001)},
		"no nickname":            {Kind: "nickname", Body: " "},
		"a long nickname":        {Kind: "nickname", Body: strings.Repeat("a", 41)},
		"a long breed":           {Kind: "breed", Body: strings.Repeat("a", 61)},
		"a long tendency":        {Kind: "tendency", Body: strings.Repeat("a", 81)},
		"long notes":             {Kind: "notes", Body: strings.Repeat("a", 2001)},
		"no ear tag picked":      {Kind: "ear_tag"},
		"an unknown ear tag":     {Kind: "ear_tag", Body: "purple"},
		"a photo without a file": {Kind: "photo", Body: "x"},
		"an unknown kind":        {Kind: "hat", Body: "red"},
		"no kind":                {Body: "hello"},
		"a location as text":     {Kind: "location", Body: "41.7, 44.8"},
		"half a location":        {Kind: "location", Lat: number(41.7)},
		"a location off the map": {Kind: "location", Lat: number(91), Lng: number(44.8)},
		"a long name of a place": {Kind: "location", Lat: number(41.7), Lng: number(44.8), Body: strings.Repeat("a", 61)},
	} {
		var inputErr InputError
		if err := a.clean(); !errors.As(err, &inputErr) {
			t.Errorf("%s: got %v, want an InputError", name, err)
		}
	}
}
