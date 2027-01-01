package api

import (
	"context"
	"crypto/sha256"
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

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Business links, L0 (decision 0061; docs/spec/business-links.md §5):
// finding another business on Taskiem, asking it to link, and answering.
// Every read and write of a link goes through engine/links and the
// definers of migration 00291; the other side's people are told in their
// own business's scope, from its own view of the link.

// PermLinkManage requests, accepts, declines, blocks and ends links.
const PermLinkManage = access.LinkManage

func (s *Server) linkRoutes(r chi.Router) {
	manage := s.need(PermLinkManage)
	r.Get("/links", s.listLinks)
	r.Get("/links/search", s.searchLinks)
	r.With(manage, s.tenantWide).Post("/links", s.requestLink)
	r.With(manage, s.tenantWide).Post("/links/{id}/{answer}", s.answerLink)
	r.Get("/links/{id}/about", s.linkAbout)
	r.With(manage, s.tenantWide).Delete("/links/sent/{id}", s.cancelBlindLink)
	r.Get("/links/code/{code}", s.linkByCode)
	r.Get("/links/{business}/logo", s.linkLogo)
	r.Get("/link-settings", s.getLinkSettings)
	r.With(manage, s.tenantWide).Put("/link-settings", s.putLinkSettings)
	r.Get("/link-settings/qr", s.linkQR)
}

func linkErr(err error) error {
	switch {
	case errors.Is(err, links.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "links: invalid: "))
	case errors.Is(err, links.ErrClosed):
		return fmt.Errorf("%w: %s", errConflict, links.NotTaken)
	case errors.Is(err, links.ErrState):
		return fmt.Errorf("%w: the link cannot be answered that way now", errConflict)
	case errors.Is(err, links.ErrStopped):
		return fmt.Errorf("%w: %s", errConflict, linksStopped)
	case errors.Is(err, links.ErrNotFound):
		return pgx.ErrNoRows
	case errors.Is(err, links.ErrTooMany):
		return fmt.Errorf("%w: that is enough link requests for today; try again tomorrow", errConflict)
	}
	return err
}

type linksOut struct {
	Links []links.Link         `json:"links"`
	Sent  []links.BlindRequest `json:"sent"`
}

