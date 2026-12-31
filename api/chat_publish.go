package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/templates"
)

// Chat goes all the way (no-technical-steps N6, decision N0-7): a draft
// built in chat gets its tables, its settings and its publish there, with
// the same checks as the web app.

// Publish outcomes.
const (
	publishedNow     = "published"
	publishWaiting   = "pending_approval"
	publishNotReady  = "not_ready"
	publishInTheApp  = "in_the_app"
	publishForbidden = "forbidden"
	// publishNotInProd: published, but prod takes only what is promoted.
	publishNotInProd = "not_in_prod"
)

// publishFromChat publishes version v of wf for the chat's person, as the
// web app's publish does: workflow.publish, readiness, four-eyes, the
// publishing checks, audited on the chat's channel. A business that
// reviews changes in Git publishes in the app.
func (s *Server) publishFromChat(ctx context.Context, c *chat, wf uuid.UUID, v int) (string, []readyNeed, error) {
	if !c.p.Can(PermWorkflowPublish) {
		return publishForbidden, nil, nil
	}
	state := publishedNow
	var needs []readyNeed
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if err := s.refuseGitManaged(ctx, tx, wf); err != nil {
			return err
		}
		var gitLed bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM git_connections WHERE mode = 'platform_led')`).Scan(&gitLed); err != nil {
			return err
		}
		if gitLed {
			state = publishInTheApp
			return nil
		}
		if err := s.checkReady(ctx, tx, c.tenant.ID, wf, v); err != nil {
			var nr *errNotReady
			if errors.As(err, &nr) {
				state, needs = publishNotReady, nr.needs
				return nil
			}
			return err
		}
		g, err := governanceTx(ctx, tx)
		if err != nil {
			return err
		}
		wait, err := publishNeedsApproval(ctx, tx, g, nil)
		if err != nil {
			return err
		}
		if wait {
			// Live already: nothing for a second person to look at. Putting a
			// stopped one back to work waits as a publish does.
			var was string
			if err := tx.QueryRow(ctx, `SELECT state FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, v).Scan(&was); err != nil {
				return err
			}
			if was == "published" {
				back, err := stoppedIn(ctx, tx, wf)
				if err != nil {
					return err
				}
				if len(back) == 0 {
					if at, err := deployedVersion(ctx, tx, wf, "prod"); err != nil {
						return err
					} else if at == 0 {
						state = publishNotInProd
					}
					return nil
				}
			}
			state = publishWaiting
			if _, err := tx.Exec(ctx, `INSERT INTO publish_requests (tenant_id, workflow_id, version, requested_by) VALUES ($1, $2, $3, $4)
				ON CONFLICT (workflow_id, version) DO UPDATE SET requested_by = EXCLUDED.requested_by, requested_at = now(), status = 'pending', decided_by = NULL, decided_at = NULL`,
				c.tenant.ID, wf, v, c.p.Human()); err != nil {
				return err
			}
			if err := s.tellPublishWaitsTx(ctx, tx, c.tenant.ID, wf, v, c.p.Human()); err != nil {
				return err
			}
			return waAudit(ctx, tx, c.ch.Name(), c.p, "publish_request.create", fmt.Sprintf("%s/%d", wf, v), nil)
		}
		by := c.p.UserID
		probs, digest, _, err := s.publishTx(ctx, tx, c.tenant.ID, wf, v, &by, "")
		if errors.Is(err, errInvalid) && len(probs) > 0 {
			return fmt.Errorf("%w: %s", errConflict, problemText(probs[0]))
		}
		if err != nil {
			return err
		}
		// Said to work only where it does.
		if at, err := deployedVersion(ctx, tx, wf, "prod"); err != nil {
			return err
		} else if at == 0 {
			state = publishNotInProd
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "workflow.publish", fmt.Sprintf("%s/%d", wf, v), map[string]any{"digest": digest})
	})
	if err != nil {
		return "", nil, err
	}
	if state == publishedNow && s.Remote != nil {
		if err := s.Remote.ReconcileWorkflow(context.WithoutCancel(ctx), c.tenant.ID, wf); err != nil {
			s.Logger.Warn("remote subscriptions: applying after a chat publish", "workflow", wf, "err", err)
		}
	}
	return state, needs, nil
}

