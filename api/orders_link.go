package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/chatlinks"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/orderslink"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/sales"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Your orders, outside the app (docs/spec/invoices-and-money-log.md §6.9):
// a customer who only uses WhatsApp, Telegram or SMS opens their own sales
// with a business on a page of the form host, /s/<token> (engine/publicweb
// orderslink.go), from a line or a button under the business's receipts
// and invoices, or from the answer to "my orders". One link per customer
// (their phone's subject) per business, made here the first time it is
// needed; the business never sees it, and turns it off and on again from
// the customer's chat (a new token). The page's codes go to the chat (or
// the phone) the link last reached the customer on; this side sends them,
// works out what the page shows (engine/sales, as the business's own
// sales list), draws the PDFs it asks for and writes the page's openings
// to the business's audit log (OrdersLinksTick).

// ordersLinkWho is whom a link is for and where its codes go.
type ordersLinkWho struct {
	// subject is the customer's phone's personal-data subject (an
	// order's or an invoice's customer id).
	subject string
	// channel and addr: whatsapp (+E.164), telegram (tg:<id>) or sms
	// (+E.164).
	channel, addr string
	// name is the customer's name, when known ("" keeps the one kept).
	name string
}

// ordersLinkKeys are the public host's keys (TASKIEM_PUBLIC_KEY), nil
// without them: then no link is made.
func (s *Server) ordersLinkKeys() *forms.Keys {
	if s.ReachKeys != nil {
		return s.ReachKeys
	}
	if s.Forms != nil {
		k := s.Forms.Keys
		return &k
	}
	return nil
}

// ordersLinkBase is the form host's address, "" when there is none.
func (s *Server) ordersLinkBase() string {
	if b := s.receiptBase(); b != "" {
		return strings.TrimRight(b, "/")
	}
	if s.ReachHost != "" {
		return "https://" + s.ReachHost
	}
	return ""
}

// ordersLinkTx is the customer's link (made the first time), in tx (the
// business's scope): "" when the business turned it off, the customer was
// erased, or this server serves no pages. Where it reached them is kept
// for its codes: the latest chat, and SMS only while no chat reached them.
func (s *Server) ordersLinkTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, who ordersLinkWho, by string) (string, error) {
	keys, base := s.ordersLinkKeys(), s.ordersLinkBase()
	if keys == nil || base == "" || s.Vault == nil || who.subject == "" || strings.HasPrefix(who.subject, "key:") || who.addr == "" {
		return "", nil
	}
	switch who.channel {
	case orderslink.WhatsApp, orderslink.Telegram, orderslink.SMS:
	default:
		return "", nil
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('orders-link:' || $1::text || $2))`, tenant, who.subject); err != nil {
		return "", err
	}
	var id uuid.UUID
	var tokenRaw, nameRaw []byte
	var off *time.Time
	var channel *string
	err := tx.QueryRow(ctx, `SELECT id, token, name, off_at, channel FROM orders_links WHERE tenant_id = $1 AND subject = $2`, tenant, who.subject).
		Scan(&id, &tokenRaw, &nameRaw, &off, &channel)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		token, err := orderslink.NewToken()
		if err != nil {
			return "", err
		}
		id = uuid.Must(uuid.NewV7())
		sealed, err := s.ordersLinkSeal(ctx, tx, tenant, who.subject, map[string]any{"orders_link": token, "other": who.name, addressCategory(who.channel): who.addr})
		if errors.Is(err, pii.ErrErased) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		face, err := keys.Seal(orderslink.FaceAAD(id), ordersLinkFace(who.channel, who.addr, who.name))
		if err != nil {
			return "", err
		}
		var name any
		if who.name != "" {
			name = sealed["other"]
		}
		if _, err := tx.Exec(ctx, `INSERT INTO orders_links (id, tenant_id, subject, channel, address, name, token, token_hash, face, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, id, tenant, who.subject, who.channel, sealed[addressCategory(who.channel)], name,
			sealed["orders_link"], orderslink.TokenHash(token), face, by); err != nil {
			return "", err
		}
		if err := ordersLinkAudit(ctx, tx, tenant, "orders_link.made", id, map[string]any{"channel": who.channel}); err != nil {
			return "", err
		}
		return base + "/s/" + token, nil
	case err != nil:
		return "", err
	}
	// The latest chat it reached them on; an SMS never takes a chat's
	// place. Kept even while the link is off, for when it is on again.
	if channel == nil || who.channel != orderslink.SMS || *channel == orderslink.SMS {
		if err := s.ordersLinkReached(ctx, tx, tenant, id, who, nameRaw); err != nil && !errors.Is(err, pii.ErrErased) {
			return "", err
		}
	}
	if off != nil {
		return "", nil
	}
	token, err := s.ordersLinkOpen(ctx, tx, tenant, tokenRaw)
	if errors.Is(err, pii.ErrErased) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return base + "/s/" + token, nil
}

