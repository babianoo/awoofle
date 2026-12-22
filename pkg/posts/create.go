package posts

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/geocode"
	"github.com/babianoo/awoofle/pkg/grid"
	"github.com/babianoo/awoofle/pkg/storage"
)

// maxPerDay is how many posts one user can make in 24 hours.
const maxPerDay = 20

var (
	// ErrTooMany means the user made maxPerDay posts already.
	ErrTooMany = errors.New("posts: too many posts today")
	// ErrNoAreaName means the service that names areas didn't answer.
	// Trying again may work.
	ErrNoAreaName = errors.New("posts: couldn't look up the area name")
)

// Create makes a post and returns its id. It returns an InputError if the
// form breaks a rule, or ErrTooMany or ErrNoAreaName.
//
// If the user sent the same form before, it returns the id of the post that
// was made then.
//
// If the form says that the dog is there already, it adds everything to that
// post and returns its id. Then the errors of Add are possible too.
func Create(ctx context.Context, userID int64, form Form) (id int64, err error) {
	if err := form.clean(); err != nil {
		return 0, err
	}
	if form.SameAs != 0 {
		return addForm(ctx, userID, form)
	}
	pool, err := db.Pool()
	if err != nil {
		return 0, err
	}

	id, err = findByForm(ctx, pool, userID, form.ID)
	if err != nil || id != 0 {
		return id, err
	}

	var today int
	err = pool.QueryRow(ctx,
		`SELECT count(*) FROM posts WHERE user_id = $1 AND created_at > now() - interval '24 hours'`,
		userID).Scan(&today)
	if err != nil {
		return 0, fmt.Errorf("posts: count today's posts: %w", err)
	}
	if today >= maxPerDay {
		return 0, ErrTooMany
	}

	cell := grid.Cell(*form.Lat, *form.Lng)
	area := form.Place
	if area == "" {
		if area, err = lookUpArea(ctx, *form.Lat, *form.Lng); err != nil {
			return 0, err
		}
	}

	photos, err := keepFiles(ctx, userID, form.Files)
	if err != nil {
		return 0, err
	}
	id, err = save(ctx, pool, userID, form, cell, area, photos)
	if err != nil || id == 0 {
		// No post uses these copies, and nothing else would ever delete
		// them. The originals are still in tmp/, so trying again works.
		deleteFiles(ctx, photos)
	}
	if err != nil {
		return 0, err
	}
	if id == 0 {
		// The same form arrived twice at the same moment, and the other one
		// was first.
		return findByForm(ctx, pool, userID, form.ID)
	}
	return id, nil
}

// findByForm returns the id of the post that was made with a form, or 0.
func findByForm(ctx context.Context, pool *pgxpool.Pool, userID int64, formID string) (id int64, err error) {
	err = pool.QueryRow(ctx,
		`SELECT id FROM posts WHERE user_id = $1 AND form_id = $2`, userID, formID).Scan(&id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("posts: find by form: %w", err)
	}
	return id, nil
}

// lookUpArea finds a name for the title, for posters who didn't write one.
//
// It doesn't reuse the name of another post nearby: a grid square has many
// streets in it, and the other name may be something its poster made up.
func lookUpArea(ctx context.Context, lat, lng float64) (string, error) {
	area, err := geocode.Area(ctx, lat, lng)
	if errors.Is(err, geocode.ErrNoArea) {
		return "", InputError("There's nothing on the map there. Move the pin to where you saw the dog.")
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoAreaName, err)
	}
	return area, nil
}

// keepFiles moves the uploads to a permanent place, all at once, because one
// after the other would be slow. It returns their new keys in the same order.
func keepFiles(ctx context.Context, userID int64, uploads []string) ([]string, error) {
	kept := make([]string, len(uploads))
	errs := make([]error, len(uploads))
	var wg sync.WaitGroup
	for i, key := range uploads {
		wg.Go(func() {
			kept[i], errs[i] = storage.Keep(ctx, userID, key)
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		deleteFiles(ctx, kept)
		if errors.Is(err, storage.ErrNoUpload) {
			return nil, InputError("One of the photos or videos is gone. Please add it again.")
		}
		return nil, err
	}
	return kept, nil
}

// deleteFiles cleans up files that no post uses. A file it can't delete only
// wastes some space, so that goes to the logs and doesn't stop anything.
func deleteFiles(ctx context.Context, keys []string) {
	// Clean up even if the visitor is gone or the time for the request ran
	// out, because that may be the very reason we're here.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	for _, key := range keys {
		if key == "" {
			continue // this one was never copied
		}
		if err := storage.Delete(ctx, key); err != nil {
			log.Printf("posts: %s is left over: %v", key, err)
		}
	}
}

// save writes the post and everything in it to the database: all of it, or
// nothing if something fails. It returns 0 if the form was used already.
func save(ctx context.Context, pool *pgxpool.Pool, userID int64, form Form, cell, area string, photos []string) (id int64, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit

	err = tx.QueryRow(ctx,
		`INSERT INTO posts (user_id, form_id, lat, lng, cell, area)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id, form_id) DO NOTHING
		 RETURNING id`,
		userID, form.ID, *form.Lat, *form.Lng, cell, area).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("posts: save post: %w", err)
	}

	// Everything the poster wrote is a contribution, like the ones other
	// people will add later, so all of it can be voted on.
	batch := &pgx.Batch{} // sends all of them to the database in one go
	text := func(kind, body string, isFirst bool) {
		batch.Queue(`INSERT INTO contributions (post_id, user_id, kind, body, is_first) VALUES ($1, $2, $3, $4, $5)`,
			id, userID, kind, body, isFirst)
	}
	text("nickname", form.Nickname, true)
	batch.Queue(`INSERT INTO contributions (post_id, user_id, kind, body, lat, lng, is_first) VALUES ($1, $2, 'location', $3, $4, $5, true)`,
		id, userID, area, *form.Lat, *form.Lng)
	if form.Breed != "" {
		text("breed", form.Breed, false)
	}
	if form.EarTag != "" {
		text("ear_tag", form.EarTag, false)
	}
	for _, tendency := range form.Tendencies {
		text("tendency", tendency, false)
	}
	if form.Notes != "" {
		text("notes", form.Notes, false)
	}
	for _, key := range photos {
		batch.Queue(`INSERT INTO contributions (post_id, user_id, kind, media_key) VALUES ($1, $2, $3, $4)`,
			id, userID, mediaKind(key), key)
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return 0, fmt.Errorf("posts: save contributions: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("posts: commit: %w", err)
	}
	return id, nil
}
