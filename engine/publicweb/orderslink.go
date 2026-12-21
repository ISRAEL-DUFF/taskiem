package publicweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/orderslink"
	"github.com/israel-duff/taskiem/engine/sales"
)

// A customer's "Your orders" page, /s/{token} on the form host
// (docs/spec/invoices-and-money-log.md §6.9, engine/orderslink): a
// customer who only uses WhatsApp, Telegram or SMS sees their own sales
// with one business: what they ordered, paid and still owe, each sale's
// story with its PDFs, and Pay. The link came in the business's messages;
// a browser opens the sales only after a 6-digit code sent to the chat
// (or the phone) the link belongs to, and is then remembered for 30 days
// by a cookie of this page alone (signed, bound to the link's token: the
// one cookie the public host sets). A forwarded link shows the business's
// name, the customer's first name and initial and where the code goes,
// nothing more. Five wrong codes lock the link's codes for an hour; a
// link the business turned off says so and nothing else.
//
// The page reads the link through the public role's functions
// (taskiem_public_orders_link*): the sales are worked out by the api role
// and sealed under the public key (the view), as are the PDFs it draws
// when asked; codes are sealed for the api role to send.

// OrdersLink is a link's row as the public role reads it.
type OrdersLink struct {
	ID, Tenant  uuid.UUID
	Business    string
	Off         bool
	LockedUntil *time.Time
	FailedTries int
	Face, View  []byte
	ViewAt      *time.Time
	ViewAskedAt *time.Time
	CodeAt      *time.Time
	CodeLive    bool
}

// What asking for and checking a code answer (01502).
const (
	ordersCodeOK      = "ok"
	ordersCodeWait    = "wait"
	ordersCodeLocked  = "locked"
	ordersCodeOff     = "off"
	ordersCodeWrong   = "wrong"
	ordersCodeExpired = "expired"
)

// OrdersLinks reads links and does what their pages ask.
type OrdersLinks interface {
	Link(ctx context.Context, tokenHash []byte) (OrdersLink, bool, error)
	AskCode(ctx context.Context, tokenHash, codeHash, payload, asker []byte) (string, error)
	CheckCode(ctx context.Context, tokenHash, codeHash []byte) (string, error)
	Refresh(ctx context.Context, tokenHash []byte) error
	// PDF is a sealed PDF when made (ok), failed when it could not be;
	// otherwise it is asked for.
	PDF(ctx context.Context, tokenHash []byte, what string) (pdf []byte, name string, ok, failed bool, err error)
}

// DBOrdersLinks is OrdersLinks over the public role's functions.
type DBOrdersLinks struct{ Pool *pgxpool.Pool }

// Link implements OrdersLinks.
func (d DBOrdersLinks) Link(ctx context.Context, h []byte) (OrdersLink, bool, error) {
	var l OrdersLink
	var business *string
	err := d.Pool.QueryRow(ctx, `SELECT x.link_id, x.tenant_id, x.off, x.locked_until, x.failed_tries, x.face, x.view, x.view_at, x.view_asked_at, x.code_at, x.code_live,
		taskiem_public_brand(x.tenant_id)->>'name' FROM taskiem_public_orders_link($1) x`, h).
		Scan(&l.ID, &l.Tenant, &l.Off, &l.LockedUntil, &l.FailedTries, &l.Face, &l.View, &l.ViewAt, &l.ViewAskedAt, &l.CodeAt, &l.CodeLive, &business)
	if errors.Is(err, pgx.ErrNoRows) {
		return OrdersLink{}, false, nil
	}
	if business != nil {
		l.Business = *business
	}
	return l, err == nil, err
}

// AskCode implements OrdersLinks.
func (d DBOrdersLinks) AskCode(ctx context.Context, h, code, payload, asker []byte) (string, error) {
	var out string
	err := d.Pool.QueryRow(ctx, `SELECT taskiem_public_orders_link_code_ask($1, $2, $3, $4)`, h, code, payload, asker).Scan(&out)
	return out, err
}

// CheckCode implements OrdersLinks.
func (d DBOrdersLinks) CheckCode(ctx context.Context, h, code []byte) (string, error) {
	var out string
	err := d.Pool.QueryRow(ctx, `SELECT taskiem_public_orders_link_code_check($1, $2)`, h, code).Scan(&out)
	return out, err
}

