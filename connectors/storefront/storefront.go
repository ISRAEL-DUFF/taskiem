// Package storefront is the storefront platform connector: the actions
// workflows take on the organisation's storefront orders and bookings
// (accept, decline, complete, a payment link, a message to the customer,
// reading a booking). Unlike provider
// connectors it acts on Taskiem's own records, for the tenant of the run
// calling it (connector.CallerFrom), never one named in its input.
package storefront

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/sender"
	sf "github.com/israel-duff/taskiem/engine/storefront"
)

//go:embed manifest.yaml
var manifest []byte

// Ops is what the actions call: *storefront.Orders.
type Ops interface {
	Decide(ctx context.Context, tenant uuid.UUID, reference, decision, note, actor string) (map[string]any, error)
	PaymentLink(ctx context.Context, tenant uuid.UUID, reference string, amountKobo int64) (map[string]any, error)
	NotifyCustomer(ctx context.Context, tenant uuid.UUID, reference, text, subject, key string) (map[string]any, error)
	// NotifyStep tells the customer of a step of their order, where they
	// hear of it by message (storefront.StepTold).
	NotifyStep(ctx context.Context, tenant uuid.UUID, reference, step, text, subject, key string) (map[string]any, error)
	GetBooking(ctx context.Context, tenant uuid.UUID, reference string) (map[string]any, error)
	// RecentCustomers are those who ordered in the last days, each once.
	RecentCustomers(ctx context.Context, tenant uuid.UUID, days int) ([]map[string]any, bool, error)
	Refund(ctx context.Context, tenant uuid.UUID, reference, actor string) (sf.Order, error)
	MarkReturned(ctx context.Context, tenant uuid.UUID, reference, actor string) (sf.Returned, error)
	IssueTickets(ctx context.Context, tenant uuid.UUID, reference string) ([]sf.Ticket, sf.Order, error)
	OfferPlace(ctx context.Context, tenant uuid.UUID, reference, actor string) (sf.Order, error)
	// RefundWords is what an order that is refund_due gives back ("₦500"),
	// "" when it gives none.
	RefundWords(ctx context.Context, tenant uuid.UUID, reference string) (string, error)
	// CustomerLanguage is the business's language for its customers
	// (its default chat language), English when it has none.
	CustomerLanguage(ctx context.Context, tenant uuid.UUID) lang.Tag
}

// New returns the connector; ops nil makes every action fail plainly.
func New(ops Ops) *connector.Connector {
	m := connector.MustParse(manifest)
	a := &actions{ops: ops}
	return &connector.Connector{Manifest: m, Actions: map[string]connector.Action{
		"decide":           connector.ActionFunc(a.decide),
		"payment_link":     connector.ActionFunc(a.paymentLink),
		"notify_customer":  connector.ActionFunc(a.notify),
		"get_booking":      connector.ActionFunc(a.getBooking),
		"recent_customers": connector.ActionFunc(a.recentCustomers),
		"refund":           connector.ActionFunc(a.refund),
		"mark_returned":    connector.ActionFunc(a.markReturned),
		"issue_tickets":    connector.ActionFunc(a.issueTickets),
		"offer_place":      connector.ActionFunc(a.offerPlace),
	}}
}

type actions struct{ ops Ops }

func (a *actions) caller(ctx context.Context, req connector.Request) (connector.Caller, string, error) {
	c, ok := connector.CallerFrom(ctx)
	if !ok {
		return c, "", fmt.Errorf("storefront actions run only in a workflow run: %w", effects.ErrFatal)
	}
	if a.ops == nil {
		return c, "", fmt.Errorf("storefront orders are not available on this deployment: %w", effects.ErrFatal)
	}
	ref, _ := req.Input["reference"].(string)
	if ref == "" {
		return c, "", fmt.Errorf("a reference is required: %w", effects.ErrFatal)
	}
	return c, ref, nil
}

func (a *actions) decide(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	decision, _ := req.Input["decision"].(string)
	note, _ := req.Input["note"].(string)
	out, err := a.ops.Decide(ctx, c.Tenant, ref, decision, note, "workflow:"+c.Run.String())
	return connector.Response{Output: out}, classify(err)
}

