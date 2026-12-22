// Package storage makes short-lived upload links for Cloudflare R2, where
// Awoofle's photos and videos live.
//
// Files never pass through our backend, because Vercel allows only 4.5 MB
// per request. The browser asks us for a link, then uploads straight to R2.
// R2 understands the same requests as Amazon S3, so we use Amazon's S3
// package pointed at Cloudflare's address.
package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// uploadLinkLife is how long an upload link works. An upload that has
// already started may finish after this.
const uploadLinkLife = 10 * time.Minute

var (
	// ErrNotConfigured means one or more of the R2_... settings is not set.
	ErrNotConfigured = errors.New("storage: R2 is not configured")
	// ErrFileType means we don't accept this type of file.
	ErrFileType = errors.New("storage: file type not allowed")
	// ErrFileSize means the file is empty or too big for its type.
	ErrFileSize = errors.New("storage: file is empty or too big")
)

// fileTypes lists the files we accept, by their Content-Type.
//
// Photos are always JPEG, whatever the phone or computer had: js/upload.js
// shrinks them and saves them again. That makes them far smaller than this
// limit, which is only here to stop someone who skips the page.
var fileTypes = map[string]struct {
	extension string
	maxBytes  int64
}{
	"image/jpeg": {".jpg", 5 << 20}, // 5 MB
}

// Upload is what the browser needs to upload one file.
type Upload struct {
	URL string `json:"uploadUrl"` // send the file here with PUT
	Key string `json:"key"`       // the file's name in R2, to put in the post
}

// NewUpload returns a link that lets whoever has it upload one file for the
// given user. It returns ErrFileType or ErrFileSize if we don't want the
// file.
//
// The type and the exact size are part of the link: R2 refuses anything
// else. So a link made for a photo can't be used for a web page or for a
// huge file.
//
// The file goes to tmp/, where R2 deletes it after a day. Files that belong
// to a post have to be copied out of there. The user's id is in the name, so
// that we can tell whose upload it is without keeping a list.
//
// Making the link is only a calculation with our secret key. Nothing is sent
// to R2, so a wrong key only shows up when the link is used.
func NewUpload(ctx context.Context, userID int64, contentType string, size int64) (Upload, error) {
	fileType, ok := fileTypes[contentType]
	if !ok {
		return Upload{}, ErrFileType
	}
	if size <= 0 || size > fileType.maxBytes {
		return Upload{}, ErrFileSize
	}
	s, err := settings("R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET")
	if err != nil {
		return Upload{}, err
	}

	client := s3.New(s3.Options{
		Region:       "auto", // the package requires a region, R2 ignores it
		BaseEndpoint: aws.String("https://" + s["R2_ACCOUNT_ID"] + ".r2.cloudflarestorage.com"),
		Credentials:  credentials.NewStaticCredentialsProvider(s["R2_ACCESS_KEY_ID"], s["R2_SECRET_ACCESS_KEY"], ""),
		// By default the package puts a checksum of the file in the link.
		// We don't have the file here, so it would be the checksum of an
		// empty one, and wouldn't match what the browser uploads.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
	})

	// The random part keeps uploads from replacing each other, and can't be
	// guessed.
	key := fmt.Sprintf("tmp/%d/%s%s", userID, strings.ToLower(rand.Text()), fileType.extension)
	req, err := s3.NewPresignClient(client).PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s["R2_BUCKET"]),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(uploadLinkLife))
	if err != nil {
		return Upload{}, fmt.Errorf("storage: make upload link: %w", err)
	}
	return Upload{URL: req.URL, Key: key}, nil
}

// PublicURL returns the address where anyone can view the file named key.
//
// Store only the key in the database, not this address, so moving from the
// r2.dev address to our own domain is just a change of R2_PUBLIC_URL.
func PublicURL(key string) (string, error) {
	s, err := settings("R2_PUBLIC_URL")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(s["R2_PUBLIC_URL"], "/") + "/" + key, nil
}

// settings reads the named environment variables. If any are missing, the
// error lists their names (never values).
func settings(names ...string) (map[string]string, error) {
	values := make(map[string]string, len(names))
	var missing []string
	for _, name := range names {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, name)
		}
		values[name] = value
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("%w: missing %s", ErrNotConfigured, strings.Join(missing, ", "))
	}
	return values, nil
}
