package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Business apps, paying inside a business (docs/spec/business-apps.md
// §14.6): what an app asks a business to pay goes from the business's own
// Taskiem wallet, as any payment of the business: made ready here, then
// confirmed at /v1/payments/{id}/confirm by someone who may pay, within
// their limit at once and over it (or the first time the company is paid)
// once an owner approves it. It goes wallet to wallet or not at all, so the
// company is always told of it.

// errShopWallet: a business pays an app from its Taskiem wallet only.
var errShopWallet = refusePay(http.StatusConflict, "no_wallet", "Apps are paid from your business's Taskiem wallet. Open one, or use it to pay, under Receive money.")

// preparePayInside is POST /v1/business/app-payments/{id}/pay: what an app
// asked for, made ready to be confirmed.
func (s *Server) preparePayInside(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.payFail(w, r, errPaysNotFound)
		return
	}
	x, err := s.youPaysPrepare(ctx, p, youPaysReq{App: &youPaysApp{PaymentID: id}}, 0, "card", "taskiem")
	if err != nil {
		s.payFail(w, r, youPaysErr(err))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "payment.prepare", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "payee": x.Payee, "pays": "app"})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"payment": x})
}

// askOwnerToPay is POST /v1/business/app-payments/{id}/ask-owner: one who
// may not pay asks the owners to.
func (s *Server) askOwnerToPay(w http.ResponseWriter, r *http.Request) {
	ctx, in := r.Context(), appInsideOf(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.payFail(w, r, errPaysNotFound)
		return
	}
	t, err := s.youPaysAppOf(ctx, in.space, youPaysApp{PaymentID: id}, false)
	if err != nil {
		s.payFail(w, r, youPaysErr(err))
		return
	}
	if !s.limiter("app-ask-pay:"+in.user.String()+"/"+id.String(), 6*time.Hour, 1).Allow() {
		s.personFail(w, r, customerSendErr{http.StatusTooManyRequests, "The owner was asked already."})
		return
	}
	_, name, err := s.appKnownAs(ctx, in.space, in.user)
	if err == nil {
		// Their own card of it, to pay it from.
		var card appCard
		if card, err = s.payCardOf(ctx, *t.business, in.space, id); err == nil {
			_, err = s.cardToOwners(ctx, in.space, card)
		}
	}
	if err == nil {
		err = s.noticeOwners(ctx, in.space, fmt.Sprintf("%s asks you to pay %s", nameOr(name, "Someone"), t.app),
			invoicing.Naira(t.amount)+" for "+strings.TrimSuffix(t.title, ", "+t.app)+". Open Taskiem to look at it.", "app-pay:"+id.String())
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// payCardOf is a payment's card, for the owners' own chats.
func (s *Server) payCardOf(ctx context.Context, tenant, business, id uuid.UUID) (appCard, error) {
	a, err := s.appOfPerson(ctx, business, tenant)
	if err == nil && a == nil {
		err = errAppNotAdded
	}
	if err != nil {
		return appCard{}, err
	}
	var y appPayRow
	if err := db.InPersonTx(ctx, s.Store.Pool, business, func(tx pgx.Tx) error {
		var err error
		y, err = scanAppPay(tx.QueryRow(ctx, `SELECT `+appPayCols+` FROM app_payments WHERE id = $1 AND person_id = $2`, id, business))
		return err
	}); err != nil {
		return appCard{}, err
	}
	card := newAppCard(a)
	card.Request, card.Command, card.View, card.State, card.Help = &y.Request, y.Command, "pay", "asked", &a.Doc.Help
	if c, ok := a.Doc.Command(y.Command); ok {
		card.Title = c.Title
	}
	card.Pay = a.payOut(y.ID, y.Amount, y.For, y.Until)
	return card, nil
}

// cardToOwners puts a card in the Taskiem chat of each owner of a business.
func (s *Server) cardToOwners(ctx context.Context, business uuid.UUID, card appCard) (m TaskiemMessage, err error) {
	var owners []uuid.UUID
	if err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		var err error
		owners, err = ownersOfTx(ctx, tx, business)
		return err
	}); err != nil {
		return m, err
	}
	for _, o := range owners {
		if m, err = s.keepAppCardFor(ctx, appWho{person: business, space: business, by: o}, card); err != nil {
			return m, err
		}
	}
	return m, nil
}

// noticeOwners tells the owners' phones of a card put in their chats.
func (s *Server) noticeOwners(ctx context.Context, business uuid.UUID, title, body, group string) error {
	return s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		owners, err := ownersOfTx(ctx, tx, business)
		if err != nil {
			return err
		}
		return notices.AddTx(ctx, tx, business, owners, notices.Notice{Kind: notices.Setup, Level: notices.Info, Title: title, Body: body, Link: "/chat?with=taskiem", Group: group})
	})
}

