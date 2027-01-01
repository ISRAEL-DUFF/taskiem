package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/desk"
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The order desk of the E-commerce area (docs/spec/ecommerce.md §5,
// decision 0075), phase E0: the orders given to a person and their answer,
// a manager's view and hand, and the switch that puts an order form on the
// desk. A sales person sees their own orders only; another's reads as not
// found.

const (
	PermDeskWork   = access.DeskWork
	PermDeskManage = access.DeskManage
	// PermDesk is the desk's pages: those who work it or manage it.
	PermDesk = access.DeskWork + "|" + access.DeskManage
)

// deskTemplate is the workflow an order form on the desk starts.
const deskTemplate = "ecommerce-order"

// salesRoutes are what a sales person's session (the Sales person role's
// desk.work and nothing else) may call besides the desk's own routes: who
// it is, signing out, and linking their own WhatsApp or Telegram. Everything else is refused, centrally in
// authenticate, not only hidden (docs/spec/ecommerce.md §12.3).
var salesRoutes = map[string]bool{"GET /v1/me": true, "POST /v1/auth/logout": true,
	// Their own chat, where an order's card reaches them (desk_work.go).
	"GET /v1/me/whatsapp": true, "POST /v1/me/whatsapp": true, "POST /v1/me/whatsapp/verify": true, "DELETE /v1/me/whatsapp": true,
	"GET /v1/me/telegram": true, "POST /v1/me/telegram": true, "DELETE /v1/me/telegram": true}

// deskPrefix is the desk's routes; each still asks for its own permission.
const deskPrefix = "/v1/desk/"

// ownPayAllowed is one's own pay: a sales person is paid here too (My pay:
// their salary account and payslips, each only the asker's own;
// payroll_team.go, payroll_payment.go). The gate has none: its phone is
// shared by whoever is at the gate.
func ownPayAllowed(method, path string) bool {
	return path == "/v1/payroll/me" || strings.HasPrefix(path, "/v1/payroll/me/") || method == http.MethodGet && path == "/v1/payroll/banks"
}

func salesAllowed(method, path string) bool {
	return salesRoutes[method+" "+strings.TrimSuffix(path, "/")] || strings.HasPrefix(path, deskPrefix) || ownPayAllowed(method, path)
}

// confined are the sessions that hold one screen and nothing else: the
// gate at a school, a sales person at the desk. A session of one of them
// is refused every route its list does not allow (authenticate).
var confined = []struct {
	only    func(map[string]bool) bool
	allowed func(method, path string) bool
	// key is set true in the refusal and in /v1/me, so a client shows the
	// one screen.
	key, sentence string
}{
	{access.GateOnly, gateAllowed, "gate_only", "the gate role sees the gate screen only"},
	{access.SalesOnly, salesAllowed, "sales_only", "a sales person sees the order desk only"},
}

// deskManagerRole is the custom role offered when the area is turned on,
// as Bursar is for Schools.
var deskManagerRole = struct {
	Name, Description string
	Permissions       []string
}{access.DeskManager, "Runs the order desk: every order on it, who it is given to, and the orders themselves", access.DeskManagerPermissions}

// EnsureDeskManagerRole adds the Desk manager custom role to a tenant, in
// tx (the tenant's scope), unless a role or membership has its name
// already; it reports whether it was added.
func EnsureDeskManagerRole(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) (bool, error) {
	var taken bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM roles WHERE name = $1) OR EXISTS (SELECT 1 FROM memberships WHERE role = $1)`, deskManagerRole.Name).Scan(&taken); err != nil || taken {
		return false, err
	}
	_, err := tx.Exec(ctx, `INSERT INTO roles (tenant_id, name, description, permissions, created_by) VALUES ($1, $2, $3, $4, $5)`,
		tenant, deskManagerRole.Name, deskManagerRole.Description, deskManagerRole.Permissions, by)
	return err == nil, err
}

// deskManagerOffered adds the Desk manager role when the owner asked for
// it, turning E-commerce on or later. It comes with the area on every plan:
// custom roles (billing.FeatureCustomRoles) are for making one's own.
func (s *Server) deskManagerOffered(r *http.Request, tx pgx.Tx, p *Principal) error {
	added, err := EnsureDeskManagerRole(r.Context(), tx, p.TenantID, p.Actor())
	if err != nil || !added {
		return err
	}
	return auditTx(r, tx, "role.put", deskManagerRole.Name, map[string]any{"permissions": deskManagerRole.Permissions, "before": nil, "template": "ecommerce"})
}

// deskRoutes mounts /v1/desk inside the authenticated group. The area's
// switch refuses all of it while E-commerce is off (areas.go).
func (s *Server) deskRoutes(r chi.Router) {
	work, manage := s.need(PermDesk), s.need(PermDeskManage)
	r.With(work).Get("/desk/orders", s.listDeskOrders)
	r.With(work).Get("/desk/briefing", s.getDeskBriefing)
	r.With(work).Put("/desk/briefing", s.putDeskBriefing)
	r.With(work).Get("/desk/orders/{reference}", s.getDeskOrder)
	r.With(work, s.tenantWide).Post("/desk/orders/{reference}/answer", s.answerDeskOrder)
	r.With(manage, s.tenantWide).Post("/desk/orders/{reference}/give", s.giveDeskOrder)
	r.With(work, s.tenantWide).Post("/desk/orders/{reference}/delivery", s.deskOrderDelivery)
	r.With(manage, s.tenantWide).Post("/desk/orders/{reference}/release", s.releaseDeskOrder)
	r.With(manage, s.tenantWide).Post("/desk/orders/{reference}/block", s.blockDeskOrder)
	r.With(manage).Get("/desk/blocked", s.listDeskBlocked)
	r.With(manage, s.tenantWide).Post("/desk/blocked", s.blockDeskPhone)
	r.With(manage, s.tenantWide).Delete("/desk/blocked/{id}", s.unblockDeskPhone)
	r.With(manage).Get("/desk/agents", s.listDeskAgents)
	r.With(manage, s.tenantWide).Post("/desk/agents/sendings", s.sendAgentStock)
	r.With(manage, s.tenantWide).Post("/desk/agents/sendings/{id}/arrived", s.arriveAgentStock)
	r.With(manage, s.tenantWide).Post("/desk/agents/{rider}/return", s.agentStockChange("return"))
	r.With(manage, s.tenantWide).Post("/desk/agents/{rider}/count", s.agentStockChange("count"))
	r.With(manage, s.tenantWide).Patch("/desk/agents/{rider}", s.patchAgent)
	r.With(manage).Get("/desk/agents/{rider}/statement", s.agentStatement)
	r.With(manage, s.tenantWide).Post("/desk/agents/{rider}/statement/send", s.sendAgentStatement)
	r.With(manage, s.tenantWide).Post("/desk/agents/{rider}/remit", s.remitAgent)
	r.With(manage, s.tenantWide).Put("/desk/agents/late-cash", s.putAgentsLateCash)
	s.deskProfitRoutes(r)
	s.deskInboundRoutes(r)
	r.With(manage).Get("/desk/people", s.listDeskPeople)
	r.With(s.need(PermStorefrontManage)).Get("/desk/forms", s.listDeskForms)
	r.With(s.need(PermStorefrontManage), s.need(PermWorkflowEdit), s.need(PermWorkflowPublish), s.tenantWide).Post("/desk/forms", s.useDesk)
	r.With(manage, s.need(PermStorefrontManage), s.tenantWide).Put("/desk/forms/more", s.putDeskFormMore)
}

func deskErr(err error) error {
	switch {
	case errors.Is(err, desk.ErrNoOrder):
		return pgx.ErrNoRows
	case errors.Is(err, desk.ErrAnswered):
		return fmt.Errorf("%w: the order was answered already", errConflict)
	case errors.Is(err, desk.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "desk: invalid: "))
	}
	return err
}

// listDeskOrders is GET /v1/desk/orders: the orders given to the caller,
// or everyone's for a manager (their own alone with ?mine=true), newest
// first; ?state=new, confirmed or cancelled. No buyer's details.
func (s *Server) listDeskOrders(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	f := desk.Filter{State: r.URL.Query().Get("state")}
	// ?waiting=true: the orders put aside to call back; false: to call now.
	switch r.URL.Query().Get("waiting") {
	case "true":
		t := true
		f.State, f.Waiting = desk.StateNew, &t
	case "false":
		t := false
		f.State, f.Waiting = desk.StateNew, &t
	}
	// ?only=held: the orders held for a manager; failed: deliveries that
	// could not be made, to try again or close.
	f.Only = r.URL.Query().Get("only")
	if f.Only != "" && f.Only != "held" && f.Only != "failed" {
		s.fail(w, r, fmt.Errorf("%w: only is held or failed", errBadRequest))
		return
	}
	manages := p.Can(PermDeskManage)
	if !manages || r.URL.Query().Get("mine") == "true" {
		f.Holder = &p.UserID
	}
	var list []desk.Entry
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		list, err = desk.ListTx(r.Context(), tx, p.TenantID, f)
		return err
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	if list == nil {
		list = []desk.Entry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"orders": list, "manages": manages, "reasons": desk.Reasons})
}

// deskBuyer is the buyer's details as the person who holds the order
// needs them to call and to send the goods.
type deskBuyer struct {
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email,omitempty"`
	Address  string `json:"address,omitempty"`
	Landmark string `json:"landmark,omitempty"`
	// Message is what they wrote on the form.
	Message string `json:"message,omitempty"`
}

