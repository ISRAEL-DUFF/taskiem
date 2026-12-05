package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/templates"
)

// The wallet on You (docs/spec/personal-money.md §5, phase 1): a person
// opens a Taskiem wallet of their own, with their email and BVN, in their
// money space (money_space.go); sees its balance, its own account number
// and its tier; withdraws to their own bank account only; reads its
// movements and a statement in their name; and keeps a daily limit of
// their own. Every route is under /v1/me/ and runs as the owner of the
// person's money space, from their own session or a business one.
//
//   - Opening: a verified phone, and a second proof on a new device
//     (refuseUnproved), first. The email and BVN go to iswallet once, with
//     the person's names, for a wallet of owner type client_end_user and
//     owner_ref person:<id>; neither is kept in Taskiem. Then its
//     permanent account number, in the person's name.
//   - Withdraw: only to "Your bank account" (PUT /v1/me/payout-account
//     with a bank_code: the bank named it). Confirmed with the PIN (the
//     same caps as paying, across You and every business: ₦100,000 a time,
//     ₦200,000 a day) or a passkey. It runs the withdraw-to-bank template
//     made for the person, with no approval step: there is no one else.
//     The wallet's tier and the person's own daily limit hold.

// youWithdrawOp is the passkey step-up a withdrawal on You is confirmed for.
const youWithdrawOp = "you.withdraw"

// tierLimits are what a wallet's tier lets it move (iswallet's tiers; a
// new wallet is TIER_1: ₦50,000 a payment and a day).
type tierLimits struct {
	PaymentKobo int64  `json:"payment_kobo"`
	DayKobo     int64  `json:"day_kobo"`
	Words       string `json:"words"`
}

var walletTiers = map[string]tierLimits{
	"TIER_1": {PaymentKobo: 50_000_00, DayKobo: 50_000_00, Words: "Up to ₦50,000 a payment and ₦50,000 a day."},
}

// tierOf is iswallet's tier as it names it: TIER_1, from 1 or "tier_1".
func tierOf(v any) string {
	switch x := v.(type) {
	case float64:
		return fmt.Sprintf("TIER_%d", int64(x))
	case int:
		return fmt.Sprintf("TIER_%d", x)
	case int64:
		return fmt.Sprintf("TIER_%d", x)
	case json.Number:
		return "TIER_" + x.String()
	case string:
		t := strings.ToUpper(strings.TrimSpace(x))
		if _, err := strconv.Atoi(t); err == nil {
			return "TIER_" + t
		}
		if len(t) > 20 {
			t = t[:20]
		}
		return t
	}
	return ""
}

func (s *Server) youMoneyRoutes(r chi.Router) {
	r.Get("/me/wallet", s.getYouWallet)
	r.Post("/me/wallet", s.openYouWallet)
	r.Get("/me/wallet/banks", s.youWalletBanks)
	r.Post("/me/wallet/step-up/options", s.youStepUpOptions)
	r.Post("/me/wallet/withdraw", s.asYou(false, s.youWithdraw))
	r.Get("/me/transactions", s.asYou(false, s.youTransactions))
	r.Get("/me/transactions/{id}", s.asYou(false, s.getMoneyEntry))
	r.Get("/me/statement", s.asYou(false, s.youStatement))
	r.Get("/me/pay-limit", s.getYouPayLimit)
	r.Put("/me/pay-limit", s.asYou(false, s.putYouPayLimit))
}

// youWalletView is GET /v1/me/wallet.
type youWalletView struct {
	// Available: this Taskiem can open wallets now.
	Available bool `json:"available"`
	// Wallet is the person's, null before it is opened.
	Wallet *youWallet `json:"wallet"`
	// Asks is what opening asks for (email, bvn), and Why why each.
	Asks []string          `json:"asks"`
	Why  map[string]string `json:"why"`
	// WithdrawTo is "Your bank account" (null without one); withdrawals
	// need it checked by the bank.
	WithdrawTo *youBankAccount `json:"withdraw_to"`
	// PayLimitKobo is the person's own daily limit, null for none.
	PayLimitKobo *int64 `json:"pay_limit_kobo"`
}

// youWallet is an open wallet.
type youWallet struct {
	// BalanceKobo is what it holds now, from iswallet; null when it did not
	// say (BalanceProblem says so).
	BalanceKobo    *int64 `json:"balance_kobo"`
	BalanceProblem string `json:"balance_problem,omitempty"`
	// The account number to add money to (null while iswallet has not
	// issued it: AccountProblem says why).
	AccountNumber  *string     `json:"account_number"`
	BankName       string      `json:"bank_name"`
	AccountName    string      `json:"account_name"`
	AccountProblem string      `json:"account_problem,omitempty"`
	Tier           string      `json:"tier"`
	Limits         *tierLimits `json:"limits"`
	OpenedAt       time.Time   `json:"opened_at"`
}

