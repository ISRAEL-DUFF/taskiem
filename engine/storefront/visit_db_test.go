package storefront_test

import (
	"context"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A visit of several services moved by the owner keeps the time clear
// after it (shopping plan F17): the hold ends at its new end plus the
// last service's buffer, as it was booked.
func TestOwnerMovesAVisit(t *testing.T) {
	w := bookingWorld(t, false, "none")
	ctx := context.Background()
	start := slot(3, 10, 0)
	end, until := start.Add(90*time.Minute), start.Add(105*time.Minute)
	ref := storefront.NewReference("ada-kitchen")
	key, hash := storefront.NewStatusKey()
	w.keys[ref] = key
	sub := storefront.Submission{Kind: "booking", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"}, TotalKobo: 300000,
		Payment: "none", Channel: "direct", Submitted: time.Now(), StatusKey: key,
		Booking: &storefront.Booked{ServiceID: "7+99", ServiceName: "Haircut, then Braids", Start: start, End: end, Until: until, Capacity: 1,
			Parts: []storefront.BookedPart{{ServiceID: "7", ServiceName: "Haircut"}, {ServiceID: "99", ServiceName: "Braids"}}}}
	ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, sub)
	if err != nil {
		t.Fatal(err)
	}
	idem := make([]byte, 32)
	copy(idem, ref)
	if _, err := w.env.DB.PublicPool(t, 1).Exec(ctx, `SELECT taskiem_public_book($1, $2, $3, $4, $5, '7+99', $6, $7, 1)`, w.sf.ID, ref, idem, hash, ct, start, until); err != nil {
		t.Fatal(err)
	}
	w.drain()
	to := slot(4, 10, 0)
	if _, err := w.orders.OwnerMove(ctx, w.env.Tenant, ref, to, "user:ada"); err != nil {
		t.Fatal(err)
	}
	var s, u time.Time
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT starts_at, until_at FROM storefront_claims WHERE reference = $1`, ref).Scan(&s, &u); err != nil ||
		!s.Equal(to) || !u.Equal(to.Add(105*time.Minute)) {
		t.Fatalf("moved: %v %v %v", s, u, err)
	}
}