func (s *Server) listLinks(w http.ResponseWriter, r *http.Request) {
	var out linksOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Links, out.Sent, err = links.ListTx(r.Context(), tx)
		out.Links = links.Connections(out.Links)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// linkSearchOut answers a search: the businesses found, or, for a phone
// number or a storefront address, the one row that sends a request to it
// on a tap, which looks the same whether or not a business is behind it.
type linkSearchOut struct {
	Results []links.Card `json:"results"`
	Blind   *blindOffer  `json:"blind,omitempty"`
}

type blindOffer struct {
	Kind  string `json:"kind"`
	Shown string `json:"shown"`
}

func (s *Server) searchLinks(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	out := linkSearchOut{Results: []links.Card{}}
	if links.LooksLikePhone(q) {
		if phone, err := whatsapp.Normalise(q, s.defaultCountry()); err == nil {
			out.Blind = &blindOffer{Kind: "phone", Shown: links.Mask("phone", phone)}
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out.Results, err = links.SearchTx(r.Context(), tx, q, 20)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	// A name that finds no one finds no one: the page says so. The one row
	// that sends a request blind is for a phone number (above); a request to
	// a storefront's address is asked in chat (`link <address>`), so a name
	// that merely looks like an address is never offered as one.
	writeJSON(w, http.StatusOK, out)
}

// linkRequest asks a business to link: one a search listed (business), or
// blind, whoever uses a phone number or a storefront address.
type linkRequest struct {
	Business *uuid.UUID `json:"business"`
	// Code is a link code the business prints (taskiem.ng/l/<code>).
	Code    string `json:"code"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	// Role is how we trade with them: supplier (they supply us),
	// customer (they buy from us) or both.
	Role string `json:"role"`
}

type linkRequestOut struct {
	// Link is the request, for a business a search listed.
	Link *links.Link `json:"link,omitempty"`
	// Sent, for a request sent blind: the same answer whether or not a
	// business is behind the address.
	Sent    bool   `json:"sent"`
	Message string `json:"message"`
}

func (s *Server) requestLink(w http.ResponseWriter, r *http.Request) {
	var req linkRequest
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	by := links.Actor{Type: p.ActorType(), ID: p.Actor()}
	var blind *links.Blind
	named := 0
	for _, ok := range []bool{req.Business != nil, req.Code != "", req.Phone != "", req.Address != ""} {
		if ok {
			named++
		}
	}
	switch {
	case named > 1:
		s.fail(w, r, fmt.Errorf("%w: name one of business, code, phone or address", errBadRequest))
		return
	case req.Code != "":
		// A business that printed its code: found by it, whether or not it
		// lets itself be found by search.
	case req.Phone != "":
		phone, err := whatsapp.Normalise(req.Phone, s.defaultCountry())
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: %q is not a phone number", errBadRequest, req.Phone))
			return
		}
		blind = &links.Blind{Phone: phone}
	case req.Address != "":
		blind = &links.Blind{Slug: links.Address(req.Address)}
	case req.Business == nil:
		s.fail(w, r, fmt.Errorf("%w: name a business, a link code, a phone number or a storefront address", errBadRequest))
		return
	}
	var told uuid.UUID
	var out linkRequestOut
	// The business's name, for the answer, where it was shown before asking.
	name := "the business"
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if blind != nil {
			told, err = links.RequestBlindTx(r.Context(), tx, p.TenantID, *blind, req.Role, by, s.linkKey(p.TenantID))
			return err
		}
		var target uuid.UUID
		if req.Code != "" {
			c, err := links.ByCodeTx(r.Context(), tx, req.Code)
			if err != nil {
				return err
			}
			target, name = c.Business, c.Name
			told, err = links.RequestByCodeTx(r.Context(), tx, req.Code, req.Role, by)
			if err != nil {
				return err
			}
		} else {
			target = *req.Business
			if told, err = links.RequestTx(r.Context(), tx, target, req.Role, by); err != nil {
				return err
			}
		}
		list, _, err := links.ListTx(r.Context(), tx)
		if err != nil {
			return err
		}
		list = links.Connections(list)
		if i := slices.IndexFunc(list, func(l links.Link) bool { return l.Business == target }); i >= 0 {
			out.Link = &list[i]
		}
		return nil
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	s.tellLinkAsked(r.Context(), told, p.TenantID)
	if blind != nil {
		shown := blind.Slug
		if blind.Phone != "" {
			shown = links.Mask("phone", blind.Phone)
		}
		out.Sent, out.Message = true, tr(lang.EN, "link.blind_sent", "shown", shown)
		s.diaryChange(r.Context(), p, linkWords("asked", shown))
		writeJSON(w, http.StatusAccepted, out)
		return
	}
	if out.Link == nil {
		// Taken, but nothing to show yet (the link's state is the
		// database's to decide): answered as a request just sent is, so
		// the answer never says what stood before. A request where a
		// blind one of ours stood is the case the definer makes; it
		// shows as sent.
		out.Sent, out.Message = true, tr(lang.EN, "link.sent", "name", name)
		s.diaryChange(r.Context(), p, linkWords("asked", name))
		writeJSON(w, http.StatusAccepted, out)
		return
	}
	switch out.Link.State {
	case links.Active:
		out.Message = tr(lang.EN, "link.already", "name", out.Link.Name)
	case links.AskedUs:
		out.Message = tr(lang.EN, "link.they_asked", "name", out.Link.Name)
	default:
		out.Sent, out.Message = true, tr(lang.EN, "link.sent", "name", out.Link.Name)
		s.diaryChange(r.Context(), p, linkWords("asked", out.Link.Name))
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) answerLink(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	answer := chi.URLParam(r, "answer")
	p := principalFrom(r.Context())
	var l links.Link
	var before links.Link
	var other uuid.UUID
	var name string
	shown, stopped := true, false
	if err := s.tx(r, func(tx pgx.Tx) error {
		// Its name before the answer, for the diary line (a declined or
		// cancelled one is no longer to be read after).
		if before, err = links.GetTx(r.Context(), tx, id); err == nil {
			name = before.Name
		}
		if other, err = links.AnswerTx(r.Context(), tx, id, answer, links.Actor{Type: p.ActorType(), ID: p.Actor()}); err != nil {
			return err
		}
		if answer == links.Decline || answer == links.Block {
			if stopped, err = links.UnwantedTx(r.Context(), tx, id); err != nil {
				return err
			}
		}
		if answer == links.End {
			// Both sides are told which orders and invoices were still open
			// between them: ending leaves those as they are.
			if err := s.tellLinkEndedOpen(r.Context(), tx, p, id, other, name); err != nil {
				return err
			}
		}
		if l, err = links.GetTx(r.Context(), tx, id); errors.Is(err, links.ErrNotFound) {
			// Declined, cancelled or unblocked: no longer shown.
			shown, err = false, nil
		}
		if err == nil && answer == links.Accept && s.Riders.Ready() {
			// A rider of ours whose business this is (docs/spec/chat-riders.md).
			_, err = s.Riders.ClaimLinkedTx(r.Context(), tx, p.TenantID)
		}
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	s.tellLinkAnswered(r.Context(), other, id, answer)
	if stopped {
		s.tellLinksStopped(r.Context(), other)
	}
	s.claimLinkedRiders(r.Context(), other, answer)
	if answer == links.Block && before.State == links.Active {
		// What was open between them is settled now; what is not (a payment
		// on its way) the worker settles.
		if err := s.settleBlocked(context.WithoutCancel(r.Context()), p.TenantID, id); err != nil {
			s.Logger.Warn("links: the orders of a business blocked (the worker tries again)", "tenant", p.TenantID, "link", id, "err", err)
		}
	}
	if answer == links.Accept {
		if before.Begun && !before.Connected {
			s.connectedSaid(r.Context(), id, p.TenantID, other)
		}
		s.shopsDue(r.Context(), id, p.TenantID, other)
	}
	if words := linkWords(answer, name); name != "" {
		if before.State == links.Active && !before.Connected {
			words = connectWords(answer, name)
		}
		s.diaryChange(r.Context(), p, words)
	}
	if !shown {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if l = l.AsAsk(); l.State == links.None {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

func (s *Server) cancelBlindLink(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := links.CancelBlindTx(r.Context(), tx, id); err != nil {
			return err
		}
		return auditTx(r, tx, "link.cancel", id.String(), map[string]any{"how": "blind"})
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// linkSettingsOut is the settings with the link code's address.
type linkSettingsOut struct {
	links.Settings
	// URL opens a link request to this business, for a signed-in business.
	URL string `json:"url,omitempty"`
}

// linkSettings reads the business's link settings, its link code made the
// first time it is asked for.
func (s *Server) linkSettings(r *http.Request) (linkSettingsOut, error) {
	p := principalFrom(r.Context())
	var out linkSettingsOut
	err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.EnsureCodeTx(r.Context(), tx, p.TenantID, "system:link-code"); err != nil {
			return err
		}
		var err error
		out.Settings, err = links.SettingsTx(r.Context(), tx, p.TenantID)
		return err
	})
	if err == nil && out.Code != "" {
		out.URL = s.linkCodeURL(out.Code)
	}
	return out, err
}

// linkCodeURL is where a link code opens: the web app's /l/<code>.
func (s *Server) linkCodeURL(code string) string {
	base := strings.TrimRight(s.PublicURL, "/")
	if base == "" {
		return "/l/" + code
	}
	return base + "/l/" + code
}

func (s *Server) getLinkSettings(w http.ResponseWriter, r *http.Request) {
	out, err := s.linkSettings(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// linkQR is the link code's address as a QR code, to print or show
// across the counter: SVG, or PNG with ?format=png.
func (s *Server) linkQR(w http.ResponseWriter, r *http.Request) {
	out, err := s.linkSettings(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Get("format") == "png" {
		png, err := storefront.QRPNG(out.URL)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
		return
	}
	svg, err := storefront.QRSVG(out.URL)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write([]byte(svg))
}

// linkByCode is the business behind a link code, as we see it: what the
// page a code opens shows before asking.
func (s *Server) linkByCode(w http.ResponseWriter, r *http.Request) {
	var c links.CodeCard
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		c, err = links.ByCodeTx(r.Context(), tx, chi.URLParam(r, "code"))
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, c)
}

type linkSettingsReq struct {
	// Findable: null goes back to the default (on with a published
	// storefront).
	Findable *bool `json:"findable"`
}

func (s *Server) putLinkSettings(w http.ResponseWriter, r *http.Request) {
	var req linkSettingsReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := links.SetFindableTx(r.Context(), tx, p.TenantID, req.Findable, p.ActorType()+":"+p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "link.settings", "links", map[string]any{"findable": req.Findable})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.getLinkSettings(w, r)
}

// linkKey keys the hashes of the addresses a business sent blind
// requests to: the reach book's key when there is one, else one of the
// business's own (the hash only finds the same request twice).
func (s *Server) linkKey(tenant uuid.UUID) []byte {
	if s.Reach != nil && len(s.Reach.HashKey) == 32 {
		return s.Reach.HashKey
	}
	k := sha256.Sum256([]byte("taskiem/link-blind/v1\x00" + tenant.String()))
	return k[:]
}

// --- telling each side's people ---

// linkPrefix starts the buttons of a link request in chat that need no
// signature: the role chosen (lk:role:<role>) and an offer's Link
// (lk:offer:<code>). Accept, Decline and Block carry a signed token, as
// an approval's buttons do (linkAnswerButtonsTx).
const linkPrefix = "lk:"

// linkStepPrefix is what whatsapp_tokens carries as the step of a link
// request's buttons: link:<answer>, with the link as the run.
const linkStepPrefix = "link:"

// linkBlockSure is the step's answer of Block pressed a second time, once
// what it ends was said (waLinkBlockAsk).
const linkBlockSure = "block_sure"

// linkPeople are the members of the business in tx's scope who may answer
// for its links: the built-in roles holding link.manage.
func linkPeopleTx(ctx context.Context, tx pgx.Tx) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE role = ANY ($1)`, access.Holding(PermLinkManage))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

type linkTold struct {
	channel, addr string
	user          uuid.UUID
}

// linkButtons makes the chat buttons of a link for one person, in a
// transaction of the business told (they are signed and recorded there).
type linkButtons func(ctx context.Context, tx pgx.Tx, l lang.Tag, tenant uuid.UUID, link links.Link, user uuid.UUID, channel string) ([]whatsapp.Button, error)

// tellLink tells the people of a business who answer for its links about
// one of them, in the app's bell and in chat, in that business's own
// scope and from its own view of the link: what it knows of the other side
// is what taskiem_links_of shows it. pick chooses the link; buttons are
// the chat buttons for it; news is what happened, so the bell counts only
// the same news again ("ended … (2 times)").
func (s *Server) tellLink(ctx context.Context, tenant uuid.UUID, news string, pick func(links.Link) bool, text func(l lang.Tag, link links.Link, org string) (title, body string),
	buttons linkButtons) {
	var link links.Link
	var org string
	var to []linkTold
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		list, _, err := links.ListTx(ctx, tx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(list, pick)
		if i < 0 {
			return errNoLinkToTell
		}
		link = list[i]
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&org); err != nil {
			return err
		}
		users, err := linkPeopleTx(ctx, tx)
		if err != nil {
			return err
		}
		title, body := text(lang.EN, link, org)
		if err := notices.AddTx(ctx, tx, tenant, users, notices.Notice{Kind: notices.Setup, Title: title, Body: bellText(body), Link: "/settings/links", Group: "link:" + link.ID.String() + ":" + news}); err != nil {
			return err
		}
		for _, channel := range []string{"whatsapp", "telegram", "slack"} {
			addrs, err := chatAddrsTx(ctx, tx, channel, users)
			if err != nil {
				return err
			}
			for _, u := range users {
				if a, ok := addrs[u]; ok && !slices.ContainsFunc(to, func(t linkTold) bool { return t.addr == a }) {
					to = append(to, linkTold{channel, a, u})
				}
			}
		}
		return nil
	})
	if errors.Is(err, errNoLinkToTell) {
		return
	}
	if err != nil {
		s.Logger.Warn("links: telling the business", "tenant", tenant, "err", err)
		return
	}
	for _, t := range to {
		ch, err := s.chatChannelFor(ctx, t.channel, tenant)
		if err != nil {
			continue
		}
		l := s.chooseLang(ctx, tenant, t.addr, "").Tag
		title, body := text(l, link, org)
		var bs []whatsapp.Button
		if buttons != nil {
			// Each person's buttons are their own, signed and recorded in
			// the business's scope.
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				var err error
				bs, err = buttons(ctx, tx, l, tenant, link, t.user, t.channel)
				return err
			}); err != nil {
				s.Logger.Warn("links: a chat message's buttons", "tenant", tenant, "err", err)
				continue
			}
		}
		if err := s.waSay(ctx, ch, t.addr, "", strings.TrimSpace(title+"\n"+body), bs...); err != nil {
			s.Logger.Warn("links: a chat message", "tenant", tenant, "err", err)
		}
	}
}

