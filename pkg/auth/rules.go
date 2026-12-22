package auth

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

// InputError is a broken rule about something the user typed. Its text is a
// sentence written for the user, so it's safe to show on the page. Any other
// kind of error is our problem and belongs in the logs.
type InputError string

func (e InputError) Error() string { return string(e) }

const (
	minPasswordChars = 8
	// bcrypt can't take more than this. It's bytes, not characters: an
	// English letter is 1 byte, a Georgian one is 3.
	maxPasswordBytes = 72
	// The longest address that email servers accept.
	maxEmailBytes = 254
)

// Only plain English letters, digits and _. Other alphabets have letters
// that look the same (a Cyrillic "а" and a Latin "a"), which would let
// someone copy another user's name. No @, so a username can't be mistaken
// for an email when logging in.
var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)

// ValidateUsername checks a username picked at sign up.
func ValidateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return InputError("Usernames are 3 to 20 characters long and can only have English letters, numbers and _.")
	}
	return nil
}

// CleanEmail returns the email the way we store it: lowercase, with no
// spaces around it. It only checks that the text looks like an email, not
// that the address exists.
func CleanEmail(email string) (string, error) {
	const invalid = InputError("That doesn't look like an email address.")

	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > maxEmailBytes {
		return "", invalid
	}
	// Go and Postgres can disagree on the lowercase form of unusual
	// letters, and the database refuses emails it doesn't see as lowercase.
	for i := range len(email) {
		if email[i] >= utf8.RuneSelf {
			return "", invalid
		}
	}
	// ParseAddress also accepts "Saba <saba@x.com>", so check that the
	// address it found is everything that was typed.
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", invalid
	}
	// ParseAddress accepts "saba@gmail", which is nearly always a typo.
	_, domain, _ := strings.Cut(email, "@")
	if !strings.Contains(domain, ".") {
		return "", invalid
	}
	return email, nil
}

// ValidatePassword checks a password picked at sign up.
func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordChars {
		return InputError("Passwords need at least 8 characters.")
	}
	if len(password) > maxPasswordBytes {
		return InputError("That password is too long. Use at most 72 English characters, or about 24 in other alphabets.")
	}
	return nil
}
