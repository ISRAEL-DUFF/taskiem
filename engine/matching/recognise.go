package matching

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
)

// Recognised on their own (docs/spec/money-in-not-for-an-invoice.md §4,
// phase 4; §11 Q3, Q5, Q6). New money in that matching looked at and left
// for a person (nothing exact, nothing suggested, not held) is marked by
// Taskiem only when it is certain and the money could not be owed
// (taskiem_money_could_be_owed is NULL):
//
//   - a wallet-to-wallet line from the own wallet on You of an owner of the
//     business is Owner's money (§4.1);
//   - money from the account the business withdraws to, or from a saved
//     bank account an owner marked "This is our account", is From our own
//     account (§4.2);
//   - a statement line of the same amount within three days of exactly one
//     payout to such an account is From our own account, paired with the
//     payout so the journal cancels the two (§4.2, §3.3);
//   - a statement line that names a payment company whose sales are in the
//     log, and says it is a payout, is a payout of those sales
//     (settlement.go; docs/spec/reconciliation-plan.md);
//   - money from a payer an owner said to "always treat this way" follows
//     that rule (§4.3), by the paying account, else by name; a rule by name
//     only suggests when the payer's name is an open customer's.
//
// Anything else that fits is a suggestion only (Recognised on To match):
// money that could be owed, money already in To match before (Q6), money
// from another business of the same owner, two payouts that fit, and the
// words a business typed last for the same payer (§4.4). The switch
// "Recognise my own money" (money_in_settings, on by default) turns all of
// it off. Each mark says why, is audited, copied to the kept table like any
// explanation, and is undone as any is; undone, it is never marked again
// (only new money is looked at).

// Actors of what Taskiem marked on its own.
const (
	ByRecognised = "system:recognised"
	ByRule       = "system:rule"
)

// OwnTransferDays is how far apart, in days, a statement line and the
// payout to our own account it is paired with may be.
const OwnTransferDays = 3

// Recognised is what Taskiem recognised money as: marked on its own for
// new money when Certain, else offered as a suggestion on To match.
type Recognised struct {
	Reason string `json:"reason"`
	Words  string `json:"words,omitempty"`
	Note   string `json:"note,omitempty"`
	// WhatItWas is it in words ("Owner's money").
	WhatItWas string `json:"what_it_was"`
	// Why says what Taskiem recognised it by ("From the owner's own wallet
	// on You").
	Why string `json:"why"`
	// RuleID is the payer's rule it follows.
	RuleID *uuid.UUID `json:"rule_id,omitempty"`
	// PairedPayout is the payout to our own account it matches: send it
	// as explain's payout so the journal pairs the two.
	PairedPayout *uuid.UUID `json:"paired_payout,omitempty"`
	// Certain: new money like it is marked on its own.
	Certain bool `json:"-"`
}

func recognised(reason, words, note, why string) *Recognised {
	return &Recognised{Reason: reason, Words: words, Note: note, WhatItWas: WhatItWas(reason, words, note), Why: why}
}

// recognisable is a kind of money in Taskiem may recognise: money from a
// payer, not the takings of a terminal or the till.
func recognisable(kind string) bool {
	return kind == "payment" || kind == "account_credit" || kind == "statement"
}

// RecogniseOn says whether the business recognises its own money (on
// unless an owner turned it off).
func RecogniseOn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	on := true
	err := tx.QueryRow(ctx, `SELECT recognise FROM money_in_settings WHERE tenant_id = $1`, tenant).Scan(&on)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	return on, err
}

