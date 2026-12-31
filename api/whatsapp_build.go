package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/ai/builder"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/engine/wd"
	"github.com/israel-duff/taskiem/engine/wdtext"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/templates"
)

// Building over WhatsApp (spec 11.1 Build, SME tier; docs/whatsapp.md#build).
// "build every Friday text my customers who owe me" (or the same words
// without "build") runs the AI builder, templates first, in the
// background, under the person's own workflow.edit, the tenant's AI
// budget and the same rate limits as the web app. The draft comes back as
// plain numbered steps, never JSON; the template parameters the goal did
// not state are asked one by one; and it ends in an explicit "Save as
// draft? yes/no" (spec 11.5). Saving creates a draft version only:
// publishing still goes through the web app and its policies.

// waBuild is a build in progress in a chat session.
type waBuild struct {
	ID uuid.UUID `json:"id"`
	// Phase: building (the model is drafting), params (asking the
	// template's missing parameters), confirm (waiting for yes or no).
	Phase    string         `json:"phase"`
	Template string         `json:"template,omitempty"`
	Params   map[string]any `json:"params,omitempty"`
	Missing  []string       `json:"missing,omitempty"`
	// Asking is how many parameters were missing when the draft came.
	Asking int `json:"asking,omitempty"`
	// Once saved (N6): the draft, the settings still to ask, one at a
	// time, and its name.
	Workflow uuid.UUID `json:"workflow,omitempty"`
	Version  int       `json:"version,omitempty"`
	Name     string    `json:"name,omitempty"`
	Settings []string  `json:"settings,omitempty"`
}

const (
	buildBuilding = "building"
	buildParams   = "params"
	buildConfirm  = "confirm"
	// After saving (N6): asking its settings, then offering to publish.
	buildSettings = "settings"
	buildPublish  = "publish"
	// Saved, waiting for a connection: the next message is read as usual,
	// and "connect <service>" carries on with it (connect_links.go).
	buildBlocked = "blocked"
)

// waBuildPhrase recognises a goal written without "build": a schedule or
// an event followed by something to do ("every Friday text my customers
// who owe me", "when a customer pays send them a thank you").
var waBuildPhrase = regexp.MustCompile(`^(every|each|whenever|when|daily|weekly|monthly|once a|on the|at the end of|remind (me|my)|automate|automatically|text my|sms my|whatsapp my|message my|email my|send my|notify me|alert me|let me know|tell me when)\b`)

// createAgain is what makes "create … invoice …" something to build, not
// one invoice: a schedule, an event, or the word for what is built.
var createAgain = regexp.MustCompile(`(?i)\b(every|each|when|whenever|once|automatic(ally)?|automate|automation|workflow|remind(er|ers)?)\b|\b(daily|weekly|monthly|yearly|recurring)\b.*\binvoice`)

// createsInvoice reports whether a "create …" is one invoice to a saved
// "@name" ("create a 50k invoice for @ade for cleaning"), which the
// understanding engine reads as it does "send a 50k invoice to @ade".
func createsInvoice(text, cmd string) bool {
	if !strings.HasPrefix(cmd, "create ") || !strings.Contains(cmd, "invoice") || !strings.Contains(text, "@") || createAgain.MatchString(text) {
		return false
	}
	er := engineRead(text, chatActions, understanding.Options{})
	return er.Action == "money.invoice" && strings.HasPrefix(er.Values["who"], "@")
}

// waBuildGoal reports whether a message asks to build, and the goal.
func waBuildGoal(text, cmd string) (string, bool) {
	if createsInvoice(text, cmd) {
		return "", false
	}
	verb, _, _ := strings.Cut(cmd, " ")
	if verb == "build" || verb == "create" || verb == "automate" && cmd != "automate" {
		_, goal, _ := strings.Cut(strings.TrimSpace(text), " ")
		if verb == "automate" {
			goal = strings.TrimSpace(text)
		}
		return strings.TrimSpace(goal), true
	}
	if waBuildPhrase.MatchString(cmd) && len(strings.Fields(cmd)) >= 4 {
		return strings.TrimSpace(text), true
	}
	return "", false
}

