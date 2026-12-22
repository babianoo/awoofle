package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	valid := []string{"saba", "Saba", "abc", "dog_lover_99", strings.Repeat("a", 20)}
	invalid := []string{
		"", "ab", strings.Repeat("a", 21),
		"saba@x.com", "two words", "saba\n", " saba", "a-b-c",
		"s\u0430ba", // the second letter is a Cyrillic "а"
		"საბა",
	}
	for _, name := range valid {
		if err := ValidateUsername(name); err != nil {
			t.Errorf("%q should be allowed, got: %v", name, err)
		}
	}
	for _, name := range invalid {
		wantInputError(t, name, ValidateUsername(name))
	}
}

func TestCleanEmail(t *testing.T) {
	valid := map[string]string{
		"a@x.com":              "a@x.com",
		"  Saba@Example.COM\n": "saba@example.com",
		"first.last+dog@x.ge":  "first.last+dog@x.ge",
	}
	for typed, want := range valid {
		got, err := CleanEmail(typed)
		if err != nil || got != want {
			t.Errorf("CleanEmail(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}

	invalid := []string{
		"", "saba", "@x.com", "saba@", "saba@gmail", "a@b@x.com", "a b@x.com",
		"Saba <saba@x.com>", "<saba@x.com>", "a@x.com, b@x.com", "საბა@x.com",
		strings.Repeat("a", 250) + "@x.com",
	}
	for _, typed := range invalid {
		_, err := CleanEmail(typed)
		wantInputError(t, typed, err)
	}
}

func TestValidatePassword(t *testing.T) {
	t.Parallel() // bcrypt is slow on purpose
	valid := []string{
		"12345678",
		"რვა ასოა",              // 8 characters, more than 8 bytes
		strings.Repeat("a", 72), // exactly the limit
		strings.Repeat("ა", 24), // 24 letters of 3 bytes: also exactly the limit
	}
	invalid := []string{
		"", "1234567",
		"აბგ", // 9 bytes, but only 3 characters
		strings.Repeat("a", 73),
		strings.Repeat("ა", 25),
	}
	for _, password := range valid {
		if err := ValidatePassword(password); err != nil {
			t.Errorf("%q should be allowed, got: %v", password, err)
		}
		// Every password we allow must be one bcrypt can take.
		if _, err := HashPassword(password); err != nil {
			t.Errorf("HashPassword(%q): %v", password, err)
		}
	}
	for _, password := range invalid {
		wantInputError(t, password, ValidatePassword(password))
	}
}

func TestPasswordMatches(t *testing.T) {
	t.Parallel() // bcrypt is slow on purpose
	longest := strings.Repeat("a", maxPasswordBytes)
	hash := mustHash(t, "good dog 123")
	longestHash := mustHash(t, longest)

	tests := []struct {
		name, hash, password string
		want                 bool
	}{
		{"right password", hash, "good dog 123", true},
		{"wrong password", hash, "good dog 124", false},
		{"different case", hash, "Good dog 123", false},
		{"empty password", hash, "", false},
		{"longest password", longestHash, longest, true},
		{"longest password plus one", longestHash, longest + "a", false},
		{"no such user", "", "good dog 123", false},
		{"no such user, the made-up password", "", "nobody's password", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PasswordMatches(tt.hash, tt.password); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashPasswordIsSalted(t *testing.T) {
	t.Parallel() // bcrypt is slow on purpose
	if mustHash(t, "good dog 123") == mustHash(t, "good dog 123") {
		t.Error("the same password gave the same hash twice")
	}
}

func mustHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

// wantInputError checks that what was typed is refused, with an error that's
// meant for the user.
func wantInputError(t *testing.T, typed string, err error) {
	t.Helper()
	var inputErr InputError
	if !errors.As(err, &inputErr) {
		t.Errorf("%q should be refused with an InputError, got: %v", typed, err)
	}
}
