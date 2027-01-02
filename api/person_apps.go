package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/expansion"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Business apps, a person's side (docs/spec/business-apps.md §17.2, phase
// A1; decision 0101): a company's /name added to their own Taskiem chat,
// asked things, and removed. Whatever is asked goes to the company's own
// system (or one of its workflows) with who is asking filled in here, from
// who is signed in, and what comes back is drawn as a card. Taskiem works
// none of it out and keeps it sealed for 7 days only.
//
// Two walls: the apps a person added are theirs (person scope), what was
// asked is the business's too (tenant scope). The one way through is
// taskiem_app_enter, for this person, this business and a named action.
//
// A command that only reads answers at once. Any other says what will
// happen first (the company's own words, asked with preview), and runs only
// on the person's yes, once: its number is the same however often it is
// sent, and when it is not known whether it happened, that same request is
// asked about, never a new one made.

// personAppRoutesRe are the person's routes (personalAllowed).
var personAppRoutesRe = regexp.MustCompile(`^(GET|POST) /v1/me/apps$|^GET /v1/me/apps/find$|^(PATCH|DELETE) /v1/me/apps/[a-z0-9]+$|^GET /v1/me/apps/[a-z0-9]+(/home|/sent)?$|^POST /v1/me/apps/[a-z0-9]+/(report|link)$|` +
	`^POST /v1/me/apps/[a-z0-9]+/commands/[a-z0-9-]+(/choices/[a-z0-9_]+)?$|^POST /v1/me/app-shares$|^POST /v1/me/app-requests/[^/]+/(open|confirm|cancel|answer|pin|code|say)$|^GET /v1/me/app-(photos|cards)/[^/]+$|^POST /v1/me/app-payments/[^/]+/transfer$|^POST /v1/me/app-buttons/[^/]+$|` +
	`^GET /v1/me/app-agreements(/[^/]+)?$|^POST /v1/me/app-agreements/[^/]+/(agree|decline|stop|price|fingerprint)$|^POST /v1/me/app-agreement-payments/[^/]+/(skip|unskip)$`)

const (
	maxPersonApps = 50
	// appAskFor is how long a "yes?" waits.
	appAskFor = 30 * time.Minute
	// appStuck: a request still on its way after this was cut off (the
	// server stopped): whether it happened is not known.
	appStuck = time.Minute
	// appFailsMax failures in a row, and a system is asked once a minute.
	appFailsMax = 5
	// appInFlight is how many requests one company's system is given
	// together, so a slow one holds up nobody else's.
	appInFlight = 40
	// appInputKept is how long what was sent and answered is kept
	// (taskiem_app_sealed_purge).
	appInputKept = 7 * 24 * time.Hour
)

func (s *Server) personAppRoutes(r chi.Router) {
	y := func(h http.HandlerFunc) http.HandlerFunc { return s.asYouHeld(true, true, h) }
	r.Get("/me/apps", y(s.listMyApps))
	r.Post("/me/apps", y(s.addMyApp))
	r.Get("/me/apps/find", y(s.findMyApp))
	r.Get("/me/apps/{handle}", y(s.getMyApp))
	r.Patch("/me/apps/{handle}", y(s.patchMyApp))
	r.Delete("/me/apps/{handle}", y(s.removeMyApp))
	r.Post("/me/apps/{handle}/report", y(s.reportMyApp))
	r.Get("/me/apps/{handle}/home", y(s.homeOfMyApp))
	r.Get("/me/apps/{handle}/sent", y(s.sentToMyApp))
	r.Post("/me/apps/{handle}/commands/{command}", y(s.askMyApp))
	r.Post("/me/app-requests/{id}/confirm", y(s.confirmAppRequest))
	r.Post("/me/app-requests/{id}/open", y(s.openAppRequest))
	r.Get("/me/app-photos/{token}", y(s.appPhoto))
	r.Get("/me/app-cards/{id}", y(s.getAppCard))
	r.Post("/me/app-requests/{id}/cancel", y(s.cancelAppRequest))
	r.Post("/me/app-requests/{id}/answer", y(s.answerAppRequest))
	r.Post("/me/app-requests/{id}/pin", y(s.pinAppRequest))
	r.Post("/me/app-requests/{id}/code", y(s.codeAppRequest))
	r.Post("/me/app-requests/{id}/say", y(s.sayAppRequest))
	r.Post("/me/app-payments/{id}/transfer", y(s.appPayTransfer))
	r.Get("/me/app-agreements", y(s.myAgreements))
	r.Get("/me/app-agreements/{id}", y(s.oneAgreement))
	r.Post("/me/app-agreements/{id}/agree", y(s.agreeAgreement))
	r.Post("/me/app-agreements/{id}/decline", y(s.declineAgreement))
	r.Post("/me/app-agreements/{id}/stop", y(s.stopAgreement))
	r.Post("/me/app-agreements/{id}/price", y(s.priceAgreement))
	r.Post("/me/app-agreements/{id}/fingerprint", y(s.agreementChallenge))
	r.Post("/me/app-agreement-payments/{id}/skip", y(s.skipRepeat))
	r.Post("/me/app-agreement-payments/{id}/unskip", y(s.unskipRepeat))
	r.Post("/me/apps/{handle}/link", y(s.linkMyApp))
	r.Post("/me/app-buttons/{token}", y(s.pressAppButton))
	r.Post("/me/apps/{handle}/commands/{command}/choices/{field}", y(s.appChoices))
	r.Post("/me/app-shares", y(s.pressAppShare))
}

// appStateNow is a request's state as it is now: a "yes?" nobody answered
// in time is over, and one cut off on its way ended without a word.
var appStateNow = fmt.Sprintf(`CASE WHEN kind = 'tell' AND state = 'asking' THEN CASE WHEN wait_until < now() THEN 'expired' ELSE 'asking' END
	WHEN state IN ('asking', 'needs') AND COALESCE(needs_at, created_at) < now() - interval '%d seconds' THEN 'expired'
	WHEN state = 'paying' AND NOT EXISTS (SELECT 1 FROM app_payments y WHERE y.request_id = app_requests.id AND (y.state = 'paid' OR y.state = 'asked' AND y.until > now())) THEN 'expired'
	WHEN state = 'waiting' AND wait_until < now() THEN 'overdue'
	WHEN state = 'working' AND run_id IS NULL AND COALESCE(ended_at, created_at) < now() - interval '%d seconds' THEN CASE WHEN tries > 0 THEN 'unknown' ELSE 'trouble' END
	ELSE state END`, int(appAskFor.Seconds()), int(appStuck.Seconds()))

// --- the apps ---

// personApp is an app, and what the person agreed to when they added it.
type personApp struct {
	Tenant    uuid.UUID
	Handle    string
	Business  string
	CheckedAs *string
	CheckedAt *time.Time
	// Status: live, paused, closed (by the business) or stopped (by
	// Taskiem, with why in Note).
	Status string
	Note   *string
	// ClosesOn is the last day it answers, once its business said so.
	ClosesOn *time.Time
	// Version is the one this person has.
	Version int
	Doc     *bizapps.Document
	Links   []string
	Added   bool
	Sees    []string
	// Reminders: it may write to them; Offers: and with offers too.
	Reminders bool
	Offers    bool
	// DayLimit is the most it may be paid in a day.
	DayLimit int64
	AddedAt  time.Time
	LastUsed *time.Time
	// OnWhatsApp: its business lets Taskiem give its answers there. Known
	// of the person's own apps only.
	OnWhatsApp bool
	// Held: its system confirms no payment now, and who pays is told so
	// (person_apps_hold.go).
	Held bool
	// Shop: it is a business's, not a person's, and Barred that the one
	// looking may not use it there (business_apps_inside.go).
	Shop, Barred bool
	// NoPIN: the one looking, of a business, may not use what needs the
	// company's own PIN, nor bring the business's account there.
	NoPIN bool
}

// appCommandOut is a command as a person sees it.
type appCommandOut struct {
	Name  string   `json:"name"`
	Title string   `json:"title"`
	About string   `json:"about"`
	Says  []string `json:"says,omitempty"`
}

// appOut is an app as a person sees it: never its address or its key.
type appOut struct {
	Handle    string     `json:"handle"`
	Name      string     `json:"name"`
	About     string     `json:"about"`
	Colour    string     `json:"colour,omitempty"`
	Company   string     `json:"company"`
	CheckedAt *time.Time `json:"checked_at,omitempty"`
	Status    string     `json:"status"`
	Note      string     `json:"note,omitempty"`
	// ClosesOn is the last day it answers (2027-01-31).
	ClosesOn string          `json:"closes_on,omitempty"`
	Commands []appCommandOut `json:"commands"`
	// Asks is what the app asks to see; Sees what the person agreed to.
	Asks  []string `json:"asks"`
	Sees  []string `json:"sees"`
	Added bool     `json:"added"`
	// Accounts: they may have one there already, and bring it; LinkedAt is
	// when they did.
	Accounts bool       `json:"accounts,omitempty"`
	LinkedAt *time.Time `json:"linked_at,omitempty"`
	// Reminders: it may write to them (false is muted). Offers: with
	// offers too, off unless they turn them on.
	Reminders bool `json:"reminders"`
	// Pays: it takes payments; DayLimit is the most it may be paid in a
	// day, of an app they added.
	Pays     bool         `json:"pays,omitempty"`
	DayLimit *int64       `json:"day_limit_kobo,omitempty"`
	Offers   bool         `json:"offers"`
	AddedAt  *time.Time   `json:"added_at,omitempty"`
	LastUsed *time.Time   `json:"last_used_at,omitempty"`
	Help     bizapps.Help `json:"help"`
	// Slow: its system confirms no payment for anyone now; they can still pay.
	Slow bool `json:"slow,omitempty"`
	// Waits is how many of its requests wait for the person: a yes, a
	// question, a PIN, a payment.
	Waits int `json:"waits,omitempty"`
	// For is who may add it: people, businesses.
	For []string `json:"for"`
	// Inside a business (business_apps_inside.go). Barred: this one of its
	// people may not use it; Known is what the company is told the business
	// is called, and its number.
	Barred bool        `json:"barred,omitempty"`
	Known  *appKnownAs `json:"known_as,omitempty"`
	// OwnWord: the business has a tool or a page of its own by the same
	// name, which "/name" opens; the app is opened from the list.
	OwnWord bool `json:"own_word,omitempty"`
}

func (a *personApp) out() appOut {
	o := appOut{Handle: a.Handle, Name: a.Doc.Name, About: a.Doc.About, Colour: a.Doc.Colour, Company: cmp.Or(strOr(a.CheckedAs), a.Business), CheckedAt: a.CheckedAt, Status: a.Status, ClosesOn: a.closes(),
		Note: strOr(a.Note), Commands: a.commands(), Asks: nonNil(a.Doc.SeenOf(a.Shop)), For: a.whoFor(), Barred: a.Barred, Sees: nonNil(a.Sees), Added: a.Added, Accounts: a.Doc.Accounts && !a.NoPIN, Reminders: a.Reminders, Offers: a.Offers, LastUsed: a.LastUsed, Help: a.Doc.Help, Slow: a.Held && a.Status == "live"}
	if a.Added {
		o.AddedAt = &a.AddedAt
		if a.Doc.Pays {
			o.Pays, o.DayLimit = true, &a.DayLimit
		}
	}
	return o
}