// appSpaceOf is where a company's customer has its chats and its wallet: a
// person's money space (none: uuid.Nil); of a business, itself (inside).
func (s *Server) appSpaceOf(ctx context.Context, tenant, person uuid.UUID) (space uuid.UUID, inside bool, err error) {
	if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_customers WHERE tenant_id = $1 AND person_id = $2 AND for_business)`, tenant, person).Scan(&inside)
	}); err != nil || inside {
		return person, inside, err
	}
	space, err = s.moneySpaceOf(ctx, person)
	return space, false, err
}

// tellPayer has who paid in an app told something of it: the person; of a
// business, who asked for it.
func (s *Server) tellPayer(ctx context.Context, tenant, person, request uuid.UUID, title, body, group string) {
	space, inside, err := s.appSpaceOf(ctx, tenant, person)
	if err == nil && !inside {
		s.tellYou(ctx, person, title, body, "/you/taskiem", group)
		return
	}
	var who appWho
	if err == nil {
		err = s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			var err error
			who, err = s.appWhoAsked(ctx, tx, tenant, request, person, space)
			return err
		})
	}
	if err == nil {
		err = s.noticeAppReaders(ctx, tenant, who, title, body, group)
	}
	if err != nil {
		s.Logger.Warn("apps: telling who paid", "tenant", tenant, "err", err)
	}
}

// appPayInside is how a business's payment for an app stands in the
// business: what its card says beside the company's side of it.
type appPayInside struct {
	// PaidBy confirmed it; WaitsFor are the owners asked to approve it, and
	// ApprovedBy who did.
	paidBy, approvedBy string
	waitsFor           []string
	waiting            bool
}

func (s *Server) appPayInsideOf(ctx context.Context, business, payment uuid.UUID) (appPayInside, error) {
	var x appPayInside
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT p.status = 'waiting_ok', COALESCE((SELECT u.name FROM users u WHERE u.id::text = p.confirmed_by), ''),
				COALESCE((SELECT u.name FROM approval_decisions d JOIN users u ON u.id = d.user_id WHERE p.needs_ok <> '' AND d.run_id = p.run_id AND d.step_id = 'approve' AND d.decision = 'approved' LIMIT 1), '')
			FROM payments p WHERE p.id = $1`, payment).Scan(&x.waiting, &x.paidBy, &x.approvedBy); err != nil || !x.waiting {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT u.name FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1 AND m.role = 'owner' ORDER BY 1`, business)
		if err != nil {
			return err
		}
		x.waitsFor, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return x, err
}

// withdrawAppPay takes back a business's payment that only waits for an
// owner's OK, by who sent it or an owner; false when there is none such.
func (s *Server) withdrawAppPay(ctx context.Context, who appWho, req uuid.UUID) (bool, error) {
	in := appInsideOf(ctx)
	if in == nil {
		return false, nil
	}
	var pay uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, who.person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM app_payments WHERE request_id = $1 AND person_id = $2 ORDER BY created_at DESC LIMIT 1`, req, who.person).Scan(&pay)
	}); errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	var id uuid.UUID
	var run *uuid.UUID
	if err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		var by *string
		if err := tx.QueryRow(ctx, `SELECT p.id, p.run_id, p.confirmed_by FROM you_pays y JOIN payments p ON p.id = y.payment_id WHERE y.tenant_id = $1 AND y.target = $2 AND y.state = 'live' AND p.status = 'waiting_ok'`,
			who.space, youAppKey(pay)).Scan(&id, &run, &by); err != nil {
			return err
		}
		if !in.owner && deref(by) != in.user.String() {
			return customerSendErr{http.StatusForbidden, "Only who sent this payment, or an owner, takes it back."}
		}
		return nil
	}); errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if run == nil {
		return false, nil // just sent: in a moment
	}
	// The payment first, then its run: approved in the same moment, it goes
	// whole and is not said to be taken back; once it is, its run may not pay
	// it (payOps.Check).
	taken := false
	if err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', reason = 'Taken back before it was approved.', finished_at = now() WHERE id = $1 AND status = 'waiting_ok'
			AND NOT EXISTS (SELECT 1 FROM approval_decisions d WHERE d.run_id = $2 AND d.step_id = 'approve')`, id, *run)
		if taken = err == nil && tag.RowsAffected() > 0; !taken {
			return err
		}
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'payment.cancel', $3, '{"via": "app"}')`, who.space, in.user.String(), id.String())
		return err
	}); err != nil || !taken {
		return false, err
	}
	if err := s.Store.CancelRun(ctx, runtime.RunRef{ID: *run, TenantID: who.space}, in.user.String(), false); err != nil {
		s.Logger.Warn("apps: cancelling the run of a payment taken back; it cannot pay it", "run", *run, "err", err)
	}
	return true, nil
}