// getDeskOrder is GET /v1/desk/orders/{reference}: one order the caller
// holds (any, for a manager), with the buyer's details. Opening them is
// recorded once per person and order, and audited then.
func (s *Server) getDeskOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if s.Orders == nil || p.UserID == uuid.Nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	ref := chi.URLParam(r, "reference")
	var e desk.Entry
	var buyer deskBuyer
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if e, err = desk.ForTx(r.Context(), tx, p.TenantID, ref, p.UserID, p.Can(PermDeskManage)); err != nil {
			return err
		}
		o, err := s.Orders.GetOrder(r.Context(), tx, p.TenantID, e.Reference)
		if err != nil {
			if errors.Is(err, storefront.ErrNoOrder) {
				return desk.ErrNoOrder
			}
			return err
		}
		buyer = deskBuyer{Name: o.Customer.Name, Phone: o.Customer.Phone, Email: o.Customer.Email, Address: o.Customer.Address, Landmark: o.Customer.Landmark, Message: o.Customer.Message}
		first, err := desk.OpenedTx(r.Context(), tx, p.TenantID, e, p.UserID)
		if err != nil || !first {
			return err
		}
		return auditTx(r, tx, "desk.details", "storefront_order:"+e.Reference, nil)
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": e, "buyer": buyer})
}

