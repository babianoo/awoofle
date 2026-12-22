package posts

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/storage"
)

// maxPins is how many dogs the big map shows. 1000 pins are about 250 KB,
// far below the 4.5 MB that Vercel allows.
const maxPins = 1000

// Pin is what the big map shows of a post: where to put the pin, and what's
// on the card that opens when you tap it.
type Pin struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Photo     string    `json:"photo,omitempty"` // empty if it has none
	CreatedAt time.Time `json:"createdAt"`
}

// Pins returns the newest maxPins posts, newest first.
//
// The map gets all of them at once and not only the ones on the screen, so
// that dragging it never has to wait. The grid in pkg/grid wouldn't help to
// pick them: a map of a whole city covers thousands of its squares.
func Pins(ctx context.Context) ([]Pin, error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx,
		`SELECT id, area, lat, lng, created_at FROM posts
		 WHERE merged_into IS NULL ORDER BY id DESC LIMIT $1`, maxPins)
	if err != nil {
		return nil, fmt.Errorf("posts: pins: %w", err)
	}
	pins, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (p Pin, err error) {
		err = row.Scan(&p.ID, &p.Title, &p.Lat, &p.Lng, &p.CreatedAt)
		return p, err // the title is only the area until the next step
	})
	if err != nil {
		return nil, fmt.Errorf("posts: pins: %w", err)
	}

	ids := make([]int64, len(pins))
	for i, p := range pins {
		ids[i] = p.ID
	}
	bests, err := findBest(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	for i := range pins {
		b := bests[pins[i].ID]
		pins[i].Title = title(b.nickname, pins[i].Title)
		if b.photoKey != "" {
			if pins[i].Photo, err = storage.PublicURL(b.photoKey); err != nil {
				return nil, err
			}
		}
	}
	return pins, nil
}