// appPayLate stops a business's payment for an app, just before its money
// moves, when it is not to be paid any more: an owner's approval may come
// long after the company's time for it, or after the app was removed.
func (s *Server) appPayLate(ctx context.Context, business, id uuid.UUID) error {
	var ref *string
	if err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT y.reference FROM you_pays y JOIN payments p ON p.id = y.payment_id JOIN tenants t ON t.id = y.tenant_id
			WHERE y.payment_id = $1 AND y.kind = 'app' AND t.kind <> 'personal' AND p.needs_ok <> '' AND p.status IN ('sending', 'waiting_ok')`, id).Scan(&ref)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}); err != nil || ref == nil {
		return err
	}
	pay, err := uuid.Parse(*ref)
	if err != nil {
		return fmt.Errorf("%w: it pays nothing known", payconn.ErrRefused)
	}
	open, held, agreed := false, false, false
	if err := db.InPersonTx(ctx, s.Store.Pool, business, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT y.state = 'asked' AND y.until > now(), y.agreement_id IS NOT NULL FROM app_payments y JOIN person_apps a ON a.person_id = y.person_id AND a.tenant_id = y.tenant_id WHERE y.id = $1 AND y.person_id = $2`, pay, business).Scan(&open, &agreed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}); err != nil {
		return err
	}
	why := "It was approved after its time to be paid was over. Nothing left your wallet: ask for it again."
	if open {
		if _, err := s.youPaysAppOf(ctx, business, youPaysApp{PaymentID: pay, agreed: agreed}, false); err != nil {
			var pr payRefused
			if !errors.As(err, &pr) {
				return err
			}
			held, why = true, pr.msg
		}
	}
	if open && !held {
		return nil
	}
	if err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE payments SET status = 'failed', reason = $2, finished_at = now() WHERE id = $1 AND status IN ('sending', 'waiting_ok')`, id, why)
		return err
	}); err != nil {
		return err
	}
	return fmt.Errorf("%w: %s", payconn.ErrRefused, why)
}

// fillAppPayInside puts on a payment's card how it stands in the business,
// for p who reads it.
func (s *Server) fillAppPayInside(ctx context.Context, p *Principal, c *appCard, payment uuid.UUID) error {
	c.Pay.Shop, c.Pay.MayPay = true, p.Can(PermMoneyPay)
	if !c.Pay.MayPay {
		c.Pay.Payment = nil // its receipt is for who may pay
	}
	if payment == uuid.Nil {
		return nil
	}
	x, err := s.appPayInsideOf(ctx, p.TenantID, payment)
	c.Pay.PaidBy, c.Pay.ApprovedBy, c.Pay.WaitsFor = x.paidBy, x.approvedBy, x.waitsFor
	return err
}

// appPaidInside is what a business paid for something asked of an app.
type appPaidInside struct {
	amount   int64
	approved string
}

// paidInside is what the business paid an app's company, by what was asked.
func (s *Server) paidInside(ctx context.Context, business, app uuid.UUID) (map[uuid.UUID]appPaidInside, error) {
	out, asked := map[uuid.UUID]appPaidInside{}, map[string]uuid.UUID{}
	keys := []string{}
	if err := db.InPersonTx(ctx, s.Store.Pool, business, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, request_id, COALESCE(paid_kobo, amount_kobo) FROM app_payments WHERE person_id = $1 AND tenant_id = $2 AND state = 'paid' ORDER BY paid_at DESC LIMIT 200`, business, app)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, req uuid.UUID
			var kobo int64
			if err := rows.Scan(&id, &req, &kobo); err != nil {
				return err
			}
			x := out[req]
			x.amount += kobo
			out[req] = x
			keys = append(keys, youAppKey(id))
			asked[youAppKey(id)] = req
		}
		return rows.Err()
	}); err != nil || len(keys) == 0 {
		return out, err
	}
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT y.target, u.name FROM you_pays y JOIN payments p ON p.id = y.payment_id JOIN approval_decisions d ON d.run_id = p.run_id AND d.step_id = 'approve' AND d.decision = 'approved'
			JOIN users u ON u.id = d.user_id WHERE y.tenant_id = $1 AND y.target = ANY ($2) AND p.needs_ok <> '' AND p.status = 'paid'`, business, keys)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var key, name string
			if err := rows.Scan(&key, &name); err != nil {
				return err
			}
			x := out[asked[key]]
			x.approved = name
			out[asked[key]] = x
		}
		return rows.Err()
	})
	return out, err
}

// --- repeated payments ---

// A repeated payment of a business is agreed to by an owner, whose yes is
// the OK for each payment of it: nobody is asked again. It is the
// business's: when the owner who agreed is one no more it goes on, as a
// standing order at a bank does, and any owner may stop it.

// appInsideUser is who of a business acts; nil on You.
func appInsideUser(ctx context.Context) *uuid.UUID {
	if in := appInsideOf(ctx); in != nil {
		return &in.user
	}
	return nil
}

// mayNot takes off what only an owner may press.
func (o *appAgreeOut) mayNot() {
	for _, p := range []*appRepeatOut{o.First, o.Next, o.Now} {
		if p != nil {
			p.Skip, p.Undo = false, false
		}
	}
	for i := range o.Payments {
		o.Payments[i].Skip, o.Payments[i].Undo = false, false
	}
}

// noReceipts takes off the payments one who may not pay could not open.
func (o *appAgreeOut) noReceipts() {
	for _, p := range []*appRepeatOut{o.First, o.Next, o.Now} {
		if p != nil {
			p.Payment = nil
		}
	}
	for i := range o.Payments {
		o.Payments[i].Payment = nil
	}
}

// askedByMe refuses a no to what somebody else of the business asked for,
// but from an owner.
func (s *Server) askedByMe(ctx context.Context, g *agreementRow) error {
	in := appInsideOf(ctx)
	if in == nil || in.owner {
		return nil
	}
	mine := false
	err := db.InPersonTx(ctx, s.Store.Pool, in.space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_agreements g JOIN app_requests r ON r.id = g.request_id WHERE g.id = $1 AND r.asked_by = $2)`, g.ID, in.user).Scan(&mine)
	})
	if err == nil && !mine {
		err = errAgreementGone
	}
	return err
}