var errNoLinkToTell = errors.New("links: nothing to tell")

func linkRole(l lang.Tag, role string) string { return tr(l, "link.role."+role) }

// tellLinkAsked tells a business that by asked it to link, with Accept,
// Decline and Block; off the request's path, so a request that reached a
// business takes as long to answer as one that did not.
func (s *Server) tellLinkAsked(ctx context.Context, tenant, by uuid.UUID) {
	if tenant == uuid.Nil {
		return
	}
	s.background(ctx, "link asked", func(ctx context.Context) {
		s.tellLink(ctx, tenant, "asked", func(l links.Link) bool { return l.Business == by && l.AsAsk().State == links.AskedUs }, func(l lang.Tag, link links.Link, org string) (string, string) {
			return tr(l, "link.asked_title", "name", link.Name), tr(l, "link.asked_body", "name", link.Name, "org", org, "role", linkRole(l, link.Role))
		}, s.linkAnswerButtonsTx)
	})
}

// linkAnswerButtonsTx is Accept, Decline and Block on a request, for one
// person of the business asked (tx's scope), signed as an approval's
// buttons are (spec 9.1; whatsapp_approvals.go): each a decision token
// bound to the business, the link (as the run), the answer (as the step
// link:<answer>), the person and the request's expiry, recorded in
// whatsapp_tokens under one notice, so using one spends the three. A
// button copied from another person's message, another business's, or
// one made up, is refused by waDecide before the link is looked at.
func (s *Server) linkAnswerButtonsTx(ctx context.Context, tx pgx.Tx, l lang.Tag, tenant uuid.UUID, link links.Link, user uuid.UUID, channel string) ([]whatsapp.Button, error) {
	return s.linkButtonsTx(ctx, tx, l, tenant, link, user, channel, links.Accept, links.Decline, links.Block)
}

