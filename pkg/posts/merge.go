package posts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Merged posts are a union-find. Every post is in a group of posts about the
// same dog, and the oldest one stands for the group. merged_into points to it,
// or is empty for the oldest one itself.
//
//   - find is follow: which post stands for this one?
//   - union is merge: make two groups one.
//
// If B goes into A after C went into B, C would point to B, and B to A. The
// longer such a chain, the slower an old link. So merge points C straight to A
// too (path compression). No chain is ever longer than one step, and follow
// doesn't need a loop.

// asker is the database itself, or a transaction.
type asker interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// follow returns the id of the post that this one was merged into, or its own
// id if it wasn't. It returns ErrNotFound if there is no such post.
func follow(ctx context.Context, q asker, postID int64) (id int64, err error) {
	err = q.QueryRow(ctx, `SELECT coalesce(merged_into, id) FROM posts WHERE id = $1`, postID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("posts: follow: %w", err)
	}
	return id, nil
}

// mergeAgreed merges the two posts if enough people say it's the same dog.
//
// That can be the last vote that another merge needed: the votes on "B is the
// same as C" become votes on "A is the same as C" when B goes into A. So it
// goes on until there is nothing left to merge.
func mergeAgreed(ctx context.Context, tx pgx.Tx, older, newer int64) error {
	var agreed bool
	err := tx.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE same) - count(*) FILTER (WHERE NOT same) >= $3
		 FROM duplicate_votes WHERE post_id = $1 AND duplicate_of = $2`, newer, older, mergeLead).Scan(&agreed)
	if err != nil {
		return fmt.Errorf("posts: count same dog: %w", err)
	}
	for agreed {
		if err := merge(ctx, tx, older, newer); err != nil {
			return err
		}
		err := tx.QueryRow(ctx,
			`SELECT post_id, duplicate_of FROM duplicate_votes WHERE post_id = $1 OR duplicate_of = $1
			 GROUP BY post_id, duplicate_of
			 HAVING count(*) FILTER (WHERE same) - count(*) FILTER (WHERE NOT same) >= $2
			 ORDER BY post_id LIMIT 1`, older, mergeLead).Scan(&newer, &older)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("posts: find the next merge: %w", err)
		}
	}
	return nil
}

// merge moves everything from the newer post to the older one. It's part of a
// transaction, so if anything fails, both posts stay as they were.
func merge(ctx context.Context, tx pgx.Tx, older, newer int64) error {
	exec := func(what, sql string, args ...any) error {
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			return fmt.Errorf("posts: merge: %s: %w", what, err)
		}
		return nil
	}

	// Wait for everyone who is adding something or voting right now, and make
	// others wait until the merge is done. See lockPost, and save in pkg/votes.
	if err := exec("lock posts", `SELECT 1 FROM posts WHERE id IN ($1, $2) ORDER BY id FOR UPDATE`, older, newer); err != nil {
		return err
	}
	inOlder, err := lockParts(ctx, tx, older)
	if err != nil {
		return err
	}
	inNewer, err := lockParts(ctx, tx, newer)
	if err != nil {
		return err
	}

	// What both posts have stays there once, with the votes of both.
	//
	// ON CONFLICT DO NOTHING is for people who voted on both. They keep the
	// vote on the older one. Votes that would be on someone's own things now
	// are left out, because nobody can vote on those.
	extra, kept := findDoubles(inOlder, inNewer)
	err = exec("votes on doubles",
		`INSERT INTO votes (user_id, contribution_id, value, created_at)
		 SELECT v.user_id, c.id, v.value, v.created_at
		 FROM unnest($1::bigint[], $2::bigint[]) AS double (extra, kept)
		 JOIN votes v ON v.contribution_id = double.extra
		 JOIN contributions c ON c.id = double.kept
		 WHERE v.user_id <> c.user_id
		 ON CONFLICT DO NOTHING`, extra, kept)
	if err != nil {
		return err
	}
	// The database deletes the votes on them too.
	if err := exec("delete doubles", `DELETE FROM contributions WHERE id = ANY($1::bigint[])`, extra); err != nil {
		return err
	}

	// Everything else moves over, and takes its votes along. A post has only
	// one "first" nickname and location, and those are the older post's.
	err = exec("move contributions",
		`UPDATE contributions SET post_id = $1, is_first = false WHERE post_id = $2`, older, newer)
	if err != nil {
		return err
	}

	// The votes on the dogs themselves, with the same rules as above.
	err = exec("move votes",
		`INSERT INTO votes (user_id, post_id, value, created_at)
		 SELECT v.user_id, posts.id, v.value, v.created_at
		 FROM votes v JOIN posts ON posts.id = $1
		 WHERE v.post_id = $2 AND v.user_id <> posts.user_id
		 ON CONFLICT DO NOTHING`, older, newer)
	if err != nil {
		return err
	}
	if err := exec("delete old votes", `DELETE FROM votes WHERE post_id = $1`, newer); err != nil {
		return err
	}

	// The days when people saw it. They may have seen both on the same day.
	err = exec("move sightings",
		`INSERT INTO sightings (post_id, user_id, day)
		 SELECT $1, user_id, day FROM sightings WHERE post_id = $2
		 ON CONFLICT DO NOTHING`, older, newer)
	if err != nil {
		return err
	}
	if err := exec("delete old sightings", `DELETE FROM sightings WHERE post_id = $1`, newer); err != nil {
		return err
	}

	// "The newer one is the same dog as C" is now about the older one.
	err = exec("move same dog votes",
		`INSERT INTO duplicate_votes (user_id, post_id, duplicate_of, same, created_at)
		 SELECT user_id, greatest(other, $1), least(other, $1), same, created_at
		 FROM (
		   SELECT *, CASE WHEN post_id = $2 THEN duplicate_of ELSE post_id END AS other
		   FROM duplicate_votes WHERE post_id = $2 OR duplicate_of = $2
		 ) moving
		 WHERE other <> $1
		 ON CONFLICT DO NOTHING`, older, newer)
	if err != nil {
		return err
	}
	err = exec("delete old same dog votes", `DELETE FROM duplicate_votes WHERE post_id = $1 OR duplicate_of = $1`, newer)
	if err != nil {
		return err
	}

	// The best location may be one from the newer post now.
	if err := movePin(ctx, tx, older); err != nil {
		return err
	}

	// The second half is the path compression.
	return exec("point to the older post",
		`UPDATE posts SET merged_into = $1 WHERE id = $2 OR merged_into = $2`, older, newer)
}

// part is what merge needs to know about a contribution.
type part struct {
	id, userID int64
	kind, body string // for a location, body is the spot and not its name
}

// lockParts returns a post's contributions. Nobody can delete them or vote on
// them until the merge is done.
func lockParts(ctx context.Context, tx pgx.Tx, postID int64) ([]part, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, user_id, kind,
		   CASE WHEN kind = 'location' THEN concat(lat, ' ', lng) ELSE coalesce(body, '') END
		 FROM contributions WHERE post_id = $1 ORDER BY id FOR UPDATE`, postID)
	if err != nil {
		return nil, fmt.Errorf("posts: merge: lock contributions: %w", err)
	}
	parts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (p part, err error) {
		err = row.Scan(&p.id, &p.userID, &p.kind, &p.body)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("posts: merge: lock contributions: %w", err)
	}
	return parts, nil
}

// findDoubles returns what's in both posts: the ids in the newer post, which
// are extra, and the ids of the same things in the older post, which stay. A
// hash map makes that O(n), without comparing everything with everything.
func findDoubles(older, newer []part) (extra, kept []int64) {
	extra, kept = []int64{}, []int64{} // not nil, which would be NULL in the SQL
	ids := map[part]int64{}
	for _, p := range older {
		if key, ok := p.key(); ok {
			if _, found := ids[key]; !found {
				ids[key] = p.id
			}
		}
	}
	for _, p := range newer {
		key, ok := p.key()
		if !ok {
			continue
		}
		if id, found := ids[key]; found {
			extra, kept = append(extra, p.id), append(kept, id)
		}
	}
	return extra, kept
}

// key returns what two contributions have in common if they're the same thing.
// ok is false for photos and videos, which never are. The rules are the ones of findSame:
// notes and comments are only the same if one person wrote both.
func (p part) key() (key part, ok bool) {
	switch p.kind {
	case "nickname", "breed", "ear_tag", "tendency", "location":
		return part{kind: p.kind, body: strings.ToLower(p.body)}, true
	case "notes", "comment":
		return part{kind: p.kind, body: p.body, userID: p.userID}, true
	}
	return part{}, false
}
