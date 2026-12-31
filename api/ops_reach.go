package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/embedsites"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Messages and addresses (docs/operator-console.md#messages-and-addresses):
// what of a business's could not be sent and why, its own domains, websites
// and forms; and helping one person whose codes, links or notifications do
// not come. Never who a message was to, or what it said.

func (s *Server) opsReachRoutes(r chi.Router) {
	r.Get("/tenants/{id}/reach", s.opsReach)
	r.Post("/tenants/{id}/messages/{message}/retry", s.opsMessageRetry)
	r.Get("/tenants/{id}/domains/{domain}/check", s.opsDomainCheck)
	r.Post("/tenants/{id}/domains/{domain}/verify", s.opsDomainVerify)
	r.Post("/tenants/{id}/domains/{domain}/release", s.opsDomainRelease)
	r.Post("/tenants/{id}/page-address/release", s.opsAddressRelease)
	r.Get("/forms/{form}", s.opsFindForm)
	r.Post("/tenants/{id}/forms/{form}/lift-guard", s.opsLiftGuard)
	r.Post("/accounts/{id}/unlock-codes", s.opsUnlockCodes)
	r.Post("/accounts/{id}/email-link", s.opsEmailLink)
	r.Post("/accounts/{id}/test-push", s.opsTestPush)
}

// opsUnsent is a message in chat (to staff or a customer) that gave up.
type opsUnsent struct {
	ID       uuid.UUID     `json:"id"`
	Kind     string        `json:"kind"`
	Channel  string        `json:"channel"`
	Customer bool          `json:"to_customer"`
	Attempts int           `json:"attempts"`
	At       time.Time     `json:"at"`
	Fault    *opsFaultKind `json:"fault"`
}

// opsUnsentKind is how many by one way failed for one kind of reason.
type opsUnsentKind struct {
	Channel string        `json:"channel"`
	Count   int64         `json:"count"`
	LastAt  time.Time     `json:"last_at"`
	Fault   *opsFaultKind `json:"fault"`
}

type opsSent struct {
	Channel string `json:"channel"`
	Status  string `json:"status"`
	Count   int64  `json:"count"`
}