// publishReply says how a publish from chat went.
func (s *Server) publishReply(ctx context.Context, c *chat, state, name string, needs []readyNeed, wf uuid.UUID) string {
	switch state {
	case publishedNow:
		msg := c.t("wa.publish.done", "name", whatsapp.SafeText(name))
		if addr := s.emailAddressOf(ctx, c.tenant.ID, wf); addr != "" {
			// One that starts from email: where to send it, and how to
			// forward mail there (decision 0038).
			msg += "\n\n" + c.t("wa.publish.email_address", "address", addr, "link", s.waLink(c, "/workflows/"+wf.String()+"?tab=settings"))
		}
		return msg
	case publishWaiting:
		return c.t("wa.publish.waiting", "name", whatsapp.SafeText(name))
	case publishInTheApp:
		return c.t("wa.publish.in_app", "link", s.waLink(c, "/workflows/"+wf.String()))
	case publishNotInProd:
		return c.t("wa.publish.not_in_prod", "name", whatsapp.SafeText(name), "link", s.waLink(c, "/workflows/"+wf.String()+"?tab=settings"))
	case publishForbidden:
		return c.t("wa.publish.denied", "org", c.tenant.Name)
	}
	return c.t("wa.publish.not_ready", "name", whatsapp.SafeText(name)) + "\n" + s.needLines(c, needs)
}

// publishRefused is why a publish was refused, as the end of a sentence.
func publishRefused(err error) string {
	return strings.TrimSuffix(strings.TrimPrefix(plainError(err), errConflict.Error()+": "), ".")
}

