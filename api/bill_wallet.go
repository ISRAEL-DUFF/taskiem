package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// Pay from wallet on a linked supplier's bill, wallet to wallet
// (docs/spec/invoices-and-money-log.md §6.7, "Pay from wallet"; the
// drawing's phone 2). When both businesses hold Taskiem wallets in the
// same mode, and bills are paid from the buyer's wallet, the money goes
// from wallet to wallet at once and free:
//
//   - the route is chosen from the bill's supplier, through the link
//     (never by an account number): the supplier's own Taskiem wallet, and
//     the buyer's bills paid from the buyer's wallet (billRouteOf). Anything
//     else is the bank, as before, and the bill says so beforehand
//     (pay_now: route, fee, when it arrives, in words), so the PIN sheet
//     can tell the payer;
//   - the managed pay-linked-bill workflow, on the Taskiem wallet, gets its
//     own wallet branch (billWalletSteps: an approval, the pay_wallet
//     transfer, the outcome recorded), which the payer's own step-up
//     approves at once. No bank after a transfer that failed: the payer
//     was not shown a bank fee; the failure is told in words
//     (billWalletWords);
//   - the transfer's line of money in, in the supplier's money log
//     (walletTransferIn), counts it towards the supplier's invoice exactly,
//     in the same transaction (youPaysCountTx: receipts for both sides come
//     from the invoice's count); the bill's payment is marked counted and
//     the bill mirrored, so it reads paid on the buyer's side. Money that
//     lands after the invoice was paid is the buyer's credit with the
//     supplier, with a credit note.
//
// A transfer between wallets is final: nothing reverses it by itself.

const (
	// billWalletShape is the shape of the pay-linked-bill workflow that
	// can pay wallet to wallet (bill_pay_settings.shape).
	billWalletShape = 2
	// billWalletStep is the wallet branch's sign-off.
	billWalletStep = "approve_wallet"
	// billWalletRoute is trigger.body.route's test for the wallet branch.
	billWalletWhen = "=trigger.body.?route.orValue('bank') == 'wallet'"
)

// billWalletSteps adds the wallet to wallet branch to a pay-linked-bill
// definition on the Taskiem wallet: its trigger takes route and wallet_id
// (and no bank account for the wallet), the name check and the bank's
// steps are for the bank only, and the wallet's own steps are added after
// them. The approver's role, the payments connection and the wallet paid
// from are the bank branch's own.
func billWalletSteps(def map[string]any) error {
	inputs, _ := def["inputs"].(map[string]any)
	schema, _ := inputs["schema"].(map[string]any)
	props, _ := schema["properties"].(map[string]any)
	if props == nil {
		return fmt.Errorf("bills: the workflow takes no inputs")
	}
	props["route"] = map[string]any{"type": "string", "enum": []any{"bank", "wallet"}, "title": "How it goes"}
	props["wallet_id"] = map[string]any{"type": "string", "maxLength": 255, "title": "The supplier's Taskiem wallet"}
	if req, ok := schema["required"].([]any); ok {
		kept := req[:0]
		for _, x := range req {
			if x != "bank_code" && x != "account_number" {
				kept = append(kept, x)
			}
		}
		schema["required"] = kept
	}
	steps, _ := def["steps"].([]any)
	var role, conn, source any
	for _, st := range steps {
		m, _ := st.(map[string]any)
		switch m["id"] {
		case "check_name":
			m["when"] = "=trigger.body.?route.orValue('bank') != 'wallet'"
		case "approve_payment":
			cfg, _ := m["config"].(map[string]any)
			role = cfg["role"]
		case "pay_bill":
			conn = m["connection"]
			in, _ := m["input"].(map[string]any)
			source = in["source"]
		}
	}
	if role == nil || conn == nil {
		return fmt.Errorf("bills: the workflow has no sign-off or no payment")
	}
	record := func(id, name string, needs []any, when, status string) map[string]any {
		m := map[string]any{"id": id, "type": "connector", "name": name, "connector": "bills@1", "action": "finish_bill_payment",
			"input": map[string]any{"payment_id": "=trigger.body.payment_id", "status": status}}
		if needs != nil {
			m["needs"] = needs
		}
		if when != "" {
			m["when"] = when
		}
		return m
	}
	steps = append(steps,
		map[string]any{"id": billWalletStep, "type": "approval", "name": "Get the payment approved", "when": billWalletWhen,
			"config": map[string]any{"role": role, "count": 1, "timeout": "48h", "on_timeout": "reject",
				"subject": map[string]any{"supplier": "=trigger.body.supplier", "to": "Their Taskiem wallet",
					"amount_naira": "=double(trigger.body.amount_kobo) / 100.0", "invoice": "=trigger.body.reference"}}},
		map[string]any{"id": "pay_wallet", "type": "capability", "uses": "pay_wallet", "name": "Pay their Taskiem wallet", "connection": conn,
			"needs": []any{billWalletStep}, "when": "=steps." + billWalletStep + ".output.decision == 'approved'",
			"input": map[string]any{"amount_kobo": "=trigger.body.amount_kobo", "wallet_id": "=trigger.body.wallet_id",
				"narration": "=trigger.body.token", "source": source},
			"effect": map[string]any{"idempotency_seed": "='bill-wallet:' + trigger.body.payment_id"},
			"retry":  map[string]any{"max": 3, "backoff": "exponential", "initial": "5s", "max_delay": "1m", "max_duration": "10m"},
			// No bank after it: the payer was shown no bank fee.
			"on_error": map[string]any{"steps": []any{record("record_wallet_not_paid", "Record that their wallet was not paid", nil, "", "failed")}}},
		record("record_wallet", "Record that their wallet was paid", []any{"pay_wallet"}, "",
			"=steps.pay_wallet.output.status == 'settled' ? 'paid' : 'failed'"),
		record("record_wallet_rejected", "Record that nothing was paid", []any{billWalletStep},
			"=steps."+billWalletStep+".output.decision != 'approved'", "rejected"),
	)
	def["steps"] = steps
	return nil
}

