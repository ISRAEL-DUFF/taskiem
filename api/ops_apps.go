package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Business apps, Taskiem's own people (docs/spec/business-apps.md §9.7,
// §11.3; decision 0101): who the company is, checked before anyone can add
// its app; what changed since, when it is something people were told
// (its name, its word, its web address, what it may see); and stopping an
// app that harms people, with words both sides are told.

// opsBusinessApp is an app as the operators' list shows it: the version that
// waits, or its latest.
type opsBusinessApp struct {
	Tenant      uuid.UUID         `json:"tenant"`
	Business    string            `json:"business"`
	Status      string            `json:"status"`
	CheckedAs   *string           `json:"checked_as,omitempty"`
	CheckedAt   *time.Time        `json:"checked_at,omitempty"`
	StoppedAt   *time.Time        `json:"stopped_at,omitempty"`
	StoppedNote *string           `json:"stopped_note,omitempty"`
	LiveVersion *int              `json:"live_version,omitempty"`
	Version     int               `json:"version"`
	State       string            `json:"state"`
	Why         []string          `json:"why"`
	Tried       []bizapps.Tried   `json:"tried"`
	Document    *bizapps.Document `json:"document"`
	Hosts       []string          `json:"hosts"`
	PublishedBy string            `json:"published_by"`
	PublishedAt time.Time         `json:"published_at"`
	// Licence is what the company showed for a service that needs one, and
	// LookAgain the day (2027-06-30) Taskiem looks at it again; LookDue when
	// that is within 30 days, or over.
	Licence   *string `json:"licence,omitempty"`
	LookAgain string  `json:"look_again,omitempty"`
	LookDue   bool    `json:"look_due"`
	// RefusedNote is why the last version refused before this one was.
	RefusedNote *string    `json:"refused_note,omitempty"`
	RefusedAt   *time.Time `json:"refused_at,omitempty"`
}

func scanOpsBusinessApp(row pgx.CollectableRow) (opsBusinessApp, error) {
	var a opsBusinessApp
	var doc []byte
	var look *time.Time
	if err := row.Scan(&a.Tenant, &a.Business, &a.Status, &a.CheckedAs, &a.CheckedAt, &a.StoppedAt, &a.StoppedNote, &a.LiveVersion,
		&a.Version, &a.State, &a.Why, &a.Tried, &doc, &a.Hosts, &a.PublishedBy, &a.PublishedAt,
		&a.Licence, &look, &a.LookDue, &a.RefusedNote, &a.RefusedAt); err != nil {
		return a, err
	}
	if look != nil {
		a.LookAgain = look.Format(time.DateOnly)
	}
	var err error
	a.Document, err = bizapps.Parse(doc)
	return a, err
}

// opsApps is GET /v1/ops/apps?waiting=1: the apps that wait for Taskiem's
// people, or whose licence is to be looked at again within 30 days; or
// every one.
func (s *Server) opsApps(w http.ResponseWriter, r *http.Request) {
	var list []opsBusinessApp
	err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
		rows, err := tx.Query(r.Context(), `SELECT * FROM taskiem_ops_apps($1)`, r.URL.Query().Get("waiting") == "1")
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, scanOpsBusinessApp)
		return err
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": nonNil(list)})
}

