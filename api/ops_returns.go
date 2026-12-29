package api

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/lookback"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Money in a wallet nobody holds, and money left in a closed account's
// (docs/operator-console.md#money-to-send-back). Staff ask iswallet, on
// Taskiem's own key, whose wallet it is and what became of it. Then either
// it is recorded for the one who does hold it, which moves nothing, or two
// of them send it back: to who paid it, as iswallet says, or to a bank
// account in the name of the person whose wallet it was. Staff see a bank
// and the last four digits, never an account number.

const opsReturnSeal = "wallet-return"

// moneyLook is what was found of an alarm's money.
type moneyLook struct {
	// Whose wallet it is: business, person, closed_person, closed_business
	// or nobody.
	Whose    string     `json:"whose"`
	Business *uuid.UUID `json:"business"`
	Name     string     `json:"business_name"`
	// HoldsKobo is what can leave the wallet now: only of one nobody holds.
	HoldsKobo *int64 `json:"holds_kobo"`
	// Can is what staff may do: record, return, pay_person or nothing.
	Can string `json:"can"`
	// To is where a return goes ("GTBank ••6789"), and AmountKobo how much
	// arrives there, after the bank's fee.
	To         string `json:"to"`
	AmountKobo int64  `json:"amount_kobo"`
	Says       string `json:"says"`

	alarm    moneywatch.Alarm
	wallet   string
	mode     string
	holder   string // the name on the wallet
	tenant   uuid.UUID
	toTenant uuid.UUID
	toWallet string
	code     string
	bank     string
	number   string
}

type walletHolder struct {
	Tenant               uuid.UUID
	Kind, Status, Name   string
	Wallet, Mode, Holder string
}

// opsWalletHolder is who holds or held a wallet, or a tenant's; nil for none.
func (s *Server) opsWalletHolder(ctx context.Context, wallet *string, tenant *uuid.UUID) (*walletHolder, error) {
	var h walletHolder
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT tenant_id, kind, status, name, wallet_id, mode, holder FROM taskiem_ops_wallet_holder($1, $2)`, wallet, tenant).
			Scan(&h.Tenant, &h.Kind, &h.Status, &h.Name, &h.Wallet, &h.Mode, &h.Holder)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &h, err
}

// ownKeyAction runs one of iswallet's actions on a wallet of Taskiem's client
// that no connection holds, with Taskiem's own key kept to that wallet.
func (s *Server) ownKeyAction(ctx context.Context, wallet, mode, action string, in map[string]any, key string, attempt int, first time.Time) (map[string]any, error) {
	reg, err := s.Registry.For(ctx, "")
	if err != nil {
		return nil, err
	}
	c, ok := connectorByID(reg, receiveConnector)
	if !ok || c.Actions[action] == nil || s.Vault == nil {
		return nil, errNoBanks
	}
	creds := s.platformKeys(mode)
	if creds["api_key"] == "" {
		return nil, errNoBanks
	}
	if wallet != "" {
		creds["wallet_ids"] = wallet
	}
	return s.runActionAgain(ctx, uuid.Nil, c, creds, action, in, key, attempt, first)
}

// lookMoney asks iswallet and Taskiem's records about an alarm's money.
func (s *Server) lookMoney(ctx context.Context, id uuid.UUID) (*moneyLook, error) {
	x := &moneyLook{Can: "nothing"}
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, kind, ref, tenant_id, amount_kobo, detail, raised_at FROM taskiem_ops_money_alarm($1)`, id)
		if err != nil {
			return err
		}
		x.alarm, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[moneywatch.Alarm])
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, refuse("someone closed this alarm already")
	}
	if err != nil {
		return nil, err
	}
	if err := s.returnGoing(ctx, id); err != nil {
		return nil, err
	}
	a := x.alarm
	if a.Kind != moneywatch.NoOwner && a.Kind != moneywatch.ClosedWallet {
		return nil, refuse("a payment to Taskiem is sent back from its own page, in Payments to Taskiem")
	}
	if x.wallet = a.Detail["wallet"]; x.wallet == "" {
		return nil, refuse("the alarm does not say which wallet: ask iswallet, with its reference")
	}
	h, err := s.opsWalletHolder(ctx, &x.wallet, nil)
	if err != nil {
		return nil, err
	}
	x.mode, x.Whose = "live", "nobody"
	if h != nil {
		x.mode, x.holder, x.tenant = h.Mode, h.Holder, h.Tenant
		x.Whose = map[bool]string{true: "person", false: "business"}[h.Kind == "personal"]
		if h.Status == "deleted" {
			x.Whose = "closed_" + x.Whose
		} else if x.Whose == "business" {
			x.Business, x.Name = &h.Tenant, h.Name
		}
	}
	if x.Whose == "business" || x.Whose == "person" {
		if a.Kind == moneywatch.ClosedWallet {
			x.Says = "The account is open again, and the wallet is its owner's"
			return x, nil
		}
		x.Can = "record"
		x.Says = "It is a person's own wallet, and they hold it"
		if x.Whose == "business" {
			x.Says = "It is the wallet of " + h.Name
		}
		return x, nil
	}

	out, err := s.ownKeyAction(ctx, x.wallet, x.mode, "get_balance", map[string]any{"wallet_id": x.wallet}, "", 1, time.Time{})
	if errors.Is(err, connector.ErrNotFound) {
		return nil, refuse("iswallet has no such wallet under Taskiem's key: ask them, with the wallet's id")
	}
	if err != nil {
		s.Logger.Warn("ops: asking what a wallet nobody holds has", "code", iswallet.ErrorCode(err), "err", err)
		return nil, refuse("iswallet did not answer just now: try again in a minute")
	}
	holds := availableKobo(out)
	x.HoldsKobo = &holds
	fee := s.payoutFeeKobo()
	switch {
	case holds == 0:
		x.Says = "Nothing is in the wallet now"
	case a.Kind == moneywatch.ClosedWallet:
		if x.Whose != "closed_person" || len(nameWords(x.holder)) == 0 {
			x.Says = "Taskiem no longer knows in whose name the wallet is, so it cannot check a bank account against it: iswallet pays it out"
			return x, nil
		}
		if holds <= fee {
			x.Says = "What is in it does not cover the bank's fee for sending it"
			return x, nil
		}
		// What others paid in since it closed is not the person's.
		open, err := moneywatch.Open(ctx, s.Store.Pool)
		if err != nil {
			return nil, err
		}
		for _, o := range open {
			if o.Kind == moneywatch.NoOwner && o.Detail["wallet"] == x.wallet {
				x.Says = "Money others paid in after it closed is in it too, with an alarm of its own: deal with that first"
				return x, nil
			}
		}
		x.Can, x.AmountKobo = "pay_person", holds-fee
		x.Says = "What is left is the person's. Ask them for a bank account in their own name"
	case strings.HasPrefix(a.Ref, "transfer:"):
		return x, s.lookTransfer(ctx, x, holds)
	default:
		return x, s.lookDeposit(ctx, x, holds, fee)
	}
	return x, nil
}