func (a *actions) paymentLink(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	// An amount asks for part of what is left on an order paid before (a
	// deposit's balance, an instalment; fronts F5); none, the order's
	// payment, or then its balance.
	var amount int64
	switch v := req.Input["amount_kobo"].(type) {
	case nil:
	case float64:
		amount = int64(v)
	case int64:
		amount = v
	case int:
		amount = int64(v)
	default:
		return connector.Response{}, fmt.Errorf("amount_kobo is a whole number of kobo: %w", effects.ErrFatal)
	}
	out, err := a.ops.PaymentLink(ctx, c.Tenant, ref, amount)
	return connector.Response{Output: out}, classify(err)
}

func (a *actions) notify(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	text, _ := req.Input["text"].(string)
	subject, _ := req.Input["subject"].(string)
	// A message by name, in the business's language (no-technical-steps
	// N6): customer.<say> in the catalogue, filled from vars.
	if say, _ := req.Input["say"].(string); say != "" {
		id := "customer." + say
		l := a.ops.CustomerLanguage(ctx, c.Tenant)
		if !lang.Default().Has(id) {
			return connector.Response{}, fmt.Errorf("no customer message %q: %w", say, effects.ErrFatal)
		}
		var kv []string
		if of, ok := a.ops.(interface {
			SayOf(ctx context.Context, tenant uuid.UUID, reference, say string) (string, []string, error)
		}); ok {
			as, more, err := of.SayOf(ctx, c.Tenant, ref, say)
			if err != nil {
				return connector.Response{}, classify(err)
			}
			id, kv = "customer."+as, more
		}
		if vars, ok := req.Input["vars"].(map[string]any); ok {
			if fee, _ := vars["late_fee"].(string); say == "hire_late" && fee == "₦0" {
				id = "customer.hire_late_no_fee" // no late fee is set: none is named
			}
			for k, v := range vars {
				// What will be refunded is what they paid, whatever the step
				// says the total was.
				if k == "total" && strings.HasSuffix(say, "_refund") {
					if back, err := a.ops.RefundWords(ctx, c.Tenant, ref); err != nil {
						return connector.Response{}, classify(err)
					} else if back != "" {
						v = back
					}
				}
				kv = append(kv, k, fmt.Sprint(v))
			}
		}
		text = lang.Default().Text(l, id, kv...)
	}
	key := req.IdempotencyKey
	if key == "" {
		key = c.Run.String() + ":" + c.Step
	}
	if say, _ := req.Input["say"].(string); say != "" {
		if step, ok := sf.StepOfSay[say]; ok {
			// A step of the order: shown on its card in the app; elsewhere
			// told only where it matters.
			out, err := a.ops.NotifyStep(ctx, c.Tenant, ref, step, text, subject, key)
			return unsent(ref, say, out, err)
		}
		out, err := a.ops.NotifyCustomer(ctx, c.Tenant, ref, text, subject, key)
		return unsent(ref, say, out, err)
	}
	out, err := a.ops.NotifyCustomer(ctx, c.Tenant, ref, text, subject, key)
	return connector.Response{Output: out}, classify(err)
}

// unsent answers one of Taskiem's own messages: one the customer has had
// too many of lately to be sent is left unsaid, and the order goes on (it
// is confirmed, and goes to a rider, all the same). A payment link is not:
// with no link nothing can be paid, so the step fails and says why.
func unsent(ref, say string, out map[string]any, err error) (connector.Response, error) {
	if errors.Is(err, sender.ErrRecipientLimit) && say != "order_pay" {
		return connector.Response{Output: map[string]any{"reference": ref, "told": false, "why": "they have had many messages lately, so this one was not sent"}}, nil
	}
	return connector.Response{Output: out}, classify(err)
}

func (a *actions) getBooking(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	out, err := a.ops.GetBooking(ctx, c.Tenant, ref)
	return connector.Response{Output: out}, classify(err)
}

