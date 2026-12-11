package secrets_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/secrets"
)

// With no PIN key nothing is worked out: a PIN is never kept or checked
// unkeyed. With one, the value depends on the key, the person and the PIN.
func TestPinMACNeedsTheKeyAndIsPerPerson(t *testing.T) {
	ada, bayo := uuid.New(), uuid.New()
	for _, v := range []*secrets.Vault{nil, {}, {PinKey: []byte("short")}} {
		if _, err := v.PinMAC(ada, "4821"); !errors.Is(err, secrets.ErrNoPinKey) {
			t.Fatalf("no key: %v", err)
		}
	}
	v := &secrets.Vault{PinKey: bytes.Repeat([]byte{1}, secrets.PinKeyLen)}
	one, err := v.PinMAC(ada, "4821")
	if err != nil || len(one) != 32 {
		t.Fatalf("mac: %x %v", one, err)
	}
	again, _ := v.PinMAC(ada, "4821")
	other, _ := v.PinMAC(bayo, "4821")
	wrong, _ := v.PinMAC(ada, "4822")
	rekeyed, _ := (&secrets.Vault{PinKey: bytes.Repeat([]byte{2}, secrets.PinKeyLen)}).PinMAC(ada, "4821")
	if !bytes.Equal(one, again) || bytes.Equal(one, other) || bytes.Equal(one, wrong) || bytes.Equal(one, rekeyed) {
		t.Fatal("the value must follow the key, the person and the PIN")
	}
}
