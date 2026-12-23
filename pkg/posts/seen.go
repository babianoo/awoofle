package posts

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
)

const (
	// notSeenDays is after how many days without a sighting a dog goes on the
	// "Not seen lately" list.
	notSeenDays = 14
	// maxSeenPerDay is how many dogs one user can see in a day. Otherwise one
	// person could take every dog off that list.
	maxSeenPerDay = 30
)

// ErrSawTooMany means the user saw maxSeenPerDay dogs today already.
var ErrSawTooMany = errors.New("posts: too many sightings today")

// Seen says when somebody last saw a dog.
//
// It only has the day, and never says who it was or where. A fresh place would
// help someone who wants to hurt the dog.
type Seen struct {
	LastSeen      string `json:"lastSeen"`      // the day in Tbilisi, like "2026-12-23"
	DaysUnseen    int    `json:"daysUnseen"`    // how long ago that was, 0 for today
	NotSeenLately bool   `json:"notSeenLately"` // it's at least notSeenDays
}

// today is the day in Tbilisi. The database's own clock is in UTC, where a new
// day starts at 4 in the morning for us.
const today = `(now() AT TIME ZONE 'Asia/Tbilisi')::date`

// seenJoin adds seen.day to a query on posts: the last day somebody saw the dog.
// Posting a dog counts, and so does adding a location: people only do that when
// they saw it.
const seenJoin = `
	CROSS JOIN LATERAL (
	  SELECT greatest(
	    (posts.created_at AT TIME ZONE 'Asia/Tbilisi')::date,
	    (SELECT max(day) FROM sightings WHERE sightings.post_id = posts.id),
	    (SELECT max((c.created_at AT TIME ZONE 'Asia/Tbilisi')::date)
	     FROM contributions c WHERE c.post_id = posts.id AND c.kind = 'location')
	  ) AS day
	) seen`

// seenColumns are the columns for Seen, in the order of its fields.
var seenColumns = fmt.Sprintf(`to_char(seen.day, 'YYYY-MM-DD'), %[1]s - seen.day, %[1]s - seen.day >= %[2]d`, today, notSeenDays)

func (s *Seen) columns() []any {
	return []any{&s.LastSeen, &s.DaysUnseen, &s.NotSeenLately}
}

// MarkSeen saves that a user saw a dog today, or takes that back. It returns
// when the dog was last seen now, or ErrNotFound or ErrSawTooMany.
func MarkSeen(ctx context.Context, userID, postID int64, saw bool) (seen Seen, err error) {
	pool, err := db.Pool()
	if err != nil {
		return Seen{}, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Seen{}, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit
	if _, err := lockUser(ctx, tx, userID); err != nil {
		return Seen{}, err
	}
	if postID, err = lockPost(ctx, tx, postID); err != nil {
		return Seen{}, err
	}

	if saw {
		var others int
		err = tx.QueryRow(ctx,
			`SELECT count(*) FROM sightings WHERE user_id = $1 AND day = `+today+` AND post_id <> $2`,
			userID, postID).Scan(&others)
		if err != nil {
			return Seen{}, fmt.Errorf("posts: count sightings: %w", err)
		}
		if others >= maxSeenPerDay {
			return Seen{}, ErrSawTooMany
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO sightings (post_id, user_id, day) VALUES ($1, $2, `+today+`) ON CONFLICT DO NOTHING`, postID, userID)
	} else {
		_, err = tx.Exec(ctx,
			`DELETE FROM sightings WHERE post_id = $1 AND user_id = $2 AND day = `+today, postID, userID)
	}
	if err != nil {
		return Seen{}, fmt.Errorf("posts: save sighting: %w", err)
	}

	err = tx.QueryRow(ctx,
		`SELECT `+seenColumns+` FROM posts `+seenJoin+` WHERE posts.id = $1`, postID).Scan(seen.columns()...)
	if err != nil {
		return Seen{}, fmt.Errorf("posts: last seen: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Seen{}, fmt.Errorf("posts: commit: %w", err)
	}
	return seen, nil
}

// NotSeenLately returns the dogs that nobody saw for notSeenDays or longer, one
// page at a time. The ones that were gone the longest come first. skip is how
// many you got already.
func NotSeenLately(ctx context.Context, skip int) (list []Summary, more bool, err error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, false, err
	}
	// Get one more than fits on the page, to see if there is a next page.
	rows, err := pool.Query(ctx,
		`SELECT posts.id FROM posts `+seenJoin+`
		 WHERE posts.merged_into IS NULL AND `+today+` - seen.day >= $1
		 ORDER BY seen.day, posts.id LIMIT $2 OFFSET $3`, notSeenDays, pageSize+1, skip)
	if err != nil {
		return nil, false, fmt.Errorf("posts: not seen lately: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, false, fmt.Errorf("posts: not seen lately: %w", err)
	}
	if len(ids) > pageSize {
		ids, more = ids[:pageSize], true
	}
	list, err = summarize(ctx, pool, ids)
	return list, more, err
}
