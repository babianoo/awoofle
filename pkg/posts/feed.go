package posts

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/rank"
)

// pageSize is how many posts the feed gets at once.
const pageSize = 20

// Summary is what the feed shows of a post.
type Summary struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Photo     string    `json:"photo,omitempty"` // empty if it has none
	Video     string    `json:"video,omitempty"` // only if it has no photo
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
	Likes     int       `json:"likes"` // of the dog and everything about it
	Dislikes  int       `json:"dislikes"`
	Seen

	nickname string // the one in the title
}

// Newest returns the newest posts, one page at a time. For the next page, pass
// the id of the last post you got as before; for the first page, pass 0. more
// tells whether there is a next page.
//
// It asks for posts older than a certain one, and not for "page 2", because
// new posts push the others down: page 2 would then start with posts you've
// already seen.
func Newest(ctx context.Context, before int64) (list []Summary, more bool, err error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, false, err
	}
	// Get one more than fits on the page, to see if there is a next page.
	rows, err := pool.Query(ctx,
		`SELECT id FROM posts
		 WHERE merged_into IS NULL AND ($1::bigint = 0 OR id < $1::bigint)
		 ORDER BY id DESC LIMIT $2`, before, pageSize+1)
	if err != nil {
		return nil, false, fmt.Errorf("posts: newest: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, false, fmt.Errorf("posts: newest: %w", err)
	}
	if len(ids) > pageSize {
		ids, more = ids[:pageSize], true
	}
	list, err = summarize(ctx, pool, ids)
	return list, more, err
}

// voted is a post with the votes on the dog itself.
type voted struct {
	id              int64
	likes, dislikes int
}

// compareDogs says which of two posts is first under Best, in the feed and in
// the map's list. With the same score, it's the newest.
func compareDogs(a, b voted) int {
	return cmp.Or(
		rank.Compare(a.likes, a.dislikes, b.likes, b.dislikes),
		cmp.Compare(b.id, a.id),
	)
}

// Best returns the posts with the best score, one page at a time. skip is how
// many you got already.
//
// Only the votes on the dog itself count, and not the ones on its photos,
// comments and so on. Otherwise a dog with many popular comments would beat
// one that people like more.
//
// The order can change between two pages, when people vote. So a page can
// have a post that you got before.
func Best(ctx context.Context, skip int) (list []Summary, more bool, err error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, false, err
	}

	rows, err := pool.Query(ctx,
		`SELECT posts.id, count(*) FILTER (WHERE votes.value = 1), count(*) FILTER (WHERE votes.value = -1)
		 FROM posts LEFT JOIN votes ON votes.post_id = posts.id
		 WHERE posts.merged_into IS NULL GROUP BY posts.id`)
	if err != nil {
		return nil, false, fmt.Errorf("posts: count votes: %w", err)
	}
	all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (v voted, err error) {
		err = row.Scan(&v.id, &v.likes, &v.dislikes)
		return v, err
	})
	if err != nil {
		return nil, false, fmt.Errorf("posts: count votes: %w", err)
	}

	skip = min(skip, len(all)) // so that a huge number can't cause trouble
	best := rank.Top(all, skip+pageSize+1, compareDogs)
	best = best[min(skip, len(best)):]
	if len(best) > pageSize {
		best, more = best[:pageSize], true
	}

	ids := make([]int64, len(best))
	for i, v := range best {
		ids[i] = v.id
	}
	list, err = summarize(ctx, pool, ids)
	return list, more, err
}

// summarize returns what the feed shows of these posts, in the same order.
func summarize(ctx context.Context, pool *pgxpool.Pool, ids []int64) ([]Summary, error) {
	list := make([]Summary, 0, len(ids)) // not nil: the page expects a list
	if len(ids) == 0 {
		return list, nil
	}

	rows, err := pool.Query(ctx,
		`SELECT posts.id, posts.area, users.username, posts.created_at, v.likes, v.dislikes, `+seenColumns+`
		 FROM posts
		 JOIN users ON users.id = posts.user_id `+seenJoin+`
		 CROSS JOIN LATERAL (
		   SELECT count(*) FILTER (WHERE value = 1) AS likes,
		     count(*) FILTER (WHERE value = -1) AS dislikes
		   FROM votes WHERE post_id = posts.id
		     OR contribution_id IN (SELECT id FROM contributions WHERE contributions.post_id = posts.id)
		 ) v
		 WHERE posts.id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("posts: summarize: %w", err)
	}
	areas := map[int64]string{}
	found := map[int64]Summary{}
	var s Summary
	var area string
	columns := append([]any{&s.ID, &area, &s.Username, &s.CreatedAt, &s.Likes, &s.Dislikes}, s.Seen.columns()...)
	_, err = pgx.ForEachRow(rows, columns, func() error {
		areas[s.ID], found[s.ID] = area, s
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("posts: summarize: %w", err)
	}

	bests, err := findBest(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		s, ok := found[id]
		if !ok {
			continue // deleted a moment ago
		}
		s.nickname = bests[id].nickname
		s.Title = title(s.nickname, areas[id])
		if s.Photo, s.Video, err = bests[id].picture(); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}
