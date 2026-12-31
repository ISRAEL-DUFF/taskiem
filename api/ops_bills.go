package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/capability"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Airtime, data, electricity and TV (docs/operator-console.md#airtime-and-bills),
// and riders' pay and cash that stand still (#rider-pay). Staff see what was
// bought and how it stands, never a meter's token, whose number it was, or
// the words of a provider's refusal. Asking iswallet again does what its own
// notice would have done; a token goes to its buyer and to nobody else.

func (s *Server) opsBillRoutes(r chi.Router) {
	r.Get("/purchases", s.opsPurchases)
	r.Post("/purchases/find", s.opsPurchaseFind)
	r.Get("/purchases/{id}", s.opsPurchase)
	r.Post("/purchases/{id}/look", s.opsPurchaseLook)
	r.Post("/purchases/{id}/token", s.opsPurchaseToken)
	r.Get("/rider-pay", s.opsRiderPay)
	r.Post("/tenants/{id}/rider-pay/remind", s.opsRiderPayRemind)
}

// opsBiller is how one biller does.
type opsBiller struct {
	Category   string `json:"category"`
	Biller     string `json:"biller"`
	Week       int64  `json:"week"`
	WeekFailed int64  `json:"week_failed"`
	// WeekTheirs are those the buyer's side stopped: money, a limit, a number.
	WeekTheirs int64      `json:"week_theirs"`
	Day        int64      `json:"day"`
	DayFailed  int64      `json:"day_failed"`
	DayTheirs  int64      `json:"day_theirs"`
	Waiting    int64      `json:"waiting"` // for an hour or more
	Oldest     *time.Time `json:"oldest"`
}

// failing is that a biller fails most of what is bought of it now: more than
// half in a day, of five or more.
func (b opsBiller) failing() bool {
	tried := b.Day - b.DayTheirs
	return tried >= 5 && 2*b.DayFailed > tried
}

type opsLinkBills struct {
	Paid      int64      `json:"paid"` // in 30 days
	Late      int64      `json:"late"`
	Unknown   int64      `json:"unknown"`
	Unmatched int64      `json:"unmatched"`
	Oldest    *time.Time `json:"oldest"`
}

// opsWalletPays are orders and invoices people paid from their wallets.
type opsWalletPays struct {
	Paid      int64      `json:"paid"` // and counted, in 30 days
	Late      int64      `json:"late"`
	Slow      int64      `json:"slow"`
	Unmatched int64      `json:"unmatched"`
	Oldest    *time.Time `json:"oldest"`
}

func (s *Server) opsBillers(ctx context.Context, tx pgx.Tx) ([]opsBiller, error) {
	return opsRows[opsBiller](ctx, tx, `SELECT * FROM taskiem_ops_purchases()`)
}