// ordersLinkReached keeps where a link reached its customer, and their
// name when given (with the page's face).
func (s *Server) ordersLinkReached(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, who ordersLinkWho, nameRaw []byte) error {
	keys := s.ordersLinkKeys()
	values := map[string]any{addressCategory(who.channel): who.addr}
	if who.name != "" {
		values["other"] = who.name
	}
	sealed, err := s.ordersLinkSeal(ctx, tx, tenant, who.subject, values)
	if err != nil {
		return err
	}
	name := who.name
	if name == "" && len(nameRaw) > 0 {
		if name, err = s.ordersLinkOpen(ctx, tx, tenant, nameRaw); err != nil && !errors.Is(err, pii.ErrErased) {
			return err
		}
	}
	face, err := keys.Seal(orderslink.FaceAAD(id), ordersLinkFace(who.channel, who.addr, name))
	if err != nil {
		return err
	}
	var nameEnv any
	if who.name != "" {
		nameEnv = sealed["other"]
	}
	_, err = tx.Exec(ctx, `UPDATE orders_links SET channel = $3, address = $4, name = COALESCE($5, name), face = $6, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
		tenant, id, who.channel, sealed[addressCategory(who.channel)], nameEnv, face)
	return err
}

// addressCategory is the personal-data category of a link's address.
func addressCategory(channel string) string {
	if channel == orderslink.Telegram {
		return "chat"
	}
	return "phone"
}

// ordersLinkSeal seals each value under the customer's subject (by its
// category); ErrErased when the customer was erased.
func (s *Server) ordersLinkSeal(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, subject string, values map[string]any) (map[string]json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for category, v := range values {
		if v == "" {
			continue
		}
		cat := category
		if cat == "chat" {
			cat = "other"
		}
		env, err := s.Vault.SealUnderTx(ctx, tx, tenant, subject, cat, v)
		if err != nil {
			return nil, err
		}
		raw, _ := json.Marshal(env)
		out[category] = raw
	}
	return out, nil
}

func (s *Server) ordersLinkOpen(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, raw []byte) (string, error) {
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil {
		return "", err
	}
	v, err := s.Vault.OpenTx(ctx, tx, tenant, env)
	if err != nil {
		return "", err
	}
	str, _ := v.(string)
	return str, nil
}

func ordersLinkFace(channel, addr, name string) orderslink.Face {
	return orderslink.Face{Customer: orderslink.ShortName(name), Channel: channel, Hint: orderslink.Hint(channel, addr)}
}

func ordersLinkAudit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, action string, link uuid.UUID, detail map[string]any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	raw, _ := json.Marshal(detail)
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'orders-link', $2, $3, $4)`, tenant, action, link.String(), raw)
	return err
}

// ordersLinkLine is the link on a line of its own under a message on
// WhatsApp or by SMS ("" for none).
func ordersLinkLine(l lang.Tag, business, link string) string {
	if link == "" {
		return ""
	}
	return "\n" + tr(l, "orders_link.line", "business", business, "link", link)
}

// ordersLinkButton is the link as Telegram's button (nil for none).
func ordersLinkButton(l lang.Tag, business, link string) *whatsapp.LinkButton {
	if link == "" {
		return nil
	}
	return &whatsapp.LinkButton{Title: tr(l, "orders_link.button", "business", business), URL: link}
}

// reachSubjectTx is a reach contact's phone's subject, in tx.
func reachSubjectTx(ctx context.Context, tx pgx.Tx, tenant, contact uuid.UUID) (string, error) {
	var subject *string
	err := tx.QueryRow(ctx, `SELECT phone->>'subject' FROM reach_contacts WHERE tenant_id = $1 AND id = $2`, tenant, contact).Scan(&subject)
	if errors.Is(err, pgx.ErrNoRows) || subject == nil {
		return "", nil
	}
	return *subject, err
}

// --- "my orders" ---

// ordersLinkOwn answers "my orders" (or "receipts", in any language)
// written to a business's own WhatsApp number with the customer's link;
// the words stay in their thread as anything they write does. Nothing for
// a business that turned the customer's link off.
func (s *Server) ordersLinkOwn(ctx context.Context, wa *whatsapp.Platform, number string, in whatsapp.Inbound) error {
	if !wa.Own() || in.Image != nil || in.Media != nil || in.Document != nil || !lang.MatchMyOrders(in.Text) {
		return nil
	}
	if known, err := s.riderOrSupplier(ctx, wa.Tenant, number); err != nil || known {
		return err
	}
	var link, business string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{wa.Tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, wa.Tenant).Scan(&business); err != nil {
			return err
		}
		subject, err := s.phoneSubject(ctx, tx, wa.Tenant, number)
		if err != nil {
			return err
		}
		link, err = s.ordersLinkTx(ctx, tx, wa.Tenant, ordersLinkWho{subject: subject, channel: orderslink.WhatsApp, addr: "+" + strings.TrimPrefix(number, "+"),
			name: in.ProfileName}, "system:orders-link")
		return err
	})
	if err != nil || link == "" {
		return err
	}
	if !s.limiter("orders-link:"+wa.Tenant.String()+":"+number, 10*time.Minute, 5).Allow() {
		return nil
	}
	l := s.chooseLang(ctx, wa.Tenant, number, "").Tag
	return s.waSay(ctx, wa, number, "", tr(l, "orders_link.reply", "business", business)+"\n"+ordersLinkLine(l, business, link))
}

