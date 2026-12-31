package api

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// invoicesWords ask for the invoices not paid.
var invoicesWords = map[string]bool{"/invoices": true, "invoices": true, "my invoices": true, "our invoices": true, "unpaid invoices": true,
	"invoices not paid": true, "due invoices": true, "late invoices": true, "open invoices": true}

// invoicesNotPaid are the states of an invoice not paid yet.
var invoicesNotPaid = []string{"recorded", "sent", "part_paid", "overdue"}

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
	// How many are not paid and what they come to, however many and
	// however old; then the few shown: the late first, the longest late
	// first, then the soonest due.
	today := time.Now().In(lagosTZ).Format(time.DateOnly)
	late := func(x invoicing.Invoice) bool {
		return x.Status == "overdue" || invoicing.DuePast(x.DueOn, x.DueTime, time.Now())
	}
	var open []invoicing.Invoice
	var count int
	var due int64
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(total_kobo - paid_kobo), 0) FROM customer_invoices
			WHERE tenant_id = $1 AND kind = 'invoice' AND status = ANY($2)`, c.tenant.ID, invoicesNotPaid).Scan(&count, &due); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM customer_invoices WHERE tenant_id = $1 AND kind = 'invoice' AND status = ANY($2)
			ORDER BY COALESCE(status = 'overdue' OR due_on < $3::date, false) DESC, due_on ASC NULLS LAST, due_time ASC NULLS LAST, created_at ASC LIMIT $4`,
			c.tenant.ID, invoicesNotPaid, today, invoicesShown)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range ids {
			x, err := s.Invoices.Get(ctx, tx, c.tenant.ID, id.String())
			if err != nil {
				return err
			}
			open = append(open, x)
		}
		return nil
	}); err != nil {
		return err
	}
	if count == 0 {
		return c.say(ctx, s, c.t("wa.invoices.none"))
	}
	lines := []string{c.t("wa.invoices.title", "count", fmt.Sprint(count), "amount", invoicing.Naira(due))}
	for _, x := range open {
		state := ""
		switch {
		case late(x):
			state = c.t("wa.invoices.late")
		case x.DueOn != "":
			state = c.t("wa.invoices.due_on", "date", invoicing.DueWords(x.DueOn, x.DueTime, "2 Jan"))
		}
		amount := invoicing.Naira(x.DueKobo)
		if x.PaidKobo > 0 {
			amount = c.t("wa.invoices.left", "left", invoicing.Naira(x.DueKobo), "total", invoicing.Naira(x.TotalKobo))
		}
		// Names hidden from whoever the Invoices page hides them from.
		name := strings.Join(strings.Fields(x.Customer.Name), " ")
		if !c.p.Can(PermPIIReveal) {
			name = maskName(name)
		}
		line := "• " + x.Number + " · " + whatsapp.SafeText(name) + " · " + amount
		if state != "" {
			line += " · " + state
		}
		lines = append(lines, line)
	}
	if n := count - len(open); n > 0 {
		lines = append(lines, c.t("wa.invoices.more", "count", fmt.Sprint(n)))
	}
	if !c.cards() {
		lines = append(lines, c.t("wa.invoices.all", "link", s.toolLink("invoices", nil)))
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}