// youBankAccount is "Your bank account" as the wallet shows it.
type youBankAccount struct {
	Bank          string `json:"bank"`
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	Checked       bool   `json:"checked"`
}

var youWalletWhy = map[string]string{
	"email": "Your wallet is opened in your name with your email: the bank writes to you there.",
	"bvn":   "Every Nigerian bank account needs a BVN. It goes to the bank once to open your wallet; Taskiem does not keep it.",
}

func (s *Server) getYouWallet(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		writeErr(w, http.StatusForbidden, "this is for a person signed in to their own account")
		return
	}
	out, err := s.youWalletOf(r.Context(), p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// youWalletOf is the person's wallet view: what opening asks, or the
// wallet with its balance now.
func (s *Server) youWalletOf(ctx context.Context, person uuid.UUID) (youWalletView, error) {
	out := youWalletView{Available: s.receiveMode() != "", Asks: []string{"email", "bvn"}, Why: youWalletWhy}
	var bank *payoutAccount
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var err error
		bank, err = s.payoutAccountTx(ctx, tx, person)
		return err
	}); err != nil {
		return out, err
	}
	if bank != nil {
		out.WithdrawTo = &youBankAccount{Bank: bank.Bank, BankCode: bank.BankCode, AccountNumber: bank.AccountNumber, AccountName: bank.AccountName, Checked: bank.checked}
	}
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil || space == uuid.Nil {
		return out, err
	}
	s.keepMoneySpaceName(ctx, person, space)
	var m *receiveMoney
	var tier *string
	var opened time.Time
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT pay_limit_kobo FROM money_spaces WHERE tenant_id = $1`, space).Scan(&out.PayLimitKobo); err != nil {
			return err
		}
		var err error
		if m, err = loadReceiveMoney(ctx, tx, space); err != nil || m == nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT tier, created_at FROM receive_money WHERE tenant_id = $1`, space).Scan(&tier, &opened)
	}); err != nil || m == nil {
		return out, err
	}
	out.Asks = []string{}
	wl := &youWallet{AccountNumber: m.AccountNumber, BankName: deref(m.BankName), AccountName: deref(m.AccountName), AccountProblem: deref(m.AccountProblem),
		Tier: deref(tier), OpenedAt: opened}
	if l, ok := walletTiers[wl.Tier]; ok {
		wl.Limits = &l
	}
	if n, ok := s.receiveBalance(ctx, space); ok {
		wl.BalanceKobo = &n
	} else {
		wl.BalanceProblem = "The bank did not say what your wallet holds just now. Try again in a minute."
	}
	out.Wallet = wl
	return out, nil
}

// errNoBanks is a Taskiem that holds no iswallet client of its own: it
// cannot ask banks.
var errNoBanks = errors.New("no bank lookups here")

// platformCall runs one of iswallet's actions that names no wallet (the
// banks, a name enquiry) with Taskiem's own client, for a person who may
// have no wallet yet.
func (s *Server) platformCall(ctx context.Context, person uuid.UUID, action, purpose string, in map[string]any) (map[string]any, error) {
	mode := s.receiveMode()
	if mode == "" {
		return nil, errNoBanks
	}
	reg, err := s.Registry.For(ctx, "")
	if err != nil {
		return nil, err
	}
	c, ok := connectorByID(reg, receiveConnector)
	if !ok || c.Actions[action] == nil {
		return nil, errNoBanks
	}
	// One person's lookups take no more than a business's share of
	// Taskiem's key at iswallet.
	if !s.limiter("you-banks:"+person.String(), time.Minute/receiveCallsPerMinute, receiveCallsPerMinute).Allow() {
		return nil, refusePay(http.StatusTooManyRequests, "slow_down", "Too many tries just now: try again in a minute.")
	}
	keys, _ := s.Vault.Platform.For(receiveConnector, mode)
	creds := map[string]string{}
	for k, v := range keys {
		if k != "shared_client" {
			creds[k] = v
		}
	}
	return s.runAction(ctx, uuid.Nil, c, withMode(creds, mode), action, purpose, in, "")
}

