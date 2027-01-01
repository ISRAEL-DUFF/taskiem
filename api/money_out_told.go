package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money that leaves a business, told to whoever may see its money and
// whoever asked for the payment (docs/spec/chat-push.md, "What a phone
// shows"): in the bell, which pushes it. Payments that went, close
// together, are one notice that adds them up; one that did not go, or that
// nobody can say of yet, is its own, and reaches phones that take no money
// news. business_payment_ends is written in the transaction that ended
// each payment (a trigger, 02430), so an end is told even when the server
// stops right after.

// outTold is something to tell of money out.
type outTold struct {
	// status is paid, failed, reversed, rejected or unknown; n is how many
	// payments went (paid).
	status string
	n      int
	title  string
	// to is who it went to ("To Dangote Stores"), why what follows.
	to, why, more string
	who, face     string
	// link opens it for those who may (openers; nil: everyone told), with
	// the words of its button; the others get Transactions.
	link, button string
	openers      []uuid.UUID
	// group is its own notice, for one that did not go; alone, one that
	// went is not joined with the day's either.
	group string
	alone bool
	// asker asked for it; personal is an owner's own, told to owners.
	asker     uuid.UUID
	askerName string
	personal  bool
}

// TellMoneyOut tells the businesses with a payment ended since, and
// answers how many ends it settled. One that cannot be told now is logged
// and the others go on.
func (s *Server) TellMoneyOut(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT taskiem_business_payment_ends_due(200)`)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, t := range tenants {
		k, err := s.tellMoneyOutOf(ctx, t)
		if err != nil {
			s.Logger.Warn("payments: telling a business of money out", "tenant", t, "err", err)
			errs = append(errs, err)
		}
		n += k
	}
	return n, errors.Join(errs...)
}

// outEnd is a row of business_payment_ends.
type outEnd struct {
	id            uuid.UUID
	payment, bill *uuid.UUID
	status        string
	amount        int64
	at            time.Time
	x             payment
}

func (s *Server) tellMoneyOutOf(ctx context.Context, tenant uuid.UUID) (int, error) {
	n := 0
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		n = 0
		if err := lockMoneyOutTx(ctx, tx, tenant); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id, payment_id, bill_payment_id, status, amount_kobo, at FROM business_payment_ends WHERE tenant_id = $1 AND told_at IS NULL ORDER BY at, id LIMIT 500`, tenant)
		if err != nil {
			return err
		}
		ends, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (outEnd, error) {
			var e outEnd
			return e, r.Scan(&e.id, &e.payment, &e.bill, &e.status, &e.amount, &e.at)
		})
		if err != nil {
			return err
		}
		var payers, owners []uuid.UUID // who opens a payment, and an owner's own
		if payers, err = holdersTx(ctx, tx, PermMoneyPay); err != nil {
			return err
		}
		if owners, err = ownersOfTx(ctx, tx, tenant); err != nil {
			return err
		}
		tell := func(o *outTold, of ...outEnd) error {
			if len(of) == 0 {
				return nil
			}
			var ids []uuid.UUID
			for _, e := range of {
				ids = append(ids, e.id)
			}
			n += len(ids)
			// Before it is said, so its own amount is in the day's.
			if _, err := tx.Exec(ctx, `UPDATE business_payment_ends SET told_at = now(), said = $3 AND status = 'paid' WHERE tenant_id = $1 AND id = ANY ($2)`, tenant, ids, o != nil && o.status == "paid"); err != nil || o == nil {
				return err
			}
			if o.openers = payers; o.personal {
				o.openers = owners
			}
			return tellOutTx(ctx, tx, tenant, *o, owners)
		}
		batches := map[uuid.UUID][]outEnd{}
		var order []uuid.UUID
		for _, e := range ends {
			if e.bill != nil {
				o, err := billOutTx(ctx, tx, e)
				if err != nil {
					return err
				}
				if err := tell(o, e); err != nil {
					return err
				}
				continue
			}
			if e.x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, *e.payment)); err != nil {
				return err
			}
			// Not known, and known since: its own end is told. One refused
			// as it was confirmed was said there, to who confirmed it.
			if e.status == "unknown" && e.x.Status != "unknown" || e.status == "rejected" && e.x.RunID == nil {
				if err := tell(nil, e); err != nil {
					return err
				}
				continue
			}
			if b := e.x.BatchID; b != nil {
				if batches[*b] == nil {
					order = append(order, *b)
				}
				batches[*b] = append(batches[*b], e)
				continue
			}
			o, err := paymentOutTx(ctx, tx, e)
			if err != nil {
				return err
			}
			if err := tell(o, e); err != nil {
				return err
			}
		}
		for _, id := range order {
			list := batches[id]
			held, err := batchHeldTx(ctx, tx, id, list[0].at)
			if err != nil {
				return err
			}
			if held {
				continue
			}
			told, err := batchOutTx(ctx, tx, id, list)
			if err != nil {
				return err
			}
			for _, t := range told {
				if err := tell(t.o, t.of...); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return n, err
}

// lockMoneyOutTx has a business's money out told one at a time, so two at
// once both count.
func lockMoneyOutTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('money_out_notice:' || $1::text, 0))`, tenant)
	return err
}

// ownersOfTx are the business's owners.
func ownersOfTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1 AND role = 'owner'`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// askerTx is the person of the business who asked for a payment (actor),
// and their name; none for a workflow, or one who left.
func askerTx(ctx context.Context, tx pgx.Tx, actor string) (uuid.UUID, string, error) {
	id, err := uuid.Parse(actor)
	if err != nil {
		return uuid.Nil, "", nil //nolint:nilerr // no person: a workflow or a key
	}
	var name string
	err = tx.QueryRow(ctx, `SELECT u.name FROM users u WHERE u.id = $1 AND EXISTS (SELECT 1 FROM memberships m WHERE m.user_id = u.id)`, id).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", nil
	}
	return id, name, err
}

