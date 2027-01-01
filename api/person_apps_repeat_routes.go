package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

// Repeated payments (person_apps_repeat.go): what the person presses, and
// what the company's system asks.

// --- the person's ---

// myAgreements is GET /v1/me/app-agreements: what they agreed to, those
// that still go first.
func (s *Server) myAgreements(w http.ResponseWriter, r *http.Request) {
	_, list, err := s.agreementsOf(r.Context(), appInsideOr(r.Context()), false, `g.state IN ('active', 'ended')`)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]*appAgreeOut, 0, len(list))
	for _, ended := range []bool{false, true} {
		for _, o := range list {
			if (o.State == "ended") == ended {
				out = append(out, o)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"agreements": out})
}

// oneAgreement is GET /v1/me/app-agreements/{id}, with each payment of it.
func (s *Server) oneAgreement(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.personFail(w, r, errAgreementGone)
		return
	}
	s.sayAgreement(w, r, id)
}

// sayAgreement answers with an agreement as it stands now.
func (s *Server) sayAgreement(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	_, list, err := s.agreementsOf(r.Context(), appInsideOr(r.Context()), true, `g.id = $2`, id)
	if err == nil && len(list) == 0 {
		err = errAgreementGone
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agreement": list[0]})
}

// repeatFail says why something about a repeated payment was refused.
func (s *Server) repeatFail(w http.ResponseWriter, r *http.Request, err error) {
	var pr payRefused
	if errors.As(err, &pr) {
		s.payFail(w, r, err)
		return
	}
	s.personFail(w, r, err)
}

// agreeTarget and priceTarget are what a passkey is asked for: that yes and
// no other.
func agreeTarget(id uuid.UUID) string { return "agreement:" + id.String() }
func priceTarget(id uuid.UUID, kobo int64) string {
	return agreeTarget(id) + ":price:" + strconv.FormatInt(kobo, 10)
}

// agreementScope is the scope of a passkey's challenge for a yes to a
// repeated payment of this person's; "" when it answered the request.
func (s *Server) agreementScope(w http.ResponseWriter, r *http.Request, person uuid.UUID, target string) string {
	id, kobo, priced := strings.Cut(strings.TrimPrefix(target, "agreement:"), ":price:")
	g, _, err := s.myAgreement(r.Context(), person, id)
	if err != nil {
		s.repeatFail(w, r, err)
		return ""
	}
	want := agreeTarget(g.ID)
	if priced {
		n, _ := strconv.ParseInt(kobo, 10, 64)
		want = priceTarget(g.ID, n)
	}
	if target != want {
		s.repeatFail(w, r, errAgreementGone)
		return ""
	}
	return stepUpScope(payOpConfirm, want)
}

// agreeAgreement is POST /v1/me/app-agreements/{id}/agree {pin | fingerprint | passkey}:
// their yes. With neither, 403 says how to confirm it.
func (s *Server) agreeAgreement(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var in agreeIn
	if err := decodeOptional(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	g, a, done, err := s.agreeReady(ctx, p, chi.URLParam(r, "id"), 0)
	if err != nil {
		s.repeatFail(w, r, err)
		return
	}
	if done { // pressed twice
		s.sayAgreement(w, r, g.ID)
		return
	}
	method, ok := s.agreeProof(w, r, agreeTarget(g.ID), g.most(), in)
	if !ok {
		return
	}
	if err := s.agreeTo(ctx, appInsideOr(ctx), a, g.ID, method); err != nil {
		s.repeatFail(w, r, err)
		return
	}
	s.agreedOnPage(ctx, g.Tenant, g.ID)
	s.sayAgreement(w, r, g.ID)
}

// agreeReady is the repeated payment a yes is for, and whether that yes may
// be given now: to it, or to its new price when there is one. done: it was
// given already.
func (s *Server) agreeReady(ctx context.Context, p *Principal, id string, price int64) (g agreementRow, a *personApp, done bool, err error) {
	person := p.UserID // from WhatsApp or Telegram nobody is signed in on ctx
	if in := appInsideOf(ctx); in != nil {
		person = in.space
	}
	g, a, err = s.myAgreement(ctx, person, id)
	switch {
	case err != nil:
	case price > 0 && (g.State != "active" || g.Price == nil):
		err = errAgreedBefore
	case price > 0 && *g.Price != price:
		err = refusePay(http.StatusConflict, "changed", "The new price changed: look at it again.")
	case price > 0 && g.PriceOK != nil && *g.PriceOK, price == 0 && g.State == "active":
		done = true
	case price > 0:
		err = s.agreeable(ctx, p, a, g.App, price, 0)
	case g.State != "asked":
		err = errAgreedBefore
	case s.appNow().After(g.Until):
		err = refusePays(http.StatusConflict, "closed", "you.pays.app_over", "app", g.App)
	default:
		err = s.agreeable(ctx, p, a, g.App, g.most(), g.FirstPayment(dayOf(s.appNow())))
	}
	return g, a, done, err
}

// declineAgreement is POST /v1/me/app-agreements/{id}/decline: not now.
func (s *Server) declineAgreement(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), chi.URLParam(r, "id")
	if err := s.declineOf(ctx, appInsideOr(ctx), id); err != nil {
		s.repeatFail(w, r, err)
		return
	}
	s.sayAgreement(w, r, uuid.MustParse(id))
}

func (s *Server) declineOf(ctx context.Context, person uuid.UUID, id string) error {
	g, _, err := s.myAgreement(ctx, person, id)
	if err == nil {
		err = s.askedByMe(ctx, &g)
	}
	if err != nil {
		return err
	}
	return s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app_agreements SET state = 'declined' WHERE id = $1 AND person_id = $2 AND state IN ('asked', 'declined')`, g.ID, person)
		if err == nil && tag.RowsAffected() == 0 {
			return errAgreedBefore
		}
		return err
	})
}

// stopAgreement is POST /v1/me/app-agreements/{id}/stop: nothing more is
// taken, from now. One already on its way is not called back.
func (s *Server) stopAgreement(w http.ResponseWriter, r *http.Request) {
	ctx, person := r.Context(), appInsideOr(r.Context())
	g, _, err := s.myAgreement(ctx, person, chi.URLParam(r, "id"))
	if err == nil && g.State != "active" && g.State != "ended" {
		err = errAgreementGone
	}
	if err == nil {
		err = s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
			return endAgreementsTx(ctx, tx, bizapps.EndedPerson, `id = $2 AND person_id = $3`, g.ID, person)
		})
	}
	if err != nil {
		s.repeatFail(w, r, err)
		return
	}
	s.background(ctx, "app agreement stopped", func(ctx context.Context) { s.tellAgreements(ctx, g.Tenant, g.ID) })
	s.sayAgreement(w, r, g.ID)
}

// priceAgreement is POST /v1/me/app-agreements/{id}/price {agree,
// amount_kobo, pin | fingerprint | passkey}: their answer to a new price, the one they
// were shown.
func (s *Server) priceAgreement(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var in struct {
		agreeIn
		Agree      bool  `json:"agree"`
		AmountKobo int64 `json:"amount_kobo"`
	}
	if err := decodeOptional(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Agree && in.AmountKobo <= 0 {
		s.repeatFail(w, r, refusePay(http.StatusConflict, "changed", "The new price changed: look at it again."))
		return
	}
	var g agreementRow
	var err error
	done := false
	if in.Agree {
		g, _, done, err = s.agreeReady(ctx, p, chi.URLParam(r, "id"), in.AmountKobo)
	} else {
		g, _, err = s.myAgreement(ctx, appInsideOr(ctx), chi.URLParam(r, "id"))
	}
	if err != nil {
		s.repeatFail(w, r, err)
		return
	}
	if in.Agree && !done {
		if _, ok := s.agreeProof(w, r, priceTarget(g.ID, in.AmountKobo), in.AmountKobo, in.agreeIn); !ok {
			return
		}
	}
	if !done {
		if err := s.answerPrice(ctx, appInsideOr(ctx), &g, in.AmountKobo, in.Agree); err != nil {
			s.repeatFail(w, r, err)
			return
		}
		s.agreedOnPage(ctx, g.Tenant, g.ID)
	}
	s.sayAgreement(w, r, g.ID)
}

// answerPrice keeps their answer to a new price: a yes that was proved, or
// a no, which they may still change to a yes until it starts.
func (s *Server) answerPrice(ctx context.Context, person uuid.UUID, g *agreementRow, amount int64, yes bool) error {
	switch {
	case g.State != "active" || g.Price == nil:
		return errAgreedBefore
	case *g.Price != amount:
		return refusePay(http.StatusConflict, "changed", "The new price changed: look at it again.")
	case g.PriceOK != nil && *g.PriceOK == yes:
		return nil
	case g.PriceOK != nil && *g.PriceOK:
		return errAgreedBefore // stopping the payments is how to go back on it
	}
	if err := s.tenantTx(ctx, g.Tenant, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE app_agreements SET price_ok = $3 WHERE id = $1 AND person_id = $2 AND state = 'active' AND price_kobo = $4`, g.ID, person, yes, amount)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errAgreedBefore
		}
		if !yes {
			return nil
		}
		// A payment of it that waited for this yes is looked at now.
		if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET next_at = now() WHERE agreement_id = $1 AND state = 'planned' AND closed_at IS NULL`, g.ID); err != nil {
			return err
		}
		return sayAgreementTx(ctx, tx, g, bizapps.AgreedPrice, "", &repeatRow{Amount: *g.Price, On: *g.PriceFrom})
	}); err != nil {
		return err
	}
	if yes {
		s.background(ctx, "app price agreed", func(ctx context.Context) { s.tellAgreements(ctx, g.Tenant, g.ID) })
	}
	return nil
}

// fingerprintTarget is what a fingerprint's words are bound to: that yes
// (agreeTarget, priceTarget), as one id.
func fingerprintTarget(target string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("taskiem:"+target))
}

// agreeFingerprintFits refuses what the fingerprint may not confirm now.
func (s *Server) agreeFingerprintFits(ctx context.Context, p *Principal, amount int64) (int64, error) {
	if err := fingerprintPayer(p); err != nil {
		return 0, err
	}
	var today int64
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_fingerprint_paid_today($1)`, p.UserID).Scan(&today); err != nil {
		return 0, err
	}
	return youFingerprintFits(amount, today)
}

