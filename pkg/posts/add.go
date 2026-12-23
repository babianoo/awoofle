package posts

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/babianoo/awoofle/pkg/db"
	"github.com/babianoo/awoofle/pkg/storage"
)

const (
	maxComment = 1000
	// maxAddedPerDay is how many things one user can add to posts in 24
	// hours, comments included.
	maxAddedPerDay = 100
)

// ErrAddedTooMuch means the user added maxAddedPerDay things already.
var ErrAddedTooMuch = errors.New("posts: too many additions today")

// Addition is something a user adds to a post, which can be someone else's.
type Addition struct {
	// Kind is "comment", "nickname", "breed", "ear_tag", "tendency", "notes",
	// "location", "photo" or "video".
	Kind string `json:"kind"`
	// Body is the text, for everything except a photo or video. For a location, it's
	// what people call the place, or empty to look that up.
	Body string   `json:"body"`
	File string   `json:"file"` // for a photo or video: the key that POST /api/uploads gave out
	Lat  *float64 `json:"lat"`  // for a location; see Form
	Lng  *float64 `json:"lng"`
}

var manyEmptyLines = regexp.MustCompile(`\n\s*\n\s*\n`)

// clean tidies up the addition and checks it against the rules, which are the
// same as in the "New post" form. It returns an InputError for the first rule
// that's broken.
func (a *Addition) clean() (err error) {
	if a.Kind != "location" {
		a.Lat, a.Lng = nil, nil
	}
	if a.Kind == "photo" || a.Kind == "video" {
		a.Body = ""
		if a.File == "" {
			return InputError("Add a photo or video first.")
		}
		a.Kind = mediaKind(a.File) // only the file itself knows for sure
		return nil
	}
	a.File = ""

	switch a.Kind {
	case "nickname":
		return a.cleanLine("Write a nickname first.", "The nickname", maxNickname)
	case "breed":
		return a.cleanLine("Write a breed first.", "The breed", maxBreed)
	case "tendency":
		return a.cleanLine("Write a tendency first.", "Each tendency", maxTendency)
	case "ear_tag":
		if !slices.Contains(earTags, a.Body) {
			return InputError("Pick one of the ear tag colors.")
		}
		return nil
	case "location":
		a.Lat, a.Lng, a.Body, err = cleanLocation(a.Lat, a.Lng, a.Body)
		return err
	case "notes":
		return a.cleanText("Write some notes first.", "The notes", maxNotes)
	case "comment":
		return a.cleanText("Write a comment first.", "A comment", maxComment)
	default:
		return InputError("You can't add that to a dog.")
	}
}

func (a *Addition) cleanLine(ifEmpty InputError, what string, most int) error {
	a.Body = oneLine(a.Body)
	if !hasVisibleText(a.Body) {
		return ifEmpty
	}
	return checkLength(what, a.Body, most)
}

func (a *Addition) cleanText(ifEmpty InputError, what string, most int) error {
	a.Body = strings.TrimSpace(removeControls(a.Body))
	// One text full of empty lines would push all the others away.
	a.Body = manyEmptyLines.ReplaceAllString(a.Body, "\n\n")
	if !hasVisibleText(a.Body) {
		return ifEmpty
	}
	return checkLength(what, a.Body, most)
}