// billRoute is how Pay from wallet pays a bill, told before paying (the
// bill's pay_now): wallet to wallet, or by bank.
type billRoute struct {
	// Route: wallet (to the supplier's Taskiem wallet: at once, free) or
	// bank (a transfer to the supplier's account: a bank fee, minutes).
	Route string `json:"route"`
	// Why, for the bank: supplier_no_wallet, not_from_wallet (bills are
	// paid from another payments account), other_mode, not_ready (paying
	// bills set up before wallet to wallet: set it up again).
	Why string `json:"why,omitempty"`
	// FeeKobo: 0 wallet to wallet; by bank, the fee quoted when the
	// payments account quotes one (else absent: "a small bank fee").
	FeeKobo *int64 `json:"fee_kobo,omitempty"`
	// Arrives: now (wallet to wallet) or minutes (by bank).
	Arrives string `json:"arrives"`
	// Note is what the sheet says of it, in words.
	Note string `json:"note"`
	// StepUp: how the caller confirms paying what is due at once, weakest
	// first (pin up to ₦100,000, fingerprint up to ₦500,000, passkey);
	// empty for one who sends it for approval.
	StepUp []string `json:"step_up"`
	// Approvers are the first names of those who approve it, for one who
	// sends it for approval.
	Approvers []string `json:"approvers,omitempty"`
	// wallet is the supplier's wallet's id, never shown.
	wallet string
}