// ordersLinkReach answers "my orders" written to the shared WhatsApp
// number or the Telegram bot by someone businesses reach there: each
// business's link (at most three, the latest first), Telegram's as a
// button. false when no business reaching them has a link on: the words
// are then answered as before.
func (s *Server) ordersLinkReach(ctx context.Context, ch chatChannel, channel, addr, text string) (bool, error) {
	if !s.Reach.Ready() || !lang.MatchMyOrders(text) {
		return false, nil
	}
	list, err := s.Reach.BusinessList(ctx, channel, addr)
	if err != nil || len(list) == 0 {
		return false, err
	}
	answered := false
	limited := false
	for i, b := range list {
		if i >= 3 {
			break
		}
		var link string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{b.Tenant}, func(tx pgx.Tx) error {
			contact, ok, err := s.Reach.ContactOfTx(ctx, tx, b.Tenant, channel, addr)
			if err != nil || !ok {
				return err
			}
			subject, err := reachSubjectTx(ctx, tx, b.Tenant, contact)
			if err != nil || subject == "" {
				return err
			}
			link, err = s.ordersLinkTx(ctx, tx, b.Tenant, ordersLinkWho{subject: subject, channel: channel, addr: addr}, "system:orders-link")
			return err
		})
		if err != nil {
			return answered, err
		}
		if link == "" {
			continue
		}
		// Five answers in ten minutes; past them, the words go unanswered.
		if !answered && !limited && !s.limiter("orders-link:"+channel+":"+addr, 10*time.Minute, 5).Allow() {
			limited = true
		}
		if limited {
			answered = true
			continue
		}
		l := s.chooseLang(ctx, b.Tenant, addr, "").Tag
		m := whatsapp.Message{Tenant: b.Tenant, Text: ch.Prefix(b.Name) + tr(l, "orders_link.reply", "business", b.Name)}
		if channel == reach.Telegram {
			m.Link = ordersLinkButton(l, b.Name, link)
		} else {
			m.Text += "\n" + ordersLinkLine(l, b.Name, link)
		}
		if _, err := ch.Send(ctx, addr, m); err != nil {
			return answered, err
		}
		answered = true
	}
	return answered, nil
}

// --- the business's switch ---

func (s *Server) ordersLinkRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/customer-chats/{id}/orders-link", s.getCustomerChatOrdersLink)
	r.With(manage).Put("/customer-chats/{id}/orders-link", s.putCustomerChatOrdersLink)
	r.With(read).Get("/customer-sales/{who}/orders-link", s.getCustomerDocOrdersLink)
	r.With(manage).Put("/customer-sales/{who}/orders-link", s.putCustomerDocOrdersLink)
}

// ordersLinkOut is a customer's link as the business sees it: never the
// link itself. available is false for a customer with no phone (one only
// in the app) or on a server that serves no pages.
type ordersLinkOut struct {
	Available bool `json:"available"`
	On        bool `json:"on"`
	// Made: the link was given to the customer at least once.
	Made bool `json:"made"`
}

func (s *Server) getCustomerChatOrdersLink(w http.ResponseWriter, r *http.Request) {
	s.ordersLinkSwitch(w, r, s.customerChatSubject, nil, s.customerChatFail)
}

