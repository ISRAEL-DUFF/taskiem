package api_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A linked business's order is paid on its invoice, never on the order.
// It is not among the orders money is matched to, and a payment counted
// towards it is refused: the order stays as it is, for the seller to
// move by the linked order's own steps.
func TestLinkedOrderTakesNoPayment(t *testing.T) {
	for name, alone := range map[string]bool{"received": false, "accepted": true} {
		t.Run(name, func(t *testing.T) {
			x := newSellersItemWorld(t, 1, true)
			x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": alone})
			drainLinked(t, x.w.world)
			ref := x.byHand(t, "paid", 3)
			drainLinked(t, x.w.world)
			o := x.order(t, ref)
			if o["status"] != name {
				t.Fatalf("the order is %v", o["status"])
			}
			seller, own := uuid.MustParse(tenantOf(t, x.seller)), o["order_reference"].(string)
			ctx := context.Background()
			err := db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
				list, err := x.w.srv.Orders.Matchables(ctx, tx, seller, 0)
				if err != nil {
					return err
				}
				for _, m := range list {
					if m.Reference == own {
						t.Errorf("money is offered against the linked order %s", own)
					}
				}
				_, err = x.w.srv.Orders.CountPayment(ctx, tx, seller, own, storefront.PaymentIn{AmountKobo: 6000, How: "manual", By: "user:" + uuid.NewString()})
				return err
			})
			if !errors.Is(err, storefront.ErrDecision) {
				t.Errorf("a payment was counted towards the linked order: %v", err)
			}
			if after := x.order(t, ref); after["status"] != name || after["order_status"] != o["order_status"] {
				t.Errorf("the order moved: %v (%v), was %v (%v)", after["status"], after["order_status"], o["status"], o["order_status"])
			}
			// The seller still cancels it by the linked order's own step.
			x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/"+map[bool]string{true: "cancel", false: "decline"}[alone], map[string]any{"note": "out of stock"})
		})
	}
}