// bankNameOf is the name a bank gives an account (a name enquiry):
// errNoBanks where Taskiem cannot ask, a 400 refusal for no such account,
// a 502 one when the bank does not answer.
func (s *Server) bankNameOf(ctx context.Context, bankCode, number string) (string, error) {
	person := uuid.Nil
	if p := principalFrom(ctx); p != nil {
		person = p.UserID
	}
	out, err := s.platformCall(ctx, person, "name_enquiry", "you.name_enquiry", map[string]any{"bank_code": bankCode, "account_number": number})
	var pr payRefused
	switch {
	case errors.Is(err, errNoBanks), errors.As(err, &pr):
		return "", err
	case err != nil && effects.Classify(err) == effects.KindFatal:
		return "", refusePay(http.StatusBadRequest, "no_such_account", "The bank found no such account: check the bank and the number.")
	case err != nil:
		return "", refusePay(http.StatusBadGateway, "provider", "The bank did not answer just now. Try again in a minute.")
	}
	name, _ := out["account_name"].(string)
	if name = strings.TrimSpace(name); name == "" {
		return "", refusePay(http.StatusBadRequest, "no_such_account", "The bank gave no name for that account: check the bank and the number.")
	}
	return name, nil
}

// youWalletBanks is GET /v1/me/wallet/banks: the banks "Your bank
// account" can be at, for its bank_code.
func (s *Server) youWalletBanks(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		writeErr(w, http.StatusForbidden, "this is for a person signed in to their own account")
		return
	}
	out, err := s.platformCall(r.Context(), p.UserID, "list_banks", "you.banks", map[string]any{})
	var pr payRefused
	switch {
	case errors.Is(err, errNoBanks):
		s.payFail(w, r, refusePay(http.StatusConflict, "not_available", "Taskiem wallets are not available here yet."))
		return
	case errors.As(err, &pr):
		s.payFail(w, r, err)
		return
	case err != nil:
		s.payFail(w, r, refusePay(http.StatusBadGateway, "provider", "The list of banks did not come just now. Try again in a minute."))
		return
	}
	banks, _ := out["banks"].([]any)
	if banks == nil {
		banks = []any{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"banks": banks})
}

type youOpenReq struct {
	Email string `json:"email"`
	BVN   string `json:"bvn"`
}

