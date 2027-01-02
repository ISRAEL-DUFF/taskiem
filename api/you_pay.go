package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Paying on You (docs/spec/personal-money.md §5 Send and Bills, §6;
// phase 2): the business's payment and purchase handlers mounted under
// /v1/me/, each run as the owner of the person's money space (asYou), so
// /v1/me/payments is always the person's own money, from their own
// session or a business one, and a business's /v1/payments stays the
// business's.
//
//   - One owner, no approvals: any account number may be paid after the
//     bank names it; the person's own saved things (Mine) and Smartos are
//     the payees; no owner's OK, no staff limits (confirmCheckTx asks
//     none of an owner).
//   - What holds: the wallet's tier (TIER_1: ₦50,000 a payment and a
//     day), the PIN's caps (₦100,000 a payment and ₦200,000 a day across
//     You and every business), the fingerprint's (₦500,000), and the
//     person's own daily limit, counting withdrawals, payments and bills
//     together (youSpentTodayTx), checked as it is prepared and again as
//     it is confirmed, under the money space's payments lock, which a
//     withdrawal takes too.
//   - A payment or a purchase may carry its request's key
//     (Idempotency-Key): asked again with it, the payment it made is the
//     answer (200); asked with another request, 409 key_reused. A confirm
//     asked again of a payment the person already confirmed answers it as
//     it stands (200), with nothing sent again.
//   - Confirming needs a proved device (refuseUnproved), as every money
//     move on You does.
//   - A rider, a staff member or an order's refund are a business's: 400
//     payee on You. Nobody is told in a chat of theirs (there is no staff
//     or rider); Send them a receipt and Share are the person's.

// isMoneySpace says whether tenant is a person's money space.
func (s *Server) isMoneySpace(ctx context.Context, tenant uuid.UUID) (bool, error) {
	var yes bool
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		yes, err = isMoneySpaceTx(ctx, tx, tenant)
		return err
	})
	return yes, err
}

// knownSpace says, without asking the database, whether tenant is a
// person's money space when the request's principal acts in it (asYou
// marks one; a business's principal never acts in a money space, which
// has no memberships); known is false without such a principal (a
// workflow's, a worker's).
func knownSpace(ctx context.Context, tenant uuid.UUID) (space, known bool) {
	if p := principalFrom(ctx); p != nil && p.TenantID == tenant {
		return p.you, true
	}
	return false, false
}

// inMoneySpace is isMoneySpace, from the principal when it knows.
func (s *Server) inMoneySpace(ctx context.Context, tenant uuid.UUID) (bool, error) {
	if space, known := knownSpace(ctx, tenant); known {
		return space, nil
	}
	return s.isMoneySpace(ctx, tenant)
}