// closes is the last day it answers, "" when none is set.
func (a *personApp) closes() string {
	if a.ClosesOn == nil || a.Status == "closed" {
		return ""
	}
	return a.ClosesOn.Format(time.DateOnly)
}

func (a *personApp) commands() []appCommandOut {
	out := []appCommandOut{}
	for _, c := range a.Doc.Commands {
		if a.Doc.Home != nil && a.Doc.Home.Command == c.Name {
			continue // the word alone
		}
		out = append(out, appCommandOut{Name: c.Name, Title: c.Label(), About: c.About, Says: c.Says})
	}
	return out
}

func scanPersonApp(row pgx.CollectableRow) (personApp, error) {
	a := personApp{Added: true}
	var doc []byte
	if err := row.Scan(&a.Tenant, &a.Handle, &a.Business, &a.CheckedAs, &a.CheckedAt, &a.Status, &a.Note, &a.Version, &doc, &a.Links, &a.ClosesOn, &a.Sees, &a.Reminders, &a.AddedAt, &a.LastUsed, &a.OnWhatsApp, &a.Held); err != nil {
		return a, err
	}
	var err error
	a.Doc, err = bizapps.Parse(doc)
	return a, err
}

// personApps are the apps the person added, the most lately used first.
func (s *Server) personApps(ctx context.Context, person uuid.UUID) ([]personApp, error) {
	var out []personApp
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT * FROM taskiem_person_app_list($1)`, person)
		if err != nil {
			return err
		}
		if out, err = pgx.CollectRows(rows, scanPersonApp); err != nil || len(out) == 0 {
			return err
		}
		if rows, err = tx.Query(ctx, `SELECT tenant_id, offers, day_limit_kobo FROM person_apps WHERE person_id = $1`, person); err != nil {
			return err
		}
		type set struct {
			Tenant uuid.UUID
			Offers bool
			Limit  int64
		}
		sets, err := pgx.CollectRows(rows, pgx.RowToStructByPos[set])
		for _, x := range sets {
			for i := range out {
				if out[i].Tenant == x.Tenant {
					out[i].Offers, out[i].DayLimit = x.Offers, x.Limit
				}
			}
		}
		return err
	})
	s.appsInside(ctx, out)
	return out, err
}

// errNoApp is a word no app answers to.
var errNoApp = customerSendErr{http.StatusNotFound, "No app on Taskiem answers to that word. Check how it is written."}

// errAppNotAdded is an app the person has not added.
var errAppNotAdded = customerSendErr{http.StatusConflict, "Add this app first."}

// lookForApp is findApp for a word a person gave: limited, so that the
// words apps answer to cannot be walked through.
func (s *Server) lookForApp(ctx context.Context, person uuid.UUID, handle string) (*personApp, error) {
	if !s.limiter("app-find:"+person.String(), 6*time.Second, 20).Allow() {
		return nil, customerSendErr{http.StatusTooManyRequests, "Too many tries just now. Wait a little."}
	}
	return s.findApp(ctx, person, handle)
}

// findApp is one app by its whole word, added or not.
func (s *Server) findApp(ctx context.Context, person uuid.UUID, handle string) (*personApp, error) {
	var a personApp
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		var doc []byte
		err := tx.QueryRow(ctx, `SELECT tenant_id, handle, business, checked_as, checked_at, status, stopped_note, version, document, links, closes_on, pay_held FROM taskiem_app_find($1)`, handle).
			Scan(&a.Tenant, &a.Handle, &a.Business, &a.CheckedAs, &a.CheckedAt, &a.Status, &a.Note, &a.Version, &doc, &a.Links, &a.ClosesOn, &a.Held)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNoApp
		}
		if err != nil {
			return err
		}
		if a.Doc, err = bizapps.Parse(doc); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT sees, reminders, offers, day_limit_kobo, added_at, last_used_at FROM person_apps WHERE person_id = $1 AND tenant_id = $2`, person, a.Tenant).Scan(&a.Sees, &a.Reminders, &a.Offers, &a.DayLimit, &a.AddedAt, &a.LastUsed)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		a.Added = err == nil
		return err
	})
	if errors.Is(err, errNoApp) {
		// One of theirs whose business Taskiem stopped is nobody else's to
		// find, and theirs says what became of it.
		mine, err := s.personApps(ctx, person)
		if err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(mine, func(m personApp) bool { return m.Handle == handle }); i >= 0 {
			return &mine[i], nil
		}
		return nil, errNoApp
	}
	if err != nil {
		return nil, err
	}
	one := []personApp{a}
	s.appsInside(ctx, one)
	return &one[0], nil
}

// appDoorTx goes through the app door into one business for one action.
func (s *Server) appDoorTx(ctx context.Context, person, tenant uuid.UUID, action string, detail map[string]any, fn func(pgx.Tx) error) error {
	if err := appInsideMay(ctx, tenant, action); err != nil {
		return err
	}
	return db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		raw, _ := json.Marshal(detail)
		if _, err := tx.Exec(ctx, `SELECT taskiem_app_enter($1, $2, $3, $4)`, person, tenant, action, raw); err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) {
				switch {
				case pe.Hint == "not_added":
					return errAppNotAdded
				case pe.Hint == "app_off":
					return customerSendErr{http.StatusConflict, "This app is not answering now."}
				case pe.Code == "P0002":
					return errNoApp
				}
			}
			return err
		}
		return fn(tx)
	})
}

// --- who is asking ---

// appWho is who is asking and where: a person, whose money space holds
// their Taskiem chat; or a business, by one of its people
// (business_apps_inside.go).
type appWho struct {
	// person is the company's customer: the person, or the business itself.
	person, space uuid.UUID
	lang          lang.Tag
	// by is who of the business asks; uuid.Nil for a person, and for a
	// business when nobody of it did.
	by uuid.UUID
}

// inside reports whether the customer is a business.
func (w appWho) inside() bool { return w.person == w.space }

// reader is whose chat it is read in.
func (w appWho) reader() uuid.UUID {
	if w.by != uuid.Nil {
		return w.by
	}
	return w.person
}

func (s *Server) appWhoOf(r *http.Request) appWho {
	p := principalFrom(r.Context())
	if in := appInsideOf(r.Context()); in != nil {
		return s.appWhoInside(r.Context(), in)
	}
	return appWho{person: p.UserID, space: p.TenantID, lang: s.chooseLang(r.Context(), p.TenantID, webAddr(p.UserID), "").Tag}
}

// appCustomerTx is who is asking, as this company may know them: their id
// there, and only what they agreed to and the app still asks for. Filled in
// from who is signed in, and from nothing else.
func (s *Server) appCustomerTx(ctx context.Context, tx pgx.Tx, who appWho, a *personApp, own *appOwn) (bizapps.Customer, error) {
	c := bizapps.Customer{Language: string(who.lang)}
	var err error
	if c.ID, err = s.Vault.CustomerID(ctx, tx, a.Tenant, who.person); err != nil {
		return c, err
	}
	var name, email string
	var emailAt, phoneAt *time.Time
	var phone *string
	if who.inside() {
		if own == nil || own.shop == nil {
			return c, errors.New("apps: a business with no name")
		}
		name, phone = own.shop.Name, &own.shop.Phone
		if who.by != uuid.Nil {
			c.By = &bizapps.AskedBy{Name: own.by}
			if c.By.ID, err = s.Vault.CustomerMemberID(ctx, tx, a.Tenant, who.space, who.by); err != nil {
				return c, err
			}
		}
	} else if err := tx.QueryRow(ctx, `SELECT u.name, u.email, u.email_verified_at, taskiem_auth_phone_of(u.id), taskiem_person_phone_since(u.id) FROM users u WHERE u.id = $1`, who.person).
		Scan(&name, &email, &emailAt, &phone, &phoneAt); err != nil {
		return c, err
	}
	// As it is now: a detail they just took back is not sent.
	var agreed []string
	if err := tx.QueryRow(ctx, `SELECT sees FROM person_apps WHERE person_id = $1 AND tenant_id = $2`, who.person, a.Tenant).Scan(&agreed); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return c, err
	}
	sees := func(what string) bool {
		return slices.Contains(agreed, what) && slices.Contains(a.Doc.SeenOf(who.inside()), what)
	}
	if sees(bizapps.SeesName) {
		c.Name = name
	}
	if sees(bizapps.SeesPhone) && phone != nil {
		c.Phone, c.PhoneVerifiedAt = *phone, phoneAt
	}
	if sees(bizapps.SeesEmail) && emailAt != nil && !emailPlaceholder(email) {
		c.Email = email
	}
	if sees(bizapps.SeesAccount) {
		if own != nil {
			c.WalletAccount = own.account
		}
	}
	tied := strOr(phone)
	if who.inside() {
		tied = "" // the business's account is not its owner's phone's
	}
	c.Account, err = s.appTieTx(ctx, tx, who, a, c, tied)
	return c, err
}

// appOwn is what is read of who is asking before the door is gone through:
// the account number of their Taskiem wallet, when they agreed this app may
// have it and there is one; and of a business, what it is called and who of
// it asks.
type appOwn struct {
	account *bizapps.Account
	shop    *appKnownAs
	by      string
}

func (s *Server) appOwnOf(ctx context.Context, who appWho, a *personApp) (*appOwn, error) {
	out := &appOwn{}
	var err error
	if who.inside() {
		if out.shop, out.by, err = s.appKnownAs(ctx, who.space, who.by); err != nil {
			return nil, err
		}
	}
	out.account, err = s.appWalletAccount(ctx, who, a)
	return out, err
}

func (s *Server) appWalletAccount(ctx context.Context, who appWho, a *personApp) (*bizapps.Account, error) {
	if !slices.Contains(a.Sees, bizapps.SeesAccount) || !slices.Contains(a.Doc.SeenOf(who.inside()), bizapps.SeesAccount) {
		return nil, nil //nolint:nilnil // not theirs to know
	}
	var m *receiveMoney
	if err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		var err error
		m, err = loadReceiveMoney(ctx, tx, who.space)
		return err
	}); err != nil || m == nil || m.AccountNumber == nil {
		return nil, err
	}
	return &bizapps.Account{Number: *m.AccountNumber, Bank: deref(m.BankName), Name: deref(m.AccountName)}, nil
}

// sealAppBody seals what was sent or answered under the customer's own key
// in the business, so it goes with them.
func (s *Server) sealAppBody(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer string, v any) (map[string]any, error) {
	own, err := s.Vault.SealTx(ctx, tx, tenant, "member", customer)
	if err != nil {
		return nil, err
	}
	subject, _ := own["subject"].(string)
	return s.Vault.SealUnderTx(ctx, tx, tenant, subject, "other", v)
}

// openAppReply opens an answer kept; nil when it is gone.
func (s *Server) openAppReply(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env map[string]any) *bizapps.Reply {
	v := s.openAppBody(ctx, tx, tenant, env)
	if v == nil {
		return nil
	}
	raw, _ := json.Marshal(v)
	var out bizapps.Reply
	if json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return &out
}

// --- a command ---

