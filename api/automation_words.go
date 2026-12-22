package api

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Automations in people's words (VC5, docs/spec/build-plan-voice-more.md):
// "did Salary reminders run?" is answered with its last run; "what ran
// today?" and "did anything fail?" with the day's runs. Running one is the
// chat's own "run <name>", held for Run when said (voice_commands.go).

var (
	// ranTodayRe: "what ran today", "what has run today", "did anything
	// fail", "what failed today", "how are my automations".
	ranTodayRe = regexp.MustCompile(`(?i)^(?:what\s+(?:ran|has\s+run|have\s+run|run)(?:\s+today)?|what\s+(?:failed|has\s+failed)(?:\s+today)?|did\s+anything\s+fail(?:\s+today)?|(?:how\s+are\s+)?my\s+automations(?:\s+today)?|how\s+did\s+my\s+automations\s+do(?:\s+today)?)$`)
	// didRunRe: "did Salary reminders run (today)", "has the daily summary
	// run", "when did Salary reminders last run".
	didRunRe = regexp.MustCompile(`(?i)^(?:did|has|have)\s+(?:the\s+|my\s+)?(.{1,80}?)\s+(?:run|ran|gone\s+out|go\s+out)(?:\s+today|\s+yet)?$|^when\s+did\s+(?:the\s+|my\s+)?(.{1,80}?)\s+(?:last\s+)?run$`)
	// runAutoRe: "run Salary reminders", "start the daily summary".
	runAutoRe = regexp.MustCompile(`(?i)^\s*(?:please\s+)?(?:run|start)\s+(?:the\s+|my\s+)?(.{2,80}?)(?:\s+now)?$`)
)

// voicePaysStaff reports whether words pay salaries ("run payroll", "pay
// salaries for March"), not an automation named for them ("run Salary
// reminders").
func voicePaysStaff(words string) bool {
	loc := voicePayroll.FindStringIndex(words)
	if loc == nil {
		return false
	}
	rest := strings.Fields(strings.ToLower(strings.Trim(words[loc[1]:], " ?!.,")))
	return len(rest) == 0 || !automationNouns[rest[0]]
}

// automationNouns follow a payroll word in an automation's name.
var automationNouns = map[string]bool{"reminder": true, "reminders": true, "report": true, "reports": true, "summary": true,
	"alert": true, "alerts": true, "automation": true, "workflow": true, "notice": true, "notices": true, "message": true, "messages": true}

// waAutomationWords answers the questions; false for any other words.
func (s *Server) waAutomationWords(ctx context.Context, c *chat, text string) (bool, error) {
	t := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), "?!."))
	switch {
	case ranTodayRe.MatchString(t):
		return true, s.waStatus(ctx, c)
	case didRunRe.MatchString(t):
		// Only of an automation the business has: "did the payment go
		// out?" is not one.
		m := didRunRe.FindStringSubmatch(t)
		if !s.automationCalled(ctx, c, m[1]+m[2], false) {
			return false, nil
		}
		return true, s.waDidRun(ctx, c, m[1]+m[2])
	}
	return false, nil
}

// waDidRun says an automation's last run: when and how it ended.
func (s *Server) waDidRun(ctx context.Context, c *chat, name string) error {
	if !c.p.Can(PermRunRead) {
		return c.say(ctx, s, c.t("wa.status.denied", "org", c.tenant.Name))
	}
	key := matchKey(name)
	type run struct {
		name, status string
		at           time.Time
		ok           bool
	}
	var exact, partial []run
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT w.name, r.status, COALESCE(r.ended_at, r.started_at), r.id IS NOT NULL FROM workflows w
			LEFT JOIN LATERAL (SELECT id, status, started_at, ended_at FROM runs WHERE workflow_id = w.id AND ($1 = '' OR environment = $1)
				ORDER BY started_at DESC LIMIT 1) r ON true
			ORDER BY w.name`, c.p.Environment)
		if err != nil {
			return err
		}
		all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (run, error) {
			var x run
			var st *string
			var at *time.Time
			err := r.Scan(&x.name, &st, &at, &x.ok)
			if st != nil {
				x.status = *st
			}
			if at != nil {
				x.at = *at
			}
			return x, err
		})
		for _, x := range all {
			n := matchKey(x.name)
			switch {
			case n == key:
				exact = append(exact, x)
			case key != "" && strings.Contains(n, key):
				partial = append(partial, x)
			}
		}
		return err
	})
	if err != nil {
		return err
	}
	if len(exact) == 0 {
		exact = partial
	}
	switch {
	case len(exact) == 0:
		return c.say(ctx, s, c.t("wa.auto.none_called", "name", whatsapp.SafeText(name)))
	case len(exact) > 1:
		names := make([]string, 0, 5)
		for _, x := range exact[:min(5, len(exact))] {
			names = append(names, "• "+whatsapp.SafeText(x.name))
		}
		return c.say(ctx, s, c.t("wa.run.which", "list", strings.Join(names, "\n")))
	}
	x := exact[0]
	if !x.ok {
		return c.say(ctx, s, c.t("wa.auto.never_ran", "name", whatsapp.SafeText(x.name)))
	}
	// In the business's time (Lagos), with the day when not today.
	at, now := x.at.In(lagos()), time.Now().In(lagos())
	when := at.Format("15:04")
	if at.Format("2006-01-02") != now.Format("2006-01-02") {
		when = at.Format("2 Jan 15:04")
	}
	return c.say(ctx, s, c.t("wa.auto.last_ran", "name", whatsapp.SafeText(x.name), "time", when, "status", c.t("run.status."+x.status)))
}

// automationCalled reports whether an automation of the business is
// called that, or has it in its name; deployed only, when it is to run.
func (s *Server) automationCalled(ctx context.Context, c *chat, name string, deployed bool) bool {
	key := matchKey(name)
	if key == "" {
		return false
	}
	q := `SELECT EXISTS (SELECT 1 FROM workflows w WHERE position($1 in trim(regexp_replace(lower(w.name), '[^a-z0-9]+', ' ', 'g'))) > 0`
	if deployed {
		q += ` AND EXISTS (SELECT 1 FROM deployments d WHERE d.workflow_id = w.id)`
	}
	found := false
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant.ID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, q+`)`, key).Scan(&found)
	})
	return found
}
