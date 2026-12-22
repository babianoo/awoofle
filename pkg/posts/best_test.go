package posts

import (
	"strings"
	"testing"
	"time"

	"github.com/babianoo/awoofle/pkg/votes"
)

var now = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

// entry makes a contribution that's one hour old.
func entry(id int64, kind, body string, likes, dislikes int) Contribution {
	return Contribution{
		ID: id, Kind: kind, Body: &body, CreatedAt: now.Add(-time.Hour),
		Counts: votes.Counts{Likes: likes, Dislikes: dislikes},
	}
}

func first(c Contribution) Contribution {
	c.IsFirst = true
	return c
}

func old(c Contribution) Contribution {
	c.CreatedAt = now.Add(-100 * time.Hour)
	return c
}

// sorted returns the texts in order, with a "-" in front of hidden ones.
func sorted(contributions ...Contribution) string {
	sortContributions(contributions, now)
	var texts []string
	for _, c := range contributions {
		if c.Hidden {
			texts = append(texts, "-"+*c.Body)
		} else {
			texts = append(texts, *c.Body)
		}
	}
	return strings.Join(texts, " ")
}

func TestSortContributions(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   []Contribution
		want string
	}{
		{"the best first", []Contribution{
			entry(1, "tendency", "none", 0, 0), entry(2, "tendency", "one", 1, 0), entry(3, "tendency", "many", 40, 10),
		}, "many one none"},
		{"without votes, the oldest first", []Contribution{
			entry(2, "breed", "b", 0, 0), entry(1, "breed", "a", 0, 0),
		}, "a b"},
		{"but the newest comment", []Contribution{
			entry(1, "comment", "old", 0, 0), entry(2, "comment", "new", 0, 0), entry(3, "comment", "liked", 1, 0),
		}, "liked new old"},
		{"kinds stay together", []Contribution{
			entry(1, "tendency", "t", 0, 0), entry(2, "breed", "b", 0, 0), entry(3, "tendency", "u", 9, 0),
		}, "b u t"},
		{"a dislike puts it below no votes", []Contribution{
			entry(1, "breed", "bad", 0, 1), entry(2, "breed", "new", 0, 0),
		}, "new bad"},
	} {
		if got := sorted(tt.in...); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestTitleNickname(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   []Contribution
		want string // the first one is for the title
	}{
		{"2 likes aren't enough", []Contribution{
			first(entry(1, "nickname", "Leonard", 0, 0)), entry(2, "nickname", "Leo", 2, 0),
		}, "Leonard Leo"},
		{"3 likes are", []Contribution{
			first(entry(1, "nickname", "Leonard", 0, 0)), entry(2, "nickname", "Leo", 3, 0),
		}, "Leo Leonard"},
		{"unless the first one is better", []Contribution{
			first(entry(1, "nickname", "Leonard", 5, 0)), entry(2, "nickname", "Leo", 3, 0),
		}, "Leonard Leo"},
		{"3 likes and many dislikes", []Contribution{
			first(entry(1, "nickname", "Leonard", 0, 0)), entry(2, "nickname", "Rude", 3, 9),
		}, "Leonard -Rude"},
		{"the best of the ones with enough likes", []Contribution{
			first(entry(1, "nickname", "Leonard", 0, 0)), entry(2, "nickname", "One", 1, 0),
			entry(3, "nickname", "Leo", 4, 1), entry(4, "nickname", "Lion", 3, 1),
		}, "Leo Lion One Leonard"},
		{"a disliked first one stays if nothing else is good enough", []Contribution{
			first(old(entry(1, "nickname", "Leonard", 0, 9))), entry(2, "nickname", "Leo", 2, 0), entry(3, "nickname", "Lion", 0, 0),
		}, "Leonard Leo Lion"},
	} {
		if got := sorted(tt.in...); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestShouldHide(t *testing.T) {
	for _, tt := range []struct {
		name string
		c    Contribution
		want bool
	}{
		{"old, without votes", old(entry(1, "photo", "", 0, 0)), false},
		{"old, as many likes as dislikes", old(entry(1, "photo", "", 2, 2)), false},
		{"old and disliked", old(entry(1, "photo", "", 0, 1)), true},
		{"new, 2 dislikes", entry(1, "photo", "", 0, 2), false},
		{"new, 3 dislikes", entry(1, "photo", "", 0, 3), true},
		{"new, 3 dislikes but 3 likes", entry(1, "photo", "", 3, 3), false},
		{"the poster's nickname", first(old(entry(1, "nickname", "", 0, 9))), false},
		{"the poster's location", first(old(entry(1, "location", "", 0, 9))), false},
		{"a new location with 1 dislike", entry(1, "location", "", 0, 1), true},
		{"a new location with as many likes", entry(1, "location", "", 1, 1), false},
	} {
		if got := shouldHide(tt.c, now); got != tt.want {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}
