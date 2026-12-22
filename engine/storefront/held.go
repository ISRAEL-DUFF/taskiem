package storefront

import (
	"context"
	"crypto/sha256"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrHeld refuses a booking from an account that already has as many
// bookings at the storefront as it may that are neither paid for nor
// confirmed.
var ErrHeld = errors.New("storefront: too many bookings wait to be paid for or confirmed")

// How many bookings one account may have at a storefront that are
// neither paid for nor confirmed, when it books through the door: a
// person three, as one phone number may on the public page; a linked
// business nine, as an address many people share may.
const (
	HeldByPerson   = 3
	HeldByBusiness = 9
)

// PersonHolder and BusinessHolder name who holds a claim taken through
// the door, as a claim's phone_hash keeps it: a digest of the account's
// id, which can match no phone number's.
func PersonHolder(person uuid.UUID) []byte   { return doorHolder("person", person) }
func BusinessHolder(tenant uuid.UUID) []byte { return doorHolder("business", tenant) }

func doorHolder(kind string, id uuid.UUID) []byte {
	h := sha256.Sum256([]byte("held claim account\x00" + kind + "\x00" + id.String()))
	return h[:16]
}

// HoldFor marks the claim just taken for reference, in its transaction
// and in the seller's scope, with who took it; ErrHeld when they would
// then hold more than limit unpaid, unconfirmed claims at the storefront
// (the caller's transaction is then undone, and the claim with it). A
// claim marked before is left as it is.
func HoldFor(ctx context.Context, tx pgx.Tx, reference string, holder []byte, limit int) error {
	var sf uuid.UUID
	err := tx.QueryRow(ctx, `SELECT storefront_id FROM storefront_claims WHERE reference = $1 AND phone_hash IS NULL AND addr_hash IS NULL AND expires_at > now()`, reference).Scan(&sf)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// The lock taskiem_public_claim_held takes, so the count is exact.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('storefront-held:' || $1::uuid::text, 0))`, sf); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_claims SET phone_hash = $2 WHERE reference = $1`, reference, holder); err != nil {
		return err
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM storefront_claims WHERE storefront_id = $1 AND phone_hash = $2 AND expires_at > now()`, sf, holder).Scan(&n); err != nil {
		return err
	}
	if n > limit {
		return ErrHeld
	}
	return nil
}