// linkButtonsTx is linkAnswerButtonsTx for the answers given.
func (s *Server) linkButtonsTx(ctx context.Context, tx pgx.Tx, l lang.Tag, tenant uuid.UUID, link links.Link, user uuid.UUID, channel string, answers ...string) ([]whatsapp.Button, error) {
	exp := time.Unix(link.ExpiresAt.Unix(), 0)
	// With no key to sign them, every button pressed would be refused: the
	// words, and the Linked businesses page, answer it.
	if !exp.After(time.Now()) || len(s.chatSigner().Key) == 0 {
		return nil, nil
	}
	notice := uuid.New()
	var out []whatsapp.Button
	for _, a := range answers {
		decision := "rejected"
		if a == links.Accept {
			decision = "approved"
		}
		c := whatsapp.Claims{Tenant: tenant, Nonce: whatsapp.NewNonce(), Purpose: whatsapp.PurposeDecide, Decision: decision, Expires: exp,
			Run: link.ID, Step: linkStepPrefix + a, Level: 0, User: user}
		if _, err := tx.Exec(ctx, `INSERT INTO whatsapp_tokens (nonce, tenant_id, purpose, run_id, step_id, level, user_id, decision, notice, expires_at, channel)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, c.Nonce[:], tenant, c.Purpose, link.ID, c.Step, 0, user, decision, notice, exp, channel); err != nil {
			return nil, err
		}
		out = append(out, whatsapp.Button{ID: s.chatSigner().Sign(c), Title: tr(l, "link.button_"+strings.TrimSuffix(a, "_sure"))})
	}
	return out, nil
}

// tellLinkAnswered tells the other side what it may know of an answer: an
// acceptance, or the end of a link. A decline, a block or a cancel is
// never told.
// claimLinkedRiders names, on the other side of a link just accepted, the
// rider whose business accepted it (docs/spec/chat-riders.md, phase 2).
func (s *Server) claimLinkedRiders(ctx context.Context, other uuid.UUID, answer string) {
	if answer != links.Accept || !s.Riders.Ready() {
		return
	}
	s.background(ctx, "link riders", func(ctx context.Context) {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{other}, func(tx pgx.Tx) error {
			_, err := s.Riders.ClaimLinkedTx(ctx, tx, other)
			return err
		}); err != nil {
			s.Logger.Warn("links: naming a linked rider", "tenant", other, "err", err)
		}
	})
}

func (s *Server) tellLinkAnswered(ctx context.Context, other, id uuid.UUID, answer string) {
	if answer != links.Accept && answer != links.End {
		return
	}
	if answer == links.Accept {
		s.background(ctx, "link accounts", func(ctx context.Context) { s.issueLinkAccounts(ctx, id, other) })
		// For both sides' workflows (L6): a link accepted.
		s.background(ctx, "link accepted", func(ctx context.Context) {
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{other}, func(tx pgx.Tx) error {
				l, err := links.GetTx(ctx, tx, id)
				if err != nil {
					return err
				}
				if err := links.QueueEventTx(ctx, tx, other, links.EventLinkAccepted, id.String(), map[string]any{"link": id, "business": l.Name, "role": l.Role}); err != nil {
					return err
				}
				accepter, err := links.EnterTx(ctx, tx, id, "link.event", nil, links.Actor{Type: "system", ID: "link-events"})
				if err != nil {
					return err
				}
				mine, err := links.GetTx(ctx, tx, id)
				if err != nil {
					return err
				}
				return links.QueueEventTx(ctx, tx, accepter, links.EventLinkAccepted, id.String(), map[string]any{"link": id, "business": mine.Name, "role": mine.Role})
			}); err != nil {
				s.Logger.Warn("links: a link accepted, for workflows", "tenant", other, "err", err)
			}
		})
	}
	s.background(ctx, "link answered", func(ctx context.Context) {
		s.tellLink(ctx, other, answer, func(l links.Link) bool { return l.ID == id }, func(l lang.Tag, link links.Link, org string) (string, string) {
			return tr(l, "link."+answer+"ed_title", "name", link.Name), tr(l, "link."+answer+"ed_body", "name", link.Name, "org", org)
		}, nil)
	})
}

// LinkOfferLine is the line a document to a phone carries when the phone
// is another business's own on Taskiem and the two are not linked
// (§5.1, the offer at the first document): once per phone, in the
// recipient's language, with the sender's link code. "" otherwise. It
// runs in the sender's transaction; the sender's people never see it.
func (s *Server) LinkOfferLine(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, phone string, fits func(string) bool) (string, error) {
	return s.linkOfferLineIn(ctx, tx, tenant, phone, lang.EN, fits)
}

func (s *Server) linkOfferLineIn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, phone string, l lang.Tag, fits func(string) bool) (string, error) {
	// Every document's business has the code its pages print.
	code, err := links.EnsureCodeTx(ctx, tx, tenant, "system:link-offer")
	if err != nil || phone == "" {
		return "", err
	}
	key := s.linkKey(tenant)
	if done, err := links.OfferedTx(ctx, tx, phone, key); err != nil || done {
		return "", err
	}
	if offer, err := links.OfferToTx(ctx, tx, phone); err != nil || !offer {
		return "", err
	}
	var business string
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
		return "", err
	}
	line := tr(l, "link.offer_line", "org", business, "url", s.linkCodeURL(code))
	if fits != nil && !fits(line) {
		return "", nil
	}
	return line, links.RecordOfferTx(ctx, tx, tenant, phone, key)
}

// linkOfferChat is the offer for a document sent on WhatsApp to a phone
// that is another business's own: the line, and a Link button
// (lk:offer:<code>) that asks the sender to link from the recipient's
// chat. Nothing on another channel, or when there is nothing to offer.
func (s *Server) linkOfferChat(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel, addr string, l lang.Tag) (string, *whatsapp.Button, error) {
	if channel != "whatsapp" {
		return "", nil, nil
	}
	line, err := s.linkOfferLineIn(ctx, tx, tenant, addr, l, nil)
	if err != nil || line == "" {
		return "", nil, err
	}
	code, err := links.EnsureCodeTx(ctx, tx, tenant, "system:link-offer")
	if err != nil {
		return "", nil, err
	}
	return line, &whatsapp.Button{ID: linkOfferPrefix + code, Title: tr(l, "link.button_offer")}, nil
}

// linkOfferPrefix starts the Link button of an offer: lk:offer:<code>.
const linkOfferPrefix = linkPrefix + "offer:"

// issueLinkAccounts gives, when a link is accepted, each side that sells
// to the other a customer account number for it (§6.3): issued on one of
// the seller's connections that needs nothing a business cannot give
// (no email, BVN or wallet to choose), the invoice settings' connection
// first, and registered to the customer key link:<buyer>, so every
// payment the buyer makes into it is matched exactly. Where the seller has
// no such connection nothing is issued, and its invoices are paid as any
// customer's. Each side's account is issued in its own scope, from its
// own view of the link.
func (s *Server) issueLinkAccounts(ctx context.Context, id, other uuid.UUID) {
	if s.Invoices == nil {
		return
	}
	inv := s.invoicesSvc().Invoices
	var sides []uuid.UUID
	// The side that answered is the other's other: found from the other's view.
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{other}, func(tx pgx.Tx) error {
		l, err := links.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		sides = []uuid.UUID{other, l.Business}
		return nil
	})
	if err != nil {
		s.Logger.Warn("links: the sides of an accepted link", "link", id, "err", err)
		return
	}
	for _, seller := range sides {
		var l links.Link
		var connection string
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			var err error
			if l, err = links.GetTx(ctx, tx, id); err != nil {
				return err
			}
			st, err := invoicing.GetSettings(ctx, tx, seller)
			connection = st.Connection
			return err
		})
		if err != nil {
			s.Logger.Warn("links: reading an accepted link", "link", id, "err", err)
			continue
		}
		// Only a side the other buys from.
		if l.State != links.Active || (l.Role != links.RoleCustomer && l.Role != links.RoleBoth) {
			continue
		}
		issuers, err := inv.Issuers(ctx, seller)
		if err != nil {
			s.Logger.Warn("links: the connections that issue accounts", "tenant", seller, "err", err)
			continue
		}
		issuers = slices.DeleteFunc(issuers, func(i invoicing.Issuer) bool { return i.NeedsEmail || i.NeedsBVN || i.NeedsAccount })
		if len(issuers) == 0 {
			continue
		}
		slices.SortStableFunc(issuers, func(a, b invoicing.Issuer) int {
			return boolOrder(strings.HasSuffix(a.Connection, "/"+connection)) - boolOrder(strings.HasSuffix(b.Connection, "/"+connection))
		})
		customer := invoicing.Customer{Name: l.Name, Key: "link:" + l.Business.String()}
		if _, err := inv.IssueAccount(ctx, seller, invoicing.AccountRequest{Customer: customer, Channel: issuers[0].Connection, Issue: true}, "system:link"); err != nil {
			s.Logger.Warn("links: issuing a linked customer's account", "tenant", seller, "link", id, "err", err)
		}
	}
}

// tellLinkEndedOpen writes, into both sides' conversations of a link p's
// business has just ended, which orders and invoices were still open
// between them (links.OpenDocsTx); nothing when none were. In English, as
// the conversation's other lines from Taskiem are.
func (s *Server) tellLinkEndedOpen(ctx context.Context, tx pgx.Tx, p *Principal, link, other uuid.UUID, otherName string) error {
	open, err := links.OpenDocsTx(ctx, tx, p.TenantID, link, other)
	if err != nil || !open.Any() {
		return err
	}
	var me string
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&me); err != nil {
		return err
	}
	// A few of each by name, the rest counted: the line stays short.
	some := func(id string, refs []string) string {
		if len(refs) == 0 {
			return ""
		}
		const show = 4
		if len(refs) > show {
			return tr(lang.EN, id+"_more", "refs", strings.Join(refs[:show], ", "), "more", strconv.Itoa(len(refs)-show))
		}
		return tr(lang.EN, id, "refs", strings.Join(refs, ", "))
	}
	var parts []string
	for _, part := range []string{some("link.ended_open.orders", open.Orders), some("link.ended_open.invoices", open.Invoices)} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	list := strings.Join(parts, "; ")
	fit := func(text string) string {
		if r := []rune(text); len(r) > 300 {
			return string(r[:299]) + "…"
		}
		return text
	}
	mine := fit(tr(lang.EN, "link.ended_open.mine", "name", otherName, "list", list))
	theirs := fit(tr(lang.EN, "link.ended_open.theirs", "name", me, "list", list))
	return links.TellEndedTx(ctx, tx, p.TenantID, link, mine, theirs, links.Sender{ID: p.Actor()})
}

// boolOrder sorts true first.
func boolOrder(b bool) int {
	if b {
		return 0
	}
	return 1
}

// linkWords is a link's step as a diary line (chat tools phase 6): "Asked
// Kola's Bakery to link", "Linked with Kola's Bakery".
func linkWords(step, name string) string {
	switch step {
	case "asked":
		return fmt.Sprintf("Asked %s to link", name)
	case "accept":
		return fmt.Sprintf("Linked with %s", name)
	case "decline":
		return fmt.Sprintf("Said no to linking with %s", name)
	case "cancel":
		return fmt.Sprintf("Took back the request to link with %s", name)
	case "end":
		return fmt.Sprintf("Ended the link with %s", name)
	case "block":
		return fmt.Sprintf("Blocked %s", name)
	case "unblock":
		return fmt.Sprintf("Unblocked %s", name)
	}
	return ""
}

// shopsDue puts a link just made active on both sides' lists to mirror:
// each sees what the other offers it from now (its shared list, else its
// storefront; docs/spec/business-chat-tools.md §2). The worker writes the
// copies; a failure here is logged, and the next storefront change
// mirrors the link anyway.
func (s *Server) shopsDue(ctx context.Context, link uuid.UUID, sides ...uuid.UUID) {
	for _, t := range sides {
		if t == uuid.Nil {
			continue
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
			return links.PricesDueTx(ctx, tx, t, link)
		}); err != nil {
			s.Logger.Warn("links: putting a new link's prices to mirror", "tenant", t, "link", link, "err", err)
		}
	}
}
