package bizapps

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Paying (docs/contracts/app-v1.md, "Being paid"; spec §14, phase A3): a
// company's system answers pay, the person sees Taskiem's own payment
// screen, and the company is told, under one number, until it answers.
// The answer names no account: the money goes to the company's own Taskiem
// wallet, and nowhere else.

// Limits of a request to be paid.
const (
	// MinPayKobo and MaxPayKobo are the least and the most asked at once.
	MinPayKobo = 100
	MaxPayKobo = 1_000_000_000_00
	maxPayFor  = 40
	payWait    = 30 * time.Minute
	maxPayRef  = 64
)

// PayAsk asks for a payment.
type PayAsk struct {
	AmountKobo int64 `json:"amount_kobo"`
	// For is what it is for, in a few words: "Rent savings".
	For string `json:"for"`
	// Ref is the company's own number for this one payment.
	Ref string `json:"ref"`
	// Wait is how long it may be paid, as "20m" or "3h": 30 minutes when
	// it does not say, a day at most.
	Wait string `json:"wait,omitempty"`
}

// Until is when a request to be paid that starts now is over.
func (p PayAsk) Until(now time.Time) time.Time {
	d, err := time.ParseDuration(p.Wait)
	if err != nil {
		d = payWait
	}
	return now.Add(min(max(d, minWait), maxWait))
}

// Paid says a payment was made, in a request of kind paid; in one of kind
// stopped, only Ref is there: the person said not now.
type Paid struct {
	Ref string `json:"ref"`
	// Payment is Taskiem's number for it, the same however often it is
	// told.
	Payment    string     `json:"payment,omitempty"`
	AmountKobo int64      `json:"amount_kobo,omitempty"`
	At         *time.Time `json:"paid_at,omitempty"`
	// Late: it came after the time the company gave was over, or after the
	// person had said not now. Take it, or send it back.
	Late bool `json:"late,omitempty"`
	// Agreement is the repeated payment it is one of, and On its day.
	Agreement string `json:"agreement,omitempty"`
	On        string `json:"on,omitempty"`
}

var payRefRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,63}$`)

// GoodPayRef reports whether a company's own number for a payment, or for
// money it sends back, can be one.
func GoodPayRef(s string) bool { return payRefRe.MatchString(s) }

func (r *reader) pay(p *PayAsk) {
	if r.doc == nil || !r.doc.Pays {
		r.fail("it asks to be paid, and your app does not say it does (Connection)")
		return
	}
	if p.AmountKobo < MinPayKobo || p.AmountKobo > MaxPayKobo {
		r.fail("pay.amount_kobo is %d; it is in kobo, from %d (₦1) to %d", p.AmountKobo, MinPayKobo, int64(MaxPayKobo))
	}
	p.For = r.text("pay.for", p.For, maxPayFor, true)
	if !GoodPayRef(p.Ref) {
		r.fail("pay.ref is your own number for this payment: up to %d letters, digits, dots, dashes, colons, slashes or underscores", maxPayRef)
	}
	if p.Wait != "" {
		if d, err := time.ParseDuration(p.Wait); err != nil || d < minWait || d > maxWait {
			r.fail("pay.wait is %q; say how long as \"20m\" or \"3h\", from a minute to a day", p.Wait)
		}
	}
}

// PaymentID is a payment's number as a company sees it.
func PaymentID(id uuid.UUID) string { return "pay_" + strings.ReplaceAll(id.String(), "-", "") }

// ParsePaymentID reads a payment's number back.
func ParsePaymentID(s string) (uuid.UUID, bool) {
	hexes, ok := strings.CutPrefix(s, "pay_")
	if !ok || len(hexes) != 32 {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(hexes)
	return id, err == nil
}

// How long telling a company goes on, and when somebody looks (§14.2).
const (
	// PayChecking: a payment not answered by then is said to be checked.
	PayChecking = time.Minute
	// PayAlert: the company's own people are told.
	PayAlert = 15 * time.Minute
	// PayLate: the person is told, and Taskiem's people; and if its system
	// confirmed nothing for anyone since, it is slow.
	PayLate = 24 * time.Hour
	// PaySlowMany payments of PaySlowPeople people at least, each not
	// answered for PaySlowAfter and nobody else's since, make it slow as one
	// that is late does: who is about to pay is told so.
	PaySlowMany   = 3
	PaySlowPeople = 2
	PaySlowAfter  = time.Hour
	// PayStopAfter: slow for so long, with nothing confirmed, its app stops
	// (taskiem_app_unheard_stop has the same week).
	PayStopAfter = 7 * 24 * time.Hour
	// PayTellFor: it is not told of a payment any more.
	PayTellFor = 30 * 24 * time.Hour
)

// PayTellAfter is how long to wait before a company is told again, after
// it was told tries times and did not answer.
func PayTellAfter(tries int) time.Duration {
	return min(15*time.Second<<min(max(tries-1, 0), 8), time.Hour)
}