// agreementPayer is who a payment of a business's agreement is made as: the
// owner who agreed to it, or, once they are one no more or cannot sign in,
// its first who can. nil when it has none, or is not active.
func (s *Server) agreementPayer(ctx context.Context, g *agreementRow) (*Principal, error) {
	business := *g.Person
	var by *uuid.UUID
	if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT agreed_by FROM app_agreements WHERE id = $1`, g.ID).Scan(&by)
	}); err != nil {
		return nil, err
	}
	var user uuid.UUID
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT m.user_id FROM memberships m JOIN tenants t ON t.id = m.tenant_id JOIN users u ON u.id = m.user_id AND u.status = 'active' WHERE m.tenant_id = $1 AND m.role = 'owner' AND t.status = 'active'
			ORDER BY m.user_id IS NOT DISTINCT FROM $2 DESC, m.created_at, m.user_id LIMIT 1`, business, by).Scan(&user)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p, err := s.principalOf(ctx, business, user)
	if errors.Is(err, errNotMember) {
		return nil, nil // they left in this moment: tried again, as another
	}
	if p != nil {
		p.AuthMethod = "agreement"
	}
	return p, err
}

// askOwnerToAgree is POST /v1/business/app-agreements/{id}/ask-owner.
func (s *Server) askOwnerToAgree(w http.ResponseWriter, r *http.Request) {
	ctx, in := r.Context(), appInsideOf(r.Context())
	g, a, err := s.myAgreement(ctx, in.space, chi.URLParam(r, "id"))
	if err == nil {
		err = s.askedByMe(ctx, &g)
	}
	switch {
	case err != nil:
	case a == nil || !in.uses(g.Tenant):
		err = errAgreementGone
	case g.State != "asked" || s.appNow().After(g.Until):
		err = errAgreedBefore
	case !s.limiter("app-ask-pay:"+in.user.String()+"/"+g.ID.String(), 6*time.Hour, 1).Allow():
		err = customerSendErr{http.StatusTooManyRequests, "The owner was asked already."}
	}
	if err != nil {
		s.repeatFail(w, r, err)
		return
	}
	_, name, err := s.appKnownAs(ctx, in.space, in.user)
	if err == nil {
		card := newAppCard(a)
		card.View, card.Agree, card.Help = "agree", g.out(s.appNow()), &a.Doc.Help
		_, err = s.cardToOwners(ctx, in.space, card)
	}
	if err == nil {
		err = s.noticeOwners(ctx, in.space, fmt.Sprintf("%s asks you to agree to payments to %s", nameOr(name, "Someone"), a.Doc.Name),
			invoicing.Naira(g.AmountKobo)+" "+g.out(s.appNow()).Often+" for "+g.For+". Open Taskiem to look at it.", "app-agree:"+g.ID.String())
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
