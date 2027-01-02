package api

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money, as a phone's notification says it (docs/spec/chat-push.md, "What
// a phone shows"): the amount and what happened first, then who, then where
// the money is when it did not go.

// namedNormally is a name a bank writes in capitals ("CHIDI OKAFOR") as
// people write it; any other is kept.
func namedNormally(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || name != strings.ToUpper(name) {
		return name
	}
	out, start := []rune(strings.ToLower(name)), true
	for i, r := range out {
		if start {
			out[i] = unicode.ToUpper(r)
		}
		start = !unicode.IsLetter(r) && r != '\'' && r != '’' || r == '\'' || r == '’'
	}
	return string(out)
}

// moneyInWords is a deposit's push: "₦20,000 received", "From Chidi Okeke",
// and what the wallet holds for whoever turned that on (balance nil: not
// said).
func moneyInWords(m moneyInPush, balance *int64) chatlinks.PersonPush {
	p := chatlinks.PersonPush{Title: invoicing.Naira(m.amount) + " received", Body: "Into your wallet", Look: push.Look{Sign: push.SignIn}}
	if m.payer != "" {
		p.Body = "From " + namedNormally(m.payer)
	}
	if balance != nil {
		p.Look.More = "Balance " + invoicing.Naira(*balance)
	}
	return p
}

// withdrawPush is how a withdrawal ended, as a push says it, from the
// words the person reads in their wallet.
func withdrawPush(sp *youSpend, outcome, words string) chatlinks.PersonPush {
	amount, to := invoicing.Naira(sp.Amount), "To "+withdrawToWords(sp)
	switch outcome {
	case "paid":
		return chatlinks.PersonPush{Title: amount + " sent", Body: to, Look: push.Look{Sign: push.SignOut}}
	case "unknown":
		return chatlinks.PersonPush{Title: amount + " is not confirmed yet", Body: to + ". Taskiem is checking with the bank.", Look: push.Look{Sign: push.SignNotSent}}
	}
	why := words
	for _, said := range []string{amount + " did not reach " + withdrawToWords(sp) + ": ", amount + " could not be sent to " + withdrawToWords(sp) + ". ",
		amount + " was not sent: ", amount + " was not sent. ", amount + " was stopped before it was sent. "} {
		if rest, ok := strings.CutPrefix(words, said); ok {
			why = rest
			break
		}
	}
	return chatlinks.PersonPush{Title: amount + " was not sent", Body: to + ". " + capitalised(why), Look: push.Look{Sign: push.SignNotSent}}
}

