package forms

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/sender"
)

// AlertFormRequest is the alert members of a role get for a form step
// addressed to them: its link opens in the app.
const AlertFormRequest = "form.request"

// AlertFormGuarded is the alert a business's owners get when one of its
// forms goes over its own submission limit and asks for a phone code
// first for the next hour (forms 7.3): once per guard.
const AlertFormGuarded = "form.guarded"

// Tick sends what is due: form steps' links and reminders, verification
// codes, and expires requests past their time. The api role runs it.
func (s *Service) Tick(ctx context.Context) error {
	errs := []error{s.SendCodes(ctx), s.alertGuarded(ctx)}
	rows, err := s.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_form_request_tenants()`)
	if err != nil {
		return fmt.Errorf("which businesses have form requests: %w", errors.Join(append(errs, err)...)) // the round's own failure, not a tenant's
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("which businesses have form requests: %w", errors.Join(append(errs, err)...))
	}
	for _, t := range tenants {
		if err := s.sendRequests(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: %w", t, err))
		}
	}
	return errors.Join(errs...)
}

// alertGuarded tells the owners of each form guarded now (it went over
// its submission limit, taskiem_public_form_tripped) that it is under
// attack, once per guard (the alert's dedup key holds when it began).
func (s *Service) alertGuarded(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, `SELECT tenant_id, endpoint_id, guarded_since FROM taskiem_form_guards()`)
	if err != nil {
		return err
	}
	type guard struct {
		tenant, endpoint uuid.UUID
		since            time.Time
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (guard, error) {
		var g guard
		return g, r.Scan(&g.tenant, &g.endpoint, &g.since)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, g := range list {
		err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{g.tenant}, func(tx pgx.Tx) error {
			var name, env string
			if err := tx.QueryRow(ctx, `SELECT w.name, e.environment FROM form_endpoints e JOIN workflows w ON w.id = e.workflow_id WHERE e.id = $1`, g.endpoint).Scan(&name, &env); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				return err
			}
			_, err := alerts.TellOwners(ctx, tx, g.tenant, alerts.Alert{Kind: AlertFormGuarded, Dedup: g.endpoint.String() + ":" + g.since.UTC().Format(time.RFC3339Nano),
				Title: "Your form " + name + " is getting too many answers",
				Body: "More than 500 answers an hour reached " + name + " (" + env + "), more than a busy day brings: it may be under attack. " +
					"For the next hour each person is asked for a code sent to their phone before the form opens, and answers over the limit are turned away. " +
					"If you expected this many, nothing else is needed; if not, you can close the form for now.",
				Detail: map[string]any{"endpoint": g.endpoint.String(), "environment": env, "since": g.since.UTC().Format(time.RFC3339)}})
			return err
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("form %s: %w", g.endpoint, err))
		}
	}
	return errors.Join(errs...)
}

type pending struct {
	id        uuid.UUID
	title     string
	recipient map[string]any
	prefill   map[string]any
	via       []string
	verify    bool
	remind    []time.Duration
	sent      *time.Time
	reminders int
	expires   time.Time
	business  string
	schema    map[string]any
}

// RequestLink is a form step's link on the form host.
func (s *Service) RequestLink(id uuid.UUID) string {
	return "https://" + s.FormHost + "/q/" + s.Keys.RequestToken(id.String())
}

func (s *Service) sendRequests(ctx context.Context, tenant uuid.UUID) error {
	var asks []ChatAsk
	var errs []error
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		asks, errs = nil, nil
		if _, err := tx.Exec(ctx, `UPDATE form_requests SET status = 'expired' WHERE status = 'pending' AND expires_at <= now()`); err != nil {
			return err
		}
		// What a chat sent towards a question no longer waiting goes.
		if _, err := tx.Exec(ctx, `DELETE FROM form_chat_answers c USING form_requests r WHERE r.id = c.request_id AND r.status <> 'pending'`); err != nil {
			return err
		}
		// Only what is due now takes a place in the batch, unsent requests
		// first: older requests whose next reminder is hours away must not
		// fill it and hold back a newer request's first link. The app clock
		// ($1) decides a reminder, as sendRequest does.
		rows, err := tx.Query(ctx, `SELECT r.id, r.title, r.recipient, r.prefill, r.via, r.verify,
			ARRAY(SELECT extract(epoch FROM x)::bigint FROM unnest(r.remind) x), r.sent_at, r.reminders_sent, r.expires_at, t.name, r.schema
			FROM form_requests r JOIN tenants t ON t.id = r.tenant_id
			WHERE r.status = 'pending' AND (r.sent_at IS NULL
			   OR (r.reminders_sent < cardinality(r.remind) AND r.sent_at + r.remind[r.reminders_sent + 1] <= $1))
			ORDER BY r.sent_at IS NOT NULL, r.created_at LIMIT 50 FOR UPDATE OF r SKIP LOCKED`, s.now())
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pending, error) {
			var p pending
			var secs []int64
			err := r.Scan(&p.id, &p.title, &p.recipient, &p.prefill, &p.via, &p.verify, &secs, &p.sent, &p.reminders, &p.expires, &p.business, &p.schema)
			for _, x := range secs {
				p.remind = append(p.remind, time.Duration(x)*time.Second)
			}
			return p, err
		})
		if err != nil {
			return err
		}
		for _, p := range list {
			// Each apart: one that cannot be sent leaves the others to go.
			var ask *ChatAsk
			if err := pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) (err error) {
				ask, err = s.sendRequest(ctx, tx, tenant, p)
				return err
			}); err != nil {
				errs = append(errs, fmt.Errorf("form request %s: %w", p.id, err))
				continue
			}
			if ask != nil {
				asks = append(asks, *ask)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Recorded as sent: now the chat apps (device fields §2).
	if s.Ask != nil {
		for _, a := range asks {
			s.Ask(ctx, a)
		}
	}
	return errors.Join(errs...)
}

func (s *Service) sendRequest(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p pending) (*ChatAsk, error) {
	now := s.now()
	first := p.sent == nil
	if !first && (p.reminders >= len(p.remind) || now.Before(p.sent.Add(p.remind[p.reminders]))) {
		return nil, nil
	}
	to, err := s.open(ctx, tx, tenant, p.recipient)
	if err != nil {
		return nil, err
	}
	role, _ := to["role"].(string)
	member, _ := to["member"].(string)
	if starter, _ := to["starter"].(bool); starter && member == "" {
		// Nobody started the run by hand (a schedule, an event, a
		// workflow): nobody to ask; the step waits for its timeout.
		if !first {
			return nil, nil
		}
		_, err = tx.Exec(ctx, `UPDATE form_requests SET sent_at = now(), note = $2 WHERE id = $1`, p.id, "No way to ask: nobody started this run by hand")
		return nil, err
	}
	if member != "" {
		if _, err := uuid.Parse(member); err != nil {
			// Not a member's id: nobody can answer it (and one bad request
			// must not hold up the business's others).
			if !first {
				return nil, nil
			}
			_, err = tx.Exec(ctx, `UPDATE form_requests SET sent_at = now(), note = $2 WHERE id = $1`, p.id, "No way to ask: the member named is not a member of this business")
			return nil, err
		}
	}
	if l, _ := to["link"].(string); l != "" || role != "" || member != "" {
		if !first {
			_, err = tx.Exec(ctx, `UPDATE form_requests SET reminders_sent = reminders_sent + 1 WHERE id = $1`, p.id)
			return nil, err
		}
		if l != "" {
			// The person working a business link: through the door.
			return s.sendToLink(ctx, tx, tenant, p, l)
		}
		ask, err := s.sendToMembers(ctx, tx, tenant, p, role, member)
		if ask != nil {
			// The run's starter: asked in the chat they started it from.
			ask.Starter, _ = to["starter"].(bool)
			ask.Channel, _ = to["channel"].(string)
		}
		return ask, err
	}
	return nil, s.sendLink(ctx, tx, tenant, p, to, first)
}

// sendToMembers asks members by role, or one member: their request opens
// in the app and the web, under To fill in, with an alert; then in their
// chat apps (the ChatAsk returned).
func (s *Service) sendToMembers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p pending, role, member string) (*ChatAsk, error) {
	{
		app := strings.TrimRight(s.AppURL, "/") + "/forms/requests/" + p.id.String()
		al := alerts.Alert{Kind: AlertFormRequest, Dedup: p.id.String(), Title: "To fill in: " + p.title,
			Body: "For members with the role " + role + ".", Link: app, Detail: map[string]any{"role": role, "request": p.id.String()}}
		if member != "" {
			var name string
			if err := tx.QueryRow(ctx, `SELECT COALESCE(NULLIF(u.name, ''), 'a member') FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $2 AND m.user_id = $1 LIMIT 1`, member, tenant).Scan(&name); err != nil {
				if !errors.Is(err, pgx.ErrNoRows) {
					return nil, err
				}
				// Not a member of this business: nobody can answer it.
				s.log().Warn("forms: a form step's member is not a member", "request", p.id)
				_, err = tx.Exec(ctx, `UPDATE form_requests SET sent_at = now(), note = $2 WHERE id = $1`, p.id, "No way to ask: the member named is not a member of this business")
				return nil, err
			}
			al.Body, al.Detail = "For "+name+".", map[string]any{"member": member, "request": p.id.String()}
		}
		if _, err := alerts.Notify(ctx, tx, tenant, al); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE form_requests SET sent_at = now() WHERE id = $1`, p.id); err != nil {
			return nil, err
		}
		ask := &ChatAsk{Tenant: tenant, Role: role, From: p.business, Request: p.id, Title: p.title, Schema: p.schema, Asking: tenant}
		if member != "" {
			u, err := uuid.Parse(member)
			if err != nil {
				return nil, nil //nolint:nilerr // not a member's id: asked in the app alone
			}
			ask.Users = []uuid.UUID{u}
		}
		return ask, nil
	}
}