// agreementChallenge is POST /v1/me/app-agreements/{id}/fingerprint
// {key_id, price_kobo?}: the words for that phone's key to sign, to agree to
// it, or to the new price it was shown; good once, for two minutes.
func (s *Server) agreementChallenge(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var in struct {
		KeyID     uuid.UUID `json:"key_id"`
		PriceKobo int64     `json:"price_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	g, _, err := s.myAgreement(ctx, appInsideOr(ctx), chi.URLParam(r, "id"))
	target, amount := "", int64(0)
	switch {
	case err != nil:
	case in.PriceKobo == 0 && g.State == "asked":
		target, amount = agreeTarget(g.ID), g.most()
	case in.PriceKobo == 0 || g.State != "active" || g.Price == nil:
		err = errAgreedBefore
	case *g.Price != in.PriceKobo:
		err = refusePay(http.StatusConflict, "changed", "The new price changed: look at it again.")
	default:
		target, amount = priceTarget(g.ID, in.PriceKobo), in.PriceKobo
	}
	var left int64
	if err == nil {
		left, err = s.agreeFingerprintFits(ctx, p, amount)
	}
	if err != nil {
		s.repeatFail(w, r, err)
		return
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		s.fail(w, r, err)
		return
	}
	id := fingerprintTarget(target)
	words := youFingerprintWords(id, amount, nonce)
	hash := sha256.Sum256([]byte(words))
	var ok bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_pay_key_challenge($1, $2, $3, $4, $5::interval)`, p.UserID, in.KeyID, id, hash[:], fpChallengeTTL.String()).Scan(&ok); err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		s.payFail(w, r, errNoFingerprint)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenge": words, "expires_in": int(fpChallengeTTL.Seconds()), "limit_kobo": left})
}