// recentCustomers are the customers who ordered in the last days (7 by
// default, up to 31), each once: to send them something, such as the
// business's saved @price-list (saved objects S3).
func (a *actions) recentCustomers(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ok := connector.CallerFrom(ctx)
	if !ok {
		return connector.Response{}, fmt.Errorf("storefront actions run only in a workflow run: %w", effects.ErrFatal)
	}
	if a.ops == nil {
		return connector.Response{}, fmt.Errorf("storefront orders are not available on this deployment: %w", effects.ErrFatal)
	}
	days := 7
	if v, ok := req.Input["days"]; ok && v != nil {
		var f float64
		switch n := v.(type) {
		case float64:
			f = n
		case int64:
			f = float64(n)
		case int:
			f = float64(n)
		case json.Number:
			f, _ = n.Float64()
		default:
			return connector.Response{}, fmt.Errorf("days is a whole number of days, 1 to 31: %w", effects.ErrFatal)
		}
		if f != float64(int(f)) || f < 1 || f > 31 {
			return connector.Response{}, fmt.Errorf("days is a whole number of days, 1 to 31: %w", effects.ErrFatal)
		}
		days = int(f)
	}
	list, truncated, err := a.ops.RecentCustomers(ctx, c.Tenant, days)
	if err != nil {
		return connector.Response{}, classify(err)
	}
	customers := make([]any, len(list))
	for i, x := range list {
		customers[i] = x
	}
	return connector.Response{Output: map[string]any{"customers": customers, "count": len(list), "truncated": truncated}}, nil
}

// markReturned ends a hire: its items are back (fronts F5). A late return
// adds its fee to what is owed; balance_kobo says what is left to ask.
func (a *actions) markReturned(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	r, err := a.ops.MarkReturned(ctx, c.Tenant, ref, "workflow:"+c.Run.String())
	if err != nil {
		return connector.Response{}, classify(err)
	}
	return connector.Response{Output: map[string]any{"reference": ref, "late_days": r.LateDays, "late_fee_kobo": r.LateFeeKobo,
		"late_fee": sf.FormatNaira(r.LateFeeKobo), "balance_kobo": r.Order.BalanceKobo(), "balance": sf.FormatNaira(r.Order.BalanceKobo())}}, nil
}

// issueTickets makes a paid ticket order's codes, one per seat (fronts
// F6); asked again, the same codes.
func (a *actions) issueTickets(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	list, ord, err := a.ops.IssueTickets(ctx, c.Tenant, ref)
	if err != nil {
		return connector.Response{}, classify(err)
	}
	codes := make([]string, len(list))
	for i, t := range list {
		codes[i] = t.Code
	}
	when := ""
	if ord.StartsAt != nil {
		when = sf.When(*ord.StartsAt)
	}
	return connector.Response{Output: map[string]any{"reference": ref, "count": len(codes), "codes": strings.Join(codes, ", "), "event": ord.ServiceName, "when": when}}, nil
}

// offerPlace gives a name on a full class's waiting list its place, when
// one is free (fronts F6); still full, the step fails and may be retried.
func (a *actions) offerPlace(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	o, err := a.ops.OfferPlace(ctx, c.Tenant, ref, "workflow:"+c.Run.String())
	if err != nil {
		return connector.Response{}, classify(err)
	}
	return connector.Response{Output: map[string]any{"reference": ref, "status": o.Status, "total_kobo": o.TotalKobo, "total": sf.FormatNaira(o.TotalKobo)}}, nil
}

func (a *actions) refund(ctx context.Context, req connector.Request) (connector.Response, error) {
	c, ref, err := a.caller(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	o, err := a.ops.Refund(ctx, c.Tenant, ref, "workflow:"+c.Run.String())
	if errors.Is(err, sf.ErrRefundByHand) {
		// Paid by bank transfer: the owner sends it back from their bank
		// and marks it refunded; the order says so (N3).
		return connector.Response{Output: map[string]any{"reference": ref, "status": o.Status, "total": sf.FormatNaira(o.RefundKobo()), "by_hand": true,
			"note": strings.TrimSpace(strings.TrimPrefix(err.Error(), sf.ErrRefundByHand.Error()+":"))}}, nil
	}
	if err != nil {
		return connector.Response{}, classify(err)
	}
	return connector.Response{Output: map[string]any{"reference": ref, "status": o.Status, "total": sf.FormatNaira(o.RefundKobo())}}, nil
}

// classify makes refusals fatal: retrying an order the tenant does not
// have, or a decision its status does not allow, cannot help.
func classify(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sf.ErrNoOrder), errors.Is(err, sf.ErrDecision), errors.Is(err, sf.ErrInvalid),
		errors.Is(err, sender.ErrInvalid), errors.Is(err, sender.ErrRecipientLimit), errors.Is(err, sf.ErrRefund):
		return fmt.Errorf("%w: %w", err, effects.ErrFatal)
	}
	return err
}

