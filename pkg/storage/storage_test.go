package storage

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// Making a link sends nothing to R2, so these tests work with made-up
// settings and without internet.
func setFakeSettings(t *testing.T) {
	t.Setenv("R2_ACCOUNT_ID", "account")
	t.Setenv("R2_ACCESS_KEY_ID", "id")
	t.Setenv("R2_SECRET_ACCESS_KEY", "secret")
	t.Setenv("R2_BUCKET", "bucket")
	t.Setenv("R2_PUBLIC_URL", "https://files.example.com/")
}

func TestNewUpload(t *testing.T) {
	setFakeSettings(t)
	upload, err := NewUpload(t.Context(), 7, "image/jpeg", 1234)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^tmp/7/[a-z0-9]{26}\.jpg$`).MatchString(upload.Key) {
		t.Errorf("unexpected key %q", upload.Key)
	}

	link, err := url.Parse(upload.URL)
	if err != nil {
		t.Fatal(err)
	}
	// If the size or the type drops out of the signature, R2 stops checking
	// it, and nothing else would look wrong.
	if got := link.Query().Get("X-Amz-SignedHeaders"); got != "content-length;content-type;host" {
		t.Errorf("the link only fixes %q", got)
	}
	if got := link.Query().Get("X-Amz-Expires"); got != "600" {
		t.Errorf("the link lasts %s seconds, want 600", got)
	}

	second, err := NewUpload(t.Context(), 7, "image/jpeg", 1234)
	if err != nil || second.Key == upload.Key {
		t.Errorf("two uploads got the same key %q (%v)", second.Key, err)
	}
}

func TestNewUploadRefuses(t *testing.T) {
	setFakeSettings(t)
	for _, tt := range []struct {
		contentType string
		size        int64
		want        error
	}{
		{"text/html", 100, ErrFileType},
		{"image/svg+xml", 100, ErrFileType}, // can contain code
		{"", 100, ErrFileType},
		{"image/jpeg", 0, ErrFileSize},
		{"image/jpeg", -1, ErrFileSize},
		{"image/jpeg", 5<<20 + 1, ErrFileSize},
		{"video/mp4", 50<<20 + 1, ErrFileSize},
		{"video/x-msvideo", 100, ErrFileType},
	} {
		if _, err := NewUpload(t.Context(), 7, tt.contentType, tt.size); !errors.Is(err, tt.want) {
			t.Errorf("%q with %d bytes: got %v, want %v", tt.contentType, tt.size, err, tt.want)
		}
	}
}

func TestNewUploadOfVideos(t *testing.T) {
	setFakeSettings(t)
	for contentType, extension := range map[string]string{
		"video/mp4": "mp4", "video/webm": "webm", "video/quicktime": "mov",
	} {
		upload, err := NewUpload(t.Context(), 7, contentType, 50<<20)
		if err != nil || !strings.HasSuffix(upload.Key, "."+extension) || !IsVideo(upload.Key) {
			t.Errorf("%s: got %q, %v", contentType, upload.Key, err)
		}
	}
	if IsVideo("media/abc.jpg") {
		t.Error("a photo is a video")
	}
}

func TestPublicURL(t *testing.T) {
	setFakeSettings(t)
	got, err := PublicURL("media/dog.jpg")
	if want := "https://files.example.com/media/dog.jpg"; got != want || err != nil {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
}

func TestMissingSettings(t *testing.T) {
	setFakeSettings(t)
	t.Setenv("R2_BUCKET", "")
	if _, err := NewUpload(t.Context(), 7, "image/jpeg", 1234); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("got %v, want ErrNotConfigured", err)
	}
}

// Keep must refuse these before it asks R2 for anything.
func TestKeepRefusesOtherPeoplesFiles(t *testing.T) {
	setFakeSettings(t)
	for _, key := range []string{
		"tmp/8/abc.jpg",      // another user's upload
		"tmp/77/abc.jpg",     // starts with the right number
		"media/abc.jpg",      // a photo from someone's post
		"tmp/7/../8/abc.jpg", // tricks
		"tmp/7/abc.jpg?x=1", "", "tmp/7/",
	} {
		if _, err := Keep(t.Context(), 7, key); !errors.Is(err, ErrNoUpload) {
			t.Errorf("%q: got %v, want ErrNoUpload", key, err)
		}
	}
}