type opsOwnDomain struct {
	ID           uuid.UUID  `json:"id"`
	Host         string     `json:"host"`
	Primary      bool       `json:"primary"`
	VerifiedAt   *time.Time `json:"verified_at"`
	CheckedAt    *time.Time `json:"checked_at"`
	FailingSince *time.Time `json:"failing_since"`
	UnverifiedAt *time.Time `json:"unverified_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

type opsPageAddress struct {
	Slug   string    `json:"slug"`
	Status string    `json:"status"`
	Edited time.Time `json:"edited_at"`
	// Free is that staff may give the address back (opsAddressFree).
	Free bool `json:"may_release"`
}

type opsForm struct {
	ID           uuid.UUID  `json:"id"`
	Public       string     `json:"public_id"`
	Status       string     `json:"status"`
	Environment  string     `json:"environment"`
	Answers      int64      `json:"answers"`
	OpensAt      *time.Time `json:"opens_at"`
	ClosesAt     *time.Time `json:"closes_at"`
	Full         bool       `json:"full"`
	GuardedSince *time.Time `json:"guarded_since"`
	GuardedUntil *time.Time `json:"guarded_until"`
	SuspendedAt  *time.Time `json:"suspended_at"`
}

type opsReachView struct {
	Unsent  []opsUnsent     `json:"unsent"`
	Total   int64           `json:"unsent_total"`
	Replies []opsUnsentKind `json:"replies"`  // people's own replies to customers, that failed
	Notes   []opsUnsentKind `json:"notes"`    // SMS and email to customers, that failed
	Sent    []opsSent       `json:"messages"` // SMS and email, by how they went
	Address *opsPageAddress `json:"page_address"`
	Domains []opsOwnDomain  `json:"domains"`
	Sites   []opsOwnDomain  `json:"sites"`
	Forms   []opsForm       `json:"forms"`
	FormsN  int64           `json:"forms_total"`
}

const (
	opsUnsentShown = 50
	opsFormsShown  = 50
	// opsRetryFor is how long after it gave up a message may be sent again:
	// an older one would only confuse whoever reads it.
	opsRetryFor = 7 * 24 * time.Hour
	// opsAddressFree is how long a page nobody published must be left alone
	// before its address may go to someone else.
	opsAddressFree = 90 * 24 * time.Hour
)

const opsFormCols = `id, public_id, status, environment, submissions::bigint, opens_at, closes_at, COALESCE(submissions >= max_submissions, false),
	CASE WHEN guarded_until > now() THEN guarded_since END, CASE WHEN guarded_until > now() THEN guarded_until END, suspended_at`

// opsReach is GET /tenants/{id}/reach.
func (s *Server) opsReach(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t, err := s.opsPlanBusiness(ctx, chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var x opsReachView
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) (err error) {
		x, err = opsReachTx(ctx, tx, t.ID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "reach": x, "at": time.Now()})
}

func opsReachTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (x opsReachView, err error) {
	rows, err := tx.Query(ctx, `SELECT id, kind, channel, user_id IS NULL, attempts, finished_at, COALESCE(last_error, '') FROM whatsapp_outbox
		WHERE tenant_id = $1 AND status = 'dead' AND finished_at > now() - make_interval(secs => $2) ORDER BY finished_at DESC LIMIT $3`, id, opsRetryFor.Seconds(), opsUnsentShown)
	if err != nil {
		return x, err
	}
	if x.Unsent, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (u opsUnsent, err error) {
		var said string
		err = r.Scan(&u.ID, &u.Kind, &u.Channel, &u.Customer, &u.Attempts, &u.At, &said)
		u.Fault = opsSendFault(said, u.Channel)
		return u, err
	}); err != nil {
		return x, err
	}
	x.Unsent = nonNil(x.Unsent)
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM whatsapp_outbox WHERE tenant_id = $1 AND status = 'dead' AND finished_at > now() - make_interval(secs => $2)`, id, opsRetryFor.Seconds()).Scan(&x.Total); err != nil {
		return x, err
	}
	if x.Replies, err = opsUnsentKinds(ctx, tx, `SELECT v.line, COALESCE(m.failure, ''), m.created_at FROM customer_messages m JOIN customer_conversations v ON v.id = m.conversation_id
		WHERE m.tenant_id = $1 AND m.mine AND m.delivery = 'failed' AND m.created_at > now() - interval '30 days' ORDER BY m.created_at DESC LIMIT 1000`, id); err != nil {
		return x, err
	}
	if x.Notes, err = opsUnsentKinds(ctx, tx, `SELECT channel, COALESCE(last_error, ''), COALESCE(finished_at, created_at) FROM platform_messages
		WHERE tenant_id = $1 AND status IN ('dead', 'unknown') AND created_at > now() - interval '30 days' ORDER BY created_at DESC LIMIT 1000`, id); err != nil {
		return x, err
	}
	if x.Sent, err = opsRows[opsSent](ctx, tx, `SELECT channel, status, count(*) FROM platform_messages
		WHERE tenant_id = $1 AND created_at > now() - interval '30 days' GROUP BY 1, 2 ORDER BY 1, 3 DESC`, id); err != nil {
		return x, err
	}
	var a opsPageAddress
	switch err = tx.QueryRow(ctx, `SELECT COALESCE(published_slug, slug), status, updated_at, `+opsAddressFreeSQL+` FROM storefronts WHERE tenant_id = $1`, id, opsAddressFree.Seconds()).
		Scan(&a.Slug, &a.Status, &a.Edited, &a.Free); {
	case err == nil:
		x.Address = &a
	case !errors.Is(err, pgx.ErrNoRows):
		return x, err
	}
	if x.Domains, err = opsRows[opsOwnDomain](ctx, tx, `SELECT id, host, is_primary, verified_at, checked_at, failing_since, unverified_at, created_at
		FROM storefront_domains WHERE tenant_id = $1 ORDER BY is_primary DESC, created_at`, id); err != nil {
		return x, err
	}
	if x.Sites, err = opsRows[opsOwnDomain](ctx, tx, `SELECT id, replace(origin, 'https://', ''), false, verified_at, checked_at, failing_since, unverified_at, created_at
		FROM embed_sites WHERE tenant_id = $1 ORDER BY created_at LIMIT 50`, id); err != nil {
		return x, err
	}
	if x.Forms, err = opsRows[opsForm](ctx, tx, `SELECT `+opsFormCols+` FROM form_endpoints WHERE tenant_id = $1
		ORDER BY guarded_until > now() DESC NULLS LAST, status = 'live' DESC, updated_at DESC LIMIT $2`, id, opsFormsShown); err != nil {
		return x, err
	}
	return x, tx.QueryRow(ctx, `SELECT count(*) FROM form_endpoints WHERE tenant_id = $1`, id).Scan(&x.FormsN)
}