// answerDeskOrder is POST /v1/desk/orders/{reference}/answer: the
// caller's answer, confirmed or cancelled (with a reason), to an order
// they hold, or any for a manager. The order's workflow is told once the
// answer is kept. The same answer sent again tells it again, so an answer
// kept while the telling failed is not lost.
func (s *Server) answerDeskOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Answer string `json:"answer"`
		Reason string `json:"reason"`
		// Day is the day the buyer wants it, for not_now: YYYY-MM-DD.
		Day string `json:"day"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var day *time.Time
	if in.Day != "" {
		d, err := time.ParseInLocation("2006-01-02", in.Day, lagosTZ)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: day is a date, as 2026-12-24", errBadRequest))
			return
		}
		day = &d
	}
	via := "web"
	if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		via = "app"
	}
	said, err := s.deskAnswer(r.Context(), p, chi.URLParam(r, "reference"), in.Answer, in.Reason, day, via, clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": said.Entry, "lapsed": said.Lapsed, "buyer_not_told": said.NotTold})
}

// giveDeskOrder is POST /v1/desk/orders/{reference}/give: a manager gives
// an unanswered order to a person ({"to": their id}) or takes it back to
// nobody ({"to": null}).
func (s *Server) giveDeskOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		To *uuid.UUID `json:"to"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var e desk.Entry
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if e, err = desk.PassTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "reference"), in.To, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.given", "storefront_order:"+e.Reference, map[string]any{"to": in.To})
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": e})
}