// billRouteOf is how b is paid from Taskiem now, for tenant with st;
// fee asks the bank's fee (a call to the payments account).
func (s *Server) billRouteOf(ctx context.Context, tenant uuid.UUID, b links.Bill, st billPaySettings, fee bool) billRoute {
	why, wallet := s.billWalletWhy(ctx, tenant, b, st)
	if why == "" {
		zero := int64(0)
		return billRoute{Route: "wallet", FeeKobo: &zero, Arrives: "now", wallet: wallet, StepUp: []string{},
			Note: fmt.Sprintf("Wallet to wallet: %s gets it now. No fee.", b.SupplierName)}
	}
	out := billRoute{Route: "bank", Why: why, Arrives: "minutes", StepUp: []string{}}
	switch why {
	case "supplier_no_wallet":
		out.Note = b.SupplierName + " has no Taskiem wallet, so this goes by bank transfer."
	case "not_from_wallet":
		out.Note = "Your bills are paid from your payments account, not your Taskiem wallet, so this goes by bank transfer."
	case "other_mode":
		out.Note = b.SupplierName + "'s Taskiem wallet can't take a transfer from yours, so this goes by bank transfer."
	default:
		out.Note = "Paying bills was set up before wallet to wallet: set it up again to pay Taskiem wallets at once. This one goes by bank transfer."
	}
	if fee {
		out.FeeKobo = s.billBankFee(ctx, tenant, b, st)
	} else {
		out.FeeKobo = s.billFeeKept(tenant, b)
	}
	if out.FeeKobo != nil {
		out.Note += " Fee about " + invoicing.Naira(*out.FeeKobo) + " · arrives in a few minutes."
	} else {
		out.Note += " A small bank fee · arrives in a few minutes."
	}
	return out
}

// noWayFromWallet says a bill cannot be paid from Taskiem however it goes:
// its supplier has no wallet that yours can pay and gave no bank account.
func noWayFromWallet(b links.Bill, route billRoute) bool {
	return route.Route != "wallet" && (b.PayAccountNumber == "" || b.PayBankName == "")
}

// errNoWayFromWallet says so to who would pay it.
func errNoWayFromWallet(b links.Bill) error {
	ways := "Ask them for one, or pay them another way and say so on the bill."
	if b.PayLink != "" {
		ways = "Pay on their own page instead."
	}
	return refusePay(http.StatusConflict, "no_account", b.SupplierName+" has no Taskiem wallet and has not given your business an account number, so this bill can't be paid from your wallet. "+ways)
}

// dropNoWay takes paying from Taskiem off the ways of bills it cannot pay
// (noWayFromWallet), so nobody is asked to confirm one that would be
// refused. Read outside the bills' transaction: the supplier's wallet is
// in the supplier's own scope.
func (s *Server) dropNoWay(ctx context.Context, tenant uuid.UUID, bills ...*billWithWays) error {
	var st *billPaySettings
	for _, b := range bills {
		if !slices.Contains(b.WaysToPay, "taskiem") || b.PayAccountNumber != "" && b.PayBankName != "" {
			continue
		}
		if st == nil {
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				x, err := billPaySettingsTx(ctx, tx)
				if err != nil {
					return err
				}
				x, err = s.billPayAsUsed(ctx, tx, tenant, x)
				st = &x
				return err
			}); err != nil {
				return err
			}
		}
		if noWayFromWallet(b.Bill, s.billRouteOf(ctx, tenant, b.Bill, *st, false)) {
			b.WaysToPay = slices.DeleteFunc(b.WaysToPay, func(w string) bool { return w == "taskiem" || w == "wallet_now" || w == "wallet_approval" })
		}
	}
	return nil
}

// billWalletWhy says why b is not paid wallet to wallet ("" when it is,
// with the supplier's wallet): the supplier is found through the bill's
// link, active, and its own Taskiem wallet read on its side, by the
// server; the buyer's bills must be paid from the buyer's own wallet, in
// the same mode, with the workflow that can.
func (s *Server) billWalletWhy(ctx context.Context, tenant uuid.UUID, b links.Bill, st billPaySettings) (string, string) {
	type wallet struct{ id, mode string }
	read := func(t uuid.UUID) (wallet, error) {
		var w wallet
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, `SELECT wallet_id, mode FROM receive_money WHERE tenant_id = $1 AND environment = 'prod'`, t).Scan(&w.id, &w.mode)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		})
		return w, err
	}
	// The link read whole by its id: no statement of the buyer's names
	// the supplier outside the crossing functions.
	var linked bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var other uuid.UUID
		var state string
		err := tx.QueryRow(ctx, `SELECT business, state FROM taskiem_links_of() WHERE id = $1`, b.LinkID).Scan(&other, &state)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		linked = err == nil && other == b.Supplier && state == "active"
		return err
	}); err != nil {
		s.warn("bills: the bill's link", "bill", b.Reference, "err", err)
		return "supplier_no_wallet", ""
	}
	theirs, err := read(b.Supplier)
	if err != nil {
		s.warn("bills: the supplier's wallet", "bill", b.Reference, "err", err)
	}
	if !linked || err != nil || theirs.id == "" {
		return "supplier_no_wallet", ""
	}
	if st.Connection != secrets.PlatformName || st.FundingAccount == "" {
		return "not_from_wallet", ""
	}
	mine, err := read(tenant)
	if err != nil || mine.id != st.FundingAccount {
		return "not_from_wallet", ""
	}
	if mine.mode != theirs.mode || mine.id == theirs.id {
		return "other_mode", ""
	}
	if st.Shape < billWalletShape || st.Waiting || st.rejected {
		return "not_ready", ""
	}
	// The supplier's wallet known as theirs, so what is paid into it is
	// put on their books and counted towards the invoice (01512): kept
	// here too, whatever its bank's name.
	s.keepWalletAccount(ctx, b.Supplier)
	return "", theirs.id
}