func capitalised(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// youPayPush is how a payment on You ended, as a push says it. A payment
// that did not go is always told; one that did, unless they turned money
// off.
func youPayPush(x payment) chatlinks.PersonPush {
	amount, link := invoicing.Naira(x.AmountKobo), "/you/payments/"+x.ID.String()
	to, done, not := "To "+namedNormally(payeeWords(x)), " sent", " was not sent"
	if x.Kind == "bill" {
		to, done, not = capitalised(billWhat(x))+" for "+billWho(x), " paid", " was not paid"
	}
	p := chatlinks.PersonPush{Title: amount + not, Look: push.Look{Sign: push.SignNotSent, Buttons: []push.Button{{Label: "Try again", Link: link}}}}
	reason := strings.TrimSpace(deref(x.Reason))
	where := "The money is still in your wallet."
	switch x.Status {
	case "paid":
		p.Title, p.Body, p.Kind = amount+done, to, chatlinks.KindMoney
		p.Look = push.Look{Sign: push.SignOut, Buttons: []push.Button{{Label: "See receipt", Link: link}}}
		return p
	case "unknown":
		p.Title, p.Body = amount+" is not confirmed yet", to+". Taskiem is checking with the bank."
		p.Look.Buttons = []push.Button{{Label: "See payment", Link: link}}
		return p
	case "reversed":
		p.Title, reason, where = amount+" came back", "", "It is in your wallet again."
	case "rejected":
		reason = ""
	}
	if reason != "" {
		if !strings.HasSuffix(reason, ".") {
			reason += "."
		}
		reason = " " + capitalised(reason)
	}
	p.Body = to + "." + reason
	if !strings.Contains(reason, "wallet") {
		p.Body += " " + where
	}
	return p
}

// --- a business's wallet ---

// tellDeposit tells whoever may see a business's money that some came into
// its Taskiem wallet, once a deposit: in the bell, which pushes it. More
// the same day, before it is read, are one notice that adds them up. A
// payment for an order between businesses is told as the order's
// (link_pay_now.go), not here too.
func (s *Server) tellDeposit(ctx context.Context, tenant, entry uuid.UUID) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var amount int64
		err := tx.QueryRow(ctx, `SELECT e.amount_kobo FROM money_entries e JOIN tenants t ON t.id = e.tenant_id AND t.kind NOT IN ('personal', 'group')
			WHERE e.tenant_id = $1 AND e.id = $2 AND e.direction = 'in' AND e.status = 'settled' AND e.kind IN ('payment', 'account_credit') AND e.currency = 'NGN'
			  AND e.amount_kobo > 0 AND split_part(e.channel, '/', 1) = $3 AND e.recorded_at > now() - interval '1 day'
			  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments p JOIN link_orders o ON o.tenant_id = p.tenant_id AND o.invoice_id = p.invoice_id AND o.pay = 'now'
			    WHERE p.tenant_id = e.tenant_id AND p.entry_id = e.id AND p.undoes IS NULL)`, tenant, entry, receiveConnector).Scan(&amount)
		if err != nil {
			return ignoreNoRows(err)
		}
		// One at a time for a business, so two at once both count.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('money_in_notice:' || $1::text, 0))`, tenant); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO money_in_notices (tenant_id, entry_id, amount_kobo) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, entry, amount)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		users, err := holdersTx(ctx, tx, PermInvoiceRead)
		if err != nil {
			return err
		}
		number, err := matchedNumber(ctx, tx, tenant, entry)
		if err != nil {
			return err
		}
		link, buttons := "/money/transactions", []push.Button(nil)
		body := "Into your Taskiem wallet"
		if ref, ok := strings.CutPrefix(number, "order "); ok {
			body, link = "For order "+ref, "/storefront/orders/"+ref
			buttons = []push.Button{{Label: "See order", Link: link}}
		} else if number != "" {
			body, link = "For invoice "+number, "/invoices/"+number
			buttons = []push.Button{{Label: "See invoice", Link: link}}
		}
		group := "money_in:" + time.Now().In(storefront.Lagos).Format(time.DateOnly)
		for _, u := range users {
			n := notices.Notice{Kind: notices.Setup, Level: notices.Success, Title: invoicing.Naira(amount) + " received", Many: "{n} payments received", Body: body, Link: link, Group: group,
				Look: &push.Look{Sign: push.SignIn, Buttons: buttons, Payer: entry.String()}}
			// Those told since this person last read of money today.
			var since *time.Time
			if err := tx.QueryRow(ctx, `SELECT created_at FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND group_key = $3 AND read_at IS NULL`, tenant, u, group).
				Scan(&since); ignoreNoRows(err) != nil {
				return err
			}
			if since != nil {
				var total int64
				if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo), 0)::bigint, min(told_at) FROM money_in_notices WHERE tenant_id = $1 AND told_at >= $2`, tenant, *since).
					Scan(&total, &since); err != nil {
					return err
				}
				n.Body, n.Link = invoicing.Naira(total)+" in all since "+since.In(storefront.Lagos).Format("15:04"), "/money/transactions"
				n.Look = &push.Look{Sign: push.SignIn}
			}
			if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// ignoreNoRows is err, a row that is not there being none.
func ignoreNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// depositPayers opens who paid each deposit a batch's pushes tell of, as
// they are sent: kept sealed until then.
func (s *Server) depositPayers(ctx context.Context, tenant uuid.UUID, queued []push.Queued) map[string]string {
	out := map[string]string{}
	for _, q := range queued {
		id, err := uuid.Parse(q.Look.Payer)
		if _, done := out[q.Look.Payer]; err != nil || done || s.Store.PII == nil {
			continue
		}
		out[q.Look.Payer] = ""
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			var sealed map[string]any
			if err := tx.QueryRow(ctx, `SELECT payer FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&sealed); err != nil || sealed == nil {
				return ignoreNoRows(err)
			}
			v, err := s.Store.PII.OpenTx(ctx, tx, tenant, sealed)
			if err != nil {
				return err
			}
			if o, ok := v.(map[string]any); ok {
				name, _ := o["name"].(string)
				out[q.Look.Payer] = namedNormally(name)
			}
			return nil
		}); err != nil && !errors.Is(err, pii.ErrErased) {
			s.Logger.Warn("push: who paid not read", "tenant", tenant, "err", err)
		}
	}
	return out
}

// fromPayer is a deposit's line with who paid it: "From Rivers Foods, for
// order T0081".
func fromPayer(payer, body string) string {
	if payer == "" {
		return body
	}
	if rest, ok := strings.CutPrefix(body, "For "); ok {
		return "From " + payer + ", for " + rest
	}
	return "From " + payer
}
