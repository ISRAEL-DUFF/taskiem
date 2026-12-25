package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// Turning on deliveries (docs/spec/dispatch.md D6): the order form's
// workflow becomes one made from dispatch-orders, which offers each
// confirmed order for delivery to the business's riders. The plain order
// workflow is taken out of prod in the same change, so the form never has
// none and never two; the form and its settings stay as they are.

const dispatchOrdersTemplate = "dispatch-orders"

// replacesWorkflow refuses to take a workflow the business made or
// changed itself out of the order form without its say-so.
type replacesWorkflow struct {
	name string
	// what takes it out of use; "" is turning on deliveries.
	what string
}

func (e replacesWorkflow) Error() string {
	what := e.what
	if what == "" {
		what = "turning on deliveries"
	}
	return fmt.Sprintf("your order form starts your own workflow %q; %s takes it out of use", e.name, what)
}

// deliveriesView is whether the order form's workflow offers orders to
// riders.
type deliveriesView struct {
	On         bool       `json:"on"`
	WorkflowID *uuid.UUID `json:"workflow_id"`
}

// orderWorkflowTx is the workflow the order form starts in prod, and the
// template its deployed version was made from ("" for one the business
// wrote or changed: a version from a template that was then edited has
// none).
func orderWorkflowTx(ctx context.Context, tx pgx.Tx) (*uuid.UUID, string, error) {
	wf, tpl, _, err := orderWorkflowNamedTx(ctx, tx)
	return wf, tpl, err
}

// actionWorkflowNamedTx is orderWorkflowNamedTx for an action by its id.
func actionWorkflowNamedTx(ctx context.Context, tx pgx.Tx, action uuid.UUID) (*uuid.UUID, string, string, error) {
	var wf uuid.UUID
	var tpl, name string
	err := tx.QueryRow(ctx, `SELECT t.workflow_id, COALESCE(v.template_id, ''), w.name FROM triggers t
		JOIN workflow_versions v ON v.workflow_id = t.workflow_id AND v.version = t.version JOIN workflows w ON w.id = t.workflow_id
		WHERE t.type = 'storefront' AND t.environment = 'prod' AND t.storefront_action_id = $1`, action).Scan(&wf, &tpl, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", "", nil
	}
	if err != nil {
		return nil, "", "", err
	}
	return &wf, tpl, name, nil
}

func orderWorkflowNamedTx(ctx context.Context, tx pgx.Tx) (*uuid.UUID, string, string, error) {
	var wf uuid.UUID
	var tpl, name string
	err := tx.QueryRow(ctx, `SELECT t.workflow_id, COALESCE(v.template_id, ''), w.name FROM triggers t
		JOIN workflow_versions v ON v.workflow_id = t.workflow_id AND v.version = t.version JOIN workflows w ON w.id = t.workflow_id
		WHERE t.type = 'storefront' AND t.environment = 'prod' AND `+storefront.BuiltinTriggerSQL("t", "'order'")).Scan(&wf, &tpl, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", "", nil
	}
	if err != nil {
		return nil, "", "", err
	}
	return &wf, tpl, name, nil
}

