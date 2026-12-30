//go:build e2e

package api_test

import (
	"strings"
	"testing"
)

// Every phrase the menus teach does said what it does typed, or asks a tap
// first: none is kept as a note or as nothing to do (VT2 vt-before-note).
// Over several businesses, side by side.
func TestVoiceMenuPhrases(t *testing.T) {
	t.Parallel()
	lost := func(t *testing.T, say string, v map[string]any) {
		t.Helper()
		text := saidText(v)
		if v["state"] == "note" || v["state"] == "nothing" || v["state"] == "failed" || text == "" || strings.Contains(text, "couldn't read") || strings.Contains(text, "I wasn't sure") {
			t.Errorf("%q: %v %q", say, v["state"], text)
		}
	}
	for name, says := range map[string][]string{
		"shop": {"stock", "stock Rice", "count Rice 40", "adjust rice -2 spoilt", "received 50 cartons of indomie", "add service Haircut 30 2000", "suppliers", "add supplier Dangote Depot 0803 123 4567 for rice", "order from Dangote",
			"add product Meat pie 1500", "price Rice 48000", "hide Rice", "my page", "close shop", "hours mon-sat 8-6"},
		"money": {"who owes me", "sales today", "how did we do today", "how did we do this week", "balance Bisi", "cash in 5000", "spent 5000 on fuel", "Bisi owes 5000", "Bisi paid 2000 cash",
			"send Bisi her balance", "invoice Bisi 20,000 for catering", "sold 2 bags of rice 90,000 cash", "plan", "my plan", "saved"},
		"staff": {"my tasks", "approvals", "status", "tables", "my reminders", "clock in", "clock out", "who is in", "help", "fronts", "language", "switch"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := saidRig(t, name+"@menuphrases.test")
			withPurchases(g.w.world)
			for _, x := range says {
				lost(t, x, g.say(t, g.owner, x))
			}
		})
	}
	t.Run("orders", func(t *testing.T) {
		t.Parallel()
		w, ada, _, _, _ := linkedRider(t)
		rv := newRiderVoice(w)
		a, b := w.order(t, "none"), w.order(t, "none")
		for _, x := range []string{"orders", "order " + a, "order " + a + " ready", "order " + b + " paid cash", "refund " + b, "riders", "deliveries", "order " + b + " to Musa",
			"turn on deliveries", "bookings", "off 25 Dec", "approvals"} {
			lost(t, x, ada.riderSay(t, rv, "", x))
		}
	})
}