// appJob is a command ready to be asked.
type appJob struct {
	id     uuid.UUID
	cmd    bizapps.Command
	input  map[string]any
	reads  bool
	home   bool
	full   bool // its longer answer
	unsure bool // nobody knew whether it happened, before this
	cust   bizapps.Customer
	tool   *appToolJob // a workflow answers it
	conn   *appConnRow
	fields []whatsapp.Field
	form   map[string]any
	probs  []string
	// got and status are what came back and could not be shown.
	got    []byte
	status int
	// turn counts from 1; asked is what the person added on the way; pin is
	// the company's own, locked: passed on, never kept.
	turn  int
	tries int // how often it was sent for real, after the yes
	asked []appAsked
	// asks is how many questions they answered: the same one twice is two.
	asks int
	// labels are the words of what was chosen from the company's own lists.
	labels map[string]string
	pin    string
	// stepAsk is what a workflow asked, answered now.
	stepAsk *uuid.UUID
	// needed is what it waited for, sealed as it was kept.
	needed map[string]any
}

// appToolJob is the customers' tool behind a command.
type appToolJob struct {
	row toolRow
	def []byte
	d   *wd.Definition
}

// appFormTx reads a command's form: its own, or its workflow's.
func (s *Server) appFormTx(ctx context.Context, tx pgx.Tx, a *personApp, j *appJob) error {
	c := j.cmd
	if c.Workflow == "" {
		var err error
		j.reads, j.form = c.AnswersAtOnce, c.Schema()
		if j.fields, err = c.Fields(); err != nil {
			return err
		}
		j.probs = c.InputProblems(j.input)
		return nil
	}
	tools, err := customerToolsTx(ctx, tx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(tools, func(t toolRow) bool { return t.Workflow.String() == c.Workflow })
	if i < 0 {
		return errAppCommandGone
	}
	t := tools[i]
	def, d, err := s.customerDefinition(ctx, tx, a.Tenant, t)
	if notOffered(err) {
		return errAppCommandGone
	}
	if err != nil {
		return err
	}
	fit, err := s.appToolFit(ctx, tx, a.Tenant, t, def)
	if err != nil {
		return err
	}
	if len(fit.typed) > 0 {
		// The workflow changed since the app was published, and now looks
		// people up by what they type: it answers nobody until it is put
		// right (§10.2).
		return errAppCommandGone
	}
	j.reads, j.tool = fit.reads, &appToolJob{row: t, def: def, d: d}
	if schema, _ := d.InputsSchema(); schema != nil {
		j.form, _ = schema.(map[string]any)
	}
	var raw json.RawMessage
	if d.RawInputs != nil {
		raw = d.RawInputs.Schema
	}
	if j.fields, err = whatsapp.ToolFields(raw, d.RawTypes); err != nil {
		return errAppCommandGone
	}
	if bizapps.SecretField(j.fields) != "" {
		// It asks for a PIN or a password since the app was published.
		return errAppCommandGone
	}
	j.probs = append(s.inputProblems(t.Workflow, t.Version, def, canonicalJSON(j.input)), bizapps.FormatProblems(j.form, j.input)...)
	return nil
}

// errAppBusy is a person, or an app, asking for too much at once.
var errAppBusy = customerSendErr{http.StatusTooManyRequests, "Too many requests just now. Wait a moment."}

// appRunAllowed keeps one person, and an app's people together, from using
// up the runs of the business's plan on a command a workflow answers.
func (s *Server) appRunAllowed(who appWho, a *personApp) bool {
	return s.limiter("app-run:"+who.person.String()+"/"+a.Tenant.String(), time.Minute, 15).Allow() && s.limiter("app-run-all:"+a.Tenant.String(), 2*time.Second, 60).Allow()
}

// appUseAllowed keeps one person, and an app's people together, from
// flooding the company's system.
func (s *Server) appUseAllowed(who appWho, a *personApp) bool {
	return s.limiter("app-use:"+who.person.String()+"/"+a.Tenant.String(), 2*time.Second, 20).Allow() && s.limiter("app-all:"+a.Tenant.String(), 20*time.Millisecond, 200).Allow()
}

// errAppCommandGone is a command that cannot be answered as the business
// has set it now.
var errAppCommandGone = errors.New("the command is not available")

// askApp asks one command of an app the person added: its answer, what
// will happen (to say yes to), its form when something is missing, or what
// went wrong; as a card.
func (s *Server) askApp(ctx context.Context, who appWho, a *personApp, command string, input map[string]any) (appCard, error) {
	return s.askAppAs(ctx, who, a, command, input, nil)
}

// openAppFull asks the longer answer of a command the person was answered,
// with the values it was asked with: read only, and kept in no chat.
func (s *Server) openAppFull(ctx context.Context, who appWho, id string) (appCard, error) {
	req, a, err := s.myAppRequest(ctx, who.person, id)
	if err != nil {
		return appCard{}, err
	}
	var command string
	var input map[string]any
	if err := s.appDoorTx(ctx, who.person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
		var in, ans map[string]any
		if err := tx.QueryRow(ctx, `SELECT command, input, answer FROM app_requests WHERE id = $1 AND person_id = $2 AND kind = 'command' AND reads`, req, who.person).Scan(&command, &in, &ans); err != nil {
			return err
		}
		input, _ = s.openAppBody(ctx, tx, a.Tenant, in).(map[string]any)
		if got := s.openAppReply(ctx, tx, a.Tenant, ans); input == nil || got == nil || got.Answer == nil || !got.Answer.Open {
			return pgx.ErrNoRows
		}
		return nil
	}); errors.Is(err, pgx.ErrNoRows) {
		return appCard{}, errAppRequestGone
	} else if err != nil {
		return appCard{}, err
	}
	if c, ok := a.Doc.Command(command); ok && (c.Workflow != "" || !c.AnswersAtOnce) {
		return appCard{}, errAppRequestGone // it changed since
	}
	return s.askAppHow(ctx, who, a, command, input, nil, true)
}

// askAppAs is askApp with the words of what was chosen from the company's
// own lists.
func (s *Server) askAppAs(ctx context.Context, who appWho, a *personApp, command string, input map[string]any, labels map[string]string) (appCard, error) {
	return s.askAppHow(ctx, who, a, command, input, labels, false)
}

func (s *Server) askAppHow(ctx context.Context, who appWho, a *personApp, command string, input map[string]any, labels map[string]string, full bool) (appCard, error) {
	card := newAppCard(a)
	if a.Status != "live" {
		return s.offApp(ctx, who.person, a, card), nil
	}
	c, ok := a.Doc.Command(command)
	if !ok {
		return card.pick(a, nil), nil
	}
	if input == nil {
		input = map[string]any{}
	}
	if !s.appUseAllowed(who, a) {
		return card, errAppBusy
	}
	card.Command, card.Title, card.Values = c.Name, c.Label(), input
	j := &appJob{id: uuid.Must(uuid.NewV7()), cmd: c, input: input, labels: appLabels(c, input, labels), full: full, home: !full && a.Doc.Home != nil && a.Doc.Home.Command == c.Name}
	card.Slow = j.home && a.Held
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return card, err
	}
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"reads": "true"}, func(tx pgx.Tx) error {
		if err := s.appFormTx(ctx, tx, a, j); err != nil || len(j.probs) > 0 {
			return err
		}
		if j.reads && j.tool != nil && !s.appRunAllowed(who, a) {
			return errAppBusy
		}
		var err error
		if j.cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		sent, err := s.sealAppBody(ctx, tx, a.Tenant, j.cust.ID, j.input)
		if err != nil {
			return err
		}
		var asked map[string]any
		if len(j.labels) > 0 {
			if asked, err = s.sealAppBody(ctx, tx, a.Tenant, j.cust.ID, appAskedSealed{Labels: j.labels}); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, command, state, reads, input, asked, asked_by) VALUES ($1, $2, $3, $4, $5, 'command', $6, 'working', $7, $8, $9, $10)`,
			j.id, a.Tenant, who.person, j.cust.ID, a.Version, c.Name, j.reads, sent, asked, uuidOrNil(who.by)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE person_apps SET last_used_at = now(), last_on = $3 WHERE person_id = $1 AND tenant_id = $2`, who.person, a.Tenant, appOn(ctx)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE app_customers SET last_used_at = now() WHERE person_id = $1 AND tenant_id = $2`, who.person, a.Tenant)
		return err
	})
	switch {
	case errors.Is(err, errAppCommandGone):
		card.View, card.Trouble = "trouble", "gone"
		return card, nil
	case err != nil:
		return card, err
	case len(j.probs) > 0:
		card.View, card.Form, card.Note = "form", j.form, strings.Join(bizapps.InputWords(j.form, j.input, j.probs), " ")
		return card, nil
	}
	card.Request, card.Reads = &j.id, j.reads
	if c.Plan != "" {
		return s.offerPlan(ctx, a, j, card)
	}
	if !j.reads {
		return s.previewApp(ctx, a, j, card)
	}
	if j.tool != nil {
		return s.runAppTool(ctx, who, a, j, card)
	}
	res, trouble, err := s.callApp(ctx, a, j, false)
	if err != nil {
		return card, err
	}
	return s.settleApp(ctx, a, j, res, trouble, card)
}

// previewApp says what a command that changes things will do, before
// anything is: the company's own words when its system answers it, the
// filled form when a workflow does. The person's yes comes next.
func (s *Server) previewApp(ctx context.Context, a *personApp, j *appJob, card appCard) (appCard, error) {
	reply := bizapps.Reply{}
	if j.tool == nil {
		res, trouble, err := s.callApp(ctx, a, j, true)
		if err != nil {
			return card, err
		}
		if trouble != nil || res.Reply.Sorry != nil || !res.Reply.Ends() {
			return s.settleApp(ctx, a, j, res, trouble, card)
		}
		reply = res.Reply
	}
	card.View, card.State, card.Pairs = "confirm", "asking", append(appPairs(j.fields, j.input, j.labels), askedPairs(j.asked)...)
	if reply.Answer != nil {
		// Nothing to press in it but yes and no.
		ans := *reply.Answer
		ans.Buttons = nil
		ans.Rows = slices.Clone(ans.Rows)
		for i := range ans.Rows {
			ans.Rows[i].Button = nil
		}
		reply.Answer, card.Answer = &ans, &ans
	}
	err := s.tenantTx(context.WithoutCancel(ctx), a.Tenant, func(tx pgx.Tx) error {
		return s.keepAppAnswer(ctx, tx, a.Tenant, j, "asking", reply, nil, 0)
	})
	return card, err
}

// appPairs are a filled form in words; labels are those of what was chosen
// from the company's own lists.
func appPairs(fields []whatsapp.Field, input map[string]any, labels map[string]string) []bizapps.Pair {
	var out []bizapps.Pair
	for _, f := range fields {
		v, ok := input[f.Name]
		if !ok || v == nil || v == "" {
			continue
		}
		var w string
		if n, err := strconv.ParseFloat(fmt.Sprint(v), 64); f.Naira && err == nil {
			out = append(out, bizapps.Pair{Label: cmp.Or(f.Title, f.Name), Value: bizapps.Naira(n)})
			continue
		}
		switch x := v.(type) {
		case bool:
			w = map[bool]string{true: "Yes", false: "No"}[x]
		case int, int32, int64:
			w = appNumber(fmt.Sprint(x))
		case float64:
			w = appNumber(strconv.FormatFloat(x, 'f', -1, 64))
		case json.Number:
			w = appNumber(x.String())
		default:
			w = fmt.Sprint(x)
		}
		out = append(out, bizapps.Pair{Label: cmp.Or(f.Title, f.Name), Value: cmp.Or(labels[f.Name], w)})
	}
	return out
}

// appNumber is a number as a person reads it: 5,000. A form does not say
// what its number is of, so one that could be a year is left as it was
// written.
func appNumber(n string) string {
	if len(n) == 4 && (strings.HasPrefix(n, "19") || strings.HasPrefix(n, "20")) {
		return n
	}
	return groupDigits(n)
}

// groupDigits writes 5000 as 5,000.
func groupDigits(n string) string {
	whole, rest, frac := strings.Cut(n, ".")
	neg := strings.HasPrefix(whole, "-")
	whole = strings.TrimPrefix(whole, "-")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if neg {
		whole = "-" + whole
	}
	if frac {
		return whole + "." + rest
	}
	return whole
}

// callApp sends a request to the company's system, unless it has been
// failing and its next minute has not come. A *Trouble is not an error.
func (s *Server) callApp(ctx context.Context, a *personApp, j *appJob, preview bool) (bizapps.Result, *bizapps.Trouble, error) {
	timeout := bizapps.CommandTimeout
	if j.home {
		timeout = bizapps.HomeTimeout
	}
	q := bizapps.Request{Kind: bizapps.KindCommand, Command: j.cmd.Name, Input: j.said(), Preview: preview, Customer: j.cust, Channel: "app", Mode: bizapps.ModeLive, Pin: j.pin, Full: j.full}
	if j.turn > 1 {
		q.Turn, q.First = j.turn, bizapps.RequestID(j.id, preview)
	}
	return s.sendApp(ctx, a, j.conn, bizapps.Call{ID: bizapps.TurnID(j.id, preview, j.turn), Timeout: timeout, Request: q}, j.reads || preview)
}

func (s *Server) sendApp(ctx context.Context, a *personApp, conn *appConnRow, q bizapps.Call, reads bool) (bizapps.Result, *bizapps.Trouble, error) {
	if conn == nil || a.Doc.Connection == nil {
		return bizapps.Result{}, &bizapps.Trouble{Kind: bizapps.Down, Why: "the app has no address or no key"}, nil
	}
	if conn.AskAfter != nil && time.Now().Before(*conn.AskAfter) {
		return bizapps.Result{}, &bizapps.Trouble{Kind: bizapps.Down, Why: "it failed 5 times in a row, so it is asked once a minute"}, nil
	}
	lane, _ := s.appLanes.LoadOrStore(a.Tenant, make(chan struct{}, appInFlight))
	select {
	case lane.(chan struct{}) <- struct{}{}: //nolint:forcetypeassert // only lanes are kept
		defer func() { <-lane.(chan struct{}) }() //nolint:forcetypeassert // only lanes are kept
	default:
		return bizapps.Result{}, &bizapps.Trouble{Kind: bizapps.Slow, Why: fmt.Sprintf("%d requests were already waiting for it", appInFlight)}, nil
	}
	// Proved when it was published, and still: an address that is no longer
	// the business's is given nobody's details.
	var hosts []string
	if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		var inside bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_customers WHERE tenant_id = $1 AND customer_id = $2 AND for_business)`, a.Tenant, q.Request.Customer.ID).Scan(&inside); err != nil {
			return err
		} else if inside {
			q.Request.Customer.Type = bizapps.CustomerBusiness
		}
		var err error
		hosts, err = provedHosts(ctx, tx, a.Tenant)
		return err
	}); err != nil {
		return bizapps.Result{}, nil, err
	}
	if !bizapps.OnHosts(a.Doc.Host(), hosts) {
		t := &bizapps.Trouble{Kind: bizapps.Down, Why: a.Doc.Host() + " is no longer proved to be yours, under Your websites"}
		s.markAppHealth(ctx, a, t, 0)
		return bizapps.Result{}, t, nil
	}
	keys, err := s.appKeys(ctx, a.Tenant, conn)
	if err != nil {
		return bizapps.Result{}, nil, err
	}
	q.Tenant, q.URL, q.Keys, q.Doc, q.Links = a.Tenant, a.Doc.Connection.URL, keys, a.Doc, a.Links
	// Once sent, it is seen through: the person closing the app does not
	// leave it unknown whether it happened.
	res, err := s.appCaller().Ask(context.WithoutCancel(ctx), q, reads)
	var t *bizapps.Trouble
	if err != nil && !errors.As(err, &t) {
		return res, nil, err
	}
	s.markAppHealth(ctx, a, t, res.Status)
	return res, t, nil
}