// turnOnDeliveriesTx makes the order form's workflow from dispatch-orders
// and publishes it in place of the one it starts now. It needs the order
// form to deliver; under four-eyes publishing it is refused, since the
// form would start nothing while the new workflow waited. A workflow other
// than the plain storefront-order one is replaced only with replace.
//
// action names another front's order action (fronts F4) instead of the
// built-in order form: its own delivery setting is read, and the workflow
// made names it by id.
func (s *Server) turnOnDeliveriesTx(ctx context.Context, tx pgx.Tx, p *Principal, action *uuid.UUID, replace bool, audit func(action, target string, detail map[string]any) error) (deliveriesView, error) {
	actions, err := storefront.Actions(ctx, tx, p.TenantID)
	if errors.Is(err, storefront.ErrNotFound) {
		return deliveriesView{}, fmt.Errorf("%w: set up your page and turn on delivery on your order form first", errConflict)
	}
	if err != nil {
		return deliveriesView{}, err
	}
	var delivers, found bool
	for _, a := range actions {
		if action == nil && a.Builtin && a.Kind == "order" || action != nil && a.ID != nil && *a.ID == *action && a.Kind == "order" {
			delivers, found = a.Options.Delivery, true
		}
	}
	if action != nil && !found {
		return deliveriesView{}, fmt.Errorf("%w: that front has no order form", errConflict)
	}
	if !delivers {
		return deliveriesView{}, fmt.Errorf("%w: turn on delivery on your order form first", errConflict)
	}
	var old *uuid.UUID
	var tplID, oldName string
	if action == nil {
		old, tplID, oldName, err = orderWorkflowNamedTx(ctx, tx)
	} else {
		old, tplID, oldName, err = actionWorkflowNamedTx(ctx, tx, *action)
	}
	if err != nil {
		return deliveriesView{}, err
	}
	// The desk's workflow offers riders itself (ecommerce §6): on already,
	// never swapped for dispatch-orders, which would take the form off the desk.
	if tplID == dispatchOrdersTemplate || tplID == deskTemplate {
		return deliveriesView{On: true, WorkflowID: old}, nil
	}
	if old != nil && tplID != "storefront-order" && !replace {
		return deliveriesView{}, replacesWorkflow{name: oldName}
	}
	wf, err := s.swapOrderWorkflowTx(ctx, tx, p, action, old, orderSwap{template: dispatchOrdersTemplate, name: "Storefront orders with deliveries", suffix: "orders with deliveries",
		via: "dispatch", what: "deliveries", fourEyes: "with four-eyes publishing, add the Storefront orders delivered by your riders template from Templates and have a second person publish it"}, audit)
	if err != nil {
		return deliveriesView{}, err
	}
	return deliveriesView{On: true, WorkflowID: &wf}, audit("dispatch.turned_on", wf.String(), map[string]any{"replaced": old != nil})
}

// orderSwap says what an order form's workflow is replaced with, and the
// words of the refusals: deliveries (dispatch-orders) or the order desk
// (ecommerce-order, desk.go).
type orderSwap struct {
	template string // the template the new workflow is made from
	name     string // its name for the built-in order form
	suffix   string // its name after a front's, "Shoes: <suffix>"
	via      string // what the audit says took the old one out
	what     string // "deliveries", "the order desk": what could not be turned on
	fourEyes string // what to do instead under four-eyes publishing
}

// swapOrderWorkflowTx makes an order form's workflow from a template and
// publishes it in place of the one the form starts now (old), which is
// taken out of every environment in the same change, so the form never
// has none and never two. action is another front's order action, or nil
// for the built-in order form. Under four-eyes publishing it is refused,
// since the form would start nothing while the new workflow waited.
func (s *Server) swapOrderWorkflowTx(ctx context.Context, tx pgx.Tx, p *Principal, action, old *uuid.UUID, x orderSwap, audit func(action, target string, detail map[string]any) error) (uuid.UUID, error) {
	g, err := governanceTx(ctx, tx)
	if err != nil {
		return uuid.Nil, err
	}
	wait, err := publishNeedsApproval(ctx, tx, g, nil)
	if err != nil {
		return uuid.Nil, err
	}
	if wait {
		return uuid.Nil, fmt.Errorf("%w: %s", errConflict, x.fourEyes)
	}
	tpl, ok := templates.Default().Get(x.template)
	if !ok {
		return uuid.Nil, fmt.Errorf("%w: %s are not available here", errConflict, x.what)
	}
	name := x.name
	if action != nil {
		var front string
		if err := tx.QueryRow(ctx, `SELECT f.name FROM storefront_actions a JOIN storefront_fronts f ON f.id = a.front_id WHERE a.id = $1`, *action).Scan(&front); err != nil {
			return uuid.Nil, err
		}
		name = front + ": " + x.suffix
		if tpl, err = templateForAction(tpl, *action); err != nil {
			return uuid.Nil, err
		}
	}
	wf, _, err := s.instantiateTx(ctx, tx, p, tpl, map[string]any{}, name, audit)
	if err != nil {
		return uuid.Nil, err
	}
	if old != nil {
		// Out of every environment it is deployed in: publishing deploys
		// to dev as well as prod, and one workflow holds a form in each.
		rows, err := tx.Query(ctx, `SELECT environment, max(version) FROM (SELECT environment, version FROM deployments WHERE workflow_id = $1
			UNION SELECT environment, version FROM triggers WHERE workflow_id = $1) d GROUP BY environment ORDER BY environment`, *old)
		if err != nil {
			return uuid.Nil, err
		}
		type deployed struct {
			env string
			v   int
		}
		envs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (deployed, error) {
			var d deployed
			return d, r.Scan(&d.env, &d.v)
		})
		if err != nil {
			return uuid.Nil, err
		}
		for _, d := range envs {
			if err := undeployTx(ctx, tx, *old, d.env); err != nil {
				return uuid.Nil, err
			}
			if err := audit("workflow.undeploy", fmt.Sprintf("%s/%d", *old, d.v), map[string]any{"environment": d.env, "via": x.via, "replaced_by": wf.String()}); err != nil {
				return uuid.Nil, err
			}
		}
	}
	var by *uuid.UUID
	if p.UserID != uuid.Nil {
		by = &p.UserID
	}
	probs, _, published, err := s.publishTx(ctx, tx, p.TenantID, wf, 1, by, "")
	if err != nil {
		return uuid.Nil, err
	}
	if len(probs) > 0 {
		msgs := make([]string, len(probs))
		for i, pr := range probs {
			msgs[i] = pr.Message
		}
		return uuid.Nil, fmt.Errorf("%w: %s could not be turned on: %s", errConflict, x.what, strings.Join(msgs, "; "))
	}
	if !published {
		return uuid.Nil, fmt.Errorf("%w: %s could not be turned on: publishing waits for an approval", errConflict, x.what)
	}
	if v, err := deployedVersion(ctx, tx, wf, "prod"); err != nil || v == 0 {
		return uuid.Nil, fmt.Errorf("%w: %s could not be turned on: your live workflows need an approval to change", errConflict, x.what)
	}
	return wf, nil
}

