// Package payouts says whether payments out are on hold: a business's, a
// person's, or everyone's (decision 0085,
// docs/operator-console.md#payouts-on-hold). Every step that sends money
// asks it before anything is sent, so a hold holds whoever or whatever
// started the payment. Money that comes in is recorded as ever.
package payouts

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// Held is a hold that stops a payment, in the payer's words. It is what a
// refused start answers, and what a step that was not sent fails with.
type Held struct {
	// Everyone is that payments are stopped for all, not for this payer.
	Everyone bool
	// Account is that the account it goes to is frozen, whoever pays.
	Account bool
}

// The sentences are matched where a failure is explained (Is).
const (
	everyone = "Taskiem has paused payments out for everyone for now. Nothing was sent. Try again once they are back on."
	one      = "Taskiem has paused payments out of this account. Nothing was sent. Write to Taskiem's support to know why."
	frozen   = "Taskiem has frozen a bank account this was going to, and pays nothing to it. Nothing was sent. Write to Taskiem's support to know why."
)

func (h *Held) Error() string {
	switch {
	case h.Account:
		return frozen
	case h.Everyone:
		return everyone
	}
	return one
}

// Is makes it a refusal nothing was sent for, as a payment company's own
// is (effects.ErrFatal): it is not tried again by itself.
func (h *Held) Is(target error) bool { return target == effects.ErrFatal }

// Whose is "one", "everyone" or "account"; empty for no hold.
func (h *Held) Whose() string {
	switch {
	case h == nil:
		return ""
	case h.Account:
		return "account"
	case h.Everyone:
		return "everyone"
	}
	return "one"
}

// Code is a refusal's code in the API.
const Code = "payouts_held"

// Of is the hold a step's failure message tells of, nil when it is about
// something else.
func Of(message string) *Held {
	switch message {
	case everyone:
		return &Held{Everyone: true}
	case one:
		return &Held{}
	case frozen:
		return &Held{Account: true}
	}
	return nil
}

// Check answers the hold that stops a payment out of tenant now, nil when
// none does; wallet is that it is from a Taskiem wallet. It runs in the
// tenant's scope.
func Check(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, wallet bool) (*Held, error) {
	var by *string
	if err := tx.QueryRow(ctx, `SELECT taskiem_payouts_held($1, $2)`, tenant, wallet).Scan(&by); err != nil || by == nil {
		return nil, err
	}
	return &Held{Everyone: *by == "everyone"}, nil
}

// byName are the actions that send money out of connectors that say so with
// no capability of theirs. The test in connectors/builtin finds one that is
// missing.
var byName = map[string][]string{
	"breet":       {"withdraw_to_bank", "withdraw_crypto"},
	"interswitch": {"transfer"},
	"lenco":       {"transfer"},
	"mpesa":       {"b2c_payment"},
	"mtnmomo":     {"transfer"},
	"opay":        {"refund_payment"},
	"remita":      {"transfer", "bulk_transfer"},
}

// Sends reports whether a connector's action sends money out: the one
// behind any of its payments or its refunds, whether a step names the
// capability or the action.
func Sends(m *connector.Manifest, action string) bool {
	if slices.Contains(byName[m.ID], action) {
		return true
	}
	for uses, c := range m.Capabilities {
		if !slices.ContainsFunc(c.Plan(), func(s connector.CapabilityStep) bool { return s.Action == action }) {
			continue
		}
		if spec, ok := capability.Get(uses); uses == "refund" || uses == "pay_bill" || ok && spec.IsPayout() {
			return true
		}
	}
	return false
}