// returnGoing refuses while money for an alarm is on its way back.
func (s *Server) returnGoing(ctx context.Context, alarm uuid.UUID) error {
	list, err := s.opsReturns(ctx)
	if err != nil {
		return err
	}
	// One that arrived closes its alarm by itself, and by hand if that failed.
	if x, ok := list[alarm]; ok && x.State != "failed" && x.State != "paid" {
		return refuse("the money is on its way back: wait until it says how it ended")
	}
	return nil
}

// walletHeld is that payments out of a wallet are on hold: its own holder's,
// though they closed their account, or everyone's.
func (s *Server) walletHeld(ctx context.Context, tenant uuid.UUID) (held *payouts.Held, err error) {
	err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		held, err = payouts.Check(ctx, tx, tenant, true)
		return err
	})
	return held, err
}

func availableKobo(out map[string]any) int64 {
	bs, _ := out["balances"].([]any)
	for _, b := range bs {
		if m, _ := b.(map[string]any); m != nil && (m["currency"] == "NGN" || m["currency"] == "") {
			n, _ := koboOK(m["available"])
			return max(n, 0)
		}
	}
	return 0
}

// lookTransfer: it came from another Taskiem wallet, and goes back there.
func (s *Server) lookTransfer(ctx context.Context, x *moneyLook, holds int64) error {
	from, err := uuid.Parse(x.alarm.Detail["from_tenant"])
	if err != nil || x.alarm.AmountKobo == nil {
		x.Says = "Taskiem's records do not say which wallet it came from: ask iswallet"
		return nil //nolint:nilerr // said on the page
	}
	h, err := s.opsWalletHolder(ctx, nil, &from)
	switch {
	case err != nil:
		return err
	case h == nil || h.Status == "deleted" || h.Mode != x.mode || h.Wallet == x.wallet:
		x.Says = "The wallet it came from is closed too: ask iswallet"
	case holds < *x.alarm.AmountKobo:
		x.Says = "The wallet no longer holds that much: some of it went already"
	default:
		x.Can, x.AmountKobo, x.toTenant, x.toWallet = "return", *x.alarm.AmountKobo, h.Tenant, h.Wallet
		x.To = "the Taskiem wallet it came from"
		x.Says = "It came from another Taskiem wallet, and can go back there"
	}
	return nil
}

