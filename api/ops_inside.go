package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Looking inside one part of a business, when its owner says yes (decision
// 0084, docs/operator-console.md#look-inside). It is asked for here and
// answered in support_access.go. Every page of it checks that the yes still
// stands and writes what was opened in the business's own log, in the same
// transaction that reads it; nothing here changes anything of the
// business's. Secrets and full account numbers never leave (pii.HideSecrets),
// and a school is never opened: its children's names are everywhere in it.

func (s *Server) opsInsideRoutes(r chi.Router) {
	r.Get("/tenants/{id}/access", s.opsAccess)
	r.Post("/tenants/{id}/access", s.opsAccessAsk)
	r.Post("/tenants/{id}/access/{access}/end", s.opsAccessEnd)
	r.Get("/tenants/{id}/inside/{part}", s.opsInsideList)
	r.Get("/tenants/{id}/inside/{part}/{item}", s.opsInsideItem)
}

const (
	accessFor = 24 * time.Hour
	// accessAsksPerDay is how often a business is asked, by all the staff.
	accessAsksPerDay = 5
	insideShown      = 50
)

// insideParts are the parts there are, as migration 02090 has them.
var insideParts = map[string]bool{"orders": true, "messages": true, "money": true, "workflows": true}

// accessView is one request to look inside, as staff and owners see it.
type accessView struct {
	ID         uuid.UUID  `json:"id"`
	OperatorID uuid.UUID  `json:"-"`
	By         string     `json:"by"`
	Part       string     `json:"part"`
	Reason     string     `json:"reason"`
	State      string     `json:"state"` // asked, open, refused, ended, withdrawn or lapsed
	AskedAt    time.Time  `json:"asked_at"`
	LapsesAt   time.Time  `json:"lapses_at"`
	DecidedAt  *time.Time `json:"decided_at"`
	EndsAt     *time.Time `json:"ends_at"`
	EndedAt    *time.Time `json:"ended_at"`
	EndedBy    *string    `json:"ended_by"`
	Mine       bool       `json:"mine"`
	Looks      []look     `json:"looks"`
	LooksCount int        `json:"looks_count"`
}

// look is one thing that was opened: the list, or one item.
type look struct {
	At   time.Time `json:"at"`
	Item string    `json:"item"`
}

const accessCols = `id, operator_id, staff_name, part, reason,
	CASE WHEN state = 'asked' AND lapses_at <= now() THEN 'lapsed' WHEN state = 'open' AND ends_at <= now() THEN 'ended' ELSE state END,
	asked_at, lapses_at, decided_at, ends_at, ended_at, ended_by`

func scanAccess(r pgx.CollectableRow) (accessView, error) {
	v := accessView{Looks: []look{}}
	err := r.Scan(&v.ID, &v.OperatorID, &v.By, &v.Part, &v.Reason, &v.State, &v.AskedAt, &v.LapsesAt, &v.DecidedAt, &v.EndsAt, &v.EndedAt, &v.EndedBy)
	return v, err
}

// accessListTx is a business's requests, the latest first, each with the
// last things opened. tx is in the business's scope.
func accessListTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]accessView, error) {
	rows, err := tx.Query(ctx, `SELECT `+accessCols+` FROM support_access WHERE tenant_id = $1 ORDER BY asked_at DESC LIMIT 50`, tenant)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, scanAccess)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].DecidedAt == nil {
			continue
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM support_access_looks WHERE tenant_id = $1 AND access_id = $2`, tenant, list[i].ID).Scan(&list[i].LooksCount); err != nil {
			return nil, err
		}
		if list[i].Looks, err = opsRows[look](ctx, tx, `SELECT at, item FROM support_access_looks WHERE tenant_id = $1 AND access_id = $2 ORDER BY id DESC LIMIT 100`, tenant, list[i].ID); err != nil {
			return nil, err
		}
		list[i].Looks = nonNil(list[i].Looks)
	}
	return nonNil(list), nil
}

// opsHasChildrenTx is whether a business is, or was, a school.
func opsHasChildrenTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	st, err := areas.Load(ctx, tx, tenant)
	if err != nil || st.On(areas.Schools) {
		return true, err
	}
	var kept bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_students WHERE tenant_id = $1)`, tenant).Scan(&kept)
	return kept, err
}