func confirmSaveButtons(c *chat) []whatsapp.Button {
	return []whatsapp.Button{{ID: "yes", Title: c.t("button.yes_save")}, {ID: "no", Title: c.t("button.no")}}
}

// waStartBuild answers a build request.
func (s *Server) waStartBuild(ctx context.Context, c *chat, goal string) error {
	if !c.p.Can(PermWorkflowEdit) {
		return c.say(ctx, s, c.t("wa.build.denied", "org", c.tenant.Name))
	}
	if s.AI == nil || s.AI.Provider == nil {
		return c.say(ctx, s, c.t("wa.build.off"))
	}
	if s.Switches.AI(ctx) != nil {
		return c.say(ctx, s, c.t("ai.paused"))
	}
	// The plan's ai feature, as on /v1/ai.
	if err := s.Billing.Require(ctx, c.tenant.ID, billing.FeatureAI); err != nil {
		if fe := (*billing.FeatureError)(nil); errors.As(err, &fe) {
			return c.say(ctx, s, c.t("wa.build.plan", "org", c.tenant.Name))
		}
		return err
	}
	if goal == "" {
		return c.say(ctx, s, c.t("wa.build.what"))
	}
	if len(goal) > aiGoalMax {
		return c.say(ctx, s, c.t("wa.build.too_long", "max", strconv.Itoa(aiGoalMax)))
	}
	limit, used, err := s.aiBudget(ctx, c.tenant.ID)
	if err != nil {
		return err
	}
	if limit > 0 && used >= limit {
		s.Store.LimitHit(ctx, c.tenant.ID, "ai_monthly_tokens")
		return c.say(ctx, s, c.t("wa.build.budget", "org", c.tenant.Name))
	}
	// Per number and per tenant (shared with the web app): a phone cannot
	// spend the tenant's budget in a burst.
	if !s.limiter("wa-build:"+c.addr, 20*time.Second, 3).Allow() || !s.limiter("ai-build:"+c.tenant.ID.String(), 20*time.Second, 5).Allow() {
		return c.say(ctx, s, c.t("wa.build.too_many"))
	}
	who := aiActor{tenant: c.tenant.ID, actor: c.p.Actor(), actorType: c.p.ActorType(), ip: c.ch.Name(), user: c.p.UserID}
	ch, wa, addr, tenant, user := c.ch, c.wa, c.addr, c.tenant, c.p.UserID
	ready := make(chan struct{})
	req := aiBuildReq{Goal: goal}
	if c.lang.Tag != lang.EN {
		// The goal may be in the person's language: the model is told which.
		info, _ := lang.Lookup(c.lang.Tag)
		req.language = info.English
	}
	id, err := s.startAIBuild(ctx, who, req, ch.Name(), func(id uuid.UUID, prop *builder.Proposal, err error) {
		<-ready
		s.waBuildDone(ch, wa, addr, tenant, user, id, prop, err)
	})
	if err != nil {
		return err
	}
	defer close(ready)
	if err := s.saveSession(ctx, c, stateCollecting, chatData{Build: &waBuild{ID: id, Phase: buildBuilding}}, waPendingTTL); err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.build.working"))
}

// waBuildDone answers when a build finishes, if the person is still
// waiting for it.
func (s *Server) waBuildDone(ch chatChannel, wa *whatsapp.Platform, addr string, tenant tenantRef, user, id uuid.UUID, prop *builder.Proposal, buildErr error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := &chat{ch: ch, wa: wa, addr: addr, tenant: tenant}
	var err error
	if c.p, err = s.principalOf(ctx, tenant.ID, user); err != nil {
		return // no longer a member: nothing to tell
	}
	c.lang = s.chooseLang(ctx, tenant.ID, addr, "")
	if err := s.loadSession(ctx, c); err != nil {
		s.Logger.Error("whatsapp build: loading the session", "err", err)
		return
	}
	if c.data.Build == nil || c.data.Build.ID != id || c.data.Build.Phase != buildBuilding {
		return // cancelled, or replaced by another command
	}
	if err := s.waBuildAnswer(ctx, c, prop, buildErr); err != nil {
		s.Logger.Error("whatsapp build: answering", "build", id, "err", err)
	}
}