// markAppHealth keeps how a company's system is doing: five failures in a
// row, and it is asked once a minute until it is back, and its people told:
// once, and within the hour not again when it comes and goes.
// Only no answer, an error of its own, or our signature refused counts: a
// no to one person's request (another 4xx, words we cannot show) says that
// it is up, and must not switch it off for everyone.
func (s *Server) markAppHealth(ctx context.Context, a *personApp, t *bizapps.Trouble, status int) {
	ctx = context.WithoutCancel(ctx)
	if t != nil && t.Kind != bizapps.Down && t.Kind != bizapps.Slow && status != http.StatusUnauthorized {
		t = nil
	}
	tell := false
	err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		if t == nil {
			_, err := tx.Exec(ctx, `UPDATE app_connections SET fails = 0, failing_since = NULL, ask_after = NULL, last_ok_at = now()
				WHERE tenant_id = $1 AND (fails > 0 OR last_ok_at IS NULL OR last_ok_at < now() - interval '1 minute')`, a.Tenant)
			return err
		}
		var fails int
		var again bool
		if err := tx.QueryRow(ctx, `UPDATE app_connections SET fails = fails + 1, failing_since = COALESCE(failing_since, now()), last_trouble = $2,
			ask_after = CASE WHEN fails + 1 >= $3 THEN now() + interval '1 minute' END WHERE tenant_id = $1
			RETURNING fails, told_at IS NULL OR told_at < failing_since AND told_at < now() - interval '1 hour'`, a.Tenant, cutRunes(t.Why, 300), appFailsMax).Scan(&fails, &again); err != nil {
			return err
		}
		if tell = fails >= appFailsMax && again; tell {
			_, err := tx.Exec(ctx, `UPDATE app_connections SET told_at = now() WHERE tenant_id = $1`, a.Tenant)
			return err
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("apps: keeping how a system is doing", "tenant", a.Tenant, "err", err)
		return
	}
	if tell {
		s.background(ctx, "app failing", func(ctx context.Context) {
			s.tellOwnersAt(ctx, a.Tenant, "Your app's system is not answering", "People using /"+a.Handle+" are told it is not answering now: "+t.Why+".", "/app")
		})
	}
}

// keepAppAnswer keeps how a request ended, sealed, for 7 days.
func (s *Server) keepAppAnswer(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, j *appJob, state string, reply bizapps.Reply, t *bizapps.Trouble, took time.Duration) error {
	var body map[string]any
	var err error
	switch {
	case reply.Answer == nil && reply.Sorry == nil && reply.Full == nil && reply.Called == nil && len(j.got) > 0:
		// Not one that can be shown: kept as it came, for the company to
		// see what was wrong with it.
		if body, err = s.sealAppBody(ctx, tx, tenant, j.cust.ID, map[string]any{"not_shown": cutRunes(strings.ToValidUTF8(string(j.got), "?"), 4000), "status": j.status}); err != nil {
			return err
		}
	case reply.Answer != nil || reply.Sorry != nil || reply.Full != nil || reply.Called != nil:
		if body, err = s.sealAppBody(ctx, tx, tenant, j.cust.ID, reply); err != nil {
			return err
		}
	}
	var kind, why any
	if t != nil {
		kind, why = t.Kind, cutRunes(t.Why, 500)
	}
	// One let go meanwhile (its app removed) stays so; and nothing of a person
	// who deleted their account is kept after it.
	_, err = tx.Exec(ctx, `UPDATE app_requests SET state = $2, answer = CASE WHEN person_id IS NOT NULL OR kind = 'try' THEN $3::jsonb END, trouble = $4, why = $5, took_ms = $6, needs = NULL, needs_at = CASE WHEN $2 = 'asking' THEN now() ELSE needs_at END, ended_at = CASE WHEN $2 IN ('asking', 'working') THEN NULL ELSE now() END WHERE id = $1 AND state <> 'cancelled'`,
		j.id, state, body, kind, why, took.Milliseconds())
	if err != nil || !j.home || state != "done" || body == nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE app_customers SET home = $3, home_at = now() WHERE tenant_id = $1 AND customer_id = $2 AND removed_at IS NULL`, tenant, j.cust.ID, body)
	return err
}

// settleApp keeps how a request ended, and draws it.
func (s *Server) settleApp(ctx context.Context, a *personApp, j *appJob, res bizapps.Result, t *bizapps.Trouble, card appCard) (appCard, error) {
	ctx = context.WithoutCancel(ctx)
	if t == nil && !res.Reply.Ends() {
		if why := appTurnTooMany(j, res.Reply); why != "" {
			t = &bizapps.Trouble{Kind: bizapps.Nonsense, Why: why}
		} else {
			return s.needApp(ctx, a, j, res, card)
		}
	}
	if t != nil {
		j.got, j.status = res.Got, res.Status
	}
	state := "done"
	switch {
	case t != nil && card.State == "working" && !j.reads && (t.Maybe || j.unsure):
		// Once in doubt, only the company's own word settles it.
		state = "unknown"
	case t != nil:
		state = "trouble"
	case res.Reply.Sorry != nil:
		state = "sorry"
	}
	err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		if err := s.keepAppAnswer(ctx, tx, a.Tenant, j, state, res.Reply, t, res.Took); err != nil {
			return err
		}
		if state != "trouble" {
			return nil
		}
		// The last home card, with its time: never a figure made up.
		var env map[string]any
		var at *time.Time
		if err := tx.QueryRow(ctx, `SELECT home, home_at FROM app_customers WHERE tenant_id = $1 AND customer_id = $2`, a.Tenant, j.cust.ID).Scan(&env, &at); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if last := s.openAppReply(ctx, tx, a.Tenant, env); last != nil && last.Answer != nil {
			last.Answer.Buttons = nil
			card.Last, card.LastAt = last.Answer, at
		}
		return nil
	})
	if err != nil {
		return card, err
	}
	card.State = ""
	switch state {
	case "unknown":
		card.View, card.State, card.Help = "unknown", "unknown", &a.Doc.Help
	case "trouble":
		card.View, card.Trouble = "trouble", t.Kind
		if t.Kind == appUnfinished {
			card.Help = &a.Doc.Help
		}
	default:
		card.reply(res.Reply)
	}
	return card, nil
}

// --- workflows ---

// appUnfinished is the trouble of a workflow that changes things and
// stopped on the way.
const appUnfinished = "unfinished"

// appToolWait is how long a workflow is waited for before its card says it
// is on its way.
const appToolWait = 8 * time.Second

// runAppTool runs the workflow behind a command, once, and waits a little
// for its answer.
func (s *Server) runAppTool(ctx context.Context, who appWho, a *personApp, j *appJob, card appCard) (appCard, error) {
	ctx = context.WithoutCancel(ctx)
	dedup := "app-request:" + j.id.String()
	var run uuid.UUID
	var err error
	customer := asMap(j.cust)
	customer["type"] = bizapps.CustomerPerson
	if who.inside() {
		customer["type"] = bizapps.CustomerBusiness
	}
	if by := j.cust.By; by != nil {
		customer["asked_by"] = asMap(by)
	}
	if j.unsure {
		run, err = s.appRunOf(ctx, a.Tenant, dedup)
	}
	if err == nil && run == uuid.Nil {
		j.unsure = false // it never started
		var started error
		if run, _, started = s.startForCustomer(ctx, a.Tenant, customerStart{tool: j.tool.row, def: j.tool.def, input: j.input, actor: appRunActor(j.cust.ID), shown: j.cust.ID, kind: "system",
			channel: "app", dedup: dedup, customer: customer}); started != nil {
			// It may have started all the same, and only its record failed.
			if run, err = s.appRunOf(ctx, a.Tenant, dedup); err == nil && run == uuid.Nil {
				return s.settleApp(ctx, a, j, bizapps.Result{}, &bizapps.Trouble{Kind: bizapps.Down, Why: "the workflow could not start: " + plainError(started)}, card)
			}
		}
	}
	if err != nil {
		return s.settleApp(ctx, a, j, bizapps.Result{}, &bizapps.Trouble{Kind: bizapps.Down, Why: "whether the workflow started could not be read", Maybe: true}, card)
	}
	if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE app_requests SET run_id = $2 WHERE id = $1`, j.id, run)
		return err
	}); err != nil {
		return card, err
	}
	return s.waitAppRun(ctx, a, j, run, card)
}