// listDeskPeople is GET /v1/desk/people: the sales people the desk gives
// orders to by rotation, each with how many unanswered orders they hold.
func (s *Server) listDeskPeople(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var people []desk.Person
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		people, err = desk.PeopleTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if people == nil {
		people = []desk.Person{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"people": people})
}

// deskForm is an order form and whether its orders go to the desk.
type deskForm struct {
	// ActionID is nil for the home page's own order form.
	ActionID *uuid.UUID `json:"action_id"`
	Front    string     `json:"front"`
	Label    string     `json:"label"`
	OnDesk   bool       `json:"on_desk"`
	// Workflow is the workflow the form starts now, when it has one.
	WorkflowID *uuid.UUID `json:"workflow_id"`
	// More on the form (E6): the front whose items an extra is chosen
	// from, the extra it offers, whether it takes codes, and what paying
	// on delivery pays when ordering (which needs PayOnDelivery).
	FrontID        *uuid.UUID             `json:"front_id"`
	Extra          *storefront.ExtraOffer `json:"extra"`
	Codes          bool                   `json:"codes"`
	CommitmentKobo int64                  `json:"commitment_kobo"`
	PayOnDelivery  bool                   `json:"pay_on_delivery"`
	// Packages is whether it sells in packages: the extra shows under
	// them, and on no other form.
	Packages bool `json:"packages"`
}

// sellsPackagesTx reports whether an order form sells in packages.
func sellsPackagesTx(ctx context.Context, tx pgx.Tx, a storefront.Action) (bool, error) {
	if a.ID == nil {
		return false, nil
	}
	var form []byte
	if err := tx.QueryRow(ctx, `SELECT form FROM storefront_actions WHERE id = $1`, *a.ID).Scan(&form); err != nil {
		return false, err
	}
	return storefront.HasWidget(storefront.EffectiveForm(form, a.Kind), "packages"), nil
}

// deskFormsTx lists the business's order forms.
func deskFormsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]deskForm, error) {
	actions, err := storefront.Actions(ctx, tx, tenant)
	if errors.Is(err, storefront.ErrNotFound) {
		return []deskForm{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []deskForm{}
	for _, a := range actions {
		if a.Kind != "order" {
			continue
		}
		f := deskForm{Label: a.Label, Extra: a.Options.Extra, Codes: a.Options.Codes, CommitmentKobo: a.Options.CommitmentKobo, PayOnDelivery: a.Options.PayOnDelivery}
		if f.Packages, err = sellsPackagesTx(ctx, tx, a); err != nil {
			return nil, err
		}
		var tpl string
		if a.Builtin {
			f.WorkflowID, tpl, _, err = orderWorkflowNamedTx(ctx, tx)
		} else if a.ID != nil {
			f.ActionID = a.ID
			f.WorkflowID, tpl, _, err = actionWorkflowNamedTx(ctx, tx, *a.ID)
		} else {
			continue
		}
		if err != nil {
			return nil, err
		}
		if f.ActionID != nil {
			if err := tx.QueryRow(ctx, `SELECT f.name, f.id FROM storefront_actions a JOIN storefront_fronts f ON f.id = a.front_id WHERE a.id = $1`, *f.ActionID).Scan(&f.Front, &f.FrontID); err != nil {
				return nil, err
			}
		} else if err := tx.QueryRow(ctx, `SELECT id FROM storefront_fronts WHERE tenant_id = $1 AND slug = '' LIMIT 1`, tenant).Scan(&f.FrontID); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		f.OnDesk = tpl == deskTemplate
		out = append(out, f)
	}
	return out, nil
}

// listDeskForms is GET /v1/desk/forms.
func (s *Server) listDeskForms(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var forms []deskForm
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		forms, err = deskFormsTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, storefrontErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"forms": forms})
}