// opsPurchases is GET /purchases: how billers do, and bills between
// businesses.
func (s *Server) opsPurchases(w http.ResponseWriter, r *http.Request) {
	type biller struct {
		opsBiller
		Failing bool `json:"failing"`
	}
	list := []biller{}
	var links []opsLinkBills
	var pays []opsWalletPays
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		bs, err := s.opsBillers(r.Context(), tx)
		if err != nil {
			return err
		}
		for _, b := range bs {
			list = append(list, biller{b, b.failing()})
		}
		if links, err = opsRows[opsLinkBills](r.Context(), tx, `SELECT * FROM taskiem_ops_link_bills()`); err != nil {
			return err
		}
		pays, err = opsRows[opsWalletPays](r.Context(), tx, `SELECT * FROM taskiem_ops_wallet_pays()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"billers": list, "between": links[0], "from_wallets": pays[0]})
}

// --- one purchase ---

// opsPurchaseView is a purchase as staff see it.
type opsPurchaseView struct {
	ID uuid.UUID `json:"id"`
	// Reference is what its receipt shows.
	Reference string `json:"reference"`
	// Business is whose it is, or Person who bought it from their own wallet.
	Business *opsPartyRef `json:"business"`
	Person   *uuid.UUID   `json:"person"`
	Category string       `json:"category"`
	Biller   string       `json:"biller"`
	Product  *string      `json:"product"`
	Prepaid  bool         `json:"prepaid"`
	Amount   int64        `json:"amount_kobo"`
	Status   string       `json:"status"`
	// Why it failed, in Taskiem's own words; "other" when a provider's words
	// say why, which staff are not shown.
	Why     string     `json:"why"`
	At      time.Time  `json:"at"`
	EndedAt *time.Time `json:"ended_at"`
	Run     *uuid.UUID `json:"run_id"`
	// Stuck is that nobody knows how it ended: Finance settles it.
	Stuck    bool       `json:"stuck"`
	HasToken bool       `json:"has_token"`
	Resent   *time.Time `json:"token_sent_again_at"`

	tenant uuid.UUID
	pay    payment
	runs   string // its run's status
	env    string
}

type opsPartyRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

const (
	opsNoPurchase = "no purchase of airtime, data, electricity or TV has that number"
	// tokenNudge is what staff_nudges keeps a token sent again under.
	tokenNudge = "token:"
)

// purchaseWhy says why a purchase failed where Taskiem's own words do.
func purchaseWhy(x payment) string {
	why := strings.TrimSpace(deref(x.Reason))
	switch {
	case x.Status != "failed":
		return ""
	case iswallet.IsBillRefusal(why), payouts.Of(why) != nil, slices.Contains(youPayFailWords, why):
		return why
	case strings.HasPrefix(why, "It was not delivered, and the money is back"):
		return why // staff's own, on settling it
	}
	return "other"
}

// opsPurchaseTx reads one, in its own scope.
func opsPurchaseTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, person *uuid.UUID, id uuid.UUID) (*opsPurchaseView, error) {
	x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND kind = 'bill'`, id))
	if err != nil {
		return nil, err
	}
	v := &opsPurchaseView{ID: x.ID, Reference: receiptReference(x.ID), Person: person, Amount: x.AmountKobo, Status: x.Status, Why: purchaseWhy(x), At: x.CreatedAt, EndedAt: x.FinishedAt,
		Run: x.RunID, tenant: tenant, pay: x}
	if b := x.Bill; b != nil {
		v.Category, v.Biller, v.Product, v.Prepaid, v.HasToken = b.Category, b.Biller, b.Product, deref(b.MeterType) == "prepaid", b.HasToken
	}
	if person == nil {
		v.Business = &opsPartyRef{ID: tenant}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&v.Business.Name); err != nil {
			return nil, err
		}
	}
	if x.RunID != nil {
		if err := tx.QueryRow(ctx, `SELECT status, environment FROM runs WHERE id = $1`, *x.RunID).Scan(&v.runs, &v.env); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	v.Stuck = x.Status == "unknown" || x.Status == "sending" && v.runs == "needs_reconciliation"
	return v, nil
}