// SetRecognise turns "Recognise my own money" on or off.
func SetRecognise(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, on bool, by string, now time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO money_in_settings (tenant_id, recognise, updated_by, updated_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id) DO UPDATE SET recognise = $2, updated_by = $3, updated_at = $4`, tenant, on, by, now)
	return err
}

// subjects derives pseudonyms; nil without a vault that can.
func (m *Matcher) subjects() moneylog.Subjects {
	s, _ := m.PII.(moneylog.Subjects)
	return s
}

// nameCategory is the category of a payer's name's pseudonym, apart from
// every sealed one.
const nameCategory = "payer_name"

// keysOf are a payer's pseudonyms: of the paying account's digits (as
// accounts paid are remembered) and of their name (its words, in order);
// "" for what cannot be told.
func (m *Matcher) keysOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, name, account string) (accountKey, nameKey string, err error) {
	s := m.subjects()
	if s == nil {
		return "", "", nil
	}
	if accountKey, err = moneylog.AccountKey(ctx, tx, s, tenant, account); err != nil {
		return "", "", err
	}
	if n := normalName(name); len(n) >= 3 {
		if nameKey, err = s.SubjectForTx(ctx, tx, tenant, nameCategory, n); err != nil {
			return "", "", err
		}
	}
	return accountKey, nameKey, nil
}

// keepKeys keeps an entry's payer keys (once).
func keepKeys(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, accountKey, nameKey string) error {
	if accountKey == "" && nameKey == "" {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO money_payer_keys (entry_id, tenant_id, account_key, name_key) VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''))
		ON CONFLICT (entry_id) DO NOTHING`, entry, tenant, accountKey, nameKey)
	return err
}

// payerOf opens an entry's payer: name and paying account ("" when the
// rail gave none, or the payer was erased).
func (m *Matcher) payerOf(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (name, account string, err error) {
	var env map[string]any
	if err := tx.QueryRow(ctx, `SELECT payer FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, entry).Scan(&env); err != nil || env == nil || m.PII == nil {
		return "", "", err
	}
	v, err := m.PII.OpenTx(ctx, tx, tenant, env)
	if errors.Is(err, pii.ErrErased) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	p, _ := v.(map[string]any)
	name, _ = p["name"].(string)
	account, _ = p["account"].(string)
	return name, account, nil
}

// PayerKnown reports whether Taskiem knows who paid an entry: a rule
// (Always) can only be made of a payer it can tell again.
func (m *Matcher) PayerKnown(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (bool, error) {
	account, name, err := m.entryKeys(ctx, tx, tenant, entry)
	return account != "" || name != "", err
}

// entryKeys are an entry's payer keys: kept when matching looked at it,
// else worked out from its payer now (money looked at before phase 4).
func (m *Matcher) entryKeys(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (accountKey, nameKey string, err error) {
	var a, n *string
	err = tx.QueryRow(ctx, `SELECT account_key, name_key FROM money_payer_keys WHERE tenant_id = $1 AND entry_id = $2`, tenant, entry).Scan(&a, &n)
	if err == nil {
		return deref(a), deref(n), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", "", err
	}
	name, account, err := m.payerOf(ctx, tx, tenant, entry)
	if err != nil {
		return "", "", err
	}
	return m.keysOf(ctx, tx, tenant, name, account)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// OwnAccountKeys are the pseudonyms of the business's own accounts, each
// with why it is ours: the account it withdraws to, and the saved bank
// accounts an owner marked as ours.
func (m *Matcher) OwnAccountKeys(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (map[string]string, error) {
	out := map[string]string{}
	s := m.subjects()
	if s == nil {
		return out, nil
	}
	var withdraw *string
	err := tx.QueryRow(ctx, `SELECT payout_account_number FROM receive_money WHERE tenant_id = $1`, tenant).Scan(&withdraw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if withdraw != nil {
		key, err := moneylog.AccountKey(ctx, tx, s, tenant, *withdraw)
		if err != nil {
			return nil, err
		}
		if key != "" {
			out[key] = "From the account you withdraw to"
		}
	}
	if m.PII == nil {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT sealed FROM saved_objects WHERE tenant_id = $1 AND kind = 'bank_account' AND ours AND archived_at IS NULL LIMIT 50`, tenant)
	if err != nil {
		return nil, err
	}
	sealed, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		return nil, err
	}
	for _, env := range sealed {
		v, err := m.PII.OpenTx(ctx, tx, tenant, env)
		if errors.Is(err, pii.ErrErased) {
			continue
		}
		if err != nil {
			return nil, err
		}
		number, _ := v.(string)
		key, err := moneylog.AccountKey(ctx, tx, s, tenant, number)
		if err != nil {
			return nil, err
		}
		if _, ok := out[key]; key != "" && !ok {
			out[key] = "From an account you saved as yours"
		}
	}
	return out, nil
}

