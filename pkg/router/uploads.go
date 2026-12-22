package router

import (
	"errors"
	"net/http"

	"github.com/babianoo/awoofle/pkg/auth"
	"github.com/babianoo/awoofle/pkg/storage"
)

// newUpload answers with a link for uploading one file straight to R2. The
// page says what it wants to upload before it does (see js/upload.js).
func newUpload(w http.ResponseWriter, r *http.Request, user auth.User) {
	var form struct {
		Type string `json:"type"` // like "image/jpeg"
		Size int64  `json:"size"` // in bytes
	}
	if !readJSON(w, r, &form) {
		return
	}

	upload, err := storage.NewUpload(r.Context(), user.ID, form.Type, form.Size)
	switch {
	case errors.Is(err, storage.ErrFileType):
		writeError(w, http.StatusBadRequest, "We can't use this type of file.")
	case errors.Is(err, storage.ErrFileSize):
		writeError(w, http.StatusBadRequest, "This file is empty or too big.")
	case err != nil:
		serverError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, upload)
	}
}
