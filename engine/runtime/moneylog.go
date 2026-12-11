package runtime

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/expr"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// recordPayout writes, in the transaction that records a payment step's
// completion, the money log entry for a payout the rail answered settled
// at once (pay_bank, pay_wallet, pay_mobile_money answering status
// settled), in prod as the log hears every rail event (docs/money-log.md).
// The entry is keyed as the rail's payout.settled event would be, so a
// later event for the same payout is the same entry. A pending answer
// writes nothing: its event, or nothing, follows.
func (w *Worker) recordPayout(ctx context.Context, tx pgx.Tx, p *plan, result history.Event) error {
	if w.Store.MoneyLog == nil || p.env != "prod" || p.conn == nil || result.Type != history.StepCompleted || !projected(p) {
		return nil
	}
	spec, ok := capability.Get(p.step.Capability.Uses)
	if !ok || !spec.IsPayout() {
		return nil
	}
	v, err := expr.DecodeJSON(result.Payload)
	if err != nil {
		return err // finish fails on it next anyway
	}
	done, _ := v.(map[string]any)
	out, _ := done["output"].(map[string]any)
	in, _ := p.sched.Capability.Input.(map[string]any)
	if out == nil {
		return nil
	}
	channel, err := w.Store.MoneyLog.Channel(ctx, tx, p.c.tenant, p.env, p.conn.Manifest.ID, p.sched.Connection)
	if err != nil {
		return err
	}
	e, ok := moneylog.FromPayout(channel, in, out)
	if !ok {
		return nil
	}
	if _, _, err = w.Store.MoneyLog.RecordTx(ctx, tx, p.c.tenant, e); errors.Is(err, moneylog.ErrInvalid) {
		return nil // never keeps the step's own outcome from being recorded
	}
	return err
}

// WalletTransferChannel is the money log's channel of Taskiem's own
// wallets (iswallet, on Taskiem's own client): the only rail whose
// pay_wallet pays another Taskiem wallet, whose holder Taskiem knows
// (wallet_accounts).
const WalletTransferChannel = "iswallet/" + secrets.PlatformName

// keepWalletTransfer keeps, in the transaction that records a pay_wallet
// step's completion on Taskiem's own wallets, the transfer for the wallet
// paid to have its own line (money in) in its holder's money log: a sweep
// in the api writes it (wallet_transfers_in, 01000), once, by the
// transfer's id. Whichever workflow paid (paying people, a list, one of
// the business's own), the wallet paid hears of it, even when the server
// stops right after.
func (w *Worker) keepWalletTransfer(ctx context.Context, tx pgx.Tx, p *plan, result history.Event) error {
	if w.Store.MoneyLog == nil || p.env != "prod" || p.conn == nil || result.Type != history.StepCompleted || !projected(p) || p.step.Capability.Uses != "pay_wallet" {
		return nil
	}
	channel, err := w.Store.MoneyLog.Channel(ctx, tx, p.c.tenant, p.env, p.conn.Manifest.ID, p.sched.Connection)
	if err != nil || channel != WalletTransferChannel {
		return err
	}
	v, err := expr.DecodeJSON(result.Payload)
	if err != nil {
		return err
	}
	done, _ := v.(map[string]any)
	out, _ := done["output"].(map[string]any)
	in, _ := p.sched.Capability.Input.(map[string]any)
	to, _ := in["wallet_id"].(string)
	// Settled at once, as the payer's own line (recordPayout).
	e, ok := moneylog.FromPayout(channel, in, out)
	if !ok || to == "" {
		return nil
	}
	// What the wallet paid is credited is what the provider says it
	// moved, in naira (its answer, kept as provider_output): never the
	// amount the payer's step asked for. An answer with no amount, or in
	// another currency, keeps no line; the wallet's own statement has it.
	said, _ := done["provider_output"].(map[string]any)
	amount, ok := moneylog.WalletTransferMoved(said)
	if !ok {
		w.Logger.Warn("pay_wallet: the provider's answer names no naira amount; no line kept for the wallet paid", "tenant", p.c.tenant, "run", p.c.run, "transfer", e.Reference)
		return nil
	}
	_, err = tx.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		p.c.tenant, e.Reference, to, amount)
	return err
}