// emailAddressOf is a workflow's email address in prod, or "" when it
// does not start from email.
func (s *Server) emailAddressOf(ctx context.Context, tenant, wf uuid.UUID) string {
	if s.MailDomain == "" {
		return ""
	}
	var public string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT public_id FROM email_endpoints WHERE workflow_id = $1 AND environment = 'prod' AND status = 'live'`, wf).Scan(&public)
	}); err != nil {
		return ""
	}
	return public + "@" + s.MailDomain
}

// needLines are needs in the chat's language, each with where to fix it
// when chat cannot: a link to the one screen for a connection.
func (s *Server) needLines(c *chat, needs []readyNeed) string {
	var lines []string
	for _, n := range needsShown(needs) {
		if n.Capability != "" {
			// Any rail that can: named, and connected from the chat.
			line := "• " + n.Message
			if len(n.Rails) > 0 {
				line += " (" + strings.Join(s.railNames(c, n.Rails), ", ") + "). " + c.t("connect.hint", "service", n.Rails[0])
			} else {
				line += " " + s.waLink(c, "/connections")
			}
			lines = append(lines, line)
			continue
		}
		line := "• " + needMessage(c.lang.Tag, n.Kind, n.Problem, n.Service, n.Name)
		switch {
		case n.Kind == "connection" && n.Name == ownTables:
			line += " " + s.waLink(c, "/tables")
		case n.Kind == "connection":
			// Connected from the chat (connect_links.go).
			line += " " + c.t("connect.hint", "service", n.Connector)
		case n.Kind == "secret":
			line += " " + s.waLink(c, "/settings")
		}
		lines = append(lines, line)
	}
	return strings.Join(dedupe(lines), "\n")
}

// needsShown are the needs chat mentions: prod's, once each.
func needsShown(needs []readyNeed) []readyNeed {
	var out []readyNeed
	seen := map[string]bool{}
	for _, n := range needs {
		if n.Environment != "prod" && !n.Blocking {
			continue
		}
		k := n.Kind + "/" + n.Name + "/" + n.Connector
		if !seen[k] {
			seen[k] = true
			out = append(out, n)
		}
	}
	return out
}

// waBuildFinish takes a saved draft on: the tables it proposed are made,
// the settings it reads asked for one at a time, and publishing offered.
func (s *Server) waBuildFinish(ctx context.Context, c *chat, b *waBuild, specs []builder.TableSpec) (string, error) {
	var notes []string
	if len(specs) > 0 {
		var made, failed []string
		if !c.p.Can(PermTableEdit) {
			for _, t := range specs {
				failed = append(failed, t.Name)
			}
		} else if s.tablesProvisioning(ctx, c.tenant.ID) {
			// The first table makes the business's records project, which
			// takes a minute or two: say so first (decision 0060, §9.1).
			if err := c.say(ctx, s, c.t("wa.build.tables_setting_up")); err != nil {
				return "", err
			}
		}
		for _, spec := range specs {
			if !c.p.Can(PermTableEdit) {
				break
			}
			t := datatables.Table{Name: spec.Name, Title: spec.Title, Columns: tableReqOf(spec).columns()}
			err := s.chatMakeTable(ctx, c, &t, spec.Name)
			switch {
			case err == nil:
				made = append(made, spec.Name)
			case errors.Is(err, datatables.ErrConflict):
				// It exists already: the draft uses it as it is, and what
				// it lacks is said.
				if missing := s.tableMissing(ctx, c.tenant.ID, spec.Name, tableReqOf(spec).Columns); len(missing) > 0 {
					notes = append(notes, c.t("wa.build.table_lacks", "table", whatsapp.SafeText(spec.Name),
						"columns", whatsapp.SafeText(strings.Join(missing, ", ")), "link", s.waLink(c, "/tables")))
				}
			default:
				s.Logger.Warn("chat: making a draft's table", "tenant", c.tenant.ID, "table", spec.Name, "err", err)
				failed = append(failed, spec.Name)
			}
		}
		if len(made) > 0 {
			notes = append(notes, c.t("wa.build.tables_made", "tables", whatsapp.SafeText(humanName(strings.Join(made, ", ")))))
		}
		if len(failed) > 0 {
			notes = append(notes, c.t("wa.build.tables_needed", "tables", whatsapp.SafeText(strings.Join(failed, ", ")), "link", s.waLink(c, "/tables")))
		}
	}
	// The settings it reads, asked for one at a time.
	needs, err := s.versionNeeds(ctx, c.tenant.ID, b.Workflow, b.Version, c)
	if err != nil {
		return "", err
	}
	b.Settings = nil
	for _, n := range needsShown(needs) {
		if n.Kind == "variable" && c.p.Can(PermSecretManage) {
			b.Settings = append(b.Settings, n.Name)
		}
	}
	msg := strings.Join(notes, "\n")
	next, err := s.waBuildNext(ctx, c, b)
	if err != nil {
		return "", err
	}
	if msg != "" {
		return msg + "\n\n" + next, nil
	}
	return next, nil
}

// versionNeeds is what a saved version still needs, in the chat's language.
func (s *Server) versionNeeds(ctx context.Context, tenant, wf uuid.UUID, v int, c *chat) ([]readyNeed, error) {
	var needs []readyNeed
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var def []byte
		if err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, wf, v).Scan(&def); err != nil {
			return err
		}
		envs, blocking, err := readyEnvs(ctx, tx)
		if err != nil {
			return err
		}
		needs, err = s.readiness(ctx, tx, tenant, def, envs, blocking, c.lang.Tag)
		return err
	})
	return needs, err
}

// waBuildNext asks the next setting, or offers to publish: the session
// stays on the build until it is published or left.
func (s *Server) waBuildNext(ctx context.Context, c *chat, b *waBuild) (string, error) {
	if len(b.Settings) > 0 {
		b.Phase = buildSettings
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Build: b}, waPendingTTL); err != nil {
			return "", err
		}
		return c.t("wa.build.ask_setting", "name", humanName(b.Settings[0])), nil
	}
	if !c.p.Can(PermWorkflowPublish) {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return "", err
		}
		return c.t("wa.publish.ask_someone"), nil
	}
	needs, err := s.versionNeeds(ctx, c.tenant.ID, b.Workflow, b.Version, c)
	if err != nil {
		return "", err
	}
	if blocking := blockingNeeds(needs); len(blocking) > 0 {
		// What it waits for may be connected from here: "connect ..." then
		// carries on with it.
		if err := s.connectWaiting(ctx, c, b); err != nil {
			return "", err
		}
		return c.t("wa.build.before_publish") + "\n" + s.needLines(c, blocking) + "\n\n" + c.t("wa.build.publish_later", "name", whatsapp.SafeText(b.Name)), nil
	}
	b.Phase = buildPublish
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Build: b}, waPendingTTL); err != nil {
		return "", err
	}
	return offerPublish(c, b.Name, needs), nil
}

// offerPublish asks whether to publish: with what to know first said, when
// there is any.
func offerPublish(c *chat, name string, needs []readyNeed) string {
	first := saidFirst(needs)
	switch {
	case first == "":
		return c.t("wa.build.offer_publish", "name", whatsapp.SafeText(name))
	case slices.ContainsFunc(needs, func(n readyNeed) bool { return n.Problem == "no_approval" }):
		return c.t("wa.build.offer_unapproved", "payments", first, "name", whatsapp.SafeText(name))
	}
	return c.t("wa.build.offer_anyway", "warnings", first, "name", whatsapp.SafeText(name))
}

// saidFirst are the needs a person hears before a yes publishes the
// workflow, a line each; "" without one: a payment nobody is asked about, a
// step that acts though its approval was refused, and what makes every run
// fail but can be put right later (a setting, a web address), a service it
// starts from that is not connected (unheard), an SMS its USSD menu promises
// that cannot be sent (unsent), and what was chosen on its
// form and will do nothing.
func saidFirst(needs []readyNeed) string {
	var lines []string
	for _, n := range needsShown(needs) {
		if !n.Blocking && slices.Contains([]string{"approval", "variable", "host", "form"}, n.Kind) || n.Problem == "unheard" || n.Problem == "unsent" {
			lines = append(lines, "• "+whatsapp.SafeText(n.Message))
		}
	}
	return strings.Join(lines, "\n")
}

// waBuildSetting takes the answer for the setting being asked: saved as
// the business's variable in prod, typed as meant (N5's inference).
func (s *Server) waBuildSetting(ctx context.Context, c *chat, text string) error {
	b := c.data.Build
	if len(b.Settings) == 0 {
		msg, err := s.waBuildNext(ctx, c, b)
		if err != nil {
			return err
		}
		return c.say(ctx, s, msg)
	}
	name := b.Settings[0]
	value := strings.TrimSpace(text)
	if value == "" {
		return c.say(ctx, s, c.t("wa.build.ask_setting", "name", humanName(name)))
	}
	raw, _ := json.Marshal(plainValue(value))
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO variables (tenant_id, environment, name, value) VALUES ($1, 'prod', $2, $3)
			ON CONFLICT (tenant_id, environment, name) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, c.tenant.ID, name, raw); err != nil {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "variable.put", "prod/"+name, nil)
	}); err != nil {
		return err
	}
	b.Settings = b.Settings[1:]
	msg, err := s.waBuildNext(ctx, c, b)
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.build.setting_saved", "name", humanName(name), "value", whatsapp.SafeText(strings.Trim(string(raw), `"`)))+"\n\n"+msg)
}