// Add adds something to a post and returns it. It returns an InputError if it
// breaks a rule, ErrNotFound if there is no such post, ErrAddedTooMuch, or
// ErrNoAreaName for a location.
//
// If the user added the same thing to this post before, it returns that one,
// and isNew is false. That catches double taps, and sending again after the
// answer got lost on a bad connection.
func Add(ctx context.Context, userID, postID int64, a Addition) (added Contribution, isNew bool, err error) {
	if err := a.clean(); err != nil {
		return Contribution{}, false, err
	}
	pool, err := db.Pool()
	if err != nil {
		return Contribution{}, false, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after Commit

	added = Contribution{Kind: a.Kind, Mine: true}
	defer func() { added.blur() }() // like everyone else will see it
	if added.Username, err = lockUser(ctx, tx, userID); err != nil {
		return Contribution{}, false, err
	}
	if postID, err = lockPost(ctx, tx, postID); err != nil {
		return Contribution{}, false, err
	}

	if a.File == "" {
		found, err := findSame(ctx, tx, userID, postID, a, &added)
		if err != nil || found {
			return added, false, err
		}
	}
	var files []string
	if a.File != "" {
		files = []string{a.File}
	}
	if err := checkLimits(ctx, tx, userID, postID, 1-len(files), files); err != nil {
		return Contribution{}, false, err
	}

	var mediaKey *string
	if a.File != "" {
		key, err := storage.Keep(ctx, userID, a.File)
		if errors.Is(err, storage.ErrNoUpload) {
			return Contribution{}, false, InputError("That file is gone. Please add it again.")
		}
		if err != nil {
			return Contribution{}, false, err
		}
		defer func() {
			if !isNew {
				deleteFiles(ctx, []string{key}) // saving it failed below
			}
		}()
		mediaKey = &key
		if added.URL, err = storage.PublicURL(key); err != nil {
			return Contribution{}, false, err
		}
	} else {
		if err := a.nameLocation(ctx); err != nil {
			return Contribution{}, false, err
		}
		added.Body, added.Lat, added.Lng = &a.Body, a.Lat, a.Lng
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO contributions (post_id, user_id, kind, body, lat, lng, media_key) VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		postID, userID, a.Kind, added.Body, a.Lat, a.Lng, mediaKey).Scan(&added.ID, &added.CreatedAt)
	if err != nil {
		return Contribution{}, false, fmt.Errorf("posts: add: %w", err)
	}
	if a.Kind == "location" {
		// Usually the pin only moves once someone likes the new location. But if
		// people dislike the old one, a new one without votes is better already.
		if err := movePin(ctx, tx, postID); err != nil {
			return Contribution{}, false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Contribution{}, false, fmt.Errorf("posts: commit: %w", err)
	}
	return added, true, nil
}

// nameLocation looks up the name of a location, if the user didn't write one.
// It does nothing for other additions.
func (a *Addition) nameLocation(ctx context.Context) (err error) {
	if a.Kind == "location" && a.Body == "" {
		a.Body, err = lookUpArea(ctx, *a.Lat, *a.Lng)
	}
	return err
}

// lockUser returns the user's name, and makes their other additions wait until
// this transaction is done. Otherwise two taps at the same moment would both
// find nothing yet.
func lockUser(ctx context.Context, tx pgx.Tx, userID int64) (username string, err error) {
	err = tx.QueryRow(ctx,
		`SELECT username FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID).Scan(&username)
	if err != nil {
		return "", fmt.Errorf("posts: lock user: %w", err)
	}
	return username, nil
}

// lockPost returns the id of the post to add to, which is another one if this
// post was merged, or ErrNotFound. The post can't be merged until this
// transaction is done. Otherwise a comment could end up on a post that nobody
// sees anymore.
func lockPost(ctx context.Context, tx pgx.Tx, postID int64) (int64, error) {
	for {
		id, err := follow(ctx, tx, postID)
		if err != nil {
			return 0, err
		}
		// If the post is being merged right now, this waits for that, and then
		// finds nothing.
		err = tx.QueryRow(ctx,
			`SELECT id FROM posts WHERE id = $1 AND merged_into IS NULL FOR KEY SHARE`, id).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // it was merged a moment ago, so follow it again
		}
		if err != nil {
			return 0, fmt.Errorf("posts: lock post: %w", err)
		}
		return id, nil
	}
}

// findSame looks for the same thing on the same post. If the user added it
// themselves, it fills in added and returns true. If someone else did, it
// returns an InputError, because a nickname or breed only has to be there
// once: others can like it.
//
// Notes and comments are only compared with the user's own. Two people can
// both write "So cute!". Locations are the same if they're at the same spot,
// whatever people call it.
func findSame(ctx context.Context, tx pgx.Tx, userID, postID int64, a Addition, added *Contribution) (bool, error) {
	onlyOwn := a.Kind == "notes" || a.Kind == "comment"
	var owner int64
	err := tx.QueryRow(ctx,
		`SELECT id, body, lat, lng, is_first, created_at, user_id FROM contributions
		 WHERE post_id = $1 AND kind = $2
		   AND CASE WHEN kind = 'location' THEN lat = $6 AND lng = $7
		     WHEN $5 THEN user_id = $4 AND body = $3
		     ELSE lower(body) = lower($3) END
		 ORDER BY user_id = $4 DESC LIMIT 1`,
		postID, a.Kind, a.Body, userID, onlyOwn, a.Lat, a.Lng).
		Scan(&added.ID, &added.Body, &added.Lat, &added.Lng, &added.IsFirst, &added.CreatedAt, &owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("posts: find the same: %w", err)
	}
	if owner != userID {
		return false, InputError("Someone already added that. You can like it instead.")
	}
	return true, nil
}

// checkLimits checks if the user can still add this many texts and these files
// to a post.
func checkLimits(ctx context.Context, tx pgx.Tx, userID, postID int64, texts int, files []string) error {
	// Making a post adds contributions too, all at the same moment as the
	// post. Those have their own limit (maxPerDay). After a merge they're on
	// another post, so look at all of the user's posts.
	var today int
	err := tx.QueryRow(ctx,
		`SELECT count(*) FROM contributions c
		 WHERE c.user_id = $1 AND c.created_at > now() - interval '24 hours'
		   AND NOT EXISTS (SELECT 1 FROM posts WHERE posts.user_id = $1 AND posts.created_at = c.created_at)`,
		userID).Scan(&today)
	if err != nil {
		return fmt.Errorf("posts: count today's additions: %w", err)
	}
	if today+texts+len(files) > maxAddedPerDay {
		return ErrAddedTooMuch
	}

	if len(files) == 0 {
		return nil
	}
	var there, videos int
	err = tx.QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE kind = 'video') FROM contributions
		 WHERE post_id = $1 AND user_id = $2 AND kind IN ('photo', 'video')`,
		postID, userID).Scan(&there, &videos)
	if err != nil {
		return fmt.Errorf("posts: count files: %w", err)
	}
	return checkFiles(there+len(files), videos+countVideos(files))
}
