package api_test

import (
	"strings"
	"testing"
)

// Airtime and data in words (docs/spec/saved-smart-objects.md §9): read,
// the number taken (a Smarto's phone, the one on the network said), the
// network and the number said, masked; nothing bought while no provider
// sells airtime.
func TestAirtimeInWords(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@airtime.test")
	owner.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "adeyemi", "title": "Adeyemi", "details": map[string]any{"phone": "08031234567"}})
	owner.must(201, "POST", "/v1/saved/group", map[string]any{"name": "adeyemi", "saved": map[string]any{"kind": "provider_account", "title": "Adeyemi Glo",
		"details": map[string]any{"type": "phone", "provider": "Glo", "number": "09051234567"}}})

	got := taskiemSays(t, owner, "recharge N500 MTN airtime to @adeyemi")
	for _, want := range []string{"₦500 airtime to @adeyemi: MTN", "4567", "Nothing was bought", "Receive money with Taskiem"} {
		if !strings.Contains(got, want) {
			t.Fatalf("MTN: %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, "08031234567") {
		t.Fatalf("in full: %q", got)
	}
	// The network said takes his number on it.
	if got = taskiemSays(t, owner, "recharge 1k glo airtime for @adeyemi"); !strings.Contains(got, "Glo") || !strings.Contains(got, "4567") || !strings.Contains(got, "₦1,000") {
		t.Fatalf("Glo: %q", got)
	}
	if strings.Contains(got, "MTN") {
		t.Fatalf("Glo took MTN: %q", got)
	}
	// Data, nothing said of the network, two phones: asked which, never
	// the main one taken in silence; the network said takes its phone.
	if got = taskiemSays(t, owner, "buy 1GB data for @adeyemi"); !strings.Contains(got, "Which phone for @adeyemi?") || strings.Contains(got, "(main)") {
		t.Fatalf("data, asked: %q", got)
	}
	taskiemSays(t, owner, "cancel")
	if got = taskiemSays(t, owner, "buy 1GB MTN data for @adeyemi"); !strings.Contains(got, "1GB data to @adeyemi: MTN") {
		t.Fatalf("data: %q", got)
	}
	// A number typed: its network from its prefix.
	if got = taskiemSays(t, owner, "send 1k airtime to 08051234567"); !strings.Contains(got, "Glo") {
		t.Fatalf("a number: %q", got)
	}
	// A network said that its prefix does not show: said, not trusted.
	if got = taskiemSays(t, owner, "recharge 500 airtel airtime to 08031234567"); !strings.Contains(got, "looks like MTN") {
		t.Fatalf("a guess: %q", got)
	}
}
