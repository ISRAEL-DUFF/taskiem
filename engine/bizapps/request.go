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
	Preview  bool     `json:"preview"`
	Customer Customer `json:"customer"`
	Channel  string   `json:"channel"`
	Mode     string   `json:"mode"`
}

// Customer is who is asking, filled in by Taskiem's server from the person
// signed in: never from a form, a message or the model.
type Customer struct {
	// ID is this person at this company, and another at every other.
	ID string `json:"id"`
	// Name, Phone, Email and WalletAccount only when the person agreed.
	Name            string     `json:"name,omitempty"`
	Phone           string     `json:"phone,omitempty"`
	PhoneVerifiedAt *time.Time `json:"phone_verified_at,omitempty"`
	Email           string     `json:"email,omitempty"`
	WalletAccount   *Account   `json:"wallet_account,omitempty"`
	Language        string     `json:"language"`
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