// skipRepeat is POST /v1/me/app-agreement-payments/{id}/skip: that payment
// is not taken; unskip puts it back, until the hour it was to be paid.
func (s *Server) skipRepeat(w http.ResponseWriter, r *http.Request)   { s.skipOrNot(w, r, true) }
func (s *Server) unskipRepeat(w http.ResponseWriter, r *http.Request) { s.skipOrNot(w, r, false) }

func (s *Server) skipOrNot(w http.ResponseWriter, r *http.Request, skip bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.personFail(w, r, errAgreementGone)
		return
	}
	g, err := s.skipPayment(r.Context(), appInsideOr(r.Context()), id, skip)
	if err != nil {
		s.repeatFail(w, r, err)
		return
	}
	s.sayAgreement(w, r, g)
}

// skipPayment skips one of a person's payments, or puts it back.
func (s *Server) skipPayment(ctx context.Context, person, id uuid.UUID, skip bool) (uuid.UUID, error) {
	gs, _, err := s.agreementsOf(ctx, person, false, `g.id = (SELECT agreement_id FROM app_agreement_payments WHERE id = $2)`, id)
	if err != nil {
		return uuid.Nil, err
	}
	if len(gs) == 0 {
		return uuid.Nil, errAgreementGone
	}
	now := s.appNow()
	if err := s.tenantTx(ctx, gs[0].Tenant, func(tx pgx.Tx) error {
		g, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1 FOR UPDATE`, gs[0].ID))
		if err != nil {
			return err
		}
		var d repeatRow
		if err := tx.QueryRow(ctx, `SELECT `+repeatCols+` FROM app_agreement_payments d WHERE d.id = $1 AND d.person_id = $2 FOR UPDATE`, id, person).Scan(d.dest()...); err != nil {
			return err
		}
		switch {
		case skip == (d.State == "skipped"):
			return nil // pressed twice
		case g.State != "active" || d.ClosedAt != nil || d.atOnce():
			return customerSendErr{http.StatusConflict, "That payment is over."}
		case d.State == "paying":
			return customerSendErr{http.StatusConflict, "Your payment is on its way."}
		}
		if !skip {
			if !now.Before(*d.PayAt) {
				return customerSendErr{http.StatusConflict, "It was skipped. The next one is as before."}
			}
			state, at := "told", d.PayAt.Sub(now)
			if d.ToldAt == nil {
				state, at = "planned", 0
			}
			if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = $2, next_at = now() + $3::interval WHERE id = $1`, id, state, at.String()); err != nil {
				return err
			}
			return sayAgreementTx(ctx, tx, &g, bizapps.AgreedBack, "", &d)
		}
		if d.Payment != nil {
			if _, err := letAppPayGo(ctx, tx, `id = $1`, *d.Payment); err != nil {
				return err
			}
		}
		pay := dayAt(d.On, repeatHour)
		if d.PayAt != nil {
			pay = *d.PayAt
		}
		if _, err := tx.Exec(ctx, `UPDATE app_agreement_payments SET state = 'skipped', why = NULL, pay_at = $2, next_at = now() + $3::interval WHERE id = $1`, id, pay, max(pay.Sub(now), 0).String()); err != nil {
			return err
		}
		return sayAgreementTx(ctx, tx, &g, bizapps.AgreedSkipped, "", &d)
	}); err != nil {
		return uuid.Nil, err
	}
	s.background(ctx, "app payment skipped", func(ctx context.Context) { s.tellAgreements(ctx, gs[0].Tenant, gs[0].ID) })
	return gs[0].ID, nil
}

