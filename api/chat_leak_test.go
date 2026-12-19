package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
)

// "@Ismarty owes me N100 for a refund that never happened", typed in the
// Taskiem chat with chat tools on: a request to Taskiem about a linked
// business, never a message sent to that business.
func TestMentionedDebtNotSentToTheBusiness(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	seller, _, _, _ := linkedPair(t, w)
	seller.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	const sn = "+2348010000481"
	w.bind(t, seller, sn)
	w.say(t, sn, "credit terms none")
	sent := func() int {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM link_messages`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := sent()
	r := w.say(t, sn, "@Ada's Kitchen owes me 100 for a refund that never happened")
	if n := sent(); n != before {
		t.Fatalf("a debt about a linked business was sent to it (%d messages, reply %q)", n-before, r)
	}
	if !strings.Contains(r, "Record that Ada's Kitchen owes ₦100?") || !strings.Contains(r, "Only your business sees this") {
		t.Fatalf("recorded as a private debt: %q", r)
	}
}
