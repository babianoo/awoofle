// Package posts makes and reads posts. A post is one dog: a place, and a list
// of contributions, which are the nickname, photos, notes and so on. Nobody
// edits a post; later, other people add contributions to it and vote on them.
package posts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/storage"
)

// pageSize is how many posts the feed gets at once.
const pageSize = 20

// ErrNotFound means there is no post with this id.
var ErrNotFound = errors.New("posts: no such post")

// Post is a dog's page: the post and everything in it.
type Post struct {
	ID            int64          `json:"id"`
	Title         string         `json:"title"` // "Buddy near Vake"
	Area          string         `json:"area"`
	Lat           float64        `json:"lat"`
	Lng           float64        `json:"lng"`
	Username      string         `json:"username"` // who posted it
	CreatedAt     time.Time      `json:"createdAt"`
	Contributions []Contribution `json:"contributions"` // oldest first
}

// Contribution is one thing somebody added to a post. Which fields it has
// depends on its kind: a location has Lat and Lng, a photo or video has a
// URL, and everything else has a Body.
type Contribution struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Body      *string   `json:"body,omitempty"`
	Lat       *float64  `json:"lat,omitempty"`
	Lng       *float64  `json:"lng,omitempty"`
	URL       string    `json:"url,omitempty"`
	IsFirst   bool      `json:"isFirst,omitempty"` // the poster's own nickname
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
}

// Summary is what the feed shows of a post.
type Summary struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Photo     string    `json:"photo,omitempty"` // empty if it has none
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
}

func title(nickname, area string) string {
	return nickname + " near " + area
}

// Get returns one post with everything in it, or ErrNotFound.
func Get(ctx context.Context, id int64) (Post, error) {
	pool, err := db.Pool()
	if err != nil {
		return Post{}, err
	}

	post := Post{ID: id}
	err = pool.QueryRow(ctx,
		`SELECT posts.area, posts.lat, posts.lng, users.username, posts.created_at
		 FROM posts JOIN users ON users.id = posts.user_id
		 WHERE posts.id = $1`, id).
		Scan(&post.Area, &post.Lat, &post.Lng, &post.Username, &post.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, fmt.Errorf("posts: get post: %w", err)
	}

	rows, err := pool.Query(ctx,
		`SELECT c.id, c.kind, c.body, c.lat, c.lng, c.media_key, c.is_first, users.username, c.created_at
		 FROM contributions c JOIN users ON users.id = c.user_id
		 WHERE c.post_id = $1 ORDER BY c.id`, id)
	if err != nil {
		return Post{}, fmt.Errorf("posts: get contributions: %w", err)
	}
	post.Contributions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (c Contribution, err error) {
		var mediaKey *string
		err = row.Scan(&c.ID, &c.Kind, &c.Body, &c.Lat, &c.Lng, &mediaKey, &c.IsFirst, &c.Username, &c.CreatedAt)
		if err == nil && mediaKey != nil {
			c.URL, err = storage.PublicURL(*mediaKey)
		}
		return c, err
	})
	if err != nil {
		return Post{}, fmt.Errorf("posts: get contributions: %w", err)
	}

	// Until people can vote (Phase 5), the best nickname is the first one.
	for _, c := range post.Contributions {
		if c.IsFirst && c.Body != nil {
			post.Title = title(*c.Body, post.Area)
		}
	}
	return post, nil
}

// List returns the newest posts, one page at a time. For the next page, pass
// the id of the last post you got as before; for the first page, pass 0. more
// tells whether there is a next page.
//
// It asks for posts older than a certain one, and not for "page 2", because
// new posts push the others down: page 2 would then start with posts you've
// already seen.
func List(ctx context.Context, before int64) (list []Summary, more bool, err error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, false, err
	}

	// Get one more than fits on the page, to see if there is a next page.
	rows, err := pool.Query(ctx,
		`SELECT posts.id, nickname.body, posts.area, photo.media_key, users.username, posts.created_at
		 FROM posts
		 JOIN users ON users.id = posts.user_id
		 JOIN contributions nickname ON nickname.post_id = posts.id
		   AND nickname.kind = 'nickname' AND nickname.is_first
		 LEFT JOIN LATERAL (
		   SELECT media_key FROM contributions
		   WHERE post_id = posts.id AND kind = 'photo' ORDER BY id LIMIT 1
		 ) photo ON true
		 WHERE posts.merged_into IS NULL AND ($1::bigint = 0 OR posts.id < $1::bigint)
		 ORDER BY posts.id DESC LIMIT $2`, before, pageSize+1)
	if err != nil {
		return nil, false, fmt.Errorf("posts: list: %w", err)
	}
	list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (s Summary, err error) {
		var nickname, area string
		var photo *string
		err = row.Scan(&s.ID, &nickname, &area, &photo, &s.Username, &s.CreatedAt)
		s.Title = title(nickname, area)
		if err == nil && photo != nil {
			s.Photo, err = storage.PublicURL(*photo)
		}
		return s, err
	})
	if err != nil {
		return nil, false, fmt.Errorf("posts: list: %w", err)
	}
	if len(list) > pageSize {
		return list[:pageSize], true, nil
	}
	return list, false, nil
}