// --- the company's ---

const errNoAgreement = "No repeated payment of yours has that number."

// bizAgreementOut is a repeated payment as the company reads it.
type bizAgreementOut struct {
	Agreement  string `json:"agreement"`
	Ref        string `json:"ref"`
	Plan       string `json:"plan,omitempty"`
	Customer   string `json:"customer"`
	For        string `json:"for"`
	By         string `json:"by"`
	AmountKobo int64  `json:"amount_kobo"`
	Every      string `json:"every"`
	// Status: active or ended.
	Status   string     `json:"status"`
	AgreedAt *time.Time `json:"agreed_at"`
	// Last is its last day.
	Last     string     `json:"last"`
	EndedAt  *time.Time `json:"ended_at,omitempty"`
	EndedWhy string     `json:"ended_why,omitempty"`
	// Price is a new one the person was asked about.
	Price     *appPriceOut      `json:"price,omitempty"`
	PaidKobo  int64             `json:"paid_kobo"`
	PaidTimes int               `json:"paid_times"`
	Payments  []bizRepeatOut    `json:"payments,omitempty"`
	Next      *bizRepeatOut     `json:"next,omitempty"`
	Untold    *bizAgreeTroubled `json:"untold,omitempty"`
}

// bizAgreeTroubled is what the company's system has not said it heard.
type bizAgreeTroubled struct {
	What string `json:"what"`
	Why  string `json:"why,omitempty"`
}

