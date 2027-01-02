package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/pii"
)

// Money in, told (docs/spec/personal-money.md §2, phase 1): a person has
// no digest or Today card, so money that lands in their wallet is pushed
// to their devices on You: "₦20,000 received", "From Chidi Okeke". Once per
// deposit (money_in_told), whichever way the money log heard it (the
// webhook, or the look-back when one was lost), and only deposits the
// money log recorded as settled in the last three days: its entries are
// written once per status, so a deposit that settles late is recorded,
// and told, when it settles. The person may turn these off under
// /v1/me/notifications (money). A deposit is marked told when its push is
// queued; a person with no device for pushes is told nothing more (no
// SMS): Transactions shows it.
//
// Withdrawals, told: how each withdrawal on You ended, pushed once
// (TellWithdrawals), from its run however it ended: "₦5,000 sent to
// GTBank ••6789", or why nothing left the wallet. Always pushed: a
// withdrawal is the person's own act, and its failure theirs to know.

// moneyInEvery is how often the money spaces are looked at.
const moneyInEvery = 15 * time.Second

// runMoneyInPushes tells people of money in, until ctx ends.
func (s *Server) runMoneyInPushes(ctx context.Context) {
	tick := time.NewTicker(moneyInEvery)
	defer tick.Stop()
	s.jobBegan(ctx, jobwatch.Wallets)
	for {
		var errs []error
		// The lines of transfers between wallets first: their pushes follow.
		if _, err := s.WriteWalletTransfersIn(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("payments: writing the wallets paid their lines", "err", err)
			errs = append(errs, err)
		}
		// A payment of an order, an invoice or a share card claimed and left
		// with no run (the server stopped meanwhile): given back.
		if _, err := s.FreeStuckYouPays(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("you: giving back payments claimed with no run", "err", err)
			errs = append(errs, err)
		}
		// What a wallet paid (an order, an invoice, a share card), settled.
		if _, err := s.SettleYouPays(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("you: settling what wallets paid", "err", err)
			errs = append(errs, err)
		}
		if _, err := s.TellMoneyIn(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("you: telling money in", "err", err)
			errs = append(errs, err)
		}
		if _, err := s.TellWithdrawals(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("you: telling withdrawals", "err", err)
			errs = append(errs, err)
		}
		if _, err := s.TellYouPayments(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("you: telling payments' ends", "err", err)
			errs = append(errs, err)
		}
		// Companies told of what was paid in their apps, and what they send
		// back (person_apps_pay.go).
		if _, err := s.RunAppMoney(ctx); err != nil && ctx.Err() == nil {
			errs = append(errs, err)
		}
		// Groups that pay together: what they owe back goes (together_back.go).
		if _, err := s.RunTogetherMoney(ctx); err != nil && ctx.Err() == nil {
			errs = append(errs, err)
		}
		// A business's payments that ended (money_out_told.go).
		if _, err := s.TellMoneyOut(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("payments: telling businesses of money out", "err", err)
			errs = append(errs, err)
		}
		// Money staff send back out of wallets nobody holds (ops_returns.go).
		if err := s.SendReturns(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("ops: sending money back", "err", err)
			errs = append(errs, err)
		}
		s.jobBeat(ctx, jobwatch.Wallets, errs...)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// runAppRounds does what business apps need in the background that is not
// money, beside the money and never before it: a company that answers slowly
// holds up nobody's payment.
func (s *Server) runAppRounds(ctx context.Context) {
	tick := time.NewTicker(moneyInEvery)
	defer tick.Stop()
	for {
		// What a company's workflow did for someone who left the chat.
		if _, err := s.TellAppRuns(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("apps: telling workflows' ends", "err", err)
		}
		if _, err := s.RetellAppRemovals(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("apps: telling companies who left", "err", err)
		}
		if _, err := s.RunAppClosings(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("apps: closing apps on their day", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// TellMoneyIn pushes each person whose wallet received money they were not
// told of yet, once a deposit, and answers how many deposits were told.
func (s *Server) TellMoneyIn(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_money_in_due(200)`)
	if err != nil {
		return 0, err
	}
	type due struct{ tenant, person uuid.UUID }
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		return d, row.Scan(&d.tenant, &d.person)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		// One money space that cannot be told now does not hold up the
		// others: it is logged, and looked at again next time.
		k, err := s.tellMoneyInOf(ctx, d.tenant, d.person)
		if err != nil {
			s.Logger.Warn("you: telling a money space of money in", "tenant", d.tenant, "err", err)
		}
		n += k
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// moneyInPush is one deposit's push.
type moneyInPush struct {
	amount int64
	payer  string
	// tag names the deposit on a device (each its own notification).
	tag string
}

// balanceToTell is what the wallet holds, for a person who turned "Show
// my balance" on; nil for anyone else, or when the bank does not say.
func (s *Server) balanceToTell(ctx context.Context, tenant, person uuid.UUID, any bool) *int64 {
	if !any {
		return nil
	}
	var on bool
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		n, err := notifyTx(ctx, tx, person)
		on = n.Balance
		return err
	}); err != nil || !on {
		return nil
	}
	if n, ok := s.receiveBalance(ctx, tenant); ok {
		return &n
	}
	return nil
}

// tellMoneyInOf marks the money space's untold deposits told and pushes
// each to the person; a push that cannot be queued is not tried again.
func (s *Server) tellMoneyInOf(ctx context.Context, tenant, person uuid.UUID) (int, error) {
	var told []moneyInPush
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT e.channel || ':' || COALESCE(e.credit_id, e.reference), COALESCE(e.amount_kobo, 0), e.payer FROM money_entries e
			WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled' AND e.kind IN ('payment', 'account_credit')
			  AND e.recorded_at > now() - interval '3 days'
			  AND NOT EXISTS (SELECT 1 FROM money_in_told x WHERE x.tenant_id = e.tenant_id AND x.key = e.channel || ':' || COALESCE(e.credit_id, e.reference))
			ORDER BY e.recorded_at LIMIT 50`, tenant)
		if err != nil {
			return err
		}
		type entry struct {
			key    string
			amount int64
			payer  map[string]any
		}
		list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entry, error) {
			var e entry
			return e, row.Scan(&e.key, &e.amount, &e.payer)
		})
		if err != nil {
			return err
		}
		for _, e := range list {
			tag, err := tx.Exec(ctx, `INSERT INTO money_in_told (tenant_id, key) VALUES ($1, $2) ON CONFLICT DO NOTHING`, tenant, e.key)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue // the same deposit twice in the log: told once
			}
			sum := sha256.Sum256([]byte(e.key))
			m := moneyInPush{amount: e.amount, tag: "money-in:" + hex.EncodeToString(sum[:8])}
			if e.payer != nil && s.Store.PII != nil {
				// Who paid, when it can be read: told without it otherwise.
				v, err := s.Store.PII.OpenTx(ctx, tx, tenant, e.payer)
				if err != nil && !errors.Is(err, pii.ErrErased) {
					s.Logger.Warn("you: reading who paid in", "tenant", tenant, "err", err)
				}
				if o, ok := v.(map[string]any); ok {
					m.payer, _ = o["name"].(string)
				}
			}
			told = append(told, m)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	balance := s.balanceToTell(ctx, tenant, person, len(told) > 0)
	for _, m := range told {
		p := moneyInWords(m, balance)
		p.Link, p.Tag, p.Kind = "/you/wallet", m.tag, chatlinks.KindMoney
		if _, err := s.PersonPusher().PushPerson(ctx, person, p); err != nil {
			s.Logger.Warn("you: pushing money in", "err", err)
		}
	}
	return len(told), nil
}

// TellWithdrawals pushes each person whose withdrawal ended and who was
// not told how, once a withdrawal, and answers how many were told. A
// money space that cannot be told now is logged and the others go on.
func (s *Server) TellWithdrawals(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_withdrawals_due(100)`)
	if err != nil {
		return 0, err
	}
	type due struct{ tenant, person uuid.UUID }
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		return d, row.Scan(&d.tenant, &d.person)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		k, err := s.tellWithdrawalsOf(ctx, d.tenant, d.person)
		if err != nil {
			s.Logger.Warn("you: telling a money space of a withdrawal", "tenant", d.tenant, "err", err)
		}
		n += k
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// tellWithdrawalsOf writes how each ended withdrawal of the money space
// went (its outcome, which the day's limits read) and pushes it to the
// person, once.
func (s *Server) tellWithdrawalsOf(ctx context.Context, tenant, person uuid.UUID) (int, error) {
	var told []chatlinks.PersonPush
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT s.key, COALESCE(r.status, '') FROM money_space_spends s LEFT JOIN runs r ON r.id = s.run_id
			WHERE s.tenant_id = $1 AND s.outcome IS NULL AND s.run_id IS NOT NULL AND (r.id IS NULL OR r.status IN ('completed', 'failed', 'cancelled'))
			ORDER BY s.at LIMIT 20 FOR UPDATE OF s SKIP LOCKED`, tenant)
		if err != nil {
			return err
		}
		type ended struct{ key, status string }
		list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ended, error) {
			var e ended
			return e, row.Scan(&e.key, &e.status)
		})
		if err != nil {
			return err
		}
		for _, e := range list {
			sp, err := scanYouSpend(tx.QueryRow(ctx, `SELECT `+youSpendCols+` FROM money_space_spends WHERE tenant_id = $1 AND key = $2`, tenant, e.key))
			if err != nil || sp == nil || sp.Run == nil {
				return err
			}
			outcome, words, err := withdrawOutcomeTx(ctx, tx, *sp.Run, e.status, sp)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE money_space_spends SET outcome = $3, outcome_words = $4, told_at = now() WHERE tenant_id = $1 AND key = $2 AND outcome IS NULL`,
				tenant, e.key, outcome, words); err != nil {
				return err
			}
			sum := sha256.Sum256([]byte(e.key))
			p := withdrawPush(sp, outcome, words)
			p.Link, p.Tag = "/you/wallet", "withdraw:"+hex.EncodeToString(sum[:8])
			told = append(told, p)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, p := range told {
		if _, err := s.PersonPusher().PushPerson(ctx, person, p); err != nil {
			s.Logger.Warn("you: pushing a withdrawal", "err", err)
		}
	}
	return len(told), nil
}

// withdrawOutcomeTx reads how a withdrawal's run ended (status: its run's,
// "" when the run is gone) from its steps: paid (the bank confirmed),
// failed (nothing left the wallet, or the bank sent it back) or unknown
// (the payment may have reached the bank and nothing says how it ended:
// the engine parks such a payment, so this is a run that ended after its
// payment was accepted, such as a confirmation that never came). With
// the words the person is told.
func withdrawOutcomeTx(ctx context.Context, tx pgx.Tx, run uuid.UUID, status string, sp *youSpend) (string, string, error) {
	rows, err := tx.Query(ctx, `SELECT step_id, type, payload FROM run_events WHERE run_id = $1 AND step_id IN ('check_name', 'withdraw', 'settle')
		AND type IN ('StepCompleted', 'StepFailed') ORDER BY seq`, run)
	if err != nil {
		return "", "", err
	}
	type ev struct {
		step, typ string
		payload   []byte
	}
	evs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ev, error) {
		var e ev
		return e, row.Scan(&e.step, &e.typ, &e.payload)
	})
	if err != nil {
		return "", "", err
	}
	var paid, settle, failure string
	var withdrawn, maybe, nameFailed bool
	for _, e := range evs {
		var p struct {
			Output map[string]any `json:"output"`
			Error  history.Error  `json:"error"`
		}
		_ = json.Unmarshal(e.payload, &p)
		switch {
		case e.typ == "StepCompleted" && e.step == "withdraw":
			withdrawn = true
			paid, _ = p.Output["status"].(string)
		case e.typ == "StepCompleted" && e.step == "settle":
			settle, _ = p.Output["status"].(string)
		case e.typ == "StepFailed" && e.step == "withdraw":
			failure = p.Error.Message
			// Known since to have moved nothing (an operator asked the
			// bank): what an earlier attempt may have done is settled.
			maybe = !p.Error.Settles() && (maybe || p.Error.MaybeApplied)
		case e.typ == "StepFailed" && e.step == "check_name":
			nameFailed = true
		}
	}
	amount := invoicing.Naira(sp.Amount)
	dest := withdrawToWords(sp)
	unknown := "We cannot yet say whether " + amount + " reached " + dest + ". Taskiem is checking with the bank; it counts in today's limits until then."
	switch {
	case settle == "settled" || settle == "" && paid == "settled":
		return "paid", withdrawPaidWords(sp), nil
	case settle == "failed" || settle == "reversed" || paid == "failed":
		return "failed", withdrawBackWords(sp), nil
	case withdrawn || maybe:
		return "unknown", unknown, nil
	case status == "" && len(evs) == 0:
		return "unknown", unknown, nil
	case payouts.Of(failure) != nil:
		return "failed", amount + " was not sent. " + failure, nil //nolint:nilerr // read from the words kept: how it ended, not a failure here
	case strings.Contains(failure, "LIMIT_EXCEEDED"):
		return "failed", amount + " was not sent: your wallet's limit for today is reached. Nothing left your wallet.", nil
	case strings.Contains(failure, "INSUFFICIENT_FUNDS"):
		return "failed", amount + " was not sent: your wallet does not hold " + amount + " and the bank's fee on top. Nothing left your wallet: add money and try again.", nil
	case nameFailed:
		return "failed", amount + " was not sent: the bank could not find your bank account just now. Nothing left your wallet: try again later.", nil
	case status == "cancelled":
		return "failed", amount + " was stopped before it was sent. Nothing left your wallet.", nil
	}
	return "failed", amount + " could not be sent to " + dest + ". Nothing left your wallet: try again.", nil
}

// Payments on You, told (docs/spec/personal-money.md, Phase 2 review
// fixes): a payment or a purchase from the person's wallet that ends (paid,
// failed, not known yet, sent back by the bank) is pushed to their devices
// (one that went through, unless they turned money pushes off) and said in their Taskiem chat on
// You, once for each end: you_payment_ends is written in the transaction
// that ended it (a trigger, 01000), so an end is told even when the server
// stops right after. A payment not known yet is told again when it is.

// TellYouPayments tells each person whose payment on You ended, and
// answers how many ends were told. A money space that cannot be told now
// is logged and the others go on.
func (s *Server) TellYouPayments(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, user_id FROM taskiem_you_payment_ends_due(100)`)
	if err != nil {
		return 0, err
	}
	type due struct{ tenant, person uuid.UUID }
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		return d, row.Scan(&d.tenant, &d.person)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		k, err := s.tellYouPaymentsOf(ctx, d.tenant, d.person)
		if err != nil {
			s.Logger.Warn("you: telling a money space of a payment's end", "tenant", d.tenant, "err", err)
		}
		n += k
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// youPayEndWords say how a payment on You ended: as in a chat app, and,
// for one not known yet, that Taskiem is checking. One stopped before it
// was paid is said as failed, with why (there is nobody to decline it on
// You).
func youPayEndWords(l lang.Tag, x payment) string {
	switch x.Status {
	case "unknown":
		return tr(l, "you.pay.unknown", "amount", invoicing.Naira(x.AmountKobo), "to", payeeWords(x))
	case "rejected":
		x.Status = "failed"
	}
	return payEndWords(l, x)
}

// tellYouPaymentsOf marks the money space's untold ends told and tells
// each to the person: pushed (the push without a purchase's token) and
// said in their Taskiem chat on You (with it).
func (s *Server) tellYouPaymentsOf(ctx context.Context, tenant, person uuid.UUID) (int, error) {
	l := s.chooseLang(ctx, tenant, webAddr(person), "").Tag
	type told struct {
		push chatlinks.PersonPush
		chat string
	}
	var list []told
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT payment_id, status FROM you_payment_ends WHERE tenant_id = $1 AND told_at IS NULL
			ORDER BY at LIMIT 20 FOR UPDATE SKIP LOCKED`, tenant)
		if err != nil {
			return err
		}
		type end struct {
			id     uuid.UUID
			status string
		}
		ends, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (end, error) {
			var e end
			return e, row.Scan(&e.id, &e.status)
		})
		if err != nil {
			return err
		}
		for _, e := range ends {
			if _, err := tx.Exec(ctx, `UPDATE you_payment_ends SET told_at = now() WHERE payment_id = $1 AND status = $2`, e.id, e.status); err != nil {
				return err
			}
			x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, e.id))
			if err != nil {
				return err
			}
			if x.Status != e.status && e.status == "unknown" {
				continue // known since: its own end is told
			}
			x.Status = e.status
			p := youPayPush(x)
			sum := sha256.Sum256([]byte(e.id.String()))
			p.Link, p.Tag = "/you/wallet", "pay:"+hex.EncodeToString(sum[:8])
			// A purchase's token, in the chat only (not on a lock screen).
			if err := s.billOpenTx(ctx, tx, tenant, &x); err != nil {
				return err
			}
			list = append(list, told{push: p, chat: youPayEndWords(l, x)})
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, m := range list {
		s.keepHistory(ctx, tenant, person, "web", false, "text", m.chat, nil)
		if _, err := s.PersonPusher().PushPerson(ctx, person, m.push); err != nil {
			s.Logger.Warn("you: pushing a payment's end", "err", err)
		}
	}
	return len(list), nil
}
