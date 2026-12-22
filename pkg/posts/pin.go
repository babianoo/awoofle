package posts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/grid"
	"github.com/babianoo/awoofle/pkg/votes"
)

// A dog can have many locations, and the pin is at the best one. The post has
// its own copy of that location, together with its grid square. So finding
// dogs nearby is still 9 lookups, and doesn't have to count any votes.
//
// The price is that the copy has to change whenever the best location does:
// when someone adds a location, votes on one or deletes one, and when two posts
// become one. All of these use movePin.

// movePin puts a post's pin at its best location, which is usually where it is
// already.
//
// It always works that out from all the votes, and doesn't only look at what
// just changed. So even if it was skipped once because of a problem, the next
// time puts everything right.
func movePin(ctx context.Context, tx pgx.Tx, postID int64) error {
	// One at a time for each post. Two people can vote at the same moment, and
	// whoever is second has to count the vote of the first one too.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM posts WHERE id = $1 FOR NO KEY UPDATE`, postID); err != nil {
		return fmt.Errorf("posts: lock pin: %w", err)
	}

	rows, err := tx.Query(ctx,
		`SELECT c.id, c.kind, c.body, c.lat, c.lng, c.is_first, c.created_at,
		   count(*) FILTER (WHERE v.value = 1), count(*) FILTER (WHERE v.value = -1)
		 FROM contributions c LEFT JOIN votes v ON v.contribution_id = c.id
		 WHERE c.post_id = $1 AND c.kind = 'location'
		 GROUP BY c.id`, postID)
	if err != nil {
		return fmt.Errorf("posts: get locations: %w", err)
	}
	locations, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (c Contribution, err error) {
		err = row.Scan(&c.ID, &c.Kind, &c.Body, &c.Lat, &c.Lng, &c.IsFirst, &c.CreatedAt, &c.Likes, &c.Dislikes)
		return c, err
	})
	if err != nil {
		return fmt.Errorf("posts: get locations: %w", err)
	}

	best, ok := bestLocation(locations)
	if !ok {
		return nil // the pin stays where it is
	}
	// The name is only missing for posts from before 005_locations.sql.
	_, err = tx.Exec(ctx,
		`UPDATE posts SET lat = $2, lng = $3, cell = $4, area = coalesce($5, area) WHERE id = $1`,
		postID, best.Lat, best.Lng, grid.Cell(*best.Lat, *best.Lng), best.Body)
	if err != nil {
		return fmt.Errorf("posts: move pin: %w", err)
	}
	return nil
}

// bestLocation returns the location for the pin. It's the one that the dog's
// page shows as the current one, because both use the same order. ok is false if
// there is none.
func bestLocation(locations []Contribution) (best Contribution, ok bool) {
	sortContributions(locations, time.Now())
	for _, c := range locations {
		if !c.Hidden && c.Lat != nil && c.Lng != nil {
			return c, true
		}
	}
	return Contribution{}, false
}

// VoteOnContribution saves a vote like votes.OnContribution, and moves the pin
// if the vote changed which location is the best.
func VoteOnContribution(ctx context.Context, userID, contributionID int64, vote votes.Vote) (votes.Counts, error) {
	counts, err := votes.OnContribution(ctx, userID, contributionID, vote)
	if err != nil {
		return counts, err
	}

	pool, err := db.Pool()
	if err != nil {
		return votes.Counts{}, err
	}
	var postID int64
	err = pool.QueryRow(ctx,
		`SELECT post_id FROM contributions WHERE id = $1 AND kind = 'location'`, contributionID).Scan(&postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return counts, nil // a vote on something else, like a nickname
	}
	if err != nil {
		return votes.Counts{}, fmt.Errorf("posts: find location: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return votes.Counts{}, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit
	if postID, err = lockPost(ctx, tx, postID); err != nil {
		return votes.Counts{}, err
	}
	if err := movePin(ctx, tx, postID); err != nil {
		return votes.Counts{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return votes.Counts{}, fmt.Errorf("posts: commit: %w", err)
	}
	return counts, nil
}