// Late is Ops set after the connector is registered: the registry is built
// before the vault and the database the orders need.
type Late struct {
	mu  sync.RWMutex
	ops Ops
}

// Set binds the operations.
func (l *Late) Set(ops Ops) { l.mu.Lock(); l.ops = ops; l.mu.Unlock() }

func (l *Late) get() (Ops, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.ops == nil {
		return nil, fmt.Errorf("storefront orders are not available on this deployment: %w", effects.ErrFatal)
	}
	return l.ops, nil
}

func (l *Late) Decide(ctx context.Context, tenant uuid.UUID, reference, decision, note, actor string) (map[string]any, error) {
	ops, err := l.get()
	if err != nil {
		return nil, err
	}
	return ops.Decide(ctx, tenant, reference, decision, note, actor)
}

func (l *Late) PaymentLink(ctx context.Context, tenant uuid.UUID, reference string, amountKobo int64) (map[string]any, error) {
	ops, err := l.get()
	if err != nil {
		return nil, err
	}
	return ops.PaymentLink(ctx, tenant, reference, amountKobo)
}

func (l *Late) NotifyCustomer(ctx context.Context, tenant uuid.UUID, reference, text, subject, key string) (map[string]any, error) {
	ops, err := l.get()
	if err != nil {
		return nil, err
	}
	return ops.NotifyCustomer(ctx, tenant, reference, text, subject, key)
}

func (l *Late) NotifyStep(ctx context.Context, tenant uuid.UUID, reference, step, text, subject, key string) (map[string]any, error) {
	ops, err := l.get()
	if err != nil {
		return nil, err
	}
	return ops.NotifyStep(ctx, tenant, reference, step, text, subject, key)
}

func (l *Late) CustomerLanguage(ctx context.Context, tenant uuid.UUID) lang.Tag {
	ops, err := l.get()
	if err != nil {
		return lang.EN
	}
	return ops.CustomerLanguage(ctx, tenant)
}

func (l *Late) RefundWords(ctx context.Context, tenant uuid.UUID, reference string) (string, error) {
	ops, err := l.get()
	if err != nil {
		return "", err
	}
	return ops.RefundWords(ctx, tenant, reference)
}

func (l *Late) GetBooking(ctx context.Context, tenant uuid.UUID, reference string) (map[string]any, error) {
	ops, err := l.get()
	if err != nil {
		return nil, err
	}
	return ops.GetBooking(ctx, tenant, reference)
}

func (l *Late) RecentCustomers(ctx context.Context, tenant uuid.UUID, days int) ([]map[string]any, bool, error) {
	ops, err := l.get()
	if err != nil {
		return nil, false, err
	}
	return ops.RecentCustomers(ctx, tenant, days)
}

func (l *Late) MarkReturned(ctx context.Context, tenant uuid.UUID, reference, actor string) (sf.Returned, error) {
	ops, err := l.get()
	if err != nil {
		return sf.Returned{}, err
	}
	return ops.MarkReturned(ctx, tenant, reference, actor)
}

func (l *Late) IssueTickets(ctx context.Context, tenant uuid.UUID, reference string) ([]sf.Ticket, sf.Order, error) {
	ops, err := l.get()
	if err != nil {
		return nil, sf.Order{}, err
	}
	return ops.IssueTickets(ctx, tenant, reference)
}

func (l *Late) OfferPlace(ctx context.Context, tenant uuid.UUID, reference, actor string) (sf.Order, error) {
	ops, err := l.get()
	if err != nil {
		return sf.Order{}, err
	}
	return ops.OfferPlace(ctx, tenant, reference, actor)
}

func (l *Late) Refund(ctx context.Context, tenant uuid.UUID, reference, actor string) (sf.Order, error) {
	ops, err := l.get()
	if err != nil {
		return sf.Order{}, err
	}
	return ops.Refund(ctx, tenant, reference, actor)
}