// opsPurchasesTx lists a business's or a person's own of the last 30 days,
// the latest first.
func opsPurchasesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, person *uuid.UUID) ([]*opsPurchaseView, error) {
	rows, err := tx.Query(ctx, `SELECT id FROM payments WHERE tenant_id = $1 AND kind = 'bill' AND status NOT IN ('prepared', 'cancelled')
		AND created_at > now() - interval '30 days' ORDER BY created_at DESC LIMIT 10`, tenant)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	out := []*opsPurchaseView{}
	for _, id := range ids {
		v, err := opsPurchaseTx(ctx, tx, tenant, person, id)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// opsPersonPurchasesTx are a person's own, from their account; empty for one
// with no wallet.
func opsPersonPurchasesTx(ctx context.Context, tx pgx.Tx, widen func(uuid.UUID) error, person uuid.UUID) ([]*opsPurchaseView, error) {
	var space *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_money_space($1)`, person).Scan(&space); err != nil || space == nil {
		return []*opsPurchaseView{}, err
	}
	if err := widen(*space); err != nil {
		return nil, err
	}
	return opsPurchasesTx(ctx, tx, *space, &person)
}

// opsPurchasesOf are the purchases between two ids: one, or the few that a
// receipt's twelve characters may stand for.
func (s *Server) opsPurchasesOf(ctx context.Context, from, to uuid.UUID) ([]*opsPurchaseView, error) {
	type whose struct {
		ID     uuid.UUID
		Tenant uuid.UUID
		Person *uuid.UUID
	}
	var list []whose
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[whose](ctx, tx, `SELECT * FROM taskiem_ops_purchase_of($1, $2)`, from, to)
		return err
	}); err != nil {
		return nil, err
	}
	out := []*opsPurchaseView{}
	for _, p := range list {
		var v *opsPurchaseView
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.Tenant}, func(tx pgx.Tx) (err error) {
			v, err = opsPurchaseTx(ctx, tx, p.Tenant, p.Person, p.ID)
			return err
		})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

var (
	purchaseID  = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	purchaseRef = regexp.MustCompile(`^[0-9a-f]{12}$`)
)

// purchaseRange reads what a customer gives: the number on a receipt, or the
// purchase's own address or id.
func purchaseRange(said string) (from, to uuid.UUID, ok bool) {
	if m := purchaseID.FindString(said); m != "" {
		id := uuid.MustParse(m)
		return id, id, true
	}
	ref := strings.ToLower(strings.Map(func(c rune) rune {
		if c == ' ' || c == '-' {
			return -1
		}
		return c
	}, said))
	if !purchaseRef.MatchString(ref) {
		return from, to, false
	}
	return uuid.MustParse(ref + strings.Repeat("0", 20)), uuid.MustParse(ref + strings.Repeat("f", 20)), true
}

// opsPurchaseFind is POST /purchases/find.
func (s *Server) opsPurchaseFind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number string `json:"number"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	from, to, ok := purchaseRange(req.Number)
	if !ok {
		writeErr(w, http.StatusUnprocessableEntity, "give the 12 characters after Reference on its receipt, or the purchase's own address")
		return
	}
	list, err := s.opsPurchasesOf(r.Context(), from, to)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	ids := []string{}
	for _, v := range list {
		ids = append(ids, v.ID.String())
	}
	if err := ops.Audit(r.Context(), s.Store.Pool, operatorFrom(r.Context()).Actor(), "ops.purchase.find", "", map[string]any{"found": ids}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"purchases": list})
}

// opsPurchaseBy reads the one the address names, answering when there is none.
func (s *Server) opsPurchaseBy(w http.ResponseWriter, r *http.Request) *opsPurchaseView {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, opsNoPurchase)
		return nil
	}
	list, err := s.opsPurchasesOf(r.Context(), id, id)
	if err != nil {
		s.opsDBFail(w, r, err)
		return nil
	}
	if len(list) == 0 {
		writeErr(w, http.StatusNotFound, opsNoPurchase)
		return nil
	}
	return list[0]
}

