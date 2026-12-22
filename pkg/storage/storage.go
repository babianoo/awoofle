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
	"net/http"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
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
	// ErrNoUpload means the user has no upload with this key. Maybe it was
	// never uploaded, was deleted after a day, or is someone else's.
	ErrNoUpload = errors.New("storage: no such upload")
)

// fileTypes lists the files we accept, by their Content-Type.
//
// Photos are always JPEG, whatever the phone or computer had: js/upload.js
// shrinks them and saves them again. That makes them far smaller than this
// limit, which is only here to stop someone who skips the page.
//
// Videos stay as they are, because changing them takes too long in a browser.
// js/video.js checks their length and removes the place from MP4 and MOV.
var fileTypes = map[string]struct {
	extension string
	maxBytes  int64
}{
	"image/jpeg":      {".jpg", 5 << 20}, // 5 MB
	"video/mp4":       {".mp4", maxVideo},
	"video/webm":      {".webm", maxVideo},
	"video/quicktime": {".mov", maxVideo}, // what iPhones record
}

const maxVideo = 50 << 20 // 50 MB; js/video.js has the same limit

// IsVideo says if a key made by NewUpload or Keep is a video's. If not, it's a
// photo's. The upload link only worked for a file of that type.
func IsVideo(key string) bool {
	switch path.Ext(key) {
	case ".mp4", ".webm", ".mov":
		return true
	}
	return false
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
	client, bucket, err := connect()
	if err != nil {
		return Upload{}, err
	}

	// The random part keeps uploads from replacing each other, and can't be
	// guessed.
	key := fmt.Sprintf("tmp/%d/%s%s", userID, strings.ToLower(rand.Text()), fileType.extension)
	req, err := s3.NewPresignClient(client).PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(uploadLinkLife))
	if err != nil {
		return Upload{}, fmt.Errorf("storage: make upload link: %w", err)
	}
	return Upload{URL: req.URL, Key: key}, nil
}

// uploadKey is what the keys made by NewUpload look like. The first part in
// brackets is the user's id, the second is the random name.
var uploadKey = regexp.MustCompile(`^tmp/([0-9]+)/([a-z0-9]+\.[a-z0-9]+)$`)

// Keep copies a user's upload out of tmp/, so that it isn't deleted, and
// returns the copy's key. It returns ErrNoUpload if the user has no such
// upload.
//
// The copy also makes the file final: the upload link may still work for a
// few minutes, but it can only change the file in tmp/.
func Keep(ctx context.Context, userID int64, key string) (string, error) {
	// The key comes from the user's browser, so don't trust it: without this
	// check, anyone could post someone else's upload.
	parts := uploadKey.FindStringSubmatch(key)
	if parts == nil || parts[1] != strconv.FormatInt(userID, 10) {
		return "", ErrNoUpload
	}
	client, bucket, err := connect()
	if err != nil {
		return "", err
	}

	// A new random name, so the same upload can be used twice.
	kept := "media/" + strings.ToLower(rand.Text()) + path.Ext(parts[2])
	_, err = client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(bucket),
		CopySource: aws.String(bucket + "/" + key),
		Key:        aws.String(kept),
	})
	var answer *awshttp.ResponseError
	if errors.As(err, &answer) && answer.HTTPStatusCode() == http.StatusNotFound {
		return "", ErrNoUpload
	}
	if err != nil {
		return "", fmt.Errorf("storage: keep upload: %w", err)
	}
	return kept, nil
}

// Delete deletes a file for good. A file that doesn't exist is not an error.
func Delete(ctx context.Context, key string) error {
	client, bucket, err := connect()
	if err != nil {
		return err
	}
	_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("storage: delete file: %w", err)
	}
	return nil
}

// connect returns what's needed to talk to R2, and our bucket's name. It
// doesn't send anything yet.
func connect() (client *s3.Client, bucket string, err error) {
	s, err := settings("R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET")
	if err != nil {
		return nil, "", err
	}
	return s3.New(s3.Options{
		Region:       "auto", // the package requires a region, R2 ignores it
		BaseEndpoint: aws.String("https://" + s["R2_ACCOUNT_ID"] + ".r2.cloudflarestorage.com"),
		Credentials:  credentials.NewStaticCredentialsProvider(s["R2_ACCESS_KEY_ID"], s["R2_SECRET_ACCESS_KEY"], ""),
		// By default the package puts a checksum of the file in upload
		// links. We don't have the file when we make the link, so it would
		// be the checksum of an empty one, and wouldn't match what the
		// browser uploads.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
	}), s["R2_BUCKET"], nil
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