// incoming is money in as recognition looks at it.
type incoming struct {
	entry      uuid.UUID
	kind       string
	amount     int64
	at         time.Time
	accountKey string
	nameKey    string
	// nameClash: the payer's name is that of a customer with an invoice or
	// order open (a rule by name alone then only suggests).
	nameClash bool
}

// recognition is what money could be recognised as: a certain mark first,
// else the first suggestion; nil for nothing.
func (m *Matcher) recognition(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c incoming) (*Recognised, error) {
	var offer *Recognised
	suggest := func(r *Recognised) {
		if offer == nil {
			offer = r
		}
	}
	// §4.1: an owner's own wallet on You; §4.4: another business of the
	// same owner, suggested only.
	if c.kind == "account_credit" {
		var who *string
		if err := tx.QueryRow(ctx, `SELECT taskiem_money_wallet_payer($1)`, c.entry).Scan(&who); err != nil {
			return nil, err
		}
		switch deref(who) {
		case "owner":
			r := recognised(ReasonOwnerMoney, "", "", "From the owner's own wallet on You")
			r.Certain = true
			return r, nil
		case "owners_business":
			suggest(recognised(ReasonOwnTransfer, "", "", "From another business of the same owner"))
		}
	}
	// §4.2: our own accounts.
	own, err := m.OwnAccountKeys(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	if why, ok := own[c.accountKey]; ok && c.accountKey != "" {
		r := recognised(ReasonOwnTransfer, "", "", why)
		r.Certain = true
		return r, nil
	}
	if c.kind == "statement" && len(own) > 0 {
		keys := make([]string, 0, len(own))
		for k := range own {
			keys = append(keys, k)
		}
		payouts, err := ownPayouts(ctx, tx, tenant, c.amount, c.at, keys)
		if err != nil {
			return nil, err
		}
		switch len(payouts) {
		case 0:
		case 1:
			p := payouts[0]
			r := recognised(ReasonOwnTransfer, "", "", "The same amount as the "+invoicing.Naira(c.amount)+" sent to our own account on "+lagosDay(p.at))
			r.PairedPayout, r.Certain = &p.id, true
			return r, nil
		default:
			suggest(recognised(ReasonOwnTransfer, "", "", fmt.Sprintf("The same amount as %d payouts to our own accounts", len(payouts))))
		}
	}
	// A payout of our own sales, landing in the bank.
	if c.kind == "statement" {
		r, err := recognisedSettlement(ctx, tx, tenant, c.entry, c.amount, c.at)
		if err != nil {
			return nil, err
		}
		if r != nil && r.Certain {
			return r, nil
		}
		if r != nil {
			suggest(r)
		}
	}
	// §4.3: a payer's rule, by account, else by name.
	for _, by := range []struct{ col, key string }{{"by_account", c.accountKey}, {"by_name", c.nameKey}} {
		if by.key == "" {
			continue
		}
		var id uuid.UUID
		var reason, words, note string
		err := tx.QueryRow(ctx, `SELECT id, reason, words, note FROM money_in_rules WHERE tenant_id = $1 AND `+by.col+` = $2 AND stopped_at IS NULL`, tenant, by.key).
			Scan(&id, &reason, &words, &note)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		why := "You said to always treat money from this payer as " + said(reason, words)
		if reason == ReasonSettlement || reason == ReasonOther {
			var channel string
			if err := tx.QueryRow(ctx, `SELECT channel FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, c.entry).Scan(&channel); err != nil {
				return nil, err
			}
			// Other in words like "POS settlement": as a person's own
			// (ExplainTx).
			if reason == ReasonOther {
				x, err := Meant(ctx, tx, tenant, channel, c.at, c.amount, Explain{Reason: reason, Words: words, Note: note})
				if err != nil {
					return nil, err
				}
				reason, words, note = x.Reason, x.Words, x.Note
			} else if _, room, err := settlementRoom(ctx, tx, tenant, channel, c.at); err != nil {
				return nil, err
			} else if c.amount > room { // never more than the sales the log has
				continue
			}
		}
		r := recognised(reason, words, note, why)
		r.RuleID = &id
		if by.col == "by_account" || !c.nameClash {
			r.Certain = true
			return r, nil
		}
		suggest(r)
	}
	// §4.4: the words the business said last for this payer's money.
	if c.accountKey != "" || c.nameKey != "" {
		var reason, words string
		err := tx.QueryRow(ctx, `SELECT y.reason, y.words FROM money_entry_reasons y JOIN money_payer_keys k ON k.entry_id = y.entry_id
			WHERE y.tenant_id = $1 AND y.entry_id <> $2 AND y.undoes IS NULL AND y.how = 'person'
			  AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id)
			  AND (k.account_key = NULLIF($3, '') OR k.name_key = NULLIF($4, ''))
			ORDER BY y.created_at DESC, y.id LIMIT 1`, tenant, c.entry, c.accountKey, c.nameKey).Scan(&reason, &words)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if reason == ReasonOther {
			suggest(recognised(ReasonOther, words, "", "What you said this payer's money was last time"))
		}
	}
	return offer, nil
}

type ownPayout struct {
	id uuid.UUID
	at time.Time
}

// ownPayouts are the settled payouts of amount to our own accounts (keys)
// within OwnTransferDays of at, not gone back and not paired with other
// money yet (at most three).
func ownPayouts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, amount int64, at time.Time, keys []string) ([]ownPayout, error) {
	rows, err := tx.Query(ctx, `SELECT p.id, COALESCE(p.occurred_at, p.recorded_at) FROM money_entries p
		WHERE p.tenant_id = $1 AND p.direction = 'out' AND p.kind = 'payout' AND p.status = 'settled' AND p.corrects IS NULL
		  AND p.currency = 'NGN' AND p.amount_kobo = $2
		  AND COALESCE(p.occurred_at, p.recorded_at) BETWEEN $3::timestamptz - $5::interval AND $3::timestamptz + $5::interval
		  AND EXISTS (SELECT 1 FROM money_payout_to t WHERE t.tenant_id = p.tenant_id AND t.reference = p.reference AND t.account_key = ANY ($4))
		  AND NOT EXISTS (SELECT 1 FROM money_entries c WHERE c.tenant_id = p.tenant_id AND c.corrects = p.id AND c.status IN ('reversed', 'failed'))
		  AND NOT EXISTS (SELECT 1 FROM money_entry_reasons y WHERE y.tenant_id = p.tenant_id AND y.paired_entry = p.id AND y.undoes IS NULL
		                    AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id))
		ORDER BY COALESCE(p.occurred_at, p.recorded_at), p.id LIMIT 3`, tenant, amount, at, keys, fmt.Sprintf("%d days", OwnTransferDays))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ownPayout, error) {
		var p ownPayout
		return p, r.Scan(&p.id, &p.at)
	})
}

// pairable refuses a payout that is not one, or that other money from
// our own account was paired with already.
func pairable(ctx context.Context, tx pgx.Tx, tenant, payout uuid.UUID) error {
	var ok, taken bool
	err := tx.QueryRow(ctx, `SELECT direction = 'out' AND kind = 'payout' AND corrects IS NULL,
			EXISTS (SELECT 1 FROM money_entry_reasons y WHERE y.tenant_id = $1 AND y.paired_entry = $2 AND y.undoes IS NULL
			          AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id))
		FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, payout).Scan(&ok, &taken)
	switch {
	case errors.Is(err, pgx.ErrNoRows) || err == nil && !ok:
		return refuse("not_a_payout", "name money that went out: the payout that sent this money to our own account")
	case err != nil:
		return err
	case taken:
		return refuse("paired", "other money from our own account is paired with that payout already")
	}
	return nil
}

