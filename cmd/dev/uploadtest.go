package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/babianoo/awoofle/pkg/storage"
)

// uploadTest answers POST /api/uploads/test with a link for uploading one
// PNG to R2, to check that the R2 settings work.
//
// TEMPORARY: remove it when Phase 3 adds real photo uploads. It lives here
// and not in pkg/router so that it never runs on Vercel: it has no login, so
// anyone who found it on the live site could fill our bucket.
func uploadTest(w http.ResponseWriter, r *http.Request) {
	key := "test/" + strings.ToLower(rand.Text()) + ".png"

	uploadURL, err := storage.UploadURL(r.Context(), key, "image/png")
	if err != nil {
		uploadTestError(w, err)
		return
	}
	publicURL, err := storage.PublicURL(key)
	if err != nil {
		uploadTestError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	// Without this, every & in the link is written as \u0026, and copying
	// the link out of the response by hand gives a broken one.
	enc.SetEscapeHTML(false)
	enc.Encode(map[string]string{
		"uploadUrl": uploadURL,
		"key":       key,
		"publicUrl": publicURL,
	})
}

func uploadTestError(w http.ResponseWriter, err error) {
	log.Printf("upload test: %v", err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