func (s *Server) waBuildAnswer(ctx context.Context, c *chat, prop *builder.Proposal, buildErr error) error {
	fail := func(msg string) error {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, msg)
	}
	switch {
	case errors.Is(buildErr, ai.ErrBudgetExhausted):
		return fail(c.t("wa.build.budget_ran_out"))
	case errors.Is(buildErr, builder.ErrRefused):
		return fail(c.t("wa.build.refused"))
	case buildErr != nil || prop == nil:
		return fail(c.t("wa.build.failed", "link", s.waLink(c, "/workflows")))
	case !prop.Valid():
		return fail(c.t("wa.build.invalid", "link", s.waLink(c, "/workflows")))
	}
	b := &waBuild{ID: c.data.Build.ID, Params: map[string]any{}}
	var head strings.Builder
	headID, headKV := "wa.build.head", []string{}
	if prop.Template != nil {
		b.Template = prop.Template.ID
		headID, headKV = "wa.build.head_template", []string{"template", whatsapp.SafeText(prop.Template.Title)}
		for k, v := range prop.Template.Params {
			b.Params[k] = v
		}
		if prop.Template.Instantiated {
			b.Missing = append(b.Missing, prop.Template.Missing...)
		}
	}
	head.WriteString(c.t(headID, headKV...) + "\n\n")
	tplID := ""
	if prop.Template != nil {
		tplID = prop.Template.ID
	}
	steps, err := plainSteps(prop.Definition, tplID, s, c)
	if err != nil {
		return fail(c.t("wa.build.unreadable", "link", s.waLink(c, "/workflows")))
	}
	head.WriteString(steps)
	if notes := buildNotes(c, prop); notes != "" {
		head.WriteString("\n\n" + notes)
	}
	if len(b.Missing) > 0 {
		tpl, _ := templates.Default().Get(b.Template)
		b.Phase, b.Asking = buildParams, len(b.Missing)
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Build: b}, waPendingTTL); err != nil {
			return err
		}
		head.WriteString("\n\n" + c.t("wa.build.need_details", "count", strconv.Itoa(len(b.Missing))) + "\n\n")
		head.WriteString(paramPrompt(tpl, b.Missing[0], 1, len(b.Missing)))
		return c.say(ctx, s, head.String())
	}
	b.Phase = buildConfirm
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Build: b}, waPendingTTL); err != nil {
		return err
	}
	head.WriteString("\n\n" + c.t("wa.build.save_question"))
	return c.say(ctx, s, head.String(), confirmSaveButtons(c)...)
}

// waLink is " at <url>" when the deployment has a public URL.
func (s *Server) waLink(c *chat, path string) string {
	if s.PublicURL == "" {
		return ""
	}
	return c.t("wa.link_at", "url", s.PublicURL+path)
}

// plainSteps reads a definition aloud for a message, bounded to fit one.
func plainSteps(doc []byte, template string, s *Server, c *chat) (string, error) {
	def, err := wd.Load(doc)
	if err != nil {
		return "", err
	}
	// The read-back: its tool with the command it would be given, and a
	// recipe's companion (review M6, 2).
	prop, err := json.Marshal(map[string]any{"definition": json.RawMessage(doc), "template": map[string]any{"id": template, "params": map[string]any{}, "missing": []string{}}})
	if err != nil {
		return "", err
	}
	lines := s.readBackOf(context.Background(), c.tenant.ID, prop, uuid.Nil, c.lang.Tag)
	if len(lines) == 0 {
		return "", errors.New("the draft cannot be read back")
	}
	return plainStepsText(def.Name, lines, func(n int) string { return c.t("wa.build.more_steps", "count", strconv.Itoa(n)) }), nil
}

// The read-back's bounds in one message: 25 steps, 3200 bytes.
const (
	plainMaxLines = 25
	plainMaxBytes = 3200
)

