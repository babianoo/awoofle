package posts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
)

// addForm adds what someone wrote in the "New post" form to a dog that's
// there already, because they said it's the same one. What the dog has
// already is skipped. It returns the dog's id, and all of the form is added or
// nothing.
func addForm(ctx context.Context, userID int64, form Form) (id int64, err error) {
	pool, err := db.Pool()
	if err != nil {
		return 0, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit
	if _, err := lockUser(ctx, tx, userID); err != nil {
		return 0, err
	}
	postID, err := lockPost(ctx, tx, form.SameAs)
	if err != nil {
		return 0, err
	}

	var additions []Addition
	for _, a := range form.additions() {
		isSame := func(b Addition) bool { return a.Kind == b.Kind && strings.EqualFold(a.Body, b.Body) }
		if slices.ContainsFunc(additions, isSame) {
			continue // twice in the form itself
		}
		var same Contribution
		found, err := findSame(ctx, tx, userID, postID, a, &same)
		var inputErr InputError
		if found || errors.As(err, &inputErr) {
			continue // it's there already, from this user or from someone else
		}
		if err != nil {
			return 0, err
		}
		additions = append(additions, a)
	}
	if err := checkLimits(ctx, tx, userID, postID, len(additions), form.Files); err != nil {
		return 0, err
	}

	for i := range additions {
		if err := additions[i].nameLocation(ctx); err != nil {
			return 0, err
		}
	}
	photos, err := keepFiles(ctx, userID, form.Files)
	if err != nil {
		return 0, err
	}
	defer func() {
		if id == 0 {
			deleteFiles(ctx, photos) // saving them failed below
		}
	}()

	batch := &pgx.Batch{} // sends all of them to the database in one go
	for _, a := range additions {
		batch.Queue(`INSERT INTO contributions (post_id, user_id, kind, body, lat, lng) VALUES ($1, $2, $3, $4, $5, $6)`,
			postID, userID, a.Kind, a.Body, a.Lat, a.Lng)
	}
	for _, key := range photos {
		batch.Queue(`INSERT INTO contributions (post_id, user_id, kind, media_key) VALUES ($1, $2, $3, $4)`,
			postID, userID, mediaKind(key), key)
	}
	if batch.Len() > 0 {
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return 0, fmt.Errorf("posts: add form: %w", err)
		}
	}
	if err := movePin(ctx, tx, postID); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("posts: commit: %w", err)
	}
	return postID, nil
}

// additions returns everything in the form except the files.
func (f *Form) additions() []Addition {
	all := []Addition{
		{Kind: "nickname", Body: f.Nickname},
		{Kind: "breed", Body: f.Breed},
		{Kind: "ear_tag", Body: f.EarTag},
		{Kind: "notes", Body: f.Notes},
	}
	for _, tendency := range f.Tendencies {
		all = append(all, Addition{Kind: "tendency", Body: tendency})
	}
	all = slices.DeleteFunc(all, func(a Addition) bool { return a.Body == "" })
	// The name of the place may be empty: it's looked up if we need it.
	return append(all, Addition{Kind: "location", Body: f.Place, Lat: f.Lat, Lng: f.Lng})
}