// lagosDay is a day as a sentence says it: "3 Dec".
func lagosDay(t time.Time) string { return t.In(lagos).Format("2 Jan") }

// recognise marks new money in on its own when recognition is certain:
// money matching left for a person, not held, nothing counting it, that
// could not be owed, with the switch on. It is never run again for the
// same money (only money matching looks at for the first time).
func (m *Matcher) recognise(ctx context.Context, tenant uuid.UUID, e entry) error {
	if e.AmountKobo <= 0 || !recognisable(e.Kind) || e.Currency != "" && e.Currency != moneylog.Naira {
		return nil
	}
	return db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		on, err := RecogniseOn(ctx, tx, tenant)
		if err != nil || !on {
			return err
		}
		left, _, err := moneylog.LockLeft(ctx, tx, e.ID)
		if err != nil || left <= 0 {
			return err
		}
		var ready bool
		if err := tx.QueryRow(ctx, `SELECT s.state = 'unmatched' AND s.held_reason IS NULL
				AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = s.entry_id)
				AND taskiem_money_could_be_owed(s.entry_id) IS NULL
			FROM money_match_state s WHERE s.entry_id = $1`, e.ID).Scan(&ready); err != nil || !ready {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		r, err := m.recognition(ctx, tx, tenant, incoming{entry: e.ID, kind: e.Kind, amount: e.AmountKobo, at: e.When,
			accountKey: e.AccountKey, nameKey: e.NameKey, nameClash: e.nameClash})
		if err != nil || r == nil || !r.Certain {
			return err
		}
		how, by := "recognised", ByRecognised
		if r.RuleID != nil {
			how, by = "rule", ByRule
		}
		id := uuid.New()
		if _, err := tx.Exec(ctx, `INSERT INTO money_entry_reasons (id, tenant_id, entry_id, reason, words, amount_kobo, note, how, rule_id, by, created_at, why, paired_entry)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
			id, tenant, e.ID, r.Reason, r.Words, left, r.Note, how, r.RuleID, by, m.now(), r.Why, r.PairedPayout); err != nil {
			return err
		}
		if err := settleExplained(ctx, tx, tenant, e.ID, m.now()); err != nil {
			return err
		}
		detail := map[string]any{"entry": e.ID.String(), "reason": r.Reason, "amount_kobo": left, "how": how}
		if r.RuleID != nil {
			detail["rule"] = r.RuleID.String()
		}
		if r.PairedPayout != nil {
			detail["payout"] = r.PairedPayout.String()
		}
		raw, _ := json.Marshal(detail)
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', $2, 'money.explain', $3, $4)`, tenant, by, id.String(), raw)
		return err
	})
}

