package posts

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/babianoo/awoofle/pkg/rank"
	"github.com/babianoo/awoofle/pkg/storage"
)

const (
	// titleLikes is how many likes a nickname needs to replace the poster's
	// own one in the title. With fewer, one person with a second account
	// could rename any dog.
	titleLikes = 3
	// Something that people dislike is hidden after hideAfter, or right away
	// once it has hideDislikes.
	hideAfter    = 3 * 24 * time.Hour
	hideDislikes = 3
)

// sortContributions sorts them by kind, the best of each kind first, and marks
// what the page should hide. The first nickname is the one for the title.
func sortContributions(contributions []Contribution, now time.Time) {
	for i := range contributions {
		contributions[i].Hidden = shouldHide(contributions[i], now)
	}
	slices.SortFunc(contributions, func(a, b Contribution) int {
		return cmp.Or(
			cmp.Compare(a.Kind, b.Kind),
			rank.Compare(a.Likes, a.Dislikes, b.Likes, b.Dislikes),
			compareAge(a, b),
		)
	})

	// The best nickname may not have enough likes for the title yet.
	isNickname := func(c Contribution) bool { return c.Kind == "nickname" }
	start := slices.IndexFunc(contributions, isNickname)
	title := slices.IndexFunc(contributions, func(c Contribution) bool {
		return isNickname(c) && !c.Hidden && (c.IsFirst || c.Likes >= titleLikes)
	})
	if title > start {
		nickname := contributions[title]
		copy(contributions[start+1:title+1], contributions[start:title])
		contributions[start] = nickname
	}
}

// compareAge puts the newest comments first, and the oldest of everything
// else.
func compareAge(a, b Contribution) int {
	if a.Kind == "comment" {
		return cmp.Compare(b.ID, a.ID)
	}
	return cmp.Compare(a.ID, b.ID)
}

// shouldHide says if more people dislike something than like it. New things
// get some time first, unless many people dislike them. The page can't do
// without the poster's own nickname and location.
func shouldHide(c Contribution, now time.Time) bool {
	if c.IsFirst || c.Dislikes <= c.Likes {
		return false
	}
	if c.Kind == "location" {
		// These don't get more time. The pin is saved with the post and only
		// moves when someone does something (see movePin), so it would miss the
		// moment when the time is up.
		return true
	}
	return c.Dislikes >= hideDislikes || now.Sub(c.CreatedAt) > hideAfter
}

// best is what the feed and the big map show of a post.
type best struct {
	nickname string
	photoKey string // empty if there is none
	videoKey string // the same
}

// picture returns the address of the photo to show. If there is none, it returns
// the video's instead, and the page shows its first frame. Both are empty for a
// dog without either.
func (b best) picture() (photo, video string, err error) {
	switch {
	case b.photoKey != "":
		photo, err = storage.PublicURL(b.photoKey)
	case b.videoKey != "":
		video, err = storage.PublicURL(b.videoKey)
	}
	return photo, video, err
}

// findBest returns the best nickname, photo and video for each of the posts.
func findBest(ctx context.Context, pool *pgxpool.Pool, postIDs []int64) (map[int64]best, error) {
	rows, err := pool.Query(ctx,
		`SELECT c.post_id, c.id, c.kind, coalesce(c.body, ''), coalesce(c.media_key, ''), c.is_first, c.created_at,
		   count(*) FILTER (WHERE v.value = 1), count(*) FILTER (WHERE v.value = -1)
		 FROM contributions c LEFT JOIN votes v ON v.contribution_id = c.id
		 WHERE c.post_id = ANY($1) AND c.kind IN ('nickname', 'photo', 'video')
		 GROUP BY c.id`, postIDs)
	if err != nil {
		return nil, fmt.Errorf("posts: find best: %w", err)
	}

	ofPost := map[int64][]Contribution{}
	var postID int64
	var c Contribution
	var body, mediaKey string
	_, err = pgx.ForEachRow(rows,
		[]any{&postID, &c.ID, &c.Kind, &body, &mediaKey, &c.IsFirst, &c.CreatedAt, &c.Likes, &c.Dislikes},
		func() error {
			found := c
			text := cmp.Or(body, mediaKey) // a nickname has one, a photo or video the other
			found.Body = &text
			ofPost[postID] = append(ofPost[postID], found)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("posts: find best: %w", err)
	}

	now := time.Now()
	bests := make(map[int64]best, len(ofPost))
	for id, contributions := range ofPost {
		sortContributions(contributions, now)
		var b best
		for _, c := range contributions {
			switch {
			case c.Hidden:
			case c.Kind == "nickname" && b.nickname == "":
				b.nickname = *c.Body
			case c.Kind == "photo" && b.photoKey == "":
				b.photoKey = *c.Body
			case c.Kind == "video" && b.videoKey == "":
				b.videoKey = *c.Body
			}
		}
		bests[id] = b
	}
	return bests, nil
}