func (s *Server) opsPurchase(w http.ResponseWriter, r *http.Request) {
	v := s.opsPurchaseBy(w, r)
	if v == nil {
		return
	}
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT taskiem_ops_nudged($1, $2)`, v.tenant, tokenNudge+v.ID.String()).Scan(&v.Resent)
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"purchase": v})
}

// opsPurchaseAct reads an action on a purchase: why, the passkey, and which.
func (s *Server) opsPurchaseAct(w http.ResponseWriter, r *http.Request, op string) (*opsPurchaseView, string) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return nil, ""
	}
	why, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, op, chi.URLParam(r, "id")) {
		return nil, ""
	}
	return s.opsPurchaseBy(w, r), why
}

// opsPurchaseRecordTx records an action on one, in the platform chain and its
// business's or person's own.
func opsPurchaseRecordTx(r *http.Request, tx pgx.Tx, v *opsPurchaseView, op string, detail map[string]any) error {
	actor := operatorFrom(r.Context()).Actor()
	if err := tenantAudit(r, tx, v.tenant, actor, strings.TrimPrefix(op, "ops."), v.ID.String(), detail); err != nil {
		return err
	}
	if v.Business != nil {
		detail["tenant"] = v.tenant
	} else {
		detail["person"] = v.Person
	}
	return ops.AuditTx(r.Context(), tx, actor, op, v.ID.String(), detail)
}

// opsPurchaseLook asks iswallet what became of a purchase, by the key it was
// sent under. One it has an end for goes on as if its own notice had come:
// the token kept, the buyer told. One whose run ended or stopped before
// anyone knew is left to be settled by two people.
func (s *Server) opsPurchaseLook(w http.ResponseWriter, r *http.Request) {
	v, why := s.opsPurchaseAct(w, r, "ops.purchase.look")
	if v == nil {
		return
	}
	ctx := r.Context()
	if v.Run == nil {
		writeErr(w, http.StatusConflict, "it was never sent: nothing was taken for it")
		return
	}
	ref := runtime.RunRef{ID: *v.Run, TenantID: v.tenant}
	steps, err := s.Store.SentPayments(ctx, ref)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	i := slices.IndexFunc(steps, func(st runtime.SentStep) bool { return st.Uses == "pay_bill" })
	if i < 0 {
		writeErr(w, http.StatusConflict, "nothing was sent for it, so nothing was taken: it waits for someone's yes, or stopped before that")
		return
	}
	worker := s.stuckWorker()
	a, err := worker.AskProvider(ctx, ref, steps[i].Step)
	if errors.Is(err, runtime.ErrNoReconcile) {
		writeErr(w, http.StatusConflict, "the company it was paid through cannot be asked")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status, _ := a.Payout["status"].(string)
	token, _ := a.Payout["token"].(string)
	came := "on_its_way"
	switch {
	case a.Error != "":
		came = "no_answer"
		s.Logger.Warn("ops: asking after a purchase", "payment", v.ID, "err", a.Error)
	case !a.Found:
		came = "no_record"
	case status == "settled":
		came = "delivered"
	case status == "failed":
		came = "failed"
	}
	ended := came == "delivered" || came == "failed"
	did := ""
	switch {
	case ended && v.Stuck:
		did = "settle"
	case ended && v.Status == "sending" && v.runs == "waiting":
		if err := s.purchaseMoves(context.WithoutCancel(ctx), v, a, came == "delivered"); err != nil {
			s.fail(w, r, err)
			return
		}
		did = "moved"
	case ended && v.Status == "sending" && (v.runs == "queued" || v.runs == "running"):
		did = "busy"
	case came == "delivered" && v.Status == "paid" && token != "" && !v.HasToken:
		if err := (&payOps{s: s}).Bill(context.WithoutCancel(ctx), v.tenant, *v.Run, v.ID, token, ""); err != nil {
			s.fail(w, r, err)
			return
		}
		did = "token"
	case ended && (came == "delivered") != (v.Status == "paid"):
		did = "differs"
	}
	rq := r.WithContext(context.WithoutCancel(ctx)) // it is done by now
	if err := s.opsTx(rq, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(v.tenant); err != nil {
			return err
		}
		return opsPurchaseRecordTx(rq, tx, v, "ops.purchase.look", map[string]any{"reason": why, "came": came, "did": did})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"came": came, "did": did, "provider": a.Provider})
}

// purchaseMoves tells the run that waits for a purchase's end how it ended,
// as the provider's own notice does (engine/ingest), with its line in the
// money log. That notice, if it comes later, is the same entry and wakes
// nothing.
func (s *Server) purchaseMoves(ctx context.Context, v *opsPurchaseView, a *runtime.ProviderAnswer, delivered bool) error {
	payout, _ := a.Payout["payout_id"].(string)
	if payout == "" {
		return errors.New("the provider gave no id for the purchase")
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{v.tenant}, func(tx pgx.Tx) error {
		return s.stuckWorker().RecordEndedPayoutTx(ctx, tx, a, delivered)
	}); err != nil {
		return err
	}
	name := capability.SettleOf("pay_bill").Failed
	if delivered {
		name = capability.SettleOf("pay_bill").Settled
	}
	fields := map[string]any{"payout_id": payout}
	for _, k := range []string{"token", "fee_kobo", "settled_at", "reason"} {
		if x, ok := a.Payout[k]; ok && x != nil && x != "" {
			fields[k] = x
		}
	}
	_, err := s.Store.DeliverSignal(ctx, v.tenant, v.env, capability.SignalName(a.Connector, name), payout, map[string]any{"event": name, "fields": fields})
	return err
}

// opsPurchaseToken sends a meter's token again to whoever bought it: in the
// chat it was first sent to, or as a notice that opens the purchase. Staff
// never see it.
func (s *Server) opsPurchaseToken(w http.ResponseWriter, r *http.Request) {
	v, why := s.opsPurchaseAct(w, r, "ops.purchase.token")
	if v == nil {
		return
	}
	if v.Status != "paid" {
		writeErr(w, http.StatusConflict, "it is not paid, so it has no token")
		return
	}
	if !v.HasToken {
		writeErr(w, http.StatusConflict, "Taskiem has no token for it: ask iswallet again first")
		return
	}
	ctx := r.Context()
	chat := v.Person != nil
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		chat = v.Person != nil
		if err := widen(v.tenant); err != nil {
			return err
		}
		token, err := s.billTokenTx(ctx, tx, v.tenant, v.ID)
		if err != nil {
			return err
		}
		if token == "" {
			return fmt.Errorf("%w: its token was erased with the person it was kept for", errConflict)
		}
		if err := opsNudgeTx(ctx, tx, v.tenant, tokenNudge+v.ID.String(), operatorFrom(ctx).Actor()); err != nil {
			return err
		}
		if v.Person != nil {
			// Told again as its end was told the first time.
			if _, err := tx.Exec(ctx, `INSERT INTO you_payment_ends (tenant_id, payment_id, status) VALUES ($1, $2, 'paid')
				ON CONFLICT (payment_id, status) DO UPDATE SET told_at = NULL`, v.tenant, v.ID); err != nil {
				return err
			}
		} else if chat, err = s.tokenAgainTx(ctx, tx, v); err != nil {
			return err
		}
		return opsPurchaseRecordTx(r, tx, v, "ops.purchase.token", map[string]any{"reason": why, "chat": chat})
	}); err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	if v.Person != nil {
		s.background(ctx, "a token sent again", func(ctx context.Context) {
			if _, err := s.tellYouPaymentsOf(ctx, v.tenant, *v.Person); err != nil {
				s.Logger.Warn("ops: sending a token again", "payment", v.ID, "err", err)
			}
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"chat": chat})
}

// tokenAgainTx queues it to the member of the business who bought it.
func (s *Server) tokenAgainTx(ctx context.Context, tx pgx.Tx, v *opsPurchaseView) (chat bool, err error) {
	buyer, err := uuid.Parse(v.pay.PreparedBy)
	if err != nil && v.pay.ConfirmedBy != nil {
		buyer, err = uuid.Parse(*v.pay.ConfirmedBy)
	}
	var here bool
	if err == nil {
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)`, v.tenant, buyer).Scan(&here); err != nil {
			return false, err
		}
	}
	if !here {
		return false, fmt.Errorf("%w: whoever bought it is not in the business any more: its owner opens the purchase in Payments to read the token", errConflict)
	}
	if err := notices.AddTx(ctx, tx, v.tenant, []uuid.UUID{buyer}, notices.Notice{Kind: notices.Setup, Title: tr(lang.EN, "bill.token_again.title"), Body: tr(lang.EN, "bill.token_again.body"),
		Link: "/payments/" + v.ID.String(), Group: tokenNudge + v.ID.String()}); err != nil {
		return false, err
	}
	ch, err := firstChatTx(ctx, tx, buyer)
	if err != nil || ch == "" {
		return false, err
	}
	return whatsapp.Enqueue(ctx, tx, whatsapp.OutboxItem{Tenant: v.tenant, Channel: ch, Kind: outboxPayment, User: buyer, Payment: &v.ID},
		"payment:"+v.ID.String()+":again:"+time.Now().UTC().Format(time.RFC3339))
}

