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
		`SELECT posts.id, nickname.body, posts.area, posts.lat, posts.lng, photo.media_key, posts.created_at
		 FROM posts
		 JOIN contributions nickname ON nickname.post_id = posts.id
		   AND nickname.kind = 'nickname' AND nickname.is_first
		 LEFT JOIN LATERAL (
		   SELECT media_key FROM contributions
		   WHERE post_id = posts.id AND kind = 'photo' ORDER BY id LIMIT 1
		 ) photo ON true
		 WHERE posts.merged_into IS NULL
		 ORDER BY posts.id DESC LIMIT $1`, maxPins)
	if err != nil {
		return nil, fmt.Errorf("posts: pins: %w", err)
	}
	pins, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (p Pin, err error) {
		var nickname, area string
		var photo *string
		err = row.Scan(&p.ID, &nickname, &area, &p.Lat, &p.Lng, &photo, &p.CreatedAt)
		p.Title = title(nickname, area)
		if err == nil && photo != nil {
			p.Photo, err = storage.PublicURL(*photo)
		}
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("posts: pins: %w", err)
	}
	return pins, nil
}
