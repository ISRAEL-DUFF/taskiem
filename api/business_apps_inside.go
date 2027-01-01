package api

import (
	"cmp"
	"context"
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

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/notices"
)

// Business apps, inside a business (docs/spec/business-apps.md §14.6): a
// business adds another company's app to its own Taskiem chat. The company
// has one customer, the business, whoever of it asks; it is told who asked
// by name, and nothing else of them. So everything a person's app does is
// the same code (person_apps.go), with the business's id as the customer's
// (appWho.person) and one of its people as who asks (appWho.by).
//
// Who of the business it is comes from who is signed in and is kept on the
// context (appInside), where every way to an app passes: what they may not
// use is refused at the app door (appDoorTx), whichever route or chat they
// came by. Its owners add and remove an app and choose who uses it, and who
// may use what needs the company's own PIN, since that PIN is the
// business's one account there.

// appInside is one of a business's people, at the apps of that business.
type appInside struct {
	space, user uuid.UUID
	owner       bool
	// pays is whether they may pay, and so read the business's payments.
	pays bool
	// may is the apps they may use, and whether with the company's PIN.
	may map[uuid.UUID]bool
}

type appInsideKey struct{}

func appInsideOf(ctx context.Context) *appInside {
	in, _ := ctx.Value(appInsideKey{}).(*appInside)
	return in
}

// appInsideOr is the customer a request is for: the business, inside one;
// else the person signed in.
func appInsideOr(ctx context.Context) uuid.UUID {
	if in := appInsideOf(ctx); in != nil {
		return in.space
	}
	return principalFrom(ctx).UserID
}