// billFeeFor is how long a bill's bank fee quote is kept.
const billFeeFor = 10 * time.Minute

type billFeeQuote struct {
	kobo int64
	at   time.Time
}

func billFeeKey(tenant uuid.UUID, b links.Bill) string {
	return tenant.String() + "/" + b.ID.String() + "/" + strconv.FormatInt(b.DueKobo, 10)
}

// billFeeKept is the fee quoted for paying b by bank in the last ten
// minutes, for what is due on it now; nil when none was.
func (s *Server) billFeeKept(tenant uuid.UUID, b links.Bill) *int64 {
	v, ok := s.billFees.Load(billFeeKey(tenant, b))
	if !ok {
		return nil
	}
	q := v.(billFeeQuote)
	if time.Since(q.at) > billFeeFor {
		s.billFees.Delete(billFeeKey(tenant, b))
		return nil
	}
	k := q.kobo
	return &k
}

// billBankFee is the fee the business's payments account quotes for
// paying b by bank (one quoted in the last ten minutes for the same
// amount, else asked now and kept); nil when it quotes none, or not just
// now.
func (s *Server) billBankFee(ctx context.Context, tenant uuid.UUID, b links.Bill, st billPaySettings) *int64 {
	if kept := s.billFeeKept(tenant, b); kept != nil {
		return kept
	}
	fee := s.billBankFeeNow(ctx, tenant, b, st)
	if fee != nil {
		s.billFees.Store(billFeeKey(tenant, b), billFeeQuote{kobo: *fee, at: time.Now()})
	}
	return fee
}

func (s *Server) billBankFeeNow(ctx context.Context, tenant uuid.UUID, b links.Bill, st billPaySettings) *int64 {
	rails := s.accountRails()
	if rails == nil || b.PayBankName == "" || st.WorkflowID == nil {
		return nil
	}
	var rl invoicing.Rail
	if st.Connection == secrets.PlatformName {
		var err error
		if rl, err = rails.ResolveChannel(ctx, tenant, "iswallet/"+secrets.PlatformName, "pay_bank"); err != nil {
			return nil
		}
	} else {
		capable, err := rails.Capable(ctx, tenant, "pay_bank")
		if err != nil {
			return nil
		}
		i := slices.IndexFunc(capable, func(r invoicing.Rail) bool { return r.Connection == st.Connection })
		if i < 0 {
			return nil
		}
		rl = capable[i]
	}
	if !rl.Maps("quote_fee") {
		return nil
	}
	code, err := s.billBankCode(ctx, tenant, st.Connection, b.PayBankName)
	if err != nil {
		return nil
	}
	return s.payFeeQuote(ctx, tenant, rl, b.DueKobo, code)
}

// billStepUps are the ways to confirm paying amount at once, weakest
// first: the PIN up to its limit, the fingerprint up to its, the passkey.
func billStepUps(amount int64) []string {
	switch {
	case amount <= pinPayOneKobo:
		return []string{"pin", payStepUpFingerprint, "passkey"}
	case amount <= fpPayOneKobo:
		return []string{payStepUpFingerprint, "passkey"}
	}
	return []string{"passkey"}
}

