package auth

import (
	"fmt"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// bcryptCost sets how slow hashing is: each step up doubles the time. 12
// takes a fraction of a second, which nobody notices when logging in, but
// makes guessing millions of passwords hopeless.
const bcryptCost = 12

// HashPassword turns a password into the hash we store. The same password
// gives a different hash every time, because bcrypt mixes in random data
// (a "salt"), so two users with the same password can't be spotted.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("auth: hash password: %w", err)
	}
	return string(hash), nil
}

// PasswordMatches reports whether password is the one that hash was made
// from.
//
// When there is no such user, call it with an empty hash. It then does the
// same slow work and returns false. Otherwise a quick "wrong password" would
// tell a stranger that the account doesn't exist.
func PasswordMatches(hash, password string) bool {
	// No stored password is this long, but bcrypt would ignore everything
	// after the limit instead of saying no.
	if len(password) > maxPasswordBytes {
		return false
	}
	if hash == "" {
		bcrypt.CompareHashAndPassword(madeUpHash(), []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// madeUpHash is a hash that belongs to nobody, made on first use.
var madeUpHash = sync.OnceValue(func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("nobody's password"), bcryptCost)
	if err != nil {
		panic(err) // can't happen: the password is short and the cost is valid
	}
	return hash
})
