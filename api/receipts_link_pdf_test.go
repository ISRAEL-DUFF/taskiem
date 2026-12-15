package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/receipts"
	"github.com/israel-duff/taskiem/engine/sender"
)

// The buyer's copy of a receipt card in a linked business's chat
// (docs/spec/invoices-and-money-log.md §6.7): its PDF, and a credit
// note's, through the link, the seller's own paper; only for a bill of
// this buyer's from that seller, for its people who may read bills.
// Another buyer of the same seller, another business, a link not theirs
// and a member who may not read invoices are refused.
func TestLinkedBuyerReadsReceiptPDF(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	sellerT := uuid.MustParse(sellerID)
	linkOf := func(c *client) string {
		return c.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	}
	link := linkOf(buyer)

	// A second buyer of the same seller.
	other := w.tenant(t, "Bola Foods", "bola@bills.test")
	otherID := tenantOf(t, other)
	other.must(201, "POST", "/v1/links", map[string]any{"business": sellerID, "role": "supplier"})
	for _, l := range seller.must(200, "GET", "/v1/links", nil)["links"].([]any) {
		if l := l.(map[string]any); l["state"] != "active" {
			seller.must(200, "POST", "/v1/links/"+l["id"].(string)+"/accept", nil)
		}
	}
	w.srv.WaitBackground()
	otherLink := linkOf(other)
	if otherLink == link {
		t.Fatal("one link for both buyers")
	}

	// An invoice to each, part paid in cash: a receipt each; a credit
	// note on the first buyer's.
	paid := func(buyerKey string) (string, string) {
		x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "A buyer", "key": "link:" + buyerKey},
			"amount_kobo": 140000, "allow_part_payments": true}, "Idempotency-Key", uuid.NewString())
		seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", uuid.NewString())
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		var rid string
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{sellerT}, func(tx pgx.Tx) error {
			k, err := w.srv.Invoices.CountPayment(ctx, tx, sellerT, x["id"].(string), invoicing.PaymentIn{AmountKobo: 30000, PaymentID: uuid.NewString(), How: "manual", By: "user:d"})
			if err != nil {
				return err
			}
			rc, ok, err := receipts.ForPart(ctx, tx, sellerT, k.PaymentID)
			if !ok && err == nil {
				t.Fatal("no receipt")
			}
			rid = rc.ID.String()
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return x["id"].(string), rid
	}
	inv, rid := paid(buyerID)
	_, otherRid := paid(otherID)
	w.srv.WaitBackground()
	var cid string
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{sellerT}, func(tx pgx.Tx) error {
		c, _, err := receipts.IssueCredit(ctx, tx, w.env.Vault, sellerT, receipts.CreditIn{Invoice: uuid.MustParse(inv), Entry: uuid.New(), AmountKobo: 5000, Reason: receipts.PaidTwice, Method: receipts.Transfer})
		cid = c.ID.String()
		return err
	}); err != nil {
		t.Fatal(err)
	}

	pdf := func(c *client, path string, want int) {
		t.Helper()
		st, h, body := c.rawGet(t, path)
		if st != want {
			t.Fatalf("GET %s: %d, want %d: %.200s", path, st, want, body)
		}
		if want == 200 && (h.Get("Content-Type") != "application/pdf" || !strings.HasPrefix(body, "%PDF")) {
			t.Fatalf("GET %s: not a PDF: %s %.20q", path, h.Get("Content-Type"), body)
		}
	}
	rpath := func(l, id string) string { return "/v1/link-chats/" + l + "/receipts/" + id + "/pdf" }
	cpath := func(l, id string) string { return "/v1/link-chats/" + l + "/credit-notes/" + id + "/pdf" }

	// The buyer reads its own, as the seller does.
	pdf(seller, "/v1/receipts/"+rid+"/pdf", 200)
	pdf(buyer, rpath(link, rid), 200)
	pdf(buyer, cpath(link, cid), 200)
	viewer := addMember(t, w.world, buyer, "vic", "viewer")
	pdf(viewer, rpath(link, rid), 200)
	// The other buyer reads its own, never the first's.
	pdf(other, rpath(otherLink, otherRid), 200)
	pdf(other, rpath(otherLink, rid), 404)
	pdf(other, cpath(otherLink, cid), 404)
	pdf(other, rpath(link, rid), 404)
	// Nor the first the other's; a credit note's id as a receipt; nothing.
	pdf(buyer, rpath(link, otherRid), 404)
	pdf(buyer, rpath(link, cid), 404)
	pdf(buyer, cpath(link, rid), 404)
	pdf(buyer, rpath(link, uuid.NewString()), 404)
	pdf(buyer, rpath(link, "RCT-2026-0001"), 404)
	// The seller has no bills of its own on the link.
	pdf(seller, rpath(link, rid), 404)
	// A business not on the link; a member who may not read invoices.
	stranger := w.tenant(t, "Chika Mart", "chika@bills.test")
	pdf(stranger, rpath(link, rid), 404)
	builder := addMember(t, w.world, buyer, "bob", "builder")
	pdf(builder, rpath(link, rid), 403)

	// Each crossing audited in both chains.
	for _, tenant := range []string{buyerID, sellerID} {
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action IN ('link.bill.receipt', 'link.bill.credit')`, tenant).Scan(&n); err != nil || n < 3 {
			t.Errorf("audited in %s: %d %v", tenant, n, err)
		}
	}
}
