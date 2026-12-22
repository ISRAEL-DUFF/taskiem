package invoicing

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// A payment Taskiem counted by itself from the payer's transfer came
// from outside the business; one a member recorded or confirmed did not.
// An invoice is paid from outside when the latest payment standing was.
func TestPaidFromOutside(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	undo := uuid.New()
	rail := Payment{By: "system:paystack", CreatedAt: at}
	member := Payment{By: uuid.NewString(), CreatedAt: at.Add(time.Hour)}
	key := Payment{By: "key:" + uuid.NewString(), CreatedAt: at.Add(time.Hour)}
	undone := Payment{By: "system:paystack", CreatedAt: at.Add(2 * time.Hour), UndoneBy: &undo}
	for name, c := range map[string]struct {
		payments []Payment
		want     bool
	}{
		"the payer's transfer, matched by Taskiem": {[]Payment{rail}, true},
		"a member recorded it":                     {[]Payment{member}, false},
		"an API key recorded it":                   {[]Payment{key}, false},
		"a transfer, then a member's last part":    {[]Payment{rail, member}, false},
		"a member's part, then an undone transfer": {[]Payment{member, undone}, false},
		"a transfer, with a later one undone":      {[]Payment{rail, undone}, true},
		"no payment standing":                      {[]Payment{undone}, false},
	} {
		if got := paidFromOutside(Invoice{Payments: c.payments}); got != c.want {
			t.Errorf("%s: paid from outside %v, want %v", name, got, c.want)
		}
	}
}
