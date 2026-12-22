package posts

import (
	"slices"
	"testing"
)

func TestFindDoubles(t *testing.T) {
	const ann, bob = 1, 2
	older := []part{
		{1, ann, "nickname", "Leonard"},
		{2, ann, "breed", "Mixed"},
		{3, ann, "tendency", "Barks at cars"},
		{4, ann, "notes", "Lives here"},
		{5, bob, "comment", "So cute!"},
		{6, ann, "photo", ""},
		{7, ann, "location", "41.7 44.8"},
		{8, ann, "nickname", "ლეო"},
	}
	newer := []part{
		{11, bob, "nickname", "LEONARD"},       // the same, in capitals
		{12, bob, "nickname", "Mixed"},         // a nickname isn't a breed
		{13, bob, "breed", "mixed"},            // the same
		{14, bob, "tendency", "Barks at cats"}, // almost the same
		{15, bob, "notes", "Lives here"},       // two people can write the same notes
		{16, bob, "comment", "So cute!"},       // one person wrote it on both
		{17, ann, "comment", "So cute!"},       // someone else did
		{18, ann, "photo", ""},                 // photos have no text, but aren't the same
		{19, ann, "location", "41.701 44.8"},   // 100 meters away
		{20, bob, "nickname", "ლეო"},
		{21, bob, "location", "41.7 44.8"}, // the same spot
	}

	extra, kept := findDoubles(older, newer)
	if want := []int64{11, 13, 16, 20, 21}; !slices.Equal(extra, want) {
		t.Errorf("extra = %v, want %v", extra, want)
	}
	if want := []int64{1, 2, 5, 8, 7}; !slices.Equal(kept, want) {
		t.Errorf("kept = %v, want %v", kept, want)
	}

	// Postgres sees nil as NULL, and "= ANY(NULL)" isn't true or false.
	if extra, kept := findDoubles(nil, nil); extra == nil || kept == nil {
		t.Error("findDoubles returned nil, want empty lists")
	}
}
