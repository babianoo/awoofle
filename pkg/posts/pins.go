package posts

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/grid"
)

// maxPins is how many dogs the big map shows. 1000 pins are about 250 KB,
// far below the 4.5 MB that Vercel allows.
const maxPins = 1000

// Pin is what the big map shows of a post: where to put the pin, and what's
// on the card that opens when you tap it and in the list next to the map.
type Pin struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Lat       float64   `json:"lat"` // only the middle of its grid square
	Lng       float64   `json:"lng"`
	Photo     string    `json:"photo,omitempty"` // empty if it has none
	Video     string    `json:"video,omitempty"` // only if it has no photo
	CreatedAt time.Time `json:"createdAt"`
	Likes     int       `json:"likes"` // of the dog and everything about it
	Best      int       `json:"best"`  // its place under Best: 1 for the best dog
}

// Pins returns the newest maxPins posts, newest first.
//
// The map gets all of them at once and not only the ones on the screen, so
// that dragging it never has to wait. The grid in pkg/grid wouldn't help to
// pick them: a map of a whole city covers thousands of its squares.
//
// The list next to the map shows the dogs on the screen, by date or the best
// first. It gets both orders from here, so the page only has to leave out the
// dogs that aren't on the screen, and never has to sort or know the score.
func Pins(ctx context.Context) ([]Pin, error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx,
		`SELECT posts.id, area, lat, lng, created_at,
		   coalesce(dog.likes, 0), coalesce(dog.dislikes, 0), coalesce(parts.likes, 0)
		 FROM posts
		 LEFT JOIN (
		   SELECT post_id, count(*) FILTER (WHERE value = 1) AS likes, count(*) FILTER (WHERE value = -1) AS dislikes
		   FROM votes WHERE post_id IS NOT NULL GROUP BY post_id
		 ) dog ON dog.post_id = posts.id
		 LEFT JOIN (
		   SELECT c.post_id, count(*) AS likes
		   FROM votes v JOIN contributions c ON c.id = v.contribution_id
		   WHERE v.value = 1 GROUP BY c.post_id
		 ) parts ON parts.post_id = posts.id
		 WHERE merged_into IS NULL ORDER BY posts.id DESC LIMIT $1`, maxPins)
	if err != nil {
		return nil, fmt.Errorf("posts: pins: %w", err)
	}
	var dogs []voted
	pins, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (p Pin, err error) {
		var dog voted
		var likesOnParts int
		// The title is only the area until the next step.
		err = row.Scan(&p.ID, &p.Title, &p.Lat, &p.Lng, &p.CreatedAt, &dog.likes, &dog.dislikes, &likesOnParts)
		p.Lat, p.Lng = grid.Middle(p.Lat, p.Lng)
		p.Likes = dog.likes + likesOnParts
		dog.id = p.ID
		dogs = append(dogs, dog)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("posts: pins: %w", err)
	}

	ids := make([]int64, len(pins))
	for i, p := range pins {
		ids[i] = p.ID
	}
	slices.SortFunc(dogs, compareDogs)
	places := make(map[int64]int, len(dogs))
	for i, dog := range dogs {
		places[dog.id] = i + 1
	}
	bests, err := findBest(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range pins {
		pins[i].Best = places[pins[i].ID]
		b := bests[pins[i].ID]
		pins[i].Title = title(b.nickname, pins[i].Title)
		if pins[i].Photo, pins[i].Video, err = b.picture(); err != nil {
			return nil, err
		}
	}
	return pins, nil
}