// Suggest fills in what Taskiem recognises each payment in To match as,
// where it has a suggestion (§4.4; Q6: money already in To match is never
// marked on its own, only offered): nothing with the switch off.
func (m *Matcher) Suggest(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []Payment) error {
	on, err := RecogniseOn(ctx, tx, tenant)
	if err != nil || !on {
		return err
	}
	for i := range list {
		p := &list[i]
		if p.Currency != "" || p.LeftKobo == nil || *p.LeftKobo <= 0 || !recognisable(p.Kind) {
			continue
		}
		accountKey, nameKey, err := m.entryKeys(ctx, tx, tenant, p.EntryID)
		if err != nil {
			return err
		}
		if p.Recognised, err = m.recognition(ctx, tx, tenant, incoming{entry: p.EntryID, kind: p.Kind, amount: *p.LeftKobo, at: p.When,
			accountKey: accountKey, nameKey: nameKey}); err != nil {
			return err
		}
	}
	return nil
}

// InRule is a payer's standing rule (§4.3): money from them is marked
// with its reason on its own.
type InRule struct {
	ID        uuid.UUID `json:"id"`
	Reason    string    `json:"reason"`
	Words     string    `json:"words,omitempty"`
	Note      string    `json:"note,omitempty"`
	WhatItWas string    `json:"what_it_was"`
	// By is how the payer is known: account (the paying account) or name.
	By string `json:"by"`
	// Payer is the payer's name as the rail sent it (masked by the API
	// unless revealed); PayerAccount the paying account's last four
	// digits, masked ("••6789").
	Payer        string `json:"payer"`
	PayerAccount string `json:"payer_account,omitempty"`
	// Times is how many payments it marked (not undone).
	Times         int        `json:"times"`
	CreatedBy     string     `json:"created_by"`
	CreatedByName string     `json:"created_by_name"`
	CreatedAt     time.Time  `json:"created_at"`
	StoppedAt     *time.Time `json:"stopped_at,omitempty"`
	StoppedBy     string     `json:"stopped_by,omitempty"`
	StoppedByName string     `json:"stopped_by_name,omitempty"`
}

