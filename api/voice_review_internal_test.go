package api

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/uuid"
)

// The gathered reply for several things said (B25): within WhatsApp's
// 1,024, each line's number and a payment's link whole; Send and Don't
// send of one thing both in the list or neither, ten rows at most, and
// the rest said to be in Voice.
func TestVoicePartsWordsFit(t *testing.T) {
	s := &Server{PublicURL: "https://taskiem.test"}
	var parts []VoiceCommand
	for i := range 8 {
		v := VoiceCommand{ID: uuid.New(), Line: strings.Repeat("Invoice to Chidi Okafor for the catering ", 6), State: "held"}
		if i == 2 {
			id := uuid.New()
			v.State, v.MadeID = "ready_to_pay", &id
		}
		parts = append(parts, v)
	}
	text, list, _ := s.voicePartsWords(parts, 1000)
	if n := utf8.RuneCountInString(text); n > 1000 {
		t.Fatalf("%d runes: %s", n, text)
	}
	for i := range parts {
		if !strings.Contains(text, fmt.Sprintf("\n%d. ", i+1)) {
			t.Errorf("line %d's number cut: %s", i+1, text)
		}
	}
	if !strings.Contains(text, "https://taskiem.test/payments/"+parts[2].MadeID.String()) {
		t.Errorf("the payment's link cut: %s", text)
	}
	rows := list.Sections[0].Rows
	if len(rows) > 10 || len(rows)%2 != 1 {
		t.Fatalf("rows: %d", len(rows))
	}
	for _, r := range rows {
		if strings.HasPrefix(r.Title, "Send ") {
			n := strings.TrimPrefix(r.Title, "Send ")
			found := false
			for _, o := range rows {
				found = found || o.Title == "Don't send "+n
			}
			if !found {
				t.Errorf("Send %s without its Don't send", n)
			}
		}
	}
	if !strings.HasSuffix(text, "Undo or send the rest in Voice in Taskiem.") {
		t.Errorf("the rest: %s", text)
	}
}

// A choice's button never cuts a figure (B25).
func TestVoiceButtonTitle(t *testing.T) {
	for in, want := range map[string]string{
		"It was ₦250,000":                        "It was ₦250,000",
		"₦12,500 (5 at ₦2,500)":                  "₦12,500",
		"Indomie carton ₦12,500 (5 at ₦2,500)":   "Indomie ₦12,500",
		"Chidinma Okafor-Adebayo of Lekki Phase": "Chidinma Okafor-Ade…",
	} {
		if got := voiceButtonTitle(in); got != want || utf8.RuneCountInString(got) > 20 {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