// billFingerprintIn is the phone's signature of a bill's challenge
// (POST /v1/bills/{id}/pay-now/fingerprint).
type billFingerprintIn struct {
	KeyID     uuid.UUID `json:"key_id"`
	Challenge string    `json:"challenge"`
	Signature string    `json:"signature"`
}

// billPayStepUp checks the payer's step-up for paying amount of b at once,
// in the sheet: the PIN up to ₦100,000, the fingerprint up to ₦500,000,
// the passkey for any amount (never sent to Approvals). It answers the
// method that passed; on a refusal it has answered the request.
func (s *Server) billPayStepUp(w http.ResponseWriter, r *http.Request, b links.Bill, in billPayNowIn, amount int64) (string, bool) {
	switch {
	case in.Passkey != nil:
		method, ok := s.payPasskey(w, r, stepUpProof{Passkey: in.Passkey}, payOpConfirm, "bill:"+b.ID.String(), "Payments", "paying", nil)
		return method, ok
	case in.Fingerprint != nil:
		if err := s.billPayFingerprint(r, b, *in.Fingerprint, amount); err != nil {
			s.payFail(w, r, err)
			return "", false
		}
		return payStepUpFingerprint, true
	case in.PIN != "":
		if amount > pinPayOneKobo {
			s.payFail(w, r, refusePay(http.StatusForbidden, "pin_limit", "A PIN pays up to "+invoicing.Naira(pinPayOneKobo)+" at a time: confirm this one with your fingerprint or passkey."))
			return "", false
		}
		if err := s.billPayPin(r, b, in); err != nil {
			s.payFail(w, r, err)
			return "", false
		}
		return "pin", true
	}
	methods := billStepUps(amount)
	msg := "Enter your PIN to pay from your wallet."
	switch methods[0] {
	case payStepUpFingerprint:
		msg = "Over " + invoicing.Naira(pinPayOneKobo) + ": confirm with your fingerprint or passkey."
	case "passkey":
		msg = "Over " + invoicing.Naira(fpPayOneKobo) + ": confirm with your passkey."
	}
	code, status := "step_up", http.StatusForbidden
	if methods[0] == "pin" {
		code, status = "pin", http.StatusBadRequest
	}
	writeJSON(w, status, map[string]any{"error": msg, "code": code, "step_up": "required", "methods": methods,
		"operation": payOpConfirm, "target": "bill:" + b.ID.String()})
	return "", false
}

// billFingerprintWords are the words the phone signs for paying a bill:
// the bill, the amount and a one-use nonce.
func billFingerprintWords(bill uuid.UUID, amount int64, nonce []byte) string {
	return fpChallengePrefix + "\n" + bill.String() + "\n" + strconv.FormatInt(amount, 10) + "\n" + base64.RawURLEncoding.EncodeToString(nonce)
}

// billFingerprintChallenge is POST /v1/bills/{id}/pay-now/fingerprint
// {key_id, amount_kobo?}: the words for that key to sign to pay the bill
// (what is left, or the part asked) at once, good once for two minutes.
func (s *Server) billFingerprintChallenge(w http.ResponseWriter, r *http.Request) {
	var in struct {
		KeyID      uuid.UUID `json:"key_id"`
		AmountKobo int64     `json:"amount_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	if err := fingerprintPayer(p); err != nil {
		s.payFail(w, r, err)
		return
	}
	var b links.Bill
	var st billPaySettings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if st, err = billPaySettingsTx(ctx, tx); err != nil {
			return err
		}
		b, err = links.GetBillTx(ctx, tx, chi.URLParam(r, "id"))
		return err
	}); err != nil {
		s.fail(w, r, billErr(err))
		return
	}
	if !mayPayBillNow(p, st) {
		s.payFail(w, r, refusePay(http.StatusForbidden, "not_allowed", "You send this for approval: Ask to pay from wallet."))
		return
	}
	amount := in.AmountKobo
	if amount == 0 {
		amount = b.DueKobo
	}
	if amount > fpPayOneKobo {
		s.payFail(w, r, refusePay(http.StatusForbidden, "fingerprint_limit", "Over your fingerprint's limit of "+invoicing.Naira(fpPayOneKobo)+" a payment: use your passkey for this one."))
		return
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		s.fail(w, r, err)
		return
	}
	words := billFingerprintWords(b.ID, amount, nonce)
	hash := sha256.Sum256([]byte(words))
	var ok bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pay_key_challenge($1, $2, $3, $4, $5::interval)`, p.UserID, in.KeyID, b.ID, hash[:], fpChallengeTTL.String()).Scan(&ok); err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		s.payFail(w, r, errNoFingerprint)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenge": words, "expires_in": int(fpChallengeTTL.Seconds()), "limit_kobo": int64(fpPayOneKobo)})
}