// insideApps puts on the context who of the business p is, with what they
// may use, read now.
func (s *Server) insideApps(ctx context.Context, p *Principal) (context.Context, error) {
	if p == nil || p.you || p.UserID == uuid.Nil || p.TenantID == uuid.Nil {
		return ctx, errForbidden
	}
	in := &appInside{space: p.TenantID, user: p.UserID, owner: isOwnerOf(p), pays: p.Can(PermMoneyPay), may: map[uuid.UUID]bool{}}
	err := s.tenantTx(ctx, p.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT app_id, pin FROM business_app_people WHERE tenant_id = $1 AND user_id = $2`, in.space, in.user)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var app uuid.UUID
			var pin bool
			if err := rows.Scan(&app, &pin); err != nil {
				return err
			}
			in.may[app] = pin
		}
		return rows.Err()
	})
	return context.WithValue(ctx, appInsideKey{}, in), err
}

// uses reports whether they may use an app.
func (in *appInside) uses(app uuid.UUID) bool {
	_, ok := in.may[app]
	return ok || in.owner
}

// pins reports whether they may use what needs the company's own PIN.
func (in *appInside) pins(app uuid.UUID) bool { return in.owner || in.may[app] }

var (
	errAppNotYours  = customerSendErr{http.StatusForbidden, "You can't use this app here yet. The owner chooses who uses it."}
	errAppPinOwners = customerSendErr{http.StatusForbidden, "This needs the company's own PIN, so the owner chooses who can use it."}
	errAppOwners    = customerSendErr{http.StatusForbidden, "Only an owner of the business can change its apps."}
)

// appInsideMay refuses, at the app door, what one of a business's people
// may not do there.
func appInsideMay(ctx context.Context, tenant uuid.UUID, action string) error {
	in := appInsideOf(ctx)
	switch {
	case in == nil || in.owner:
		return nil
	case action == "app.add" || action == "app.remove":
		return errAppOwners
	case !in.uses(tenant):
		return errAppNotYours
	}
	return nil
}

// appsInside marks the apps read inside a business as its own, and those
// who is looking may not use.
func (s *Server) appsInside(ctx context.Context, apps []personApp) {
	in := appInsideOf(ctx)
	if in == nil {
		return
	}
	for i := range apps {
		apps[i].Shop, apps[i].Barred, apps[i].NoPIN = true, apps[i].Added && !in.uses(apps[i].Tenant), !in.pins(apps[i].Tenant)
	}
}

// whoFor is who may add the app.
func (a *personApp) whoFor() []string {
	return slices.DeleteFunc([]string{bizapps.ForPeople, bizapps.ForBusinesses}, func(x string) bool { return !a.Doc.IsFor(x) })
}

// notForMe refuses adding an app on the side it is not for; one added
// already is theirs whatever its company chose since.
func (a *personApp) notForMe(space uuid.UUID) error {
	switch {
	case a.Shop && a.Tenant == space:
		return customerSendErr{http.StatusConflict, "This is your own business's app. Add it on your own side, under You."}
	case a.Shop && !a.Doc.IsFor(bizapps.ForBusinesses):
		return customerSendErr{http.StatusConflict, a.Doc.Name + " is for people only. Use it on your own side, under You."}
	case !a.Shop && !a.Doc.IsFor(bizapps.ForPeople):
		return customerSendErr{http.StatusConflict, a.Doc.Name + " is for businesses only. Add it in your business's Taskiem chat."}
	}
	return nil
}

// addedInside keeps who uses an app just added, and that it was. Added
// again, who uses it stays as it was, unless the owner said.
func (s *Server) addedInside(r *http.Request, a *personApp, people []appPersonOn, fresh bool) error {
	if !fresh && people == nil {
		return nil
	}
	p := principalFrom(r.Context())
	return s.tx(r, func(tx pgx.Tx) error {
		if err := keepAppPeopleTx(r.Context(), tx, p.TenantID, a, people, p.Actor()); err != nil {
			return err
		}
		if !fresh {
			return auditTx(r, tx, "app.people", a.Handle, map[string]any{"people": len(people)})
		}
		return auditTx(r, tx, "app.added", a.Handle, map[string]any{"app": a.Doc.Name, "sees": a.Sees, "people": len(people)})
	})
}

// removedInside forgets who used an app the business removed.
func (s *Server) removedInside(ctx context.Context, who appWho, a *personApp) error {
	return s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM business_app_people WHERE tenant_id = $1 AND app_id = $2`, who.space, a.Tenant); err != nil {
			return err
		}
		raw, _ := json.Marshal(map[string]any{"app": a.Doc.Name})
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'app.removed', $3, $4)`, who.space, who.by.String(), a.Handle, raw)
		return err
	})
}

// insideNames are the names of a business's people, for who asked what.
func (s *Server) insideNames(ctx context.Context, who appWho) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if !who.inside() {
		return out, nil
	}
	err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT u.id, u.name FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1`, who.space)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var name string
			if err := rows.Scan(&id, &name); err != nil {
				return err
			}
			out[id] = name
		}
		return rows.Err()
	})
	return out, err
}

// customerOfChat is whose apps the cards of p's Taskiem chat are of: the
// person's on You, the business's in a business; the context then says who
// of it reads them.
func (s *Server) customerOfChat(ctx context.Context, p *Principal) (context.Context, uuid.UUID, error) {
	if p.you {
		return ctx, p.UserID, nil
	}
	ctx, err := s.insideApps(ctx, p)
	return ctx, p.TenantID, err
}

func (s *Server) appWhoInside(ctx context.Context, in *appInside) appWho {
	return appWho{person: in.space, space: in.space, by: in.user, lang: s.chooseLang(ctx, in.space, webAddr(in.user), "").Tag}
}

// appKnownAs is what a company is told a business is: its name, and its
// phone number, when it has one of its own (its WhatsApp line). Never the
// phone one of its people signs in with.
type appKnownAs struct {
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"`
}