// whereNot says where the money of a payment that did not go is.
func whereNot(provider, reason string) string {
	switch {
	case strings.Contains(reason, "wallet") || strings.Contains(reason, "Nothing left"):
		return ""
	case strings.HasPrefix(provider, receiveConnector):
		return "The money is still in your wallet."
	}
	return "The money did not leave your account."
}

// sentences joins what is there of the parts, each ending as a sentence.
func sentences(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p = capitalised(strings.TrimSpace(p)); p == "" {
			continue
		}
		if !strings.HasSuffix(p, ".") && !strings.HasSuffix(p, "!") && !strings.HasSuffix(p, "?") {
			p += "."
		}
		out = append(out, p)
	}
	return strings.Join(out, " ")
}

// paymentOutTx says one payment's end.
func paymentOutTx(ctx context.Context, tx pgx.Tx, e outEnd) (*outTold, error) {
	x := e.x
	if e.status == "cancelled" || e.status == "paid" && time.Since(e.at) > 24*time.Hour {
		return nil, nil
	}
	amount := invoicing.Naira(x.AmountKobo)
	who := namedNormally(payeeWords(x))
	o := &outTold{status: e.status, n: 1, to: "To " + who, link: "/payments/" + x.ID.String(), button: "See payment", group: "money_failed:" + x.ID.String(), personal: x.Personal}
	sent, not := " sent", " was not sent"
	if x.Kind == "bill" {
		o.to, sent, not = capitalised(billWhat(x))+" for "+billWho(x), " paid", " was not paid"
	} else {
		o.who = who
	}
	var err error
	if o.asker, o.askerName, err = askerTx(ctx, tx, x.PreparedBy); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(deref(x.Reason))
	switch e.status {
	case "paid":
		o.title, o.button = amount+sent, "See receipt"
	case "unknown":
		o.title, o.why = amount+" is not confirmed yet", "Taskiem is checking with the bank. Don’t send it again."
	case "reversed":
		o.title, o.why = amount+" came back", "The bank sent it back."
		if strings.HasPrefix(x.provider, receiveConnector) {
			o.why = "The bank sent it back. It is in your wallet again."
		}
	case "rejected":
		o.title, o.why = amount+not, "It was not approved."
	default:
		if reason == "" {
			reason = "The bank did not accept it."
		}
		o.title, o.why = amount+not, sentences(reason, whereNot(x.provider, reason))
	}
	return o, nil
}

