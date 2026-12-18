package api

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// invoicesWords ask for the invoices not paid.
var invoicesWords = map[string]bool{"/invoices": true, "invoices": true, "my invoices": true, "our invoices": true, "unpaid invoices": true,
	"invoices not paid": true, "due invoices": true, "late invoices": true, "open invoices": true}

// invoicesShown is how many invoices not paid the chat lists; the rest
// are counted, on the Invoices page.
const invoicesShown = 8

// waInvoicesShow answers "/invoices", "my invoices", "I have a due
// invoice" in the chat itself (chat-understanding-plan.md, the tester's):
// the invoices not paid yet, the late ones first, each with who, what is
// left and when it is due; the page only for the rest.
func (s *Server) waInvoicesShow(ctx context.Context, c *chat) error {
	if s.Invoices == nil {
		return c.say(ctx, s, c.t("wa.invoices.none"))
	}
	// Those not paid, each state read by itself, however old.
	var open []invoicing.Invoice
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		for _, st := range []string{"overdue", "part_paid", "sent", "recorded"} {
			list, err := s.Invoices.ListOf(ctx, tx, c.tenant.ID, st, "invoice", 200)
			if err != nil {
				return err
			}
			open = append(open, list...)
		}
		return nil
	}); err != nil {
		return err
	}
	today := time.Now().In(lagosTZ).Format(time.DateOnly)
	late := func(x invoicing.Invoice) bool { return x.Status == "overdue" || x.DueOn != "" && x.DueOn < today }
	var due int64
	for _, x := range open {
		due += x.DueKobo
	}
	if len(open) == 0 {
		return c.say(ctx, s, c.t("wa.invoices.none"))
	}
	// The late first, the longest late first; then the soonest due.
	slices.SortStableFunc(open, func(a, b invoicing.Invoice) int {
		la, lb := late(a), late(b)
		switch {
		case la != lb && la:
			return -1
		case la != lb:
			return 1
		case a.DueOn != b.DueOn && a.DueOn == "":
			return 1
		case a.DueOn != b.DueOn && b.DueOn == "":
			return -1
		}
		return strings.Compare(a.DueOn, b.DueOn)
	})
	lines := []string{c.t("wa.invoices.title", "count", fmt.Sprint(len(open)), "amount", invoicing.Naira(due))}
	for _, x := range open[:min(len(open), invoicesShown)] {
		state := ""
		switch {
		case late(x):
			state = c.t("wa.invoices.late")
		case x.DueOn != "":
			if d, err := time.Parse(time.DateOnly, x.DueOn); err == nil {
				state = c.t("wa.invoices.due_on", "date", d.Format("2 Jan"))
			}
		}
		amount := invoicing.Naira(x.DueKobo)
		if x.PaidKobo > 0 {
			amount = c.t("wa.invoices.left", "left", invoicing.Naira(x.DueKobo), "total", invoicing.Naira(x.TotalKobo))
		}
		line := "• " + x.Number + " · " + whatsapp.SafeText(strings.Join(strings.Fields(x.Customer.Name), " ")) + " · " + amount
		if state != "" {
			line += " · " + state
		}
		lines = append(lines, line)
	}
	if n := len(open) - invoicesShown; n > 0 {
		lines = append(lines, c.t("wa.invoices.more", "count", fmt.Sprint(n)))
	}
	if !c.cards() {
		lines = append(lines, c.t("wa.invoices.all", "link", s.toolLink("invoices", nil)))
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}