// getDeliveriesOn is GET /v1/dispatch/workflow.
func (s *Server) getDeliveriesOn(w http.ResponseWriter, r *http.Request) {
	var out deliveriesView
	if err := s.tx(r, func(tx pgx.Tx) error {
		wf, tpl, err := orderWorkflowTx(r.Context(), tx)
		out = deliveriesView{On: tpl == dispatchOrdersTemplate || tpl == deskTemplate, WorkflowID: wf}
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// turnOnDeliveries is POST /v1/dispatch/workflow.
func (s *Server) turnOnDeliveries(w http.ResponseWriter, r *http.Request) {
	if !s.dispatchReady(w, r) {
		return
	}
	var in struct {
		// Replace takes a workflow the business made itself out of use.
		Replace bool `json:"replace"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &in); err != nil && !errors.Is(err, io.EOF) {
			s.fail(w, r, err)
			return
		}
	}
	p := principalFrom(r.Context())
	var out deliveriesView
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.turnOnDeliveriesTx(r.Context(), tx, p, nil, in.Replace, func(action, target string, detail map[string]any) error {
			return auditTx(r, tx, action, target, detail)
		})
		return err
	}); err != nil {
		var rw replacesWorkflow
		if errors.As(err, &rw) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": rw.Error() + ". Send replace to go ahead.", "code": "replaces_workflow", "workflow": rw.name})
			return
		}
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// shopTurnOnDeliveries turns deliveries on from chat, once the owner said
// yes.
// action is another front's order action (F4), or nil for the order form.
func (s *Server) shopTurnOnDeliveries(ctx context.Context, c *chat, action *uuid.UUID) error {
	if !c.p.Can(PermWorkflowEdit) || !c.p.Can(PermWorkflowPublish) || !c.p.Can(PermStorefrontManage) {
		return c.say(ctx, s, c.t("wa.publish.denied", "org", c.tenant.Name))
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		_, err := s.turnOnDeliveriesTx(ctx, tx, c.p, action, false, func(action, target string, detail map[string]any) error {
			return waAudit(ctx, tx, c.ch.Name(), c.p, action, target, detail)
		})
		return err
	})
	var rw replacesWorkflow
	if errors.As(err, &rw) {
		return c.say(ctx, s, c.t("wa.dispatch.on_failed", "reason", rw.Error()+"; turn deliveries on from the Deliveries page to replace it"))
	}
	if errors.Is(err, errConflict) {
		return c.say(ctx, s, c.t("wa.dispatch.on_failed", "reason", strings.TrimPrefix(plainError(err), "conflict: ")))
	}
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.dispatch.on"))
}