// billOutTx says the end of a payment of a linked business's bill. One
// not known yet is told by BillPaymentsTick, which chats it too.
func billOutTx(ctx context.Context, tx pgx.Tx, e outEnd) (*outTold, error) {
	if e.status == "unknown" || e.status == "paid" && time.Since(e.at) > 24*time.Hour {
		return nil, nil
	}
	var bill, supplier uuid.UUID
	var name, by, reason, route, connection string
	if err := tx.QueryRow(ctx, `SELECT b.id, b.supplier_tenant, b.supplier_name, p.created_by, COALESCE(p.reason, ''), p.route, p.connection FROM bill_payments p JOIN bills b ON b.id = p.bill_id WHERE p.id = $1`, *e.bill).
		Scan(&bill, &supplier, &name, &by, &reason, &route, &connection); err != nil {
		return nil, err
	}
	amount := invoicing.Naira(e.amount)
	o := &outTold{status: e.status, n: 1, title: amount + " was not sent", to: "To " + name, link: "/bills/" + bill.String(), button: "See bill", group: billPaymentGroup(*e.bill)}
	var err error
	if o.asker, o.askerName, err = askerTx(ctx, tx, by); err != nil {
		return nil, err
	}
	switch e.status {
	case "paid":
		o.title, o.who, o.face = amount+" sent", name, businessFace(supplier)
	case "rejected":
		o.why = "It was not approved."
	default:
		if reason == "" {
			reason = "The bank did not accept it."
		}
		provider := connection
		if route == "wallet" {
			provider = receiveConnector
		}
		o.why = sentences(reason, whereNot(provider, reason))
	}
	return o, nil
}

// billPaymentGroup keeps what is said of one bill's payment one item.
func billPaymentGroup(id uuid.UUID) string { return "bill-payment:" + id.String() }

// batchHeldTx is whether a list paid together still has payments on their
// way, so it is told once: never for more than a day, nor long for some
// that wait for an owner's OK.
func batchHeldTx(ctx context.Context, tx pgx.Tx, batch uuid.UUID, since time.Time) (bool, error) {
	var going, asked bool
	if err := tx.QueryRow(ctx, `SELECT COALESCE(bool_or(p.status IN ('prepared', 'sending')), false), COALESCE(bool_or(p.status = 'waiting_ok'), false)
		FROM payments p WHERE p.batch_id = $1`, batch).Scan(&going, &asked); err != nil {
		return false, err
	}
	age := time.Since(since)
	return going && age < 24*time.Hour || asked && age < 10*time.Minute, nil
}

// batchTold is what is said of some of a list's ends.
type batchTold struct {
	o  *outTold
	of []outEnd
}

// batchOutTx says how a list's payments ended: those that went, joined
// with the day's; or how many did not.
func batchOutTx(ctx context.Context, tx pgx.Tx, batch uuid.UUID, list []outEnd) ([]batchTold, error) {
	by := map[string][]outEnd{}
	sum := map[string]int64{}
	personal := false
	var went, off []outEnd
	for _, e := range list {
		k := e.status
		switch k {
		case "failed", "reversed":
			k = "not"
		case "cancelled":
			off = append(off, e)
			continue
		}
		by[k] = append(by[k], e)
		sum[k] += e.amount
		personal = personal || e.x.Personal
		went = append(went, e)
	}
	out := []batchTold{{of: off}}
	if len(off) == 0 {
		out = nil
	}
	if len(went) == 0 {
		return out, nil
	}
	if len(went) == 1 {
		o, err := paymentOutTx(ctx, tx, went[0])
		return append(out, batchTold{o, went}), err
	}
	// The kinds that differ are said each on its own where only one is of
	// it; a list with one that did not go is one notice.
	base := func(status string, n int) (*outTold, error) {
		o := &outTold{status: status, n: n, link: "/payments/batches/" + batch.String(), button: "See them", group: "money_failed:" + batch.String() + ":" + status, personal: personal}
		var err error
		o.asker, o.askerName, err = askerTx(ctx, tx, list[0].x.PreparedBy)
		return o, err
	}
	of := fmt.Sprintf(" of %d payments ", len(went))
	were := func(n int) string {
		if n == 1 {
			return "was"
		}
		return "were"
	}
	not, unknown, refused, paid := by["not"], by["unknown"], by["rejected"], by["paid"]
	if n := len(not); n > 0 {
		o, err := base("failed", n)
		if err != nil {
			return nil, err
		}
		o.title = fmt.Sprintf("%d%s%s not sent", n, of, were(n))
		if n == len(went) {
			o.title = fmt.Sprintf("None of %d payments were sent", n)
		}
		o.why = invoicing.Naira(sum["not"]) + ". " + whereNot(not[0].x.provider, "")
		if k := len(unknown); k > 0 {
			o.more = fmt.Sprintf("%d more %s not confirmed yet: don’t send again.", k, map[bool]string{true: "is", false: "are"}[k == 1])
		}
		if k := len(refused); k > 0 {
			o.more = strings.TrimSpace(fmt.Sprintf("%s %d more %s not approved.", o.more, k, were(k)))
		}
		// All of it is said here: the ones that went, as "of 14".
		return append(out, batchTold{o, went}), nil
	}
	if len(unknown) > 0 {
		o, err := base("unknown", len(unknown))
		if err != nil {
			return nil, err
		}
		o.title = fmt.Sprintf("%d%s%s not confirmed yet", len(unknown), of, map[bool]string{true: "is", false: "are"}[len(unknown) == 1])
		o.why = invoicing.Naira(sum["unknown"]) + ". Taskiem is checking with the bank. Don’t send again."
		out = append(out, batchTold{o, unknown})
	}
	if len(refused) > 0 {
		o, err := base("rejected", len(refused))
		if err != nil {
			return nil, err
		}
		o.title = fmt.Sprintf("%d%s%s not sent", len(refused), of, were(len(refused)))
		o.why = invoicing.Naira(sum["rejected"]) + ". Not approved."
		out = append(out, batchTold{o, refused})
	}
	switch len(paid) {
	case 0:
	case 1:
		o, err := paymentOutTx(ctx, tx, paid[0])
		if err != nil {
			return nil, err
		}
		out = append(out, batchTold{o, paid})
	default:
		o, err := base("paid", len(paid))
		if err != nil {
			return nil, err
		}
		o.title, o.to = fmt.Sprintf("%d payments sent", len(paid)), invoicing.Naira(sum["paid"])+" in all"
		out = append(out, batchTold{o, paid})
	}
	return out, nil
}