func (s *Server) putCustomerChatOrdersLink(w http.ResponseWriter, r *http.Request) {
	var in struct {
		On *bool `json:"on"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.customerChatFail(w, r, err)
		return
	}
	if in.On == nil {
		s.customerChatFail(w, r, fmt.Errorf("%w: on is required", errBadRequest))
		return
	}
	s.ordersLinkSwitch(w, r, s.customerChatSubject, in.On, s.customerChatFail)
}

func (s *Server) getCustomerDocOrdersLink(w http.ResponseWriter, r *http.Request) {
	s.ordersLinkSwitch(w, r, s.customerDocSubject, nil, s.fail)
}

func (s *Server) putCustomerDocOrdersLink(w http.ResponseWriter, r *http.Request) {
	var in struct {
		On *bool `json:"on"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.On == nil {
		s.fail(w, r, fmt.Errorf("%w: on is required", errBadRequest))
		return
	}
	s.ordersLinkSwitch(w, r, s.customerDocSubject, in.On, s.fail)
}

// customerChatSubject is a customer thread's WhatsApp subject ("" for a
// customer only in the app).
func (s *Server) customerChatSubject(r *http.Request, tx pgx.Tx) (string, error) {
	t, err := s.customerThreadIn(r.Context(), tx, principalFrom(r.Context()).TenantID, chi.URLParam(r, "id"))
	if err != nil {
		return "", err
	}
	if t.wa == nil {
		return "", nil
	}
	return t.wa.subject, nil
}

// customerDocSubject is the subject of a customer with no thread, found
// by one of their documents (order:<reference> or invoice:<id or number>).
func (s *Server) customerDocSubject(r *http.Request, tx pgx.Tx) (string, error) {
	ctx := r.Context()
	p := principalFrom(ctx)
	who, err := url.PathUnescape(chi.URLParam(r, "who"))
	if err != nil {
		return "", fmt.Errorf("%w: who is order:<reference> or invoice:<id or number>", errBadRequest)
	}
	kind, ref, ok := strings.Cut(who, ":")
	if !ok || ref == "" {
		return "", fmt.Errorf("%w: who is order:<reference> or invoice:<id or number>", errBadRequest)
	}
	switch kind {
	case "order":
		if s.Orders == nil {
			return "", pgx.ErrNoRows
		}
		o, err := s.Orders.GetOrder(ctx, tx, p.TenantID, ref)
		if err != nil {
			return "", pgx.ErrNoRows
		}
		return o.CustomerID(), nil
	case "invoice":
		if s.Invoices == nil {
			return "", pgx.ErrNoRows
		}
		x, err := s.Invoices.Get(ctx, tx, p.TenantID, ref)
		if err != nil {
			return "", pgx.ErrNoRows
		}
		if c := x.CustomerID(); !strings.HasPrefix(c, "key:") {
			return c, nil
		}
		return "", nil
	}
	return "", fmt.Errorf("%w: who is order:<reference> or invoice:<id or number>", errBadRequest)
}

// ordersLinkSwitch is GET (on nil) and PUT {on} …/orders-link: the
// customer's link, turned off or on again. Off: the page and its codes
// stop and no message carries it; on again: a new link, the old one never
// works again. A link turned off before one was made is kept off.
func (s *Server) ordersLinkSwitch(w http.ResponseWriter, r *http.Request, subjectOf func(*http.Request, pgx.Tx) (string, error), on *bool,
	fail func(http.ResponseWriter, *http.Request, error)) {
	ctx := r.Context()
	p := principalFrom(ctx)
	out := ordersLinkOut{}
	err := s.tx(r, func(tx pgx.Tx) error {
		subject, err := subjectOf(r, tx)
		if err != nil {
			return err
		}
		if subject == "" || strings.HasPrefix(subject, "key:") || s.ordersLinkKeys() == nil || s.ordersLinkBase() == "" {
			if on != nil {
				return fmt.Errorf("%w: this customer has no orders link: they have no phone number, or this server serves no pages", errConflict)
			}
			return nil
		}
		out.Available = true
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('orders-link:' || $1::text || $2))`, p.TenantID, subject); err != nil {
			return err
		}
		var id uuid.UUID
		var off *time.Time
		var made bool
		err = tx.QueryRow(ctx, `SELECT id, off_at, address IS NOT NULL FROM orders_links WHERE tenant_id = $1 AND subject = $2`, p.TenantID, subject).Scan(&id, &off, &made)
		found := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		out.On, out.Made = !found || off == nil, found && made
		if on == nil || *on == out.On {
			return nil
		}
		if !*on {
			if !found {
				// Off before one was made: a row with a token no one has.
				token, err := orderslink.NewToken()
				if err != nil {
					return err
				}
				sealed, err := s.ordersLinkSeal(ctx, tx, p.TenantID, subject, map[string]any{"orders_link": token})
				if errors.Is(err, pii.ErrErased) {
					return fmt.Errorf("%w: this customer was erased", errConflict)
				}
				if err != nil {
					return err
				}
				id = uuid.Must(uuid.NewV7())
				if _, err := tx.Exec(ctx, `INSERT INTO orders_links (id, tenant_id, subject, token, token_hash, off_at, off_by, created_by) VALUES ($1, $2, $3, $4, $5, now(), $6, $6)`,
					id, p.TenantID, subject, sealed["orders_link"], orderslink.TokenHash(token), p.Actor()); err != nil {
					return err
				}
			} else if _, err := tx.Exec(ctx, `UPDATE orders_links SET off_at = now(), off_by = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, p.TenantID, id, p.Actor()); err != nil {
				return err
			}
			out.On = false
			return auditTx(r, tx, "orders_link.off", id.String(), nil)
		}
		// On again: a new token, the tries and the browsers start again.
		token, err := orderslink.NewToken()
		if err != nil {
			return err
		}
		sealed, err := s.ordersLinkSeal(ctx, tx, p.TenantID, subject, map[string]any{"orders_link": token})
		if errors.Is(err, pii.ErrErased) {
			return fmt.Errorf("%w: this customer was erased", errConflict)
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE orders_links SET token = $3, token_hash = $4, off_at = NULL, off_by = NULL, failed_tries = 0, locked_until = NULL,
			view = NULL, view_at = NULL, view_asked_at = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			p.TenantID, id, sealed["orders_link"], orderslink.TokenHash(token)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE orders_link_codes SET dropped_at = now() WHERE tenant_id = $1 AND link_id = $2 AND used_at IS NULL AND dropped_at IS NULL`, p.TenantID, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM orders_link_pdfs WHERE tenant_id = $1 AND link_id = $2`, p.TenantID, id); err != nil {
			return err
		}
		out.On = true
		return auditTx(r, tx, "orders_link.on", id.String(), nil)
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// --- the worker ---

var ordersLinkSwept atomic.Int64

// OrdersLinksTick does what the pages asked for: it sends their codes,
// works out their sales, draws their PDFs and writes their openings to the
// businesses' audit logs; PDFs over an hour old go, once a minute.
func (s *Server) OrdersLinksTick(ctx context.Context) error {
	if s.ordersLinkKeys() == nil || s.Store == nil || s.Store.Pool == nil {
		return nil
	}
	errs := []error{s.ordersLinkCodes(ctx), s.ordersLinkViews(ctx), s.ordersLinkPDFs(ctx), s.ordersLinkEvents(ctx)}
	if now := time.Now().Unix(); now-ordersLinkSwept.Load() >= 60 {
		ordersLinkSwept.Store(now)
		_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_orders_link_pdfs_sweep()`)
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// ordersLinkCodes sends the codes asked for, once each: to the link's
// WhatsApp number as Taskiem's code template (by SMS when WhatsApp
// refuses), its Telegram chat, or its phone by SMS.
func (s *Server) ordersLinkCodes(ctx context.Context) error {
	keys := s.ordersLinkKeys()
	rows, err := s.Store.Pool.Query(ctx, `SELECT id, tenant_id, link_id, payload FROM taskiem_orders_link_codes_claim(20)`)
	if err != nil {
		return err
	}
	type claimed struct {
		id, tenant, link uuid.UUID
		payload          []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (claimed, error) {
		var c claimed
		return c, r.Scan(&c.id, &c.tenant, &c.link, &c.payload)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range list {
		var code orderslink.Code
		openErr := keys.Open(orderslink.CodeAAD(c.link), c.payload, &code)
		var channel, addr, business string
		if openErr == nil {
			err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
				var ch *string
				var raw []byte
				var off *time.Time
				if err := tx.QueryRow(ctx, `SELECT l.channel, l.address, l.off_at, t.name FROM orders_links l JOIN tenants t ON t.id = l.tenant_id
					WHERE l.tenant_id = $1 AND l.id = $2`, c.tenant, c.link).Scan(&ch, &raw, &off, &business); err != nil {
					return err
				}
				if off != nil || ch == nil || len(raw) == 0 {
					return nil
				}
				a, err := s.ordersLinkOpen(ctx, tx, c.tenant, raw)
				if errors.Is(err, pii.ErrErased) {
					return nil
				}
				channel, addr = *ch, a
				return err
			})
			if err != nil {
				errs = append(errs, err)
				continue
			}
		}
		via := "none"
		if addr != "" {
			v, err := s.sendOrdersLinkCode(ctx, c.tenant, channel, addr, business, code.Code)
			if err != nil {
				s.warn("orders link: a code was not sent", "tenant", c.tenant, "channel", channel, "err", err)
				via = "failed"
			} else {
				via = v
			}
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE orders_link_codes SET sent_at = now(), sent_via = $3, claimed_until = NULL WHERE tenant_id = $1 AND id = $2`, c.tenant, c.id, via); err != nil {
				return err
			}
			return ordersLinkAudit(ctx, tx, c.tenant, "orders_link.code_sent", c.link, map[string]any{"channel": channel, "via": via})
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// sendOrdersLinkCode sends a page's code where its link reached the
// customer, and says how it went.
func (s *Server) sendOrdersLinkCode(ctx context.Context, tenant uuid.UUID, channel, addr, business, code string) (string, error) {
	switch channel {
	case orderslink.Telegram:
		ch, err := s.chatChannelFor(ctx, "telegram", tenant)
		if err != nil {
			return "", err
		}
		l := s.chooseLang(ctx, tenant, addr, "").Tag
		_, err = ch.Send(ctx, addr, whatsapp.Message{Tenant: tenant, Text: tr(l, "orders_link.code", "code", code, "business", business)})
		return orderslink.Telegram, err
	case orderslink.WhatsApp:
		return s.sendPhoneCode(ctx, addr, "", code)
	case orderslink.SMS:
		return s.sendPhoneCode(ctx, addr, "sms", code)
	}
	return "", fmt.Errorf("orders link: no channel %q", channel)
}

// ordersLinkViews works out again the sales of the links whose pages
// asked, sealed for the public host.
func (s *Server) ordersLinkViews(ctx context.Context) error {
	keys := s.ordersLinkKeys()
	rows, err := s.Store.Pool.Query(ctx, `SELECT id, tenant_id FROM taskiem_orders_link_views_claim(10)`)
	if err != nil {
		return err
	}
	type claimed struct{ id, tenant uuid.UUID }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (claimed, error) {
		var c claimed
		return c, r.Scan(&c.id, &c.tenant)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range list {
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			var start time.Time
			if err := tx.QueryRow(ctx, `SELECT now()`).Scan(&start); err != nil {
				return err
			}
			var subject string
			var nameRaw []byte
			if err := tx.QueryRow(ctx, `SELECT subject, name FROM orders_links WHERE tenant_id = $1 AND id = $2`, c.tenant, c.id).Scan(&subject, &nameRaw); err != nil {
				return err
			}
			name := ""
			if len(nameRaw) > 0 {
				name, _ = s.ordersLinkOpen(ctx, tx, c.tenant, nameRaw)
			}
			v, err := s.ordersLinkView(ctx, tx, c.tenant, subject, name)
			if err != nil {
				return err
			}
			v.At = start
			sealed, err := keys.Seal(orderslink.ViewAAD(c.id), v)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE orders_links SET view = $3, view_at = $4, view_claimed_until = NULL WHERE tenant_id = $1 AND id = $2`, c.tenant, c.id, sealed, start)
			return err
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("orders link %s: %w", c.id, err))
		}
	}
	return errors.Join(errs...)
}

// ordersLinkParty is whose sales a link shows: the customer's, found by
// their phone's subject (their orders and the invoices sent to them).
func ordersLinkParty(subject string) sales.Party {
	return sales.Party{Subjects: []string{subject}, SentOnly: true}
}

// ordersLinkView is what a link's page shows: the customer's sales with
// the business, newest first (at most orderslink.MostSales), each with
// what happened and where what is left is paid.
func (s *Server) ordersLinkView(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, subject, name string) (orderslink.View, error) {
	v := orderslink.View{Customer: orderslink.ShortName(name), Sales: []orderslink.Sale{}}
	book, err := sales.Seller(ctx, tx, tenant, ordersLinkParty(subject))
	if err != nil {
		return v, err
	}
	t := book.Totals
	v.Totals = orderslink.Totals{Sales: t.Sales, SoldKobo: t.SoldKobo, PaidKobo: t.PaidKobo, Receipts: t.Receipts, OwedKobo: t.OwedKobo, OwedSales: t.OwedSales,
		CreditKobo: t.CreditKobo, CreditNotes: t.CreditNotes}
	var number string
	err = tx.QueryRow(ctx, `SELECT display_number FROM whatsapp_numbers WHERE tenant_id = $1 AND status = 'active' AND display_number <> '' ORDER BY created_at LIMIT 1`, tenant).Scan(&number)
	switch {
	case err == nil:
		v.WhatsApp = chatlinks.WaMe(number)
	case !errors.Is(err, pgx.ErrNoRows):
		return v, err
	}
	for i, sale := range book.Sales {
		if i >= orderslink.MostSales {
			v.More = true
			break
		}
		d, err := sales.Build(ctx, tx, tenant, sale, sales.Where{}, sales.Paths{})
		if err != nil {
			return v, err
		}
		out, err := s.ordersLinkSale(ctx, tx, tenant, d)
		if err != nil {
			return v, err
		}
		v.Sales = append(v.Sales, out)
	}
	return v, nil
}

// ordersLinkSale is one sale as the page shows it.
func (s *Server) ordersLinkSale(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d sales.Detail) (orderslink.Sale, error) {
	sale := d.Sale
	out := orderslink.Sale{ID: sale.ID.String(), Kind: sale.Kind, What: sale.What, At: sale.At, AmountKobo: sale.AmountKobo, PaidKobo: sale.PaidKobo,
		LeftKobo: sale.LeftKobo, State: sale.State, Search: sale.SearchText(), Ordered: d.Ordered, Invoiced: d.Invoiced, PaidBar: d.PaidBar,
		Steps: []orderslink.Step{}}
	switch {
	case sale.Invoice != nil && !sale.Invoice.Draft:
		out.Reference, out.Title = sale.Invoice.Number, "Invoice "+sale.Invoice.Number
		out.DueOn = sale.Invoice.DueOn
	case sale.Order != nil:
		out.Reference, out.Title = sale.Order.Reference, "Order "+sale.Order.Reference
	}
	for _, st := range d.Steps {
		if st.State == "not_sent" {
			continue // an order's invoice not sent yet is not the customer's
		}
		x := orderslink.Step{Kind: st.Kind, At: st.At, Title: st.Title, Words: st.Words}
		for _, l := range st.Lines {
			x.Rows = append(x.Rows, orderslink.Row{Label: l.Text, AmountKobo: l.AmountKobo})
		}
		for _, r := range st.Rows {
			if r.Label == "Total" && len(st.Lines) == 1 {
				continue
			}
			x.Rows = append(x.Rows, orderslink.Row{Label: r.Label, AmountKobo: r.AmountKobo})
		}
		if doc := st.Doc; doc != nil {
			what := doc.Type + "/" + doc.ID
			if doc.Type == "order" {
				what = "order"
			}
			x.Doc = &orderslink.Doc{Type: doc.Type, Number: doc.Number, What: what, Voided: doc.Voided}
		}
		out.Steps = append(out.Steps, x)
	}
	if sale.State == sales.Cancelled || sale.LeftKobo <= 0 {
		return out, nil
	}
	switch {
	case sale.Invoice != nil && !sale.Invoice.Draft && s.Invoices != nil:
		x, err := s.Invoices.Get(ctx, tx, tenant, sale.Invoice.ID.String())
		if err != nil {
			return out, err
		}
		if x.Payable() {
			if out.Pay, err = s.Invoices.PageLink(ctx, tx, tenant, x); err != nil {
				return out, err
			}
		}
	case sale.Invoice == nil && sale.Order != nil && sale.Order.Link == nil && s.Orders != nil:
		o, err := s.Orders.GetOrder(ctx, tx, tenant, sale.Order.Reference)
		if err != nil {
			return out, err
		}
		if out.Pay, err = s.Orders.ChatStatusLink(ctx, tx, tenant, o); err != nil {
			return out, err
		}
	}
	return out, nil
}

// ordersLinkPDFs draws the PDFs pages asked for: a sale's (all of its
// documents), its order, or one of its invoices, receipts and credit
// notes, only of a sale of the link's customer.
func (s *Server) ordersLinkPDFs(ctx context.Context) error {
	keys := s.ordersLinkKeys()
	rows, err := s.Store.Pool.Query(ctx, `SELECT link_id, tenant_id, what FROM taskiem_orders_link_pdfs_claim(10)`)
	if err != nil {
		return err
	}
	type claimed struct {
		link, tenant uuid.UUID
		what         string
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (claimed, error) {
		var c claimed
		return c, r.Scan(&c.link, &c.tenant, &c.what)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, c := range list {
		var out []byte
		var name string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			var err error
			out, name, err = s.ordersLinkPDF(ctx, tx, c.tenant, c.link, c.what)
			return err
		})
		failed := false
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				s.warn("orders link: a PDF", "tenant", c.tenant, "what", c.what, "err", err)
			}
			failed = true
		}
		var sealed []byte
		if !failed {
			if sealed, err = keys.SealBytes(orderslink.PDFAAD(c.link, c.what), out); err != nil {
				failed = true
			}
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			if failed {
				_, err := tx.Exec(ctx, `UPDATE orders_link_pdfs SET failed = true, claimed_until = NULL WHERE tenant_id = $1 AND link_id = $2 AND what = $3`, c.tenant, c.link, c.what)
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE orders_link_pdfs SET made_at = now(), pdf = $4, name = $5, claimed_until = NULL WHERE tenant_id = $1 AND link_id = $2 AND what = $3`,
				c.tenant, c.link, c.what, sealed, name)
			return err
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// ordersLinkPDF draws one PDF of a link's, in tx: pgx.ErrNoRows when what
// is not one of the customer's documents.
func (s *Server) ordersLinkPDF(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID, what string) ([]byte, string, error) {
	saleID, doc, ok := strings.Cut(what, "/")
	if !ok || !orderslink.WhatRe.MatchString(doc) {
		return nil, "", pgx.ErrNoRows
	}
	var subject string
	var off *time.Time
	if err := tx.QueryRow(ctx, `SELECT subject, off_at FROM orders_links WHERE tenant_id = $1 AND id = $2`, tenant, link).Scan(&subject, &off); err != nil {
		return nil, "", err
	}
	if off != nil {
		return nil, "", pgx.ErrNoRows
	}
	book, err := sales.Seller(ctx, tx, tenant, ordersLinkParty(subject))
	if err != nil {
		return nil, "", err
	}
	sale, ok := book.Get(saleID)
	if !ok {
		return nil, "", pgx.ErrNoRows
	}
	kind, idText, _ := strings.Cut(doc, "/")
	id, _ := uuid.Parse(idText)
	switch kind {
	case "receipt":
		for _, r := range sale.Receipt {
			if r.ID == id {
				return s.receiptPDFTx(ctx, tx, tenant, id.String())
			}
		}
		return nil, "", pgx.ErrNoRows
	case "credit":
		for _, c := range sale.Credits {
			if c.ID == id {
				return s.creditPDFTx(ctx, tx, tenant, id.String())
			}
		}
		return nil, "", pgx.ErrNoRows
	case "invoice":
		if sale.Invoice != nil && sale.Invoice.Draft && sale.Invoice.ID == id {
			return nil, "", pgx.ErrNoRows
		}
	}
	d, err := sales.Build(ctx, tx, tenant, sale, sales.Where{}, sales.Paths{})
	if err != nil {
		return nil, "", err
	}
	if sale.Invoice != nil && sale.Invoice.Draft {
		// An order's invoice not sent yet is not the customer's.
		d.Sale.Invoice, sale.Invoice = nil, nil
	}
	rel := &saleRel{side: "seller", tenant: tenant}
	var invoice *uuid.UUID
	if kind == "invoice" {
		invoice = &id
	}
	return s.salePaper(ctx, tx, rel, sale, d, kind, invoice)
}

// ordersLinkEvents writes the pages' openings (a code that passed) and
// locks (five wrong codes) to the businesses' audit logs.
func (s *Server) ordersLinkEvents(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT id, tenant_id, link_id, kind, at FROM taskiem_orders_link_events_claim(50)`)
	if err != nil {
		return err
	}
	type claimed struct {
		id, tenant, link uuid.UUID
		kind             string
		at               time.Time
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (claimed, error) {
		var c claimed
		return c, r.Scan(&c.id, &c.tenant, &c.link, &c.kind, &c.at)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range list {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{e.tenant}, func(tx pgx.Tx) error {
			if err := ordersLinkAudit(ctx, tx, e.tenant, "orders_link."+e.kind, e.link, map[string]any{"at": e.at.UTC().Format(time.RFC3339)}); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE orders_link_events SET done_at = now(), claimed_until = NULL WHERE tenant_id = $1 AND id = $2`, e.tenant, e.id)
			return err
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// ordersLinkSMSTx is the orders link of an invoice's customer reached by
// SMS (their phone), "" when none.
func (s *Server) ordersLinkSMSTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x invoicing.Invoice) (string, error) {
	phone, err := sender.NormalisePhone(strings.TrimSpace(x.Customer.Phone), s.smsCountries())
	if err != nil {
		return "", nil //nolint:nilerr // no phone: no link
	}
	return s.ordersLinkTx(ctx, tx, tenant, ordersLinkWho{subject: x.CustomerID(), channel: orderslink.SMS, addr: phone, name: x.Customer.Name}, "system:receipts")
}

// ordersLinkOfThread is the orders link of a customer's WhatsApp thread
// (its number), "" when none; a failure is logged, never in the way of
// the message.
func (s *Server) ordersLinkOfThread(ctx context.Context, tenant, thread uuid.UUID, name string) string {
	var link string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var subject string
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT subject_id, who->'number' FROM customer_conversations WHERE tenant_id = $1 AND id = $2 AND line = 'whatsapp'`, tenant, thread).
			Scan(&subject, &raw); err != nil {
			return err
		}
		if len(raw) == 0 || string(raw) == "null" {
			return nil
		}
		number, err := s.ordersLinkOpen(ctx, tx, tenant, raw)
		if errors.Is(err, pii.ErrErased) || number == "" {
			return nil
		}
		if err != nil {
			return err
		}
		link, err = s.ordersLinkTx(ctx, tx, tenant, ordersLinkWho{subject: subject, channel: orderslink.WhatsApp, addr: "+" + strings.TrimPrefix(number, "+"), name: name},
			"system:receipts")
		return err
	})
	if err != nil {
		s.warn("orders link: a WhatsApp thread's", "tenant", tenant, "err", err)
		return ""
	}
	return link
}

// withOrdersLinkSMS is a receipt's SMS with the customer's orders link:
// after its check link when the SMS still fits its three parts, else in
// its place (the orders page has the receipt and its PDF), else none.
// A link that cannot be made is logged, never in the receipt's way.
func (s *Server) withOrdersLinkSMS(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p *docPlaces, words, check string) string {
	orders, err := s.ordersLinkSafeTx(ctx, tx, tenant, func(tx pgx.Tx) (string, error) { return s.ordersLinkSMSTx(ctx, tx, tenant, *p.invoice) })
	if err != nil || orders == "" {
		return words + check
	}
	line := ordersLinkLine(p.l, p.business, orders)
	fits := func(text string) bool { return sender.Segments("["+p.business+"] "+text) <= sender.MaxSegments }
	switch {
	case fits(words + check + line):
		return words + check + line
	case fits(words + line):
		return words + line
	}
	return words + check
}

// ordersLinkSafeTx runs fn (making a link) in a savepoint of tx: a link
// that cannot be made is logged and is "", and tx goes on.
func (s *Server) ordersLinkSafeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, fn func(tx pgx.Tx) (string, error)) (string, error) {
	sp, err := tx.Begin(ctx)
	if err != nil {
		return "", err
	}
	link, err := fn(sp)
	if err != nil {
		_ = sp.Rollback(ctx)
		s.warn("orders link: not made", "tenant", tenant, "err", err)
		return "", nil
	}
	return link, sp.Commit(ctx)
}
