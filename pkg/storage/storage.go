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

// ErrNotConfigured means one or more of the R2_... settings is not set.
var ErrNotConfigured = errors.New("storage: R2 is not configured")

// UploadURL returns a link that lets whoever has it upload one file to R2
// under the name key, by sending it with PUT.
//
// The upload must send the same Content-Type as given here, or R2 refuses
// it. That way a link made for a photo can't be used for, say, a web page.
// Until it expires the link can be used again, which replaces the file, so
// give every upload its own new key.
//
// Making the link is only a calculation with our secret key. Nothing is sent
// to R2, so a wrong key only shows up when the link is used.
func UploadURL(ctx context.Context, key, contentType string) (string, error) {
	s, err := settings("R2_ACCOUNT_ID", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY", "R2_BUCKET")
	if err != nil {
		return "", err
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

	req, err := s3.NewPresignClient(client).PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s["R2_BUCKET"]),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(uploadLinkLife))
	if err != nil {
		return "", fmt.Errorf("storage: make upload link: %w", err)
	}
	return req.URL, nil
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
