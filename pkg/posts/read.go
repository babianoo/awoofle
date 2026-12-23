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
	"github.com/babianoo/awoofle/pkg/grid"
	"github.com/babianoo/awoofle/pkg/storage"
	"github.com/babianoo/awoofle/pkg/votes"
)

// ErrNotFound means there is no post with this id.
var ErrNotFound = errors.New("posts: no such post")

// Post is a dog's page: the post and everything in it.
type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title"` // "Buddy near Vake", with the best nickname
	// PosterTitle has the poster's own nickname and place. The card for shared
	// links uses it, so that nobody else can change what's on there.
	PosterTitle   string         `json:"-"`
	Area          string         `json:"area"` // of the best location, like Lat and Lng
	Lat           float64        `json:"lat"`  // only the middle of its grid square
	Lng           float64        `json:"lng"`
	Username      string         `json:"username"` // who posted it
	CreatedAt     time.Time      `json:"createdAt"`
	Contributions []Contribution `json:"contributions"` // by kind, the best first
	Mine          bool           `json:"mine"`          // the person who asks posted it
	// SameDog has the posts that people say are about the same dog. Get
	// leaves it empty; it comes from Suggestions.
	SameDog  []Suggestion `json:"sameDog"`
	SeenByMe bool         `json:"seenByMe"` // the person who asks saw it today
	Seen
	votes.Counts
}

// Contribution is one thing somebody added to a post. Which fields it has
// depends on its kind: a photo or video has a URL, and everything else has a
// Body. A location has Lat and Lng too, and its Body is the name of the place.
//
// Lat and Lng are what the database has, about 100 meters. Call blur before
// giving them to anyone.
type Contribution struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Body      *string   `json:"body,omitempty"`
	Lat       *float64  `json:"lat,omitempty"`
	Lng       *float64  `json:"lng,omitempty"`
	URL       string    `json:"url,omitempty"`
	IsFirst   bool      `json:"isFirst,omitempty"` // the poster's own nickname or location
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"createdAt"`
	Mine      bool      `json:"mine"`             // the person who asks added it
	Hidden    bool      `json:"hidden,omitempty"` // too many people dislike it
	votes.Counts
}

// blur replaces a location by the middle of its grid square, about 500 meters
// wide. The finer one is only for finding dogs nearby.
func (c *Contribution) blur() {
	if c.Lat == nil || c.Lng == nil {
		return
	}
	lat, lng := grid.Middle(*c.Lat, *c.Lng)
	c.Lat, c.Lng = &lat, &lng
}

func title(nickname, area string) string {
	return nickname + " near " + area
}

// Get returns one post with everything in it, or ErrNotFound. viewer is the id
// of the user who asks, to tell which votes and contributions are theirs, or 0
// for a visitor.
//
// If the post was merged into another one, it returns that one, so its ID can
// be different from the one you asked for.
func Get(ctx context.Context, id, viewer int64) (Post, error) {
	pool, err := db.Pool()
	if err != nil {
		return Post{}, err
	}

	if id, err = follow(ctx, pool, id); err != nil {
		return Post{}, err
	}
	post := Post{ID: id}
	err = pool.QueryRow(ctx,
		`SELECT posts.area, posts.lat, posts.lng, users.username, posts.created_at,
		   posts.user_id = $2, v.likes, v.dislikes, v.mine,
		   EXISTS (SELECT 1 FROM sightings WHERE post_id = posts.id AND user_id = $2 AND day = `+today+`), `+seenColumns+`
		 FROM posts JOIN users ON users.id = posts.user_id `+seenJoin+`
		 CROSS JOIN LATERAL (
		   SELECT count(*) FILTER (WHERE value = 1) AS likes,
		     count(*) FILTER (WHERE value = -1) AS dislikes,
		     coalesce(sum(value) FILTER (WHERE user_id = $2), 0) AS mine
		   FROM votes WHERE post_id = posts.id
		 ) v
		 WHERE posts.id = $1`, id, viewer).
		Scan(append([]any{&post.Area, &post.Lat, &post.Lng, &post.Username, &post.CreatedAt,
			&post.Mine, &post.Likes, &post.Dislikes, &post.MyVote, &post.SeenByMe}, post.Seen.columns()...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, fmt.Errorf("posts: get post: %w", err)
	}
	post.Lat, post.Lng = grid.Middle(post.Lat, post.Lng)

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
		c.blur()
		return c, err
	})
	if err != nil {
		return Post{}, fmt.Errorf("posts: get contributions: %w", err)
	}

	sortContributions(post.Contributions, time.Now())
	posterNickname, posterArea := "", post.Area
	for _, c := range post.Contributions {
		switch {
		case c.Body == nil:
		case c.Kind == "nickname":
			if post.Title == "" { // the best one comes first
				post.Title = title(*c.Body, post.Area)
			}
			if c.IsFirst {
				posterNickname = *c.Body
			}
		case c.Kind == "location" && c.IsFirst:
			posterArea = *c.Body
		}
	}
	post.PosterTitle = title(posterNickname, posterArea)
	return post, nil
}