// --- riders ---

// opsRiderPayRow is a business whose riders' pay or cash stands still
// (migration 02140 says what each is).
type opsRiderPayRow struct {
	Tenant      uuid.UUID  `json:"tenant_id"`
	Name        string     `json:"tenant_name"`
	Status      string     `json:"tenant_status"`
	Stopped     int64      `json:"stopped"`
	StoppedKobo int64      `json:"stopped_kobo"`
	Unsure      int64      `json:"unsure"`
	Slow        int64      `json:"slow"`
	RidersLate  int64      `json:"riders_late"`
	CashKobo    int64      `json:"cash_kobo"`
	Oldest      time.Time  `json:"oldest"`
	AskedAt     *time.Time `json:"asked_at"`
}

const opsRiderPayPage = 50

func (s *Server) opsRiderPay(w http.ResponseWriter, r *http.Request) {
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if r.URL.Query().Get("offset") != "" && (err != nil || offset < 0) {
		writeErr(w, http.StatusBadRequest, "offset is a number")
		return
	}
	var list []opsRiderPayRow
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[opsRiderPayRow](r.Context(), tx, `SELECT * FROM taskiem_ops_rider_pay($1, $2)`, opsRiderPayPage+1, offset)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"businesses": nonNil(list[:min(len(list), opsRiderPayPage)]), "has_more": len(list) > opsRiderPayPage})
}