// appKnownAs reads it, with the name of who asks.
func (s *Server) appKnownAs(ctx context.Context, business, by uuid.UUID) (*appKnownAs, string, error) {
	out, name := &appKnownAs{}, ""
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT t.name, COALESCE((SELECT n.display_number FROM whatsapp_numbers n WHERE n.tenant_id = t.id AND n.status = 'active' ORDER BY n.display_number LIMIT 1), ''),
				COALESCE((SELECT u.name FROM users u JOIN memberships m ON m.user_id = u.id AND m.tenant_id = t.id WHERE u.id = $2 LIMIT 1), '')
			FROM tenants t WHERE t.id = $1`, business, by).Scan(&out.Name, &out.Phone, &name)
	})
	return out, name, err
}

// appWhoAsked is whose a request is, for what comes of it with nobody
// signed in: a later answer, a workflow's step, the server's own round. Of
// one by a business, who of it asked is known from the request. tx is in the
// company's scope.
func (s *Server) appWhoAsked(ctx context.Context, tx pgx.Tx, tenant, request, person, space uuid.UUID) (appWho, error) {
	who := appWho{person: person, space: space}
	if !who.inside() {
		return who, nil
	}
	var by *uuid.UUID
	err := tx.QueryRow(ctx, `SELECT asked_by FROM app_requests WHERE id = $1 AND tenant_id = $2`, request, tenant).Scan(&by)
	if by != nil {
		who.by = *by
	}
	return who, err
}

// appReaders is whose Taskiem chats a company's card is put in: the
// person's own; of a business, who asked, while they still use the app,
// else all who do.
func (s *Server) appReaders(ctx context.Context, tenant uuid.UUID, who appWho) ([]uuid.UUID, error) {
	if !who.inside() {
		return []uuid.UUID{who.person}, nil
	}
	var all []uuid.UUID
	err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT m.user_id FROM memberships m WHERE m.tenant_id = $1
			AND (m.role = 'owner' OR EXISTS (SELECT 1 FROM business_app_people b WHERE b.tenant_id = m.tenant_id AND b.user_id = m.user_id AND b.app_id = $2)) ORDER BY 1`, who.space, tenant)
		if err != nil {
			return err
		}
		all, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	})
	if who.by != uuid.Nil && slices.Contains(all, who.by) {
		return []uuid.UUID{who.by}, err
	}
	return all, err
}

// tellAppReaders has the phones of who reads a company's card say that it
// came; never what it is about, since other people see phones.
func (s *Server) tellAppReaders(ctx context.Context, tenant uuid.UUID, who appWho, title, handle string) {
	if !who.inside() {
		s.tellYou(ctx, who.person, title, "Open Taskiem to read it.", "/you/taskiem", "app:"+handle)
		return
	}
	if err := s.noticeAppReaders(ctx, tenant, who, title, "Open Taskiem to read it.", "app:"+handle); err != nil {
		s.Logger.Warn("apps: telling a business's people", "tenant", who.space, "err", err)
	}
}

func (s *Server) noticeAppReaders(ctx context.Context, tenant uuid.UUID, who appWho, title, body, group string) error {
	users, err := s.appReaders(ctx, tenant, who)
	if err != nil {
		return err
	}
	return s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
		return notices.AddTx(ctx, tx, who.space, users, notices.Notice{Kind: notices.Setup, Level: notices.Info, Title: title, Body: body, Link: "/chat?with=taskiem", Group: group})
	})
}

// --- the cards of who may not ---

// insideCard is the card for one of a business's people who cannot use an
// app there; false when they can. View not_yours, with why in Trouble:
// businesses (on You, one for businesses only), staff (the owner has not chosen them), owner (only an owner can add it),
// pin (it needs the company's PIN) or people (it is for people only).
func (a *personApp) insideCard(ctx context.Context) (appCard, bool) {
	card := newAppCard(a)
	card.View = "not_yours"
	in := appInsideOf(ctx)
	switch {
	case in == nil && !a.Added && !a.Doc.IsFor(bizapps.ForPeople):
		card.Trouble = "businesses"
	case in == nil:
		return card, false
	case a.Barred:
		card.Trouble = "staff"
	case !a.Added && !a.Doc.IsFor(bizapps.ForBusinesses):
		card.Trouble = "people"
	case !a.Added && !in.owner:
		card.Trouble = "owner"
	default:
		return card, false
	}
	return card, true
}

