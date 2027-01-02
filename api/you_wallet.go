package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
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

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/payouts"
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
	r.Post("/me/wallet/withdraw/fingerprint", s.asYou(false, s.youWalletOpen(s.youWithdrawChallenge)))
	r.Get("/me/wallet/withdrawals/{run}", s.asYou(false, s.getYouWithdrawal))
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
	// Finish: the wallet is open but the bank has not given it its account
	// number yet; POST /v1/me/wallet (with no body) asks for it again.
	Finish bool `json:"finish"`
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
	// Status: active, on_hold (Taskiem's operators hold it) or closed.
	Status string `json:"status"`
	// Held is whose hold stops payments out of it now (ops_holds.go):
	// "one", its own, or "everyone"; "" when none does.
	Held string `json:"payouts_held,omitempty"`
}

// youBankAccount is "Your bank account" as the wallet shows it.
type youBankAccount struct {
	Bank          string `json:"bank"`
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	Checked       bool   `json:"checked"`
	// WithdrawFrom: withdrawals reach this account from then, 24 hours
	// after it was changed (absent once they can, and for the first
	// account ever saved).
	WithdrawFrom *time.Time `json:"withdraw_from,omitempty"`
}

// youBankView is "Your bank account" as the wallet shows it.
func youBankView(a *payoutAccount) *youBankAccount {
	if a == nil {
		return nil
	}
	out := &youBankAccount{Bank: a.Bank, BankCode: a.BankCode, AccountNumber: a.AccountNumber, AccountName: a.AccountName, Checked: a.checked}
	if from := a.withdrawFrom(); from != nil {
		out.WithdrawFrom = from
	}
	return out
}

// errNotYou is a refusal on You to a caller who is not a person signed
// in to their own account (a key, an agent, an end user, a run).
var errNotYou = refusePay(http.StatusForbidden, "not_you", "This is for a person signed in to their own account.")

var youWalletWhy = map[string]string{
	"email": "Your wallet is opened in your name with your email: the bank writes to you there.",
	"bvn":   "Every Nigerian bank account needs a BVN. It goes to the bank once to open your wallet; Taskiem does not keep it.",
}

func (s *Server) getYouWallet(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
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
	out.WithdrawTo = youBankView(bank)
	space, err := s.moneySpaceOf(ctx, person)
	if err != nil || space == uuid.Nil {
		return out, err
	}
	s.keepMoneySpaceName(ctx, person, space)
	var m *receiveMoney
	var tier *string
	var opened time.Time
	var status string
	var kept bool
	var held *payouts.Held
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT m.pay_limit_kobo, t.status,
			EXISTS (SELECT 1 FROM wallet_accounts w JOIN receive_money r ON r.tenant_id = w.tenant_id AND r.wallet_id = w.wallet_id WHERE w.tenant_id = m.tenant_id)
			FROM money_spaces m JOIN tenants t ON t.id = m.tenant_id WHERE m.tenant_id = $1`, space).
			Scan(&out.PayLimitKobo, &status, &kept); err != nil {
			return err
		}
		var err error
		if m, err = loadReceiveMoney(ctx, tx, space); err != nil || m == nil {
			return err
		}
		if held, err = payouts.Check(ctx, tx, space, true); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT tier, created_at FROM receive_money WHERE tenant_id = $1`, space).Scan(&tier, &opened)
	}); err != nil || m == nil {
		return out, err
	}
	out.Asks = []string{}
	wl := &youWallet{AccountNumber: m.AccountNumber, BankName: deref(m.BankName), AccountName: deref(m.AccountName),
		Tier: deref(tier), OpenedAt: opened, Status: youSpaceStatus(status), Held: held.Whose()}
	if m.AccountNumber == nil {
		// iswallet's own words stay out of it: they are not the person's.
		out.Finish = true
		wl.AccountProblem = "The bank has not given your wallet its account number yet. Press Finish to ask again."
	} else if !kept {
		// A wallet opened before people's wallets were paid wallet to
		// wallet: its number kept for that now (and only that), tried at
		// most once an hour (it may ask iswallet for its banks).
		if at, ok := s.walletKeptTried.Load(space); !ok || time.Since(at.(time.Time)) > time.Hour {
			s.walletKeptTried.Store(space, time.Now())
			s.keepWalletAccount(ctx, space)
		}
	}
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
	return s.runAction(ctx, uuid.Nil, c, s.platformKeys(mode), action, purpose, in, "")
}

// bankNameOf is the name a bank gives an account (a name enquiry):
// errNoBanks where Taskiem cannot ask, a 400 refusal only when the bank
// says there is no such account, a 502 one for any other failure (the
// bank or iswallet did not answer, or refused for its own reasons).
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
	case err != nil && noSuchAccount(err):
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

// noSuchAccount is a name enquiry the bank answered with "no such
// account" (iswallet's 404 ACCOUNT_NOT_FOUND, or INVALID_ACCOUNT).
func noSuchAccount(err error) bool {
	code := iswallet.ErrorCode(err)
	return errors.Is(err, connector.ErrNotFound) || code == "ACCOUNT_NOT_FOUND" || code == "INVALID_ACCOUNT" || code == "INVALID_ACCOUNT_NUMBER"
}

// bankFromList is the name of the bank with code in iswallet's list of
// banks (GET /v1/me/wallet/banks): the name "Your bank account" shows is
// the list's, never the one typed. errNoBanks where Taskiem cannot ask;
// 400 no_such_bank for a code not in the list.
func (s *Server) bankFromList(ctx context.Context, person uuid.UUID, code string) (string, error) {
	out, err := s.platformCall(ctx, person, "list_banks", "you.banks", map[string]any{})
	var pr payRefused
	switch {
	case errors.Is(err, errNoBanks), errors.As(err, &pr):
		return "", err
	case err != nil:
		return "", refusePay(http.StatusBadGateway, "provider", "The list of banks did not come just now. Try again in a minute.")
	}
	banks, _ := out["banks"].([]any)
	for _, b := range banks {
		m, _ := b.(map[string]any)
		if c, _ := m["code"].(string); c != "" && strings.EqualFold(c, code) {
			if name, _ := m["name"].(string); strings.TrimSpace(name) != "" {
				return strings.TrimSpace(name), nil
			}
		}
	}
	return "", refusePay(http.StatusBadRequest, "no_such_bank", "Choose your bank from the list of banks.")
}