// billPayFingerprint checks the phone's signature of b's challenge, for
// amount: fingerprint_limit over its limit, fingerprint_expired for a
// challenge that is not this bill's, amount's and key's, or was used or is
// old, fingerprint_wrong for a signature that does not check.
func (s *Server) billPayFingerprint(r *http.Request, b links.Bill, in billFingerprintIn, amount int64) error {
	ctx := r.Context()
	p := principalFrom(ctx)
	if err := fingerprintPayer(p); err != nil {
		return err
	}
	if in.KeyID == uuid.Nil || in.Challenge == "" || in.Signature == "" {
		return refusePay(http.StatusBadRequest, "fingerprint_wrong", "key_id, challenge and signature are needed.")
	}
	if amount > fpPayOneKobo {
		return refusePay(http.StatusForbidden, "fingerprint_limit", "Over your fingerprint's limit of "+invoicing.Naira(fpPayOneKobo)+" a payment: use your passkey for this one.")
	}
	hash := sha256.Sum256([]byte(in.Challenge))
	var der []byte
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pay_key_take($1, $2, $3, $4)`, p.UserID, in.KeyID, b.ID, hash[:]).Scan(&der); err != nil {
		return err
	}
	if der == nil || !strings.HasPrefix(in.Challenge, fpChallengePrefix+"\n"+b.ID.String()+"\n"+strconv.FormatInt(amount, 10)+"\n") {
		return refusePay(http.StatusForbidden, "fingerprint_expired", "That fingerprint check was for another moment: try again.")
	}
	if !fingerprintSigned(der, in.Challenge, in.Signature) {
		if err := s.tx(r, func(tx pgx.Tx) error {
			return auditTx(r, tx, "bill.pay_now.fingerprint.fail", b.Reference, map[string]any{"key": in.KeyID, "via": p.AuthMethod})
		}); err != nil {
			return err
		}
		return refusePay(http.StatusForbidden, "fingerprint_wrong", "Your phone's fingerprint check did not match: try again, or use your passkey or PIN.")
	}
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_pay_key_used($1, $2)`, p.UserID, in.KeyID)
	return err
}

// billVoteStepUp is the approval's step-up for the payer's method.
func billVoteStepUp(method string) string {
	switch method {
	case "passkey":
		return runtime.StepUpPasskey
	case payStepUpFingerprint:
		return payStepUpFingerprint
	}
	return runtime.StepUpWhatsAppPIN
}

// billPayAwait waits, up to BillPayNowSync, for payment to end (wallet to
// wallet: the transfer made and recorded), and answers it as it stands,
// with why it failed in words.
func (s *Server) billPayAwait(ctx context.Context, tenant, payment uuid.UUID) (links.BillPayment, error) {
	wait := s.BillPayNowSync
	if wait <= 0 {
		wait = 6 * time.Second
	}
	deadline := time.Now().Add(wait)
	for {
		var pay links.BillPayment
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			if pay, err = links.GetPaymentTx(ctx, tx, payment); err != nil {
				return err
			}
			return billFailedWordsTx(ctx, tx, &pay)
		})
		if err != nil || pay.Status != "pending" || time.Now().After(deadline) {
			return pay, err
		}
		select {
		case <-ctx.Done():
			return pay, nil
		case <-time.After(150 * time.Millisecond):
		}
	}
}

