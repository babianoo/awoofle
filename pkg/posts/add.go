package posts

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
)

const (
	maxComment = 1000
	// maxAddedPerDay is how many things one user can add to posts in 24
	// hours, comments included.
	maxAddedPerDay = 100
)

// ErrAddedTooMuch means the user added maxAddedPerDay things already.
var ErrAddedTooMuch = errors.New("posts: too many additions today")

// Addition is something a user adds to a post, which can be someone else's.
type Addition struct {
	Kind string `json:"kind"` // only "comment" for now
	Body string `json:"body"`
}

var manyEmptyLines = regexp.MustCompile(`\n\s*\n\s*\n`)

// clean tidies up the addition and checks it against the rules. It returns an
// InputError for the first rule that's broken.
func (a *Addition) clean() error {
	switch a.Kind {
	case "comment":
		a.Body = strings.TrimSpace(removeControls(a.Body))
		// One comment full of empty lines would push all the others away.
		a.Body = manyEmptyLines.ReplaceAllString(a.Body, "\n\n")
		if !hasVisibleText(a.Body) {
			return InputError("Write a comment first.")
		}
		return checkLength("A comment", a.Body, maxComment)
	default:
		return InputError("You can't add that to a dog.")
	}
}

// Add adds something to a post and returns it. It returns an InputError if it
// breaks a rule, ErrNotFound if there is no such post, or ErrAddedTooMuch.
//
// If the user added exactly the same thing to this post before, it returns
// that one, and isNew is false. That catches double taps, and sending again
// after the answer got lost on a bad connection.
func Add(ctx context.Context, userID, postID int64, a Addition) (added Contribution, isNew bool, err error) {
	if err := a.clean(); err != nil {
		return Contribution{}, false, err
	}
	pool, err := db.Pool()
	if err != nil {
		return Contribution{}, false, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit

	// This also makes the user's other additions wait until this one is done.
	// Otherwise two taps at the same moment would both find nothing yet.
	added = Contribution{Kind: a.Kind, Body: &a.Body, Mine: true}
	err = tx.QueryRow(ctx,
		`SELECT username FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID).Scan(&added.Username)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: lock user: %w", err)
	}

	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM posts WHERE id = $1)`, postID).Scan(&exists)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: find post: %w", err)
	}
	if !exists {
		return Contribution{}, false, ErrNotFound
	}

	err = tx.QueryRow(ctx,
		`SELECT id, created_at FROM contributions
		 WHERE post_id = $1 AND kind = $2 AND user_id = $3 AND body = $4 LIMIT 1`,
		postID, a.Kind, userID, a.Body).Scan(&added.ID, &added.CreatedAt)
	if err == nil {
		return added, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Contribution{}, false, fmt.Errorf("posts: find the same: %w", err)
	}

	// Making a post adds contributions too, all at the same moment as the
	// post. Those have their own limit (maxPerDay).
	var today int
	err = tx.QueryRow(ctx,
		`SELECT count(*) FROM contributions c JOIN posts ON posts.id = c.post_id
		 WHERE c.user_id = $1 AND c.created_at > now() - interval '24 hours'
		   AND c.created_at <> posts.created_at`, userID).Scan(&today)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: count today's additions: %w", err)
	}
	if today >= maxAddedPerDay {
		return Contribution{}, false, ErrAddedTooMuch
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO contributions (post_id, user_id, kind, body) VALUES ($1, $2, $3, $4)
		 RETURNING id, created_at`,
		postID, userID, a.Kind, a.Body).Scan(&added.ID, &added.CreatedAt)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: add: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Contribution{}, false, fmt.Errorf("posts: commit: %w", err)
	}
	return added, true, nil
}