// MakeRuleTx makes a standing rule from an explanation an owner said
// with Always: future money from the payer of entry is marked the same
// way, by the paying account where the rail gave one, else by the name.
// A rule for the same payer before is stopped. Refused (no_payer) when
// the rail named no one.
func (m *Matcher) MakeRuleTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, x Explain, by string, now time.Time) (InRule, error) {
	if err := x.check(); err != nil {
		return InRule{}, err
	}
	name, account, err := m.payerOf(ctx, tx, tenant, entry)
	if err != nil {
		return InRule{}, err
	}
	accountKey, nameKey, err := m.keysOf(ctx, tx, tenant, name, account)
	if err != nil {
		return InRule{}, err
	}
	col, key := "by_account", accountKey
	if key == "" {
		col, key = "by_name", nameKey
	}
	if key == "" {
		return InRule{}, refuse("no_payer", "Taskiem was not told who paid this, so it cannot know their money next time. Say what it was without Always.")
	}
	sealedName, err := m.PII.SealTx(ctx, tx, tenant, "name", name)
	if err != nil {
		return InRule{}, err
	}
	payer := map[string]any{"name": sealedName}
	if d := moneylog.AccountDigits(account); d != "" && col == "by_account" {
		payer["last4"] = d[len(d)-4:]
	}
	if _, err := tx.Exec(ctx, `UPDATE money_in_rules SET stopped_at = $3, stopped_by = $4 WHERE tenant_id = $1 AND `+col+` = $2 AND stopped_at IS NULL`,
		tenant, key, now, by); err != nil {
		return InRule{}, err
	}
	id := uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO money_in_rules (id, tenant_id, reason, words, note, `+col+`, payer, created_by, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		id, tenant, x.Reason, x.Words, x.Note, key, payer, by, now); err != nil {
		return InRule{}, err
	}
	return m.RuleTx(ctx, tx, tenant, id)
}

const ruleCols = `r.id, r.reason, r.words, r.note, r.by_account IS NOT NULL, r.payer, r.created_by, r.created_at, r.stopped_at, COALESCE(r.stopped_by, ''),
	(SELECT count(*)::int FROM money_entry_reasons y WHERE y.tenant_id = r.tenant_id AND y.rule_id = r.id AND y.undoes IS NULL
	   AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = y.id))`

func (m *Matcher) scanRules(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, rows pgx.Rows) ([]InRule, error) {
	type raw struct {
		r     InRule
		payer map[string]any
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (raw, error) {
		var x raw
		var byAccount bool
		err := row.Scan(&x.r.ID, &x.r.Reason, &x.r.Words, &x.r.Note, &byAccount, &x.payer, &x.r.CreatedBy, &x.r.CreatedAt, &x.r.StoppedAt, &x.r.StoppedBy, &x.r.Times)
		x.r.By = "name"
		if byAccount {
			x.r.By = "account"
		}
		return x, err
	})
	if err != nil {
		return nil, err
	}
	out := make([]InRule, 0, len(list))
	seen := map[string]string{}
	name := func(actor string) string {
		if actor == "" {
			return ""
		}
		if n, ok := seen[actor]; ok {
			return n
		}
		seen[actor] = actorName(ctx, tx, tenant, actor)
		return seen[actor]
	}
	for _, x := range list {
		r := x.r
		r.WhatItWas = WhatItWas(r.Reason, r.Words, r.Note)
		r.Payer = pii.Erased
		if env, ok := x.payer["name"].(map[string]any); ok && m.PII != nil {
			v, err := m.PII.OpenTx(ctx, tx, tenant, env)
			if err != nil && !errors.Is(err, pii.ErrErased) {
				return nil, err
			}
			if s, ok := v.(string); ok {
				r.Payer = s
			}
		}
		if l4, ok := x.payer["last4"].(string); ok && l4 != "" {
			r.PayerAccount = "••" + l4
		}
		r.CreatedByName, r.StoppedByName = name(r.CreatedBy), name(r.StoppedBy)
		out = append(out, r)
	}
	return out, nil
}