// youWalletBanks is GET /v1/me/wallet/banks: the banks "Your bank
// account" can be at, for its bank_code.
func (s *Server) youWalletBanks(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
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

// Opening tries that reach iswallet, per person: 5 an hour and 10 a day
// (each server's own count; a refusal before iswallet is not counted).
const (
	youOpenPerHour = 5
	youOpenPerDay  = 10
)

// openYouWallet is POST /v1/me/wallet {email, bvn}: the person's wallet,
// opened once, in their money space (made now if need be), with its own
// account number. 400 for an email or BVN that cannot be, not_opened
// (the bank refused, in plain words); 409 phone_needed (no verified
// phone), name_needed (no name on the account), wallet_open (it is open
// already), not_available (Taskiem cannot open wallets here); 429
// slow_down after too many tries; 401 second_proof_required on a new
// device. A wallet opened but still without its account number (finish
// on GET) is finished by asking again, with or without a body: the email
// and BVN are not asked again (200).
func (s *Server) openYouWallet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	var req youOpenReq
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Email, req.BVN = strings.TrimSpace(req.Email), strings.TrimSpace(req.BVN)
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
	if strings.TrimSpace(name) == "" {
		s.payFail(w, r, refusePay(http.StatusConflict, "name_needed", "Add your name first (Account, Your name): your wallet is opened in it."))
		return
	}
	// What is there already: a wallet still without its number is
	// finished, without the email and BVN.
	space, err := s.moneySpaceOf(ctx, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var have *receiveMoney
	if space != uuid.Nil {
		var status string
		if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1`, space).Scan(&status); err != nil {
				return err
			}
			var err error
			have, err = loadReceiveMoney(ctx, tx, space)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if err := youSpaceOpen(status); err != nil {
			s.payFail(w, r, err)
			return
		}
	}
	if have != nil && have.AccountNumber != nil {
		s.payFail(w, r, refusePay(http.StatusConflict, "wallet_open", "Your Taskiem wallet is open already."))
		return
	}
	if have == nil {
		switch {
		case len(req.Email) < 3 || len(req.Email) > 254 || !strings.Contains(req.Email, "@") || strings.ContainsAny(req.Email, " \t\r\n"):
			s.payFail(w, r, refusePay(http.StatusBadRequest, "email", "Give your email, like ada@example.com."))
			return
		case len(req.BVN) != 11 || strings.Trim(req.BVN, "0123456789") != "":
			s.payFail(w, r, refusePay(http.StatusBadRequest, "bvn", "A BVN is 11 digits: dial *565*0# to see yours."))
			return
		}
	}
	// Every try from here reaches iswallet: a few an hour and a day.
	if !s.limiter("you-open-hour:"+p.UserID.String(), time.Hour/youOpenPerHour, youOpenPerHour).Allow() ||
		!s.limiter("you-open-day:"+p.UserID.String(), 24*time.Hour/youOpenPerDay, youOpenPerDay).Allow() {
		s.payFail(w, r, refusePay(http.StatusTooManyRequests, "slow_down", "Too many tries to open your wallet: try again in an hour, or tomorrow."))
		return
	}
	if space == uuid.Nil {
		if space, err = s.moneySpace(ctx, p.UserID, true); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.keepMoneySpaceName(ctx, p.UserID, space)
	r = r.WithContext(context.WithValue(ctx, ctxKey{}, youPrincipal(p, space)))
	ctx = r.Context()
	if have == nil {
		if err := s.makeYouWallet(r, c, mode, name, req); err != nil {
			s.payFail(w, r, err)
			return
		}
	}
	// Its own number, in the person's name: asked for now, and again on a
	// later press if iswallet could not issue it.
	if err := s.issueAccountNumber(ctx, space, c, moneySpaceName(name)); err != nil {
		if errors.Is(err, errUpstream) {
			err = refusePay(http.StatusBadGateway, "provider", "The bank did not answer with your account number just now; asking again is safe.")
		}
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

// openRefusedWords say in plain words why iswallet did not open a wallet,
// for the refusals people can act on; iswallet's own text is never shown.
func openRefusedWords(err error) string {
	code := strings.ToUpper(iswallet.ErrorCode(err))
	switch {
	case strings.Contains(code, "BVN") && (strings.Contains(code, "MISMATCH") || strings.Contains(code, "NAME")):
		return "The bank did not open your wallet: the name on your BVN is not the name on your Taskiem account. Use your own BVN, or change your name under Account to the one on your BVN."
	case strings.Contains(code, "BVN"):
		return "The bank did not open your wallet: it could not check that BVN. Look at it again (dial *565*0# to see yours)."
	case strings.Contains(code, "EMAIL"):
		return "The bank did not open your wallet: it did not take that email. Check it and try again."
	case strings.Contains(code, "PHONE"):
		return "The bank did not open your wallet: it did not take your phone number. Check it under Account and try again."
	}
	return "The bank did not open your wallet. Check your email and BVN and try again; if it happens again, write to Taskiem's support."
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
	first, last := personNames(name)
	in := map[string]any{"owner_type": "client_end_user", "owner_ref": "person:" + p.UserID.String(), "currency": "NGN",
		"email": req.Email, "bvn": req.BVN, "first_name": first, "last_name": last}
	out, err := s.runAction(ctx, p.TenantID, c, s.platformKeys(mode), "create_wallet", "you.create_wallet", in, key)
	if err != nil {
		if effects.Classify(err) == effects.KindFatal {
			// Only the code: iswallet's text may repeat what it was sent.
			s.Logger.Warn("you: iswallet did not open a wallet", "code", iswallet.ErrorCode(err))
			return refusePay(http.StatusBadRequest, "not_opened", openRefusedWords(err))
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

// The step-ups a person gives on You, each its own passkey challenge:
// a withdrawal, a change to "Your bank account", a higher daily limit.
const (
	youBankOp     = "you.bank_account"
	youPayLimitOp = "you.pay_limit"
)

// youScope binds a passkey asked for op on You to the person.
func youScope(person uuid.UUID, op string) string { return stepUpScope(op, "person:"+person.String()) }

// youStepUpOptions is POST /v1/me/wallet/step-up/options {operation?}: a
// passkey challenge for a step-up on You: you.withdraw (the default),
// you.bank_account or you.pay_limit. 409 no_passkey without one.
func (s *Server) youStepUpOptions(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
		return
	}
	var in struct {
		Operation string `json:"operation"`
		Target    string `json:"target"`
	}
	if err := decodeOptional(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	op := in.Operation
	scope := ""
	switch op {
	case "":
		op = youWithdrawOp
	case youWithdrawOp, youBankOp, youPayLimitOp:
	case payOpConfirm:
		// A payment or purchase from the wallet (you_pay.go), confirmed as
		// any payment is: its own challenge, for that payment only, of the
		// person's own money space.
		id, err := uuid.Parse(strings.TrimPrefix(in.Target, "payment:"))
		if err != nil || !strings.HasPrefix(in.Target, "payment:") {
			s.payFail(w, r, refusePay(http.StatusBadRequest, "target", "Name the payment: payment:<id>."))
			return
		}
		if !s.youPaymentOf(w, r, p.UserID, id) {
			return
		}
		scope = stepUpScope(payOpConfirm, "payment:"+id.String())
	case youTogetherYesOp:
		// A yes to a bill their group paid together (together_yes.go): for
		// that bill only.
		id, err := uuid.Parse(strings.TrimPrefix(in.Target, "together:"))
		if err != nil || !strings.HasPrefix(in.Target, "together:") {
			s.payFail(w, r, refusePay(http.StatusBadRequest, "target", "Name the bill: together:<id>."))
			return
		}
		scope = youScope(p.UserID, togetherYesOp(id))
	default:
		s.payFail(w, r, refusePay(http.StatusBadRequest, "operation", "The operation is you.withdraw, you.bank_account, you.pay_limit, together.yes or money.pay."))
		return
	}
	if scope == "" {
		scope = youScope(p.UserID, op)
	}
	if !s.passkeysOn(w) {
		return
	}
	if !s.limiter("challenge:"+limitIP(r), time.Second, 30).Allow() {
		s.payFail(w, r, refusePay(http.StatusTooManyRequests, "slow_down", "Too many tries just now: try again in a moment."))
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
	ch, err := s.issueChallenge(r.Context(), "step_up", &p.UserID, scope)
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

// youStaleSpend is how long a spend whose run never started holds the
// day's limits: a request between writing it and starting its run, or a
// crash there. A start the engine refused deletes it at once.
const youStaleSpend = 10 * time.Minute

// youSpent is what left the money space by the person's hand today
// (Lagos's day): withdrawals, payments and bills together.
type youSpent struct {
	// All is everything, for the person's own daily limit.
	All int64
	// Bank leaves out what went wallet to wallet: iswallet's daily limit
	// is for bank payouts and bills (a transfer between wallets is held
	// to the limit a payment only; docs/integrations/iswallet.md).
	Bank int64
}

// youSpentTodayTx is what left the money space (the transaction's scope)
// by the person's hand today. A withdrawal counts unless it is known to
// have moved nothing (outcome failed): one whose run failed after its
// payment may have reached the bank (outcome unknown) still counts; a
// spend whose run never started counts for youStaleSpend only. A payment
// or a purchase counts once confirmed, while it is sending, waiting, paid
// or not known; failed, refused, cancelled or sent back, not.
// taskiem_pin_paid_today counts the same way (00980).
func youSpentTodayTx(ctx context.Context, tx pgx.Tx) (youSpent, error) {
	var withdrawn, paid, wallet int64
	err := tx.QueryRow(ctx, `WITH day AS (SELECT date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos' AS since)
		SELECT
		  COALESCE((SELECT sum(s.amount_kobo) FROM money_space_spends s, day
		    WHERE s.at > day.since AND s.outcome IS DISTINCT FROM 'failed'
		      AND (s.run_id IS NOT NULL OR s.at > now() - make_interval(secs => $1))), 0)::bigint,
		  COALESCE((SELECT sum(p.amount_kobo) FROM payments p, day
		    WHERE p.status IN ('sending', 'waiting_ok', 'paid', 'unknown') AND p.confirmed_at > day.since), 0)::bigint,
		  COALESCE((SELECT sum(p.amount_kobo) FROM payments p, day
		    WHERE p.status IN ('sending', 'waiting_ok', 'paid', 'unknown') AND p.route = 'wallet' AND p.confirmed_at > day.since), 0)::bigint`,
		youStaleSpend.Seconds()).Scan(&withdrawn, &paid, &wallet)
	return youSpent{All: withdrawn + paid, Bank: withdrawn + paid - wallet}, err
}

// youLimitsFit refuses an amount over the wallet's tier or the person's
// own daily limit, given what left today. A payment wallet to wallet is
// held to the tier's limit a payment only, not its day.
func youLimitsFit(amount int64, today youSpent, tier string, own *int64, wallet bool) error {
	if l, ok := walletTiers[tier]; ok {
		if amount > l.PaymentKobo {
			return refusePay(http.StatusConflict, "tier_limit", "Your wallet moves at most "+invoicing.Naira(l.PaymentKobo)+" at a time for now.")
		}
		if !wallet && today.Bank+amount > l.DayKobo {
			return refusePay(http.StatusConflict, "tier_limit", fmt.Sprintf("Your wallet moves at most %s a day for now (%s left today).", invoicing.Naira(l.DayKobo), invoicing.Naira(max(l.DayKobo-today.Bank, 0))))
		}
	}
	if own != nil && today.All+amount > *own {
		return refusePay(http.StatusConflict, "over_daily_limit", fmt.Sprintf("Over your own limit of %s a day (%s left today). Change it under Settings, Daily limit.",
			invoicing.Naira(*own), invoicing.Naira(max(*own-today.All, 0))))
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

// youProofIn is how a person confirms a step-up on You: their PIN, or a
// passkey asked for the operation.
type youProofIn struct {
	PIN     string          `json:"pin,omitempty"`
	TOTP    string          `json:"totp,omitempty"`
	Passkey *credentialJSON `json:"passkey,omitempty"`
	// Fingerprint: the phone's signature of a challenge asked for this
	// withdrawal (POST /v1/me/wallet/withdraw/fingerprint), within the
	// fingerprint's caps; for a withdrawal only.
	Fingerprint *youFingerprintIn `json:"fingerprint,omitempty"`

	// target is what a fingerprint's challenge is bound to: the
	// withdrawal's key (youWithdrawTarget).
	target uuid.UUID
}

// youFingerprintIn is a fingerprint's confirmation of a withdrawal.
type youFingerprintIn struct {
	KeyID     uuid.UUID `json:"key_id"`
	Challenge string    `json:"challenge"`
	Signature string    `json:"signature"`
}

// youWithdrawTarget is what a withdrawal's fingerprint challenge is bound
// to: its money space and its key, as one id.
func youWithdrawTarget(space uuid.UUID, spend string) uuid.UUID {
	return uuid.NewSHA1(space, []byte(spend))
}

// youFingerprintFits refuses a withdrawal the fingerprint may not confirm:
// ₦500,000 a time and ₦1,000,000 a day, counting what the fingerprint
// paid in every business; it answers how much it may still confirm.
func youFingerprintFits(amount, fpToday int64) (int64, error) {
	left := min(int64(fpPayOneKobo), fpPayDayKobo-fpToday)
	if amount > fpPayOneKobo {
		return left, refusePay(http.StatusForbidden, "fingerprint_limit", "Over your fingerprint's limit of "+invoicing.Naira(fpPayOneKobo)+" a time: use your passkey for this one.")
	}
	if amount > left {
		return left, refusePay(http.StatusForbidden, "fingerprint_limit", "Over your fingerprint's limit of "+invoicing.Naira(fpPayDayKobo)+" a day ("+
			invoicing.Naira(max(left, 0))+" left today): use your passkey for this one.")
	}
	return left, nil
}

// youWithdrawChallenge is POST /v1/me/wallet/withdraw/fingerprint
// {amount_kobo, key_id}, with the withdrawal's Idempotency-Key (needed:
// the challenge is bound to it): when the fingerprint may confirm that
// amount, the words for that phone's key to sign, good once for two
// minutes. 400 key_needed, amount; 403 fingerprint_limit, no_fingerprint.
// The withdrawal is then POST /v1/me/wallet/withdraw with the same key
// and {amount_kobo, fingerprint: {key_id, challenge, signature}}.
func (s *Server) youWithdrawChallenge(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var in struct {
		AmountKobo int64     `json:"amount_kobo"`
		KeyID      uuid.UUID `json:"key_id"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.AmountKobo < 100 || in.AmountKobo > maxWithdrawKobo {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "amount", "Withdraw at least ₦1."))
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	switch {
	case key == "":
		s.payFail(w, r, refusePay(http.StatusBadRequest, "key_needed", "Send the withdrawal's key (Idempotency-Key): the fingerprint confirms that one withdrawal."))
		return
	case len(key) > 80:
		s.payFail(w, r, refusePay(http.StatusBadRequest, "key_too_long", "The withdrawal's key (Idempotency-Key) is longer than 80 characters."))
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	var fpToday int64
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_fingerprint_paid_today($1)`, p.UserID).Scan(&fpToday); err != nil {
		s.fail(w, r, err)
		return
	}
	left, err := youFingerprintFits(in.AmountKobo, fpToday)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		s.fail(w, r, err)
		return
	}
	target := youWithdrawTarget(p.TenantID, "withdraw:"+key)
	words := youFingerprintWords(target, in.AmountKobo, nonce)
	hash := sha256.Sum256([]byte(words))
	var ok bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pay_key_challenge($1, $2, $3, $4, $5::interval)`, p.UserID, in.KeyID, target, hash[:], fpChallengeTTL.String()).Scan(&ok); err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		s.payFail(w, r, errNoFingerprint)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenge": words, "expires_in": int(fpChallengeTTL.Seconds()), "limit_kobo": left})
}

// youFingerprintWords are the words a phone signs for one withdrawal:
// what it is (its target and amount) and a one-use nonce, as a payment's.
func youFingerprintWords(target uuid.UUID, amount int64, nonce []byte) string {
	return fpChallengePrefix + "\n" + target.String() + "\n" + strconv.FormatInt(amount, 10) + "\n" + base64.RawURLEncoding.EncodeToString(nonce)
}

// youFingerprintProof takes a withdrawal's challenge once and checks the
// phone's signature of it: fingerprint_expired for a challenge that is
// not this withdrawal's and this key's (its amount too), or was used or
// is old; fingerprint_wrong for a signature that does not check.
func (s *Server) youFingerprintProof(ctx context.Context, p *Principal, in youProofIn, amount int64) error {
	f := in.Fingerprint
	if f.KeyID == uuid.Nil || f.Challenge == "" || f.Signature == "" {
		return refusePay(http.StatusBadRequest, "fingerprint", "key_id, challenge and signature are needed.")
	}
	hash := sha256.Sum256([]byte(f.Challenge))
	var der []byte
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pay_key_take($1, $2, $3, $4)`, p.UserID, f.KeyID, in.target, hash[:]).Scan(&der); err != nil {
		return err
	}
	if der == nil || !strings.HasPrefix(f.Challenge, fpChallengePrefix+"\n"+in.target.String()+"\n"+strconv.FormatInt(amount, 10)+"\n") {
		return refusePay(http.StatusForbidden, "fingerprint_expired", "That fingerprint check was for another moment: try again.")
	}
	if !fingerprintSigned(der, f.Challenge, f.Signature) {
		return refusePay(http.StatusForbidden, "fingerprint_wrong", "Your phone's fingerprint check did not match: try again, or use your passkey or PIN.")
	}
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_pay_key_used($1, $2)`, p.UserID, f.KeyID)
	return err
}

// youProof holds a step-up on You (op) to the person's PIN or a passkey
// asked for op. For a withdrawal (amount above 0) the PIN holds within
// its caps; for a change (amount 0) it has no cap. With neither it
// answers 403 step_up required with the ways the person has and, for a
// withdrawal, the PIN's limit now. audit records a wrong PIN (and its
// lock) where the step-up's own changes are recorded. It returns how it
// was confirmed, or false once it answered.
func (s *Server) youProof(w http.ResponseWriter, r *http.Request, op string, amount int64, in youProofIn, audit func(action string, detail map[string]any) error) (string, bool) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if in.TOTP != "" || in.Fingerprint != nil && amount <= 0 {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "pin_or_passkey", "Confirm with your PIN or your passkey."))
		return "", false
	}
	if in.Fingerprint != nil {
		var fpToday int64
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_fingerprint_paid_today($1)`, p.UserID).Scan(&fpToday); err != nil {
			s.fail(w, r, err)
			return "", false
		}
		if _, err := youFingerprintFits(amount, fpToday); err != nil {
			s.payFail(w, r, err)
			return "", false
		}
		if err := s.youFingerprintProof(ctx, p, in, amount); err != nil {
			var pr payRefused
			if errors.As(err, &pr) && pr.code == "fingerprint_wrong" {
				if e := audit(op+".fingerprint_fail", map[string]any{"key": in.Fingerprint.KeyID, "via": p.AuthMethod}); e != nil {
					s.fail(w, r, e)
					return "", false
				}
			}
			s.payFail(w, r, err)
			return "", false
		}
		return payStepUpFingerprint, true
	}
	if in.Passkey != nil {
		if _, err := s.verifyPasskey(ctx, *in.Passkey, "step_up", &p.UserID, youScope(p.UserID, op)); err != nil {
			if passkeyRefused(err) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "That passkey did not confirm this: try again.", "code": "passkey_wrong", "step_up": "passkey"})
				return "", false
			}
			s.fail(w, r, err)
			return "", false
		}
		return "passkey", true
	}
	var pinToday int64
	if amount > 0 {
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pin_paid_today($1)`, p.UserID).Scan(&pinToday); err != nil {
			s.fail(w, r, err)
			return "", false
		}
	}
	if in.PIN != "" {
		if amount > 0 {
			if _, err := youPinFits(amount, pinToday); err != nil {
				s.payFail(w, r, err)
				return "", false
			}
		}
		t, err := s.tryPin(ctx, p.UserID, in.PIN)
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
			err := audit(op+".pin_fail", map[string]any{"failures": t.Failures, "via": p.AuthMethod})
			if err == nil && t.NowLocked {
				err = audit(op+".pin_locked", map[string]any{"minutes": int(waPinWindow.Minutes()), "via": p.AuthMethod})
			}
			if err != nil {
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
	var fpLeft int64
	if amount > 0 {
		// The fingerprint, on a phone that has it on, within its caps.
		var keys int
		var fpToday int64
		if err := s.Store.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM taskiem_pay_keys($1)), taskiem_fingerprint_paid_today($1)`, p.UserID).Scan(&keys, &fpToday); err != nil {
			s.fail(w, r, err)
			return "", false
		}
		fpLeft, _ = youFingerprintFits(0, fpToday)
		if keys > 0 {
			methods = append(methods, payStepUpFingerprint)
		}
	}
	what := map[string]string{youWithdrawOp: "the withdrawal", youBankOp: "the change to your bank account", youPayLimitOp: "the higher daily limit"}[op]
	if strings.HasPrefix(op, youTogetherYesOp+":") {
		op, what = youTogetherYesOp, "your yes"
	}
	msg := "Confirm " + what + " with your PIN or passkey."
	if len(methods) == 0 {
		msg = "Set a PIN, or add a passkey under Account, first: " + what + " needs one."
	}
	out := map[string]any{"error": msg, "code": "step_up", "step_up": "required", "methods": methods, "operation": op, "target": "you"}
	if amount > 0 {
		left, _ := youPinFits(0, pinToday)
		out["pin_limit_kobo"] = max(left, 0)
		out["fingerprint_limit_kobo"] = max(fpLeft, 0)
	}
	writeJSON(w, http.StatusForbidden, out)
	return "", false
}

// youWithdrawDefinition is the withdraw-to-bank template made for a
// person: as a business's (withdrawDefinition), with no approval step, the
// PIN or passkey being the person's own OK and there being no one else,
// and no message to owners: the person is pushed how it ended by
// TellWithdrawals (you_money_push.go), which reads the run however it
// ended, and reads it on Transactions.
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

// withdrawPays reports whether a withdrawal workflow's definition pays
// to: its withdraw step's bank and account are the ones written into it.
func withdrawPays(def []byte, to withdrawTo) bool {
	var d struct {
		Steps []struct {
			ID    string         `json:"id"`
			Input map[string]any `json:"input"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(def, &d); err != nil {
		return false
	}
	for _, st := range d.Steps {
		if st.ID == "withdraw" {
			code, _ := st.Input["bank_code"].(string)
			number, _ := st.Input["account_number"].(string)
			return code == to.BankCode && number == to.AccountNumber
		}
	}
	return false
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
		var code, number, name *string
		if err := tx.QueryRow(ctx, `SELECT withdraw_workflow_id, payout_bank_code, payout_account_number, payout_account_name FROM receive_money WHERE tenant_id = $1 FOR UPDATE`,
			principalFrom(ctx).TenantID).Scan(&have, &code, &number, &name); err != nil {
			return err
		}
		if have != nil && deref(code) == to.BankCode && deref(number) == to.AccountNumber && deref(name) == to.AccountName {
			wf = *have // made meanwhile by another request
			return nil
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

// youSpend is a withdrawal as it was asked and checked: the truth of it,
// whatever a later request with its key says.
type youSpend struct {
	Key     string
	Amount  int64
	With    string
	Run     *uuid.UUID
	Version *int
	At      time.Time
	To      youBankAccount
	Outcome *string
	Words   *string
}

const youSpendCols = `key, amount_kobo, confirmed_with, run_id, version, at, COALESCE(to_bank_code, ''), COALESCE(to_bank_name, ''), COALESCE(to_account_number, ''),
	COALESCE(to_account_name, ''), outcome, outcome_words`

func scanYouSpend(row pgx.Row) (*youSpend, error) {
	var x youSpend
	err := row.Scan(&x.Key, &x.Amount, &x.With, &x.Run, &x.Version, &x.At, &x.To.BankCode, &x.To.Bank, &x.To.AccountNumber, &x.To.AccountName, &x.Outcome, &x.Words)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	x.To.Checked = true
	return &x, err
}

// youWithdrawReq is POST /v1/me/wallet/withdraw's body.
type youWithdrawReq struct {
	AmountKobo int64 `json:"amount_kobo"`
	youProofIn
}

// youWithdraw is POST /v1/me/wallet/withdraw {amount_kobo, pin? |
// passkey?}: a withdrawal to the person's own bank account (Your bank
// account, named by the bank), once per Idempotency-Key. The key is
// looked up first: asked again with it, the answer is the withdrawal it
// made (200), with its own amount and bank account, without the limits
// or the PIN again; another amount with it is refused (409 key_reused).
// 409 no_wallet, no_number, no_bank_account, bank_account_unchecked,
// bank_account_new (changed less than 24 hours ago), not_enough,
// tier_limit, over_daily_limit, bank_account_changed (it changed while
// this was asked); 403 step_up, pin_wrong, pin_locked, no_pin, pin_limit,
// passkey_wrong; 401 second_proof_required on a new device.
func (s *Server) youWithdraw(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var req youWithdrawReq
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
		s.payFail(w, r, refusePay(http.StatusBadRequest, "key_too_long", "The withdrawal's key (Idempotency-Key) is longer than 80 characters."))
		return
	}
	if key == "" {
		key = uuid.Must(uuid.NewV7()).String()
	}
	spend := "withdraw:" + key
	var m *receiveMoney
	var tier *string
	var own *int64
	var have *youSpend
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if m, err = loadReceiveMoney(ctx, tx, p.TenantID); err != nil || m == nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT tier FROM receive_money WHERE tenant_id = $1`, p.TenantID).Scan(&tier); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT pay_limit_kobo FROM money_spaces WHERE tenant_id = $1`, p.TenantID).Scan(&own); err != nil {
			return err
		}
		have, err = scanYouSpend(tx.QueryRow(ctx, `SELECT `+youSpendCols+` FROM money_space_spends WHERE tenant_id = $1 AND key = $2`, p.TenantID, spend))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if m == nil {
		s.payFail(w, r, errNoWallet)
		return
	}
	if m.AccountNumber == nil {
		s.payFail(w, r, refusePay(http.StatusConflict, "no_number", "Your wallet has no account number yet: open Wallet and press Finish."))
		return
	}
	if s.refuseUnproved(w, r) {
		return
	}
	// Asked again with its key: the withdrawal it made, as it was made.
	if have != nil && s.youWithdrawAgain(w, r, m, have, req.AmountKobo, key) {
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
	switch {
	case bank == nil:
		s.payFail(w, r, refusePay(http.StatusConflict, "no_bank_account", "Add your bank account first (Settings, Your bank account): the bank checks the name on it, and withdrawals go only there."))
		return
	case !bank.checked:
		s.payFail(w, r, refusePay(http.StatusConflict, "bank_account_unchecked", "Check your bank account: choose your bank again in Settings, Your bank account, so the bank can say whose it is."))
		return
	case bank.withdrawFrom() != nil:
		s.payFail(w, r, refusePay(http.StatusConflict, "bank_account_new", "Your bank account was changed less than 24 hours ago: withdrawals reach it from "+
			bank.withdrawFrom().In(lagosTZ).Format("2 Jan, 15:04")+". This keeps your money safe if someone else changed it."))
		return
	}
	// The limits and the balance, before any PIN is typed.
	var today youSpent
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		today, err = youSpentTodayTx(ctx, tx)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := youLimitsFit(req.AmountKobo, today, deref(tier), own, false); err != nil {
		s.payFail(w, r, err)
		return
	}
	// iswallet's fee is not known before paying: it comes on top.
	if n, ok := s.receiveBalance(ctx, p.TenantID); ok && n < req.AmountKobo {
		s.payFail(w, r, refusePay(http.StatusConflict, "not_enough", shortWords(n, req.AmountKobo, nil)+" The bank's fee comes on top."))
		return
	}
	req.target = youWithdrawTarget(p.TenantID, spend)
	with, ok := s.youProof(w, r, youWithdrawOp, req.AmountKobo, req.youProofIn, func(action string, detail map[string]any) error {
		return s.tx(r, func(tx pgx.Tx) error { return auditTx(r, tx, action, "you", detail) })
	})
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
	var made *youSpend
	err = s.tx(r, func(tx pgx.Tx) error {
		// One person's PIN spends one at a time, here and in every business
		// (the lock payByPin takes), and the day's limits under it.
		// So do the fingerprint's, and the money space's payments, whose
		// confirms count in the same day (confirmCheckTx): in the order the
		// payments take them (pin-pay or fingerprint-pay, then payments).
		for _, l := range []string{"pin-pay:" + p.UserID.String(), "fingerprint-pay:" + p.UserID.String(), "payments:" + p.TenantID.String()} {
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, l); err != nil {
				return err
			}
		}
		// The same key at the same time: the first one's.
		var err error
		if have, err = scanYouSpend(tx.QueryRow(ctx, `SELECT `+youSpendCols+` FROM money_space_spends WHERE tenant_id = $1 AND key = $2`, p.TenantID, spend)); err != nil || have != nil {
			if have != nil && have.Run == nil && time.Since(have.At) > youStaleSpend {
				// Left by a crash before its run: never started, so asked
				// afresh below.
				_, err = tx.Exec(ctx, `DELETE FROM money_space_spends WHERE tenant_id = $1 AND key = $2 AND run_id IS NULL`, p.TenantID, spend)
				have = nil
			}
			if err != nil || have != nil {
				return err
			}
		}
		today, err := youSpentTodayTx(ctx, tx)
		if err != nil {
			return err
		}
		if err := youLimitsFit(req.AmountKobo, today, deref(tier), own, false); err != nil {
			return err
		}
		switch with {
		case payStepUpPIN:
			var pinToday int64
			if err := tx.QueryRow(ctx, `SELECT taskiem_pin_paid_today($1)`, p.UserID).Scan(&pinToday); err != nil {
				return err
			}
			if _, err := youPinFits(req.AmountKobo, pinToday); err != nil {
				return err
			}
		case payStepUpFingerprint:
			var fpToday int64
			if err := tx.QueryRow(ctx, `SELECT taskiem_fingerprint_paid_today($1)`, p.UserID).Scan(&fpToday); err != nil {
				return err
			}
			if _, err := youFingerprintFits(req.AmountKobo, fpToday); err != nil {
				return err
			}
		}
		// The version that runs pays the account this request read and
		// showed: the workflow's account is read under its row's lock (a
		// change takes the same lock), and the version in prod is checked
		// to pay it.
		var wfNow *uuid.UUID
		var code, number *string
		if err := tx.QueryRow(ctx, `SELECT withdraw_workflow_id, payout_bank_code, payout_account_number FROM receive_money WHERE tenant_id = $1 FOR UPDATE`, p.TenantID).
			Scan(&wfNow, &code, &number); err != nil {
			return err
		}
		changed := refusePay(http.StatusConflict, "bank_account_changed", "Your bank account changed just now: check it under Settings, Your bank account, and withdraw again.")
		if wfNow == nil || *wfNow != wf || deref(code) != to.BankCode || deref(number) != to.AccountNumber {
			return changed
		}
		version, err := deployedVersion(ctx, tx, wf, "prod")
		if err != nil {
			return err
		}
		if version == 0 {
			return refusePay(http.StatusConflict, "not_ready", "Withdrawals are not ready yet: try again in a minute.")
		}
		var def []byte
		if err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, version).Scan(&def); err != nil {
			return err
		}
		if !withdrawPays(def, to) {
			return changed
		}
		made, err = scanYouSpend(tx.QueryRow(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with, version,
			to_bank_code, to_bank_name, to_account_number, to_account_name)
			VALUES ($1, $2, $3, 'withdraw', $4, $5, $6, $7, NULLIF($8, ''), $9, $10) RETURNING `+youSpendCols,
			p.TenantID, spend, p.UserID, req.AmountKobo, with, version, to.BankCode, to.BankName, to.AccountNumber, to.AccountName))
		return err
	})
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if have != nil {
		// Another request with this key wrote it first.
		if !s.youWithdrawAgain(w, r, m, have, req.AmountKobo, key) {
			s.payFail(w, r, refusePay(http.StatusConflict, "try_again", "That withdrawal is being asked for just now: try again in a minute."))
		}
		return
	}
	s.youStartWithdraw(w, r, wf, made, key, true)
}

// youWithdrawAgain answers a withdrawal asked again with its key, from
// what it was (sp), and reports true once it answered: 409 key_reused for
// another amount; 200 with its run; its run started now if the first
// request did not get as far (within youStaleSpend). False for a spend
// left by a crash that never started: the caller asks afresh.
func (s *Server) youWithdrawAgain(w http.ResponseWriter, r *http.Request, m *receiveMoney, sp *youSpend, amount int64, key string) bool {
	if sp.Amount != amount {
		s.payFail(w, r, refusePay(http.StatusConflict, "key_reused", "That withdrawal was for "+invoicing.Naira(sp.Amount)+
			", not "+invoicing.Naira(amount)+": for another amount, start a new withdrawal."))
		return true
	}
	if sp.Run != nil {
		writeJSON(w, http.StatusOK, youWithdrawOut(sp, key, false))
		return true
	}
	if time.Since(sp.At) > youStaleSpend || m.WithdrawWorkflow == nil || sp.Version == nil {
		return false
	}
	s.youStartWithdraw(w, r.WithContext(context.WithoutCancel(r.Context())), *m.WithdrawWorkflow, sp, key, false)
	return true
}

// youStartWithdraw starts sp's run, with its own amount and version, once
// per key, records it on the spend, audits and answers. A start the
// engine refuses deletes the spend, so it never holds the day's limits:
// asking again with the key asks afresh.
func (s *Server) youStartWithdraw(w http.ResponseWriter, r *http.Request, wf uuid.UUID, sp *youSpend, key string, first bool) {
	ctx := r.Context()
	p := principalFrom(ctx)
	input := map[string]any{"amount_naira": float64(sp.Amount) / 100, "request_id": key}
	ref, created, err := s.Store.StartRun(ctx, runtime.StartRequest{
		TenantID: p.TenantID, WorkflowID: wf, Version: *sp.Version, Environment: "prod",
		Trigger:   map[string]any{"type": "manual", "body": input},
		StartedBy: p.Actor(), TriggerID: "you/withdraw", Pays: true, DedupKey: sp.Key,
		WhenUnpaid: runtime.UnpaidAlways,
	})
	if err != nil {
		if e := s.tx(r, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `DELETE FROM money_space_spends WHERE tenant_id = $1 AND key = $2 AND run_id IS NULL`, p.TenantID, sp.Key)
			return err
		}); e != nil {
			s.Logger.Error("you: a withdrawal that did not start still holds the day's limits for a while", "tenant", p.TenantID, "err", e)
		}
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		// Written again if a refused start of the same key removed it
		// meanwhile: a run that started is always counted.
		if _, err := tx.Exec(ctx, `INSERT INTO money_space_spends (tenant_id, key, user_id, kind, amount_kobo, confirmed_with, version, at,
				to_bank_code, to_bank_name, to_account_number, to_account_name, run_id)
			VALUES ($1, $2, $3, 'withdraw', $4, $5, $6, $7, $8, NULLIF($9, ''), $10, $11, $12)
			ON CONFLICT (tenant_id, key) DO UPDATE SET run_id = EXCLUDED.run_id WHERE money_space_spends.run_id IS NULL`,
			p.TenantID, sp.Key, p.UserID, sp.Amount, sp.With, *sp.Version, sp.At, sp.To.BankCode, sp.To.Bank, sp.To.AccountNumber, sp.To.AccountName, ref.ID); err != nil {
			return err
		}
		return auditTx(r, tx, "you.withdraw", ref.ID.String(), map[string]any{"amount_kobo": sp.Amount, "created": created, "confirmed_with": sp.With})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	sp.Run = &ref.ID
	status := http.StatusOK
	if created && first {
		status = http.StatusCreated
	}
	writeJSON(w, status, youWithdrawOut(sp, key, status == http.StatusCreated))
}

// youWithdrawOut is a withdrawal's answer: always its own amount and the
// bank account it was checked against.
func youWithdrawOut(sp *youSpend, key string, created bool) map[string]any {
	return map[string]any{"run_id": sp.Run, "request_id": key, "created": created, "amount_kobo": sp.Amount, "to": sp.To}
}

// youWithdrawalView is GET /v1/me/wallet/withdrawals/{run}: one
// withdrawal and how it stands.
type youWithdrawalView struct {
	RunID      uuid.UUID      `json:"run_id"`
	RequestID  string         `json:"request_id"`
	AmountKobo int64          `json:"amount_kobo"`
	To         youBankAccount `json:"to"`
	At         time.Time      `json:"at"`
	// State: sending (on its way), checking (Taskiem is checking with
	// the bank), paid, failed (nothing left the wallet) or unknown (it
	// may have reached the bank: counted in the day's limits).
	State string `json:"state"`
	// Words say it in the person's words, once it ended.
	Words string `json:"words,omitempty"`
}

// getYouWithdrawal is GET /v1/me/wallet/withdrawals/{run}: a withdrawal
// of the person's, for the app to follow it. 404 for another's or none.
func (s *Server) getYouWithdrawal(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	run, err := uuid.Parse(chi.URLParam(r, "run"))
	if err != nil {
		s.payFail(w, r, refusePay(http.StatusNotFound, "not_found", "No such withdrawal."))
		return
	}
	var out youWithdrawalView
	err = s.tx(r, func(tx pgx.Tx) error {
		sp, err := scanYouSpend(tx.QueryRow(ctx, `SELECT `+youSpendCols+` FROM money_space_spends WHERE tenant_id = $1 AND run_id = $2`, p.TenantID, run))
		if err != nil {
			return err
		}
		if sp == nil {
			return refusePay(http.StatusNotFound, "not_found", "No such withdrawal.")
		}
		out = youWithdrawalView{RunID: run, RequestID: strings.TrimPrefix(sp.Key, "withdraw:"), AmountKobo: sp.Amount, To: sp.To, At: sp.At, State: "sending"}
		if sp.Outcome != nil {
			out.State, out.Words = *sp.Outcome, deref(sp.Words)
			return nil
		}
		var status *string
		if err := tx.QueryRow(ctx, `SELECT (SELECT status FROM runs WHERE id = $1)`, run).Scan(&status); err != nil {
			return err
		}
		switch deref(status) {
		case "needs_reconciliation":
			out.State = "checking"
		case "completed", "failed", "cancelled", "":
			// Ended, not told yet: as it will be told.
			o, words, err := withdrawOutcomeTx(ctx, tx, run, deref(status), sp)
			if err != nil {
				return err
			}
			out.State, out.Words = o, words
		}
		return nil
	})
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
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
// It is headed with the wallet's own account number, bank and name, in
// full: it is the person's own statement, and the number is on their
// Wallet page (a landlord asks for them).
func (s *Server) youStatement(w http.ResponseWriter, r *http.Request) {
	r = youMoneyQuery(r)
	if rc := chi.RouteContext(r.Context()); rc != nil {
		rc.URLParams.Add("kind", "log")
	}
	var m *receiveMoney
	var name string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if m, err = loadReceiveMoney(r.Context(), tx, principalFrom(r.Context()).TenantID); err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `SELECT name FROM tenants WHERE id = $1`, principalFrom(r.Context()).TenantID).Scan(&name)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	var acct *statementAccount
	if m != nil && m.AccountNumber != nil {
		acct = &statementAccount{Name: deref(m.AccountName), Number: *m.AccountNumber, Bank: deref(m.BankName)}
		if acct.Name == "" {
			acct.Name = name
		}
	}
	s.moneyExportOf(w, r, acct)
}

// --- the person's own daily limit ---

func (s *Server) getYouPayLimit(w http.ResponseWriter, r *http.Request) {
	p, ok := youPerson(r)
	if !ok {
		s.payFail(w, r, errNotYou)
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
			out["daily_limit_kobo"], out["spent_today_kobo"] = own, today.All
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// putYouPayLimit is PUT /v1/me/pay-limit {daily_limit_kobo, pin? |
// passkey?}: the person's own most a day out of their wallet (null: none
// of their own). Lowering it (or setting one where there was none) needs
// nothing more; raising it or taking it away needs the PIN or a passkey
// asked for you.pay_limit (403 step_up otherwise), as someone holding the
// phone could otherwise lift the person's own guard. 409 no_wallet before
// the wallet is opened.
func (s *Server) putYouPayLimit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DailyLimitKobo *int64 `json:"daily_limit_kobo"`
		youProofIn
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
	var was *int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT pay_limit_kobo FROM money_spaces WHERE tenant_id = $1`, p.TenantID).Scan(&was)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	raised := was != nil && (in.DailyLimitKobo == nil || *in.DailyLimitKobo > *was)
	with := ""
	if raised {
		var ok bool
		if with, ok = s.youProof(w, r, youPayLimitOp, 0, in.youProofIn, func(action string, detail map[string]any) error {
			return s.tx(r, func(tx pgx.Tx) error { return auditTx(r, tx, action, "you", detail) })
		}); !ok {
			return
		}
	}
	var today youSpent
	if err := s.tx(r, func(tx pgx.Tx) error {
		// Compared with what it is now, under the row's lock: a raise
		// confirmed for one limit is never applied over another.
		var now *int64
		if err := tx.QueryRow(r.Context(), `SELECT pay_limit_kobo FROM money_spaces WHERE tenant_id = $1 FOR UPDATE`, p.TenantID).Scan(&now); err != nil {
			return err
		}
		if (now == nil) != (was == nil) || now != nil && *now != *was {
			return refusePay(http.StatusConflict, "changed", "Your daily limit changed just now: look at it again.")
		}
		if _, err := tx.Exec(r.Context(), `UPDATE money_spaces SET pay_limit_kobo = $2, updated_at = now() WHERE tenant_id = $1`, p.TenantID, in.DailyLimitKobo); err != nil {
			return err
		}
		var err error
		if today, err = youSpentTodayTx(r.Context(), tx); err != nil {
			return err
		}
		detail := map[string]any{"daily_limit_kobo": in.DailyLimitKobo, "was": was}
		if with != "" {
			detail["confirmed_with"] = with
		}
		return auditTx(r, tx, "you.pay_limit", "you", detail)
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"daily_limit_kobo": in.DailyLimitKobo, "spent_today_kobo": today.All})
}
