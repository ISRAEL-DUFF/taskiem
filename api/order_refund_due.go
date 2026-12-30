package api

import (
	"context"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// OrderRefundDue tells a business's people who settle its orders of money
// of a customer's waiting to be sent back with nobody having decided it
// (storefront.Orders RefundDue): an order part paid and not in full by its
// time (late 0), or a share of late kobo paid after the order could no
// longer take it. Money of a customer's
// waits on a person, so it goes at once, never held for a summary
// (docs/spec/busy-day.md); the notice opens the order, where it is marked
// refunded.
func (s *Server) OrderRefundDue(ctx context.Context, tenant uuid.UUID, ord storefront.Order, late int64) {
	link := "/storefront/orders/" + ord.Reference
	if late > 0 {
		paid := storefront.FormatNaira(late)
		s.tellHolders(ctx, tenant, []string{PermStorefrontManage}, "order:late_share:"+ord.Reference+":"+strconv.FormatInt(late, 10), link,
			func(l lang.Tag) (string, string) {
				if !ord.PaidInShares {
					return tr(l, "order.late_money.title", "paid", paid, "reference", ord.Reference),
						tr(l, "order.late_money.body", "paid", paid, "reference", ord.Reference)
				}
				return tr(l, "order.refund_due.title", "paid", paid, "reference", ord.Reference),
					tr(l, "order.late_share.body", "paid", paid, "reference", ord.Reference)
			})
		return
	}
	paid := storefront.FormatNaira(ord.RefundKobo())
	name := strings.TrimSpace(ord.Customer.Name)
	s.tellHolders(ctx, tenant, []string{PermStorefrontManage}, "order:refund_due:"+ord.Reference, link,
		func(l lang.Tag) (string, string) {
			who := name
			if who == "" {
				who = tr(l, "order.refund_due.someone")
			}
			body := "order.refund_due.body"
			if ord.PaidAt != nil {
				body = "order.paid_late.body" // the whole of it, after it closed
			}
			return tr(l, "order.refund_due.title", "paid", paid, "reference", ord.Reference),
				tr(l, body, "customer", who, "paid", paid, "reference", ord.Reference)
		})
}