// plainStepsText is a read-back as one message: the name, the steps, and
// the tool's lines (the trailing ones, "•" at the top level), which are
// always kept, so a long draft never loses who may use its tool (review
// M6, 6); steps beyond the bounds are counted (more), and a line too long
// is cut at a character, never inside one.
func plainStepsText(name string, lines []wdtext.Line, more func(int) string) string {
	tail := len(lines)
	for tail > 0 && lines[tail-1].Depth == 0 && lines[tail-1].Number == "•" {
		tail--
	}
	steps, tool := lines[:tail], lines[tail:]
	head := "*" + whatsapp.SafeText(wdtext.Text([]wdtext.Line{{Text: name}})) + "*\n"
	toolText := ""
	if len(tool) > 0 {
		toolText = "\n" + whatsapp.SafeText(wdtext.Text(tool))
	}
	room := plainMaxBytes - len(head) - len(toolText) - 80 // the count of steps left out
	var kept []wdtext.Line
	used := 0
	for i, l := range steps {
		if i == plainMaxLines {
			break
		}
		one := whatsapp.SafeText(wdtext.Text([]wdtext.Line{l}))
		if used+len(one)+1 > room {
			if len(kept) == 0 && room > 0 {
				// One step longer than the message: its start, whole characters.
				l.Text = cutBytesAtRune(l.Text, room/2)
				kept = append(kept, l)
			}
			break
		}
		kept = append(kept, l)
		used += len(one) + 1
	}
	out := head + whatsapp.SafeText(wdtext.Text(kept))
	if n := len(steps) - len(kept); n > 0 {
		out += "\n" + more(n)
	}
	return out + toolText
}

// cutBytesAtRune is s cut to at most n bytes at a character's end, with "…".
func cutBytesAtRune(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := 0
	for i := range s {
		if i > n {
			break
		}
		cut = i
	}
	return s[:cut] + "…"
}

// outputTitleAt is the title of the output a warning's path names
// (/outputs/0), its name where it has none.
func outputTitleAt(doc []byte, path string) string {
	var d struct {
		Outputs []struct {
			Name  string `json:"name"`
			Title string `json:"title"`
		} `json:"outputs"`
	}
	i, err := strconv.Atoi(strings.TrimPrefix(path, "/outputs/"))
	if err != nil || json.Unmarshal(doc, &d) != nil || i < 0 || i >= len(d.Outputs) {
		return "?"
	}
	if d.Outputs[i].Title != "" {
		return d.Outputs[i].Title
	}
	return d.Outputs[i].Name
}

// buildNotes are the warnings a person should read before saving, and
// the tenant variables a template reads, in plain words.
func buildNotes(c *chat, prop *builder.Proposal) string {
	var notes []string
	for _, w := range prop.Warnings {
		switch w.Kind {
		case "policy":
			// A customers' tool showing something the business keeps is
			// said in its own words, with the output (review M6, 1).
			if w.Rule == builder.RuleCustomerToolPrivate {
				notes = append(notes, c.t("wa.build.warn_customer_output", "output", whatsapp.SafeText(outputTitleAt(prop.Definition, w.Path))))
				continue
			}
			notes = append(notes, c.t("wa.build.warn_policy"))
		case "test":
			notes = append(notes, c.t("wa.build.warn_test"))
		}
	}
	if prop.Template != nil {
		if tpl, ok := templates.Default().Get(prop.Template.ID); ok && len(tpl.Variables) > 0 {
			var names []string
			for _, v := range tpl.Variables {
				names = append(names, v.Name)
			}
			notes = append(notes, c.t("wa.build.variables", "names", strings.Join(names, ", ")))
		}
	}
	if len(notes) > 4 {
		notes = notes[:4]
	}
	// What it needs before it can run, in the chat's language.
	var needs []string
	for _, n := range prop.Needs {
		needs = append(needs, "• "+needMessage(c.lang.Tag, n.Kind, n.Problem, n.Service, n.Name))
	}
	if len(needs) > 0 {
		notes = append(notes, c.t("wa.build.needs")+"\n"+strings.Join(dedupe(needs), "\n"))
	}
	return strings.Join(dedupe(notes), "\n")
}