// RuleTx is one rule.
func (m *Matcher) RuleTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (InRule, error) {
	rows, err := tx.Query(ctx, `SELECT `+ruleCols+` FROM money_in_rules r WHERE r.tenant_id = $1 AND r.id = $2`, tenant, id)
	if err != nil {
		return InRule{}, err
	}
	list, err := m.scanRules(ctx, tx, tenant, rows)
	if err != nil {
		return InRule{}, err
	}
	if len(list) == 0 {
		return InRule{}, fmt.Errorf("%w: no such rule", invoicing.ErrNotFound)
	}
	return list[0], nil
}

// RulesTx lists the business's payer rules, newest first: those still
// marking money, and the stopped ones too when stopped is set.
func (m *Matcher) RulesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, stopped bool) ([]InRule, error) {
	rows, err := tx.Query(ctx, `SELECT `+ruleCols+` FROM money_in_rules r WHERE r.tenant_id = $1 AND ($2 OR r.stopped_at IS NULL)
		ORDER BY r.created_at DESC, r.id LIMIT 200`, tenant, stopped)
	if err != nil {
		return nil, err
	}
	return m.scanRules(ctx, tx, tenant, rows)
}

// StopRuleTx stops a rule: money from the payer is no longer marked on its
// own (what it marked stays, each with its Undo). Refused (stopped) once
// stopped.
func (m *Matcher) StopRuleTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string, now time.Time) (InRule, error) {
	tag, err := tx.Exec(ctx, `UPDATE money_in_rules SET stopped_at = $3, stopped_by = $4 WHERE tenant_id = $1 AND id = $2 AND stopped_at IS NULL`, tenant, id, now, by)
	if err != nil {
		return InRule{}, err
	}
	r, err := m.RuleTx(ctx, tx, tenant, id)
	if err != nil {
		return r, err
	}
	if tag.RowsAffected() == 0 {
		return r, refuse("stopped", "this rule was stopped already")
	}
	return r, nil
}

// Word is one of the business's words for Other, hidden from the quick
// choices or not.
type Word struct {
	Words      string    `json:"words"`
	Uses       int       `json:"uses"`
	LastUsedAt time.Time `json:"last_used_at"`
	Hidden     bool      `json:"hidden"`
}

// AllWords lists the business's words for Other, hidden ones too, most
// used first.
func AllWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Word, error) {
	rows, err := tx.Query(ctx, `SELECT words, uses, last_used_at, hidden FROM money_in_words WHERE tenant_id = $1 AND uses > 0
		ORDER BY uses DESC, last_used_at DESC, folded LIMIT 200`, tenant)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Word])
	if list == nil {
		list = []Word{}
	}
	return list, err
}

// HideWords hides words from the quick choices, or shows them again; the
// words are told apart as quick choices are (case and spaces aside).
func HideWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, words string, hidden bool) (Word, error) {
	f := foldWords(words)
	if f == "" || utf8.RuneCountInString(f) > MaxWords {
		return Word{}, fmt.Errorf("%w: say which words", invoicing.ErrInvalid)
	}
	var w Word
	err := tx.QueryRow(ctx, `UPDATE money_in_words SET hidden = $3 WHERE tenant_id = $1 AND folded = $2 RETURNING words, uses, last_used_at, hidden`,
		tenant, f, hidden).Scan(&w.Words, &w.Uses, &w.LastUsedAt, &w.Hidden)
	if errors.Is(err, pgx.ErrNoRows) {
		return w, fmt.Errorf("%w: no such words", invoicing.ErrNotFound)
	}
	return w, err
}