// lookDeposit: it came from a bank account, which iswallet's list of the
// wallet's payments names.
func (s *Server) lookDeposit(ctx context.Context, x *moneyLook, holds, fee int64) error {
	_, id, _ := strings.Cut(x.alarm.Ref, ":")
	out, err := s.ownKeyAction(ctx, x.wallet, x.mode, "list_transactions", map[string]any{"wallet_id": x.wallet,
		"from": x.alarm.At.Add(-7 * 24 * time.Hour).UTC().Format(time.RFC3339)}, "", 1, time.Time{})
	if err != nil {
		s.Logger.Warn("ops: listing a wallet nobody holds", "code", iswallet.ErrorCode(err), "err", err)
		return refuse("iswallet did not answer just now: try again in a minute")
	}
	list, _ := out["transactions"].([]any)
	var from map[string]any
	var amount int64
	for _, t := range list {
		m, _ := t.(map[string]any)
		if m == nil || id == "" || m["txn_id"] != id && m["provider_reference"] != id {
			continue
		}
		from, _ = m["counterparty"].(map[string]any)
		if amount, _ = koboOK(m["amount_credited"]); amount == 0 {
			amount, _ = koboOK(m["amount"])
		}
		break
	}
	if from == nil {
		x.Says = "iswallet's list of the wallet's payments does not have it: ask them, with its reference"
		return nil
	}
	str := func(k string) string { v, _ := from[k].(string); return strings.TrimSpace(v) }
	x.number, x.bank, x.code = str("account_number"), str("bank_name"), str("bank_code")
	if x.code == "" && x.bank != "" {
		if x.code, err = s.opsBankCode(ctx, x.mode, x.bank); err != nil {
			return err
		}
	}
	if len(x.number) != 10 || x.code == "" {
		x.Says = "iswallet does not say which bank account it came from: ask them to send it back"
		return nil
	}
	// Each pays its own fee, so one does not use up another's.
	if amount = min(amount, holds) - fee; amount <= 0 {
		x.Says = "What is in it does not cover the bank's fee for sending it"
		return nil
	}
	x.Can, x.AmountKobo, x.To = "return", amount, bankLast4(x.bank, x.number)
	x.Says = "It came from a bank account, and can go back there"
	return nil
}

func bankLast4(bank, number string) string {
	if bank == "" {
		bank = "A bank"
	}
	return bank + " ••" + number[len(number)-4:]
}

func (s *Server) opsBanks(ctx context.Context, mode string) ([]map[string]any, error) {
	out, err := s.ownKeyAction(ctx, "", mode, "list_banks", map[string]any{}, "", 1, time.Time{})
	if err != nil {
		return nil, refuse("iswallet did not give its list of banks just now: try again in a minute")
	}
	list, _ := out["banks"].([]any)
	banks := make([]map[string]any, 0, len(list))
	for _, b := range list {
		if m, _ := b.(map[string]any); m != nil {
			banks = append(banks, m)
		}
	}
	return banks, nil
}

func (s *Server) opsBankCode(ctx context.Context, mode, name string) (string, error) {
	banks, err := s.opsBanks(ctx, mode)
	if err != nil {
		return "", err
	}
	code, _ := links.BankCode(banks, name)
	return code, nil
}

// opsMoneyLook is POST /money/alarms/{id}/look. It changes nothing.
func (s *Server) opsMoneyLook(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "alarm")
	if !ok {
		return
	}
	x, err := s.lookMoney(r.Context(), id)
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	if err := ops.Audit(r.Context(), s.Store.Pool, operatorFrom(r.Context()).Actor(), "money.look", id.String(), map[string]any{"kind": x.alarm.Kind, "whose": x.Whose, "tenant": x.Business}); err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"found": x}
	if x.Can == "pay_person" {
		banks, err := s.opsBanks(r.Context(), x.mode)
		if err != nil {
			s.opsDataFail(w, r, err)
			return
		}
		type bank struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		list := []bank{}
		for _, b := range banks {
			c, _ := b["code"].(string)
			n, _ := b["name"].(string)
			if c != "" && n != "" {
				list = append(list, bank{c, n})
			}
		}
		out["banks"] = list
	}
	writeJSON(w, http.StatusOK, out)
}

