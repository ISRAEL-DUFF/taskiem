package api

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// An order button reads back as signed, within WhatsApp's 200 characters
// for a reply's id; altered, signed with another key, or of another kind,
// it does not; one naming another business is refused before anything is
// looked at.
func TestOrderButtonSigned(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	b := orderButton{Pay: true, Tenant: uuid.New(), Draft: uuid.New(), Version: 12}
	p := signOrderButton(key, b)
	if len(p) > 200 || !strings.HasPrefix(p, orderButtonPrefix) {
		t.Fatalf("payload %q", p)
	}
	got, err := parseOrderButton(key, p)
	if err != nil || got != b {
		t.Fatalf("read back %+v %v", got, err)
	}
	if _, err := parseOrderButton(bytes.Repeat([]byte{8}, 32), p); err == nil {
		t.Fatal("another key's button read")
	}
	for i := len(orderButtonPrefix); i < len(p); i++ {
		if p[i] == '.' {
			continue
		}
		c := byte('A')
		if p[i] == 'A' {
			c = 'B'
		}
		if _, err := parseOrderButton(key, p[:i]+string(c)+p[i+1:]); err == nil {
			t.Fatalf("altered at %d and read", i)
		}
	}
	for _, bad := range []string{"", "oc1.", "oc1.x.y", "mx1." + strings.TrimPrefix(p, orderButtonPrefix), p + "A"} {
		if _, err := parseOrderButton(key, bad); err == nil {
			t.Fatalf("%q read", bad)
		}
	}

	s := &Server{ChatSigner: whatsapp.Signer{Key: key}, Logger: slog.New(slog.DiscardHandler)}
	if out := s.confirmPressed(context.Background(), uuid.New(), uuid.New(), uuid.New(), "Confirm", p); !out.Taken || !out.Refused {
		t.Fatalf("another business's button: %+v", out)
	}
}

// Why WhatsApp did not take a message is said in plain words, with no
// code and none of the service's own.
func TestWhatsAppRefusedWords(t *testing.T) {
	for code, want := range map[int]string{131026: "not on WhatsApp", 131056: "Wait a few minutes", 100: "Send it again"} {
		got := whatsAppRefused(fmt.Errorf("sending: %w", &whatsapp.GraphError{Status: 400, Code: code, Message: "Message undeliverable", Trace: "AbC"}))
		if !strings.Contains(got, want) || strings.Contains(got, "code") || strings.Contains(got, "undeliverable") || strings.Contains(got, "400") {
			t.Errorf("%d: %q", code, got)
		}
	}
}