// opsUnsentKinds counts failures by way and kind of reason, from rows of a
// way, what was said and when. What was said is not told.
func opsUnsentKinds(ctx context.Context, tx pgx.Tx, sql string, id uuid.UUID) ([]opsUnsentKind, error) {
	rows, err := tx.Query(ctx, sql, id)
	if err != nil {
		return nil, err
	}
	out := []opsUnsentKind{}
	at := map[string]int{}
	var channel, said string
	var when time.Time
	_, err = pgx.ForEachRow(rows, []any{&channel, &said, &when}, func() error {
		f := opsSendFault(said, channel)
		key := channel
		if f != nil {
			key = fmt.Sprintf("%s %s %d", channel, f.Class, f.HTTP)
		}
		i, seen := at[key]
		if !seen {
			i = len(out)
			at[key] = i
			out = append(out, opsUnsentKind{Channel: channel, LastAt: when, Fault: f})
		}
		out[i].Count++
		return nil
	})
	return out, err
}

// opsSendFault is the kind of a sending's failure, by the way it went.
func opsSendFault(said, channel string) *opsFaultKind {
	f := opsTextFault(said)
	if f != nil {
		f.Connector = channel
	}
	return f
}

// opsMessageRetry sends a chat message that gave up again. What it says is
// made when it goes, so it is as things are then; one no longer needed (an
// approval someone decided) is dropped, not sent.
func (s *Server) opsMessageRetry(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "message", "message")
	if !ok {
		return
	}
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.message.retry", id.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		var kind string
		err := tx.QueryRow(r.Context(), `UPDATE whatsapp_outbox SET status = 'pending', attempts = 0, next_attempt_at = now(), finished_at = NULL
			WHERE tenant_id = $1 AND id = $2 AND status = 'dead' AND finished_at > now() - make_interval(secs => $3) RETURNING kind`, tenant, id, opsRetryFor.Seconds()).Scan(&kind)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: that message is on its way already, was sent, or failed more than 7 days ago", errConflict)
		}
		if err != nil {
			return err
		}
		detail["message"], detail["kind"] = id, kind
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.message_retry", id.String(), map[string]any{"reason": detail["reason"], "kind": kind})
	}) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

// opsAskOf reads a request for one thing named in the path.
func (s *Server) opsAskOf(w http.ResponseWriter, r *http.Request, req any, param, what string) (uuid.UUID, bool) {
	if err := decodeBody(r, req); err != nil {
		s.fail(w, r, err)
		return uuid.Nil, false
	}
	return opsID(w, r, param, what)
}

// --- the page's addresses ---

func (s *Server) siteProver() *embedsites.Prover {
	if s.SiteProver != nil {
		return s.SiteProver
	}
	return &embedsites.Prover{LookupTXT: LookupTXT}
}

// opsDomainOf reads a business's domain; it has answered when !ok.
func (s *Server) opsDomainOf(w http.ResponseWriter, r *http.Request) (d storefront.Domain, ok bool) {
	id, ok := opsID(w, r, "domain", "domain")
	if !ok {
		return d, false
	}
	t, err := s.opsPlanBusiness(r.Context(), chi.URLParam(r, "id"))
	if err == nil {
		err = db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) (err error) {
			d, err = storefront.GetDomain(r.Context(), tx, t.ID, id)
			return err
		})
	}
	if errors.Is(err, storefront.ErrDomainNotFound) {
		writeErr(w, http.StatusNotFound, "the business has removed that domain")
		return d, false
	}
	if err != nil {
		s.opsPlanFail(w, r, err)
		return d, false
	}
	return d, true
}