// isMoneySpaceTx says whether tenant (in the transaction's scope) is a
// person's money space.
func isMoneySpaceTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	var yes bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tenants WHERE id = $1 AND kind = 'personal')`, tenant).Scan(&yes)
	return yes, err
}

// youPayFitsTx refuses, in a person's money space, a payment or purchase
// over the wallet's tier or the person's own daily limit, given what left
// today; nil in a business. x is not counted in today's (it is not
// confirmed yet).
func youPayFitsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x payment) error {
	if space, known := knownSpace(ctx, tenant); known && !space {
		return nil // a business's: nothing to ask
	}
	var own *int64
	var tier *string
	err := tx.QueryRow(ctx, `SELECT m.pay_limit_kobo, r.tier FROM money_spaces m LEFT JOIN receive_money r ON r.tenant_id = m.tenant_id WHERE m.tenant_id = $1`, tenant).
		Scan(&own, &tier)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	today, err := youSpentTodayTx(ctx, tx)
	if err != nil {
		return err
	}
	// A share of a group's bill is held to the tier's day too: iswallet checks
	// a transfer against it (pay-together.md §3.2).
	free := x.Route == "wallet" && (x.Pays == nil || x.Pays.Kind != "together")
	return youLimitsFit(x.AmountKobo, today, deref(tier), own, free)
}

func (s *Server) youPayRoutes(r chi.Router) {
	// Every route but the list needs the wallet: before it, 409 no_wallet.
	// A page inside Telegram reaches what an app asked for only.
	y := func(h http.HandlerFunc) http.HandlerFunc { return s.asYou(false, s.youWalletOpen(s.tgPagePays(h))) }
	confirm := func(h http.HandlerFunc) http.HandlerFunc { return y(s.youConfirmOnce(h)) }
	r.Get("/me/payments", s.asYou(false, s.listPayments))
	r.Get("/me/payments/banks", y(s.listPayBanks))
	r.Get("/me/payments/balance", y(s.getPayBalance))
	r.Post("/me/payments/name-check", y(s.payNameCheck))
	r.Post("/me/payments/read", y(s.readPayment))
	r.Post("/me/payments", y(s.createYouPayment))
	r.Get("/me/payments/{id}", y(s.getPayment))
	r.Post("/me/payments/{id}/confirm", confirm(s.confirmPayment))
	r.Post("/me/payments/{id}/fingerprint", y(s.youProved(s.fingerprintChallenge)))
	r.Post("/me/payments/{id}/fingerprint/confirm", confirm(s.confirmPaymentFingerprint))
	r.Post("/me/payments/{id}/cancel", y(s.cancelPayment))
	r.Post("/me/payments/{id}/again", y(s.youPaysAgain(s.payAgain)))
	r.Get("/me/payments/{id}/choices", y(s.paymentChoices))
	r.Post("/me/payments/{id}/change", y(s.changePaymentPart))
	r.Get("/me/payments/{id}/add-to-saved", y(s.getAddToSaved))
	r.Post("/me/payments/{id}/add-to-saved", y(s.answerAddToSaved))
	r.Get("/me/payments/{id}/receipt", y(s.getPaymentReceipt))
	r.Get("/me/payments/{id}/receipt/pdf", y(s.getPaymentReceiptPDF))
	r.Post("/me/payments/{id}/share", y(s.sharePaymentReceipt))
	r.Get("/me/bills/billers", y(s.listBillBillers))
	r.Get("/me/bills/billers/{id}/products", y(s.listBillProducts))
	r.Post("/me/bills/validate", y(s.validateBillCustomer))
	r.Post("/me/bills/purchases", y(s.createYouBill))
}

// youWalletOpen refuses a route on You that pays before the person's
// wallet is open (409 no_wallet): their money space may be there for the
// Taskiem chat or Smartos alone.
func (s *Server) youWalletOpen(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var open bool
		if err := s.tx(r, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM receive_money WHERE tenant_id = $1 AND wallet_id IS NOT NULL)`, principalFrom(r.Context()).TenantID).Scan(&open)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if !open {
			s.payFail(w, r, errNoWallet)
			return
		}
		h(w, r)
	}
}

// youProved holds a route on You that leads to moving money to a proved
// device (refuseUnproved): a session made by a code to the phone, on a
// device with no second proof, of someone who could give one, is refused.
func (s *Server) youProved(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.refuseUnproved(w, r) {
			return
		}
		h(w, r)
	}
}

