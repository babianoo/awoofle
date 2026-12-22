// Package votes saves likes and dislikes, on posts and on contributions (the
// nicknames, photos, comments and so on that people add to a post).
//
// Everyone has one vote on each thing. That's a rule in the database, which
// the UNIQUE lines of the votes table make sure of, so it holds even if the
// same person votes twice at the very same moment.
package votes

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/babianoo/awoofle/pkg/db"
)

// Vote is what someone thinks of a thing.
type Vote int

const (
	Like    Vote = 1
	Dislike Vote = -1
	None    Vote = 0 // no vote, or taking one back
)

var (
	// ErrBadVote means the vote isn't one of the three above.
	ErrBadVote = errors.New("votes: not a vote")
	// ErrNotFound means there is nothing with this id to vote on.
	ErrNotFound = errors.New("votes: nothing to vote on")
	// ErrOwn means the user tried to vote on something they wrote. The
	// ranking counts one like as real evidence, so liking your own things
	// would put them above new ones from others.
	ErrOwn = errors.New("votes: can't vote on your own things")
)

// Counts are the votes on one thing.
type Counts struct {
	Likes    int  `json:"likes"`
	Dislikes int  `json:"dislikes"`
	MyVote   Vote `json:"myVote"` // of the person who asks; None for visitors
}

// target is a kind of thing to vote on. Its parts go straight into the SQL, so
// they must never come from a request.
type target struct {
	column string // of the votes table
	find   string // gets the id and the owner of the thing with id $1
	lock   string // where that thing is, as long as you can vote on it; its id is $2
}

var (
	post = target{
		column: "post_id",
		// A post that was merged leads to the one it's in now.
		find: `SELECT id, user_id FROM posts WHERE id = (SELECT coalesce(merged_into, id) FROM posts WHERE id = $1)`,
		lock: `posts WHERE id = $2 AND merged_into IS NULL`,
	}
	contribution = target{
		column: "contribution_id",
		find:   `SELECT id, user_id FROM contributions WHERE id = $1`,
		lock:   `contributions WHERE id = $2`,
	}
)

// OnPost saves a user's vote on a post and returns the new counts. It can
// return any of the errors above.
func OnPost(ctx context.Context, userID, postID int64, vote Vote) (Counts, error) {
	return save(ctx, post, userID, postID, vote)
}

// OnContribution does the same for a contribution.
func OnContribution(ctx context.Context, userID, contributionID int64, vote Vote) (Counts, error) {
	return save(ctx, contribution, userID, contributionID, vote)
}

// save says what the user's vote is from now on, and not "one more like". So
// saving the same vote twice changes nothing.
func save(ctx context.Context, on target, userID, id int64, vote Vote) (Counts, error) {
	if vote != Like && vote != Dislike && vote != None {
		return Counts{}, ErrBadVote
	}
	pool, err := db.Pool()
	if err != nil {
		return Counts{}, err
	}

	var owner int64
	err = pool.QueryRow(ctx, on.find, id).Scan(&id, &owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return Counts{}, ErrNotFound
	}
	if err != nil {
		return Counts{}, fmt.Errorf("votes: find owner: %w", err)
	}
	if owner == userID {
		return Counts{}, ErrOwn
	}

	if vote == None {
		_, err = pool.Exec(ctx, `DELETE FROM votes WHERE user_id = $1 AND `+on.column+` = $2`, userID, id)
	} else {
		// FOR KEY SHARE waits if two posts are being merged right now. Merging
		// moves the votes, and would miss one that arrives in the middle.
		var saved pgconn.CommandTag
		saved, err = pool.Exec(ctx,
			`INSERT INTO votes (user_id, `+on.column+`, value)
			 SELECT $1::bigint, id, $3::smallint FROM `+on.lock+` FOR KEY SHARE
			 ON CONFLICT (user_id, `+on.column+`) DO UPDATE SET value = EXCLUDED.value`,
			userID, id, int(vote))
		if err == nil && saved.RowsAffected() == 0 {
			return Counts{}, ErrNotFound // it was deleted or merged a moment ago
		}
	}
	if err != nil {
		return Counts{}, fmt.Errorf("votes: save: %w", err)
	}

	counts := Counts{MyVote: vote}
	err = pool.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE value = 1), count(*) FILTER (WHERE value = -1)
		 FROM votes WHERE `+on.column+` = $1`, id).Scan(&counts.Likes, &counts.Dislikes)
	if err != nil {
		return Counts{}, fmt.Errorf("votes: count: %w", err)
	}
	return counts, nil
}