// Refresh implements OrdersLinks.
func (d DBOrdersLinks) Refresh(ctx context.Context, h []byte) error {
	_, err := d.Pool.Exec(ctx, `SELECT taskiem_public_orders_link_refresh($1)`, h)
	return err
}

// PDF implements OrdersLinks.
func (d DBOrdersLinks) PDF(ctx context.Context, h []byte, what string) ([]byte, string, bool, bool, error) {
	var pdf []byte
	var name *string
	var failed bool
	err := d.Pool.QueryRow(ctx, `SELECT pdf, name, failed FROM taskiem_public_orders_link_pdf($1, $2)`, h, what).Scan(&pdf, &name, &failed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", false, false, nil
	}
	if err != nil {
		return nil, "", false, false, err
	}
	n := ""
	if name != nil {
		n = *name
	}
	return pdf, n, pdf != nil, failed, nil
}

// ordersCookie is the cookie that remembers a browser that passed a
// link's code: its path is the link's own.
const ordersCookie = "__Secure-tko"

// OrdersCodesPerIP is how many codes one client address may ask for, per
// process, across links: four at once, then one every ten minutes. The
// database counts too (five in ten minutes, twenty a day).
var OrdersCodesPerIP = formguard.Bucket{Rate: rate.Every(10 * time.Minute), Burst: 4}

// OrdersChecksPerIP is how many codes one client address may try, per
// process, across links: twenty at once, then one a minute. Each link
// locks after five wrong codes.
var OrdersChecksPerIP = formguard.Bucket{Rate: rate.Every(time.Minute), Burst: 20}

// ordersCookieKey keys the browser cookies.
func (s *Server) ordersCookieKey() []byte {
	m := hmac.New(sha256.New, s.FormKeys.Guard)
	m.Write([]byte("taskiem orders link browser key"))
	return m.Sum(nil)
}

func (s *Server) ordersCookieMAC(tokenHash []byte, link uuid.UUID, exp int64) []byte {
	m := hmac.New(sha256.New, s.ordersCookieKey())
	m.Write([]byte("orders link browser\x00"))
	m.Write(tokenHash)
	m.Write(link[:])
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(exp)) //nolint:gosec // G115: exp is a Unix time now or later, never negative
	m.Write(b[:])
	return m.Sum(nil)
}