// opsDomainCheck looks up a domain's records now, as the business's own
// "Check now" does. It changes nothing.
func (s *Server) opsDomainCheck(w http.ResponseWriter, r *http.Request) {
	d, ok := s.opsDomainOf(w, r)
	if !ok {
		return
	}
	checks := storefront.CheckRecords(r.Context(), d, s.domainTarget(), storefront.Resolver{TXT: LookupTXT, CNAME: LookupCNAME, Host: LookupHost})
	proven, inconclusive, _ := s.siteProver().Prove(r.Context(), d.Site())
	writeJSON(w, http.StatusOK, map[string]any{"checks": checks, "proven": proven, "unsure": !proven && inconclusive, "verified_at": d.VerifiedAt, "at": time.Now()})
}

// opsDomainVerify serves a domain whose proof is there again, as the
// business's own "Check now" does: a business that put its record back and
// did not press it waits for nothing else.
func (s *Server) opsDomainVerify(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "domain", "domain")
	if !ok {
		return
	}
	d, ok := s.opsDomainOf(w, r)
	if !ok {
		return
	}
	proven, _, _ := s.siteProver().Prove(r.Context(), d.Site())
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.domain.verify", id.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		if !proven {
			return fmt.Errorf("%w: the TXT record that shows the domain is theirs is not there now", errConflict)
		}
		_, err := storefront.VerifyDomain(r.Context(), tx, tenant, id)
		switch {
		case errors.Is(err, storefront.ErrDomainTaken):
			return fmt.Errorf("%w: another business's page is on that domain: find that business, and release the domain there if it is no longer theirs", errConflict)
		case errors.Is(err, storefront.ErrDomainNotFound):
			return fmt.Errorf("%w: the business has removed that domain", errConflict)
		case err != nil:
			return err
		}
		detail["domain"] = d.Host
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.domain_verify", d.Host, map[string]any{"reason": detail["reason"]})
	}) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"domain": d.Host})
}

// opsDomainRelease takes a domain off a page whose owner no longer proves
// it, so that its new owner can use it. One that is still proven stays.
func (s *Server) opsDomainRelease(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "domain", "domain")
	if !ok {
		return
	}
	d, ok := s.opsDomainOf(w, r)
	if !ok {
		return
	}
	proven, inconclusive, _ := s.siteProver().Prove(r.Context(), d.Site())
	var business uuid.UUID
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.domain.release", id.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		business = tenant
		switch {
		case proven:
			return fmt.Errorf("%w: this business still shows that the domain is theirs (its TXT record is there): it stays", errConflict)
		case inconclusive:
			return fmt.Errorf("%w: the domain's records could not be looked up just now: try again in a few minutes", errConflict)
		}
		released, err := storefront.UnverifyDomain(r.Context(), tx, tenant, id)
		if err != nil {
			return err
		}
		if !released {
			return fmt.Errorf("%w: that domain does not show their page now, so nothing holds it", errConflict)
		}
		detail["domain"] = d.Host
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.domain_release", d.Host, map[string]any{"reason": detail["reason"]})
	}) {
		return
	}
	s.background(r.Context(), "domain released", func(ctx context.Context) {
		s.tellHolders(ctx, business, []string{PermStorefrontManage}, "domain:released:"+id.String(), "/storefront", func(l lang.Tag) (string, string) {
			return tr(l, "domain.released.title", "domain", d.Host), tr(l, "domain.released.body", "domain", d.Host)
		})
	})
	writeJSON(w, http.StatusOK, map[string]any{"domain": d.Host})
}

// opsAddressFreeSQL is whether a page's Taskiem address may go to someone
// else: it was never published, and nobody touched it for $2 seconds.
const opsAddressFreeSQL = `(status = 'draft' AND published_version = 0 AND published_slug IS NULL AND updated_at < now() - make_interval(secs => $2))`