// waBuildPublishAnswer takes yes or no to publishing the saved draft.
func (s *Server) waBuildPublishAnswer(ctx context.Context, c *chat, cmd string) error {
	b := c.data.Build
	switch cmd {
	case "yes", "y", "publish", "ok", "okay":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		state, needs, err := s.publishFromChat(ctx, c, b.Workflow, b.Version)
		if err != nil {
			return c.say(ctx, s, c.t("wa.publish.failed", "reason", whatsapp.SafeText(publishRefused(err))))
		}
		return c.say(ctx, s, s.publishReply(ctx, c, state, b.Name, needs, b.Workflow))
	case "no", "n":
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.build.publish_later", "name", whatsapp.SafeText(b.Name)))
	}
	needs, err := s.versionNeeds(ctx, c.tenant.ID, b.Workflow, b.Version, c)
	if err != nil {
		return err
	}
	return c.say(ctx, s, offerPublish(c, b.Name, needs), yesNoButtons(c)...)
}

// waPublishWorkflow answers "publish <workflow>": the newest version of
// the workflow of that name, when it is a draft.
func (s *Server) waPublishWorkflow(ctx context.Context, c *chat, name string) (bool, error) {
	var wf uuid.UUID
	var v int
	var real string
	var running bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT w.id, w.name, (SELECT max(version) FROM workflow_versions WHERE workflow_id = w.id) FROM workflows w
			WHERE lower(w.name) = lower($1) ORDER BY w.created_at DESC LIMIT 1`, strings.TrimSpace(name)).Scan(&wf, &real, &v); err != nil {
			return err
		}
		at, err := deployedVersion(ctx, tx, wf, "prod")
		running = err == nil && at == v
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	// One with something to know first (saidFirst), and not running yet, is
	// published only after a yes that has seen it said.
	if c.p.Can(PermWorkflowPublish) && !running {
		needs, err := s.versionNeeds(ctx, c.tenant.ID, wf, v, c)
		if err != nil {
			return true, err
		}
		if len(blockingNeeds(needs)) == 0 && saidFirst(needs) != "" {
			b := &waBuild{Workflow: wf, Version: v, Name: real, Phase: buildPublish}
			if err := s.saveSession(ctx, c, stateConfirming, chatData{Build: b}, waPendingTTL); err != nil {
				return true, err
			}
			return true, c.say(ctx, s, offerPublish(c, real, needs), yesNoButtons(c)...)
		}
	}
	state, needs, err := s.publishFromChat(ctx, c, wf, v)
	if err != nil {
		return true, c.say(ctx, s, c.t("wa.publish.failed", "reason", whatsapp.SafeText(publishRefused(err))))
	}
	if state == publishNotReady {
		// What it waits for may be connected from here (connect_links.go).
		if err := s.connectWaiting(ctx, c, &waBuild{Workflow: wf, Version: v, Name: real}); err != nil {
			return true, err
		}
	}
	return true, c.say(ctx, s, s.publishReply(ctx, c, state, real, needs, wf))
}

// plainValue is a value typed as it is meant (no-technical-steps N5, as
// the web app's plainValue): true or false; a phone number in any common
// form, as +234…; a plain number, 50000 or 50,000 (not one with a leading
// zero, an id or a phone); otherwise the text as typed.
func plainValue(text string) any {
	t := strings.TrimSpace(text)
	switch strings.ToLower(t) {
	case "true":
		return true
	case "false":
		return false
	}
	digits := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(t)
	if strings.HasPrefix(digits, "+234") || strings.HasPrefix(digits, "234") && len(digits) == 13 || strings.HasPrefix(digits, "0") && len(digits) == 11 {
		if p, err := sender.NormalisePhone(t, []string{"234"}); err == nil {
			return p
		}
	}
	n := t
	if groupedNumber.MatchString(t) {
		n = strings.ReplaceAll(t, ",", "")
	}
	if plainNumber.MatchString(n) {
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return f
		}
	}
	return t
}

var (
	plainNumber = regexp.MustCompile(`^-?(0|[1-9]\d{0,14})(\.\d+)?$`)
	// groupedNumber is one written with commas: 50,000.
	groupedNumber = regexp.MustCompile(`^-?[1-9]\d{0,2}(,\d{3}){1,4}(\.\d+)?$`)
)

// yesNoButtons are yes, publish, and no.
func yesNoButtons(c *chat) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: c.t("button.yes_publish")}, {ID: "no", Title: c.t("button.no")}}
}

// shopTurnOnOrders turns the page's ordering on from chat (N6): the order
// form's default workflow (and the booking form's, for a business with
// services) is made from its template and published with the same checks
// as the web app's Forms page, the form is switched on, and the page
// republished. A form set up before keeps its settings; a new one is paid
// after acceptance when the money can be taken online (Paystack, or the
// Taskiem wallet), otherwise on delivery or collection.
// kind is "", or "enquiry" or "callback" for that form of the page alone.
func (s *Server) shopTurnOnOrders(ctx context.Context, c *chat, kind string) error {
	if !c.p.Can(PermWorkflowEdit) || !c.p.Can(PermWorkflowPublish) {
		return c.say(ctx, s, c.t("wa.publish.denied", "org", c.tenant.Name))
	}
	type form struct{ kind, template, name string }
	forms := []form{{"order", "storefront-order", "Storefront orders"}}
	switch kind {
	case "enquiry":
		forms = []form{{"enquiry", "storefront-enquiry", "Storefront questions"}}
	case "callback":
		forms = []form{{"callback", "storefront-callback", "Storefront call-backs"}}
	}
	var actions []storefront.Action
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		sf, err := storefront.Get(ctx, tx, c.tenant.ID)
		if err != nil {
			return err
		}
		if kind == "" && sf.ServicesTable != nil {
			forms = append(forms, form{"booking", "storefront-booking", "Storefront bookings"})
		}
		actions, err = storefront.Actions(ctx, tx, c.tenant.ID)
		return err
	})
	if err != nil {
		return err
	}
	var on []string
	// What the order form takes, and whether it can be paid online now.
	payment, takes := "none", true
	for _, f := range forms {
		var have *uuid.UUID
		// The form as it is: one set up before (its areas and fees, name,
		// deposit, how it is paid) is only turned on, never set again.
		next := storefront.Action{Kind: f.kind}
		for _, a := range actions {
			if a.Builtin && a.Kind == f.kind {
				have, next = a.Workflow, a
			}
		}
		isNew, formID := next.ID == nil, next.ID
		next.ID, next.Enabled = nil, true // a built-in form is saved by its kind
		if have == nil {
			tpl, ok := templates.Default().Get(f.template)
			if !ok {
				continue
			}
			var wf uuid.UUID
			version := 1
			if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
				// One stopped before is put back, not made again.
				was, v, err := stoppedFormTx(ctx, tx, f.kind, formID)
				if err != nil || v > 0 {
					wf, version = was, v
					return err
				}
				wf, _, err = s.instantiateTx(ctx, tx, c.p, tpl, map[string]any{}, f.name, func(action, target string, detail map[string]any) error {
					return waAudit(ctx, tx, c.ch.Name(), c.p, action, target, detail)
				})
				return err
			}); err != nil {
				return err
			}
			state, needs, err := s.publishFromChat(ctx, c, wf, version)
			if err != nil {
				return c.say(ctx, s, c.t("wa.publish.failed", "reason", whatsapp.SafeText(publishRefused(err))))
			}
			if state != publishedNow {
				return c.say(ctx, s, s.publishReply(ctx, c, state, f.name, needs, wf))
			}
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
			if isNew && f.kind == "enquiry" || isNew && f.kind == "callback" {
				next.Payment = "none"
			} else if isNew {
				// Paid after we accept, where the money can be taken; else
				// when they collect or receive it.
				_, way, err := storefront.WayToPayTx(ctx, tx, "")
				if err != nil {
					return err
				}
				next.Payment, next.Options = "none", storefront.ActionOptions{Pickup: true}
				if way {
					next.Payment = "after_accept"
				}
			}
			a, err := storefront.SaveAction(ctx, tx, c.tenant.ID, next)
			if err != nil {
				return err
			}
			if a.Kind == "order" {
				if payment = a.Payment; payment != "none" {
					if takes, err = storefront.TakesMoneyTx(ctx, tx, a.Options.Connection); err != nil {
						return err
					}
				}
			}
			if sf, err := storefront.Get(ctx, tx, c.tenant.ID); err == nil && sf.PublishedVersion > 0 {
				if _, err := s.publishGated(ctx, tx, c.tenant.ID, c.p.Actor()); err != nil {
					return err
				}
			}
			return waAudit(ctx, tx, c.ch.Name(), c.p, "storefront.action_save", a.Kind, map[string]any{"enabled": true, "payment": a.Payment})
		}); err != nil {
			if reason, ok := publishRefusal(err); ok {
				return c.say(ctx, s, c.t("wa.shop.publish_failed", "reason", whatsapp.SafeText(reason)))
			}
			return err
		}
		on = append(on, f.kind)
	}
	if kind != "" {
		name := c.tenant.Name
		if c.data.Shop != nil && c.data.Shop.FrontName != "" {
			name = c.data.Shop.FrontName
		}
		return c.say(ctx, s, c.t("wa.front.form_on", "front", whatsapp.SafeText(name), "what", turnOnWord(kind)))
	}
	msg := c.t("wa.shop.orders_on")
	if slices.Contains(on, "booking") {
		msg += " " + c.t("wa.shop.bookings_on")
	}
	switch {
	case payment == "none":
		msg += "\n" + c.t("wa.shop.orders_no_paystack", "link", c.t("connect.hint", "service", "paystack"))
	case !takes:
		msg += "\n" + c.t("wa.shop.no_way_to_pay", "link", c.t("connect.hint", "service", "paystack"))
	}
	return c.say(ctx, s, msg)
}

// railNames are rails' display names, by connector id.
func (s *Server) railNames(c *chat, ids []string) []string {
	reg, err := s.Registry.For(connector.ManifestsOnly(context.Background()), c.tenant.ID.String())
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		name := id
		if err == nil {
			for _, k := range reg.List() {
				if k.Manifest.ID == id {
					name = k.Manifest.Name
				}
			}
		}
		out = append(out, name)
	}
	return out
}

// tablesProvisioning reports whether making a table now would first make
// the business's records project: data tables are on, and the project is
// not ready.
func (s *Server) tablesProvisioning(ctx context.Context, tenant uuid.UUID) bool {
	svc, err := s.tables()
	if err != nil {
		return false
	}
	st, err := svc.Status(ctx, tenant)
	return err == nil && st.Available && !st.Ready()
}