var errInsideSchool = refuse("a school is never looked into: its children's names are in its messages, its invoices and its workflows")

// opsAccess is GET /tenants/{id}/access.
func (s *Server) opsAccess(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t, err := s.opsPlanBusiness(ctx, chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var list []accessView
	var school bool
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) (err error) {
		if school, err = opsHasChildrenTx(ctx, tx, t.ID); err != nil {
			return err
		}
		list, err = accessListTx(ctx, tx, t.ID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	for i := range list {
		list[i].Mine = list[i].OperatorID == operatorFrom(ctx).ID
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": t, "school": school, "access": list})
}

// opsAccessAsk is POST /tenants/{id}/access: ask the owner.
func (s *Server) opsAccessAsk(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Part   string     `json:"part"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !insideParts[req.Part] {
		writeErr(w, http.StatusUnprocessableEntity, "choose one part of the business: orders, messages, money or workflows")
		return
	}
	o := operatorFrom(r.Context())
	name := strings.TrimSpace(o.Name)
	if name == "" {
		name = "Someone"
	}
	var id, tenant uuid.UUID
	if !s.opsPlanChange(w, r, req.Reason, req.StepUp, "ops.inside.ask", chi.URLParam(r, "id")+"/"+req.Part, func(tx pgx.Tx, t uuid.UUID, detail map[string]any) error {
		ctx := r.Context()
		tenant = t
		if school, err := opsHasChildrenTx(ctx, tx, t); err != nil {
			return err
		} else if school {
			return errInsideSchool
		}
		// One asks at a time, so that the day's count holds.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('support-access:' || $1::text, 0))`, t); err != nil {
			return err
		}
		var today int
		var owners bool
		if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM support_access WHERE tenant_id = $1 AND asked_at > now() - interval '1 day'),
			EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND role = 'owner')`, t).Scan(&today, &owners); err != nil {
			return err
		}
		switch {
		case !owners:
			return fmt.Errorf("%w: the business has no owner to ask", errConflict)
		case today >= accessAsksPerDay:
			return fmt.Errorf("%w: the business was asked %d times in a day, by all of us: ask again tomorrow", errConflict, today)
		}
		// Those whose time ran out make room.
		if _, err := tx.Exec(ctx, `UPDATE support_access SET state = CASE state WHEN 'open' THEN 'ended' ELSE 'withdrawn' END,
			ended_at = CASE state WHEN 'open' THEN ends_at ELSE lapses_at END
			WHERE tenant_id = $1 AND operator_id = $2 AND part = $3 AND (state = 'open' AND ends_at <= now() OR state = 'asked' AND lapses_at <= now())`, t, o.ID, req.Part); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `INSERT INTO support_access (tenant_id, operator_id, staff_name, part, reason) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			t, o.ID, name, req.Part, detail["reason"]).Scan(&id)
		if c, dup := uniqueViolation(err); dup && c == "support_access_one" {
			return fmt.Errorf("%w: you asked for this already, or it is open", errConflict)
		}
		if err != nil {
			return err
		}
		detail["part"], detail["access"] = req.Part, id
		return tenantAudit(r, tx, t, o.Actor(), "staff.inside.ask", id.String(), map[string]any{"part": req.Part, "reason": detail["reason"]})
	}) {
		return
	}
	s.background(r.Context(), "asking an owner", func(ctx context.Context) { s.askOwners(ctx, tenant, id, name, req.Part, strings.TrimSpace(req.Reason)) })
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// askOwners asks the owners: in the bell and on their phones, and in the
// chats they linked with Taskiem itself (never through the business's own
// number, whose app others may hold), where they answer with a button.
func (s *Server) askOwners(ctx context.Context, tenant, id uuid.UUID, name, part, reason string) {
	t, err := s.opsTenantRow(ctx, tenant)
	if err != nil {
		s.Logger.Error("asking a business's owners", "tenant", tenant, "err", err)
		return
	}
	words := func(l lang.Tag) (string, string) {
		return tr(l, "access.title", "business", t.Name), tr(l, "access.ask", "name", whatsapp.SafeText(name), "part", tr(l, "access.part."+part), "reason", reason) // as staff wrote it
	}
	var owners []uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		if owners, err = ownersTx(ctx, tx); err != nil {
			return err
		}
		title, body := words(lang.EN)
		return notices.AddTx(ctx, tx, tenant, owners, notices.Notice{Kind: notices.Setup, Title: title, Body: body, Link: supportAccessPath, Group: "support-access:" + id.String()})
	}); err != nil {
		s.Logger.Error("asking a business's owners", "tenant", tenant, "err", err)
		return
	}
	link := strings.TrimRight(s.PublicURL, "/") + supportAccessPath
	for _, u := range owners {
		var number *string
		if err := s.Store.Pool.QueryRow(ctx, `SELECT number FROM taskiem_wa_binding($1)`, u).Scan(&number); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			s.Logger.Warn("an owner's language", "err", err)
		}
		l := lang.EN
		if number != nil {
			l = s.chooseLang(ctx, tenant, *number, "").Tag
		}
		title, body := words(l)
		tpl := whatsapp.TplAlert
		s.sendOwnChats(ctx, u, whatsapp.Message{Text: title + "\n\n" + body, Template: &tpl, Vars: map[string]string{"tenant": t.Name, "title": title, "link": link},
			Buttons: []whatsapp.Button{{ID: accessPrefix + "yes:" + id.String(), Title: tr(l, "button.access_yes")}, {ID: accessPrefix + "no:" + id.String(), Title: tr(l, "button.no")}}})
	}
}

