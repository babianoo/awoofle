package pages

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/babianoo/awoofle/pkg/posts"
)

func text(kind, body string) posts.Contribution {
	return posts.Contribution{Kind: kind, Body: &body, Username: "saba"}
}

func write(t *testing.T, post *posts.Post) string {
	t.Helper()
	var page strings.Builder
	if err := WritePost(&page, post); err != nil {
		t.Fatal(err)
	}
	return page.String()
}

func TestWritePost(t *testing.T) {
	page := write(t, &posts.Post{
		ID: 12, Title: "Not this one", PosterTitle: "Buddy near Vake", Username: "saba",
		Contributions: []posts.Contribution{
			text("nickname", "Buddy"),
			text("tendency", "Sits patiently"),
			text("tendency", "Likes kids"),
			text("notes", "Lives behind\nthe bakery!"),
			text("breed", "Labrador"),
			{Kind: "photo", URL: "https://photos.example/media/other.jpg", Username: "rex"},
			{Kind: "photo", URL: "https://photos.example/media/one.jpg", Username: "saba"},
			{Kind: "photo", URL: "https://photos.example/media/two.jpg", Username: "saba"},
		},
	})
	for _, want := range []string{
		`<title>Buddy near Vake – Awoofle</title>`,
		`<meta property="og:title" content="Buddy near Vake">`,
		`<meta property="og:description" content="Labrador. Sits patiently, Likes kids. Lives behind the bakery! Posted by saba on Awoofle.">`,
		`<meta property="og:url" content="https://awoofle.vercel.app/post/?id=12">`,
		`<meta property="og:image" content="https://photos.example/media/one.jpg">`,
		`content="summary_large_image"`,
		`src="/js/post.js"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't have %s", want)
		}
	}
}

func TestWritePostWithoutPhotoOrDetails(t *testing.T) {
	page := write(t, &posts.Post{ID: 1, Title: "Not this one", PosterTitle: "Rex near Gldani", Username: "saba"})
	for _, want := range []string{
		`<meta property="og:description" content="Posted by saba on Awoofle.">`,
		`<meta property="og:image" content="https://awoofle.vercel.app/logo/exported/logo-512.png">`,
		`content="summary"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't have %s", want)
		}
	}
}

func TestCardIgnoresWhatOthersAdded(t *testing.T) {
	other := text("notes", "Buy cheap shoes")
	other.Username = "rex"
	page := write(t, &posts.Post{
		ID: 1, Title: "Not this one", PosterTitle: "Buddy near Vake", Username: "saba",
		Contributions: []posts.Contribution{other, {Kind: "photo", URL: "https://photos.example/media/shoes.jpg", Username: "rex"}},
	})
	if strings.Contains(page, "shoes") {
		t.Error("someone else's addition is on the card")
	}
}

func TestWritePostWithoutPost(t *testing.T) {
	page := write(t, nil)
	if !strings.Contains(page, `<title>Dog – Awoofle</title>`) || strings.Contains(page, "og:url") {
		t.Error("the page isn't the general one")
	}
}

func TestCodeInAPostIsOnlyText(t *testing.T) {
	bad := `"><script>alert(1)</script></title>`
	page := write(t, &posts.Post{
		ID: 1, Title: "Not this one", PosterTitle: bad, Username: "saba",
		Contributions: []posts.Contribution{text("notes", bad)},
	})
	if strings.Contains(page, "<script>alert") {
		t.Error("code from a post got into the page")
	}
}

func TestShorten(t *testing.T) {
	for _, tt := range []struct {
		text string
		max  int
		want string
	}{
		{"good dog", 8, "good dog"},
		{"good dog, really", 12, "good dog…"},
		{"gooooooooood", 5, "gooo…"},
		{"კარგი ძაღლი არის", 13, "კარგი ძაღლი…"},
	} {
		got := shorten(tt.text, tt.max)
		if got != tt.want || utf8.RuneCountInString(got) > tt.max {
			t.Errorf("shorten(%q, %d) = %q; want %q", tt.text, tt.max, got, tt.want)
		}
	}
}
