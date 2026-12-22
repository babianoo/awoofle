package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/babianoo/awoofle/pkg/db"
)

var (
	// ErrUsernameTaken means someone has this username already, maybe with
	// different upper/lowercase.
	ErrUsernameTaken = errors.New("auth: username is taken")
	// ErrEmailTaken means there is already an account with this email.
	ErrEmailTaken = errors.New("auth: email is taken")
	// ErrWrongLogin means there is no such user or the password is wrong. It
	// deliberately doesn't say which.
	ErrWrongLogin = errors.New("auth: wrong login or password")
)

// CreateUser signs someone up. It returns an InputError if what they typed
// breaks a rule, or ErrUsernameTaken or ErrEmailTaken.
func CreateUser(ctx context.Context, email, username, password string) (User, error) {
	// Phone keyboards like to add a space after a word.
	username = strings.TrimSpace(username)
	if err := ValidateUsername(username); err != nil {
		return User{}, err
	}
	email, err := CleanEmail(email)
	if err != nil {
		return User{}, err
	}
	if err := ValidatePassword(password); err != nil {
		return User{}, err
	}

	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}
	pool, err := db.Pool()
	if err != nil {
		return User{}, err
	}

	// Don't check first whether the name is free: two people could both be
	// told "yes" at the same moment. Just try, and let the database refuse.
	user := User{Username: username}
	err = pool.QueryRow(ctx,
		`INSERT INTO users (email, username, password_hash) VALUES ($1, $2, $3) RETURNING id`,
		email, username, hash).Scan(&user.ID)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// The names of the rules in db/migrations that were broken.
		switch pgErr.ConstraintName {
		case "users_username_lower_idx":
			return User{}, ErrUsernameTaken
		case "users_email_key":
			return User{}, ErrEmailTaken
		}
	}
	if err != nil {
		return User{}, fmt.Errorf("auth: create user: %w", err)
	}
	return user, nil
}

// CheckLogin returns the user with this email or username, if the password
// is right. Otherwise it returns ErrWrongLogin.
func CheckLogin(ctx context.Context, login, password string) (User, error) {
	user, hash, err := findLogin(ctx, login)
	if err != nil {
		return User{}, err
	}
	// If there's no such user, hash is empty. PasswordMatches still takes
	// its time then, so don't skip it.
	if !PasswordMatches(hash, password) {
		return User{}, ErrWrongLogin
	}
	return user, nil
}

// findLogin looks up the user and password hash for an email or username. If
// there is no such user, the hash is empty.
func findLogin(ctx context.Context, login string) (user User, hash string, err error) {
	// Something that breaks the rules can't be anyone's email or username,
	// so there's no need to ask the database.
	login = strings.TrimSpace(login)
	query := `SELECT id, username, password_hash FROM users WHERE lower(username) = lower($1)`
	if strings.Contains(login, "@") {
		query = `SELECT id, username, password_hash FROM users WHERE email = $1`
		if login, err = CleanEmail(login); err != nil {
			return User{}, "", nil
		}
	} else if ValidateUsername(login) != nil {
		return User{}, "", nil
	}

	pool, err := db.Pool()
	if err != nil {
		return User{}, "", err
	}
	err = pool.QueryRow(ctx, query, login).Scan(&user.ID, &user.Username, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", nil
	}
	if err != nil {
		return User{}, "", fmt.Errorf("auth: find user: %w", err)
	}
	return user, hash, nil
}