// deskReplaces are the templates an order form's workflow may be made
// from and still be replaced without asking: Taskiem's own order
// workflows. One the business wrote or changed needs replace.
var deskReplaces = map[string]bool{"storefront-order": true, oneProductTemplate: true, dispatchOrdersTemplate: true}

// useDeskTx makes an order form's workflow from ecommerce-order and
// publishes it in place of the one it starts now, so its orders go to the
// desk. action names a front's order action, or nil for the home page's
// order form.
func (s *Server) useDeskTx(ctx context.Context, tx pgx.Tx, p *Principal, action *uuid.UUID, replace bool, audit func(action, target string, detail map[string]any) error) (deskForm, error) {
	if on, err := areas.Enabled(ctx, tx, p.TenantID, areas.Ecommerce); err != nil {
		return deskForm{}, err
	} else if !on {
		return deskForm{}, areas.ErrOff
	}
	forms, err := deskFormsTx(ctx, tx, p.TenantID)
	if err != nil {
		return deskForm{}, err
	}
	var form *deskForm
	for i := range forms {
		if action == nil && forms[i].ActionID == nil || action != nil && forms[i].ActionID != nil && *forms[i].ActionID == *action {
			form = &forms[i]
		}
	}
	if form == nil {
		return deskForm{}, fmt.Errorf("%w: that is not an order form of yours", errConflict)
	}
	if form.OnDesk {
		return *form, nil
	}
	var old *uuid.UUID
	var tplID, oldName string
	if action == nil {
		old, tplID, oldName, err = orderWorkflowNamedTx(ctx, tx)
	} else {
		old, tplID, oldName, err = actionWorkflowNamedTx(ctx, tx, *action)
	}
	if err != nil {
		return deskForm{}, err
	}
	if old != nil && !deskReplaces[tplID] && !replace {
		return deskForm{}, replacesWorkflow{name: oldName, what: "putting it on the order desk"}
	}
	wf, err := s.swapOrderWorkflowTx(ctx, tx, p, action, old, orderSwap{template: deskTemplate, name: "Orders from the desk", suffix: "orders from the desk",
		via: "desk", what: "the order desk", fourEyes: "with four-eyes publishing, add the Orders confirmed by your sales people template from Templates and have a second person publish it"}, audit)
	if err != nil {
		return deskForm{}, err
	}
	form.OnDesk, form.WorkflowID = true, &wf
	return *form, audit("desk.form_on", wf.String(), map[string]any{"action": action, "replaced": old != nil})
}

// useDesk is POST /v1/desk/forms: {"action_id": a front's order action,
// or null for the home page's order form, "replace": take a workflow the
// business made itself out of use}.
func (s *Server) useDesk(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ActionID *uuid.UUID `json:"action_id"`
		Replace  bool       `json:"replace"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var out deskForm
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.useDeskTx(r.Context(), tx, p, in.ActionID, in.Replace, func(action, target string, detail map[string]any) error {
			return auditTx(r, tx, action, target, detail)
		})
		return err
	}); err != nil {
		var rw replacesWorkflow
		if errors.As(err, &rw) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": rw.Error() + ". Send replace to go ahead.", "code": "replaces_workflow", "workflow": rw.name})
			return
		}
		if errors.Is(err, areas.ErrOff) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": areaOffSentence(areas.Ecommerce), "area_off": string(areas.Ecommerce)})
			return
		}
		s.fail(w, r, storefrontErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// deskOrderDelivery is POST /v1/desk/orders/{reference}/delivery: for an
// order whose delivery could not be made, {"action": "try_again"} offers
// it to a rider again (with "day", on that morning), {"action": "close"}
// cancels the order. By its sales person or a manager.
func (s *Server) deskOrderDelivery(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Action string `json:"action"`
		Day    string `json:"day"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var day *time.Time
	if in.Day != "" {
		d, err := time.ParseInLocation("2006-01-02", in.Day, lagosTZ)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: day is a date, as 2026-12-24", errBadRequest))
			return
		}
		day = &d
	}
	e, err := s.deskDelivery(r.Context(), principalFrom(r.Context()), chi.URLParam(r, "reference"), in.Action, day, "web", clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": e})
}