// waitAppRun waits a little for a workflow's answer, or for what it asks
// the person on the way.
func (s *Server) waitAppRun(ctx context.Context, a *personApp, j *appJob, run uuid.UUID, card appCard) (appCard, error) {
	for until := time.Now().Add(appToolWait); ; {
		reply, t, ended, err := s.appToolReply(ctx, a.Tenant, j.cust.ID, run, j.reads)
		if err != nil {
			return card, err
		}
		if ended {
			card.State = "" // a run that failed did not leave it unknown
			return s.settleApp(ctx, a, j, bizapps.Result{Reply: reply}, t, card)
		}
		if asks, err := s.appRunAsks(ctx, a, j.id, &card); err != nil || asks {
			return card, err
		}
		if time.Now().After(until) {
			card.View, card.State, card.Help = "waiting", "working", &a.Doc.Help
			return card, nil
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// appRunActor is who a run an app's command starts is started by: the
// person as this company knows them, never Taskiem's own id of them, which
// two companies could compare.
func appRunActor(customer string) string { return "app:" + customer }

// appRunOf is the run a request started; uuid.Nil when it started none.
func (s *Server) appRunOf(ctx context.Context, tenant uuid.UUID, dedup string) (uuid.UUID, error) {
	var run uuid.UUID
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT run_id FROM trigger_receipts WHERE tenant_id = $1 AND trigger_id LIKE 'customer_tool/%' AND dedup_key = $2`, tenant, dedup).Scan(&run)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return run, err
}

// asMap is a value as a run's trigger holds it.
func asMap(v any) map[string]any {
	raw, _ := json.Marshal(v)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

// appToolReply is what a workflow answered, as an app's answer; ended
// false while it runs. One that changes things and failed may have done some
// of it, so nobody is offered to try it again.
func (s *Server) appToolReply(ctx context.Context, tenant uuid.UUID, customer string, run uuid.UUID, reads bool) (bizapps.Reply, *bizapps.Trouble, bool, error) {
	m, err := s.customerAnswer(ctx, tenant, run, appRunActor(customer), bizapps.MaxRows)
	if err != nil {
		return bizapps.Reply{}, nil, false, err
	}
	button, err := s.appToolButtons(ctx, tenant, customer, m)
	if err != nil {
		return bizapps.Reply{}, nil, false, err
	}
	switch m.Status {
	case "completed":
	case "failed", "cancelled":
		kind := appUnfinished
		if reads {
			kind = bizapps.Down
		}
		return bizapps.Reply{}, &bizapps.Trouble{Kind: kind, Why: "the workflow " + m.Status}, true, nil
	default:
		return bizapps.Reply{}, nil, false, nil
	}
	ans := &bizapps.Answer{Type: bizapps.TypeText, Text: "Done."}
	state := func(x *answerState) *bizapps.State {
		if x == nil {
			return nil
		}
		if x.Text == "" {
			return nil // nothing to say, as an empty line is
		}
		return &bizapps.State{Text: x.Text, Tone: x.Tone}
	}
	switch m.Type {
	case "text":
		ans.Text = cmp.Or(m.Text, ans.Text)
	case "card":
		ans = &bizapps.Answer{Type: bizapps.TypeCard, Title: m.Title, Sub: m.Ref, State: state(m.State)}
		if m.Amount != nil {
			ans.Pairs = append(ans.Pairs, bizapps.Pair{Label: "Amount", Value: naira(*m.Amount)})
		}
		for _, l := range m.Lines {
			if l.Value != "" {
				ans.Pairs = append(ans.Pairs, bizapps.Pair{Label: l.Label, Value: l.Value})
			}
		}
		for _, b := range m.Buttons {
			if x := button(b); x != nil {
				ans.Buttons = append(ans.Buttons, *x)
			}
		}
	case "list":
		ans = &bizapps.Answer{Type: bizapps.TypeList, Title: m.Title, Empty: m.Empty}
		for _, x := range m.Rows {
			row := bizapps.Row{Title: x.Title, Sub: x.Sub, State: state(x.State)}
			if len(x.Actions) > 0 {
				row.Button = button(x.Actions[0])
			}
			ans.Rows = append(ans.Rows, row)
		}
	}
	return bizapps.Reply{Answer: ans}, nil, true, nil
}

// --- yes, no, and buttons ---

var errAppRequestGone = customerSendErr{http.StatusNotFound, "That is not available any more. Ask again."}

// myAppRequest finds which app a request of the person's was to.
func (s *Server) myAppRequest(ctx context.Context, person uuid.UUID, id string) (uuid.UUID, *personApp, error) {
	req, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, nil, errAppRequestGone
	}
	var tenant uuid.UUID
	var by *uuid.UUID // of a business: what one of its people asked is theirs to go on with
	if in := appInsideOf(ctx); in != nil && !in.owner {
		by = &in.user
	}
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT tenant_id FROM app_requests WHERE id = $1 AND person_id = $2 AND ($3::uuid IS NULL OR asked_by IS NULL OR asked_by = $3)`, req, person, by).Scan(&tenant)
	}); errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil, errAppRequestGone
	} else if err != nil {
		return uuid.Nil, nil, err
	}
	apps, err := s.personApps(ctx, person)
	if err != nil {
		return uuid.Nil, nil, err
	}
	for i := range apps {
		if apps[i].Tenant == tenant {
			return req, &apps[i], nil
		}
	}
	return uuid.Nil, nil, errAppNotAdded
}

// confirmApp is the person's yes to what a request would do, or asking
// again about one nobody knows the end of: the same number both times, so
// the company does it once.
func (s *Server) confirmApp(ctx context.Context, who appWho, id string) (appCard, error) {
	req, a, err := s.myAppRequest(ctx, who.person, id)
	if err != nil {
		return appCard{}, err
	}
	card := newAppCard(a)
	if a.Status != "live" {
		return s.offApp(ctx, who.person, a, card), nil
	}
	if !s.appUseAllowed(who, a) {
		return card, errAppBusy
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		return card, err
	}
	j := &appJob{id: req}
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.use", map[string]any{"reads": "true"}, func(tx pgx.Tx) error {
		var state, command string
		var version, tries, turn int
		var asked map[string]any
		var env map[string]any
		var at time.Time
		var run *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT state, command, version, tries, input, run_id, CASE WHEN state = 'asking' THEN COALESCE(needs_at, created_at) ELSE COALESCE(ended_at, created_at) END, turn, asked FROM app_requests WHERE id = $1 AND person_id = $2 AND kind = 'command' FOR UPDATE`, req, who.person).
			Scan(&state, &command, &version, &tries, &env, &run, &at, &turn, &asked); err != nil {
			return err
		}
		c, ok := a.Doc.Command(command)
		card.Command, card.Title, card.Request = command, c.Label(), &req
		// Asked again about one that may have happened, "ask again" would be
		// a new request, and could do it twice.
		changed := customerSendErr{http.StatusConflict, a.Doc.Name + " changed since. Ask again."}
		if state != "asking" {
			changed.msg = a.Doc.Name + " changed since, so this cannot be asked again. Ask " + a.Doc.Name + " itself whether it was done."
		}
		switch {
		case state == "asking" && time.Since(at) > appAskFor:
			return customerSendErr{http.StatusConflict, "That waited too long. Ask again."}
		case state == "asking" && (version != a.Version || !ok):
			return changed
		case state == "unknown" && !ok:
			return changed
		case state == "asking", state == "unknown" && ok, state == "working" && tries > 0 && ok && time.Since(at) > appStuck:
		case state == "working":
			return customerSendErr{http.StatusConflict, "That is on its way."}
		default:
			return customerSendErr{http.StatusConflict, "That was answered already."}
		}
		if state != "asking" && c.Workflow != "" && run != nil {
			// Its run was started: the card fills itself in.
			return customerSendErr{http.StatusConflict, "That is on its way."}
		}
		j.cmd = c
		in, _ := s.openAppBody(ctx, tx, a.Tenant, env).(map[string]any)
		if in == nil && state != "asking" {
			// Its values went after 7 days; asking anew could do it twice.
			return customerSendErr{http.StatusConflict, "This was too long ago to ask about here. Ask " + a.Doc.Name + " itself whether it was done."}
		}
		if state != "asking" && version != a.Version {
			// Only who was asked knows the number: the same system, or the same
			// workflow.
			then, err := appVersions(ctx, tx, a.Tenant, fmt.Sprintf(`version = %d`, version))
			if err != nil {
				return err
			}
			if len(then) > 0 {
				if was, ok := then[0].Doc.Command(command); !ok || was.Workflow != c.Workflow || c.Workflow == "" && then[0].Doc.Host() != a.Doc.Host() {
					return changed
				}
			}
		}
		if in == nil {
			return errAppRequestGone
		}
		j.input = in
		if s.openAppAsked(ctx, tx, a.Tenant, asked, j); state != "asking" {
			j.turn = turn // about that same turn again, never a new one
		}
		if err := s.appFormTx(ctx, tx, a, j); errors.Is(err, errAppCommandGone) || err == nil && len(j.probs) > 0 {
			return changed
		} else if err != nil {
			return err
		}
		if j.tool != nil && !s.appRunAllowed(who, a) {
			return errAppBusy
		}
		j.unsure, j.tries = state != "asking", tries+1
		j.reads = false // it was asked about: whatever it is now, treat it so
		var err error
		if j.cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		if j.conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'working', tries = tries + 1, turn = $2, ended_at = now() WHERE id = $1`, req, max(j.turn, 1)); err != nil {
			return err
		}
		raw, _ := json.Marshal(map[string]any{"door": "app", "customer": j.cust.ID, "command": command, "request": bizapps.TurnID(req, false, j.turn)})
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'app', 'app.command', $2, $3)`, a.Tenant, j.cust.ID, raw)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return card, errAppRequestGone
	}
	if err != nil {
		return card, err
	}
	card.State, card.Values = "working", j.input
	if j.tool != nil {
		return s.runAppTool(ctx, who, a, j, card)
	}
	res, trouble, err := s.callApp(ctx, a, j, false)
	if err != nil {
		return card, err
	}
	return s.settleApp(ctx, a, j, res, trouble, card)
}

// pressApp presses a button of an answer the person was given: the app's
// own command, with the values the company put on it.
func (s *Server) pressApp(ctx context.Context, who appWho, token string) (appCard, error) {
	b, a, err := s.appButtonOf(ctx, who.person, token)
	if err != nil {
		return appCard{}, err
	}
	if b.Command == "" {
		return appCard{}, customerSendErr{http.StatusConflict, "Update Taskiem to share this in a chat."}
	}
	return s.askApp(ctx, who, a, b.Command, b.Input)
}

// --- the routes ---

// saidApp keeps a card in the person's Taskiem chat and answers it.
func (s *Server) saidApp(w http.ResponseWriter, r *http.Request, who appWho, card appCard, err error) {
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	m, err := s.keepAppCard(r.Context(), who, card)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.pageEnded(r.Context(), who, card, m)
	writeJSON(w, http.StatusOK, taskiemChatOut{Messages: []TaskiemMessage{m}})
}

// listMyApps is GET /v1/me/apps: the apps the person added.
func (s *Server) listMyApps(w http.ResponseWriter, r *http.Request) {
	apps, err := s.personApps(r.Context(), appInsideOr(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	person := appInsideOr(r.Context())
	// Of a business: what waits for them; for an owner, for anyone of it.
	var mine *uuid.UUID
	if in := appInsideOf(r.Context()); in != nil && !in.owner {
		mine = &in.user
	}
	waits := map[uuid.UUID]int{}
	if err := db.InPersonTx(r.Context(), s.Store.Pool, person, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT tenant_id, count(*) FROM app_requests WHERE person_id = $1 AND created_at > now() - interval '8 days' AND state IN ('asking', 'needs', 'paying')
			AND `+appStateNow+` IN ('asking', 'needs', 'paying') AND (state <> 'paying' OR EXISTS (SELECT 1 FROM app_payments y WHERE y.request_id = app_requests.id AND y.state = 'asked')) AND ($2::uuid IS NULL OR asked_by = $2) GROUP BY tenant_id`, person, mine)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t uuid.UUID
			var n int
			if err := rows.Scan(&t, &n); err != nil {
				return err
			}
			waits[t] = n
		}
		return rows.Err()
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	taken, err := s.appOwnWords(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := []appOut{}
	for i := range apps {
		o := apps[i].out()
		o.Waits, o.OwnWord = waits[apps[i].Tenant], slices.Contains(taken, o.Handle)
		out = append(out, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": out})
}

// findMyApp is GET /v1/me/apps/find?handle=: one app by its whole word, so
// nobody is offered a look-alike; limited, so the words cannot be walked.
func (s *Server) findMyApp(w http.ResponseWriter, r *http.Request) {
	person := appInsideOr(r.Context())
	a, err := s.lookForApp(r.Context(), person, strings.ToLower(strings.TrimPrefix(strings.TrimSpace(r.URL.Query().Get("handle")), "/")))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var card appCard
	out, err := s.appToAdd(r.Context(), a, &card)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"app": out})
}