// youConfirmOnce holds a confirm on You to a proved device, and answers a
// confirm asked again of a payment the person already confirmed (and
// whose run has their OK) with the payment as it stands (200), nothing
// sent again.
func (s *Server) youConfirmOnce(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.refuseUnproved(w, r) {
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		p := principalFrom(r.Context())
		var x payment
		done := false
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			if x, err = scanPayment(tx.QueryRow(r.Context(), `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id)); err != nil {
				return err
			}
			if x.Status == "prepared" || x.ConfirmedBy == nil || *x.ConfirmedBy != p.Actor() {
				return nil
			}
			awaits, err := awaitsPayerTx(r.Context(), tx, x, p)
			done = !awaits
			return err
		}); err != nil {
			s.payFail(w, r, err)
			return
		}
		if done {
			writeJSON(w, http.StatusOK, map[string]any{"payment": x, "already": true})
			return
		}
		h(w, r)
	}
}

// youSumPayee is a payee's name as a request's sum reads it: "@Adeyemi"
// and "adeyemi" are one saved thing.
func youSumPayee(name string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name), "@"))
}

// youRequestSum is what a request asked, as its key keeps it: the body's
// fields, in order (the payee's name as youSumPayee reads it).
func youRequestSum(v any) string {
	raw, _ := json.Marshal(v)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// youRequestKey is the request's Idempotency-Key, "" without one; false
// once it answered a key too long.
func (s *Server) youRequestKey(w http.ResponseWriter, r *http.Request) (string, bool) {
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) > 80 {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "key_too_long", "The payment's key (Idempotency-Key) is longer than 80 characters."))
		return "", false
	}
	return key, true
}

// keyedPaymentTx is the payment a request's key made, if any.
func keyedPaymentTx(ctx context.Context, tx pgx.Tx, key string) (*payment, string, error) {
	var id uuid.UUID
	var sum string
	err := tx.QueryRow(ctx, `SELECT id, request_sum FROM payments WHERE request_key = $1`, key).Scan(&id, &sum)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id))
	return &x, sum, err
}

// youKeyedAnswer answers a request whose key made payment x: 200 with it
// when the request is the same, else 409 key_reused saying what it was.
func (s *Server) youKeyedAnswer(w http.ResponseWriter, r *http.Request, x *payment, sum, asked string) {
	if sum != asked {
		s.payFail(w, r, refusePay(http.StatusConflict, "key_reused", fmt.Sprintf("That key was used for %s to %s: for another payment, start a new one.",
			invoicing.Naira(x.AmountKobo), payeeWords(*x))))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"payment": x})
}

// youPrepareOnce prepares a payment or purchase on You once per key: the
// key looked up first (asked again: the payment it made, or key_reused);
// a payment prepared meanwhile under the same key by another request
// wins, and this one's is let go.
func (s *Server) youPrepareOnce(w http.ResponseWriter, r *http.Request, key, sum string, prepare func() (payment, error), audit map[string]any) {
	ctx := r.Context()
	if key != "" {
		var have *payment
		var was string
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			have, was, err = keyedPaymentTx(ctx, tx, key)
			return err
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if have != nil {
			s.youKeyedAnswer(w, r, have, was, sum)
			return
		}
	}
	x, err := prepare()
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	var won *payment
	var wonSum string
	if err := s.tx(r, func(tx pgx.Tx) error {
		if key != "" {
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "pay-request:"+principalFrom(ctx).TenantID.String()+":"+key); err != nil {
				return err
			}
			var err error
			if won, wonSum, err = keyedPaymentTx(ctx, tx, key); err != nil {
				return err
			}
			if won != nil {
				_, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', reason = 'Asked for twice: the first is kept.', finished_at = now() WHERE id = $1 AND status = 'prepared'`, x.ID)
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE payments SET request_key = $2, request_sum = $3 WHERE id = $1`, x.ID, key, sum); err != nil {
				return err
			}
		}
		audit["amount_kobo"], audit["purpose"] = x.AmountKobo, x.Purpose
		return auditTx(r, tx, "payment.prepare", x.ID.String(), audit)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if won != nil {
		s.youKeyedAnswer(w, r, won, wonSum, sum)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"payment": x})
}

// youPayBody is POST /v1/me/payments's body: a payment as the business's
// (payIn), to a saved thing of the person's (saved_id or payee, Mine) or
// an account number and bank; never a rider, a staff member or an order.
type youPayBody struct {
	payIn
	RiderID        *uuid.UUID `json:"rider_id"`
	StaffID        *uuid.UUID `json:"staff_id"`
	OrderReference string     `json:"order_reference"`
	// What is paid instead of a payee (phase 5, you_pays.go): one of a
	// business's order, its invoice, or a friend's share card.
	youPaysReq
}

// createYouPayment is POST /v1/me/payments: a payment prepared from the
// person's wallet, once per Idempotency-Key. Its diary line always goes
// to their Taskiem chat on You (where "" or "taskiem", as diaryWhere reads
// it for any person; a money space has no business's conversation, so a
// link id is refused, 400 where).
func (s *Server) createYouPayment(w http.ResponseWriter, r *http.Request) {
	var in youPayBody
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.RiderID != nil || in.StaffID != nil || in.OrderReference != "" {
		s.payFail(w, r, errYouPayee)
		return
	}
	key, ok := s.youRequestKey(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	if p.AuthMethod == miniAppMethod && in.App == nil {
		s.payFail(w, r, errTGPagePays)
		return
	}
	if in.given() > 0 {
		// An order, an invoice or a share card: what is due on it, where it
		// goes; no payee of the person's own with it.
		pi := in.payIn
		if pi.SavedID != nil || pi.Payee != "" || pi.PayeeWords != "" || pi.AccountNumber != "" || pi.BankName != "" || pi.Mine {
			s.payFail(w, r, refusePay(http.StatusBadRequest, "payee", "Pay an order, an invoice or a share card, or a payee: one of them."))
			return
		}
		from := pi.From
		if from == "" {
			from = "tools"
		}
		sum := struct {
			youPaysReq
			Amount int64  `json:"amount_kobo"`
			Where  string `json:"where"`
		}{in.youPaysReq, pi.AmountKobo, pi.Where}
		s.youPrepareOnce(w, r, key, youRequestSum(sum), func() (payment, error) {
			return s.youPaysPrepare(r.Context(), p, in.youPaysReq, pi.AmountKobo, from, pi.Where)
		}, map[string]any{"pays": in.kind(), "via": "you"})
		return
	}
	pi := in.payIn
	pi.Mine = pi.Mine || pi.AccountNumber == ""
	sum := pi
	sum.Payee, sum.AccountNumber = youSumPayee(pi.Payee), strings.Join(strings.Fields(pi.AccountNumber), "")
	s.youPrepareOnce(w, r, key, youRequestSum(sum), func() (payment, error) {
		return s.preparePayment(r.Context(), p.TenantID, p.UserID, true, pi, p.Actor())
	}, map[string]any{"payee": pi.Payee, "personal": pi.Mine, "via": "you"})
}

// errYouPayee: a business's payee asked for on You.
var errYouPayee = refusePay(http.StatusBadRequest, "payee", "On You, pay one of your saved things or an account number.")

// createYouBill is POST /v1/me/bills/purchases: a purchase prepared from
// the person's wallet, once per Idempotency-Key; @names are their own
// saved things.
func (s *Server) createYouBill(w http.ResponseWriter, r *http.Request) {
	var in billIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	key, ok := s.youRequestKey(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	sum := in
	sum.Payee, sum.Customer = youSumPayee(in.Payee), strings.Join(strings.Fields(in.Customer), "")
	s.youPrepareOnce(w, r, key, youRequestSum(sum), func() (payment, error) {
		return s.prepareBill(r.Context(), p.TenantID, p.UserID, in, p.Actor())
	}, map[string]any{"kind": "bill", "category": in.Category, "via": "you"})
}

// youPayFailWords are why the wallet refused: its limit for today, and its
// balance. taskiem_ops_purchases (02140) knows them too.
var youPayFailWords = []string{
	"Your wallet's limit for today is reached: nothing left your wallet.",
	"Your wallet does not hold enough for it and the bank's fee: nothing left your wallet.",
}

// youPayFailedWordsTx, in a person's money space, writes why payment id
// failed in their words when its run's payment step said (iswallet's
// LIMIT_EXCEEDED: the wallet's limit for today; INSUFFICIENT_FUNDS); a
// business's payments are left as they were.
func youPayFailedWordsTx(ctx context.Context, tx pgx.Tx, tenant, id, run uuid.UUID) error {
	if space, err := isMoneySpaceTx(ctx, tx, tenant); err != nil || !space {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT payload FROM run_events WHERE run_id = $1 AND type = 'StepFailed'
		AND step_id IN ('pay', 'pay_wallet', 'pay_bank_after', 'pay_bill') ORDER BY seq`, run)
	if err != nil {
		return err
	}
	payloads, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return err
	}
	rows, err = tx.Query(ctx, `SELECT DISTINCT step_id FROM run_events WHERE run_id = $1 AND type = 'StepFailed' AND step_id IN ('pay_wallet', 'pay_bank_after')`, run)
	if err != nil {
		return err
	}
	steps, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	words := ""
	if slices.Contains(steps, "pay_wallet") && !slices.Contains(steps, "pay_bank_after") {
		// Wallet to wallet that failed: no bank after it on You (youNoBankAfter).
		words = tr(lang.EN, "you.pay.wallet_not_paid")
	}
	for _, raw := range payloads {
		var p struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &p)
		switch {
		case payouts.Of(p.Error.Message) != nil:
			words = p.Error.Message
		case strings.Contains(p.Error.Message, "LIMIT_EXCEEDED"):
			words = youPayFailWords[0]
		case strings.Contains(p.Error.Message, "INSUFFICIENT_FUNDS"):
			words = youPayFailWords[1]
		}
	}
	if words == "" {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE payments SET reason = $2 WHERE id = $1 AND reason IS NULL`, id, words)
	return err
}

// Wallet to wallet, the wallet paid: each transfer that completed from a
// Taskiem wallet to another (paying people, a list, a workflow of the
// business's own: engine/runtime keepWalletTransfer) is kept in the
// payer's wallet_transfers_in, in the transaction that recorded it, and
// its line of money in is written here in the money log of the tenant
// holding the wallet paid (a business, or a person's money space, on
// hold too: the money reached it), once (moneylog.WalletTransferIn, keyed
// transfer:<the transfer's id>), from the payer by name. The person paid
// is then told as for any money in (TellMoneyIn). A wallet no tenant
// holds any more (a closed money space) gets no line: the transfer is
// logged as an error and counted in app_event_drops, as a deposit to it
// is (phase 1). What cannot be written now is tried again, later and
// later, by the sweep (WriteWalletTransfersIn, every 15 seconds).

// walletTransferEvery is how long a transfer whose line could not be
// written waits, doubled each time, up to a day.
const walletTransferEvery = 15 * time.Second

// WriteWalletTransfersIn writes the lines of the transfers due, every
// payer's, and answers how many were written. One payer that cannot be
// written now does not hold up the others.
func (s *Server) WriteWalletTransfersIn(ctx context.Context) (int, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_wallet_transfers_in_due(200)`)
	if err != nil {
		return 0, err
	}
	payers, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, payer := range payers {
		k, err := s.walletTransfersInOf(ctx, payer)
		n += k
		errs = append(errs, err)
	}
	return n, errors.Join(errs...)
}