// pinNotTheirs puts in place of a company's PIN, and of bringing its account
// here, asked of one who may not use it there, that the owner chooses who
// can.
func (s *Server) pinNotTheirs(ctx context.Context, who appWho, c *appCard) error {
	if !who.inside() || c.View != "pin" && c.View != "link" && c.View != "code" {
		return nil
	}
	apps, err := s.personApps(ctx, who.person)
	if err != nil {
		return err
	}
	may := false
	if i := slices.IndexFunc(apps, func(a personApp) bool { return a.Handle == c.Handle }); i >= 0 {
		if err := s.tenantTx(ctx, who.space, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = $2
				AND (m.role = 'owner' OR EXISTS (SELECT 1 FROM business_app_people b WHERE b.tenant_id = $1 AND b.user_id = $2 AND b.app_id = $3 AND b.pin)))`, who.space, who.by, apps[i].Tenant).Scan(&may)
		}); err != nil {
			return err
		}
	}
	if !may {
		c.View, c.Trouble, c.State, c.Pin, c.Code, c.Turn = "not_yours", "pin", "", nil, nil, 0
	}
	return nil
}

// pinTheirs refuses what needs the company's PIN to one of a business's
// people the owner did not choose for it.
func pinTheirs(ctx context.Context, a *personApp) error {
	if in := appInsideOf(ctx); in != nil && !in.pins(a.Tenant) {
		return errAppPinOwners
	}
	return nil
}

func (c *appCard) notYoursWords() []string {
	switch c.Trouble {
	case "businesses":
		return []string{c.Name + " is for businesses only.", "Add it in your business's Taskiem chat."}
	case "people":
		return []string{c.Name + " is for people only.", "Use it on your own side, under You."}
	case "owner":
		return []string{c.Name + " isn't added here yet.", "Only the owner can add it."}
	case "pin":
		return []string{"This needs the " + c.Name + " PIN.", "The owner chooses who can use it."}
	}
	return []string{"You can't use " + c.Name + " here yet.", "The owner chooses who uses it."}
}

// waAppsInside reads "/name …" in a business's own Taskiem chat, after the
// business's own tools and pages, which keep their words. Only on Taskiem
// itself (the phone and the web) for now.
func (s *Server) waAppsInside(ctx context.Context, c *chat, text string) (bool, error) {
	if c.in.Reply != "" || c.p == nil || c.p.you || c.p.UserID == uuid.Nil || c.ch.Name() != "web" {
		return false, nil
	}
	handle, rest, slash := bizapps.ReadHandle(text)
	if !slash {
		return false, nil
	}
	ctx, err := s.insideApps(ctx, c.p)
	if err != nil {
		return true, err
	}
	a, err := s.lookForApp(ctx, c.tenant.ID, handle)
	var se customerSendErr
	switch {
	case errors.Is(err, errNoApp):
		return false, nil // said as any word nobody knows is
	case errors.As(err, &se):
		return true, c.say(ctx, s, se.msg)
	case err != nil:
		return true, err
	case a.Tenant == c.tenant.ID && !a.Added:
		return false, nil // its own
	}
	if card, no := a.insideCard(ctx); no {
		return true, s.sayApp(ctx, c, card, nil)
	}
	if !a.Added {
		card := newAppCard(a)
		if a.Status != "live" {
			return true, s.sayApp(ctx, c, s.offApp(ctx, c.tenant.ID, a, card), nil)
		}
		if _, err := s.appToAdd(ctx, a, &card); err != nil {
			return true, err
		}
		return true, s.sayApp(ctx, c, card, nil)
	}
	return true, s.waAppOpen(ctx, c, a, rest)
}

// appOwnWords are the names of the business's own tools and pages, which
// "/name" opens before any app's.
func (s *Server) appOwnWords(ctx context.Context) ([]string, error) {
	in := appInsideOf(ctx)
	if in == nil {
		return nil, nil
	}
	tools, err := s.chatToolsOf(ctx, in.space)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, t := range tools {
		out = append(out, t.Command)
	}
	err = s.tenantTx(ctx, in.space, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT name FROM pages WHERE published_version IS NOT NULL`)
		if err != nil {
			return err
		}
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		out = append(out, names...)
		return err
	})
	return out, err
}