// tellPayoutSent tells Store.PayoutSent, in the transaction that records
// a payment step's completion, that the rail took the money: the step
// answered pending or settled. A failed answer moved no money.
func (w *Worker) tellPayoutSent(ctx context.Context, tx pgx.Tx, p *plan, result history.Event) error {
	if w.Store.PayoutSent == nil || p.conn == nil || result.Type != history.StepCompleted || !projected(p) {
		return nil
	}
	spec, ok := capability.Get(p.step.Capability.Uses)
	if !ok || !spec.IsPayout() {
		return nil
	}
	v, err := expr.DecodeJSON(result.Payload)
	if err != nil {
		return err
	}
	done, _ := v.(map[string]any)
	out, _ := done["output"].(map[string]any)
	status, _ := out["status"].(string)
	if status != "pending" && status != "settled" {
		return nil
	}
	ref, _ := out["payout_id"].(string)
	return w.Store.PayoutSent.PayoutSent(ctx, tx, p.c.tenant, p.c.run, ref)
}

// rememberPaidAccounts records, in the transaction that records a payment
// step's completion, the bank accounts it paid (pay_bank, and pay_many's
// items) in prod, for the approvals warning "First payment to this
// account" (docs/money-log.md#accounts-paid). A payout the rail refused
// (status failed) paid nobody.
func (w *Worker) rememberPaidAccounts(ctx context.Context, tx pgx.Tx, p *plan, result history.Event) error {
	subjects, ok := w.Store.PII.(moneylog.Subjects)
	if !ok || p.env != "prod" || result.Type != history.StepCompleted || !projected(p) {
		return nil
	}
	uses := p.step.Capability.Uses
	if uses != "pay_bank" && uses != "pay_many" {
		return nil
	}
	v, err := expr.DecodeJSON(result.Payload)
	if err != nil {
		return err
	}
	done, _ := v.(map[string]any)
	out, _ := done["output"].(map[string]any)
	in, _ := p.sched.Capability.Input.(map[string]any)
	payees := paidPayees(uses, in, out)
	for _, m := range payees {
		account, err := w.plainField(ctx, tx, p, m["account_number"])
		if err != nil || account == "" {
			continue // an account that cannot be read is not remembered, never a failed step
		}
		bank, _ := m["bank_code"].(string)
		if err := moneylog.RememberAccount(ctx, tx, subjects, p.c.tenant, account, bank, time.Now()); err != nil {
			return err
		}
		// Where pay_bank's payout went, by the account's pseudonym: a
		// payout to one of the business's own accounts is paired with the
		// statement line it made there (docs/spec/
		// money-in-not-for-an-invoice.md §4.2).
		if ref, _ := out["payout_id"].(string); uses == "pay_bank" && ref != "" {
			if err := moneylog.RememberPayoutTo(ctx, tx, subjects, p.c.tenant, ref, account, bank); err != nil {
				return err
			}
		}
	}
	return nil
}

// plainField is a field of a scheduled input as text, opening it when it
// is still sealed.
func (w *Worker) plainField(ctx context.Context, tx pgx.Tx, p *plan, v any) (string, error) {
	if pii.IsEnvelope(v) {
		opened, err := w.Store.PII.OpenTx(ctx, tx, p.c.tenant, v.(map[string]any))
		if err != nil {
			return "", err
		}
		v = opened
	}
	s, _ := v.(string)
	return s, nil
}

// paidPayees are the payees of a payout step's input that money went to:
// pay_bank's one unless it failed, and each item of a pay_many batch whose
// own result, in the batch's order, did not fail. A batch result that does
// not line up with the batch gives none: a first-payment warning too many
// is safer than one too few.
func paidPayees(uses string, in, out map[string]any) []map[string]any {
	if in == nil || out == nil {
		return nil
	}
	if uses == "pay_bank" {
		if out["status"] == "failed" {
			return nil
		}
		return []map[string]any{in}
	}
	items, _ := in["items"].([]any)
	results, _ := out["items"].([]any)
	if len(results) != len(items) {
		return nil
	}
	var paid []map[string]any
	for i, it := range items {
		r, _ := results[i].(map[string]any)
		if m, ok := it.(map[string]any); ok && r != nil && r["status"] != "failed" {
			paid = append(paid, m)
		}
	}
	return paid
}
