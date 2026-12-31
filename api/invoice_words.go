package api

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Doing things to invoices in words (VC3, docs/spec/build-plan-voice-more.md),
// typed or said: "send Bisi's invoice" and "remind Bisi about the invoice"
// send what she owes (as "send Bisi her balance"); "Bisi paid the invoice
// by transfer" is a payment of what she owes; "void the last invoice for
// Bisi" and "void INV-0001" void it once Yes is said; "who hasn't paid?"
// and "how much does Bisi owe?" are answered.

var (
	// sendInvoiceRe: "send Bisi's invoice", "send Bisi her invoice", "send
	// the invoice to Bisi", "remind Bisi about the invoice", "remind Bisi
	// to pay".
	sendInvoiceRe = regexp.MustCompile(`(?i)^(?:(?:re)?send\s+(?:(.{1,60}?)(?:'s|’s)\s+invoice|(.{1,60}?)\s+(?:her|his|their)\s+invoice|(?:the\s+)?invoice\s+to\s+(.{1,60}))|remind\s+(.{1,60}?)\s+(?:(?:about|of)\s+(?:the|her|his|their)\s+(?:invoice|balance|debt)|to\s+pay))$`)
	// paidInvoiceRe: "Bisi paid the invoice [by transfer]".
	paidInvoiceRe = regexp.MustCompile(`(?i)^(.{1,60}?)\s+(?:paid|has paid|don pay)\s+(?:the|her|his|their|for\s+the)\s+(?:invoice|balance|debt)(?:\s+(?:by|in|with|via)?\s*(cash|transfer|bank))?$`)
	// voidInvoiceRe: "void the last invoice for Bisi", "cancel INV-0001",
	// "void AK-0101" and "void invoice 0101" (the business's own prefix; only
	// INV- after "cancel", which is said of orders and bookings too).
	voidInvoiceRe = regexp.MustCompile(`(?i)^(?:(?:void|cancel)\s+(?:(INV-\d{1,8})|(?:the\s+)?(?:last\s+|latest\s+)?invoice\s+(?:for|of|to)\s+(.{1,60}))|void\s+(?:invoice\s+)?([A-Z0-9/_-]{0,12}\d{4,8})|cancel\s+invoice\s+([A-Z0-9/_-]{0,12}\d{4,8}))$`)
	// owingRe: "how much is Bisi owing", "how much does Bisi owe (me)",
	// "what does Bisi owe".
	owingRe = regexp.MustCompile(`(?i)^(?:how\s+much\s+(?:is|does)|what\s+does)\s+(.{1,60}?)\s+(?:owing|owe)(?:\s+me|\s+us)?$`)
	// notPaidRe: "who hasn't paid", "who has not paid", "who is owing".
	notPaidRe = regexp.MustCompile(`(?i)^who\s+(?:hasn'?t|has\s+not|haven'?t|have\s+not|never|no)\s+pa(?:id|y)(?:\s+(?:me|us|yet))?$|^who\s+(?:is|are)\s+(?:still\s+)?owing(?:\s+me|\s+us)?$`)
)

// waInvoiceWordsCommand answers those words; false for any other.
func (s *Server) waInvoiceWordsCommand(ctx context.Context, c *chat, text string) (bool, error) {
	if s.Invoices == nil {
		return false, nil
	}
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!."))
	switch {
	case notPaidRe.MatchString(t):
		return true, s.waWhoOwes(ctx, c)
	case owingRe.MatchString(t):
		return true, s.waStatement(ctx, c, owingRe.FindStringSubmatch(t)[1])
	case sendInvoiceRe.MatchString(t):
		m := sendInvoiceRe.FindStringSubmatch(t)
		return true, s.waSendBalance(ctx, c, m[1]+m[2]+m[3]+m[4])
	case voidInvoiceRe.MatchString(t):
		m := voidInvoiceRe.FindStringSubmatch(t)
		return true, s.waVoidAsk(ctx, c, m[1]+m[3]+m[4], m[2])
	}
	if m := paidInvoiceRe.FindStringSubmatch(t); m != nil && !notACustomer[strings.ToLower(m[1])] {
		return true, s.waPaidInvoice(ctx, c, debtWho(m[1]), strings.ToLower(m[2]))
	}
	return false, nil
}