// releaseDeskOrder is POST /v1/desk/orders/{reference}/release: a manager
// lets a held order through; a blocked one is then given to a sales
// person.
func (s *Server) releaseDeskOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var e desk.Entry
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if e, err = desk.ReleaseTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "reference"), p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.released", "storefront_order:"+e.Reference, map[string]any{"hold": e.Hold})
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": e})
}

// blockDeskOrder is POST /v1/desk/orders/{reference}/block: a manager
// adds the order's phone to the business's blocked list. The list keeps
// the phone's keyed hash and the order it was blocked from, never the
// number.
func (s *Server) blockDeskOrder(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Note string `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var e desk.Entry
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if e, err = desk.BlockOrderTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "reference"), in.Note, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.blocked", "storefront_order:"+e.Reference, nil)
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": e})
}

// listDeskBlocked is GET /v1/desk/blocked: the blocked list, without
// numbers.
func (s *Server) listDeskBlocked(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var list []desk.Blocked
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		list, err = desk.BlockedTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if list == nil {
		list = []desk.Blocked{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"blocked": list})
}

// blockDeskPhone is POST /v1/desk/blocked: {"phone", "note"} adds a
// number to the blocked list. The number is hashed and not kept.
func (s *Server) blockDeskPhone(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		Phone string `json:"phone"`
		Note  string `json:"note"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.PhoneIndex.Ready() {
		s.fail(w, r, fmt.Errorf("%w: numbers cannot be blocked on this server yet", errConflict))
		return
	}
	e164, ok := s.PhoneIndex.Normalise(in.Phone)
	if !ok {
		s.fail(w, r, fmt.Errorf("%w: that is not a phone number", errBadRequest))
		return
	}
	var already bool
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		if already, err = desk.BlockHashTx(r.Context(), tx, p.TenantID, s.PhoneIndex.Hash(e164), "", in.Note, p.Actor()); err != nil || already {
			return err
		}
		return auditTx(r, tx, "desk.blocked", "phone", nil)
	}); err != nil {
		s.fail(w, r, deskErr(err))
		return
	}
	// already: it was on the list, so no new entry shows.
	writeJSON(w, http.StatusOK, map[string]any{"blocked": true, "already": already})
}