// opsMoneyRecord records money that came in for the wallet's own holder,
// whom Taskiem did not find when it came. It moves nothing.
func (s *Server) opsMoneyRecord(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "alarm")
	if !ok {
		return
	}
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.money.record", id.String()) {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	x, err := s.lookMoney(ctx, id)
	if err == nil && x.Can != "record" {
		err = refuse("nobody holds the wallet, so there is nobody to record it for")
	}
	if err == nil {
		err = s.recordMoney(ctx, x)
	}
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(x.tenant); err != nil {
			return err
		}
		detail := map[string]any{"reason": reason, "ref": x.alarm.Ref, "amount_kobo": x.alarm.AmountKobo}
		if err := tenantAudit(r, tx, x.tenant, actor, "money.recorded", x.alarm.Ref, detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "money.record", id.String(), map[string]any{"reason": reason, "tenant": x.Business})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := moneywatch.Close(ctx, s.Store.Pool, id, "Recorded for the wallet's owner: "+reason, actor); err != nil && !errors.Is(err, moneywatch.ErrNoAlarm) {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (s *Server) recordMoney(ctx context.Context, x *moneyLook) error {
	missing := refuse("it could not be recorded: iswallet's list for this wallet does not have it, or the business has no connection for it any more. Tell an engineer")
	if transfer, ok := strings.CutPrefix(x.alarm.Ref, "transfer:"); ok {
		payer, err := uuid.Parse(x.alarm.Detail["from_tenant"])
		if err != nil {
			return missing
		}
		if err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE wallet_transfers_in SET done_at = NULL, outcome = NULL, tries = 0, next_at = now()
				WHERE tenant_id = $1 AND transfer_id = $2 AND outcome = 'dropped'`, payer, transfer)
			return err
		}); err != nil {
			return err
		}
		if _, err := s.walletTransfersInOf(ctx, payer); err != nil {
			return err
		}
	} else {
		looker := s.looker()
		if looker == nil {
			return refuse("payments are not read back on this Taskiem")
		}
		if _, err := looker.ReadBack(ctx, lookback.Target{Tenant: x.tenant, Channel: moneylog.WalletChannel, Account: x.wallet}, x.alarm.At.Add(-7*24*time.Hour)); err != nil && !errors.Is(err, lookback.ErrMore) {
			s.Logger.Warn("ops: reading a wallet back for money with no owner", "tenant", x.tenant, "err", err)
			return refuse("iswallet did not answer for the whole time, so nothing was recorded: try again, or tell an engineer if it goes on")
		}
	}
	_, ref, _ := strings.Cut(x.alarm.Ref, ":")
	var there bool
	if err := s.tenantTx(ctx, x.tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND direction = 'in' AND (reference = $2 OR reference = $3 OR position($2 in entry_key) > 0))`,
			x.tenant, ref, x.alarm.Ref).Scan(&there)
	}); err != nil {
		return err
	}
	if !there {
		return missing
	}
	return nil
}

// moneyReturn is what a request to send money back says besides which alarm.
type moneyReturn struct {
	ID         uuid.UUID `json:"return"`
	AmountKobo int64     `json:"amount_kobo"`
	To         string    `json:"to"`
	Name       string    `json:"account_name,omitempty"`
	Closed     bool      `json:"closed_account"`
	// Holder is whose wallet it was; nil's for one Taskiem has no record of.
	Holder uuid.UUID `json:"holder"`
	Wallet string    `json:"wallet"`
}

// numberFrozen is that staff froze this bank account (ops_frozen.go).
func (s *Server) numberFrozen(ctx context.Context, number string) (frozen bool, err error) {
	err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		held, err := s.PayAccounts.Check(ctx, tx, []string{number})
		frozen = held != nil
		return err
	})
	return frozen, err
}

// walletTaken is that a wallet nobody held has its owner again: the money in
// it is theirs.
func (s *Server) walletTaken(ctx context.Context, wallet string) (bool, error) {
	h, err := s.opsWalletHolder(ctx, &wallet, nil)
	return h != nil && h.Status != "deleted", err
}

func (s *Server) returnHeld(ctx context.Context, holder uuid.UUID) error {
	held, err := s.walletHeld(ctx, holder)
	switch {
	case err != nil:
		return err
	case held != nil && held.Everyone:
		return refuse("payments out are on hold for everyone: turn them back on first")
	case held != nil:
		return refuse("payments out of this wallet are on hold: take the hold off first")
	}
	return nil
}

