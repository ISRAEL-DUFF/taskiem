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
	ms := max(every.Milliseconds(), 1)
	sum := sha256.Sum256(fmt.Appendf(nil, "%s\x00%d\x00%d", key, ms, burst))
	var ok bool
	err := pool.QueryRow(ctx, `SELECT taskiem_attempt_take($1, $2, $3)`, sum[:], ms, burst).Scan(&ok)
	return ok, err
}