// openMyApp is POST /v1/business/apps/{handle}/open: what an app does, in
// the chat, for one whose word opens something of the business's own.
func (s *Server) openMyApp(w http.ResponseWriter, r *http.Request) {
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	card, no := a.insideCard(r.Context())
	if !no {
		if card = newAppCard(a); a.Status != "live" {
			card = s.offApp(r.Context(), appInsideOr(r.Context()), a, card)
		} else {
			card.NotReceiving = a.Held
			card = card.pick(a, nil)
		}
	}
	s.saidApp(w, r, s.appWhoOf(r), card, nil)
}

// --- the routes ---

// insideAppRoutes are the same routes as a person's (personAppRoutes), for
// the business in scope and whoever of it is signed in.
func (s *Server) insideAppRoutes(r chi.Router) {
	in := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			p := principalFrom(r.Context())
			if p == nil || p.KeyID != uuid.Nil || p.EndUser != nil || p.Agent != nil {
				s.fail(w, r, errForbidden)
				return
			}
			ctx, err := s.insideApps(r.Context(), p)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			h(w, r.WithContext(ctx))
		}
	}
	owner := func(h http.HandlerFunc) http.HandlerFunc {
		return in(func(w http.ResponseWriter, r *http.Request) {
			if !appInsideOf(r.Context()).owner {
				s.personFail(w, r, errAppOwners)
				return
			}
			h(w, r)
		})
	}
	r.Get("/business/apps", in(s.listMyApps))
	r.Post("/business/apps", owner(s.addMyApp))
	r.Get("/business/apps/find", in(s.findMyApp))
	r.Get("/business/apps/{handle}", in(s.getMyApp))
	r.Patch("/business/apps/{handle}", owner(s.patchMyApp))
	r.Delete("/business/apps/{handle}", owner(s.removeMyApp))
	r.Get("/business/apps/{handle}/people", owner(s.appPeople))
	r.Put("/business/apps/{handle}/people", owner(s.putAppPeople))
	r.Post("/business/apps/{handle}/ask-owner", in(s.askAppOwner))
	r.Post("/business/apps/{handle}/report", in(s.reportMyApp))
	r.Get("/business/apps/{handle}/home", in(s.homeOfMyApp))
	r.Post("/business/apps/{handle}/open", in(s.openMyApp))
	r.Get("/business/apps/{handle}/sent", in(s.sentToMyApp))
	r.Post("/business/apps/{handle}/link", in(s.linkMyApp))
	r.Post("/business/apps/{handle}/commands/{command}", in(s.askMyApp))
	r.Post("/business/apps/{handle}/commands/{command}/choices/{field}", in(s.appChoices))
	r.Post("/business/app-requests/{id}/confirm", in(s.confirmAppRequest))
	r.Post("/business/app-requests/{id}/open", in(s.openAppRequest))
	r.Post("/business/app-requests/{id}/cancel", in(s.cancelAppRequest))
	r.Post("/business/app-requests/{id}/answer", in(s.answerAppRequest))
	r.Post("/business/app-requests/{id}/pin", in(s.pinAppRequest))
	r.Post("/business/app-requests/{id}/code", in(s.codeAppRequest))
	r.Post("/business/app-requests/{id}/say", in(s.sayAppRequest))
	r.With(s.need(PermMoneyPay)).Post("/business/app-payments/{id}/pay", in(s.preparePayInside))
	r.Post("/business/app-payments/{id}/ask-owner", in(s.askOwnerToPay))
	r.Get("/business/app-agreements", in(s.myAgreements))
	r.Get("/business/app-agreements/{id}", in(s.oneAgreement))
	r.Post("/business/app-agreements/{id}/agree", owner(s.agreeAgreement))
	r.Post("/business/app-agreements/{id}/decline", in(s.declineAgreement))
	r.Post("/business/app-agreements/{id}/stop", owner(s.stopAgreement))
	r.Post("/business/app-agreements/{id}/price", owner(s.priceAgreement))
	r.Post("/business/app-agreements/{id}/fingerprint", owner(s.agreementChallenge))
	r.Post("/business/app-agreements/{id}/ask-owner", in(s.askOwnerToAgree))
	r.Post("/business/app-agreement-payments/{id}/skip", owner(s.skipRepeat))
	r.Post("/business/app-agreement-payments/{id}/unskip", owner(s.unskipRepeat))
	r.Post("/business/app-buttons/{token}", in(s.pressAppButton))
	r.Get("/business/app-photos/{token}", in(s.appPhoto))
}

