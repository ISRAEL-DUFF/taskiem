package bizapps

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// The request a company's system is sent, and its signature
// (docs/contracts/app-v1.md, "The request").

// The headers of a request.
const (
	HeaderRequest   = "Taskiem-Request"
	HeaderSignature = "Taskiem-Signature"
)

// Kinds of request.
const (
	KindCommand = "command"
	KindAdded   = "added"
	KindRemoved = "removed"
	// KindLink brings in an account the person has with the company.
	KindLink = "link"
	// KindStopped: the person gave up on an answer that was to come later.
	KindStopped = "stopped"
	// KindUnlinked: the account they brought is no longer theirs to use
	// here, as their phone number changed; they may bring it again.
	KindUnlinked = "unlinked"
	// KindEvent: what a person said to a yes or no the company sent (tell.go).
	KindEvent = "event"
	// KindChoices asks what a field of a form may be chosen from.
	KindChoices = "choices"
	// KindPaid: the person paid what the company asked for (pay.go), told
	// until it answers.
	KindPaid = "paid"
	// KindCall: a workflow of the company's own asks its system something
	// on the way (app@1/call): answered with data, not with what a person
	// reads.
	KindCall = "call"
	// KindAgreement: what became of a repeated payment they agreed to
	// (repeat.go), told until it answers.
	KindAgreement = "agreement"
)

// Modes: a live person, or a try by the company or Taskiem.
const (
	ModeLive = "live"
	ModeTest = "test"
)

// Window is how old a signature may be.
const Window = 5 * time.Minute

// Request is the body a company's system is sent. Additions only: a system
// reads what it knows and lets the rest be.
type Request struct {
	V int `json:"v"`
	// Request is the request's number again, as in the header, so that it
	// is under the signature too.
	Request string         `json:"request"`
	Kind    string         `json:"kind"`
	Command string         `json:"command,omitempty"`
	Input   map[string]any `json:"input"`
	// Preview: say what would happen, and change nothing. The person has
	// not said yes.
	Preview bool `json:"preview"`
	// Full: the person opened the command's longer answer.
	Full     bool     `json:"full,omitempty"`
	Customer Customer `json:"customer"`
	// AskedBy is who of a business asked, when the customer is one.
	AskedBy *AskedBy `json:"asked_by,omitempty"`
	Channel string   `json:"channel"`
	Mode    string   `json:"mode"`
	// Turn is 2 and on when the same command comes again with one more
	// thing the system asked for; First is then the number of its first
	// turn. Each turn has a number of its own.
	Turn  int    `json:"turn,omitempty"`
	First string `json:"first,omitempty"`
	// Pin is the company's own PIN, locked so only the company opens it.
	Pin string `json:"pin,omitempty"`
	// Link is the step of a request of kind link.
	Link *LinkStep `json:"link,omitempty"`
	// Event is the yes or no of a request of kind event.
	Event *Event `json:"event,omitempty"`
	// Choices is which list a request of kind choices wants.
	Choices *ChoicesAsk `json:"choices,omitempty"`
	// Paid is the payment of a request of kind paid; of one of kind
	// stopped, the payment they said not now to.
	Paid *Paid `json:"paid,omitempty"`
	// Agreement is what a request of kind agreement is about.
	Agreement *Agreement `json:"agreement,omitempty"`
}

// Customer is who is asking, filled in by Taskiem's server from the person
// signed in: never from a form, a message or the model.
type Customer struct {
	// ID is this person, or business, at this company, and another at every
	// other.
	ID string `json:"id"`
	// Type is person or business.
	Type string `json:"type,omitempty"`
	// Name, Phone, Email and WalletAccount only when the person agreed.
	Name            string     `json:"name,omitempty"`
	Phone           string     `json:"phone,omitempty"`
	PhoneVerifiedAt *time.Time `json:"phone_verified_at,omitempty"`
	Email           string     `json:"email,omitempty"`
	WalletAccount   *Account   `json:"wallet_account,omitempty"`
	// Account is the company's own number for them, once they brought an
	// account they had.
	Account  string `json:"account,omitempty"`
	Language string `json:"language"`
	// By is who of the business is asking; sent beside the customer, as
	// asked_by.
	By *AskedBy `json:"-"`
}

// Types of customer.
const (
	CustomerPerson   = "person"
	CustomerBusiness = "business"
)

// AskedBy is one of a business's people, as the company may know them: an
// id of their own there, and their name. Nothing else of them is sent.
type AskedBy struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Account is the bank account number of a person's Taskiem wallet, so a
// company can pay them.
type Account struct {
	Number string `json:"number"`
	Bank   string `json:"bank"`
	Name   string `json:"name"`
}

// RequestID is a request's number as a company sees it. A preview has its
// own, so a system that answers one number one way is not confused by the
// real request after it.
func RequestID(id uuid.UUID, preview bool) string {
	s := "req_" + strings.ReplaceAll(id.String(), "-", "")
	if preview {
		s += "_preview"
	}
	return s
}

// TurnID is RequestID of a later turn: what the person added makes it
// another request, so a system that answers one number one way is right.
func TurnID(id uuid.UUID, preview bool, turn int) string {
	s := RequestID(id, preview)
	if turn > 1 {
		s += "_" + strconv.Itoa(turn)
	}
	return s
}

// ParseRequestID reads a request's number back, whichever its turn.
func ParseRequestID(s string) (uuid.UUID, bool) {
	hexes, ok := strings.CutPrefix(s, "req_")
	hexes, _, _ = strings.Cut(hexes, "_")
	if !ok || len(hexes) != 32 {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(hexes)
	return id, err == nil
}

// Sign is the signature header for body at now: a v1 for each key, two
// while a key is being changed.
func Sign(now time.Time, body []byte, keys ...string) string {
	t := strconv.FormatInt(now.Unix(), 10)
	out := "t=" + t
	for _, k := range keys {
		if k != "" {
			out += ",v1=" + hex.EncodeToString(mac(k, t, body))
		}
	}
	return out
}

func mac(key, t string, body []byte) []byte {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(t + "."))
	m.Write(body)
	return m.Sum(nil)
}

// ErrSignature is a signature that does not hold.
var ErrSignature = errors.New("bizapps: the signature does not hold")

// Verify checks a signature header as a company's system does: any of its
// keys, and no older than Window. It is here for the sample service, the
// tests and the guide's example.
func Verify(header string, now time.Time, body []byte, keys ...string) error {
	var t string
	var sums []string
	for _, p := range strings.Split(header, ",") {
		k, v, _ := strings.Cut(strings.TrimSpace(p), "=")
		switch k {
		case "t":
			t = v
		case "v1":
			sums = append(sums, v)
		}
	}
	at, err := strconv.ParseInt(t, 10, 64)
	if err != nil || len(sums) == 0 {
		return fmt.Errorf("%w: it is not t=…,v1=…", ErrSignature)
	}
	if d := now.Sub(time.Unix(at, 0)); d > Window || d < -Window {
		return fmt.Errorf("%w: its time is more than five minutes off", ErrSignature)
	}
	for _, s := range sums {
		got, err := hex.DecodeString(s)
		if err != nil {
			continue
		}
		for _, k := range keys {
			if k != "" && hmac.Equal(got, mac(k, t, body)) {
				return nil
			}
		}
	}
	return fmt.Errorf("%w: no key of yours made it", ErrSignature)
}

// NewKey is a connection's key.
func NewKey() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return "tak_" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
}