// bizRepeatOut is one payment as the company reads it.
type bizRepeatOut struct {
	Ref        string `json:"ref"`
	On         string `json:"on"`
	AmountKobo int64  `json:"amount_kobo"`
	For        string `json:"for"`
	// Status: planned, told (the person was told of it), paying, unpaid
	// (tried again), skipped, paid, missed or cancelled.
	Status string `json:"status"`
	// Why one was not paid: no_money, or not_possible. What holds a person
	// back is theirs to say.
	Why string `json:"why,omitempty"`
	// Payment is the payment's number, once it is paid (/v1/app/payments).
	Payment string `json:"payment,omitempty"`
}

func (g *agreementRow) bizRepeat(d *repeatRow) bizRepeatOut {
	o := bizRepeatOut{Ref: deref(d.Ref), On: dayOut(d.On), AmountKobo: d.Amount, For: d.For, Status: d.State}
	if o.Ref == "" {
		o.Ref = bizapps.DayRef(g.Ref, d.On)
	}
	if d.State == "unpaid" || d.State == "missed" {
		if o.Why = repeatNot; deref(d.Why) == repeatNoMoney {
			o.Why = repeatNoMoney
		}
	}
	if d.State == "paid" && d.Payment != nil {
		o.Payment = bizapps.PaymentID(*d.Payment)
	}
	return o
}

// bizAgreementTx is an agreement for the company, with its payments when
// all is asked for.
func bizAgreementTx(ctx context.Context, tx pgx.Tx, g *agreementRow, all bool) (bizAgreementOut, error) {
	o := bizAgreementOut{Agreement: bizapps.AgreementID(g.ID), Ref: g.Ref, Plan: g.Plan, Customer: g.Customer, For: g.For, By: g.By, AmountKobo: g.AmountKobo, Every: g.Every, Status: g.State,
		AgreedAt: g.AgreedAt, Last: dayOut(*g.EndsOn), EndedAt: g.EndedAt, EndedWhy: deref(g.EndedWhy)}
	if g.State == "active" && g.Price != nil {
		o.Price = &appPriceOut{AmountKobo: *g.Price, From: dayOut(*g.PriceFrom), Why: deref(g.PriceWhy), Agreed: g.PriceOK, Before: dayOut(g.PriceFrom.AddDate(0, 0, -1))}
	}
	rows, err := tx.Query(ctx, `SELECT `+repeatCols+` FROM app_agreement_payments d WHERE d.agreement_id = $1 ORDER BY d.seq DESC, d.created_at DESC`, g.ID)
	if err != nil {
		return o, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (repeatRow, error) {
		var d repeatRow
		err := r.Scan(d.dest()...)
		return d, err
	})
	if err != nil {
		return o, err
	}
	if all {
		o.Payments = []bizRepeatOut{}
	}
	for i := range list {
		d := &list[i]
		x := g.bizRepeat(d)
		if d.State == "paid" {
			o.PaidTimes++
			o.PaidKobo += d.Amount
		}
		if d.ClosedAt == nil {
			next := x
			o.Next = &next
		}
		if all {
			o.Payments = append(o.Payments, x)
		}
	}
	var t bizAgreeTroubled
	err = tx.QueryRow(ctx, `SELECT what, trouble FROM app_agreement_events WHERE agreement_id = $1 AND told_at IS NULL AND trouble IS NOT NULL ORDER BY n LIMIT 1`, g.ID).Scan(&t.What, &t.Why)
	if err == nil {
		o.Untold = &t
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return o, err
	}
	return o, nil
}