// unblockDeskPhone is DELETE /v1/desk/blocked/{id}.
func (s *Server) unblockDeskPhone(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		ok, err := desk.UnblockTx(r.Context(), tx, p.TenantID, id)
		if err != nil {
			return err
		}
		if !ok {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "desk.unblocked", id.String(), nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putDeskFormMore is PUT /v1/desk/forms/more {"action_id", "extra",
// "codes", "commitment_kobo"}: more on an order form (docs/ecommerce.md):
// the one extra it offers under its packages, whether it asks for a
// discount code, and what a buyer paying on delivery pays when ordering.
// The form's other settings are left as they are; a published page is
// published again so buyers see it.
func (s *Server) putDeskFormMore(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		ActionID       *uuid.UUID             `json:"action_id"`
		Extra          *storefront.ExtraOffer `json:"extra"`
		Codes          bool                   `json:"codes"`
		CommitmentKobo int64                  `json:"commitment_kobo"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var forms []deskForm
	if err := s.tx(r, func(tx pgx.Tx) error {
		if on, err := areas.Enabled(r.Context(), tx, p.TenantID, areas.Ecommerce); err != nil {
			return err
		} else if !on {
			return areas.ErrOff
		}
		actions, err := storefront.Actions(r.Context(), tx, p.TenantID)
		if err != nil {
			return storefrontErr(err)
		}
		var was *storefront.Action
		for i, a := range actions {
			if a.Kind != "order" {
				continue
			}
			if in.ActionID == nil && a.Builtin || in.ActionID != nil && a.ID != nil && *a.ID == *in.ActionID {
				was = &actions[i]
			}
		}
		if was == nil {
			return fmt.Errorf("%w: that is not an order form of yours", errConflict)
		}
		if packs, err := sellsPackagesTx(r.Context(), tx, *was); err != nil {
			return err
		} else if in.Extra != nil && was.Options.Extra == nil && !packs {
			return fmt.Errorf("%w: the extra shows under a form's packages, and this form has none, so buyers would not see it. Use it on a form that sells in packages", errBadRequest)
		}
		if in.CommitmentKobo > 0 {
			if !was.Options.PayOnDelivery {
				return fmt.Errorf("%w: a commitment fee is for a form whose buyers may pay at the door; turn that on for the form first", errBadRequest)
			}
			// It takes money when ordering: a verified business on a plan
			// with that, as payment when ordering is.
			v, err := verificationOf(r.Context(), tx, p.TenantID)
			if err != nil {
				return err
			}
			if err := s.payOnOrderAllowed(r.Context(), p.TenantID, v); err != nil {
				return storefrontErr(err)
			}
			// With no way to take it, every order that pays at the door
			// would be cancelled as it comes.
			if s.Orders != nil && s.Orders.TakesMoney != nil {
				if takes, err := s.Orders.TakesMoney(r.Context(), tx, was.Options.Connection); err != nil {
					return err
				} else if !takes {
					return fmt.Errorf("%w: a commitment fee is paid online, and you have no way to take that yet: connect Paystack, or set up your Taskiem wallet to receive money, first", errConflict)
				}
			}
		}
		next := storefront.Action{Kind: was.Kind, Enabled: was.Enabled, Label: was.Label, Payment: was.Payment, Options: was.Options}
		if !was.Builtin {
			next.ID, next.Kind = was.ID, ""
		}
		next.Options.Extra, next.Options.Codes, next.Options.CommitmentKobo = in.Extra, in.Codes, in.CommitmentKobo
		if _, err := storefront.SaveAction(r.Context(), tx, p.TenantID, next); err != nil {
			return storefrontErr(err)
		}
		sf, err := storefront.Get(r.Context(), tx, p.TenantID)
		if err != nil {
			return storefrontErr(err)
		}
		if sf.PublishedVersion > 0 {
			if _, err := s.publishGated(r.Context(), tx, p.TenantID, p.Actor()); err != nil {
				return storefrontErr(err)
			}
		}
		if forms, err = deskFormsTx(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.form_more", was.Label, map[string]any{"extra": in.Extra != nil, "codes": in.Codes, "commitment_kobo": in.CommitmentKobo})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"forms": forms})
}

// getDeskBriefing is GET /v1/desk/briefing: whether the caller is sent the
// desk's morning summary on the chat they linked.
func (s *Server) getDeskBriefing(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil {
		s.fail(w, r, fmt.Errorf("%w: the morning summary is sent to a person, not a key", errForbidden))
		return
	}
	var off bool
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		off, err = moneydigest.TurnedOff(r.Context(), tx, p.UserID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"on": !off})
}

// putDeskBriefing is PUT /v1/desk/briefing {"on"}: the caller's own switch
// for the morning summary. It is the daily summary's switch of Settings,
// Notifications, for those who cannot open that page.
func (s *Server) putDeskBriefing(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var in struct {
		On *bool `json:"on"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if p.UserID == uuid.Nil || in.On == nil {
		s.fail(w, r, fmt.Errorf("%w: a person says on, true or false", errBadRequest))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO notification_settings (tenant_id, user_id, kind, chat, email) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (tenant_id, user_id, kind) DO UPDATE SET chat = EXCLUDED.chat, updated_at = now()`, p.TenantID, p.UserID, notices.GroupMoney, *in.On, notices.MoneyDefault(slices.Contains(p.Roles, "owner")).Email); err != nil {
			return err
		}
		return auditTx(r, tx, "desk.briefing_set", "", map[string]any{"on": *in.On})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"on": *in.On})
}
