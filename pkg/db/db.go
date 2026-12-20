// Package db connects to the Neon Postgres database.
//
// The connection pool is created on first use and then reused for as long
// as the program runs: on Vercel that's as long as the function instance
// stays warm, locally it's until you stop cmd/dev.
package db

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotConfigured means DATABASE_URL is not set.
var ErrNotConfigured = errors.New("db: DATABASE_URL is not set")

var (
	mu   sync.Mutex
	pool *pgxpool.Pool
)

// Pool returns the shared connection pool, creating it the first time.
//
// If creating it fails, the next call tries again, so a warm Vercel
// instance doesn't stay broken after one bad attempt.
func Pool() (*pgxpool.Pool, error) {
	mu.Lock()
	defer mu.Unlock()

	if pool != nil {
		return pool, nil
	}

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, ErrNotConfigured
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		// Don't wrap err: it can contain the URL, password included.
		return nil, errors.New("db: DATABASE_URL is not a valid connection address")
	}

	// Many short-lived function instances may be connected at once, each
	// with its own pool, so keep each pool small. Use Neon's pooled address
	// (the host with -pooler in it) so they share Neon's own pool.
	cfg.MaxConns = 4
	cfg.MinConns = 0
	// Close connections that sit unused, so an idle instance doesn't hold
	// them open (and Neon can scale down to zero).
	cfg.MaxConnIdleTime = 1 * time.Minute

	p, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("db: create pool: %w", err)
	}
	pool = p
	return pool, nil
}

// Ping runs SELECT 1, to check the database answers.
func Ping(ctx context.Context) error {
	p, err := Pool()
	if err != nil {
		return err
	}
	var one int
	if err := p.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		return fmt.Errorf("db: SELECT 1: %w", err)
	}
	return nil
}