// opsMoneyReturn sends it back. It cannot be undone.
var opsMoneyReturn = opsRequestKind{title: "Send money back", ask: ops.MoneyAlarms, approve: ops.MoneyAlarms, forGood: true,
	// Whose account it is stays out of the record, which is kept for good.
	logged: func(detail json.RawMessage) any {
		var d moneyReturn
		_ = json.Unmarshal(detail, &d)
		d.Name = ""
		return d
	},
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		ctx := r.Context()
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, fmt.Errorf("%w: money to send back is named by its alarm", errBadRequest)
		}
		var in struct {
			BankCode string `json:"bank_code"`
			Number   string `json:"account_number"`
		}
		if len(detail) > 0 {
			if err := json.Unmarshal(detail, &in); err != nil {
				return "", "", nil, fmt.Errorf("%w: the detail cannot be read", errBadRequest)
			}
		}
		// Before it takes the place of the one that waits.
		waiting, err := ops.Requests(ctx, s.Store.Pool, true)
		if err != nil {
			return "", "", nil, err
		}
		for _, q := range waiting {
			if q.Kind == "money.return" && q.Target == id.String() {
				return "", "", nil, refuse("sending this back waits in Requests already")
			}
		}
		x, err := s.lookMoney(ctx, id)
		if err != nil {
			return "", "", nil, err
		}
		out := moneyReturn{AmountKobo: x.AmountKobo, Closed: x.Can == "pay_person"}
		switch x.Can {
		case "return":
		case "pay_person":
			x.code, x.number = strings.TrimSpace(in.BankCode), strings.TrimSpace(in.Number)
			if x.code == "" || len(x.number) != 10 || strings.Trim(x.number, "0123456789") != "" {
				return "", "", nil, refuse("choose the person's bank, and give the 10 digits of their account number")
			}
			banks, err := s.opsBanks(ctx, x.mode)
			if err != nil {
				return "", "", nil, err
			}
			for _, b := range banks {
				if b["code"] == x.code {
					x.bank, _ = b["name"].(string)
				}
			}
			if x.bank == "" {
				return "", "", nil, refuse("iswallet does not list that bank")
			}
			x.To = bankLast4(x.bank, x.number)
		default:
			return "", "", nil, refuse("%s", x.Says)
		}
		if err := s.returnHeld(ctx, x.tenant); err != nil {
			return "", "", nil, err
		}
		out.Holder, out.Wallet = x.tenant, x.wallet
		var sealed, kms, last4 *string
		if x.number != "" {
			ans, err := s.ownKeyAction(ctx, "", x.mode, "name_enquiry", map[string]any{"bank_code": x.code, "account_number": x.number}, "", 1, time.Time{})
			switch {
			case err != nil && noSuchAccount(err):
				return "", "", nil, refuse("the bank found no such account")
			case err != nil:
				return "", "", nil, refuse("the bank did not say whose account it is just now: try again in a minute")
			}
			if out.Name, _ = ans["account_name"].(string); strings.TrimSpace(out.Name) == "" {
				return "", "", nil, refuse("the bank gave no name for that account")
			}
			if out.Closed && !samePerson(out.Name, x.holder) {
				return "", "", nil, refuse("the bank says that account is in another name: it can only go to an account of the person whose wallet it was")
			}
			if frozen, err := s.numberFrozen(ctx, x.number); err != nil {
				return "", "", nil, err
			} else if frozen {
				return "", "", nil, refuse("that bank account is frozen: Taskiem pays nothing to it")
			}
			raw, err := json.Marshal(map[string]string{"code": x.code, "number": x.number})
			if err != nil {
				return "", "", nil, err
			}
			ct, key, err := s.Vault.SealPlatform(ctx, opsReturnSeal, raw)
			if err != nil {
				return "", "", nil, err
			}
			ct = base64.StdEncoding.EncodeToString([]byte(ct))
			l := x.number[6:]
			sealed, kms, last4 = &ct, &key, &l
		}
		how, toTenant, toWallet, bank, name := "bank", (*uuid.UUID)(nil), (*string)(nil), &x.bank, &out.Name
		if x.toWallet != "" {
			how, toTenant, toWallet, bank, name = "wallet", &x.toTenant, &x.toWallet, nil, nil
		}
		if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT taskiem_ops_wallet_return_ask($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				id, x.wallet, how, toTenant, toWallet, bank, last4, name, sealed, kms, x.AmountKobo, operatorFrom(ctx).Actor()).Scan(&out.ID)
		}); err != nil {
			return "", "", nil, err
		}
		out.To = x.To
		return id.String(), invoicing.Naira(x.AmountKobo) + " to " + x.To, out, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		var d moneyReturn
		if err := json.Unmarshal(q.Detail, &d); err != nil {
			return nil, err
		}
		if err := s.returnHeld(r.Context(), d.Holder); err != nil {
			return nil, err
		}
		if taken, err := s.walletTaken(r.Context(), d.Wallet); err != nil {
			return nil, err
		} else if taken {
			return nil, refuse("the wallet has its owner again, so the money is theirs: refuse this, and look the alarm up again")
		}
		actor := operatorFrom(r.Context()).Actor()
		var goes bool
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_wallet_return_go($1, $2)`, d.ID, actor).Scan(&goes); err != nil {
			return nil, err
		}
		if !goes {
			return nil, refuse("someone closed the alarm, or it was asked for again: refuse this one")
		}
		if err := ops.AuditTx(r.Context(), tx, actor, "money.return", q.Target, map[string]any{"return": d.ID, "amount_kobo": d.AmountKobo, "to": d.To, "reason": q.Reason, "asked_by": q.AskedBy}); err != nil {
			return nil, err
		}
		return func(out map[string]any) {
			out["returns"] = true
			s.background(r.Context(), "sending money back", func(ctx context.Context) {
				if err := s.SendReturns(ctx); err != nil {
					s.Logger.Warn("ops: sending money back", "err", err)
				}
			})
		}, nil
	}}

// returnUnknownFor is how long iswallet's records are asked how a return
// ended before what someone there says may end it.
const returnUnknownFor = 24 * time.Hour

// opsMoneyReturned ends a return whose end iswallet's records never say, as
// someone there told staff: it arrived, or it did not and may be sent again.
var opsMoneyReturned = opsRequestKind{title: "Say how money sent back ended", ask: ops.MoneyAlarms, approve: ops.MoneyAlarms, forGood: true,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		var in moneyReturned
		id, err := uuid.Parse(target)
		if err != nil || json.Unmarshal(detail, &in) != nil || in.Told != StuckPaid && in.Told != StuckNotPaid {
			return "", "", nil, fmt.Errorf("%w: name the alarm, and say what iswallet told you: %s or %s", errBadRequest, StuckPaid, StuckNotPaid)
		}
		// Its records may say by now.
		if err := s.SendReturns(r.Context()); err != nil {
			return "", "", nil, err
		}
		list, err := s.opsReturns(r.Context())
		if err != nil {
			return "", "", nil, err
		}
		x, ok := list[id]
		if !ok || !x.Told {
			return "", "", nil, refuse("nothing sent back for this alarm waits for more than a day to hear how it ended")
		}
		in.ID, in.AmountKobo = x.ID, x.AmountKobo
		return id.String(), invoicing.Naira(x.AmountKobo) + " sent back", in, nil
	},
	do: func(_ *Server, r *http.Request, tx pgx.Tx, _ func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		var d moneyReturned
		if err := json.Unmarshal(q.Detail, &d); err != nil {
			return nil, err
		}
		var ended bool
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_wallet_return_settle($1, $2)`, d.ID, d.Told == StuckPaid).Scan(&ended); err != nil {
			return nil, err
		}
		if !ended {
			return nil, refuse("iswallet's records said how it ended meanwhile: refuse this one")
		}
		return nil, ops.AuditTx(r.Context(), tx, operatorFrom(r.Context()).Actor(), "money.returned", q.Target,
			map[string]any{"return": d.ID, "amount_kobo": d.AmountKobo, "told": d.Told, "reason": q.Reason, "asked_by": q.AskedBy})
	}}