// ordersBrowser reports whether the request's browser passed this link's
// code in the last 30 days (with this token).
func (s *Server) ordersBrowser(r *http.Request, tokenHash []byte, link uuid.UUID) bool {
	for _, c := range r.Cookies() {
		if c.Name != ordersCookie {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(c.Value)
		if err != nil || len(raw) != 40 {
			continue
		}
		exp := int64(binary.BigEndian.Uint64(raw[:8])) //nolint:gosec // G115: a huge value wraps negative and fails the window check below
		now := s.now().Unix()
		if exp <= now || exp > now+int64(orderslink.BrowserFor/time.Second)+60 {
			continue
		}
		if hmac.Equal(raw[8:], s.ordersCookieMAC(tokenHash, link, exp)) {
			return true
		}
	}
	return false
}

// rememberBrowser sets the cookie: HttpOnly, Secure, SameSite=Lax, for
// this link's path only, for 30 days.
func (s *Server) rememberBrowser(w http.ResponseWriter, token string, tokenHash []byte, link uuid.UUID) {
	exp := s.now().Add(orderslink.BrowserFor).Unix()
	raw := make([]byte, 8, 40)
	binary.BigEndian.PutUint64(raw, uint64(exp)) //nolint:gosec // G115: exp is a Unix time 30 days ahead, never negative
	raw = append(raw, s.ordersCookieMAC(tokenHash, link, exp)...)
	http.SetCookie(w, &http.Cookie{Name: ordersCookie, Value: base64.RawURLEncoding.EncodeToString(raw), Path: "/s/" + token,
		MaxAge: int(orderslink.BrowserFor / time.Second), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// serveOrdersLink serves /s/{token} and what is under it.
func (s *Server) serveOrdersLink(w http.ResponseWriter, r *http.Request, token, sub string) {
	w.Header().Set("X-Robots-Tag", "noindex")
	if s.OrdersLinks == nil || s.FormKeys == nil {
		s.ordersNote(w, r, http.StatusNotFound, "", "This link does not work", "Ask the business for your orders on WhatsApp.")
		return
	}
	if !orderslink.TokenShape(token) {
		s.ordersNote(w, r, http.StatusNotFound, "", "This link does not work", "Ask the business for your orders on WhatsApp.")
		return
	}
	hash := orderslink.TokenHash(token)
	l, ok, err := s.OrdersLinks.Link(r.Context(), hash)
	if err != nil {
		s.tryLater(w, r, "orders link", err)
		return
	}
	if !ok {
		s.ordersNote(w, r, http.StatusNotFound, "", "This link does not work", "Ask the business for your orders on WhatsApp.")
		return
	}
	business := l.Business
	if business == "" {
		business = "the business"
	}
	if l.Off {
		s.ordersNote(w, r, http.StatusGone, business, "This link is off", "Ask "+business+" on WhatsApp.")
		return
	}
	var face orderslink.Face
	if len(l.Face) > 0 {
		_ = s.FormKeys.Open(orderslink.FaceAAD(l.ID), l.Face, &face)
	}
	base := "/s/" + token
	switch {
	case sub == "":
		if !allowed(w, r, http.MethodGet, http.MethodHead) {
			return
		}
		if s.ordersBrowser(r, hash, l.ID) {
			s.serveOrdersList(w, r, hash, base, l, face)
			return
		}
		s.ordersCodePage(w, r, http.StatusOK, base, l, face, "", "")
	case sub == "code":
		if !allowed(w, r, http.MethodPost) {
			return
		}
		s.ordersSendCode(w, r, hash, base, l, face)
	case sub == "verify":
		if !allowed(w, r, http.MethodPost) {
			return
		}
		s.ordersVerify(w, r, token, hash, base, l, face)
	case strings.HasPrefix(sub, "sales/"):
		if !allowed(w, r, http.MethodGet, http.MethodHead) {
			return
		}
		if !s.ordersBrowser(r, hash, l.ID) {
			// Another browser, or a forwarded link: the code first.
			http.Redirect(w, r, base, http.StatusSeeOther) //nolint:gosec // G710: base is "/s/" and a token of the checked shape found in the database
			return
		}
		rest := strings.TrimPrefix(sub, "sales/")
		id, doc, _ := strings.Cut(rest, "/")
		if _, err := uuid.Parse(id); err != nil {
			s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
			return
		}
		if doc == "" {
			s.serveOrdersSale(w, r, hash, base, l, face, id)
			return
		}
		what, ok := strings.CutSuffix(doc, "/pdf")
		if doc == "pdf" {
			what, ok = "all", true
		}
		if !ok || !orderslink.WhatRe.MatchString(what) {
			s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
			return
		}
		s.serveOrdersPDF(w, r, hash, base, l, id, what)
	default:
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
	}
}

// crossSite reports a form sent from another site's page.
func crossSite(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Site") == "cross-site"
}

// --- the code ---

type ordersHead struct {
	pageData
	Base     string
	Business string
	Initials string
	Tint     string
	Customer string
	AppURL   string
}

type ordersCodeData struct {
	ordersHead
	Heading  string
	Lead     string
	Sent     bool
	CanSend  bool
	Wait     int
	WaitText string
	Error    string
	Notice   string
	Locked   bool
}

func (s *Server) ordersHeadOf(r *http.Request, title, base string, l OrdersLink, customer string) ordersHead {
	business := l.Business
	if business == "" {
		business = "the business"
	}
	return ordersHead{pageData: pageData{Title: title, Lang: "en"}, Base: base, Business: business, Initials: initials(business), Tint: tint(business), Customer: customer,
		AppURL: s.appURL()}
}

// codeWhere is where a code goes, in words.
func codeWhere(f orderslink.Face) string {
	switch f.Channel {
	case orderslink.Telegram:
		return "your Telegram"
	case orderslink.SMS:
		if f.Hint != "" {
			return "your phone by SMS, the number ending " + f.Hint
		}
		return "your phone by SMS"
	}
	if f.Hint != "" {
		return "your WhatsApp, the number ending " + f.Hint
	}
	return "your WhatsApp"
}

func (s *Server) ordersCodePage(w http.ResponseWriter, r *http.Request, status int, base string, l OrdersLink, face orderslink.Face, errMsg, notice string) {
	d := ordersCodeData{ordersHead: s.ordersHeadOf(r, "Is this you?", base, l, face.Customer), Heading: "Is this you?", Error: errMsg, Notice: notice}
	now := s.now()
	if l.LockedUntil != nil && l.LockedUntil.After(now) {
		d.Locked = true
		d.Heading = "Locked for now"
		mins := int(l.LockedUntil.Sub(now).Minutes()) + 1
		d.Lead = fmt.Sprintf("Too many wrong codes. This link is locked for %d %s; try again after that, or ask %s on WhatsApp.", mins, pluralWord(mins, "minute"), d.Business)
		s.renderPrivate(w, r, status, "orderscode.html", d)
		return
	}
	if face.Channel == "" {
		d.Lead = "We cannot send you a code yet. Ask " + d.Business + " for your orders on WhatsApp."
		s.renderPrivate(w, r, status, "orderscode.html", d)
		return
	}
	d.CanSend = true
	where := codeWhere(face)
	if l.CodeLive {
		d.Sent = true
		d.Lead = "We sent a 6-digit code to " + where + ". Enter it to see your orders."
	} else {
		d.Lead = "We will send a 6-digit code to " + where + ", to check it is you."
	}
	if l.CodeAt != nil {
		if left := orderslink.ResendAfter - now.Sub(*l.CodeAt); left > 0 {
			d.Wait = int(left.Seconds() + 0.999)
			d.WaitText = fmt.Sprintf("%d:%02d", d.Wait/60, d.Wait%60)
		}
	}
	s.renderPrivate(w, r, status, "orderscode.html", d)
}

func pluralWord(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// ordersSendCode is POST /s/{token}/code: a new code to the link's chat.
func (s *Server) ordersSendCode(w http.ResponseWriter, r *http.Request, hash []byte, base string, l OrdersLink, face orderslink.Face) {
	if crossSite(r) {
		http.Redirect(w, r, base, http.StatusSeeOther) //nolint:gosec // G710: base is "/s/" and a token of the checked shape found in the database
		return
	}
	ipKey := s.ipKey(r)
	if !s.ordersCodes().Allow(ipKey) {
		w.Header().Set("Retry-After", "600")
		s.ordersCodePage(w, r, http.StatusTooManyRequests, base, l, face, "Too many codes have been asked for from this connection. Please wait a few minutes and try again.", "")
		return
	}
	code, err := sixDigits()
	if err != nil {
		s.tryLater(w, r, "orders code", err)
		return
	}
	payload, err := s.FormKeys.Seal(orderslink.CodeAAD(l.ID), orderslink.Code{Code: code})
	if err != nil {
		s.tryLater(w, r, "orders code", err)
		return
	}
	asker := sha256.Sum256([]byte("orders code asker\x00" + ipKey))
	out, err := s.OrdersLinks.AskCode(r.Context(), hash, s.FormKeys.CodeHash(orderslink.CodeScope(l.ID), code), payload, asker[:])
	if err != nil {
		s.tryLater(w, r, "orders code", err)
		return
	}
	switch out {
	case ordersCodeOK:
		http.Redirect(w, r, base+"?sent=1", http.StatusSeeOther) //nolint:gosec // G710: base is "/s/" and a token of the checked shape found in the database
		return
	case ordersCodeWait:
		// A code went less than a minute ago: the page counts down.
		http.Redirect(w, r, base, http.StatusSeeOther) //nolint:gosec // G710: base is "/s/" and a token of the checked shape found in the database
		return
	case ordersCodeLocked:
		now := s.now().Add(orderslink.LockFor)
		l.LockedUntil = &now
		s.ordersCodePage(w, r, http.StatusTooManyRequests, base, l, face, "", "")
		return
	case ordersCodeOff:
		s.ordersNote(w, r, http.StatusGone, l.Business, "This link is off", "Ask "+l.Business+" on WhatsApp.")
		return
	case "link":
		s.ordersCodePage(w, r, http.StatusTooManyRequests, base, l, face, "Too many codes have been sent for this link. Please try again later.", "")
		return
	case "asker":
		w.Header().Set("Retry-After", "600")
		s.ordersCodePage(w, r, http.StatusTooManyRequests, base, l, face, "Too many codes have been asked for from this connection. Please wait a few minutes and try again.", "")
		return
	}
	s.ordersNote(w, r, http.StatusNotFound, "", "This link does not work", "Ask the business for your orders on WhatsApp.")
}

func (s *Server) ordersCodes() *formguard.Limiter {
	if s.OrdersCodes == nil {
		b := OrdersCodesPerIP
		s.OrdersCodes = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	return s.OrdersCodes
}

func (s *Server) ordersChecks() *formguard.Limiter {
	if s.OrdersChecks == nil {
		b := OrdersChecksPerIP
		s.OrdersChecks = formguard.NewLimiter(b.Rate, b.Burst, SubmissionLimiterSize, 2*time.Hour)
	}
	return s.OrdersChecks
}

// ordersVerify is POST /s/{token}/verify: the code typed. Right, the
// browser is remembered and sees the orders.
func (s *Server) ordersVerify(w http.ResponseWriter, r *http.Request, token string, hash []byte, base string, l OrdersLink, face orderslink.Face) {
	if crossSite(r) {
		http.Redirect(w, r, base, http.StatusSeeOther) //nolint:gosec // G710: base is "/s/" and a token of the checked shape found in the database
		return
	}
	if err := r.ParseForm(); err != nil {
		s.ordersCodePage(w, r, http.StatusBadRequest, base, l, face, "Please enter the 6 digits we sent you.", "")
		return
	}
	if !s.ordersChecks().Allow(s.ipKey(r)) {
		w.Header().Set("Retry-After", "60")
		s.ordersCodePage(w, r, http.StatusTooManyRequests, base, l, face, "Too many codes have been tried from this connection. Please wait a minute and try again.", "")
		return
	}
	code := strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) || c == '-' {
			return -1
		}
		return c
	}, r.PostFormValue("code"))
	if !codeRe.MatchString(code) {
		s.ordersCodePage(w, r, http.StatusUnprocessableEntity, base, l, face, "The code is the 6 digits we sent you.", "")
		return
	}
	out, err := s.OrdersLinks.CheckCode(r.Context(), hash, s.FormKeys.CodeHash(orderslink.CodeScope(l.ID), code))
	if err != nil {
		s.tryLater(w, r, "orders code check", err)
		return
	}
	switch out {
	case ordersCodeOK:
		s.rememberBrowser(w, token, hash, l.ID)
		http.Redirect(w, r, base, http.StatusSeeOther) //nolint:gosec // G710: base is "/s/" and a token of the checked shape found in the database
	case ordersCodeWrong:
		left := orderslink.MaxTries - l.FailedTries - 1
		msg := "That code is not right. Please check it and try again."
		switch left {
		case 1:
			msg = "That code is not right. One more wrong code and this link locks for an hour."
		case 2:
			msg = "That code is not right. Two more wrong codes and this link locks for an hour."
		}
		s.ordersCodePage(w, r, http.StatusUnprocessableEntity, base, l, face, msg, "")
	case ordersCodeExpired:
		l.CodeLive = false
		s.ordersCodePage(w, r, http.StatusUnprocessableEntity, base, l, face, "That code has expired. Ask for a new one.", "")
	case ordersCodeLocked:
		until := s.now().Add(orderslink.LockFor)
		if l.LockedUntil == nil || l.LockedUntil.Before(s.now()) {
			l.LockedUntil = &until
		}
		s.ordersCodePage(w, r, http.StatusTooManyRequests, base, l, face, "", "")
	case ordersCodeOff:
		s.ordersNote(w, r, http.StatusGone, l.Business, "This link is off", "Ask "+l.Business+" on WhatsApp.")
	default:
		s.ordersNote(w, r, http.StatusNotFound, "", "This link does not work", "Ask the business for your orders on WhatsApp.")
	}
}

// --- the notes: off, gone, waiting ---

type ordersNoteData struct {
	ordersHead
	Heading string
	Message string
	Refresh int
	Back    string
}

func (s *Server) ordersNote(w http.ResponseWriter, r *http.Request, status int, business, title, msg string) {
	d := ordersNoteData{ordersHead: ordersHead{pageData: pageData{Title: title, Lang: "en"}, Business: business, Initials: initials(business), Tint: tint(business)},
		Heading: title, Message: msg}
	s.renderPrivate(w, r, status, "ordersnote.html", d)
}

// --- the list ---

type ordersTile struct {
	Label, Value, Line string
	Warn               bool
}

type ordersChip struct {
	Label, Href string
	On          bool
}

type ordersRow struct {
	Href, Icon, What, Sub, Amount, State, StateClass string
	Struck                                           bool
}

type ordersMonth struct {
	Name string
	Rows []ordersRow
}

type ordersListData struct {
	ordersHead
	Tiles    []ordersTile
	Chips    []ordersChip
	Q        string
	Filter   string
	Months   []ordersMonth
	More     string
	Empty    string
	Older    bool
	Updating bool
}

const ordersPage = 30

func (s *Server) ordersView(r *http.Request, hash []byte, l OrdersLink) (orderslink.View, bool) {
	var v orderslink.View
	if len(l.View) == 0 || s.FormKeys.Open(orderslink.ViewAAD(l.ID), l.View, &v) != nil {
		_ = s.OrdersLinks.Refresh(r.Context(), hash)
		return v, false
	}
	// Worked out again for the next look when it is half a minute old.
	if l.ViewAt == nil || s.now().Sub(*l.ViewAt) > 30*time.Second {
		if err := s.OrdersLinks.Refresh(r.Context(), hash); err != nil {
			s.Logger.Warn("orders link: refresh", "err", err)
		}
	}
	// Ten minutes old: wait for the new one.
	if l.ViewAt == nil || s.now().Sub(*l.ViewAt) > 10*time.Minute {
		return v, false
	}
	return v, true
}

// ordersWaiting is the page that waits for the sales to be worked out.
func (s *Server) ordersWaiting(w http.ResponseWriter, r *http.Request, l OrdersLink, customer string) {
	d := ordersNoteData{ordersHead: s.ordersHeadOf(r, "Getting your orders", "", l, customer), Heading: "Getting your orders…",
		Message: "This takes a few seconds.", Refresh: 2}
	s.renderPrivate(w, r, http.StatusOK, "ordersnote.html", d)
}

func naira(k int64) string { return invoicing.Naira(k) }

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (s *Server) serveOrdersList(w http.ResponseWriter, r *http.Request, hash []byte, base string, l OrdersLink, face orderslink.Face) {
	v, ok := s.ordersView(r, hash, l)
	if !ok {
		s.ordersWaiting(w, r, l, face.Customer)
		return
	}
	customer := v.Customer
	if customer == "" {
		customer = face.Customer
	}
	q := r.URL.Query()
	filter, search := q.Get("f"), strings.TrimSpace(q.Get("q"))
	if len([]rune(search)) > 80 {
		search = string([]rune(search)[:80])
	}
	switch filter {
	case "to_pay", "paid", "cancelled":
	default:
		filter = ""
	}
	n, _ := strconv.Atoi(q.Get("n"))
	if n < ordersPage {
		n = ordersPage
	}
	n = min(n, orderslink.MostSales)
	d := ordersListData{ordersHead: s.ordersHeadOf(r, "Your orders with "+l.Business, base, l, customer), Q: search, Filter: filter, Older: v.More}
	t := v.Totals
	owed := "Nothing"
	if t.OwedSales > 0 {
		owed = count(t.OwedSales, "sale", "sales")
	}
	credit := "None"
	if t.CreditNotes > 0 {
		credit = count(t.CreditNotes, "credit note", "credit notes")
	}
	d.Tiles = []ordersTile{
		{Label: "Ordered", Value: naira(t.SoldKobo), Line: count(t.Sales, "sale", "sales")},
		{Label: "Paid", Value: naira(t.PaidKobo), Line: count(t.Receipts, "receipt", "receipts")},
		{Label: "Still to pay", Value: naira(t.OwedKobo), Line: owed, Warn: t.OwedKobo > 0},
		{Label: "Your credit", Value: naira(t.CreditKobo), Line: credit},
	}
	link := func(f, qq string, n int) string {
		v := url.Values{}
		if f != "" {
			v.Set("f", f)
		}
		if qq != "" {
			v.Set("q", qq)
		}
		if n > ordersPage {
			v.Set("n", strconv.Itoa(n))
		}
		if len(v) == 0 {
			return base
		}
		return base + "?" + v.Encode()
	}
	for _, c := range []struct{ label, f string }{{"All", ""}, {"To pay", "to_pay"}, {"Paid", "paid"}, {"Cancelled", "cancelled"}} {
		d.Chips = append(d.Chips, ordersChip{Label: c.label, Href: link(c.f, search, 0), On: c.f == filter})
	}
	var found []orderslink.Sale
	for _, x := range v.Sales {
		switch filter {
		case "to_pay":
			if x.State != sales.ToPay && x.State != sales.PartPaid {
				continue
			}
		case "paid", "cancelled":
			if x.State != filter {
				continue
			}
		}
		if !sales.Matches(x.Search, x.AmountKobo, x.LeftKobo, x.PaidKobo, search) {
			continue
		}
		found = append(found, x)
	}
	if len(found) > n {
		d.More = link(filter, search, n+ordersPage)
		found = found[:n]
	}
	lag := lagos
	for _, x := range found {
		month := x.At.In(lag).Format("January 2006")
		if len(d.Months) == 0 || d.Months[len(d.Months)-1].Name != month {
			d.Months = append(d.Months, ordersMonth{Name: month})
		}
		row := ordersRow{Href: base + "/sales/" + x.ID, Icon: "bag", What: x.What, Amount: naira(x.AmountKobo)}
		if x.Kind == sales.KindInvoice {
			row.Icon = "doc"
		}
		if row.What == "" {
			row.What = x.Title
		}
		row.Sub = x.Reference + " · " + x.At.In(lag).Format("2 Jan")
		switch x.State {
		case sales.Paid:
			row.State, row.StateClass = "Paid", "paid"
		case sales.PartPaid:
			row.State, row.StateClass = naira(x.LeftKobo)+" left", "due"
		case sales.ToPay:
			row.State, row.StateClass = "To pay", "due"
		case sales.Cancelled:
			row.State, row.StateClass, row.Struck = "Cancelled", "off", true
		}
		d.Months[len(d.Months)-1].Rows = append(d.Months[len(d.Months)-1].Rows, row)
	}
	if len(found) == 0 {
		switch {
		case len(v.Sales) == 0:
			d.Empty = "No orders with " + d.Business + " yet."
		case search != "":
			d.Empty = "Nothing found for “" + search + "”."
		default:
			d.Empty = "Nothing here."
		}
	}
	s.renderPrivate(w, r, http.StatusOK, "orderslist.html", d)
}

func (s *Server) appURL() string {
	if s.AppURL != "" {
		return s.AppURL
	}
	return "https://taskiem.com"
}

// --- a sale ---

type ordersBar struct {
	Class, Label string
}

type ordersStep struct {
	Icon, Title, When, Words string
	OK                       bool
	Rows                     []ordersTile
	DocLabel, DocHref        string
}

type ordersSaleData struct {
	ordersHead
	Ref         string
	What        string
	Amount      string
	Pill        string
	PillClass   string
	Bar         []ordersBar
	Steps       []ordersStep
	Left        string
	WhatsApp    string
	Pay         string
	PayLabel    string
	DownloadAll string
}

func (s *Server) serveOrdersSale(w http.ResponseWriter, r *http.Request, hash []byte, base string, l OrdersLink, face orderslink.Face, id string) {
	v, ok := s.ordersView(r, hash, l)
	if !ok {
		s.ordersWaiting(w, r, l, face.Customer)
		return
	}
	var x *orderslink.Sale
	for i := range v.Sales {
		if v.Sales[i].ID == id {
			x = &v.Sales[i]
		}
	}
	if x == nil {
		s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
		return
	}
	lag := lagos
	path := base + "/sales/" + x.ID
	d := ordersSaleData{ordersHead: s.ordersHeadOf(r, x.Title, base, l, v.Customer), What: x.What, Amount: naira(x.AmountKobo), WhatsApp: v.WhatsApp,
		DownloadAll: path + "/pdf"}
	kind := "order"
	if x.Kind == sales.KindInvoice || x.Invoiced {
		kind = "invoice"
	}
	d.Ref = d.Business + " · " + kind + " " + x.Reference + " · " + x.At.In(lag).Format("2 Jan")
	switch x.State {
	case sales.Paid:
		d.Pill, d.PillClass = "Paid", "paid"
	case sales.PartPaid, sales.ToPay:
		d.Pill, d.PillClass = naira(x.LeftKobo)+" still to pay", "due"
		d.Left = naira(x.LeftKobo)
	case sales.Cancelled:
		d.Pill, d.PillClass = "Cancelled", "off"
	}
	ordered := ordersBar{Class: "on", Label: "Ordered"}
	if !x.Ordered {
		ordered = ordersBar{Class: "on faint", Label: "No order"}
	}
	invoiced := ordersBar{Class: "", Label: "Not invoiced"}
	if x.Invoiced {
		invoiced = ordersBar{Class: "on", Label: "Invoiced"}
	}
	paid := ordersBar{Class: "", Label: "Not paid"}
	switch x.PaidBar {
	case "full":
		paid = ordersBar{Class: "on", Label: "Paid"}
	case "part":
		paid = ordersBar{Class: "half", Label: "Part paid"}
	}
	d.Bar = []ordersBar{ordered, invoiced, paid}
	for _, st := range x.Steps {
		o := ordersStep{Title: st.Title, When: st.At.In(lag).Format("2 Jan, 15:04"), Words: st.Words, OK: st.Kind == "invoice" || st.Kind == "payment" || st.Kind == "credit"}
		switch st.Kind {
		case "order":
			o.Icon, o.OK = "bag", true
		case "invoice":
			o.Icon = "doc"
		case "payment", "credit":
			o.Icon = "rcpt"
		default:
			o.Icon = "off"
		}
		for _, row := range st.Rows {
			o.Rows = append(o.Rows, ordersTile{Label: row.Label, Value: naira(row.AmountKobo)})
		}
		if doc := st.Doc; doc != nil && !doc.Voided {
			o.DocHref = path + "/" + doc.What + "/pdf"
			o.DocLabel = "View " + map[string]string{"order": "order", "invoice": "invoice", "receipt": "receipt", "credit": "credit note"}[doc.Type] + " PDF"
		}
		d.Steps = append(d.Steps, o)
	}
	if x.Pay != "" && x.LeftKobo > 0 && x.State != sales.Cancelled {
		d.Pay, d.PayLabel = x.Pay, "Pay "+naira(x.LeftKobo)
	}
	s.renderPrivate(w, r, http.StatusOK, "orderssale.html", d)
}

// --- PDFs ---

// serveOrdersPDF is a sale's PDF: Download all, its order, or one of its
// documents, drawn by the api role when asked; the page waits for it.
func (s *Server) serveOrdersPDF(w http.ResponseWriter, r *http.Request, hash []byte, base string, l OrdersLink, sale, what string) {
	v, ok := s.ordersView(r, hash, l)
	if ok {
		known := false
		for _, x := range v.Sales {
			if x.ID == sale && x.Has(what) {
				known = true
			}
		}
		if !known {
			s.page(w, r, http.StatusNotFound, "notfound", pageData{Title: "Page not found"})
			return
		}
	}
	key := sale + "/" + what
	sealed, name, made, failed, err := s.OrdersLinks.PDF(r.Context(), hash, key)
	if err != nil {
		s.tryLater(w, r, "orders pdf", err)
		return
	}
	back := base + "/sales/" + sale
	if failed {
		d := ordersNoteData{ordersHead: s.ordersHeadOf(r, "PDF not ready", base, l, ""), Heading: "This PDF could not be made", Message: "Please try again in a minute.", Back: back}
		s.renderPrivate(w, r, http.StatusServiceUnavailable, "ordersnote.html", d)
		return
	}
	if !made {
		tries, _ := strconv.Atoi(r.URL.Query().Get("t"))
		if tries >= 20 {
			d := ordersNoteData{ordersHead: s.ordersHeadOf(r, "PDF not ready", base, l, ""), Heading: "This PDF is taking a while", Message: "Please try again in a minute.", Back: back}
			s.renderPrivate(w, r, http.StatusServiceUnavailable, "ordersnote.html", d)
			return
		}
		d := ordersNoteData{ordersHead: s.ordersHeadOf(r, "Preparing your PDF", base, l, ""), Heading: "Preparing your PDF…", Message: "This takes a few seconds.",
			Refresh: 2, Back: back}
		w.Header().Set("Refresh", "2; url="+r.URL.Path+"?t="+strconv.Itoa(tries+1))
		s.renderPrivate(w, r, http.StatusAccepted, "ordersnote.html", d)
		return
	}
	pdf, err := s.FormKeys.OpenBytes(orderslink.PDFAAD(l.ID, key), sealed)
	if err != nil {
		s.tryLater(w, r, "orders pdf", err)
		return
	}
	if name == "" {
		name = "orders"
	}
	file := strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) || unicode.IsDigit(c) || c == '-' || c == '_' {
			return c
		}
		return '-'
	}, name) + ".pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="`+file+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(pdf)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(pdf) //nolint:gosec // a PDF the api role drew, opened with the public key, sent with its own type and nosniff
	}
}

// --- looks ---

func initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		for _, c := range w {
			if unicode.IsLetter(c) || unicode.IsDigit(c) {
				out = append(out, unicode.ToUpper(c))
				break
			}
		}
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return string(out)
}

// tint is one of six soft colours for a face with no photo, by its name.
func tint(name string) string {
	h := sha256.Sum256([]byte(name))
	return "t" + strconv.Itoa(int(h[0])%6)
}
