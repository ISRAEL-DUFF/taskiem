package db

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TakeAttempt takes one attempt from key's bucket, which every server
// shares (migration 01620): one every interval, up to burst at once. It
// answers whether there was one to take. It is one statement by the key.
//
// The bucket is named by a digest of the key with its pace, so the same
// key asked for at two paces is two buckets, and no address, email or
// number is stored. On an error the caller decides; a limit on guesses
// refuses.
func TakeAttempt(ctx context.Context, pool *pgxpool.Pool, key string, every time.Duration, burst int) (bool, error) {
	sum, ms := attemptBucket(key, every, burst)
	var ok bool
	err := pool.QueryRow(ctx, `SELECT taskiem_attempt_take($1, $2, $3)`, sum[:], ms, burst).Scan(&ok)
	return ok, err
}

// ReturnAttempt gives back an attempt TakeAttempt took from the same
// bucket (migration 01660): for a limit that takes its attempt before it
// compares a secret, and keeps only the wrong tries. Not given back (an
// error), the attempt stays taken.
func ReturnAttempt(ctx context.Context, pool *pgxpool.Pool, key string, every time.Duration, burst int) error {
	sum, ms := attemptBucket(key, every, burst)
	_, err := pool.Exec(ctx, `SELECT taskiem_attempt_return($1, $2)`, sum[:], ms)
	return err
}

// attemptBucket names a key's bucket at a pace: its digest, and the pace
// in milliseconds.
func attemptBucket(key string, every time.Duration, burst int) ([sha256.Size]byte, int64) {
	ms := max(every.Milliseconds(), 1)
	return sha256.Sum256(fmt.Appendf(nil, "%s\x00%d\x00%d", key, ms, burst)), ms
}