// myAppOf is the app in the address, added: from the person's own list, so
// one that is closed, or whose business is suspended, can still be looked at
// and removed; else by a word it had before.
func (s *Server) myAppOf(r *http.Request) (*personApp, error) {
	ctx, person, handle := r.Context(), appInsideOr(r.Context()), strings.ToLower(chi.URLParam(r, "handle"))
	apps, err := s.personApps(ctx, person)
	if err != nil {
		return nil, err
	}
	if i := slices.IndexFunc(apps, func(a personApp) bool { return a.Handle == handle }); i >= 0 {
		return &apps[i], nil
	}
	a, err := s.lookForApp(ctx, person, handle)
	if err == nil && !a.Added {
		err = errAppNotAdded
	}
	return a, err
}

// getMyApp is GET /v1/me/apps/{handle}.
func (s *Server) getMyApp(w http.ResponseWriter, r *http.Request) {
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	out := a.out()
	if a.Added && out.Accounts && !a.Barred {
		person := appInsideOr(r.Context())
		if err := s.appDoorTx(r.Context(), person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
			err := tx.QueryRow(r.Context(), `SELECT linked_at FROM app_customers WHERE person_id = $1 AND tenant_id = $2`, person, a.Tenant).Scan(&out.LinkedAt)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}); err != nil {
			s.personFail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"app": out})
}

// appSeesWords is what the person agrees to, in the words they are shown.
func appSeesWords(a *personApp, sees []string) string {
	names := map[string]string{bizapps.SeesName: "your name", bizapps.SeesPhone: "your phone number", bizapps.SeesEmail: "your email", bizapps.SeesAccount: "the account number of your Taskiem wallet"}
	var ws []string
	for _, x := range bizapps.Sees {
		if slices.Contains(sees, x) {
			ws = append(ws, names[x])
		}
	}
	what := "none of your details"
	if n := len(ws); n == 1 {
		what = ws[0]
	} else if n > 1 {
		what = strings.Join(ws[:n-1], ", ") + " and " + ws[n-1]
	}
	return fmt.Sprintf("%s (%s) sees %s, and what you ask it. %s runs this, not Taskiem.", a.Doc.Name, cmp.Or(strOr(a.CheckedAs), a.Business), what, a.Doc.Name)
}

// goodSees are what the person agreed to, of what the app asks for.
func goodSees(a *personApp, sees []string) ([]string, error) {
	out := []string{}
	for _, x := range bizapps.Sees {
		if slices.Contains(sees, x) {
			out = append(out, x)
		}
	}
	if len(out) != len(sees) || slices.ContainsFunc(out, func(x string) bool { return !slices.Contains(a.Doc.SeenOf(a.Shop), x) }) {
		return nil, customerSendErr{http.StatusConflict, "What this app asks to see has changed. Look again."}
	}
	return out, nil
}

// addMyApp is POST /v1/me/apps {handle, sees, reminders}: added, with what
// the person agreed it sees; its home card comes back.
func (s *Server) addMyApp(w http.ResponseWriter, r *http.Request) {
	ctx, who := r.Context(), s.appWhoOf(r)
	var req struct {
		Handle    string   `json:"handle"`
		Sees      []string `json:"sees"`
		Reminders *bool    `json:"reminders"`
		// People is who of a business uses it, beside its owners.
		People []appPersonOn `json:"people"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	a, err := s.lookForApp(ctx, who.person, strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.Handle), "/")))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if a.Status != "live" {
		s.personFail(w, r, customerSendErr{http.StatusConflict, a.Doc.Name + " is not answering now, so it cannot be added."})
		return
	}
	fresh := !a.Added
	if fresh {
		if err := a.notForMe(who.space); err != nil {
			s.personFail(w, r, err)
			return
		}
	}
	sees, err := goodSees(a, req.Sees)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if fresh {
		apps, err := s.personApps(ctx, who.person)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if len(apps) >= maxPersonApps {
			s.personFail(w, r, customerSendErr{http.StatusConflict, fmt.Sprintf("You have %d apps, the most there can be. Remove one you do not use.", maxPersonApps)})
			return
		}
	}
	if who.inside() {
		// Who uses it is looked at before anything is kept: refused, it is not
		// half added.
		if err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error { return goodAppPeopleTx(ctx, tx, who.space, req.People) }); err != nil {
			s.personFail(w, r, err)
			return
		}
	}
	a.Sees, a.Reminders, a.Added = sees, req.Reminders == nil || *req.Reminders, true
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var cust bizapps.Customer
	var conn *appConnRow
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.add", map[string]any{"sees": sees}, func(tx pgx.Tx) error {
		// Pressed twice, one of them added it: the company is told once.
		if err := tx.QueryRow(ctx, `INSERT INTO person_apps (person_id, tenant_id, sees, words, reminders, for_business) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (person_id, tenant_id) DO UPDATE SET sees = $3, words = $4, reminders = $5 RETURNING xmax = 0`, who.person, a.Tenant, sees, appSeesWords(a, sees), a.Reminders, who.inside()).Scan(&fresh); err != nil {
			return err
		}
		var err error
		if cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		// What they are shown as they add it, a day it closes among it, they
		// are not told again.
		if _, err := tx.Exec(ctx, `INSERT INTO app_customers (tenant_id, person_id, customer_id, for_business, closing_told) VALUES ($1, $2, $3, $5, (SELECT closes_on::text || CASE WHEN closes_on <= $4::date + 7 THEN '/2' ELSE '/1' END FROM business_apps WHERE tenant_id = $1))
			ON CONFLICT (tenant_id, person_id) DO UPDATE SET removed_at = NULL, closing_told = CASE WHEN app_customers.removed_at IS NULL THEN app_customers.closing_told ELSE EXCLUDED.closing_told END, added_at = CASE WHEN app_customers.removed_at IS NULL THEN app_customers.added_at ELSE now() END`, a.Tenant, who.person, cust.ID, s.appToday(), who.inside()); err != nil {
			return err
		}
		conn, err = loadAppConn(ctx, tx, a.Tenant)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if who.inside() {
		// Who uses it is the business's own, kept in its own records.
		if err := s.addedInside(r, a, req.People, fresh); err != nil {
			s.personFail(w, r, err)
			return
		}
	}
	if fresh && a.Doc.On.Added {
		s.tellApp(ctx, who.person, a, conn, bizapps.KindAdded, cust)
	}
	card, err := s.openApp(ctx, who, a)
	s.saidApp(w, r, who, card, err)
}

// openApp is "/name" alone: the home card, or the list of what it does.
func (s *Server) openApp(ctx context.Context, who appWho, a *personApp) (appCard, error) {
	if a.Doc.Home != nil {
		return s.askApp(ctx, who, a, a.Doc.Home.Command, nil)
	}
	if a.Status != "live" {
		return s.offApp(ctx, who.person, a, newAppCard(a)), nil
	}
	card := newAppCard(a)
	card.Slow = a.Held
	return card.pick(a, nil), nil
}

// tellApp tells the company's system that a person added or removed its
// app, when it asked to hear: once, after the person is answered. person
// is kept beside it, so that they see that it was told; uuid.Nil for one
// who deleted their account.
func (s *Server) tellApp(ctx context.Context, person uuid.UUID, a *personApp, conn *appConnRow, kind string, cust bizapps.Customer) {
	s.tellAppAs(ctx, uuid.Must(uuid.NewV7()), person, a, conn, kind, cust)
}

// keepAppGone writes down that a company is to be told a person left, before
// it is: whatever happens to this server, the round tells it
// (RetellAppRemovals).
func keepAppGone(ctx context.Context, tx pgx.Tx, id, person uuid.UUID, a *personApp, cust bizapps.Customer) error {
	_, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, state, reads, trouble, why, tries, language, ended_at) VALUES ($1, $2, $3, $4, $5, $6, 'trouble', true, $7, 'it is being told', 1, $8, now())`,
		id, a.Tenant, uuidOrNil(person), cust.ID, a.Version, bizapps.KindRemoved, bizapps.Down, cust.Language)
	return err
}