// sendLink sends a phone's or an email's one-time link, by SMS or email.
func (s *Service) sendLink(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p pending, to map[string]any, first bool) error {
	link := s.RequestLink(p.id)
	phone, _ := to["phone"].(string)
	email, _ := to["email"].(string)
	text := p.title + ". Please fill it in here: " + link
	key := "form:" + p.id.String() + ":link"
	if !first {
		text = "Reminder: " + p.title + ". Please fill it in here: " + link
		key = fmt.Sprintf("form:%s:remind:%d", p.id, p.reminders+1)
	}
	sent := false
	var lastErr error
	for _, ch := range p.via {
		addr := phone
		channel := sender.SMS
		if ch == "email" {
			addr, channel = email, sender.Email
		}
		if addr == "" || s.Messages == nil {
			continue
		}
		m := sender.Message{Tenant: tenant, Channel: channel, Purpose: sender.PurposeLink, To: addr, SenderName: p.business,
			Text: text, Key: key + ":" + ch, ExpiresAt: p.expires}
		if channel == sender.Email {
			m.Subject = p.title
		}
		_, err := s.Messages.Enqueue(ctx, tx, m)
		if errors.Is(err, sender.ErrInvalid) || errors.Is(err, sender.ErrRecipientLimit) {
			lastErr = err
			continue
		}
		if err != nil {
			return err
		}
		sent = true
		break // the first channel that takes it
	}
	if !first {
		_, err := tx.Exec(ctx, `UPDATE form_requests SET reminders_sent = reminders_sent + 1 WHERE id = $1`, p.id)
		return err
	}
	if !sent {
		note := "No way to send the link: the step has no phone or email it can reach"
		if s.Messages == nil {
			note = "No way to send the link: messages are not configured on this deployment"
		} else if lastErr != nil {
			note = "The link could not be sent: " + lastErr.Error()
		}
		s.log().Warn("forms: a form step's link was not sent", "request", p.id, "why", note)
		_, err := tx.Exec(ctx, `UPDATE form_requests SET sent_at = now(), note = $2 WHERE id = $1`, p.id, note)
		return err
	}
	prefill, err := s.openAny(ctx, tx, tenant, p.prefill)
	if err != nil {
		return err
	}
	view := RequestView{}
	if m, ok := prefill.(map[string]any); ok {
		view.Prefill = m
	}
	if p.verify {
		if phone != "" {
			view.Channel, view.Hint = "sms", MaskPhone(phone)
		} else {
			view.Channel, view.Hint = "email", MaskEmail(email)
		}
	}
	sealed, err := s.Keys.Seal(RequestViewAAD(p.id.String()), view)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE form_requests SET sent_at = now(), token_hash = $2, public_view = $3 WHERE id = $1`,
		p.id, TokenHash(s.Keys.RequestToken(p.id.String())), sealed)
	return err
}

// open opens a sealed map's values (a recipient).
func (s *Service) open(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, m map[string]any) (map[string]any, error) {
	v, err := s.openAny(ctx, tx, tenant, m)
	if err != nil {
		return nil, err
	}
	out, _ := v.(map[string]any)
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func (s *Service) openAny(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	if s.Vault == nil {
		return v, nil
	}
	return pii.Open(ctx, s.Vault, tx, tenant, v, pii.Taint{})
}

// SendCodes sends the verification codes the form host asked for.
func (s *Service) SendCodes(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, `SELECT id, tenant_id, scope, payload FROM taskiem_form_codes_claim(20)`)
	if err != nil {
		return err
	}
	type code struct {
		id, tenant, scope uuid.UUID
		payload           []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (code, error) {
		var c code
		return c, r.Scan(&c.id, &c.tenant, &c.scope, &c.payload)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range list {
		var req CodeRequest
		if err := s.Keys.Open(CodeAAD(c.scope.String()), c.payload, &req); err != nil {
			continue
		}
		err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			var business string
			if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, c.tenant).Scan(&business); err != nil {
				return err
			}
			addr, channel := req.Address, req.Channel
			if addr == "" {
				// A form step's request: the code goes to its recipient.
				var recipient map[string]any
				if err := tx.QueryRow(ctx, `SELECT recipient FROM form_requests WHERE id = $1`, c.scope).Scan(&recipient); err != nil {
					return err
				}
				to, err := s.open(ctx, tx, c.tenant, recipient)
				if err != nil {
					return err
				}
				if p, _ := to["phone"].(string); p != "" {
					addr, channel = p, "sms"
				} else {
					addr, _ = to["email"].(string)
					channel = "email"
				}
			}
			if addr == "" || s.Messages == nil {
				return nil
			}
			ch := sender.SMS
			if channel == "email" {
				ch = sender.Email
			}
			subject := ""
			if ch == sender.Email {
				subject = "Your code"
			}
			_, err := s.Messages.Enqueue(ctx, tx, sender.Message{Tenant: c.tenant, Channel: ch, Purpose: sender.PurposeCode, To: addr, SenderName: business,
				Subject: subject, Text: "Your code is " + req.Code + ". It expires in 10 minutes. Never share it with anyone.", Key: "form-code:" + c.id.String()})
			if errors.Is(err, sender.ErrInvalid) || errors.Is(err, sender.ErrRecipientLimit) {
				s.log().Warn("forms: a code was not sent", "scope", c.scope, "err", err)
				return nil
			}
			return err
		})
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Respond sets the message a run's respondent sees on the result page and
// the status link (form@1 respond).
func (s *Service) Respond(ctx context.Context, tenant, run uuid.UUID, message string) (map[string]any, error) {
	message = strings.TrimSpace(message)
	if message == "" || len([]rune(message)) > 1000 {
		return nil, fmt.Errorf("%w: a message is 1 to 1000 characters", ErrRefused)
	}
	var ref string
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `UPDATE form_submissions SET message = $2, updated_at = now()
			WHERE id = (SELECT id FROM form_submissions WHERE run_id = $1 AND endpoint_id IS NOT NULL ORDER BY created_at DESC LIMIT 1) RETURNING reference`, run, message).Scan(&ref)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: this run was not started by a form", ErrNoRequest)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"reference": ref, "message": message}, nil
}

// FileURL is a short-lived download link for one of the organisation's
// form files (form@1 file_url): the content never goes into the run.
func (s *Service) FileURL(ctx context.Context, tenant uuid.UUID, file string, ttl time.Duration) (map[string]any, error) {
	id, err := uuid.Parse(file)
	if err != nil {
		return nil, fmt.Errorf("%w: no such file", ErrNoRequest)
	}
	var path, name, ctype string
	var size int64
	if err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT storage_key, name, type, size FROM form_files WHERE id = $1`, id).Scan(&path, &name, &ctype, &size)
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: no such file", ErrNoRequest)
		}
		return nil, err
	}
	if s.Files == nil {
		return nil, errors.New("forms: the organisation's storage is not set up")
	}
	if ttl <= 0 || ttl > time.Hour {
		ttl = 15 * time.Minute
	}
	url, exp, err := s.Files.SignURL(ctx, tenant, path, ttl)
	if err != nil {
		return nil, err
	}
	return map[string]any{"url": url, "expires_at": exp.UTC().Format(time.RFC3339), "name": name, "type": ctype, "size": size}, nil
}

// MaskPhone leaves a phone's last four digits.
func MaskPhone(p string) string {
	if len(p) <= 4 {
		return "•••"
	}
	return "•••" + p[len(p)-4:]
}

// MaskEmail leaves an email's first letter and domain.
func MaskEmail(e string) string {
	at := strings.IndexByte(e, '@')
	if at <= 0 {
		return "•••"
	}
	return e[:1] + "•••" + e[at:]
}