// companyAgreement is one of the company's agreements that a person said
// yes to, by its number.
func companyAgreement(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, number, lock string) (agreementRow, error) {
	id, ok := bizapps.ParseAgreementID(number)
	if !ok {
		return agreementRow{}, customerSendErr{http.StatusNotFound, errNoAgreement}
	}
	g, err := scanAgreement(tx.QueryRow(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.id = $1 AND g.tenant_id = $2 AND g.state IN ('active', 'ended')`+lock, id, tenant))
	if errors.Is(err, pgx.ErrNoRows) {
		err = customerSendErr{http.StatusNotFound, errNoAgreement}
	}
	return g, err
}

// bizFail answers a company's system with what is wrong.
func (s *Server) bizFail(w http.ResponseWriter, r *http.Request, err error) {
	var said customerSendErr
	if errors.As(err, &said) {
		writeErr(w, said.code, said.msg)
		return
	}
	s.fail(w, r, err)
}

// businessAgreements is GET /v1/app/agreements: the newest first, 50 at a
// time (before: the last one's number); status=active or ended for those
// only.
func (s *Server) businessAgreements(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	before, status := uuid.Max, r.URL.Query().Get("status")
	if v := r.URL.Query().Get("before"); v != "" {
		id, ok := bizapps.ParseAgreementID(v)
		if !ok {
			writeErr(w, http.StatusBadRequest, "before is a repeated payment's number")
			return
		}
		before = id
	}
	if status != "" && status != "active" && status != "ended" {
		writeErr(w, http.StatusBadRequest, "status is active or ended")
		return
	}
	out, more, active := []bizAgreementOut{}, false, 0
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+agreementCols+` FROM app_agreements g WHERE g.tenant_id = $1 AND g.id < $2 AND g.state IN ('active', 'ended') AND ($3 = '' OR g.state = $3) ORDER BY g.id DESC LIMIT 51`, tenant, before, status)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreementRow, error) { return scanAgreement(r) })
		if err != nil {
			return err
		}
		more = len(list) > 50
		for i := range list[:min(len(list), 50)] {
			o, err := bizAgreementTx(ctx, tx, &list[i], false)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM app_agreements WHERE tenant_id = $1 AND state = 'active'`, tenant).Scan(&active)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agreements": out, "more": more, "active": active})
}

// businessAgreement is GET /v1/app/agreements/{agreement}.
func (s *Server) businessAgreement(w http.ResponseWriter, r *http.Request) {
	s.sayBizAgreement(w, r, chi.URLParam(r, "agreement"))
}

func (s *Server) sayBizAgreement(w http.ResponseWriter, r *http.Request, number string) {
	ctx := r.Context()
	var out bizAgreementOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		g, err := companyAgreement(ctx, tx, principalFrom(ctx).TenantID, number, "")
		if err != nil {
			return err
		}
		out, err = bizAgreementTx(ctx, tx, &g, true)
		return err
	}); err != nil {
		s.bizFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// endBusinessAgreement is POST /v1/app/agreements/{agreement}/end: the
// company ends it, and the person is told. Twice is once.
func (s *Server) endBusinessAgreement(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	var g agreementRow
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if g, err = companyAgreement(ctx, tx, tenant, chi.URLParam(r, "agreement"), " FOR UPDATE"); err != nil || g.State == "ended" {
			return err
		}
		if err := endAgreementsTx(ctx, tx, bizapps.EndedCompany, `id = $2`, g.ID); err != nil {
			return err
		}
		if err := sayEndedTx(ctx, tx, g.ID); err != nil {
			return err
		}
		return auditTx(r, tx, "app.agreement_end", bizapps.AgreementID(g.ID), nil)
	}); err != nil {
		s.bizFail(w, r, err)
		return
	}
	if g.State == "active" {
		s.background(ctx, "app agreement ended", func(ctx context.Context) {
			if err := s.sayEnded(ctx, &g); err != nil {
				s.warn("apps: telling a person their payments ended", "err", err)
			}
		})
	}
	s.sayBizAgreement(w, r, bizapps.AgreementID(g.ID))
}

// appCollectIn asks for one payment of an agreement.
type appCollectIn struct {
	Agreement  string `json:"agreement"`
	AmountKobo int64  `json:"amount_kobo"`
	// Ref is the company's own number for this payment.
	Ref string `json:"ref"`
	// For is what it is for, in place of the agreement's own words.
	For string `json:"for"`
	// On is the day: tomorrow when it does not say.
	On string `json:"on"`
}