// tellOutTx puts o in the bell of whoever may see the business's money
// (an owner's own: the owners) and of who asked for it; one not approved,
// of who asked alone.
func tellOutTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, o outTold, owners []uuid.UUID) error {
	var users []uuid.UUID
	switch {
	case o.status == "rejected":
	case o.personal:
		users = slices.Clone(owners)
	default:
		var err error
		if users, err = holdersTx(ctx, tx, PermInvoiceRead); err != nil {
			return err
		}
	}
	if o.asker != uuid.Nil && !slices.Contains(users, o.asker) {
		users = append(users, o.asker)
	}
	for _, u := range users {
		if err := tellOutToTx(ctx, tx, tenant, u, o, slices.Contains(owners, u)); err != nil {
			return err
		}
	}
	return nil
}

func tellOutToTx(ctx context.Context, tx pgx.Tx, tenant, u uuid.UUID, o outTold, owner bool) error {
	const all = "/money/transactions"
	link, buttons := all, []push.Button(nil)
	if o.link != "" && (o.openers == nil || slices.Contains(o.openers, u) || strings.HasPrefix(o.link, "/bills/")) {
		link, buttons = o.link, []push.Button{{Label: o.button, Link: o.link}}
	}
	n := notices.Notice{Kind: notices.Setup, Level: notices.Problem, Title: o.title, Many: o.title, Link: link, Group: o.group,
		Look: &push.Look{Sign: push.SignNotSent, Buttons: buttons, Always: true, More: o.more}}
	if o.status != "paid" {
		if o.status == "unknown" {
			n.Level = notices.Warning
		}
		n.Body = sentences(o.to, o.why)
		n.Look.Body = n.Body
		n.Body = strings.TrimSpace(n.Body + " " + o.more)
		return notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n)
	}
	asked := ""
	if o.askerName != "" && o.asker != u {
		asked = "asked by " + o.askerName
	}
	n.Level, n.Body = notices.Success, dotted(o.to, asked)
	n.Look = &push.Look{Sign: push.SignOut, Who: o.who, Face: o.face, Buttons: buttons}
	// Told as not known yet, and not read since: that item says it went.
	var open bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND group_key = $3 AND read_at IS NULL)`, tenant, u, o.group).Scan(&open); err != nil {
		return err
	}
	if open {
		return notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n)
	}
	if o.alone {
		n.Group = "money_out:" + strings.TrimPrefix(o.group, "money_failed:")
		return notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n)
	}
	n.Group = "money_out:" + time.Now().In(storefront.Lagos).Format(time.DateOnly)
	// Those told since this person last read of money out today.
	var since *time.Time
	if err := tx.QueryRow(ctx, `SELECT created_at FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND group_key = $3 AND read_at IS NULL`, tenant, u, n.Group).Scan(&since); ignoreNoRows(err) != nil {
		return err
	}
	if since != nil {
		var count int
		var total int64
		if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(amount_kobo), 0)::bigint, min(told_at) FROM business_payment_ends WHERE tenant_id = $1 AND said AND told_at >= $2 AND (NOT personal OR $3)`,
			tenant, *since, owner).Scan(&count, &total, &since); err != nil {
			return err
		}
		if count > 1 && since != nil {
			n.Title, n.Body, n.Link = fmt.Sprintf("%d payments sent", count), invoicing.Naira(total)+" in all since "+since.In(storefront.Lagos).Format("15:04"), all
			n.Many, n.Look = n.Title, &push.Look{Sign: push.SignOut}
		}
	}
	return notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, n)
}