// billFailedWordsTx keeps, on a wallet to wallet payment that failed, why
// in the payer's words, read from its transfer's failure: the wallet's
// limit (iswallet's LIMIT_EXCEEDED, or its tier's cap), too little in it,
// or not just now. Never a word of the bank: nothing was sent by bank.
func billFailedWordsTx(ctx context.Context, tx pgx.Tx, pay *links.BillPayment) error {
	if pay.Status != "failed" || pay.Route != "wallet" || pay.Reason != "" || pay.RunID == nil {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT payload FROM run_events WHERE run_id = $1 AND type = 'StepFailed' AND step_id = 'pay_wallet' ORDER BY seq`, *pay.RunID)
	if err != nil {
		return err
	}
	payloads, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return err
	}
	words := billWalletWords("", pay.SupplierName)
	for _, raw := range payloads {
		var e struct {
			Error struct {
				Message string `json:"message"`
				Code    string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		words = billWalletWords(e.Error.Code+" "+e.Error.Message, pay.SupplierName)
	}
	pay.Reason = words
	return links.SetPaymentReasonTx(ctx, tx, pay.ID, words)
}

// billWalletWords say why a transfer to a supplier's wallet failed, from
// the wallet's own words.
func billWalletWords(failure, supplier string) string {
	switch {
	case strings.Contains(failure, "LIMIT_EXCEEDED"), strings.Contains(failure, "TIER"), strings.Contains(strings.ToLower(failure), "limit"):
		return "Your wallet can't send this much at once; pay by transfer instead. Nothing left your wallet."
	case strings.Contains(failure, "INSUFFICIENT_FUNDS"):
		return "Your wallet does not hold enough for this: add money, or pay by transfer instead. Nothing left your wallet."
	}
	return supplier + "'s Taskiem wallet could not be paid just now. Nothing left your wallet: try again, or pay by transfer instead."
}

// billPaysOnLine is the payment of a bill that payer's transfer paid,
// wallet to wallet, when one did: its line in the supplier's money log
// counts it towards the supplier's invoice (walletTransferIn).
func (s *Server) billPaysOnLine(ctx context.Context, payer uuid.UUID, transfer string) (*links.WalletPayment, error) {
	var out *links.WalletPayment
	err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
		var err error
		out, err = links.WalletPaymentByTransferTx(ctx, tx, transfer)
		return err
	})
	return out, err
}

// billPaysRow is a bill's payment wallet to wallet as youPaysCountTx
// counts it: the supplier's invoice, by its id, counted exactly.
func billPaysRow(bp links.WalletPayment) youPaysRow {
	return youPaysRow{kind: "invoice", reference: bp.Invoice.String(), business: &bp.Supplier, amount: bp.Payment.AmountKobo,
		why: "paid from " + "the buyer's Taskiem wallet, bill payment " + bp.Payment.Token}
}

// billPaysSettled, once the supplier counted a bill's payment wallet to
// wallet (or kept it as credit, the invoice paid already), marks it
// counted on the buyer's side and brings the bill's figures back from the
// invoice, so the bill reads paid at once.
func (s *Server) billPaysSettled(ctx context.Context, payer uuid.UUID, bp links.WalletPayment) {
	if err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error { return links.MarkPairedTx(ctx, tx, bp.Payment.ID) }); err != nil {
		s.warn("bills: marking a wallet payment counted", "payment", bp.Payment.ID, "err", err)
	}
	if _, err := s.mirrorInvoice(ctx, bp.Supplier, bp.Invoice); err != nil {
		s.warn("bills: the bill after a wallet payment", "payment", bp.Payment.ID, "err", err)
	}
}

// billPaysWallets says whether the business's Taskiem wallet can pay
// another Taskiem wallet (its rail maps pay_wallet).
func (s *Server) billPaysWallets(ctx context.Context, tenant uuid.UUID) bool {
	rails := s.accountRails()
	if rails == nil {
		return false
	}
	rl, err := rails.ResolveChannel(ctx, tenant, "iswallet/"+secrets.PlatformName, "pay_wallet")
	return err == nil && rl.Maps("pay_wallet")
}
