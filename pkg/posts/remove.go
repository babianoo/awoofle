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
	// needs the poster's nickname, and the map needs their location.
	ErrNeeded = errors.New("posts: the post needs this contribution")
)

// Remove deletes something a user added to a post, with the votes on it and
// its file. It returns ErrNotFound, ErrNotYours or ErrNeeded if it can't.
func Remove(ctx context.Context, userID, contributionID int64) error {
	pool, err := db.Pool()
	if err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit

	// Lock the post before the contribution. A merge does it in that order too;
	// the other way around, the two could wait for each other forever.
	var postID int64
	err = tx.QueryRow(ctx, `SELECT post_id FROM contributions WHERE id = $1`, contributionID).Scan(&postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("posts: find contribution: %w", err)
	}
	if postID, err = lockPost(ctx, tx, postID); err != nil {
		return err
	}

	// The conditions are in the DELETE itself, so nothing can change between
	// checking and deleting. The database deletes the votes along with it.
	var mediaKey *string
	var kind string
	err = tx.QueryRow(ctx,
		`DELETE FROM contributions WHERE id = $1 AND user_id = $2 AND NOT is_first
		 RETURNING media_key, kind`, contributionID, userID).Scan(&mediaKey, &kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return whyNotRemoved(ctx, tx, userID, contributionID)
	}
	if err != nil {
		return fmt.Errorf("posts: remove: %w", err)
	}
	if kind == "location" {
		if err := movePin(ctx, tx, postID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("posts: commit: %w", err)
	}

	// Delete the file last. The other way around, a problem with the database
	// would leave a post with a broken photo or video.
	if mediaKey != nil {
		deleteFiles(ctx, []string{*mediaKey})
	}
	return nil
}

func whyNotRemoved(ctx context.Context, q asker, userID, contributionID int64) error {
	var owner int64
	err := q.QueryRow(ctx, `SELECT user_id FROM contributions WHERE id = $1`, contributionID).Scan(&owner)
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
