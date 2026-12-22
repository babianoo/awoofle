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

func TestCleanAdditionRefuses(t *testing.T) {
	for name, a := range map[string]Addition{
		"an empty comment":     {Kind: "comment"},
		"only spaces":          {Kind: "comment", Body: " \n "},
		"an invisible comment": {Kind: "comment", Body: "\u200b"},
		"a long comment":       {Kind: "comment", Body: strings.Repeat("a", 1001)},
		"an unknown kind":      {Kind: "hat", Body: "red"},
		"no kind":              {Body: "hello"},
		"a location, not yet":  {Kind: "location", Body: "41.7, 44.8"},
	} {
		var inputErr InputError
		if err := a.clean(); !errors.As(err, &inputErr) {
			t.Errorf("%s: got %v, want an InputError", name, err)
		}
	}
}
