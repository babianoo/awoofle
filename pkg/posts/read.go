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
	"github.com/babianoo/awoofle/pkg/votes"
)

// pageSize is how many posts the feed gets at once.
const pageSize = 20

// ErrNotFound means there is no post with this id.
var ErrNotFound = errors.New("posts: no such post")

// Post is a dog's page: the post and everything in it.
type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title"` // "Buddy near Vake", with the best nickname
	// PosterTitle has the poster's own nickname. The card for shared links
	// uses it, so that nobody else can change what's on there.
	PosterTitle   string         `json:"-"`
	Area          string         `json:"area"`
	Lat           float64        `json:"lat"`
	Lng           float64        `json:"lng"`
	Username      string         `json:"username"` // who posted it
	CreatedAt     time.Time      `json:"createdAt"`
	Contributions []Contribution `json:"contributions"` // by kind, the best first
	Mine          bool           `json:"mine"`          // the person who asks posted it
	votes.Counts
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
	Mine      bool      `json:"mine"`             // the person who asks added it
	Hidden    bool      `json:"hidden,omitempty"` // too many people dislike it
	votes.Counts
}

// Summary is what the feed shows of a post.
type Summary struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Photo     string    `json:"photo,omitempty"` // empty if it has none
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
	Likes     int       `json:"likes"` // of the dog and everything about it
	Dislikes  int       `json:"dislikes"`
}

func title(nickname, area string) string {
	return nickname + " near " + area
}

// Get returns one post with everything in it, or ErrNotFound. viewer is the id
// of the user who asks, to tell which votes and contributions are theirs, or 0
// for a visitor.
func Get(ctx context.Context, id, viewer int64) (Post, error) {
	pool, err := db.Pool()
	if err != nil {
		return Post{}, err
	}

	post := Post{ID: id}
	err = pool.QueryRow(ctx,
		`SELECT posts.area, posts.lat, posts.lng, users.username, posts.created_at,
		   posts.user_id = $2, v.likes, v.dislikes, v.mine
		 FROM posts JOIN users ON users.id = posts.user_id
		 CROSS JOIN LATERAL (
		   SELECT count(*) FILTER (WHERE value = 1) AS likes,
		     count(*) FILTER (WHERE value = -1) AS dislikes,
		     coalesce(sum(value) FILTER (WHERE user_id = $2), 0) AS mine
		   FROM votes WHERE post_id = posts.id
		 ) v
		 WHERE posts.id = $1`, id, viewer).
		Scan(&post.Area, &post.Lat, &post.Lng, &post.Username, &post.CreatedAt,
			&post.Mine, &post.Likes, &post.Dislikes, &post.MyVote)
	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, fmt.Errorf("posts: get post: %w", err)
	}

	rows, err := pool.Query(ctx,
		`SELECT c.id, c.kind, c.body, c.lat, c.lng, c.media_key, c.is_first, users.username, c.created_at,
		   c.user_id = $2, v.likes, v.dislikes, v.mine
		 FROM contributions c JOIN users ON users.id = c.user_id
		 CROSS JOIN LATERAL (
		   SELECT count(*) FILTER (WHERE value = 1) AS likes,
		     count(*) FILTER (WHERE value = -1) AS dislikes,
		     coalesce(sum(value) FILTER (WHERE user_id = $2), 0) AS mine
		   FROM votes WHERE contribution_id = c.id
		 ) v
		 WHERE c.post_id = $1 ORDER BY c.id`, id, viewer)
	if err != nil {
		return Post{}, fmt.Errorf("posts: get contributions: %w", err)
	}
	post.Contributions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (c Contribution, err error) {
		var mediaKey *string
		err = row.Scan(&c.ID, &c.Kind, &c.Body, &c.Lat, &c.Lng, &mediaKey, &c.IsFirst, &c.Username, &c.CreatedAt,
			&c.Mine, &c.Likes, &c.Dislikes, &c.MyVote)
		if err == nil && mediaKey != nil {
			c.URL, err = storage.PublicURL(*mediaKey)
		}
		return c, err
	})
	if err != nil {
		return Post{}, fmt.Errorf("posts: get contributions: %w", err)
	}

	sortContributions(post.Contributions, time.Now())
	for _, c := range post.Contributions {
		if c.Kind != "nickname" || c.Body == nil {
			continue
		}
		if post.Title == "" { // the best one comes first
			post.Title = title(*c.Body, post.Area)
		}
		if c.IsFirst {
			post.PosterTitle = title(*c.Body, post.Area)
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
		`SELECT posts.id, posts.area, users.username, posts.created_at, v.likes, v.dislikes
		 FROM posts
		 JOIN users ON users.id = posts.user_id
		 CROSS JOIN LATERAL (
		   SELECT count(*) FILTER (WHERE value = 1) AS likes,
		     count(*) FILTER (WHERE value = -1) AS dislikes
		   FROM votes WHERE post_id = posts.id
		     OR contribution_id IN (SELECT id FROM contributions WHERE contributions.post_id = posts.id)
		 ) v
		 WHERE posts.merged_into IS NULL AND ($1::bigint = 0 OR posts.id < $1::bigint)
		 ORDER BY posts.id DESC LIMIT $2`, before, pageSize+1)
	if err != nil {
		return nil, false, fmt.Errorf("posts: list: %w", err)
	}
	list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (s Summary, err error) {
		err = row.Scan(&s.ID, &s.Title, &s.Username, &s.CreatedAt, &s.Likes, &s.Dislikes)
		return s, err // the title is only the area until the next step
	})
	if err != nil {
		return nil, false, fmt.Errorf("posts: list: %w", err)
	}
	if len(list) > pageSize {
		list, more = list[:pageSize], true
	}

	ids := make([]int64, len(list))
	for i, s := range list {
		ids[i] = s.ID
	}
	bests, err := findBest(ctx, pool, ids)
	if err != nil {
		return nil, false, err
	}
	for i := range list {
		b := bests[list[i].ID]
		list[i].Title = title(b.nickname, list[i].Title)
		if b.photoKey != "" {
			if list[i].Photo, err = storage.PublicURL(b.photoKey); err != nil {
				return nil, false, err
			}
		}
	}
	return list, more, nil
}