// opsAddressRelease frees the address of a page nobody published. The
// draft stays, at an address of its own.
func (s *Server) opsAddressRelease(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var business uuid.UUID
	var was, now string
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.address.release", chi.URLParam(r, "id"), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		business = tenant
		err := tx.QueryRow(r.Context(), `SELECT slug FROM storefronts WHERE tenant_id = $1 AND `+opsAddressFreeSQL+` FOR UPDATE`, tenant, opsAddressFree.Seconds()).Scan(&was)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: only the address of a page never published, and left alone for 90 days, can be released", errConflict)
		}
		if err != nil {
			return err
		}
		// Long enough that nobody would have chosen it.
		now = "page-" + uuid.NewString()[:13]
		if _, err := tx.Exec(r.Context(), `UPDATE storefronts SET slug = $2, updated_at = now() WHERE tenant_id = $1`, tenant, now); err != nil {
			return err
		}
		detail["address"] = was
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.address_release", was, map[string]any{"reason": detail["reason"], "now": now})
	}) {
		return
	}
	s.background(r.Context(), "address released", func(ctx context.Context) {
		s.tellHolders(ctx, business, []string{PermStorefrontManage}, "address:released", "/storefront", func(l lang.Tag) (string, string) {
			return tr(l, "address.released.title"), tr(l, "address.released.body", "address", was)
		})
	})
	writeJSON(w, http.StatusOK, map[string]any{"address": was})
}

// --- forms ---

var opsFormID = regexp.MustCompile(`^[a-z0-9]{12}$`)

// opsFindForm is GET /forms/{form}: whose form an address is.
func (s *Server) opsFindForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	none := func() { writeErr(w, http.StatusNotFound, "no form has that address") }
	public := chi.URLParam(r, "form")
	if !opsFormID.MatchString(public) {
		none()
		return
	}
	var tenant, id uuid.UUID
	err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT tenant_id, endpoint_id FROM taskiem_ops_form_of($1)`, public).Scan(&tenant, &id)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		none()
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	t, err := s.opsPlanBusiness(ctx, tenant.String())
	if errors.Is(err, errNotFoundTenant) {
		none()
		return
	}
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var forms []opsForm
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		forms, err = opsRows[opsForm](ctx, tx, `SELECT `+opsFormCols+` FROM form_endpoints WHERE tenant_id = $1 AND id = $2`, tenant, id)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(forms) == 0 {
		none()
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "form": forms[0], "at": time.Now()})
}

// opsLiftGuard ends the hour a form asks everyone for a phone code, when
// what looked like an attack was a busy day. More than its limit again, and
// it is guarded again.
func (s *Server) opsLiftGuard(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "form", "form")
	if !ok {
		return
	}
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.form.lift_guard", id.String(), func(tx pgx.Tx, tenant uuid.UUID, detail map[string]any) error {
		tag, err := tx.Exec(r.Context(), `UPDATE form_endpoints SET guarded_until = now() WHERE tenant_id = $1 AND id = $2 AND guarded_until > now()`, tenant, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: that form is not guarded now", errConflict)
		}
		detail["form"] = id
		return tenantAudit(r, tx, tenant, operatorFrom(r.Context()).Actor(), "staff.form_guard_lift", id.String(), map[string]any{"reason": detail["reason"]})
	}) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

// --- one person ---

// opsPersonHelps is how many times a day staff may do each of these for
// one person, whoever asks: someone who talks one member of staff round,
// then the next, gets no further.
const opsPersonHelps = 3

// opsPersonChange is a change staff make for a person: their account read
// by do in the platform's scope, with a reason and the passkey. It has
// answered when it returns false.
func (s *Server) opsPersonChange(w http.ResponseWriter, r *http.Request, id uuid.UUID, req opsAsk, op, action string, do func(tx pgx.Tx, p opsPersonBrief, detail map[string]any) error) bool {
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, op, id.String()) {
		return false
	}
	ctx := r.Context()
	detail := map[string]any{"reason": reason}
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem_ops_person_help:' || $1, 0))`, id.String()); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = $2 AND target = $3 AND at > now() - interval '1 day'`, ops.PlatformChain, action, id.String()).Scan(&n); err != nil {
			return err
		}
		if n >= opsPersonHelps {
			return refuse("that was done %d times for this person in a day: wait until tomorrow, and make sure it is them", n)
		}
		p, err := opsPersonBriefTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if op != "ops.person.pay_ways" { // the rest help someone in
			var locked bool
			if err := tx.QueryRow(ctx, `SELECT taskiem_account_locked($1)`, id).Scan(&locked); err != nil {
				return err
			}
			if locked {
				return refuse("the account is locked: nobody signs in to it until it is unlocked")
			}
		}
		if err := do(tx, p, detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, operatorFrom(ctx).Actor(), action, id.String(), detail)
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return false
	}
	return true
}

// opsPersonBrief is what these need of a person's account.
type opsPersonBrief struct {
	Status         string `json:"status"`
	Email          string `json:"email"`
	EmailConfirmed bool   `json:"email_confirmed"`
	Password       bool   `json:"password"`
	Businesses     []struct {
		ID     uuid.UUID `json:"id"`
		Status string    `json:"status"`
	} `json:"businesses"`
}

func opsPersonBriefTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (p opsPersonBrief, err error) {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_person($1)`, id).Scan(&raw); err != nil {
		return p, err
	}
	if len(raw) == 0 {
		return p, errOpsNotFound
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, err
	}
	if p.Status != "active" {
		return p, refuse("the account is %s", p.Status)
	}
	p.Email = realEmail(p.Email)
	return p, nil
}