// waPaidInvoice records that a customer paid all they owe: the payment
// of what their open invoices come to, as "Bisi paid <that>" would.
func (s *Server) waPaidInvoice(ctx context.Context, c *chat, name, how string) error {
	if how == "bank" {
		how = "transfer"
	}
	found, best, err := s.waFindDebtor(ctx, c, name)
	if err != nil {
		return err
	}
	if !takeOne(found, best, true) {
		// None, or several: what each owes, the payment then said with
		// its amount.
		return s.waStatement(ctx, c, name)
	}
	var due int64
	var open int
	if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		due, open, err = owedBy(ctx, tx, c.tenant.ID, found[0].CustomerID)
		return err
	}); err != nil {
		return err
	}
	if due <= 0 {
		return c.say(ctx, s, c.t("wa.debt.no_one", "name", whatsapp.SafeText(name)))
	}
	if open > 1 {
		// "the invoice" of several: which is not known, so nothing is
		// recorded; what each owes is said, and how to say the amount.
		c.note = c.t("wa.debt.paid_how_much", "name", whatsapp.SafeText(found[0].Name))
		return s.waStatement(ctx, c, found[0].Name)
	}
	return s.waCustomerPaid(ctx, c, found[0].Name, due, how)
}

// chatVoid is an invoice to void, waiting for Yes.
type chatVoid struct {
	Invoice uuid.UUID `json:"invoice"`
	Number  string    `json:"number"`
}

// waVoidAsk finds the invoice to void, by its number or the customer's
// last open one, and asks Yes; two open for the customer, asks which.
func (s *Server) waVoidAsk(ctx context.Context, c *chat, number, name string) error {
	if !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.invoice.denied", "org", c.tenant.Name))
	}
	var x invoicing.Invoice
	if number == "" {
		found, best, err := s.waFindDebtor(ctx, c, name)
		if err != nil {
			return err
		}
		// Read back by name before Yes: "Femi" may be the one "Femi Ade".
		if !takeOne(found, best, false) {
			if len(found) > 0 {
				c.note = c.t("wa.invoice.void_who")
			}
			return s.waStatement(ctx, c, name)
		}
		var open []string
		if err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT number FROM customer_invoices WHERE tenant_id = $1 AND customer_id = $2
				AND status IN ('draft', 'recorded', 'sent', 'part_paid', 'overdue') ORDER BY created_at DESC LIMIT 5`, c.tenant.ID, found[0].CustomerID)
			if err != nil {
				return err
			}
			open, err = pgx.CollectRows(rows, pgx.RowTo[string])
			return err
		}); err != nil {
			return err
		}
		switch len(open) {
		case 0:
			return c.say(ctx, s, c.t("wa.invoice.void_none", "name", whatsapp.SafeText(found[0].Name)))
		case 1:
			number = open[0]
		default:
			return c.say(ctx, s, c.t("wa.invoice.void_which", "name", whatsapp.SafeText(found[0].Name), "list", strings.Join(open, ", "), "number", open[0]))
		}
	}
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		// As typed first (a prefix may have small letters), then in capitals.
		if x, err = s.Invoices.Get(ctx, tx, c.tenant.ID, number); errors.Is(err, invoicing.ErrNotFound) {
			x, err = s.Invoices.Get(ctx, tx, c.tenant.ID, strings.ToUpper(number))
		}
		return err
	})
	if errors.Is(err, invoicing.ErrNotFound) {
		return c.say(ctx, s, c.t("wa.invoice.void_unknown", "number", whatsapp.SafeText(strings.ToUpper(number))))
	}
	if err != nil {
		return err
	}
	// Said as it is before Yes is asked: one already void, or with money
	// paid on it, is not voided here.
	switch x.Status {
	case "void":
		return c.say(ctx, s, c.t("wa.invoice.void_already", "number", x.Number))
	case "paid", "part_paid":
		return c.say(ctx, s, c.t("wa.invoice.void_cannot", "number", x.Number))
	}
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Void: &chatVoid{Invoice: x.ID, Number: x.Number}, Nonce: uuid.NewString()}, waPendingTTL); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.invoice.void_confirm", "number", x.Number, "name", whatsapp.SafeText(x.Customer.Name), "amount", invoicing.Naira(x.TotalKobo)), confirmButtons(c)...)
}

// waVoidReply takes Yes or No on an invoice to void.
func (s *Server) waVoidReply(ctx context.Context, c *chat, cmd string) error {
	v := c.data.Void
	switch cmd {
	case "yes", "y", "confirm":
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.invoice.void_kept", "number", v.Number))
	default:
		return c.say(ctx, s, c.t("wa.invoice.confirm_reminder"), confirmButtons(c)...)
	}
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	var x invoicing.Invoice
	var tell bool
	err := s.waBookIn(ctx, c, func(tx pgx.Tx) error {
		var err error
		x, tell, err = s.Invoices.VoidSent(ctx, tx, c.tenant.ID, v.Invoice.String(), "Voided from the chat", "user:"+c.p.UserID.String())
		return err
	})
	if errors.Is(err, invoicing.ErrState) {
		return c.say(ctx, s, c.t("wa.invoice.void_cannot", "number", v.Number))
	}
	if err != nil {
		return err
	}
	if tell {
		s.InvoiceVoided(ctx, c.tenant.ID, x)
	}
	return c.say(ctx, s, c.t("wa.invoice.voided", "number", x.Number))
}
