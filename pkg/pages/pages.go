// Package pages has the pages that Go fills in before sending them. All other
// pages are plain files.
//
// Only a dog's page needs this. When someone shares a link, Discord, WhatsApp
// and others read the page to make a card with a title, a text and a photo.
// They don't run JavaScript, so that has to be in the page from the start.
// They only get a general card now, because only logged-in users can see dogs
// (see postPage in pkg/router).
// Everything else on the page still comes from js/post.js.
package pages

import (
	_ "embed" // for go:embed
	"fmt"
	"html/template"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/babianoo/awoofle/pkg/posts"
)

// siteURL is where the live site is. The apps need full addresses.
const siteURL = "https://awoofle.vercel.app"

// maxDetails is how many letters of a dog's details go in the card. The apps
// cut off long texts anyway, each at a different length.
const maxDetails = 200

//go:embed post.html
var postHTML string

// html/template makes what users wrote safe to put in the page, so a
// "nickname" with code in it is only shown as text.
var postPage = template.Must(template.New("post.html").Parse(postHTML))

// card is what the apps show of a link.
type card struct {
	Title       string
	Description string
	URL         string // empty if there is no such post
	Image       string
	BigImage    bool // show the image big, and not as a small square
}

// byPoster returns what the poster wrote. The card for shared links only shows
// that. Anyone can add things to a post, and could otherwise put their own text
// or photo on the card of someone else's dog.
func byPoster(post *posts.Post) (own []posts.Contribution) {
	for _, c := range post.Contributions {
		if c.Username == post.Username {
			own = append(own, c)
		}
	}
	return own
}

// WritePost writes a dog's page. With nil, the card is about Awoofle in
// general: for a post that doesn't exist, or that we couldn't load.
func WritePost(w io.Writer, post *posts.Post) error {
	return postPage.Execute(w, postCard(post))
}

func postCard(post *posts.Post) card {
	c := card{
		Title:       "Dog",
		Description: "Awoofle is a place for shelterless dogs.",
		Image:       siteURL + "/logo/exported/logo-512.png",
	}
	if post == nil {
		return c
	}

	c.Title = post.PosterTitle
	c.URL = fmt.Sprintf("%s/post/?id=%d", siteURL, post.ID)
	c.Description = "Posted by " + post.Username + " on Awoofle."
	if details := details(post); details != "" {
		c.Description = details + " " + c.Description
	}
	for _, contribution := range byPoster(post) {
		if contribution.Kind == "photo" {
			c.Image, c.BigImage = contribution.URL, true
			break
		}
	}
	return c
}

// details puts the breed, the tendencies and the notes in one short text,
// like "Labrador. Sits patiently, likes kids. Lives behind the bakery."
func details(post *posts.Post) string {
	ofKind := func(kind string) (texts []string) {
		for _, c := range byPoster(post) {
			if c.Kind == kind && c.Body != nil {
				texts = append(texts, *c.Body)
			}
		}
		return texts
	}

	var sentences []string
	for _, kind := range []string{"breed", "tendency", "notes"} {
		// Fields also turns the line breaks in notes into spaces.
		text := strings.Join(strings.Fields(strings.Join(ofKind(kind), ", ")), " ")
		if text == "" {
			continue
		}
		if !strings.ContainsAny(text[len(text)-1:], ".!?") {
			text += "."
		}
		sentences = append(sentences, text)
	}
	return shorten(strings.Join(sentences, " "), maxDetails)
}

// shorten cuts text to at most max letters, after a whole word if it can.
func shorten(text string, max int) string {
	// Count letters and not bytes: a Georgian letter takes 3 bytes.
	if utf8.RuneCountInString(text) <= max {
		return text
	}
	short := string([]rune(text)[:max-1]) // leaves room for the "…"
	if space := strings.LastIndex(short, " "); space > 0 {
		short = short[:space]
	}
	return strings.TrimRight(short, " .,") + "…"
}