// opsAccessEnd is POST /tenants/{id}/access/{access}/end: the one who asked
// takes it back, or is done looking. It only makes less possible, so it
// needs no passkey.
func (s *Server) opsAccessEnd(w http.ResponseWriter, r *http.Request) {
	ctx, o := r.Context(), operatorFrom(r.Context())
	id, ok := opsID(w, r, "access", "request")
	if !ok {
		return
	}
	t, err := s.opsPlanBusiness(ctx, chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(t.ID); err != nil {
			return err
		}
		var state string
		err := tx.QueryRow(ctx, `UPDATE support_access SET state = CASE state WHEN 'open' THEN 'ended' ELSE 'withdrawn' END, ended_at = now(), ended_by = 'staff'
			WHERE tenant_id = $1 AND id = $2 AND operator_id = $3 AND (state = 'asked' OR state = 'open' AND ends_at > now()) RETURNING state`, t.ID, id, o.ID).Scan(&state)
		if err != nil {
			return err
		}
		if err := tenantAudit(r, tx, t.ID, o.Actor(), "staff.inside.end", id.String(), map[string]any{"state": state}); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.inside.end", t.ID.String(), map[string]any{"access": id, "state": state})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusConflict, "that is over already, or someone else's")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- looking ---

var errInsideShut = errors.New("the owner has not said yes to this, or its time is over")

// opsInside runs fn in the business's scope once it is sure that the one
// asking may look at this part now, and wrote down what they open.
func (s *Server) opsInside(w http.ResponseWriter, r *http.Request, item string, fn func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (any, error)) {
	ctx, o, part := r.Context(), operatorFrom(r.Context()), chi.URLParam(r, "part")
	if !insideParts[part] {
		writeErr(w, http.StatusNotFound, "no such part of a business")
		return
	}
	t, err := s.opsPlanBusiness(ctx, chi.URLParam(r, "id"))
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	if !s.limiter("ops-inside:"+o.ID.String(), 5*time.Second, 120).Allow() {
		writeErr(w, http.StatusTooManyRequests, "that is a lot to look at in a short time: wait a minute")
		return
	}
	var out any
	var ends time.Time
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id, ends_at FROM support_access WHERE tenant_id = $1 AND operator_id = $2 AND part = $3 AND state = 'open' AND ends_at > now()`, t.ID, o.ID, part).Scan(&id, &ends)
		if errors.Is(err, pgx.ErrNoRows) {
			return errInsideShut
		}
		if err != nil {
			return err
		}
		if school, err := opsHasChildrenTx(ctx, tx, t.ID); err != nil {
			return err
		} else if school {
			return errInsideSchool
		}
		if out, err = fn(ctx, tx, t.ID); err != nil {
			return err
		}
		// Written down last, when it is known to be there, and before
		// anything of it is sent: a look that cannot be written is not given.
		if _, err := tx.Exec(ctx, `INSERT INTO support_access_looks (tenant_id, access_id, item) VALUES ($1, $2, $3)`, t.ID, id, item); err != nil {
			return err
		}
		return tenantAudit(r, tx, t.ID, o.Actor(), "staff.inside.look", id.String(), map[string]any{"part": part, "item": item})
	})
	switch {
	case errors.Is(err, errInsideShut), errors.Is(err, errInsideSchool):
		writeErr(w, http.StatusForbidden, err.Error())
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, storefront.ErrNoOrder), errors.Is(err, invoicing.ErrNotFound), errors.Is(err, errCustomerChatNone):
		writeErr(w, http.StatusNotFound, "there is no such thing in this part of the business")
	case err != nil:
		s.opsDBFail(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"tenant": map[string]any{"id": t.ID, "name": t.Name}, "part": part, "ends_at": ends, "inside": hideSecretsIn(out)})
	}
}

// hideSecretsIn hides what is never shown in everything that goes out.
func hideSecretsIn(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var x any
	if json.Unmarshal(raw, &x) != nil {
		return nil
	}
	return pii.HideSecretsIn(x)
}

// insideRow is one thing of a list.
type insideRow struct {
	ID    string    `json:"id"`
	Title string    `json:"title"`
	Sub   string    `json:"sub"`
	State string    `json:"state"`
	At    time.Time `json:"at"`
	Kobo  *int64    `json:"kobo,omitempty"`
}

// insideItem is one thing opened, in the parts it is shown in.
type insideItem struct {
	Title string       `json:"title"`
	State string       `json:"state"`
	At    time.Time    `json:"at"`
	Facts []insideFact `json:"facts"`
	Lines []insideLine `json:"lines"`
	Said  []insideSaid `json:"said"`
	// Older is the message to ask before, for the ones before these.
	Older string `json:"older,omitempty"`
}

type insideFact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type insideLine struct {
	Text string `json:"text"`
	Kobo int64  `json:"kobo"`
}

// insideSaid is a message, a payment or a run's step.
type insideSaid struct {
	At   time.Time `json:"at"`
	Who  string    `json:"who"`
	Text string    `json:"text"`
	// Data is what a run's step was given or gave back, as it is kept.
	Data any `json:"data,omitempty"`
}

func (x *insideItem) fact(label, value string) {
	if value = strings.TrimSpace(value); value != "" {
		x.Facts = append(x.Facts, insideFact{label, value})
	}
}

// opsInsideList is GET /tenants/{id}/inside/{part}: the latest of it.
func (s *Server) opsInsideList(w http.ResponseWriter, r *http.Request) {
	s.opsInside(w, r, "", func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (any, error) {
		list := []insideRow{}
		switch chi.URLParam(r, "part") {
		case "orders":
			if s.Orders == nil {
				return list, nil
			}
			os, err := s.Orders.ListOrdersOn(ctx, tx, tenant, nil, nil, "", "", insideShown)
			if err != nil {
				return nil, err
			}
			for _, o := range os {
				total := o.TotalKobo + o.ExtraKobo
				list = append(list, insideRow{ID: o.Reference, Title: o.Reference, Sub: o.Customer.Name, State: o.Status, At: o.CreatedAt, Kobo: &total})
			}
		case "messages":
			rows, err := tx.Query(ctx, `SELECT `+customerChatCols+` FROM customer_conversations c WHERE c.tenant_id = $1 AND c.linked_to IS NULL ORDER BY c.last_message_at DESC, c.id LIMIT $2`, tenant, insideShown)
			if err != nil {
				return nil, err
			}
			raws, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (customerChatRaw, error) { return scanCustomerChatRaw(r) })
			if err != nil {
				return nil, err
			}
			for _, x := range raws {
				v, err := s.openCustomerChat(ctx, tx, tenant, x)
				if err != nil {
					return nil, err
				}
				list = append(list, insideRow{ID: v.ID.String(), Title: v.Name, Sub: v.Last, At: v.LastAt})
			}
		case "money":
			if s.Invoices == nil {
				return list, nil
			}
			xs, err := s.Invoices.List(ctx, tx, tenant, "", insideShown)
			if err != nil {
				return nil, err
			}
			for _, x := range xs {
				list = append(list, insideRow{ID: x.Number, Title: x.Number, Sub: x.Customer.Name, State: x.Status, At: x.CreatedAt, Kobo: &x.TotalKobo})
			}
		case "workflows":
			rows, err := tx.Query(ctx, `SELECT `+runColumns+` FROM runs r JOIN workflows w ON w.id = r.workflow_id WHERE r.tenant_id = $1 ORDER BY r.started_at DESC LIMIT $2`, tenant, insideShown)
			if err != nil {
				return nil, err
			}
			runs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[runSummary])
			if err != nil {
				return nil, err
			}
			for _, x := range runs {
				list = append(list, insideRow{ID: x.ID.String(), Title: x.Workflow, State: x.Status, At: x.StartedAt})
			}
		}
		return list, nil
	})
}

// opsInsideItem is GET /tenants/{id}/inside/{part}/{item}.
func (s *Server) opsInsideItem(w http.ResponseWriter, r *http.Request) {
	item := chi.URLParam(r, "item")
	if len(item) > 100 {
		writeErr(w, http.StatusNotFound, "there is no such thing in this part of the business")
		return
	}
	s.opsInside(w, r, item, func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (any, error) {
		switch chi.URLParam(r, "part") {
		case "orders":
			return s.insideOrder(ctx, tx, tenant, item)
		case "messages":
			return s.insideChat(ctx, tx, tenant, item, r.URL.Query().Get("before"))
		case "money":
			return s.insideInvoice(ctx, tx, tenant, item)
		}
		return s.insideRun(ctx, tx, tenant, item)
	})
}

func newInside(title, state string, at time.Time) insideItem {
	return insideItem{Title: title, State: state, At: at, Facts: []insideFact{}, Lines: []insideLine{}, Said: []insideSaid{}}
}

func (s *Server) insideOrder(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ref string) (insideItem, error) {
	if s.Orders == nil {
		return insideItem{}, pgx.ErrNoRows
	}
	o, err := s.Orders.GetOrder(ctx, tx, tenant, strings.ToUpper(ref))
	if err != nil {
		return insideItem{}, err
	}
	x := newInside(o.Reference, o.Status, o.CreatedAt)
	x.fact("Customer", o.Customer.Name)
	x.fact("Phone", o.Customer.Phone)
	x.fact("Email", o.Customer.Email)
	x.fact("Address", o.Customer.Address)
	x.fact("Landmark", o.Customer.Landmark)
	x.fact("Best time", o.Customer.BestTime)
	x.fact("Their message", o.Customer.Message)
	x.fact("Note", o.Note)
	x.fact("For", o.ServiceName)
	x.fact("Delivery area", o.Zone)
	for _, l := range o.Basket {
		text := fmt.Sprintf("%d × %s", l.Quantity, l.Name)
		if l.Note != "" {
			text += " (" + l.Note + ")"
		}
		x.Lines = append(x.Lines, insideLine{text, l.LineKobo})
	}
	if o.DeliveryKobo > 0 {
		x.Lines = append(x.Lines, insideLine{"Delivery", o.DeliveryKobo})
	}
	if o.DiscountKobo > 0 {
		x.Lines = append(x.Lines, insideLine{"Discount", -o.DiscountKobo})
	}
	if o.ExtraKobo > 0 {
		x.Lines = append(x.Lines, insideLine{"Added to it", o.ExtraKobo})
	}
	x.Lines = append(x.Lines, insideLine{"Total", o.TotalKobo + o.ExtraKobo})
	return x, nil
}

func (s *Server) insideInvoice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, number string) (insideItem, error) {
	if s.Invoices == nil {
		return insideItem{}, pgx.ErrNoRows
	}
	v, err := s.Invoices.Get(ctx, tx, tenant, number)
	if err != nil {
		return insideItem{}, err
	}
	x := newInside(v.Number, v.Status, v.CreatedAt)
	x.fact("Customer", v.Customer.Name)
	x.fact("Phone", v.Customer.Phone)
	x.fact("Email", v.Customer.Email)
	x.fact("Address", v.Customer.Address)
	x.fact("Due", v.DueOn)
	x.fact("Note", v.Note)
	x.fact("Why it was cancelled", v.VoidReason)
	for _, l := range v.Lines {
		x.Lines = append(x.Lines, insideLine{fmt.Sprintf("%d × %s", l.Quantity, l.Description), l.Quantity * l.UnitKobo})
	}
	x.Lines = append(x.Lines, insideLine{"Total", v.TotalKobo}, insideLine{"Paid", v.PaidKobo})
	for _, p := range v.Payments {
		text := moneyreport.Naira(p.AmountKobo) + ", " + p.How
		if p.UndoneBy != nil {
			text += ", undone"
		}
		x.Said = append(x.Said, insideSaid{At: p.CreatedAt, Who: "Payment", Text: text})
	}
	return x, nil
}

// insideChat is a conversation with a customer: 50 messages, the latest
// last. A photo, a file or a voice note is said to be there, not opened.
func (s *Server) insideChat(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id, before string) (insideItem, error) {
	t, err := s.customerThreadIn(ctx, tx, tenant, id)
	if err != nil {
		return insideItem{}, err
	}
	x := newInside(t.view.Name, "", t.view.LastAt)
	x.fact("Phone", t.view.Phone)
	q := `SELECT id, mine, kind, body, sender_name, COALESCE(delivery, ''), created_at FROM customer_messages WHERE tenant_id = $1 AND conversation_id = ANY ($2)`
	args := []any{tenant, t.ids()}
	if b, err := uuid.Parse(before); err == nil {
		q += ` AND (created_at, id) < (SELECT created_at, id FROM customer_messages WHERE tenant_id = $1 AND conversation_id = ANY ($2) AND id = $3)`
		args = append(args, b)
	}
	type msg struct {
		ID       uuid.UUID
		Mine     bool
		Kind     string
		Body     []byte
		Sender   *string
		Delivery string
		At       time.Time
	}
	ms, err := opsRows[msg](ctx, tx, q+fmt.Sprintf(` ORDER BY created_at DESC, id DESC LIMIT %d`, insideShown+1), args...)
	if err != nil {
		return insideItem{}, err
	}
	if len(ms) > insideShown {
		ms = ms[:insideShown]
		x.Older = ms[insideShown-1].ID.String()
	}
	for i := len(ms) - 1; i >= 0; i-- {
		m := ms[i]
		said := insideSaid{At: m.At, Who: t.view.Name}
		if m.Mine {
			said.Who = "The business"
			if m.Sender != nil && *m.Sender != "" {
				said.Who = *m.Sender
			}
			if m.Delivery == "failed" {
				said.Who += " (not delivered)"
			}
		}
		if said.Text, err = s.openCustomerText(ctx, tx, tenant, m.Body); err != nil {
			return insideItem{}, err
		}
		if m.Kind != "text" {
			said.Text = strings.TrimSpace("[" + strings.ReplaceAll(m.Kind, "_", " ") + "] " + said.Text)
		}
		x.Said = append(x.Said, said)
	}
	return x, nil
}

// insideRun is a run and each thing recorded of it. Personal details stay
// sealed, as the business's own page has them.
func (s *Server) insideRun(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, idText string) (insideItem, error) {
	id, err := uuid.Parse(idText)
	if err != nil {
		return insideItem{}, pgx.ErrNoRows
	}
	rows, err := tx.Query(ctx, `SELECT `+runColumns+` FROM runs r JOIN workflows w ON w.id = r.workflow_id WHERE r.tenant_id = $1 AND r.id = $2`, tenant, id)
	if err != nil {
		return insideItem{}, err
	}
	run, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[runSummary])
	if err != nil {
		return insideItem{}, err
	}
	x := newInside(run.Workflow, run.Status, run.StartedAt)
	x.fact("Version", fmt.Sprint(run.Version))
	x.fact("Environment", run.Environment)
	events, err := runtime.History(ctx, tx, id)
	if err != nil {
		return insideItem{}, err
	}
	if over := len(events) - 300; over > 0 {
		x.fact("Not shown", fmt.Sprintf("the first %d of its %d records", over, len(events)))
		events = events[over:]
	}
	for _, e := range events {
		var data any
		if len(e.Payload) > 0 && len(e.Payload) <= 64<<10 {
			_ = json.Unmarshal(e.Payload, &data)
		}
		x.Said = append(x.Said, insideSaid{At: e.RecordedAt, Who: e.StepID, Text: e.Type, Data: data})
	}
	return x, nil
}