// opsUnlockCodes lets someone ask for a sign-in code again. No code is
// shown, or sent by this.
func (s *Server) opsUnlockCodes(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "id", "person")
	if !ok {
		return
	}
	var n int
	var email string
	if !s.opsPersonChange(w, r, id, req, "ops.person.unlock_codes", "person.unlock_codes", func(tx pgx.Tx, p opsPersonBrief, detail map[string]any) error {
		email = p.Email
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_codes_unlock($1)`, id).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return refuse("none of their codes are locked: they can ask for one now")
		}
		detail["unlocked"] = n
		return nil
	}) {
		return
	}
	// They hear of it: someone else may have asked in their name.
	s.background(r.Context(), "codes unlocked", func(ctx context.Context) {
		s.tellYou(ctx, id, "Your sign-in codes are unlocked", "Taskiem support did this because someone asked for you. Was it not you? Tell us in Help.", "/you/help", "codes-unlocked")
		if email == "" || !s.mailOn() {
			return
		}
		if err := s.sendMail(ctx, email, "Your Taskiem sign-in codes are unlocked", `Taskiem support unlocked your sign-in codes, because someone told us they could not sign in to your account.

You can ask for a new code now. Never tell a code to anyone, even to us: we never ask for one.

If it was not you, sign in and tell us in Help.
`); err != nil {
			s.Logger.Error("codes unlocked: email not sent", "err", err)
		}
	})
	writeJSON(w, http.StatusOK, map[string]any{"unlocked": n})
}

// opsEmailLink sends a person the link that sets a new password or confirms
// their email, to the address on their account and no other.
func (s *Server) opsEmailLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		opsAsk
		Kind string `json:"kind"` // password or confirm
	}
	id, ok := s.opsAskOf(w, r, &req, "id", "person")
	if !ok {
		return
	}
	if req.Kind != "password" && req.Kind != "confirm" {
		writeErr(w, http.StatusBadRequest, "kind is password or confirm")
		return
	}
	if !s.mailOn() {
		writeErr(w, http.StatusServiceUnavailable, "this Taskiem cannot send email")
		return
	}
	if req.Kind == "password" {
		usable, err := s.passwordUsable(r.Context(), id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !usable {
			writeErr(w, http.StatusConflict, "a password does not sign them in: they are in no business, or each of theirs signs in through its own system")
			return
		}
	}
	var email, token string
	if !s.opsPersonChange(w, r, id, req.opsAsk, "ops.person.email_link", "person.email_link", func(tx pgx.Tx, p opsPersonBrief, detail map[string]any) error {
		email = p.Email
		detail["kind"] = req.Kind
		switch {
		case email == "":
			return refuse("their account has no email")
		case req.Kind == "password" && !p.Password:
			return refuse("their account has no password: they sign in another way")
		case req.Kind == "password":
			var selector, secret []byte
			token, selector, secret = newResetToken()
			_, err := tx.Exec(r.Context(), `SELECT taskiem_auth_password_reset_issue($1, $2, $3, $4::interval, $5)`, id, selector, secret, resetTTL.String(), "staff")
			return err
		case p.EmailConfirmed:
			return refuse("their email is confirmed already")
		}
		for _, b := range p.Businesses {
			if b.Status != "active" {
				continue
			}
			if _, err := tx.Exec(r.Context(), "SELECT set_config('app.tenant_scope', $1, true)", db.Scope(ops.PlatformChain, b.ID)); err != nil {
				return err
			}
			var err error
			token, err = issueVerification(r.Context(), tx, b.ID, id, email)
			return err
		}
		return refuse("they are in no business that is open: they confirm it in the app, under You")
	}) {
		return
	}
	subject, body := opsLinkMail(req.Kind, email, s.PublicURL, token)
	if err := s.sendMail(r.Context(), email, subject, body); err != nil {
		s.Logger.Error("staff: link not sent", "err", err)
		writeErr(w, http.StatusBadGateway, "the email could not be sent just now: try again in a few minutes")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent_to": maskEmail(email)})
}

// opsLinkMail is the email with a link staff sent. The token is in the
// fragment, which browsers send to no server.
func opsLinkMail(kind, email, public, token string) (subject, body string) {
	what, page, lasts := "choose a new password", "/reset-password#token=", "30 minutes"
	subject = "Reset your Taskiem password"
	if kind == "confirm" {
		what, page, lasts = "confirm that "+email+" is your email address", "/verify-email#token=", "24 hours, while you are signed in"
		subject = "Confirm your email for Taskiem"
	}
	return subject, fmt.Sprintf(`Someone told Taskiem support that they could not get into your account, so we sent you this link to %s. It works once, for %s:

%s

We will never ask you for this link, a code or your password.

If it was not you, ignore this email: nothing changes.
`, what, lasts, strings.TrimRight(public, "/")+page+token)
}

// opsDevice is a phone or browser that takes a person's notifications.
type opsDevice struct {
	Tenant       *uuid.UUID `json:"tenant_id"`
	Business     *string    `json:"business"`
	Kind         string     `json:"kind"`
	Platform     *string    `json:"platform"`
	CreatedAt    time.Time  `json:"created_at"`
	LastSentAt   *time.Time `json:"last_sent_at"`
	LastOKAt     *time.Time `json:"last_ok_at"`
	FailingSince *time.Time `json:"failing_since"`
	SignedIn     bool       `json:"signed_in"`
}

func opsDevicesTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) ([]opsDevice, error) {
	return opsRows[opsDevice](ctx, tx, `SELECT tenant_id, business, kind, platform, created_at, last_sent_at, last_ok_at, failed_since, signed_in FROM taskiem_ops_devices($1)`, id)
}

// opsTestPush sends a test notification to each of a person's devices: on
// their own side, and in each business, as each is reached apart.
func (s *Server) opsTestPush(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "id", "person")
	if !ok {
		return
	}
	if s.Push == nil || !s.Push.Enabled() {
		writeErr(w, http.StatusConflict, "this Taskiem cannot send notifications")
		return
	}
	sides := map[uuid.UUID]bool{}
	n := 0
	if !s.opsPersonChange(w, r, id, req, "ops.person.test_push", "person.test_push", func(tx pgx.Tx, _ opsPersonBrief, detail map[string]any) error {
		devices, err := opsDevicesTx(r.Context(), tx, id)
		if err != nil {
			return err
		}
		for _, d := range devices {
			if !d.SignedIn {
				continue
			}
			side := uuid.Nil
			if d.Tenant != nil {
				side = *d.Tenant
			}
			sides[side] = true
			n++
		}
		if n == 0 {
			return refuse("no phone or browser of theirs takes notifications now: they turn them on in the app, and stay signed in")
		}
		detail["devices"] = n
		return nil
	}) {
		return
	}
	q := push.Queued{Title: "A test from Taskiem support", Body: "Notifications reach this device.", Tag: "staff-test"}
	for side := range sides {
		var err error
		if side == uuid.Nil {
			q.Kind, q.Link = push.KindYou, "/you"
			err = db.InPersonTx(r.Context(), s.Store.Pool, id, func(tx pgx.Tx) error { return push.EnqueueTx(r.Context(), tx, uuid.Nil, []uuid.UUID{id}, q) })
		} else {
			q.Kind, q.Link = push.KindTest, "/"
			err = db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{side}, func(tx pgx.Tx) error { return push.EnqueueTx(r.Context(), tx, side, []uuid.UUID{id}, q) })
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": n})
}