// walletTransfersInOf writes the lines of payer's transfers due.
func (s *Server) walletTransfersInOf(ctx context.Context, payer uuid.UUID) (int, error) {
	type due struct {
		id, to string
		amount int64
		at     time.Time
		tries  int
	}
	var list []due
	var name string
	var account *string
	hold := false
	if err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
		// The payer's name, and their wallet's own account number: the
		// line's payer, what a refund back would be paid to.
		if err := tx.QueryRow(ctx, `SELECT t.name, r.account_number FROM tenants t LEFT JOIN receive_money r ON r.tenant_id = t.id WHERE t.id = $1`,
			payer).Scan(&name, &account); err != nil {
			return err
		}
		var err error
		if hold, err = s.youPaysHold(ctx, tx, payer); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT transfer_id, to_wallet, amount_kobo, occurred_at, tries FROM wallet_transfers_in
			WHERE tenant_id = $1 AND done_at IS NULL AND next_at <= now() ORDER BY occurred_at LIMIT 50`, payer)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
			var d due
			return d, r.Scan(&d.id, &d.to, &d.amount, &d.at, &d.tries)
		})
		return err
	}); err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		if hold && time.Since(d.at) < youPaysHoldFor {
			// An order or invoice paid wallet to wallet whose end is being
			// recorded: its line waits a moment, to be counted as written.
			continue
		}
		outcome, err := s.walletTransferIn(ctx, payer, name, deref(account), d.id, d.to, d.amount, d.at)
		if err != nil {
			s.warn("payments: the wallet paid, its own line; tried again later", "payer", payer, "err", err)
			wait := walletTransferEvery << min(d.tries, 13)
			if e := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE wallet_transfers_in SET tries = tries + 1, next_at = now() + $3::interval WHERE tenant_id = $1 AND transfer_id = $2 AND done_at IS NULL`,
					payer, d.id, min(wait, 24*time.Hour).String())
				return err
			}); e != nil {
				err = errors.Join(err, e)
			}
			errs = append(errs, err)
			continue
		}
		if err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE wallet_transfers_in SET done_at = now(), outcome = $3 WHERE tenant_id = $1 AND transfer_id = $2 AND done_at IS NULL`, payer, d.id, outcome)
			return err
		}); err != nil {
			// Written, not marked: written again next time is the same line.
			errs = append(errs, err)
			continue
		}
		if outcome == "written" {
			n++
		}
	}
	return n, errors.Join(errs...)
}

// walletTransferIn writes one transfer's line in the money log of the
// wallet paid: "written" (or found there already), or "dropped" when no
// tenant that is not deleted holds the wallet.
func (s *Server) walletTransferIn(ctx context.Context, payer uuid.UUID, name, account, id, wallet string, amount int64, at time.Time) (string, error) {
	var to *uuid.UUID
	if err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_wallet_tenant($1)`, wallet).Scan(&to)
	}); err != nil {
		return "", err
	}
	if to == nil {
		// The money reached a wallet whose holder is gone (a person who
		// deleted their account): nobody sees it in Taskiem. An alarm for
		// operators, unless it is test money.
		if s.Logger != nil {
			s.Logger.Error("payments: a transfer reached a Taskiem wallet no tenant holds; no line written", "payer", payer, "amount_kobo", amount)
		}
		if m, err := s.receiveMoneyOf(ctx, payer); err != nil {
			return "", err
		} else if m == nil || m.Mode == "live" {
			if err := moneywatch.Raise(ctx, s.Store.Pool, moneywatch.Alarm{Kind: moneywatch.NoOwner, Ref: "transfer:" + id, AmountKobo: &amount,
				Detail: map[string]string{"wallet": wallet, "from_tenant": payer.String()}}); err != nil {
				return "", err
			}
		}
		if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_app_event_dropped('iswallet', 'wallet_transfer_in')`); err != nil {
			return "", err
		}
		return "dropped", nil
	}
	e := moneylog.WalletTransferIn(runtime.WalletTransferChannel, id, amount, name, account, &at)
	// A cancelled order's money coming back from its seller.
	var refund string
	if err := s.tenantTx(ctx, payer, func(tx pgx.Tx) error {
		var err error
		refund, err = refundOfTransferTx(ctx, tx, payer, id)
		return err
	}); err != nil {
		return "", err
	}
	// An order or invoice paid from a wallet on You: counted with its line.
	pays, err := s.youPaysOnLine(ctx, payer, id)
	if err != nil {
		return "", err
	}
	if pays != nil && (pays.business == nil || *pays.business != *to) {
		pays = nil
	}
	// A linked supplier's bill paid from a business's wallet: counted
	// towards the supplier's invoice the same way (bill_wallet.go).
	var bill *links.WalletPayment
	if pays == nil {
		if bill, err = s.billPaysOnLine(ctx, payer, id); err != nil {
			return "", err
		}
		if bill != nil && bill.Supplier != *to {
			bill = nil
		}
		if bill != nil {
			row := billPaysRow(*bill)
			pays = &row
		}
	}
	var after func(context.Context) error
	counted := ""
	err = s.tenantTx(ctx, *to, func(tx pgx.Tx) error {
		after, counted = nil, ""
		// The same transfer heard another way (by its bare id, or as a
		// credit's): one line already (moneylog.WalletTransferIn).
		var heard bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND channel = $2 AND direction = 'in'
			AND (reference = $3 OR credit_id = $3))`, *to, e.Channel, id).Scan(&heard); err != nil || heard {
			return err
		}
		entry, _, err := s.moneyLog().RecordTx(ctx, tx, *to, e)
		if err != nil {
			return err
		}
		if refund != "" {
			return refundLineTx(ctx, tx, *to, entry, name, refund)
		}
		if pays == nil {
			return nil
		}
		if after, counted, err = s.youPaysCountTx(ctx, tx, *to, *pays, entry); err != nil {
			return err
		}
		if counted == "not_counted" && bill != nil {
			// The order it pays was cancelled meanwhile: the money goes back
			// by itself (link_pay_now.go).
			back, err := links.LateMoneyTx(ctx, tx, *to, bill.Invoice, entry)
			if back {
				counted = "going_back"
			}
			return err
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	// More in the wallet: refunds waiting for it go.
	s.retryRefunds(ctx, *to)
	if after != nil {
		if err := after(ctx); err != nil {
			s.warn("you: an order or invoice paid from a wallet, after", "business", *to, "err", err)
		}
	}
	if counted != "" && bill != nil {
		if counted != "not_counted" {
			s.billPaysSettled(ctx, payer, *bill)
		}
	} else if counted != "" {
		if err := youPaysSettled(ctx, s, payer, pays.payment, counted); err != nil {
			s.warn("you: marking what a wallet paid settled", "payment", pays.payment, "err", err)
		}
	}
	return "written", nil
}

// warn logs a warning where the server has a logger (the workers' payments
// operations may have none).
func (s *Server) warn(msg string, args ...any) {
	if s.Logger != nil {
		s.Logger.Warn(msg, args...)
	}
}

// youPaymentOf reports whether payment id is one of the person's money
// space's; 404 (answered) when it is not, or they have none.
func (s *Server) youPaymentOf(w http.ResponseWriter, r *http.Request, person, id uuid.UUID) bool {
	space, err := s.moneySpaceOf(r.Context(), person)
	if err != nil {
		s.fail(w, r, err)
		return false
	}
	found := false
	if space != uuid.Nil {
		if err := s.tenantTx(r.Context(), space, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM payments WHERE id = $1 AND tenant_id = $2)`, id, space).Scan(&found)
		}); err != nil {
			s.fail(w, r, err)
			return false
		}
	}
	if !found {
		writeErr(w, http.StatusNotFound, "not found")
	}
	return found
}