func dedupe(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// paramPrompt asks for one template parameter.
func paramPrompt(tpl *templates.Template, name string, i, n int) string {
	p, ok := tpl.Param(name)
	if !ok {
		return name + "?"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d/%d. *%s*: %s", i, n, p.Title, p.Description)
	switch p.Type {
	case "time":
		b.WriteString(" (a time, like 9:30 or 5pm)")
	case "weekday":
		b.WriteString(" (a day, like Friday)")
	case "boolean":
		b.WriteString(" (yes or no)")
	}
	if len(p.Enum) > 0 {
		b.WriteString(" One of: " + strings.Join(p.Enum, ", ") + ".")
	}
	if p.Example != nil && p.Type != "boolean" {
		fmt.Fprintf(&b, "\nFor example: %v", p.Example)
	}
	return b.String()
}

// waBuildReply handles a message while a build is in progress.
func (s *Server) waBuildReply(ctx context.Context, c *chat, text, cmd string) error {
	b := c.data.Build
	switch b.Phase {
	case buildBuilding:
		return c.say(ctx, s, c.t("wa.build.still_drafting"))
	case buildParams:
		return s.waBuildParam(ctx, c, text)
	case buildConfirm:
		switch cmd {
		case "yes", "y", "save", "yes, save draft", "ok", "okay":
			return s.waBuildSave(ctx, c)
		case "no", "n":
			if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
				return err
			}
			return c.say(ctx, s, c.t("wa.build.not_saved"))
		}
		return c.say(ctx, s, c.t("wa.build.save_reminder"), confirmSaveButtons(c)...)
	case buildSettings:
		return s.waBuildSetting(ctx, c, text)
	case buildPublish:
		return s.waBuildPublishAnswer(ctx, c, cmd)
	case buildBlocked:
		c.blocked = b.Workflow
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return s.waCommand(ctx, c)
	}
	return s.saveSession(ctx, c, stateIdle, chatData{}, 0)
}

// waBuildParam takes the answer for the next missing parameter; with the
// last one, the template is filled again and checked, the proposal
// updated, and the steps shown for confirmation.
func (s *Server) waBuildParam(ctx context.Context, c *chat, text string) error {
	b := c.data.Build
	tpl, ok := templates.Default().Get(b.Template)
	if !ok || len(b.Missing) == 0 {
		return s.saveSession(ctx, c, stateIdle, chatData{}, 0)
	}
	if tpl.Hidden() {
		// Taken down while its details were asked for.
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.build.template_down", "name", whatsapp.SafeText(tpl.Title)))
	}
	if !c.p.Can(PermWorkflowEdit) {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.build.denied_now", "org", c.tenant.Name))
	}
	total := max(b.Asking, len(b.Missing))
	name := b.Missing[0]
	p, _ := tpl.Param(name)
	v, err := p.Coerce(text)
	if err != nil {
		return c.say(ctx, s, c.t("wa.run.does_not_fit", "reason", err.Error(), "prompt", paramPrompt(tpl, name, total-len(b.Missing)+1, total)))
	}
	if b.Params == nil {
		b.Params = map[string]any{}
	}
	b.Params[name] = v
	b.Missing = b.Missing[1:]
	if len(b.Missing) > 0 {
		if err := s.saveSession(ctx, c, stateCollecting, chatData{Build: b}, waPendingTTL); err != nil {
			return err
		}
		return c.say(ctx, s, paramPrompt(tpl, b.Missing[0], total-len(b.Missing)+1, total))
	}
	doc, err := tpl.Instantiate(b.Params, "")
	if err != nil {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.build.details_misfit", "reason", whatsapp.SafeText(err.Error())))
	}
	if probs := s.check(ctx, c.tenant.ID, doc); len(probs) > 0 {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.build.details_invalid", "problem", whatsapp.SafeText(problemText(probs[0])), "link", s.waLink(c, "/workflows")))
	}
	params, _ := json.Marshal(b.Params)
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE ai_builds SET proposal = jsonb_set(jsonb_set(jsonb_set(proposal, '{definition}', $2::jsonb), '{template,params}', $3::jsonb),
			'{template,missing}', '[]'::jsonb) WHERE id = $1 AND status = 'proposed'`, b.ID, doc, params)
		if err == nil && tag.RowsAffected() != 1 {
			err = pgx.ErrNoRows
		}
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
			return err
		}
		return c.say(ctx, s, c.t("wa.build.gone"))
	}
	if err != nil {
		return err
	}
	b.Phase = buildConfirm
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Build: b}, waPendingTTL); err != nil {
		return err
	}
	steps, err := plainSteps(doc, b.Template, s, c)
	if err != nil {
		return err
	}
	return c.say(ctx, s, c.t("wa.build.with_details", "steps", steps), confirmSaveButtons(c)...)
}

// waBuildSave saves the confirmed proposal as a draft in the person's
// name: workflow.edit is checked again, nothing is published.
func (s *Server) waBuildSave(ctx context.Context, c *chat) error {
	b := c.data.Build
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if !c.p.Can(PermWorkflowEdit) {
		return c.say(ctx, s, c.t("wa.build.denied_save", "org", c.tenant.Name))
	}
	var wf uuid.UUID
	var version int
	var name string
	var specs []builder.TableSpec
	var rec *recipeInstall
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		var err error
		var doc []byte
		wf, version, doc, rec, err = s.saveAIBuildTx(ctx, tx, c.p, b.ID, "", nil, func(action, target string, detail map[string]any) error {
			return waAudit(ctx, tx, c.ch.Name(), c.p, action, target, detail)
		})
		if err == nil {
			var d struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(doc, &d)
			name = d.Name
			// New tables the draft needs, made next (N6).
			var raw []byte
			if err = tx.QueryRow(ctx, `SELECT COALESCE(proposal->'tables', '[]') FROM ai_builds WHERE id = $1`, b.ID).Scan(&raw); err == nil {
				err = json.Unmarshal(raw, &specs)
			}
		}
		return err
	})
	if le, ok := runtime.IsLimit(err); ok {
		return c.say(ctx, s, c.t("wa.build.limit", "reason", le.Message))
	}
	if down := (*templateDown)(nil); errors.As(err, &down) {
		return c.say(ctx, s, c.t("wa.build.template_down", "name", whatsapp.SafeText(down.tpl.Title)))
	}
	if errors.Is(err, errConflict) || errors.Is(err, pgx.ErrNoRows) {
		return c.say(ctx, s, c.t("wa.build.gone"))
	}
	// A version saved since the build started changes the same parts:
	// choosing between them is for the web app. Nothing was written, so
	// the build is still a proposal.
	if mc := (*mergeConflict)(nil); errors.As(err, &mc) {
		return c.say(ctx, s, c.t("wa.build.changed", "version", strconv.Itoa(mc.latest), "link", s.waLink(c, "/workflows/"+wf.String())))
	}
	if err != nil {
		return err
	}
	msg := c.t("wa.build.saved", "name", whatsapp.SafeText(name), "link", s.waLink(c, "/workflows/"+wf.String()))
	// A tool: the word it was given (the next free one when its own was
	// taken), and the schedule a recipe brought (review M6, 2).
	if rec != nil && rec.Changed {
		msg += "\n" + c.t("wa.build.tool_taken", "asked", "/"+rec.Asked, "command", "/"+rec.Command)
	}
	if rec != nil && rec.Companion != nil {
		msg += "\n" + c.t("wa.build.tool_companion", "name", whatsapp.SafeText(rec.Companion.Name))
	}
	// Then chat goes on: its tables, its settings, publishing.
	next, err := s.waBuildFinish(ctx, c, &waBuild{ID: b.ID, Workflow: wf, Version: version, Name: name}, specs)
	if err != nil {
		return err
	}
	return c.say(ctx, s, msg+"\n\n"+next)
}

// problemText is a check's problem as a person reads it: its plain words,
// else its message (N5).
func problemText(p problem) string {
	if p.Plain != "" {
		return p.Plain
	}
	return p.Message
}
