package secrets

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"

	"github.com/google/uuid"
)

// ErrNoPinKey: the platform has no PIN key (TASKIEM_PIN_KEY). No PIN can
// be set or checked without it: nothing falls back to an unkeyed value.
var ErrNoPinKey = errors.New("secrets: the PIN key is not set (TASKIEM_PIN_KEY)")

// PinKeyLen is the PIN key's length in bytes.
const PinKeyLen = 32

// PinMAC is a person's PIN as the database keeps it: HMAC-SHA-256 of the
// person and the PIN under the platform's PIN key. A PIN is four digits,
// so any hash of it alone can be tried in full by whoever holds the
// table; keyed, the table says nothing without the key, which is held in
// the process's own configuration and never in the database. The person
// is part of it, so two people with one PIN keep different values.
func (v *Vault) PinMAC(user uuid.UUID, pin string) ([]byte, error) {
	if v == nil || len(v.PinKey) != PinKeyLen {
		return nil, ErrNoPinKey
	}
	m := hmac.New(sha256.New, v.PinKey)
	m.Write([]byte("taskiem pin v1\x00"))
	m.Write(user[:])
	m.Write([]byte{0})
	m.Write([]byte(pin))
	return m.Sum(nil), nil
}