// openYouWallet is POST /v1/me/wallet {email, bvn}: the person's wallet,
// opened once, in their money space (made now if need be), with its own
// account number. 400 for an email or BVN that cannot be; 409
// phone_needed (no verified phone), wallet_open (it is open already),
// not_available (Taskiem cannot open wallets here); 401
// second_proof_required on a new device. Asked again while iswallet has
// not issued the number, it asks for the number again (200).
func (s *Server) openYouWallet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := youPerson(r)
	if !ok {
		writeErr(w, http.StatusForbidden, "this is for a person signed in to their own account")
		return
	}
	var req youOpenReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Email, req.BVN = strings.TrimSpace(req.Email), strings.TrimSpace(req.BVN)
	switch {
	case len(req.Email) < 3 || len(req.Email) > 254 || !strings.Contains(req.Email, "@") || strings.ContainsAny(req.Email, " \t\r\n"):
		s.payFail(w, r, refusePay(http.StatusBadRequest, "email", "Give your email, like ada@example.com."))
		return
	case len(req.BVN) != 11 || strings.Trim(req.BVN, "0123456789") != "":
		s.payFail(w, r, refusePay(http.StatusBadRequest, "bvn", "A BVN is 11 digits: dial *565*0# to see yours."))
		return
	}
	if phone, _ := s.phoneOf(ctx, p.UserID).(string); phone == "" {
		s.payFail(w, r, refusePay(http.StatusConflict, "phone_needed", "Add your phone number first: a wallet needs a phone that is yours."))
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	mode := s.receiveMode()
	if mode == "" {
		s.payFail(w, r, refusePay(http.StatusConflict, "not_available", "Taskiem wallets are not available here yet."))
		return
	}
	reg, err := s.Registry.For(ctx, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, ok := connectorByID(reg, receiveConnector)
	if !ok || c.Actions["create_wallet"] == nil || c.Actions["issue_virtual_account"] == nil {
		s.payFail(w, r, refusePay(http.StatusConflict, "not_available", "Taskiem wallets are not available here yet."))
		return
	}
	var name string
	if err := db.InPersonTx(ctx, s.Store.Pool, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	space, err := s.moneySpace(ctx, p.UserID, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.keepMoneySpaceName(ctx, p.UserID, space)
	r = r.WithContext(context.WithValue(ctx, ctxKey{}, youPrincipal(p, space)))
	ctx = r.Context()
	var have *receiveMoney
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		var err error
		have, err = loadReceiveMoney(ctx, tx, space)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if have != nil && have.AccountNumber != nil {
		s.payFail(w, r, refusePay(http.StatusConflict, "wallet_open", "Your Taskiem wallet is open already."))
		return
	}
	if have == nil {
		if err := s.makeYouWallet(r, c, mode, name, req); err != nil {
			s.payFail(w, r, err)
			return
		}
	}
	// Its own number, in the person's name: asked for now, and again on a
	// later press if iswallet could not issue it.
	if err := s.issueAccountNumber(ctx, space, c, moneySpaceName(name), false); err != nil {
		s.payFail(w, r, err)
		return
	}
	out, err := s.youWalletOf(ctx, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusCreated
	if have != nil {
		status = http.StatusOK
	}
	writeJSON(w, status, out)
}

// personNames splits a person's name into iswallet's first and last
// names: the first word, and the rest (the first again for one word).
func personNames(name string) (string, string) {
	f := strings.Fields(name)
	switch len(f) {
	case 0:
		return "", ""
	case 1:
		return f[0], f[0]
	}
	return f[0], strings.Join(f[1:], " ")
}

// makeYouWallet creates the person's wallet at iswallet under Taskiem's
// client and records its connection and row in their money space, in one
// transaction. The email and BVN are sent and kept nowhere.
func (s *Server) makeYouWallet(r *http.Request, c *connector.Connector, mode, name string, req youOpenReq) error {
	ctx := r.Context()
	p := principalFrom(ctx)
	spec := c.Manifest.Actions["create_wallet"]
	keySpec := connector.DefaultKeySpec
	if spec.Idempotency != nil {
		keySpec = *spec.Idempotency
	}
	// The same request again (a lost answer) is the same wallet; a
	// corrected email or BVN a new request (iswallet keeps one wallet per
	// owner_ref regardless).
	asked := sha256.Sum256([]byte(strings.ToLower(req.Email) + "\x00" + req.BVN))
	key, err := keySpec.Key(effects.KeyInput{TenantID: p.TenantID.String(), Seed: "you-wallet:" + p.UserID.String() + ":" + hex.EncodeToString(asked[:8]), StepID: "create_wallet"})
	if err != nil {
		return err
	}
	keys, _ := s.Vault.Platform.For(receiveConnector, mode)
	creds := map[string]string{}
	for k, v := range keys {
		if k != "shared_client" {
			creds[k] = v
		}
	}
	first, last := personNames(name)
	in := map[string]any{"owner_type": "client_end_user", "owner_ref": "person:" + p.UserID.String(), "currency": "NGN",
		"email": req.Email, "bvn": req.BVN, "first_name": first, "last_name": last}
	out, err := s.runAction(ctx, p.TenantID, c, withMode(creds, mode), "create_wallet", "you.create_wallet", in, key)
	if err != nil {
		if effects.Classify(err) == effects.KindFatal {
			return refusePay(http.StatusBadRequest, "not_opened", "The bank did not open your wallet: "+plainConnectorError(err))
		}
		return refusePay(http.StatusBadGateway, "provider", "The bank did not answer whether it opened your wallet; asking again is safe.")
	}
	wallet, _ := out["wallet_id"].(string)
	if wallet == "" {
		return refusePay(http.StatusBadGateway, "provider", "The bank answered without a wallet; asking again is safe.")
	}
	tier := tierOf(out["tier"])
	return s.tx(r, func(tx pgx.Tx) error {
		// Two presses at once: the second finds the first's wallet.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('receive-money:' || $1::text))`, p.TenantID); err != nil {
			return err
		}
		var done bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM receive_money WHERE tenant_id = $1)`, p.TenantID).Scan(&done); err != nil || done {
			return err
		}
		id, err := s.Vault.CreatePlatformConnectionTx(ctx, tx, p.TenantID, "prod", receiveConnector, secrets.PlatformName, mode, wallet,
			map[string]string{"wallet_ids": wallet}, p.Actor())
		if err != nil {
			return err
		}
		// Random, so nobody can guess it and claim it first.
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO receive_money (tenant_id, connection_id, mode, wallet_id, owner_type, account_reference, created_by, tier)
			VALUES ($1, $2, $3, $4, 'client_end_user', $5, $6, NULLIF($7, ''))`, p.TenantID, id, mode, wallet, "you_"+hex.EncodeToString(b), p.Actor(), tier); err != nil {
			return err
		}
		// Its credits are read back (the look-back) if a webhook is lost.
		if _, err := tx.Exec(ctx, `INSERT INTO money_lookbacks (tenant_id, channel, account) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, p.TenantID, receiveChannel, wallet); err != nil {
			return err
		}
		return auditTx(r, tx, "you.wallet.open", receiveChannel, map[string]any{"mode": mode, "wallet_id": wallet, "tier": tier, "request_id": out["request_id"]})
	})
}

// --- withdrawing ---

// youScope binds a withdrawal's passkey to the person.
func youScope(person uuid.UUID) string { return stepUpScope(youWithdrawOp, "person:"+person.String()) }

// youStepUpOptions is POST /v1/me/wallet/step-up/options: a passkey
// challenge for a withdrawal on You (operation you.withdraw). 409
// no_passkey without one.
func (s *Server) youStepUpOptions(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		writeErr(w, http.StatusForbidden, "this is for a person signed in to their own account")
		return
	}
	if !s.passkeysOn(w) {
		return
	}
	if !s.limiter("challenge:"+limitIP(r), time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many requests")
		return
	}
	var ids [][]byte
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_passkey_ids($1)`, p.UserID).Scan(&ids); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(ids) == 0 {
		s.payFail(w, r, refusePay(http.StatusConflict, "no_passkey", "You have no passkey: confirm with your PIN, or add a passkey under Account."))
		return
	}
	ch, err := s.issueChallenge(r.Context(), "step_up", &p.UserID, youScope(p.UserID))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	allow := make([]any, len(ids))
	for i, c := range ids {
		allow[i] = map[string]any{"type": "public-key", "id": b64.EncodeToString(c)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge": b64.EncodeToString(ch), "rpId": s.WebAuthn.RPID, "allowCredentials": allow, "userVerification": "required", "timeout": 60000}})
}

// youSpentTodayTx is what left the money space by the person's hand
// today (Lagos's day): withdrawals whose runs did not fail.
func youSpentTodayTx(ctx context.Context, tx pgx.Tx) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT COALESCE(sum(s.amount_kobo), 0)::bigint FROM money_space_spends s LEFT JOIN runs r ON r.id = s.run_id
		WHERE s.at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'
		  AND (r.status IS NULL OR r.status NOT IN ('failed', 'cancelled'))`).Scan(&n)
	return n, err
}

// youLimitsFit refuses an amount over the wallet's tier or the person's
// own daily limit, given what left today.
func youLimitsFit(amount, today int64, tier string, own *int64) error {
	if l, ok := walletTiers[tier]; ok {
		if amount > l.PaymentKobo {
			return refusePay(http.StatusConflict, "tier_limit", "Your wallet moves at most "+invoicing.Naira(l.PaymentKobo)+" at a time for now.")
		}
		if today+amount > l.DayKobo {
			return refusePay(http.StatusConflict, "tier_limit", fmt.Sprintf("Your wallet moves at most %s a day for now (%s left today).", invoicing.Naira(l.DayKobo), invoicing.Naira(max(l.DayKobo-today, 0))))
		}
	}
	if own != nil && today+amount > *own {
		return refusePay(http.StatusConflict, "over_daily_limit", fmt.Sprintf("Over your own limit of %s a day (%s left today). Change it under Settings, Daily limit.",
			invoicing.Naira(*own), invoicing.Naira(max(*own-today, 0))))
	}
	return nil
}

// youPinFits refuses an amount the PIN may not confirm: ₦100,000 a time
// and ₦200,000 a day, counting what the PIN paid in every business.
func youPinFits(amount, pinToday int64) (int64, error) {
	left := min(int64(pinPayOneKobo), pinPayDayKobo-pinToday)
	if amount > pinPayOneKobo {
		return left, refusePay(http.StatusForbidden, "pin_limit", "Over your PIN's limit of "+invoicing.Naira(pinPayOneKobo)+" a time: use your passkey for this one.")
	}
	if amount > left {
		return left, refusePay(http.StatusForbidden, "pin_limit", "Over your PIN's limit of "+invoicing.Naira(pinPayDayKobo)+" a day ("+invoicing.Naira(max(left, 0))+
			" left today): use your passkey for this one.")
	}
	return left, nil
}

// youWithdrawProof holds a withdrawal to the person's PIN (within its
// caps) or a passkey asked for you.withdraw. With neither it answers 403
// step_up required with the ways the person has and the PIN's limit now.
// It returns how it was confirmed, or false once it answered.
func (s *Server) youWithdrawProof(w http.ResponseWriter, r *http.Request, req withdrawReq) (string, bool) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if req.TOTP != "" {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "pin_or_passkey", "Confirm with your PIN or your passkey."))
		return "", false
	}
	if req.Passkey != nil {
		if _, err := s.verifyPasskey(ctx, *req.Passkey, "step_up", &p.UserID, youScope(p.UserID)); err != nil {
			if passkeyRefused(err) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "that passkey response is not valid for this; try again", "step_up": "passkey"})
				return "", false
			}
			s.fail(w, r, err)
			return "", false
		}
		return "passkey", true
	}
	var pinToday int64
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pin_paid_today($1)`, p.UserID).Scan(&pinToday); err != nil {
		s.fail(w, r, err)
		return "", false
	}
	if req.PIN != "" {
		if _, err := youPinFits(req.AmountKobo, pinToday); err != nil {
			s.payFail(w, r, err)
			return "", false
		}
		t, err := s.tryPin(ctx, p.UserID, req.PIN)
		switch {
		case err != nil:
			s.fail(w, r, err)
			return "", false
		case t.None:
			s.payFail(w, r, refusePay(http.StatusForbidden, "no_pin", "You have no PIN set. Set one under Settings, or confirm with your passkey."))
			return "", false
		case t.LockedUntil != nil:
			s.payFail(w, r, refusePay(http.StatusForbidden, "pin_locked", "Your PIN is locked after too many wrong tries, until "+t.LockedUntil.In(lagosTZ).Format("15:04")+". Use your passkey instead."))
			return "", false
		case !t.Right:
			if err := s.tx(r, func(tx pgx.Tx) error {
				if err := auditTx(r, tx, "you.withdraw.pin_fail", "you", map[string]any{"failures": t.Failures, "via": p.AuthMethod}); err != nil || !t.NowLocked {
					return err
				}
				return auditTx(r, tx, "you.withdraw.pin_locked", "you", map[string]any{"minutes": int(waPinWindow.Minutes()), "via": p.AuthMethod})
			}); err != nil {
				s.fail(w, r, err)
				return "", false
			}
			if t.NowLocked {
				s.payFail(w, r, refusePay(http.StatusForbidden, "pin_locked", "Too many wrong PINs: your PIN is locked for 15 minutes. Use your passkey instead."))
				return "", false
			}
			s.payFail(w, r, refusePay(http.StatusForbidden, "pin_wrong", fmt.Sprintf("That PIN is not right. %d tries left.", waPinMaxFailures-t.Failures)))
			return "", false
		}
		return payStepUpPIN, true
	}
	methods := []string{}
	if _, err := s.pinForPay(ctx, p.UserID); err == nil {
		methods = append(methods, payStepUpPIN)
	}
	var passkey bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_has_passkey($1)`, p.UserID).Scan(&passkey); err != nil {
		s.fail(w, r, err)
		return "", false
	}
	if passkey {
		methods = append(methods, "passkey")
	}
	msg := "confirm the withdrawal with your PIN or passkey"
	if len(methods) == 0 {
		msg = "set a PIN, or add a passkey under Account, first: withdrawing needs one"
	}
	left, _ := youPinFits(0, pinToday)
	writeJSON(w, http.StatusForbidden, map[string]any{"error": msg, "step_up": "required", "methods": methods, "operation": youWithdrawOp, "target": "you",
		"pin_limit_kobo": max(left, 0)})
	return "", false
}

// youWithdrawDefinition is the withdraw-to-bank template made for a
// person: as a business's (withdrawDefinition), with no approval step, the
// PIN or passkey being the person's own OK and there being no one else,
// and no message to owners (the person reads it on Transactions).
func youWithdrawDefinition(tpl *templates.Template, wallet string, to withdrawTo) ([]byte, error) {
	raw, err := withdrawDefinition(tpl, wallet, to)
	if err != nil {
		return nil, err
	}
	var def map[string]any
	if err := json.Unmarshal(raw, &def); err != nil {
		return nil, err
	}
	steps, _ := def["steps"].([]any)
	kept := make([]any, 0, len(steps))
	for _, x := range steps {
		st, _ := x.(map[string]any)
		id, _ := st["id"].(string)
		if st == nil || id == "approve_withdrawal" || strings.HasPrefix(id, "tell_") {
			continue
		}
		if needs, ok := st["needs"].([]any); ok {
			var n []any
			for _, d := range needs {
				if d != "approve_withdrawal" {
					n = append(n, d)
				}
			}
			st["needs"] = n
		}
		if id == "withdraw" {
			delete(st, "when")
			delete(st, "on_error")
		}
		kept = append(kept, st)
	}
	def["steps"] = kept
	out, err := json.Marshal(def)
	if err != nil {
		return nil, err
	}
	return canonical(out)
}

// youWithdrawWorkflow keeps the money space's withdrawal workflow made for
// the person's bank account: made the first time, a new version when the
// account changed. It answers the workflow.
func (s *Server) youWithdrawWorkflow(r *http.Request, m *receiveMoney, to withdrawTo) (uuid.UUID, error) {
	if m.WithdrawWorkflow != nil && deref(m.PayoutBankCode) == to.BankCode && deref(m.PayoutAccount) == to.AccountNumber && deref(m.PayoutName) == to.AccountName {
		return *m.WithdrawWorkflow, nil
	}
	tpl, ok := templates.Default().Get(withdrawTemplate)
	if !ok {
		return uuid.Nil, refusePay(http.StatusConflict, "not_available", "Withdrawals are not available here.")
	}
	var wf uuid.UUID
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var have *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT withdraw_workflow_id FROM receive_money WHERE tenant_id = $1 FOR UPDATE`, principalFrom(ctx).TenantID).Scan(&have); err != nil {
			return err
		}
		doc, err := youWithdrawDefinition(tpl, m.WalletID, to)
		if err != nil {
			return err
		}
		if wf, _, err = s.managedWorkflowTx(r, tx, managedWorkflow{Name: "Withdraw to my bank", Template: tpl.ID, What: "where withdrawals go"}, doc, have, false); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE receive_money SET payout_bank_code = $2, payout_bank_name = NULLIF($3, ''), payout_account_number = $4, payout_account_name = $5,
			withdraw_workflow_id = $6, updated_at = now() WHERE tenant_id = $1`, principalFrom(ctx).TenantID, to.BankCode, to.BankName, to.AccountNumber, to.AccountName, wf)
		return err
	})
	return wf, err
}

// youWithdraw is POST /v1/me/wallet/withdraw {amount_kobo, pin? |
// passkey?}: a withdrawal to the person's own bank account (Your bank
// account, named by the bank), once per Idempotency-Key. 409 no_wallet,
// no_number, no_bank_account (none, or not named by the bank),
// tier_limit, over_daily_limit; 403 step_up, pin_wrong, pin_locked,
// no_pin, pin_limit; 401 second_proof_required on a new device.
func (s *Server) youWithdraw(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var req withdrawReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.AmountKobo < 100 || req.AmountKobo > maxWithdrawKobo {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "amount", "Withdraw at least ₦1."))
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) > 80 {
		s.fail(w, r, fmt.Errorf("%w: Idempotency-Key is longer than 80 characters", errBadRequest))
		return
	}
	if key == "" {
		key = uuid.Must(uuid.NewV7()).String()
	}
	var m *receiveMoney
	var tier *string
	var own *int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if m, err = loadReceiveMoney(ctx, tx, p.TenantID); err != nil || m == nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT tier FROM receive_money WHERE tenant_id = $1`, p.TenantID).Scan(&tier); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT pay_limit_kobo FROM money_spaces WHERE tenant_id = $1`, p.TenantID).Scan(&own)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if m == nil {
		s.payFail(w, r, errNoWallet)
		return
	}
	if m.AccountNumber == nil {
		s.payFail(w, r, refusePay(http.StatusConflict, "no_number", "Your wallet has no account number yet: open it again from Wallet."))
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	var bank *payoutAccount
	if err := db.InPersonTx(ctx, s.Store.Pool, p.UserID, func(tx pgx.Tx) error {
		var err error
		bank, err = s.payoutAccountTx(ctx, tx, p.UserID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if bank == nil || !bank.checked {
		s.payFail(w, r, refusePay(http.StatusConflict, "no_bank_account", "Add your bank account first (Settings, Your bank account): the bank checks the name on it, and withdrawals go only there."))
		return
	}
	// The limits, before any PIN is typed.
	var today int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		today, err = youSpentTodayTx(ctx, tx)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := youLimitsFit(req.AmountKobo, today, deref(tier), own); err != nil {
		s.payFail(w, r, err)
		return
	}
	with, ok := s.youWithdrawProof(w, r, req)
	if !ok {
		return
	}
	// Once confirmed, it goes on even if the person goes away.
	r = r.WithContext(context.WithoutCancel(ctx))
	ctx = r.Context()
	to := withdrawTo{BankCode: bank.BankCode, BankName: bank.Bank, AccountNumber: bank.AccountNumber, AccountName: bank.AccountName}
	wf, err := s.youWithdrawWorkflow(r, m, to)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	var version int
	var run *uuid.UUID
	spend := "withdraw:" + key
	err = s.tx(r, func(tx pgx.Tx) error {
		// One person's PIN spends one at a time, here and in every business
		// (the lock payByPin takes), and the day's limits under it.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "pin-pay:"+p.UserID.String()); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT run_id FROM money_space_spends WHERE tenant_id = $1 AND key = $2`, p.TenantID, spend).Scan(&run)
		if err == nil {
			return nil // asked again with its key: the same withdrawal
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		today, err := youSpentTodayTx(ctx, tx)
		if err != nil {
			return err
		}
		if err := youLimitsFit(req.AmountKobo, today, deref(tier), own); err != nil {
			return err
		}
		if with == payStepUpPIN {
			var pinToday int64
			if err := tx.QueryRow(ctx, `SELECT taskiem_pin_paid_today($1)`, p.UserID).Scan(&pinToday); err != nil {
				return err
			}
			if _, err := youPinFits(req.AmountKobo, pinToday); err != nil {
				return err
			}
		}
		if version, err = deployedVersion(ctx, tx, wf, "prod"); err != nil {
			return err
		}
		if version == 0 {
			return refusePay(http.StatusConflict, "not_ready", "Withdrawals are not ready yet: try again in a minute.")
		}
		_, err = tx.Exec(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with) VALUES ($1, $2, $3, 'withdraw', $4, $5)`,
			p.TenantID, spend, p.UserID, req.AmountKobo, with)
		return err
	})
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if version == 0 { // asked again: its version is the one in prod now
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			version, err = deployedVersion(ctx, tx, wf, "prod")
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	input := map[string]any{"amount_naira": float64(req.AmountKobo) / 100, "request_id": key}
	ref, created, err := s.Store.StartRun(ctx, runtime.StartRequest{
		TenantID: p.TenantID, WorkflowID: wf, Version: version, Environment: "prod",
		Trigger:   map[string]any{"type": "manual", "body": input},
		StartedBy: p.Actor(), TriggerID: "you/withdraw", DedupKey: "withdraw:" + key,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE money_space_spends SET run_id = $3 WHERE tenant_id = $1 AND key = $2 AND run_id IS NULL`, p.TenantID, spend, ref.ID); err != nil {
			return err
		}
		return auditTx(r, tx, "you.withdraw", ref.ID.String(), map[string]any{"amount_kobo": req.AmountKobo, "created": created, "confirmed_with": with})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusCreated
	if !created || run != nil {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{"run_id": ref.ID, "request_id": key, "created": status == http.StatusCreated, "amount_kobo": req.AmountKobo,
		"to": youBankAccount{Bank: bank.Bank, BankCode: bank.BankCode, AccountNumber: bank.AccountNumber, AccountName: bank.AccountName, Checked: true}})
}

