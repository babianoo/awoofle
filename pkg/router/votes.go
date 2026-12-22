package router

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/babianoo/awoofle/pkg/auth"
	"github.com/babianoo/awoofle/pkg/votes"
)

// voteOn makes a route that saves a vote on the thing with the id in the
// address, and answers with the new counts. save is votes.OnPost or
// votes.OnContribution.
func voteOn(save func(ctx context.Context, userID, id int64, vote votes.Vote) (votes.Counts, error)) http.HandlerFunc {
	return requireUser(func(w http.ResponseWriter, r *http.Request, user auth.User) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusNotFound, "This isn't there anymore.")
			return
		}
		// A pointer, so that forgetting the vote isn't mistaken for 0, which
		// takes it back.
		var form struct {
			Vote *votes.Vote `json:"vote"`
		}
		if !readJSON(w, r, &form) {
			return
		}
		if form.Vote == nil {
			writeError(w, http.StatusBadRequest, "\"vote\" has to be 1, -1 or 0.")
			return
		}

		counts, err := save(r.Context(), user.ID, id, *form.Vote)
		switch {
		case errors.Is(err, votes.ErrBadVote):
			writeError(w, http.StatusBadRequest, "\"vote\" has to be 1, -1 or 0.")
		case errors.Is(err, votes.ErrNotFound):
			writeError(w, http.StatusNotFound, "This isn't there anymore.")
		case errors.Is(err, votes.ErrOwn):
			writeError(w, http.StatusForbidden, "You can't vote on something you added yourself.")
		case err != nil:
			serverError(w, r, err)
		default:
			writeJSON(w, http.StatusOK, counts)
		}
	})
}