type moneyReturned struct {
	ID         uuid.UUID `json:"return"`
	AmountKobo int64     `json:"amount_kobo"`
	Told       string    `json:"told"`
}

// samePerson is whether a bank's name for an account is the holder's: two
// of their names, or their only one. One name shared is too common a thing.
func samePerson(bank, holder string) bool {
	b, n := nameWords(bank), 0
	words := nameWords(holder)
	for w := range words {
		if b[w] {
			n++
		}
	}
	return n >= min(2, len(words)) && n > 0
}

type walletReturn struct {
	ID, Alarm             uuid.UUID
	From, How             string
	ToTenant              *uuid.UUID
	ToWallet, Bank, Last4 *string
	Name, Sealed, KMS     *string
	AmountKobo            int64
	State                 string
	Provider              *string
	First                 *time.Time
	Tries                 int
	By                    *string
}

// Why one waits, or does not go.
var (
	errReturnHeld   = errors.New("payments out are on hold")
	errReturnFrozen = errors.New("the bank account it goes to is frozen")
	errReturnTaken  = errors.New("the wallet has its owner again")
)

// SendReturns sends what two of the staff said yes to, and asks after what
// is with the bank. Each is sent under one key, so it leaves once however
// often it is tried.
func (s *Server) SendReturns(ctx context.Context) error {
	var due []walletReturn
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT * FROM taskiem_wallet_returns_due(20)`)
		if err != nil {
			return err
		}
		due, err = pgx.CollectRows(rows, pgx.RowToStructByPos[walletReturn])
		return err
	}); err != nil {
		return err
	}
	var errs []error
	for _, x := range due {
		state, provider, err := s.sendReturn(ctx, x)
		if state == "paid" {
			if err = s.returnPaid(ctx, x, provider); err != nil {
				state = x.State // written again next time: the same line
			}
		}
		var code *string
		if err != nil {
			c := "OTHER"
			switch {
			case errors.Is(err, errReturnHeld):
				c = "ON_HOLD"
			case errors.Is(err, errReturnFrozen):
				c = "ACCOUNT_FROZEN"
			case errors.Is(err, errReturnTaken):
				c = "WALLET_TAKEN"
			}
			if k := iswallet.ErrorCode(err); k != "" {
				c = k
			}
			code = &c
			s.Logger.Warn("ops: money sent back", "return", x.ID, "state", state, "code", c, "err", err)
		}
		// One that did not go is on the alarm, and tried again: the job itself
		// goes on.
		errs = append(errs, platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT taskiem_wallet_return_went($1, $2, NULLIF($3, ''), $4)`, x.ID, state, provider, code)
			return err
		}))
		if state == "paid" {
			errs = append(errs, s.returnDone(ctx, x))
		}
	}
	return errors.Join(errs...)
}

