package api

import (
	"strings"
	"testing"
)

// Every refusal of the PIN is said without the passkey a page inside
// Telegram cannot ask for.
func TestPinInTelegram(t *testing.T) {
	for why, c := range map[string][2]string{
		"no_pin":           {"You have no PIN set: confirm with your passkey.", "no Taskiem PIN yet"},
		"pin_limit":        {"Over your PIN's limit of ₦100,000 a payment: use your passkey for this one.", "limit of ₦100,000 a payment. Open Taskiem"},
		"pin_locked":       {"Your PIN is locked after too many wrong tries, until 15:04. Use your passkey instead.", "until 15:04. You can pay this in Taskiem."},
		"pin_passkey_only": {"This one needs the owner's OK: confirm it with your passkey.", "Open Taskiem to pay it."},
		"":                 {"", "Open Taskiem to pay it."},
	} {
		if got := pinInTelegram(why, c[0]); !strings.Contains(got, c[1]) || strings.Contains(got, "use your passkey") || strings.Contains(got, "Use your passkey") {
			t.Errorf("%s: %s", why, got)
		}
	}
}