// appPersonIn is one of the business's people, and whether they use an app.
type appPersonIn struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Role  string    `json:"role"`
	Owner bool      `json:"owner"`
	Uses  bool      `json:"uses"`
	Pin   bool      `json:"pin"`
}

func (s *Server) appPeopleOf(ctx context.Context, business, app uuid.UUID) ([]appPersonIn, error) {
	out := []appPersonIn{}
	err := s.tenantTx(ctx, business, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT u.id, u.name, min(m.role) AS role, bool_or(m.role = 'owner'), bool_or(m.role = 'owner') OR b.user_id IS NOT NULL, bool_or(m.role = 'owner') OR COALESCE(b.pin, false)
			FROM memberships m JOIN users u ON u.id = m.user_id LEFT JOIN business_app_people b ON b.tenant_id = m.tenant_id AND b.user_id = m.user_id AND b.app_id = $2
			WHERE m.tenant_id = $1 GROUP BY u.id, u.name, b.user_id, b.pin ORDER BY bool_or(m.role = 'owner') DESC, lower(u.name), u.id`, business, app)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[appPersonIn])
		return err
	})
	return out, err
}

// appToSee is an app by its word, added here or not.
func (s *Server) appToSee(r *http.Request) (*personApp, error) {
	a, err := s.myAppOf(r)
	if errors.Is(err, errAppNotAdded) {
		a, err = s.lookForApp(r.Context(), appInsideOr(r.Context()), strings.ToLower(chi.URLParam(r, "handle")))
	}
	return a, err
}

// appPeople is GET /v1/business/apps/{handle}/people: who of the business
// may use it, for an owner; before it is added too, to choose from.
func (s *Server) appPeople(w http.ResponseWriter, r *http.Request) {
	a, err := s.appToSee(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	people, err := s.appPeopleOf(r.Context(), appInsideOr(r.Context()), a.Tenant)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"people": people, "asks_pin": a.Doc.Pin != nil})
}

// appPersonOn is one of the business's people an owner lets use an app.
type appPersonOn struct {
	ID  uuid.UUID `json:"id"`
	Pin bool      `json:"pin"`
}

const maxAppPeople = 1000

// goodAppPeopleTx refuses a list of people that is not all of the business.
func goodAppPeopleTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, people []appPersonOn) error {
	if len(people) > maxAppPeople {
		return customerSendErr{http.StatusUnprocessableEntity, "That is too many people."}
	}
	ids := make([]uuid.UUID, 0, len(people))
	for _, x := range people {
		ids = append(ids, x.ID)
	}
	var gone bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM unnest($2::uuid[]) x(id) WHERE NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = x.id))`, business, ids).Scan(&gone); err != nil {
		return err
	}
	if gone {
		return customerSendErr{http.StatusConflict, "Someone in the list is no longer in the business. Look at it again."}
	}
	return nil
}