// opsAppAction is POST /v1/ops/apps/{tenant}/{action} {version, words,
// licence, look_again}: approve the version that waits (words: the company's
// registered name, as it was checked; licence and look_again, if its service
// needs one, left as they are when not sent), look (the same of an app that
// is live, when the day to look again has come), refuse it (why), stop the app (why, told to people) or
// resume it. Each with the operator's passkey.
func (s *Server) opsAppAction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenant, err := uuid.Parse(chi.URLParam(r, "tenant"))
	action := chi.URLParam(r, "action")
	if err != nil || !slices.Contains([]string{"approve", "look", "refuse", "stop", "resume"}, action) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var req struct {
		Version   int        `json:"version"`
		Words     string     `json:"words"`
		Licence   *string    `json:"licence"`
		LookAgain *string    `json:"look_again"`
		StepUp    *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	req.Words = strings.Join(strings.Fields(req.Words), " ")
	if action != "resume" && req.Words == "" {
		writeErr(w, http.StatusUnprocessableEntity, map[string]string{"approve": "write the company's registered name, as you checked it", "look": "write the company's registered name, as you checked it", "refuse": "say why: the company is told", "stop": "say why: the company and people who added it are told"}[action])
		return
	}
	checks := action == "approve" || action == "look"
	if checks {
		if m := s.licenceProblem(req.Licence, req.LookAgain, action == "look"); m != "" {
			writeErr(w, http.StatusUnprocessableEntity, m)
			return
		}
	}
	// Looking again is approving again: the same passkey, and the same line
	// in the audit log.
	op := "ops.app." + action
	if action == "look" {
		op = "ops.app.approve"
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, op, tenant.String()) {
		return
	}
	o := operatorFrom(ctx)
	handle := ""
	var was businessAppRow
	var v appVersionRow
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(tenant); err != nil {
			return err
		}
		if action == "approve" || action == "refuse" {
			// Locked: its business may be closing it, or sending another.
			var err error
			if was, err = loadBusinessApp(ctx, tx, tenant, true); err != nil {
				return err
			}
			vs, err := appVersions(ctx, tx, tenant, `state = 'waiting'`)
			if err != nil {
				return err
			}
			if len(vs) == 0 || vs[0].Version != req.Version {
				return fmt.Errorf("%w: that version does not wait any more; open the list again", errConflict)
			}
			v = vs[0]
			handle = v.Doc.Handle
			if _, err := tx.Exec(ctx, `UPDATE business_app_versions SET decided_by = $3, decided_at = now(), decided_note = $4, state = CASE WHEN $5 THEN 'refused' ELSE state END
				WHERE tenant_id = $1 AND version = $2`, tenant, req.Version, o.Email, cutRunes(req.Words, 500), action == "refuse"); err != nil {
				return err
			}
			if action == "approve" {
				if _, err := tx.Exec(ctx, `SELECT taskiem_app_moderate($1, 'check', $2, $3)`, tenant, req.Words, o.Email); err != nil {
					return err
				}
				if err := appGoLiveTx(ctx, tx, tenant, req.Version, "taskiem"); err != nil {
					return err
				}
			} else {
				// The word it asked for goes back: to the live app's, or free.
				lives, err := appVersions(ctx, tx, tenant, `state = 'live'`)
				if err != nil {
					return err
				}
				switch {
				case len(lives) == 0:
					if _, err := tx.Exec(ctx, `SELECT taskiem_app_handle_mark($1, false)`, tenant); err != nil {
						return err
					}
				case lives[0].Doc.Handle != handle:
					h := lives[0].Doc.Handle
					if _, err := tx.Exec(ctx, `SELECT taskiem_app_handle_claim($1, $2, $3)`, tenant, h, bizapps.FoldHandle(h)); err != nil {
						return err
					}
				}
			}
		} else {
			does := action
			if action == "look" {
				if a, err := loadBusinessApp(ctx, tx, tenant, true); err != nil {
					return err
				} else if a.Live == nil || a.Status == "closed" {
					return fmt.Errorf("%w: this app is not live", errConflict)
				}
				does = "check"
			}
			if _, err := tx.Exec(ctx, `SELECT taskiem_app_moderate($1, $2, $3, $4)`, tenant, does, req.Words, o.Email); err != nil {
				return err
			}
		}
		detail := map[string]any{"version": req.Version, "words": req.Words, "via": "console"}
		if checks && (req.Licence != nil || req.LookAgain != nil) {
			if _, err := tx.Exec(ctx, `SELECT taskiem_app_licence($1, $2, $3, $4)`, tenant, req.Licence, req.LookAgain, o.Email); err != nil {
				return err
			}
			detail["licence"], detail["look_again"] = strOr(req.Licence), strOr(req.LookAgain)
		}
		if action == "look" {
			detail["again"] = true
		}
		if err := tenantAudit(r, tx, tenant, "taskiem", "app."+action, "app", detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), op, tenant.String(), detail)
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	title, body := "", ""
	switch action {
	case "approve":
		title, body = appApproved(was, v)
		if v.Share == nil || was.Live == nil {
			s.background(ctx, "app to git", func(ctx context.Context) { s.proposeAppToGit(ctx, tenant, v.Version, v.Doc, v.By) })
		}
	case "refuse":
		title, body = "Your app needs a change", req.Words
	case "stop":
		title, body = "Taskiem has paused your app", req.Words
	case "resume":
		title, body = "Your app is back", "People can use it again."
	}
	if title != "" {
		s.background(ctx, "app decided", func(ctx context.Context) { s.tellOwnersAt(ctx, tenant, title, body, "/app") })
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant": tenant, "action": action})
}

// licenceProblem is why a licence and the day to look at it again cannot be
// written down; "" when they can. must: a day is said, or that there is
// none.
func (s *Server) licenceProblem(licence, look *string, must bool) string {
	if licence != nil {
		if *licence = strings.Join(strings.Fields(*licence), " "); len([]rune(*licence)) > 200 {
			return "make the licence shorter: 200 letters at most"
		}
	}
	if look == nil {
		if must {
			return "say on which day to look again, or leave it empty when there is no need"
		}
		return ""
	}
	if *look == "" {
		return ""
	}
	today := s.appToday()
	if d, err := time.Parse(time.DateOnly, *look); err != nil || !d.After(today) || d.After(today.AddDate(10, 0, 0)) {
		return "choose a day to look again after today, within ten years"
	}
	return ""
}

// appApproved is what a business is told of a version that was let through:
// who has it now, for it may be for some people first, or for an app that
// does not answer.
func appApproved(was businessAppRow, v appVersionRow) (title, body string) {
	word := "/" + v.Doc.Handle
	switch {
	case was.StoppedAt != nil:
		return "Your app was approved", fmt.Sprintf("Version %d of %s was approved. Nobody can use it while Taskiem has it paused.", v.Version, word)
	case was.Status == "paused":
		return "Your app was approved", fmt.Sprintf("Version %d of %s was approved. People can use it once you let your app answer again.", v.Version, word)
	case was.Live != nil && v.Share != nil && *v.Share == 0:
		return "Your new version was approved", fmt.Sprintf("Your own people have version %d of %s now. Give it to everyone when you are ready.", v.Version, word)
	case was.Live != nil && v.Share != nil:
		return "Your new version was approved", fmt.Sprintf("Some people have version %d of %s now. Give it to everyone when you are ready.", v.Version, word)
	}
	return "Your app is live", "People can add " + word + " in their Taskiem chat now."
}