// sendReturn answers the state it is in now, and iswallet's id for it. An
// error with the state as it was is one to try again.
func (s *Server) sendReturn(ctx context.Context, x walletReturn) (state, provider string, err error) {
	h, err := s.opsWalletHolder(ctx, &x.From, nil)
	if err != nil {
		return x.State, "", err
	}
	mode, holder := "live", uuid.Nil
	if h != nil {
		mode, holder = h.Mode, h.Tenant
	}
	if x.State == "paid" { // it arrived, and its alarm did not close
		return x.State, cmp.Or(deref(x.Provider), "return:"+x.ID.String()), nil
	}
	if x.State == "sent" {
		out, err := s.ownKeyAction(ctx, x.From, mode, "get_payout", map[string]any{"outflow_id": deref(x.Provider)}, "", 1, time.Time{})
		if err != nil {
			return x.State, "", err
		}
		return outflowState(out), "", nil
	}
	action, in := "transfer", map[string]any{"from_wallet_id": x.From, "to_wallet_id": deref(x.ToWallet), "amount": x.AmountKobo, "narration": "Money sent back by Taskiem"}
	if x.How == "bank" {
		var to struct {
			Code   string `json:"code"`
			Number string `json:"number"`
		}
		ct, err := base64.StdEncoding.DecodeString(deref(x.Sealed))
		if err != nil {
			return x.State, "", err
		}
		raw, err := s.Vault.OpenPlatform(ctx, opsReturnSeal, deref(x.KMS), string(ct))
		if err != nil {
			return x.State, "", err
		}
		if err := json.Unmarshal(raw, &to); err != nil {
			return x.State, "", err
		}
		action, in = "payout", map[string]any{"wallet_id": x.From, "amount": x.AmountKobo, "bank_code": to.Code, "account_number": to.Number, "account_name": deref(x.Name),
			"narration": "Money sent back by Taskiem"}
	}
	key, err := connector.DefaultKeySpec.Key(effects.KeyInput{TenantID: uuid.Nil.String(), Seed: "wallet-return:" + x.ID.String(), StepID: action})
	if err != nil {
		return x.State, "", err
	}
	// Something may stop it since two agreed. One that may have gone already
	// is looked up then, and not sent again.
	if stop, err := s.returnStopped(ctx, x, h, holder, in); err != nil {
		return x.State, "", err
	} else if stop != nil {
		if x.First != nil {
			out, err := s.ownKeyAction(ctx, x.From, mode, "find_request", in, key, 1, time.Time{})
			if err == nil {
				state, id := x.answer(out)
				return state, id, nil
			}
			// "No record" is not believed of one sent a moment ago.
			if !errors.Is(err, connector.ErrNotFound) || time.Since(*x.First) < 10*time.Minute {
				return x.State, "", errors.Join(stop, err)
			}
		}
		if errors.Is(stop, errReturnHeld) {
			return x.State, "", stop // it goes once the hold is lifted
		}
		return "failed", "", stop
	}
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_wallet_return_sending($1)`, x.ID)
		return err
	}); err != nil {
		return x.State, "", err
	}
	// Sent before: iswallet is asked what became of that before it is sent
	// again, so a refusal now is of one that never went.
	var first time.Time
	if x.First != nil {
		first = x.First.Add(-iswallet.ReplayWindow)
	}
	out, err := s.ownKeyAction(ctx, x.From, mode, action, in, key, x.Tries+1, first)
	if err != nil {
		if effects.Classify(err) == effects.KindFatal {
			return "failed", "", err
		}
		return x.State, "", err
	}
	state, provider = x.answer(out)
	return state, provider, nil
}

// answer is how iswallet says it went, and its id for it.
func (x walletReturn) answer(out map[string]any) (state, provider string) {
	if x.How == "wallet" {
		id, _ := out["transfer_id"].(string)
		if out["status"] == "failed" || out["status"] == "reversed" {
			return "failed", id
		}
		return "paid", id
	}
	id, _ := out["outflow_id"].(string)
	return outflowState(out), id
}

// returnStopped is why it must not be sent now, nil when nothing stops it.
func (s *Server) returnStopped(ctx context.Context, x walletReturn, h *walletHolder, holder uuid.UUID, in map[string]any) (stop, err error) {
	if h != nil && h.Status != "deleted" {
		return errReturnTaken, nil
	}
	if number, _ := in["account_number"].(string); number != "" {
		if frozen, err := s.numberFrozen(ctx, number); err != nil || frozen {
			return errReturnFrozen, err
		}
	}
	held, err := s.walletHeld(ctx, holder)
	if err != nil || held == nil {
		return nil, err
	}
	return errReturnHeld, nil
}

// outflowState reads a bank payout's status as the connector's own mapping does.
func outflowState(out map[string]any) string {
	switch out["status"] {
	case "confirmed":
		return "paid"
	case "failed", "reversed":
		return "failed"
	}
	return "sent"
}

// returnPaid writes the line of money that went back to a Taskiem wallet,
// which iswallet tells nobody of.
func (s *Server) returnPaid(ctx context.Context, x walletReturn, transfer string) error {
	if x.How != "wallet" || x.ToTenant == nil {
		return nil
	}
	if transfer == "" {
		return errors.New("iswallet gave the transfer no id")
	}
	now := time.Now()
	return s.tenantTx(ctx, *x.ToTenant, func(tx pgx.Tx) error {
		_, _, err := s.moneyLog().RecordTx(ctx, tx, *x.ToTenant, moneylog.WalletTransferIn(runtime.WalletTransferChannel, transfer, x.AmountKobo, "Taskiem, money sent back", "", &now))
		return err
	})
}

// returnDone closes the alarm of money that arrived.
func (s *Server) returnDone(ctx context.Context, x walletReturn) error {
	to := "the Taskiem wallet it came from"
	if x.How == "bank" {
		to = bankLast4(deref(x.Bank), "000000"+deref(x.Last4))
	}
	err := moneywatch.Close(ctx, s.Store.Pool, x.Alarm, "Sent back: "+invoicing.Naira(x.AmountKobo)+" to "+to+".", deref(x.By))
	if errors.Is(err, moneywatch.ErrNoAlarm) {
		return nil
	}
	return err
}

// opsReturn is a return as staff see it.
type opsReturn struct {
	Alarm      uuid.UUID `json:"-"`
	ID         uuid.UUID `json:"id"`
	How        string    `json:"how"`
	Bank       *string   `json:"bank"`
	Last4      *string   `json:"last4"`
	Name       *string   `json:"account_name"`
	AmountKobo int64     `json:"amount_kobo"`
	State      string    `json:"state"`
	Error      *string   `json:"error"`
	AskedBy    string    `json:"asked_by"`
	ApprovedBy *string   `json:"approved_by"`
	At         time.Time `json:"at"`
	// WentAt is when it was first sent; Told, that it was a day ago, so staff
	// may say what iswallet told them (opsMoneyReturned).
	WentAt *time.Time `json:"-"`
	Told   bool       `json:"told" db:"-"`
}

func (s *Server) opsReturns(ctx context.Context) (map[uuid.UUID]opsReturn, error) {
	out := map[uuid.UUID]opsReturn{}
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		list, err := opsRows[opsReturn](ctx, tx, `SELECT * FROM taskiem_ops_wallet_returns()`)
		for _, x := range list {
			x.Told = (x.State == "sending" || x.State == "sent") && x.WentAt != nil && time.Since(*x.WentAt) > returnUnknownFor
			out[x.Alarm] = x
		}
		return err
	})
	return out, err
}
