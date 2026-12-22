package posts

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
)

var (
	// ErrNotYours means someone else added this contribution.
	ErrNotYours = errors.New("posts: someone else's contribution")
	// ErrNeeded means the post can't do without this contribution: the title
	// needs the poster's nickname, and the map needs the location.
	ErrNeeded = errors.New("posts: the post needs this contribution")
)

// Remove deletes something a user added to a post, with the votes on it and
// its photo. It returns ErrNotFound, ErrNotYours or ErrNeeded if it can't.
func Remove(ctx context.Context, userID, contributionID int64) error {
	pool, err := db.Pool()
	if err != nil {
		return err
	}

	// The conditions are in the DELETE itself, so nothing can change between
	// checking and deleting. The database deletes the votes along with it.
	var mediaKey *string
	err = pool.QueryRow(ctx,
		`DELETE FROM contributions
		 WHERE id = $1 AND user_id = $2 AND NOT is_first AND kind <> 'location'
		 RETURNING media_key`, contributionID, userID).Scan(&mediaKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return whyNotRemoved(ctx, userID, contributionID)
	}
	if err != nil {
		return fmt.Errorf("posts: remove: %w", err)
	}

	// Delete the photo last. The other way around, a problem with the
	// database would leave a post with a broken photo.
	if mediaKey != nil {
		deleteFiles(ctx, []string{*mediaKey})
	}
	return nil
}

func whyNotRemoved(ctx context.Context, userID, contributionID int64) error {
	pool, err := db.Pool()
	if err != nil {
		return err
	}
	var owner int64
	err = pool.QueryRow(ctx, `SELECT user_id FROM contributions WHERE id = $1`, contributionID).Scan(&owner)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("posts: find contribution: %w", err)
	case owner != userID:
		return ErrNotYours
	default:
		return ErrNeeded
	}
}