func (s *Server) tellAppAs(ctx context.Context, id, person uuid.UUID, a *personApp, conn *appConnRow, kind string, cust bizapps.Customer) {
	if conn == nil || a.Doc.Connection == nil {
		return
	}
	s.background(ctx, "app "+kind, func(ctx context.Context) {
		res, t, err := s.sendApp(ctx, a, conn, bizapps.Call{ID: bizapps.RequestID(id, false), Timeout: bizapps.CommandTimeout,
			Request: bizapps.Request{Kind: kind, Customer: cust, Channel: "app", Mode: bizapps.ModeLive}}, true)
		if err != nil {
			s.Logger.Warn("apps: telling a company", "kind", kind, "err", err)
			return
		}
		state := "done"
		var tk, why any
		if t != nil {
			state, tk, why = "trouble", t.Kind, cutRunes(t.Why, 500)
		}
		if err := s.tenantTx(ctx, a.Tenant, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO app_requests (id, tenant_id, person_id, customer_id, version, kind, state, reads, trouble, why, took_ms, tries, ended_at) VALUES ($1, $2, $3, $4, $5, $6, $7, true, $8, $9, $10, 1, now())
				ON CONFLICT (id) DO UPDATE SET state = EXCLUDED.state, trouble = EXCLUDED.trouble, why = EXCLUDED.why, took_ms = EXCLUDED.took_ms, ended_at = now() WHERE app_requests.state <> 'done'`,
				id, a.Tenant, uuidOrNil(person), cust.ID, a.Version, kind, state, tk, why, res.Took.Milliseconds())
			return err
		}); err != nil {
			s.Logger.Warn("apps: keeping what a company was told", "err", err)
		}
	})
}

// patchMyApp is PATCH /v1/me/apps/{handle} {sees, reminders, offers,
// day_limit_kobo}.
func (s *Server) patchMyApp(w http.ResponseWriter, r *http.Request) {
	ctx, person := r.Context(), appInsideOr(r.Context())
	var req struct {
		Sees      *[]string `json:"sees"`
		Reminders *bool     `json:"reminders"`
		Offers    *bool     `json:"offers"`
		DayLimit  *int64    `json:"day_limit_kobo"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	a, err := s.myAppOf(r)
	if err == nil && req.Sees != nil {
		a.Sees, err = goodSees(a, *req.Sees)
	}
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if req.Reminders != nil {
		a.Reminders = *req.Reminders
	}
	if req.Offers != nil {
		a.Offers = *req.Offers
	}
	if req.DayLimit != nil {
		if *req.DayLimit < 0 || *req.DayLimit > bizapps.MaxPayKobo {
			writeErr(w, http.StatusUnprocessableEntity, "Write the most it may be paid in a day.")
			return
		}
		a.DayLimit = *req.DayLimit
	}
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		// Only what was sent: another setting changed at the same moment is
		// not put back as it was.
		var sees []string
		var words *string
		if req.Sees != nil {
			w := appSeesWords(a, a.Sees)
			sees, words = a.Sees, &w
		}
		err := tx.QueryRow(ctx, `UPDATE person_apps SET sees = COALESCE($3, sees), reminders = COALESCE($4, reminders), words = COALESCE($5, words), offers = COALESCE($6, offers), day_limit_kobo = COALESCE($7, day_limit_kobo)
			WHERE person_id = $1 AND tenant_id = $2 RETURNING sees, reminders, offers, day_limit_kobo`, person, a.Tenant, sees, req.Reminders, words, req.Offers, req.DayLimit).
			Scan(&a.Sees, &a.Reminders, &a.Offers, &a.DayLimit)
		if errors.Is(err, pgx.ErrNoRows) {
			return errAppNotAdded
		}
		return err
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"app": a.out()})
}

// dropApp removes an app: nothing more is sent, and what waited for a yes
// is let go. What the person has at the company stays the company's.
func (s *Server) dropApp(ctx context.Context, who appWho, a *personApp) error {
	var cust bizapps.Customer
	var conn *appConnRow
	var let []uuid.UUID
	tells, id := a.Doc.On.Removed && a.Status != "stopped", uuid.Must(uuid.NewV7())
	err := s.appDoorTx(ctx, who.person, a.Tenant, "app.remove", nil, func(tx pgx.Tx) error {
		var err error
		if cust.ID, err = s.Vault.CustomerID(ctx, tx, a.Tenant, who.person); err != nil {
			return err
		}
		cust.Language = string(who.lang)
		if conn, err = loadAppConn(ctx, tx, a.Tenant); err != nil {
			return err
		}
		for _, q := range []string{
			`UPDATE app_requests SET state = 'cancelled', needs = NULL, ended_at = now() WHERE person_id = $1 AND tenant_id = $2 AND (state IN ('asking', 'needs', 'waiting') OR state = 'working' AND tries = 0 AND run_id IS NULL AND kind <> 'removed')`,
			`UPDATE app_customers SET removed_at = now(), home = NULL, account = NULL, linked_at = NULL WHERE person_id = $1 AND tenant_id = $2`,
		} {
			if _, err := tx.Exec(ctx, q, who.person, a.Tenant); err != nil {
				return err
			}
		}
		// Its agreements first, then what waits to be paid: the order in which
		// both are locked everywhere.
		if err := endAgreementsTx(ctx, tx, bizapps.EndedRemoved, `person_id = $2 AND tenant_id = $3`, who.person, a.Tenant); err != nil {
			return err
		}
		if let, err = letAppPayGo(ctx, tx, `person_id = $1 AND tenant_id = $2`, who.person, a.Tenant); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM person_apps WHERE person_id = $1 AND tenant_id = $2`, who.person, a.Tenant)
		if err != nil {
			return err
		}
		// Removed on two devices at once: the company is told once.
		if tells = tells && tag.RowsAffected() > 0 && conn != nil && a.Doc.Connection != nil; !tells {
			return nil
		}
		return keepAppGone(ctx, tx, id, who.person, a, cust)
	})
	if err != nil {
		return err
	}
	s.wakeLetGo(ctx, a.Tenant, let)
	if who.inside() {
		if err := s.removedInside(ctx, who, a); err != nil {
			s.Logger.Warn("apps: who used a removed app", "err", err)
		}
	}
	if tells {
		s.tellAppAs(ctx, id, who.person, a, conn, bizapps.KindRemoved, cust)
	}
	return nil
}

// leavingApps are what tells each company that asked to hear that a person
// who is deleting their account left it: made ready before the account
// goes, and called once it is gone.
func (s *Server) leavingApps(ctx context.Context, person uuid.UUID) []func(context.Context) {
	apps, err := s.personApps(ctx, person)
	if err != nil {
		s.Logger.Warn("apps: listing those of a person who leaves", "err", err)
		return nil
	}
	var out []func(context.Context)
	said := lang.EN
	if space, err := s.moneySpaceOf(ctx, person); err == nil && space != uuid.Nil {
		said = s.chooseLang(ctx, space, webAddr(person), "").Tag
	}
	for i := range apps {
		a := &apps[i]
		if !a.Doc.On.Removed || a.Status == "stopped" {
			continue
		}
		cust := bizapps.Customer{Language: string(said)}
		var conn *appConnRow
		if err := s.appDoorTx(ctx, person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
			var err error
			if cust.ID, err = s.Vault.CustomerID(ctx, tx, a.Tenant, person); err != nil {
				return err
			}
			conn, err = loadAppConn(ctx, tx, a.Tenant)
			return err
		}); err != nil {
			s.Logger.Warn("apps: readying what a company is told", "err", err)
			continue
		}
		if conn == nil || a.Doc.Connection == nil {
			continue
		}
		out = append(out, func(ctx context.Context) {
			id := uuid.Must(uuid.NewV7())
			if err := s.tenantTx(context.WithoutCancel(ctx), a.Tenant, func(tx pgx.Tx) error { return keepAppGone(ctx, tx, id, uuid.Nil, a, cust) }); err != nil {
				s.Logger.Warn("apps: keeping that a company is to be told who left", "err", err)
			}
			s.tellAppAs(ctx, id, uuid.Nil, a, conn, bizapps.KindRemoved, cust)
		})
	}
	return out
}

// removeMyApp is DELETE /v1/me/apps/{handle}: whatever the app is now.
func (s *Server) removeMyApp(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	a, err := s.myAppOf(r)
	if err == nil {
		err = s.dropApp(r.Context(), who, a)
	}
	if err != nil && !errors.Is(err, errAppNotAdded) { // removed already, on another device
		s.personFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reportMyApp is POST /v1/me/apps/{handle}/report {reason, note}: an app,
// added or not, reported to Taskiem's people, beside the reports on pages.
func (s *Server) reportMyApp(w http.ResponseWriter, r *http.Request) {
	ctx, person := r.Context(), principalFrom(r.Context()).UserID
	var in struct {
		Reason string `json:"reason"`
		Note   string `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !slices.Contains([]string{"scam", "impersonation", "prohibited", "offensive", "other"}, in.Reason) {
		writeErr(w, http.StatusBadRequest, "reason is scam, impersonation, prohibited, offensive or other")
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(in.Note) > 500 {
		writeErr(w, http.StatusBadRequest, "A note is up to 500 characters.")
		return
	}
	a, err := s.lookForApp(ctx, appInsideOr(ctx), strings.ToLower(chi.URLParam(r, "handle")))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var taken string
	if err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_app_report($1, $2, $3, $4, $5)`, person, a.Tenant, in.Reason, in.Note, s.reporterDigest(person)).Scan(&taken)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	switch taken {
	case "taken":
		writeJSON(w, http.StatusAccepted, map[string]any{"reported": true, "words": "Thank you. Taskiem's people will look at " + a.Doc.Name + "."})
	case "app":
		writeErr(w, http.StatusTooManyRequests, "You have reported this app several times today. Taskiem's people have your reports.")
	default:
		writeErr(w, http.StatusTooManyRequests, "You have sent many reports. Try again later.")
	}
}

// homeOfMyApp is GET /v1/me/apps/{handle}/home: its home card, not kept in
// the chat.
func (s *Server) homeOfMyApp(w http.ResponseWriter, r *http.Request) {
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	card, err := s.openApp(r.Context(), s.appWhoOf(r), a)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	card.shown()
	writeJSON(w, http.StatusOK, map[string]any{"card": card})
}

// sentToMyApp is GET /v1/me/apps/{handle}/sent: what went to it for this
// person: what it sees, and the last things asked, with what was filled in
// while it is kept.
func (s *Server) sentToMyApp(w http.ResponseWriter, r *http.Request) {
	ctx, who := r.Context(), s.appWhoOf(r)
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	type sent struct {
		ID      uuid.UUID      `json:"id"`
		Command string         `json:"command"`
		Title   string         `json:"title"`
		State   string         `json:"state"`
		Trouble string         `json:"trouble,omitempty"`
		At      time.Time      `json:"at"`
		Values  []bizapps.Pair `json:"values,omitempty"`
		// By is who of the business asked; Amount what was paid for it, and
		// Approved who of its owners let it be.
		By       string `json:"by,omitempty"`
		Amount   int64  `json:"amount_kobo,omitempty"`
		Approved string `json:"approved_by,omitempty"`
	}
	out := []sent{}
	var mine *uuid.UUID
	if in := appInsideOf(ctx); in != nil && !in.owner {
		mine = &in.user
	}
	names, err := s.insideNames(ctx, who)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	account, err := s.appOwnOf(ctx, who, a)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var cust bizapps.Customer
	err = s.appDoorTx(ctx, who.person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
		var err error
		if cust, err = s.appCustomerTx(ctx, tx, who, a, account); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id, command, `+appStateNow+`, created_at, input, asked, COALESCE(trouble, ''), kind, said, asked_by FROM app_requests WHERE person_id = $1 AND tenant_id = $2 AND ($3::uuid IS NULL OR asked_by = $3) AND (kind IN ('command', 'added', 'removed', 'link', 'unlinked') OR said IS NOT NULL) ORDER BY created_at DESC LIMIT 50`, who.person, a.Tenant, mine)
		if err != nil {
			return err
		}
		type row struct {
			sent
			env   map[string]any
			asked map[string]any
			kind  string
			said  *bool
			by    *uuid.UUID
		}
		got, err := pgx.CollectRows(rows, func(x pgx.CollectableRow) (row, error) {
			var v row
			return v, x.Scan(&v.ID, &v.Command, &v.State, &v.At, &v.env, &v.asked, &v.Trouble, &v.kind, &v.said, &v.by)
		})
		if err != nil {
			return err
		}
		forms := map[string][]whatsapp.Field{}
		for _, g := range got {
			c, _ := a.Doc.Command(g.Command)
			c.Name = g.Command
			switch g.kind {
			default:
				g.Title = c.Label()
			case bizapps.KindAdded:
				g.Title = "You added it"
				if who.inside() {
					g.Title = "It was added"
				}
			case bizapps.KindRemoved:
				g.Title = "You removed it"
				if who.inside() {
					g.Title = "It was removed"
				}
			case bizapps.KindLink:
				g.Title = "Your account there"
			case bizapps.KindUnlinked:
				g.Title = "Your phone number changed"
			case "tell":
				g.Command, g.Title = "", "You answered No"
				if *g.said {
					g.Title = "You answered Yes"
				}
			}
			if in, _ := s.openAppBody(ctx, tx, a.Tenant, g.env).(map[string]any); in != nil {
				fields, read := forms[g.Command]
				if !read {
					j := &appJob{cmd: c, input: in}
					if err := s.appFormTx(ctx, tx, a, j); err != nil && !errors.Is(err, errAppCommandGone) {
						return err
					}
					fields, forms[g.Command] = j.fields, j.fields
				}
				j := &appJob{}
				s.openAppAsked(ctx, tx, a.Tenant, g.asked, j)
				g.Values = append(appPairs(fields, in, j.labels), askedPairs(j.asked)...)
			}
			if g.by != nil {
				g.By = names[*g.by]
			}
			out = append(out, g.sent)
		}
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if who.inside() {
		paid, err := s.paidInside(ctx, who.space, a.Tenant)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		for i := range out {
			x := paid[out[i].ID]
			out[i].Amount, out[i].Approved = x.amount, x.approved
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"customer": cust, "sent": out})
}

// askMyApp is POST /v1/me/apps/{handle}/commands/{command} {input}: from
// a card, a form or the list as it is typed.
func (s *Server) askMyApp(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	var req struct {
		Input map[string]any `json:"input"`
		// Labels are the words of what was chosen from the company's lists.
		Labels map[string]string `json:"labels"`
		// Form: it was filled in on a form still open, so what does not fit
		// is said there (422), not as another card.
		Form bool `json:"form"`
	}
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	card, err := s.askAppAs(r.Context(), who, a, chi.URLParam(r, "command"), req.Input, req.Labels)
	if err == nil && req.Form && card.View == "form" {
		err = customerSendErr{http.StatusUnprocessableEntity, cmp.Or(card.Note, "Fill in everything it needs.")}
	}
	s.saidApp(w, r, who, card, err)
}

// confirmAppRequest is POST /v1/me/app-requests/{id}/confirm: yes; or, for
// one nobody knows the end of, asked about again.
func (s *Server) confirmAppRequest(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	card, err := s.confirmApp(r.Context(), who, chi.URLParam(r, "id"))
	s.saidApp(w, r, who, card, err)
}

// cancelAppRequest is POST /v1/me/app-requests/{id}/cancel: no.
func (s *Server) cancelAppRequest(w http.ResponseWriter, r *http.Request) {
	if err := s.cancelApp(r.Context(), s.appWhoOf(r), chi.URLParam(r, "id")); err != nil {
		s.personFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// cancelApp is the person's no to a request, whatever it waits for.
func (s *Server) cancelApp(ctx context.Context, who appWho, id string) error {
	person := who.person
	req, a, err := s.myAppRequest(ctx, person, id)
	if err == nil {
		var waits, pays bool
		var need appNeeds
		err = s.appDoorTx(ctx, person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
			var env map[string]any
			if err := tx.QueryRow(ctx, `SELECT needs FROM app_requests WHERE id = $1 AND person_id = $2 AND state = 'needs' FOR UPDATE`, req, person).Scan(&env); err == nil {
				s.openSealed(ctx, tx, a.Tenant, env, &need)
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			tag, err := tx.Exec(ctx, `UPDATE app_requests SET state = 'cancelled', needs = NULL, ended_at = now() WHERE id = $1 AND person_id = $2 AND kind <> 'tell' AND state IN ('asking', 'needs')`, req, person)
			if err != nil || tag.RowsAffected() > 0 {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT state = 'waiting', state = 'paying' FROM app_requests WHERE id = $1`, req).Scan(&waits, &pays); err != nil || waits || pays {
				return err
			}
			return customerSendErr{http.StatusConflict, "That was answered already."}
		})
		if err == nil && need.Run != nil {
			err = s.wakeAppRun(ctx, a.Tenant, expansion.SignalPinGiven, need.Run.String(), map[string]any{"given": false})
		} else if err == nil && waits {
			err = s.stopApp(ctx, who, a, req)
		} else if err == nil && pays {
			err = s.declineApp(ctx, who, a, req)
		}
	}
	return err
}

// pressAppButton is POST /v1/me/app-buttons/{token}.
func (s *Server) pressAppButton(w http.ResponseWriter, r *http.Request) {
	who := s.appWhoOf(r)
	card, err := s.pressApp(r.Context(), who, chi.URLParam(r, "token"))
	s.saidApp(w, r, who, card, err)
}

// appToolButtons gives a workflow's buttons as the app's own: each starts
// the command its tool answers. One whose tool answers none of them is left
// out, and so is one with a value missing (the number of a booking when
// there is no booking).
func (s *Server) appToolButtons(ctx context.Context, tenant uuid.UUID, customer string, m madeAnswer) (func(answerBtn) *bizapps.Button, error) {
	none := func(answerBtn) *bizapps.Button { return nil }
	if len(m.Buttons) == 0 && !slices.ContainsFunc(m.Rows, func(r answerRow) bool { return len(r.Actions) > 0 }) {
		return none, nil
	}
	commands := map[string]string{} // a tool's word to the app's command
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		a, err := liveAppTx(ctx, tx, tenant, customer)
		if err != nil || a == nil {
			return err
		}
		tools, err := customerToolsTx(ctx, tx)
		if err != nil {
			return err
		}
		for _, t := range tools {
			for _, c := range a.Doc.Commands {
				if c.Workflow == t.Workflow.String() {
					commands[t.Command] = c.Name
				}
			}
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return none, nil
	}
	return func(b answerBtn) *bizapps.Button {
		c := commands[b.Tool]
		if c == "" {
			return nil
		}
		for _, v := range b.Inputs {
			if v == nil || v == "" {
				return nil
			}
		}
		return &bizapps.Button{Label: b.Label, Command: c, Input: b.Inputs}
	}, err
}

// openAppRequest is POST /v1/me/app-requests/{id}/open: the longer answer
// of one that has it, or what went wrong; a card that is not kept.
func (s *Server) openAppRequest(w http.ResponseWriter, r *http.Request) {
	card, err := s.openAppFull(r.Context(), s.appWhoOf(r), chi.URLParam(r, "id"))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	card.shown()
	card.Words = card.inWords()
	writeJSON(w, http.StatusOK, map[string]any{"card": card})
}

// appPhoto is GET /v1/me/app-photos/{token}: a photo of an answer the
// person was given, fetched from the company's website by Taskiem, checked
// and made anew, so nothing hidden in it reaches the person. 404 once the
// answer is let go (7 days), or the company has it no more.
func (s *Server) appPhoto(w http.ResponseWriter, r *http.Request) {
	img, err := s.appPhotoOf(r.Context(), appInsideOr(r.Context()), chi.URLParam(r, "token"))
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", img.Type)
	w.Header().Set("Content-Length", strconv.Itoa(len(img.Big)))
	w.Header().Set("Cache-Control", "private, max-age=604800, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(img.Big)
}

// appPhotoOf is a photo's bytes, by its token.
func (s *Server) appPhotoOf(ctx context.Context, person uuid.UUID, token string) (media.LinkImage, error) {
	var img media.LinkImage
	id, n, _ := strings.Cut(token, ".")
	n, mark, _ := strings.Cut(n, ".")
	at, err := strconv.Atoi(n)
	if err != nil {
		return img, errAppRequestGone
	}
	if !s.limiter("app-photo:"+person.String(), 500*time.Millisecond, 40).Allow() {
		return img, errAppBusy
	}
	req, a, err := s.myAppRequest(ctx, person, id)
	if err != nil {
		return img, err
	}
	if a.Status == "stopped" {
		return img, errAppRequestGone // by Taskiem: nothing of it is shown
	}
	link := ""
	if err := s.appDoorTx(ctx, person, a.Tenant, "app.look", nil, func(tx pgx.Tx) error {
		var env map[string]any
		if err := tx.QueryRow(ctx, `SELECT answer FROM app_requests WHERE id = $1 AND person_id = $2`, req, person).Scan(&env); err != nil {
			return err
		}
		got := s.openAppReply(ctx, tx, a.Tenant, env)
		if got == nil {
			return nil
		}
		hosts, err := provedHosts(ctx, tx, a.Tenant)
		if ps := got.Photos(); err == nil && at >= 0 && at < len(ps) && photoMark(ps[at].Link) == mark {
			if u, bad := url.Parse(ps[at].Link); bad == nil && bizapps.OnHosts(u.Hostname(), hosts) {
				link = ps[at].Link
			}
		}
		return err
	}); err != nil {
		return img, err
	}
	if link == "" {
		return img, errAppRequestGone
	}
	raw, err := s.appCaller().Photo(ctx, a.Tenant, link)
	if err == nil {
		img, err = media.CleanLinkImage(raw)
	}
	if err != nil {
		if ctx.Err() == nil {
			s.Logger.Info("apps: a photo is not shown", "tenant", a.Tenant, "err", err)
		}
		return img, customerSendErr{http.StatusNotFound, "The photo could not be shown."}
	}
	return img, nil
}