// --- withdrawals to the business's own bank, and runs that pay ---

// MoneyRunEnded tells how a run that moved a business's money ended, in
// place of the bell's words on the run itself (alerts.Alerter Ended): a
// withdrawal to its own bank, told here; a payment or a bill, told by
// TellMoneyOut. False for any other run, and for one whose payment has not
// ended with it.
func MoneyRunEnded(ctx context.Context, tx pgx.Tx, tenant, run uuid.UUID, status string) (bool, error) {
	if status != "completed" && status != "failed" {
		return false, nil
	}
	var pays, withdraws, declined bool
	var by, amount, bank, number string
	err := tx.QueryRow(ctx, `SELECT
		EXISTS (SELECT 1 FROM payments p JOIN business_payment_ends e ON e.payment_id = p.id WHERE p.tenant_id = $1 AND p.run_id = $2)
		  OR EXISTS (SELECT 1 FROM bill_payments p WHERE p.tenant_id = $1 AND p.run_id = $2),
		COALESCE(r.workflow_id = m.withdraw_workflow_id, false) AND NOT EXISTS (SELECT 1 FROM money_spaces x WHERE x.tenant_id = $1),
		EXISTS (SELECT 1 FROM run_events e WHERE e.run_id = r.id AND e.step_id = 'approve_withdrawal' AND e.type = 'StepCompleted' AND e.payload->'output'->>'decision' IS DISTINCT FROM 'approved'),
		COALESCE(taskiem_actor_human(r.started_by), ''), COALESCE((SELECT e.payload->'trigger'->'body'->>'amount_naira' FROM run_events e WHERE e.run_id = r.id AND e.type = 'RunStarted' ORDER BY e.seq LIMIT 1), ''),
		COALESCE(m.payout_bank_name, ''), COALESCE(m.payout_account_number, '')
		FROM runs r LEFT JOIN receive_money m ON m.tenant_id = r.tenant_id WHERE r.tenant_id = $1 AND r.id = $2`, tenant, run).
		Scan(&pays, &withdraws, &declined, &by, &amount, &bank, &number)
	if err != nil {
		return false, ignoreNoRows(err)
	}
	if pays || !withdraws {
		return pays, nil
	}
	var naira float64
	_ = json.Unmarshal([]byte(amount), &naira) // 0 when it is no amount: the run's own words are told
	if naira <= 0 {
		return false, nil
	}
	sp := &youSpend{Amount: int64(math.Round(naira * 100)), Run: &run, To: youBankAccount{Bank: bank, AccountNumber: number}}
	outcome, words, err := withdrawOutcomeTx(ctx, tx, run, status, sp)
	if err != nil {
		return false, err
	}
	p := withdrawPush(sp, outcome, words)
	o := outTold{status: outcome, n: 1, title: p.Title, to: "To " + withdrawToWords(sp), group: "money_failed:" + run.String(), alone: true}
	switch {
	case declined:
		o.status, o.why = "rejected", "It was not approved."
	case outcome == "unknown":
		o.why = "Taskiem is checking with the bank. Don’t send it again."
	case outcome != "paid":
		o.why = strings.TrimPrefix(p.Body, o.to+". ")
	}
	if o.asker, o.askerName, err = askerTx(ctx, tx, by); err != nil {
		return false, err
	}
	owners, err := ownersOfTx(ctx, tx, tenant)
	if err != nil {
		return false, err
	}
	return true, tellOutTx(ctx, tx, tenant, o, owners)
}