// opsRiderPayRemind asks those who look after a business's riders to say
// whether a payout was paid, or to take in the cash. Only they can.
func (s *Server) opsRiderPayRemind(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var business uuid.UUID
	var x opsRiderPayRow
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.rider_pay.remind", chi.URLParam(r, "id"), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		ctx, o := r.Context(), operatorFrom(r.Context())
		business = tenant
		list, err := opsRows[opsRiderPayRow](ctx, tx, `SELECT * FROM taskiem_ops_rider_pay(501, 0) WHERE tenant_id = $1`, tenant)
		if err != nil {
			return err
		}
		if len(list) == 0 || list[0].Stopped+list[0].RidersLate == 0 {
			return fmt.Errorf("%w: nothing of its riders waits for the business now", errConflict)
		}
		x = list[0]
		if err := opsNudgeTx(ctx, tx, tenant, "rider_pay", o.Actor()); err != nil {
			return err
		}
		detail["payouts"], detail["riders"] = x.Stopped, x.RidersLate
		return tenantAudit(r, tx, tenant, o.Actor(), "staff.rider_pay_reminder", tenant.String(), map[string]any{"reason": detail["reason"], "payouts": x.Stopped, "riders": x.RidersLate})
	}) {
		return
	}
	s.background(r.Context(), "rider pay reminder", func(ctx context.Context) {
		link := "/storefront/riders/pay"
		if x.Stopped == 0 {
			link = "/desk/agents"
		}
		s.tellHolders(ctx, business, []string{PermStorefrontManage}, "rider_pay:reminder:"+time.Now().UTC().Format(time.DateOnly), link, func(l lang.Tag) (string, string) {
			var body []string
			if x.Stopped > 0 {
				body = append(body, tr(l, "riders.remind.pay", "count", strconv.FormatInt(x.Stopped, 10), "amount", storefront.FormatNaira(x.StoppedKobo)))
			}
			if x.RidersLate > 0 {
				body = append(body, tr(l, "riders.remind.cash", "count", strconv.FormatInt(x.RidersLate, 10), "amount", storefront.FormatNaira(x.CashKobo)))
			}
			return tr(l, "riders.remind.title"), strings.Join(body, " ")
		})
	})
	writeJSON(w, http.StatusOK, map[string]any{"payouts": x.Stopped, "riders": x.RidersLate})
}
