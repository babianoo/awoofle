// Package auth is Awoofle's login system: the rules for usernames, emails
// and passwords, password hashing, and sessions.
//
// How staying logged in works: logging in creates a session, which is a
// random token. The browser keeps the token in a cookie and sends it with
// every request, and we look up whose it is. We only store a hash of the
// token, so someone who reads the database still can't log in as anyone.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
)

// SessionLife is how long you stay logged in after logging in.
const SessionLife = 30 * 24 * time.Hour

// ErrNoSession means the token belongs to no session, or to one that has
// expired. In other words: not logged in.
var ErrNoSession = errors.New("auth: no such session")

// User is what the rest of the code gets to know about a logged-in user. It
// has no email or password hash, so those can't end up in an answer by
// accident.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

// CreateSession logs a user in and returns the token for their cookie. This
// is the only time the token itself is available.
func CreateSession(ctx context.Context, userID int64) (token string, err error) {
	pool, err := db.Pool()
	if err != nil {
		return "", err
	}

	// Clear out this user's expired sessions now, because the free plan has
	// no background jobs that could do it.
	_, err = pool.Exec(ctx,
		`DELETE FROM sessions WHERE user_id = $1 AND expires_at <= now()`, userID)
	if err != nil {
		return "", fmt.Errorf("auth: delete expired sessions: %w", err)
	}

	token = rand.Text() // at least 128 random bits: impossible to guess
	_, err = pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		hashToken(token), userID, time.Now().Add(SessionLife))
	if err != nil {
		return "", fmt.Errorf("auth: create session: %w", err)
	}
	return token, nil
}

// UserByToken returns the user a cookie's token belongs to, or ErrNoSession
// if they aren't logged in.
func UserByToken(ctx context.Context, token string) (User, error) {
	pool, err := db.Pool()
	if err != nil {
		return User{}, err
	}

	var u User
	err = pool.QueryRow(ctx,
		`SELECT users.id, users.username
		 FROM sessions JOIN users ON users.id = sessions.user_id
		 WHERE sessions.token_hash = $1 AND sessions.expires_at > now()`,
		hashToken(token)).Scan(&u.ID, &u.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, fmt.Errorf("auth: look up session: %w", err)
	}
	return u, nil
}

// DeleteSession logs out the browser that has this token. The user's other
// browsers stay logged in. A token that doesn't exist is not an error.
func DeleteSession(ctx context.Context, token string) error {
	pool, err := db.Pool()
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hashToken(token))
	if err != nil {
		return fmt.Errorf("auth: delete session: %w", err)
	}
	return nil
}

// hashToken turns a token into the form we store. A fast hash is fine here,
// unlike for passwords: a token is random, so it can't be guessed.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