// --- the money log on You ---

// youMoneyQuery leaves out the business-only filters (an account,
// matched): a person's money log is their wallet's alone.
func youMoneyQuery(r *http.Request) *http.Request {
	q := r.URL.Query()
	q.Del("channel")
	q.Del("matched")
	u := *r.URL
	u.RawQuery = q.Encode()
	r2 := r.Clone(r.Context())
	r2.URL = &u
	return r2
}

// youTransactions is GET /v1/me/transactions: the money space's movements,
// as GET /v1/money/entries?movements=true.
func (s *Server) youTransactions(w http.ResponseWriter, r *http.Request) {
	s.listMovements(w, youMoneyQuery(r))
}

// youStatement is GET /v1/me/statement?format=pdf|csv&from&to: the money
// space's statement, in the person's name, as /v1/money/exports/log.
func (s *Server) youStatement(w http.ResponseWriter, r *http.Request) {
	r = youMoneyQuery(r)
	if rc := chi.RouteContext(r.Context()); rc != nil {
		rc.URLParams.Add("kind", "log")
	}
	s.moneyExport(w, r)
}

// --- the person's own daily limit ---

func (s *Server) getYouPayLimit(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		writeErr(w, http.StatusForbidden, "this is for a person signed in to their own account")
		return
	}
	out := map[string]any{"daily_limit_kobo": nil, "spent_today_kobo": 0}
	space, err := s.moneySpaceOf(r.Context(), p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if space != uuid.Nil {
		if err := s.tenantTx(r.Context(), space, func(tx pgx.Tx) error {
			var own *int64
			if err := tx.QueryRow(r.Context(), `SELECT pay_limit_kobo FROM money_spaces WHERE tenant_id = $1`, space).Scan(&own); err != nil {
				return err
			}
			today, err := youSpentTodayTx(r.Context(), tx)
			out["daily_limit_kobo"], out["spent_today_kobo"] = own, today
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// putYouPayLimit is PUT /v1/me/pay-limit {daily_limit_kobo}: the person's
// own most a day out of their wallet (null: none of their own). 409
// no_wallet before the wallet is opened.
func (s *Server) putYouPayLimit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DailyLimitKobo *int64 `json:"daily_limit_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.DailyLimitKobo != nil && (*in.DailyLimitKobo < 100 || *in.DailyLimitKobo > maxWithdrawKobo) {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "amount", "A daily limit is at least ₦1."))
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	p := principalFrom(r.Context())
	var today int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE money_spaces SET pay_limit_kobo = $2, updated_at = now() WHERE tenant_id = $1`, p.TenantID, in.DailyLimitKobo); err != nil {
			return err
		}
		var err error
		if today, err = youSpentTodayTx(r.Context(), tx); err != nil {
			return err
		}
		return auditTx(r, tx, "you.pay_limit", "you", map[string]any{"daily_limit_kobo": in.DailyLimitKobo})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"daily_limit_kobo": in.DailyLimitKobo, "spent_today_kobo": today})
}