// collectAgreed is POST /v1/app/collect, from the company's own system: one
// payment of an agreement whose payments it starts. The person is told the
// day before, and it goes by itself. The same ref twice is one payment.
func (s *Server) collectAgreed(w http.ResponseWriter, r *http.Request) {
	var in appCollectIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var out bizRepeatOut
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.collectTx(r.Context(), tx, principalFrom(r.Context()).TenantID, in)
		return err
	})
	if err != nil {
		s.bizFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// collectTx takes one payment the company asks for, within what the person
// agreed.
func (s *Server) collectTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in appCollectIn) (bizRepeatOut, error) {
	no := func(code int, msg string) (bizRepeatOut, error) { return bizRepeatOut{}, customerSendErr{code, msg} }
	if !bizapps.GoodPayRef(in.Ref) {
		return no(http.StatusUnprocessableEntity, "ref is your own number for this payment: up to 64 letters, digits, dots, dashes, colons, slashes or underscores.")
	}
	g, err := companyAgreement(ctx, tx, tenant, in.Agreement, " FOR UPDATE")
	if err != nil {
		return bizRepeatOut{}, err
	}
	now := s.appNow()
	today := dayOf(now)
	on := today.AddDate(0, 0, 1)
	if in.On != "" {
		if on, err = time.Parse(time.DateOnly, in.On); err != nil {
			return no(http.StatusUnprocessableEntity, "on is a day, as 2027-02-15.")
		}
	}
	what, ok := bizapps.CleanFor(in.For)
	switch {
	case !ok:
		return no(http.StatusUnprocessableEntity, "for is what this payment is for, in up to 40 letters; leave it out to use the agreement's own words.")
	case what == "":
		what = g.For
	}
	// Asked before, under the same number: how that one stands.
	var had repeatRow
	err = tx.QueryRow(ctx, `SELECT `+repeatCols+` FROM app_agreement_payments d WHERE d.agreement_id = $1 AND d.ref = $2`, g.ID, in.Ref).Scan(had.dest()...)
	switch {
	case err == nil && (had.Amount != in.AmountKobo || in.On != "" && !had.On.Equal(on)):
		return no(http.StatusConflict, "You used that ref already, for another amount or day. Give each payment a ref of its own.")
	case err == nil:
		return g.bizRepeat(&had), nil
	case !errors.Is(err, pgx.ErrNoRows):
		return bizRepeatOut{}, err
	}
	switch n := g.Period(*g.Joined, on); {
	case g.State != "active":
		return no(http.StatusConflict, "This has ended, so nothing more can be asked for.")
	case g.By != bizapps.ByAsk:
		return no(http.StatusConflict, "Taskiem starts each payment of this one, on its date. You do not ask for it.")
	case in.AmountKobo < bizapps.MinPayKobo:
		return no(http.StatusUnprocessableEntity, "amount_kobo is a whole number of kobo, from 100 (₦1).")
	case in.AmountKobo > g.on(on):
		return no(http.StatusConflict, "They agreed to "+invoicing.Naira(g.on(on))+" at most for each payment. Nothing is taken.")
	case g.priced(on) && (g.PriceOK == nil || !*g.PriceOK):
		return no(http.StatusConflict, "You asked for a new price from "+dayOut(*g.PriceFrom)+", and they have not agreed to it.")
	case !on.After(today):
		return no(http.StatusConflict, "The earliest day is tomorrow: they are told a day before.")
	case on.After(today.AddDate(0, 0, bizapps.RepeatAhead)):
		return no(http.StatusConflict, "Ask at most "+strconv.Itoa(bizapps.RepeatAhead)+" days before.")
	case n < 0:
		return no(http.StatusConflict, "What they agreed to ends on "+dayOut(*g.EndsOn)+".")
	default:
		had.Seq = n
	}
	a, err := liveAppTx(ctx, tx, tenant, g.Customer)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return bizRepeatOut{}, err
	}
	if err != nil || a.Status != "live" {
		return no(http.StatusConflict, "Your app is not open now, so nobody can pay in it.")
	}
	var held, paid bool
	if err := tx.QueryRow(ctx, `SELECT pay_held_at IS NOT NULL, EXISTS (SELECT 1 FROM app_payments WHERE tenant_id = $1 AND customer_id = $2 AND ref = $3 AND state = 'paid') FROM business_apps WHERE tenant_id = $1`, tenant, g.Customer, in.Ref).Scan(&held, &paid); err != nil {
		return bizRepeatOut{}, err
	}
	if held {
		return no(http.StatusConflict, "Your app is not receiving payments: your system has not answered for payments people made. Answer those first.")
	}
	if paid {
		return no(http.StatusConflict, "This person paid for that ref already. Give each payment a ref of its own.")
	}
	// Any not over yet, whichever period it is of, and what became of this
	// period's.
	var open, state string
	if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT state FROM app_agreement_payments WHERE agreement_id = $1 AND closed_at IS NULL LIMIT 1), ''),
		COALESCE((SELECT state FROM app_agreement_payments WHERE agreement_id = $1 AND seq = $2 AND state NOT IN ('missed', 'cancelled')), '')`, g.ID, had.Seq).Scan(&open, &state); err != nil {
		return bizRepeatOut{}, err
	}
	often := map[string]string{bizapps.EveryWeek: "week", bizapps.EveryMonth: "month", bizapps.EveryTerm: "term"}[g.Every]
	switch {
	case state == "skipped":
		return no(http.StatusConflict, "They skipped this "+often+"'s payment.")
	case state != "":
		return no(http.StatusConflict, "They agreed to one payment a "+often+", and this "+often+"'s was asked for.")
	case open != "":
		return no(http.StatusConflict, "The payment before this one is not over yet. Ask again once it is.")
	}
	d := repeatRow{ID: uuid.Must(uuid.NewV7()), Tenant: tenant, Agreement: g.ID, Seq: had.Seq, On: on, Amount: in.AmountKobo, For: what, Ref: &in.Ref, State: "planned"}
	_, err = tx.Exec(ctx, `INSERT INTO app_agreement_payments (id, tenant_id, agreement_id, person_id, seq, on_day, amount_kobo, what_for, ref, next_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now() + $10::interval)`,
		d.ID, tenant, g.ID, g.Person, d.Seq, on, d.Amount, what, in.Ref, repeatTellAt(on, now).Sub(now).String())
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return no(http.StatusConflict, "That payment was asked for just now.")
	}
	return g.bizRepeat(&d), err
}

// priceAgreements is POST /v1/app/agreements/price {plan | agreement,
// amount_kobo, from, why}: a new price, for everyone on a plan or for one
// person, from a day at least a week ahead. A higher one needs each
// person's yes; a lower one does not.
func (s *Server) priceAgreements(w http.ResponseWriter, r *http.Request) {
	ctx, tenant := r.Context(), principalFrom(r.Context()).TenantID
	var in struct {
		Plan       string `json:"plan"`
		Agreement  string `json:"agreement"`
		AmountKobo int64  `json:"amount_kobo"`
		From       string `json:"from"`
		Why        string `json:"why"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	bad := func(msg string) { writeErr(w, http.StatusUnprocessableEntity, msg) }
	from, err := time.Parse(time.DateOnly, in.From)
	why, ok := bizapps.CleanWhy(in.Why)
	now := s.appNow()
	switch {
	case (in.Plan == "") == (in.Agreement == ""):
		bad("Name a plan, for everyone on it, or one agreement.")
		return
	case in.AmountKobo < bizapps.MinPayKobo || in.AmountKobo > bizapps.MaxPayKobo:
		bad("amount_kobo is a whole number of kobo, from 100 (₦1).")
		return
	case err != nil:
		bad("from is the day the new price starts, as 2027-05-15.")
		return
	case from.Before(dayOf(now).AddDate(0, 0, bizapps.RepeatPriceNotice)):
		bad("Start the new price at least " + strconv.Itoa(bizapps.RepeatPriceNotice) + " days from now, so people can read of it first.")
		return
	case !ok:
		bad("why is why the price changes, in up to 60 letters.")
		return
	}
	asked, lower := 0, 0
	err = s.tx(r, func(tx pgx.Tx) error {
		cond, arg := `g.plan = $2`, any(in.Plan)
		if in.Agreement != "" {
			g, err := companyAgreement(ctx, tx, tenant, in.Agreement, "")
			if err != nil {
				return err
			}
			if g.State != "active" {
				return customerSendErr{http.StatusConflict, "This has ended, so its price cannot change."}
			}
			cond, arg = `g.id = $2`, g.ID
		}
		// The price they have: one agreed to and not started is theirs too,
		// and is replaced. The round tells each of them.
		rows, err := tx.Query(ctx, `UPDATE app_agreements g SET price_kobo = $3, price_from = $4, price_why = NULLIF($5, ''), price_ok = CASE WHEN $3 <= g.amount_kobo THEN true END, price_told_at = NULL, look_at = now()
			WHERE g.tenant_id = $1 AND `+cond+` AND g.state = 'active' AND g.ends_on >= $4 AND ($3 <> g.amount_kobo OR g.price_kobo IS NOT NULL)
				AND (g.price_kobo, g.price_from) IS DISTINCT FROM ($3, $4) RETURNING g.price_ok IS TRUE`, tenant, arg, in.AmountKobo, from, why)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[bool])
		if err != nil {
			return err
		}
		for _, l := range list {
			if l {
				lower++
			} else {
				asked++
			}
		}
		raw, _ := json.Marshal(in)
		var detail map[string]any
		_ = json.Unmarshal(raw, &detail)
		return auditTx(r, tx, "app.agreement_price", "app", detail)
	})
	if err != nil {
		s.bizFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"asked": asked, "lower": lower})
}