// keepAppPeopleTx makes people who uses an app, and nobody else: only those
// of the business, its owners left out since they always may.
func keepAppPeopleTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, a *personApp, people []appPersonOn, by string) error {
	if err := goodAppPeopleTx(ctx, tx, business, people); err != nil {
		return err
	}
	ids, pins := []uuid.UUID{}, []bool{}
	for _, x := range people {
		if !slices.Contains(ids, x.ID) {
			ids, pins = append(ids, x.ID), append(pins, x.Pin && a.Doc.Pin != nil)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM business_app_people WHERE tenant_id = $1 AND app_id = $2 AND user_id <> ALL ($3)`, business, a.Tenant, ids); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO business_app_people (tenant_id, app_id, user_id, pin, added_by)
		SELECT $1, $2, x.id, x.pin, $5 FROM unnest($3::uuid[], $4::bool[]) AS x(id, pin)
		 WHERE NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = x.id AND m.role = 'owner')
		ON CONFLICT (tenant_id, app_id, user_id) DO UPDATE SET pin = EXCLUDED.pin`, business, a.Tenant, ids, pins, by); err != nil {
		return err
	}
	return nil
}

// putAppPeople is PUT /v1/business/apps/{handle}/people {people}.
func (s *Server) putAppPeople(w http.ResponseWriter, r *http.Request) {
	ctx, p := r.Context(), principalFrom(r.Context())
	var req struct {
		People []appPersonOn `json:"people"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	a, err := s.myAppOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := keepAppPeopleTx(ctx, tx, p.TenantID, a, req.People, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "app.people", a.Handle, map[string]any{"people": len(req.People)})
	}); err != nil {
		s.personFail(w, r, err)
		return
	}
	people, err := s.appPeopleOf(ctx, p.TenantID, a.Tenant)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"people": people, "asks_pin": a.Doc.Pin != nil})
}

// askAppOwner is POST /v1/business/apps/{handle}/ask-owner: one of the
// business's people asks its owners to let them use an app, or to add it.
func (s *Server) askAppOwner(w http.ResponseWriter, r *http.Request) {
	ctx, in := r.Context(), appInsideOf(r.Context())
	a, err := s.appToSee(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	if !a.Added && !a.Doc.IsFor(bizapps.ForBusinesses) {
		s.personFail(w, r, a.notForMe(in.space))
		return
	}
	if !s.limiter("app-ask-owner:"+in.user.String()+"/"+a.Tenant.String(), 6*time.Hour, 2).Allow() {
		s.personFail(w, r, customerSendErr{http.StatusTooManyRequests, "The owner was asked already."})
		return
	}
	_, name, err := s.appKnownAs(ctx, in.space, in.user)
	if err == nil {
		group := "app-ask:" + in.user.String() + ":" + a.Handle
		title, body, link := fmt.Sprintf("%s asks to use %s", cmp.Or(name, "Someone"), a.Doc.Name), "Choose who uses it under Apps.", "/apps/"+a.Handle
		if !a.Added {
			body = "It is not added yet. Look at what it does before you add it."
			link, group = "/a/"+a.Handle, group+":add"
		}
		err = s.tx(r, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1 AND role = 'owner'`, in.space)
			if err != nil {
				return err
			}
			owners, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			if err != nil {
				return err
			}
			return notices.AddTx(ctx, tx, in.space, owners, notices.Notice{Kind: notices.Setup, Level: notices.Info, Title: title, Body: body, Link: link, Group: group})
		})
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// appTenantOf is the company of an app the customer added, by its word.
func (s *Server) appTenantOf(ctx context.Context, person uuid.UUID, handle string) (uuid.UUID, error) {
	a, err := s.addedApp(ctx, person, handle)
	if err != nil {
		return uuid.Nil, err
	}
	return a.Tenant, nil
}

// appToAdd makes card the one that offers to add a, with what its company
// would be told the business is called.
func (s *Server) appToAdd(ctx context.Context, a *personApp, card *appCard) (appOut, error) {
	o := a.out()
	if in := appInsideOf(ctx); in != nil {
		known, _, err := s.appKnownAs(ctx, in.space, in.user)
		if err != nil {
			return o, err
		}
		o.Known = known
	}
	card.View, card.App = "add", &o
	return o, nil
}
