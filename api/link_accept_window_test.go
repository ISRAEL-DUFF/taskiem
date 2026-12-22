package api_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
)

// An accepted order whose invoice is raised and not yet sent is owed all
// the same: it counts against the buyer's credit limit until its invoice
// does.
func TestOrderWithADraftInvoiceCountsAgainstTheLimit(t *testing.T) {
	ctx := context.Background()
	c := newCreditWorld(t, true) // a limit of ₦100,000
	link := c.seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	c.seller.must(200, "PUT", "/v1/links/"+link+"/trade", map[string]any{"invoice_at": "accepted"})
	a := c.send(t, "p1", 2) // ₦60,000
	drainLinked(t, c.w.world)
	if o := c.trade(t, a); o["status"] != "accepted" || o["invoice_id"] == nil {
		t.Fatalf("setup: %v, invoice %v", o["status"], o["invoice_id"])
	}
	// As between the invoice being raised and it being sent, or for as
	// long as sending it fails: a draft. (A sent invoice is never a draft
	// again, so the test puts the row back by hand.)
	for _, q := range []string{`ALTER TABLE customer_invoices DISABLE TRIGGER customer_invoice_status`,
		`UPDATE customer_invoices SET status = 'draft', sent_at = NULL`,
		`ALTER TABLE customer_invoices ENABLE TRIGGER customer_invoice_status`} {
		if _, err := c.w.env.DB.Admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	seller, buyer := uuid.MustParse(c.sellerID), uuid.MustParse(c.buyerID)
	var owed int64
	if err := db.InTenantTx(ctx, c.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		owed, err = links.OpenBalanceTx(ctx, tx, seller, buyer, uuid.MustParse(link))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if owed != 6000000 {
		t.Errorf("owed with the order's invoice a draft: %d, want 6000000", owed)
	}
	// Void, it is owed no longer.
	if _, err := c.w.env.DB.Admin.Exec(ctx, `UPDATE customer_invoices SET voided_at = now(), void_reason = 'test' WHERE tenant_id = $1`, c.sellerID); err != nil {
		t.Fatal(err)
	}
	if err := db.InTenantTx(ctx, c.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		owed, err = links.OpenBalanceTx(ctx, tx, seller, buyer, uuid.MustParse(link))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if owed != 0 {
		t.Errorf("owed with the order's invoice void: %d", owed)
	}
}

// The buyer's counter is made against the seller's answer as it is: when
// the buyer's own copy of the answer has another number of lines, the
// counter is refused, not half made.
func TestCounterAgainstAnAnswerOfAnotherLength(t *testing.T) {
	ctx := context.Background()
	x, _ := offeredWorld(t, false)
	ref := x.handOrder(t, "a", "Sachet water", 3, 1500)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "changed" {
		t.Fatalf("setup: %v", o["status"])
	}
	po := x.purchase(t, ref)["id"].(string)
	// The seller's answer grows a line the buyer's copy does not have.
	if _, err := x.w.env.DB.Admin.Exec(ctx, `UPDATE link_orders SET change = change || jsonb_build_array(change->0) WHERE purchase_reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	st, body := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/counter", map[string]any{"prices": []int{1500}})
	if st != 409 {
		t.Errorf("a counter against an answer of another length: %d %v", st, body)
	}
	if o := x.order(t, ref); o["status"] != "changed" {
		t.Errorf("the order after: %v", o["status"])
	}
}

// What the checks for an order accepted with no person read of the link
// (is it active, does it accept by itself) holds until the accept ends:
// a link being ended, or set not to accept by itself, at the same moment
// is waited for and then read.
func TestAcceptWaitsForTheLinkBeingChanged(t *testing.T) {
	ctx := context.Background()
	for name, c := range map[string]struct {
		change func(tx pgx.Tx, seller, link uuid.UUID) error
		why    string
	}{
		"ended": {func(tx pgx.Tx, seller, link uuid.UUID) error {
			_, err := links.AnswerTx(ctx, tx, link, links.End, links.Actor{Type: "user", ID: uuid.NewString()})
			return err
		}, links.WaitsLink},
		"set not to accept by itself": {func(tx pgx.Tx, seller, link uuid.UUID) error {
			return links.SetTradeTx(ctx, tx, seller, link, links.Trade{InvoiceAt: links.InvoiceAtDelivered, AutoAccept: false}, "test")
		}, links.WaitsNotAlone},
	} {
		t.Run(name, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
			ref := x.byHand(t, "a", 3)
			drainLinked(t, x.w.world)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": true})
			seller, link := uuid.MustParse(tenantOf(t, x.seller)), uuid.MustParse(x.sellerLink)
			changing, release, changed := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			go func() {
				changed <- db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
					if err := c.change(tx, seller, link); err != nil {
						close(changing)
						return err
					}
					close(changing)
					<-release // not yet committed
					return nil
				})
			}()
			<-changing
			asked := make(chan error, 1)
			go func() {
				asked <- db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
					_, err := links.UnattendedTx(ctx, tx, seller, ref, links.Ask{Way: links.BySystem})
					return err
				})
			}()
			select {
			case err := <-asked:
				close(release)
				<-changed
				t.Fatalf("the accept did not wait for the link being %s: %v", name, err)
			case <-time.After(700 * time.Millisecond):
			}
			close(release)
			if err := <-changed; err != nil {
				t.Fatal(err)
			}
			err := <-asked
			var w *links.WaitsError
			if !errors.As(err, &w) || w.Why != c.why {
				t.Errorf("after the link was %s: %v", name, err)
			}
		})
	}
}
