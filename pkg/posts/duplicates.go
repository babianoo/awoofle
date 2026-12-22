package posts

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/grid"
	"github.com/babianoo/awoofle/pkg/votes"
)

// mergeLead is how many more people have to say "Same dog" than "Not the same
// dog" before two posts become one. It works the other way around too: with
// that many more against it, the suggestion disappears.
const mergeLead = 3

// Suggestion is another post that people say is about the same dog.
type Suggestion struct {
	Nearby
	Same    int        `json:"same"`    // how many people say it's the same dog
	NotSame int        `json:"notSame"` // and how many say it isn't
	MySame  votes.Vote `json:"mySame"`  // of the person who asks: Like means "Same dog"
}

// Suggestions returns the posts that may be about the same dog as this one,
// the most likely first. viewer is the id of the user who asks, or 0.
func Suggestions(ctx context.Context, postID, viewer int64) ([]Suggestion, error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, err
	}
	// A pair is saved once, with the newer post first, so this post can be on
	// either side. Whoever still says "Same dog" keeps seeing it, even with
	// many people against it. Otherwise they couldn't take that back.
	rows, err := pool.Query(ctx,
		`SELECT other, same, not_same, mine FROM (
		   SELECT CASE WHEN post_id = $1 THEN duplicate_of ELSE post_id END AS other,
		     count(*) FILTER (WHERE same) AS same,
		     count(*) FILTER (WHERE NOT same) AS not_same,
		     coalesce(sum(CASE WHEN same THEN 1 ELSE -1 END) FILTER (WHERE user_id = $2), 0) AS mine
		   FROM duplicate_votes WHERE post_id = $1 OR duplicate_of = $1 GROUP BY other
		 ) pairs
		 WHERE same > 0 AND (not_same - same < $3 OR mine = 1)
		 ORDER BY same - not_same DESC, other`, postID, viewer, mergeLead)
	if err != nil {
		return nil, fmt.Errorf("posts: suggestions: %w", err)
	}
	counts := map[int64]Suggestion{}
	var ids []int64
	var id int64
	var s Suggestion
	_, err = pgx.ForEachRow(rows, []any{&id, &s.Same, &s.NotSame, &s.MySame}, func() error {
		ids, counts[id] = append(ids, id), s
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("posts: suggestions: %w", err)
	}

	list, err := summarize(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	suggestions := make([]Suggestion, len(list)) // not nil: the page expects a list
	for i, summary := range list {
		suggestions[i] = counts[summary.ID]
		suggestions[i].Nearby = Nearby{Summary: summary, Nickname: summary.nickname}
	}
	return suggestions, nil
}

// VoteSame saves what a user thinks about two posts: Like means "Same dog",
// Dislike "Not the same dog", and None takes it back. The first "Same dog"
// makes the suggestion. If enough people agree, it merges the posts.
//
// It returns the id that the first post has from now on, and if the two are
// one post now. The error can be an InputError, ErrNotFound or
// votes.ErrBadVote.
func VoteSame(ctx context.Context, userID, postID, otherID int64, vote votes.Vote) (id int64, merged bool, err error) {
	if vote != votes.Like && vote != votes.Dislike && vote != votes.None {
		return 0, false, votes.ErrBadVote
	}
	if postID == otherID {
		return 0, false, InputError("Choose another dog, not this one.")
	}
	pool, err := db.Pool()
	if err != nil {
		return 0, false, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit
	if err := oneAtATime(ctx, tx); err != nil {
		return 0, false, err
	}

	// The page can be a bit old, so they may be merged already, even into each
	// other.
	if postID, err = follow(ctx, tx, postID); err != nil {
		return 0, false, err
	}
	if otherID, err = follow(ctx, tx, otherID); err != nil {
		return 0, false, err
	}
	if postID == otherID {
		return postID, true, nil
	}
	older, newer := min(postID, otherID), max(postID, otherID)

	if err := saveSame(ctx, tx, userID, older, newer, vote); err != nil {
		return 0, false, err
	}
	if err := mergeAgreed(ctx, tx, older, newer); err != nil {
		return 0, false, err
	}
	if id, err = follow(ctx, tx, postID); err != nil {
		return 0, false, err
	}
	otherNow, err := follow(ctx, tx, otherID)
	if err != nil {
		return 0, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, false, fmt.Errorf("posts: commit: %w", err)
	}
	return id, id == otherNow, nil
}

// oneAtATime makes everyone else who votes on "Same dog" wait until this
// transaction is done. Two votes at the same moment could otherwise both count
// one too few, or merge A into B while B is being merged into C.
//
// The number only has to be different from other locks like this one, and
// there are none yet.
func oneAtATime(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1)`); err != nil {
		return fmt.Errorf("posts: wait for other merges: %w", err)
	}
	return nil
}

func saveSame(ctx context.Context, tx pgx.Tx, userID, older, newer int64, vote votes.Vote) error {
	if vote == votes.None {
		_, err := tx.Exec(ctx,
			`DELETE FROM duplicate_votes WHERE user_id = $1 AND post_id = $2 AND duplicate_of = $3`, userID, newer, older)
		if err != nil {
			return fmt.Errorf("posts: take back same dog: %w", err)
		}
		return nil
	}

	suggested, meters, err := findPair(ctx, tx, older, newer)
	switch {
	case err != nil:
		return err
	case !suggested && vote == votes.Dislike:
		return InputError("Nobody says that it's the same dog anymore.")
	case !suggested && meters > nearMeters:
		return InputError("Those two dogs are too far apart.")
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO duplicate_votes (user_id, post_id, duplicate_of, same) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, post_id, duplicate_of) DO UPDATE SET same = EXCLUDED.same`,
		userID, newer, older, vote == votes.Like)
	if err != nil {
		return fmt.Errorf("posts: save same dog: %w", err)
	}
	return nil
}

// findPair returns if anyone voted on these two posts already, and how far
// apart they are.
func findPair(ctx context.Context, tx pgx.Tx, older, newer int64) (suggested bool, meters float64, err error) {
	var lat1, lng1, lat2, lng2 float64
	err = tx.QueryRow(ctx,
		`SELECT a.lat, a.lng, b.lat, b.lng,
		   EXISTS (SELECT 1 FROM duplicate_votes WHERE post_id = b.id AND duplicate_of = a.id)
		 FROM posts a, posts b WHERE a.id = $1 AND b.id = $2`, older, newer).
		Scan(&lat1, &lng1, &lat2, &lng2, &suggested)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, 0, ErrNotFound
	}
	if err != nil {
		return false, 0, fmt.Errorf("posts: find pair: %w", err)
	}
	return suggested, grid.Distance(lat1, lng1, lat2, lng2), nil
}
