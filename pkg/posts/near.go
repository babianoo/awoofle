package posts

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/grid"
)

const (
	// nearMeters is how far apart two posts of the same dog can be for "Is
	// this the same dog?". It can be at most 500: the grid finds no further.
	nearMeters = 300
	// maxNear is how many dogs nearby the page asks about.
	maxNear = 12
)

// Nearby is what "Is this the same dog?" shows of a post.
type Nearby struct {
	Summary
	Nickname string `json:"nickname"`
}

// Near returns the dogs within nearMeters of a place, the nearest first. It
// returns an InputError if the place isn't on the map.
//
// It doesn't look at every post. The database has a hash map from each grid
// square to the posts in it, so this only gets the posts in the place's own
// square and the 8 around it. See pkg/grid.
func Near(ctx context.Context, lat, lng float64) ([]Nearby, error) {
	if !onMap(lat, lng) {
		return nil, InputError("That location isn't on the map.")
	}
	lat, lng = roughLocation(lat, lng) // posts are saved like that too
	pool, err := db.Pool()
	if err != nil {
		return nil, err
	}

	type found struct {
		id     int64
		meters float64
	}
	rows, err := pool.Query(ctx,
		`SELECT id, lat, lng FROM posts WHERE cell = ANY($1) AND merged_into IS NULL`, grid.Around(lat, lng))
	if err != nil {
		return nil, fmt.Errorf("posts: near: %w", err)
	}
	near, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (f found, err error) {
		var postLat, postLng float64
		err = row.Scan(&f.id, &postLat, &postLng)
		f.meters = grid.Distance(lat, lng, postLat, postLng)
		return f, err
	})
	if err != nil {
		return nil, fmt.Errorf("posts: near: %w", err)
	}

	// The 9 squares together are a lot bigger than the circle.
	near = slices.DeleteFunc(near, func(f found) bool { return f.meters > nearMeters })
	slices.SortFunc(near, func(a, b found) int {
		return cmp.Or(cmp.Compare(a.meters, b.meters), cmp.Compare(b.id, a.id))
	})
	near = near[:min(len(near), maxNear)]

	ids := make([]int64, len(near))
	for i, f := range near {
		ids[i] = f.id
	}
	list, err := summarize(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	dogs := make([]Nearby, len(list))
	for i, s := range list {
		dogs[i] = Nearby{Summary: s, Nickname: s.nickname}
	}
	return dogs, nil
}

// NearPost returns the other dogs near a dog, like Near. The page can't ask
// for them with the dog's place, because it only knows its square.
func NearPost(ctx context.Context, postID int64) ([]Nearby, error) {
	pool, err := db.Pool()
	if err != nil {
		return nil, err
	}
	if postID, err = follow(ctx, pool, postID); err != nil {
		return nil, err
	}
	var lat, lng float64
	if err := pool.QueryRow(ctx, `SELECT lat, lng FROM posts WHERE id = $1`, postID).Scan(&lat, &lng); err != nil {
		return nil, fmt.Errorf("posts: near post: %w", err)
	}
	near, err := Near(ctx, lat, lng)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(near, func(dog Nearby) bool { return dog.ID == postID }), nil
}

// onMap says if a location can be on the map, which ends at 85 degrees. It's
// also false for NaN, because every comparison with that is false.
func onMap(lat, lng float64) bool {
	return math.Abs(lat) <= 85 && math.Abs(lng) <= 100_000
}
