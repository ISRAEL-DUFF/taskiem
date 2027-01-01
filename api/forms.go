package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/publicnames"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/wd"
)

// Hosted forms (docs/forms.md): the organisation's forms and their
// settings, one-time links, submissions and their files, and the forms
// members fill in in the app (members forms, and form steps addressed to
// a role).

// formsDeployable refuses deploying a definition whose forms this
// deployment cannot serve, or which the organisation may not put live.
func (s *Server) formsDeployable(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, d *wd.Definition) error {
	trigger := d.Trigger.Type == "form"
	var steps []*wd.Step
	var walk func([]*wd.Step)
	walk = func(list []*wd.Step) {
		for _, st := range list {
			if st.Type == "form" && st.Form != nil {
				steps = append(steps, st)
			}
			for _, c := range st.Children() {
				walk(c)
			}
		}
	}
	walk(d.Steps)
	if !trigger && len(steps) == 0 {
		return nil
	}
	if s.Forms == nil {
		return fmt.Errorf("%w: forms are not set up on this Taskiem yet. Ask whoever runs it to turn them on", errConflict)
	}
	files := false
	for _, st := range steps {
		files = files || wd.HasFileFields(st.Form.Schema)
	}
	if trigger {
		f, err := d.FormTriggerConfig()
		if err != nil {
			return fmt.Errorf("%w: %w", errBadRequest, err)
		}
		if err := publicnames.CheckDisplayName(f.Title); err != nil {
			return fmt.Errorf("%w: %s", errBadRequest, titleRefusal(f.Title, err))
		}
		raw, _ := d.InputsSchema()
		schema, _ := raw.(map[string]any)
		files = files || wd.HasFileFields(schema)
		if f.Access == "public" {
			var confirmed bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id
				WHERE m.tenant_id = $1 AND m.role = 'owner' AND u.email_verified_at IS NOT NULL)`, tenant).Scan(&confirmed); err != nil {
				return err
			}
			if !confirmed {
				return fmt.Errorf("%w: confirm the organisation's email before putting a public form live", errConflict)
			}
		}
	}
	if files && s.Forms.Scanner == nil {
		return fmt.Errorf("%w: this form asks for files, and this Taskiem has nothing to check them for viruses yet. Take the file questions out, or ask whoever runs it to set that up", errConflict)
	}
	return nil
}

// titleRefusal says what is wrong with a form's title, and what to do.
func titleRefusal(title string, err error) string {
	n := len([]rune(strings.TrimSpace(title)))
	switch {
	case errors.Is(err, publicnames.ErrProtected):
		_, name, _ := strings.Cut(plainError(err), ": ")
		return "the form's title has " + name + " in it, a name only its owner may use. Choose another title"
	case n == 0:
		return "the form has no title. Give it one"
	case n > publicnames.MaxDisplayNameLen:
		return fmt.Sprintf("the form's title has %d letters. Make it %d or fewer", n, publicnames.MaxDisplayNameLen)
	case hasLinkText(title) || strings.Contains(err.Error(), "link or email"):
		return "the form's title has a link or an email address in it. Take it out"
	}
	return "the form's title has a letter that cannot be shown. Type the title again"
}

type formOut struct {
	ID             uuid.UUID  `json:"id"`
	PublicID       string     `json:"public_id"`
	WorkflowID     uuid.UUID  `json:"workflow_id"`
	Workflow       string     `json:"workflow"`
	Environment    string     `json:"environment"`
	Version        int        `json:"version"`
	Title          string     `json:"title"`
	Access         string     `json:"access"`
	Status         string     `json:"status"`
	OpensAt        *time.Time `json:"opens_at"`
	ClosesAt       *time.Time `json:"closes_at"`
	MaxSubmissions *int       `json:"max_submissions"`
	Submissions    int        `json:"submissions"`
	Week           int        `json:"submissions_this_week"`
	ClosedMessage  *string    `json:"closed_message"`
	URL            string     `json:"url"`
	EmbedURL       string     `json:"embed_url"`
	// SellsAs is the storefront's order form this form became (Sell
	// something with this form): its address leads there.
	SellsAs *uuid.UUID `json:"sells_as"`
	// DeletedAt is when it was deleted: listed only when asked for.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	// SuspendedReason is why Taskiem stopped the form (trust_forms.go).
	SuspendedReason *string `json:"suspended_reason"`
	// KeptDays is how many days its answers and files are kept, in the list.
	KeptDays int `json:"kept_days,omitempty"`
}

// formAnswers is how many answers a form has taken. Members' answers were
// not counted on the form before, so what it has kept counts too.
const formAnswers = `GREATEST(e.submissions, (SELECT count(*) FROM form_submissions s WHERE s.endpoint_id = e.id))::int`

const formCols = `e.id, e.public_id, e.workflow_id, w.name, e.environment, e.version, COALESCE(v.definition->'trigger'->'config'->>'title', ''),
	COALESCE(v.definition->'trigger'->'config'->>'access', 'public'), e.status, e.opens_at, e.closes_at, e.max_submissions, ` + formAnswers + `,
	(SELECT count(*) FROM form_submissions s WHERE s.endpoint_id = e.id AND s.created_at > now() - interval '7 days')::int, e.closed_message, e.action_id, e.deleted_at,
	e.suspended_reason`

const formFrom = ` FROM form_endpoints e JOIN workflows w ON w.id = e.workflow_id JOIN workflow_versions v ON v.workflow_id = e.workflow_id AND v.version = e.version`

func (s *Server) scanForm(r pgx.Row) (formOut, error) {
	var f formOut
	err := r.Scan(&f.ID, &f.PublicID, &f.WorkflowID, &f.Workflow, &f.Environment, &f.Version, &f.Title, &f.Access, &f.Status, &f.OpensAt, &f.ClosesAt,
		&f.MaxSubmissions, &f.Submissions, &f.Week, &f.ClosedMessage, &f.SellsAs, &f.DeletedAt, &f.SuspendedReason)
	switch {
	case err != nil || s.Forms == nil:
	case f.Access == "members":
		// Members fill it in in the app, whatever the form host.
		f.URL = strings.TrimRight(s.Forms.AppURL, "/") + "/forms/" + f.ID.String()
	case s.Forms.FormHost != "":
		f.URL = "https://" + s.Forms.FormHost + "/f/" + f.PublicID
		f.EmbedURL = "https://" + s.Forms.FormHost + "/embed/f/" + f.PublicID
	}
	return f, err
}

func (s *Server) listForms(w http.ResponseWriter, r *http.Request) {
	// A deleted form is left out unless asked for: its answers stay.
	deleted := r.URL.Query().Get("deleted")
	if deleted != "" && deleted != "include" {
		writeErr(w, http.StatusBadRequest, "deleted is include, or left out")
		return
	}
	var list []formOut
	var sites []string
	kept := 0
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT `+formCols+formFrom+` WHERE e.deleted_at IS NULL OR $1 ORDER BY w.name, e.environment`, deleted == "include")
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (formOut, error) { return s.scanForm(row) })
		if err != nil {
			return err
		}
		if sites, err = verifiedSites(r.Context(), tx, principalFrom(r.Context()).TenantID); err != nil {
			return err
		}
		kept, err = s.keptDays(r.Context(), tx, principalFrom(r.Context()).TenantID, list)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if list == nil {
		list = []formOut{}
	}
	// sites are the websites the forms' embed code shows on; kept_days how
	// long a new form's answers are kept.
	writeJSON(w, http.StatusOK, map[string]any{"forms": list, "sites": sites, "kept_days": kept})
}

// keptDays sets how many days each form's answers and files are kept (its
// runs' retention: the workflow's own, the business's, the plan's cap) and
// answers a new form's.
func (s *Server) keptDays(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []formOut) (int, error) {
	days := func(own string) (int, error) {
		d, err := s.Store.Retention(ctx, tx, tenant, &wd.Definition{Settings: wd.Settings{Retention: own}})
		return int(d / (24 * time.Hour)), err
	}
	usual, err := days("")
	if err != nil {
		return 0, err
	}
	rows, err := tx.Query(ctx, `SELECT e.id, v.definition->'settings'->>'retention'`+formFrom+` WHERE COALESCE(v.definition->'settings'->>'retention', '') <> ''`)
	if err != nil {
		return 0, err
	}
	own := map[uuid.UUID]string{}
	var id uuid.UUID
	var ret string
	if _, err := pgx.ForEachRow(rows, []any{&id, &ret}, func() error { own[id] = ret; return nil }); err != nil {
		return 0, err
	}
	for i := range list {
		list[i].KeptDays = usual
		if o := own[list[i].ID]; o != "" {
			if list[i].KeptDays, err = days(o); err != nil {
				return 0, err
			}
		}
	}
	return usual, nil
}

func (s *Server) getForm(ctx context.Context, tx pgx.Tx, id string) (formOut, error) {
	fid, err := uuid.Parse(id)
	if err != nil {
		return formOut{}, pgx.ErrNoRows
	}
	return s.scanForm(tx.QueryRow(ctx, `SELECT `+formCols+formFrom+` WHERE e.id = $1`, fid))
}

// patchForm pauses, reopens or closes a form, and sets its opening times,
// its limit and its closed message.
func (s *Server) patchForm(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status         *string    `json:"status"`
		OpensAt        *time.Time `json:"opens_at"`
		ClosesAt       *time.Time `json:"closes_at"`
		MaxSubmissions *int       `json:"max_submissions"`
		ClosedMessage  *string    `json:"closed_message"`
		Clear          []string   `json:"clear"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Status != nil && !slices.Contains([]string{"live", "paused", "closed"}, *req.Status) {
		writeErr(w, http.StatusBadRequest, "status is live, paused or closed")
		return
	}
	if req.MaxSubmissions != nil && *req.MaxSubmissions < 1 {
		writeErr(w, http.StatusBadRequest, "max_submissions is at least 1")
		return
	}
	if req.ClosedMessage != nil && (len([]rune(*req.ClosedMessage)) > 300 || hasLinkText(*req.ClosedMessage)) {
		writeErr(w, http.StatusBadRequest, "a closed message is up to 300 characters, with no links")
		return
	}
	for _, c := range req.Clear {
		if !slices.Contains([]string{"opens_at", "closes_at", "max_submissions", "closed_message"}, c) {
			writeErr(w, http.StatusBadRequest, "clear names opens_at, closes_at, max_submissions or closed_message")
			return
		}
	}
	var f formOut
	err := s.tx(r, func(tx pgx.Tx) error {
		cur, err := s.getForm(r.Context(), tx, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if cur.DeletedAt != nil {
			return errFormDeleted
		}
		if cur.Status == "suspended" {
			return fmt.Errorf("%w: this form was suspended by Taskiem's operators", errConflict)
		}
		// A form that sells is the storefront's order form now: its
		// address leads there, and it is opened and closed there.
		if cur.SellsAs != nil && req.Status != nil && *req.Status != cur.Status {
			return fmt.Errorf("%w: this form sells on your page now: turn its order form on or off under Fronts", errConflict)
		}
		clear := func(c string) bool { return slices.Contains(req.Clear, c) }
		if req.OpensAt != nil || req.ClosesAt != nil {
			opens, closes := cur.OpensAt, cur.ClosesAt
			if req.OpensAt != nil {
				opens = req.OpensAt
			}
			if req.ClosesAt != nil {
				closes = req.ClosesAt
			}
			if opens != nil && closes != nil && !clear("opens_at") && !clear("closes_at") && !closes.After(*opens) {
				return fmt.Errorf("%w: the form would close before it opens. Choose a closing time after the opening time", errBadRequest)
			}
		}
		if _, err := tx.Exec(r.Context(), `UPDATE form_endpoints SET status = COALESCE($2, status),
			opens_at = CASE WHEN $7 THEN NULL ELSE COALESCE($3, opens_at) END, closes_at = CASE WHEN $8 THEN NULL ELSE COALESCE($4, closes_at) END,
			max_submissions = CASE WHEN $9 THEN NULL ELSE COALESCE($5, max_submissions) END,
			closed_message = CASE WHEN $10 THEN NULL ELSE COALESCE($6, closed_message) END, updated_at = now() WHERE id = $1`,
			cur.ID, req.Status, req.OpensAt, req.ClosesAt, req.MaxSubmissions, req.ClosedMessage,
			clear("opens_at"), clear("closes_at"), clear("max_submissions"), clear("closed_message")); err != nil {
			return err
		}
		action := "form.updated"
		if req.Status != nil && *req.Status != cur.Status {
			action = "form." + map[string]string{"live": "live", "paused": "paused", "closed": "closed"}[*req.Status]
		}
		if err := auditTx(r, tx, action, "form:"+cur.PublicID, nil); err != nil {
			return err
		}
		f, err = s.getForm(r.Context(), tx, cur.ID.String())
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

var errFormDeleted = fmt.Errorf("%w: this form was deleted: bring it back first", errConflict)

// deleteForm takes a form away: its link stops working in every
// environment, its workflow is taken out of use and it leaves the lists.
// Its answers and its workflow's runs stay, and publishing the workflow
// again brings the form back at the same address. {id} is the form's, or,
// for one never published, its workflow's. Deleting it again changes
// nothing.
func (s *Server) deleteForm(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	ctx := r.Context()
	var wf uuid.UUID
	err = s.tx(r, func(tx pgx.Tx) error {
		var gone *time.Time
		if err := tx.QueryRow(ctx, `SELECT w.id, w.form_deleted_at FROM workflows w
			WHERE w.id = (SELECT workflow_id FROM form_endpoints WHERE id = $1)
			   OR (w.id = $1 AND w.active_version IS NULL AND (SELECT v.definition->'trigger'->>'type' FROM workflow_versions v
			        WHERE v.workflow_id = w.id ORDER BY v.version DESC LIMIT 1) = 'form')
			FOR UPDATE OF w`, id).Scan(&wf, &gone); err != nil {
			return err
		}
		if gone != nil {
			return nil
		}
		if err := s.refuseGitManaged(ctx, tx, wf); err != nil {
			return err
		}
		// One that sells is the storefront's order form while that is on.
		var selling bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM form_endpoints e JOIN storefront_actions a ON a.id = e.action_id
			WHERE e.workflow_id = $1 AND a.enabled)`, wf).Scan(&selling); err != nil {
			return err
		}
		if selling {
			return fmt.Errorf("%w: this form sells on your page now: turn its order form off under Fronts, then delete it", errConflict)
		}
		rows, err := tx.Query(ctx, `SELECT environment FROM deployments WHERE workflow_id = $1 ORDER BY environment`, wf)
		if err != nil {
			return err
		}
		envs, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, env := range envs {
			if err := undeployTx(ctx, tx, wf, env); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE form_endpoints SET deleted_at = now(), updated_at = now(), action_id = NULL,
			status = CASE WHEN status = 'suspended' THEN status ELSE 'closed' END WHERE workflow_id = $1`, wf); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE workflows SET form_deleted_at = now() WHERE id = $1`, wf); err != nil {
			return err
		}
		return auditTx(r, tx, "form.deleted", "workflow:"+wf.String(), map[string]any{"environments": nonNil(envs)})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.applyRemote(r, wf)
	w.WriteHeader(http.StatusNoContent)
}

// restoreForm brings a deleted form back as it was: its workflow's
// published version is deployed again, and the form opens at the same
// address. An environment that takes promotions gets it by promotion, as
// any version.
func (s *Server) restoreForm(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	var wf uuid.UUID
	var f formOut
	err = s.tx(r, func(tx pgx.Tx) error {
		var gone *time.Time
		if err := tx.QueryRow(ctx, `SELECT w.id, w.form_deleted_at FROM workflows w
			WHERE w.id = (SELECT workflow_id FROM form_endpoints WHERE id = $1) FOR UPDATE OF w`, id).Scan(&wf, &gone); err != nil {
			return err
		}
		if gone == nil {
			f, err = s.getForm(ctx, tx, id.String())
			return err
		}
		if err := s.refuseGitManaged(ctx, tx, wf); err != nil {
			return err
		}
		var v int
		var def []byte
		if err := tx.QueryRow(ctx, `SELECT version, definition FROM workflow_versions WHERE workflow_id = $1 AND state = 'published' ORDER BY version DESC LIMIT 1`, wf).
			Scan(&v, &def); err != nil {
			return err
		}
		d, err := wd.Load(def)
		if err != nil {
			return err
		}
		if d.Trigger.Type != "form" {
			return fmt.Errorf("%w: this form's workflow no longer starts from a form: open the workflow to change that", errConflict)
		}
		if err := s.checkReady(ctx, tx, p.TenantID, wf, v); err != nil {
			return err
		}
		if err := publishMayRead(ctx, tx, p, wf, v); err != nil {
			return err
		}
		g, err := governanceTx(ctx, tx)
		if err != nil {
			return err
		}
		if wait, err := publishNeedsApproval(ctx, tx, g, nil); err != nil {
			return err
		} else if wait {
			return fmt.Errorf("%w: with four-eyes publishing, a second person approves: open the form, save it and ask for it to be published", errConflict)
		}
		if err := publishingOn(ctx, tx); err != nil {
			return err
		}
		envs, err := deployTargets(ctx, tx, "")
		if err != nil {
			return err
		}
		by := p.id()
		for _, env := range envs {
			if err := s.deployTx(ctx, tx, p.TenantID, wf, env, v, d, deployer(&by), ""); err != nil {
				return err
			}
		}
		if err := auditTx(r, tx, "form.restored", "workflow:"+wf.String(), map[string]any{"version": v, "environments": envs}); err != nil {
			return err
		}
		f, err = s.getForm(ctx, tx, id.String())
		return err
	})
	var notReady *errNotReady
	if errors.As(err, &notReady) {
		writeNotReady(w, notReady.needs)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.applyRemote(r, wf)
	writeJSON(w, http.StatusOK, f)
}

func hasLinkText(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, "http://") || strings.Contains(l, "https://") || strings.Contains(l, "www.")
}

// mintFormLinks makes one-time links to a link form: a number of open
// ones, or one per person, each bound to their phone or email (the link
// then also asks for the code sent there). The tokens are shown once.
func (s *Server) mintFormLinks(w http.ResponseWriter, r *http.Request) {
	if s.Forms == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Count int `json:"count"`
		To    []struct {
			Phone string `json:"phone"`
			Email string `json:"email"`
		} `json:"to"`
		ExpiresInDays int `json:"expires_in_days"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.ExpiresInDays == 0 {
		req.ExpiresInDays = 7
	}
	if req.ExpiresInDays < 1 || req.ExpiresInDays > 30 {
		writeErr(w, http.StatusBadRequest, "expires_in_days is 1 to 30")
		return
	}
	n := req.Count
	if len(req.To) > 0 {
		n = len(req.To)
	}
	if n < 1 || n > 500 || (req.Count > 0 && len(req.To) > 0) {
		writeErr(w, http.StatusBadRequest, "give count (1 to 500) or to (up to 500 people), not both")
		return
	}
	type link struct {
		ID        uuid.UUID `json:"id"`
		URL       string    `json:"url"`
		To        string    `json:"to,omitempty"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	var out []link
	p := principalFrom(r.Context())
	err := s.tx(r, func(tx pgx.Tx) error {
		f, err := s.getForm(r.Context(), tx, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		if f.Access != "link" {
			return fmt.Errorf("%w: one-time links are for forms with access link", errConflict)
		}
		expires := time.Now().Add(time.Duration(req.ExpiresInDays) * 24 * time.Hour)
		for i := 0; i < n; i++ {
			id := uuid.Must(uuid.NewV7())
			token := forms.NewLinkToken()
			var bound map[string]any
			var view []byte
			hint := ""
			if len(req.To) > 0 {
				t := req.To[i]
				channel, addr := "", ""
				switch {
				case t.Phone != "" && t.Email == "":
					norm, err := sender.NormalisePhone(t.Phone, []string{"234"})
					if err != nil {
						return fmt.Errorf("%w: link %d: %s", errBadRequest, i+1, plainError(err))
					}
					channel, addr, hint = "sms", norm, forms.MaskPhone(norm)
				case t.Email != "" && t.Phone == "" && strings.Contains(t.Email, "@"):
					channel, addr, hint = "email", strings.ToLower(strings.TrimSpace(t.Email)), forms.MaskEmail(strings.ToLower(t.Email))
				default:
					return fmt.Errorf("%w: link %d needs a phone or an email", errBadRequest, i+1)
				}
				env, err := s.Vault.SealTx(r.Context(), tx, p.TenantID, map[string]string{"sms": "phone", "email": "email"}[channel], addr)
				if err != nil {
					return err
				}
				bound = map[string]any{map[string]string{"sms": "phone", "email": "email"}[channel]: env}
				if view, err = s.Forms.Keys.Seal(forms.LinkViewAAD(id.String()), forms.LinkView{Channel: channel, Address: addr, Hint: hint}); err != nil {
					return err
				}
			}
			var b []byte
			if bound != nil {
				b, _ = json.Marshal(bound)
			}
			if _, err := tx.Exec(r.Context(), `INSERT INTO form_links (id, tenant_id, endpoint_id, token_hash, bound, bound_view, expires_at, created_by)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, id, p.TenantID, f.ID, forms.TokenHash(token), b, view, expires, p.Actor()); err != nil {
				return err
			}
			out = append(out, link{ID: id, URL: "https://" + s.Forms.FormHost + "/r/" + token, To: hint, ExpiresAt: expires})
		}
		return auditTx(r, tx, "form.links_minted", "form:"+f.PublicID, map[string]any{"count": n, "bound": len(req.To) > 0})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"links": out})
}

// listFormLinks are a form's one-time links, newest first (at most 1,000):
// whom each is for, masked as when it was made, and whether it is still
// waiting. The links themselves are kept only as hashes and never shown.
func (s *Server) listFormLinks(w http.ResponseWriter, r *http.Request) {
	if s.Forms == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	type link struct {
		ID        uuid.UUID  `json:"id"`
		To        string     `json:"to,omitempty"`
		State     string     `json:"state"`
		CreatedAt time.Time  `json:"created_at"`
		ExpiresAt time.Time  `json:"expires_at"`
		UsedAt    *time.Time `json:"used_at,omitempty"`
	}
	out := []link{}
	err := s.tx(r, func(tx pgx.Tx) error {
		f, err := s.getForm(r.Context(), tx, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT id, bound_view, CASE WHEN used_at IS NOT NULL THEN 'used' WHEN expires_at > now() THEN 'waiting' ELSE 'ended' END,
			created_at, expires_at, used_at FROM form_links WHERE endpoint_id = $1 ORDER BY created_at DESC, id LIMIT 1000`, f.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l link
			var view []byte
			if err := rows.Scan(&l.ID, &view, &l.State, &l.CreatedAt, &l.ExpiresAt, &l.UsedAt); err != nil {
				return err
			}
			if view != nil {
				var v forms.LinkView
				if err := s.Forms.Keys.Open(forms.LinkViewAAD(l.ID.String()), view, &v); err != nil {
					return err
				}
				l.To = v.Hint
			}
			out = append(out, l)
		}
		return rows.Err()
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": out})
}

// stopFormLinks stops links of a form that are still waiting: they end now,
// as if their days were over. Used and ended ones stay as they are.
func (s *Server) stopFormLinks(w http.ResponseWriter, r *http.Request) {
	if s.Forms == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Links []uuid.UUID `json:"links"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(req.Links) < 1 || len(req.Links) > 500 {
		writeErr(w, http.StatusBadRequest, "choose 1 to 500 links")
		return
	}
	var n int64
	err := s.tx(r, func(tx pgx.Tx) error {
		f, err := s.getForm(r.Context(), tx, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `UPDATE form_links SET expires_at = now() WHERE endpoint_id = $1 AND id = ANY($2) AND used_at IS NULL AND expires_at > now()`, f.ID, req.Links)
		if err != nil {
			return err
		}
		if n = tag.RowsAffected(); n == 0 {
			return nil
		}
		return auditTx(r, tx, "form.links_stopped", "form:"+f.PublicID, map[string]any{"count": n})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stopped": n})
}

type submissionOut struct {
	ID         uuid.UUID      `json:"id"`
	Reference  string         `json:"reference"`
	FormID     *uuid.UUID     `json:"form_id"`
	RequestID  *uuid.UUID     `json:"request_id"`
	Answers    map[string]any `json:"answers"`
	Respondent map[string]any `json:"respondent"`
	Channel    string         `json:"channel"`
	RunID      *uuid.UUID     `json:"run_id"`
	Status     string         `json:"status"`
	Message    *string        `json:"message"`
	Note       *string        `json:"note"`
	CreatedAt  time.Time      `json:"created_at"`
	Files      []formFileOut  `json:"files,omitempty"`
}

type formFileOut struct {
	ID    uuid.UUID `json:"id"`
	Field string    `json:"field"`
	Name  string    `json:"name"`
	Type  string    `json:"type"`
	Size  int64     `json:"size"`
}

const formSubmissionCols = `id, reference, endpoint_id, request_id, answers, respondent, channel, run_id, status, message, note, created_at`

func scanFormSubmission(r pgx.Row) (submissionOut, error) {
	var x submissionOut
	err := r.Scan(&x.ID, &x.Reference, &x.FormID, &x.RequestID, &x.Answers, &x.Respondent, &x.Channel, &x.RunID, &x.Status, &x.Message, &x.Note, &x.CreatedAt)
	return x, err
}

// maskSealed replaces sealed values with their category, masked.
func maskSealed(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		switch {
		case pii.IsEnvelope(v):
			cat, _ := v.(map[string]any)["$pii"].(string)
			out[k] = map[string]any{"masked": "•••", "category": cat}
		default:
			if sub, ok := v.(map[string]any); ok {
				out[k] = maskSealed(sub)
			} else {
				out[k] = v
			}
		}
	}
	return out
}

func (s *Server) listFormSubmissions(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT ` + formSubmissionCols + ` FROM form_submissions`
	args := []any{}
	if f := r.URL.Query().Get("form"); f != "" {
		id, err := uuid.Parse(f)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "form is a form's id")
			return
		}
		q += ` WHERE endpoint_id = $1`
		args = append(args, id)
	}
	var list []submissionOut
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), q+fmt.Sprintf(` ORDER BY created_at DESC LIMIT %d`, limit), args...)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (submissionOut, error) { return scanFormSubmission(row) })
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for i := range list {
		list[i].Answers, list[i].Respondent = maskSealed(list[i].Answers), maskSealed(list[i].Respondent)
	}
	if list == nil {
		list = []submissionOut{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"submissions": list})
}

// getFormSubmission is one submission with its files. Personal answers
// are masked unless the caller holds pii.reveal and asks with
// ?reveal=true, which is audited.
func (s *Server) getFormSubmission(w http.ResponseWriter, r *http.Request) {
	reveal := r.URL.Query().Get("reveal") == "true"
	p := principalFrom(r.Context())
	if reveal && !p.Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var x submissionOut
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = scanFormSubmission(tx.QueryRow(r.Context(), `SELECT `+formSubmissionCols+` FROM form_submissions WHERE id = $1`, id)); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `SELECT id, field, name, type, size FROM form_files WHERE submission_id = $1 ORDER BY created_at`, id)
		if err != nil {
			return err
		}
		if x.Files, err = pgx.CollectRows(rows, pgx.RowToStructByPos[formFileOut]); err != nil {
			return err
		}
		if !reveal {
			return nil
		}
		for _, m := range []*map[string]any{&x.Answers, &x.Respondent} {
			v, err := pii.Open(r.Context(), s.Vault, tx, p.TenantID, *m, pii.Taint{})
			if err != nil {
				return err
			}
			*m, _ = v.(map[string]any)
		}
		return auditTx(r, tx, "pii.reveal", "form_submission:"+x.Reference, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		x.Answers, x.Respondent = maskSealed(x.Answers), maskSealed(x.Respondent)
	}
	writeJSON(w, http.StatusOK, map[string]any{"submission": x, "revealed": reveal})
}

// formFileURL is a short-lived download link for a form file, with
// pii.reveal, audited.
func (s *Server) formFileURL(w http.ResponseWriter, r *http.Request) {
	if s.Forms == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	out, err := s.Forms.FileURL(r.Context(), p.TenantID, chi.URLParam(r, "id"), 5*time.Minute)
	if errors.Is(err, forms.ErrNoRequest) {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "form.file_download", "form_file:"+chi.URLParam(r, "id"), nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// --- forms members fill in, in the app ---

// memberForm is a members form as the app renders it.
func (s *Server) memberForm(w http.ResponseWriter, r *http.Request) {
	var out map[string]any
	err := s.tx(r, func(tx pgx.Tx) error {
		f, d, err := s.memberFormDef(r.Context(), tx, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		cfg, _ := d.FormTriggerConfig()
		raw, _ := d.InputsSchema()
		member, err := s.memberPrefill(r, tx)
		if err != nil {
			return err
		}
		out = map[string]any{"form": f, "title": cfg.Title, "description": cfg.Description, "schema": raw, "pages": cfg.Pages, "after": cfg.After, "member": member}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

var errFormShut = fmt.Errorf("%w: this form is not taking answers now", errConflict)

func (s *Server) memberFormDef(ctx context.Context, tx pgx.Tx, id string) (formOut, *wd.Definition, error) {
	f, err := s.getForm(ctx, tx, id)
	if err != nil {
		return f, nil, err
	}
	if f.Access != "members" {
		return f, nil, pgx.ErrNoRows
	}
	// Open as the form host's doors are (taskiem_public_form_submit): on,
	// within its times and under its limit.
	now := time.Now()
	if f.Status != "live" || (f.OpensAt != nil && f.OpensAt.After(now)) || (f.ClosesAt != nil && !f.ClosesAt.After(now)) ||
		(f.MaxSubmissions != nil && f.Submissions >= *f.MaxSubmissions) {
		return f, nil, errFormShut
	}
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT definition FROM workflow_versions WHERE workflow_id = $1 AND version = $2`, f.WorkflowID, f.Version).Scan(&raw); err != nil {
		return f, nil, err
	}
	d, err := wd.Load(raw)
	if err != nil {
		return f, nil, err
	}
	cfg, _ := d.FormTriggerConfig()
	p := principalFrom(ctx)
	if len(cfg.Roles) > 0 && !slices.ContainsFunc(cfg.Roles, p.HasRole) {
		return f, nil, pgx.ErrNoRows
	}
	return f, d, nil
}

func (s *Server) memberPrefill(r *http.Request, tx pgx.Tx) (map[string]any, error) {
	var email, name string
	p := principalFrom(r.Context())
	if err := tx.QueryRow(r.Context(), `SELECT email, COALESCE(name, '') FROM users WHERE id = $1`, p.UserID).Scan(&email, &name); err != nil {
		return nil, err
	}
	return map[string]any{"name": name, "email": email, "member_id": p.UserID.String()}, nil
}

// lockMemberFields sets the fields filled from the member's account
// (x-form.from member.name or member.email), which they cannot change.
func lockMemberFields(schema map[string]any, answers, member map[string]any) {
	props, _ := schema["properties"].(map[string]any)
	for name, v := range props {
		p, _ := v.(map[string]any)
		h, _ := p["x-form"].(map[string]any)
		switch h["from"] {
		case "member.name":
			answers[name] = member["name"]
		case "member.email":
			answers[name] = member["email"]
		}
	}
}

// submitMemberForm takes a members form's answers and starts its run as
// the member, so approvals, four-eyes and audit apply to them.
func (s *Server) submitMemberForm(w http.ResponseWriter, r *http.Request) {
	if s.Forms == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Answers map[string]any `json:"answers"`
		// Device is the app or the web that answered, and its clock (device fields §3).
		Device *forms.Device `json:"device"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Answers == nil {
		req.Answers = map[string]any{}
	}
	p := principalFrom(r.Context())
	var f formOut
	var d *wd.Definition
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if f, d, err = s.memberFormDef(r.Context(), tx, chi.URLParam(r, "id")); err != nil {
			return err
		}
		member, err := s.memberPrefill(r, tx)
		if err != nil {
			return err
		}
		raw, _ := d.InputsSchema()
		schema, _ := raw.(map[string]any)
		lockMemberFields(schema, req.Answers, member)
		body, _ := json.Marshal(req.Answers)
		if msgs := d.ValidateInputs(body); len(msgs) > 0 {
			return fmt.Errorf("%w: %s", errBadRequest, strings.Join(msgs, "; "))
		}
		// Counted as it is received, as the form host counts, so two sent at
		// once cannot both be the last one taken.
		tag, err := tx.Exec(r.Context(), `UPDATE form_endpoints e SET submissions = `+formAnswers+` + 1, updated_at = now()
			WHERE e.id = $1 AND (e.max_submissions IS NULL OR `+formAnswers+` < e.max_submissions)`, f.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errFormShut
		}
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.processMember(w, r, forms.Incoming{Tenant: p.TenantID, Endpoint: &f.ID, StartedBy: p.Actor(),
		Submission: forms.Submission{Answers: req.Answers, Respondent: forms.Respondent{Kind: "member", MemberID: p.UserID.String()}, Channel: "app", Submitted: time.Now(), Device: req.Device}})
}

func (s *Server) processMember(w http.ResponseWriter, r *http.Request, in forms.Incoming) {
	s.processMemberThen(w, r, in, nil)
}

// processMemberThen processes a member's answer; after runs once it is
// recorded (not refused). The submission is read in in.Tenant's scope,
// which for a request put through a link is the other business's.
func (s *Server) processMemberThen(w http.ResponseWriter, r *http.Request, in forms.Incoming, after func(ctx context.Context) error) {
	in.Reference = forms.NewReference()
	key := make([]byte, 18)
	_, _ = rand.Read(key)
	h := sha256.Sum256([]byte(hex.EncodeToString(key)))
	in.StatusHash = h[:]
	if err := s.Forms.Process(r.Context(), in); err != nil {
		s.fail(w, r, err)
		return
	}
	var x submissionOut
	if err := db.InTenantTx(r.Context(), s.Store.Pool, []uuid.UUID{in.Tenant}, func(tx pgx.Tx) error {
		var err error
		x, err = scanFormSubmission(tx.QueryRow(r.Context(), `SELECT `+formSubmissionCols+` FROM form_submissions WHERE reference = $1`, in.Reference))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	x.Answers, x.Respondent = maskSealed(x.Answers), maskSealed(x.Respondent)
	if x.Status == "refused" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": deref(x.Note), "submission": x})
		return
	}
	if after != nil {
		if err := after(r.Context()); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{"submission": x})
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type requestOut struct {
	ID          uuid.UUID      `json:"id"`
	RunID       uuid.UUID      `json:"run_id"`
	Title       string         `json:"title"`
	Description *string        `json:"description"`
	Schema      map[string]any `json:"schema"`
	Role        string         `json:"role"`
	// Member is set when the step asks one member (to: {member}).
	Member string `json:"member,omitempty"`
	// From is the business that asked, when it asked through a link
	// (to: {link}, device fields D1): the request is theirs.
	From      string         `json:"from,omitempty"`
	Status    string         `json:"status"`
	ExpiresAt time.Time      `json:"expires_at"`
	CreatedAt time.Time      `json:"created_at"`
	Prefill   map[string]any `json:"prefill,omitempty"`
}

// listFormRequests are the form steps waiting for members of the
// caller's roles, for the caller by name (to: {member}), and those another
// business put to the caller through a link (to: {link}).
func (s *Server) listFormRequests(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var list []requestOut
	var doors []forms.RequestDoor
	err := s.tx(r, func(tx pgx.Tx) error {
		// The caller's roles in the query, so a page of requests for
		// other roles does not hide theirs.
		rows, err := tx.Query(r.Context(), `SELECT id, run_id, title, description, schema, recipient->>'role', recipient->>'member', status, expires_at, created_at FROM form_requests
			WHERE status = 'pending' AND expires_at > now()
			  AND ((recipient ? 'role' AND ($1 OR recipient->>'role' = ANY($2))) OR recipient->>'member' = $3)
			ORDER BY created_at DESC LIMIT 100`, p.HasRole("owner"), p.Roles, p.UserID.String())
		if err != nil {
			return err
		}
		all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[requestOutRow])
		if err != nil {
			return err
		}
		for _, x := range all {
			list = append(list, x.out())
		}
		rows, err = tx.Query(r.Context(), `SELECT id, from_tenant, user_id, business, title, status, expires_at, created_at FROM form_request_doors
			WHERE user_id = $1 AND status = 'pending' AND expires_at > now() ORDER BY created_at DESC LIMIT 50`, p.UserID)
		if err != nil {
			return err
		}
		doors, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (forms.RequestDoor, error) {
			var d forms.RequestDoor
			return d, r.Scan(&d.ID, &d.From, &d.User, &d.Business, &d.Title, &d.Status, &d.ExpiresAt, &d.CreatedAt)
		})
		if err != nil || len(doors) == 0 {
			return err
		}
		// Through a link still active only.
		linked, err := forms.LinkedTx(r.Context(), tx)
		if err != nil {
			return err
		}
		doors = slices.DeleteFunc(doors, func(d forms.RequestDoor) bool { return !linked[d.From] })
		return nil
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, d := range doors {
		x, err := s.doorRequest(r.Context(), d, false)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if x.Status == "pending" {
			list = append(list, x)
		}
	}
	slices.SortStableFunc(list, func(a, b requestOut) int { return b.CreatedAt.Compare(a.CreatedAt) })
	if list == nil {
		list = []requestOut{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": list})
}

type requestOutRow struct {
	ID          uuid.UUID
	RunID       uuid.UUID
	Title       string
	Description *string
	Schema      map[string]any
	Role        *string
	Member      *string
	Status      string
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

func (x requestOutRow) out() requestOut {
	role, member := "", ""
	if x.Role != nil {
		role = *x.Role
	}
	if x.Member != nil {
		member = *x.Member
	}
	return requestOut{ID: x.ID, RunID: x.RunID, Title: x.Title, Description: x.Description, Schema: x.Schema, Role: role, Member: member, Status: x.Status,
		ExpiresAt: x.ExpiresAt, CreatedAt: x.CreatedAt}
}

// doorRequest reads a request another business put to the caller through
// a link, in that business's scope: the note its door left in the
// caller's scope is what allows it. withPrefill opens its prefill.
func (s *Server) doorRequest(ctx context.Context, d forms.RequestDoor, withPrefill bool) (requestOut, error) {
	var out requestOut
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.From}, func(tx pgx.Tx) error {
		var x requestOutRow
		var prefill any
		if err := tx.QueryRow(ctx, `SELECT id, run_id, title, description, schema, NULL::text, NULL::text, status, expires_at, created_at, prefill FROM form_requests WHERE id = $1`, d.ID).
			Scan(&x.ID, &x.RunID, &x.Title, &x.Description, &x.Schema, &x.Role, &x.Member, &x.Status, &x.ExpiresAt, &x.CreatedAt, &prefill); err != nil {
			return err
		}
		out = x.out()
		out.From = d.Business
		// The run is the asking business's: its id is not the linked
		// side's to know.
		out.RunID = uuid.Nil
		if withPrefill && prefill != nil {
			v, err := pii.Open(ctx, s.Vault, tx, d.From, prefill, pii.Taint{})
			if err != nil {
				return err
			}
			out.Prefill, _ = v.(map[string]any)
		}
		return nil
	})
	return out, err
}

// memberRequest is a form step for the caller: their business's own, by
// role or by name, or one put to them through a link (door set then).
func (s *Server) memberRequest(ctx context.Context, tx pgx.Tx, id string) (requestOut, *forms.RequestDoor, error) {
	rid, err := uuid.Parse(id)
	if err != nil {
		return requestOut{}, nil, pgx.ErrNoRows
	}
	p := principalFrom(ctx)
	var x requestOutRow
	var prefill any
	err = tx.QueryRow(ctx, `SELECT id, run_id, title, description, schema, recipient->>'role', recipient->>'member', status, expires_at, created_at FROM form_requests WHERE id = $1`, rid).
		Scan(&x.ID, &x.RunID, &x.Title, &x.Description, &x.Schema, &x.Role, &x.Member, &x.Status, &x.ExpiresAt, &x.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		d, err := forms.DoorTx(ctx, tx, rid)
		if err != nil {
			return requestOut{}, nil, err
		}
		if d.User != p.UserID {
			return requestOut{}, nil, pgx.ErrNoRows
		}
		// Read and answered only while the link it came through is active.
		linked, err := forms.LinkedTx(ctx, tx)
		if err != nil {
			return requestOut{}, nil, err
		}
		if !linked[d.From] {
			return requestOut{}, nil, pgx.ErrNoRows
		}
		out, err := s.doorRequest(ctx, d, true)
		return out, &d, err
	}
	if err != nil {
		return requestOut{}, nil, err
	}
	byRole := x.Role != nil && p.HasRole(*x.Role)
	byName := x.Member != nil && p.UserID != uuid.Nil && *x.Member == p.UserID.String()
	if !byRole && !byName {
		return requestOut{}, nil, pgx.ErrNoRows
	}
	out := x.out()
	if err := tx.QueryRow(ctx, `SELECT prefill FROM form_requests WHERE id = $1`, rid).Scan(&prefill); err != nil {
		return out, nil, err
	}
	if prefill != nil {
		v, err := pii.Open(ctx, s.Vault, tx, principalFrom(ctx).TenantID, prefill, pii.Taint{})
		if err != nil {
			return out, nil, err
		}
		out.Prefill, _ = v.(map[string]any)
	}
	return out, nil, nil
}

func (s *Server) getFormRequest(w http.ResponseWriter, r *http.Request) {
	var out requestOut
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, _, err = s.memberRequest(r.Context(), tx, chi.URLParam(r, "id"))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// maxAnswerBody bounds a form step's answer sent with its files: the
// forms' rules take at most 10 files of 25 MB, but a phone's photos are
// cleaned to 2,000 px, so an answer is far smaller in practice.
const maxAnswerBody = 60 << 20

// answerFormRequest answers a form step addressed to the member's role,
// to them, or to them through a link. JSON, or a multipart form with
// answers and device as JSON fields and each photo, signature or file as
// a file part named by its question (device fields D1).
func (s *Server) answerFormRequest(w http.ResponseWriter, r *http.Request) {
	if s.Forms == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Answers map[string]any `json:"answers"`
		// Device is the app or the web that answered, and its clock (device fields §3).
		Device *forms.Device `json:"device"`
	}
	// Whether the caller may answer it, before the body (up to 60 MB of
	// files) is read.
	p := principalFrom(r.Context())
	var x requestOut
	var door *forms.RequestDoor
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, door, err = s.memberRequest(r.Context(), tx, chi.URLParam(r, "id"))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if x.Status != "pending" || time.Now().After(x.ExpiresAt) {
		writeErr(w, http.StatusConflict, "this request is no longer waiting for an answer")
		return
	}
	var uploads []forms.Upload
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		var err error
		if uploads, err = readAnswerForm(w, r, &req.Answers, &req.Device); err != nil {
			s.fail(w, r, err)
			return
		}
	} else if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Answers == nil {
		req.Answers = map[string]any{}
	}
	in := forms.Incoming{Tenant: p.TenantID, Request: &x.ID, Uploads: uploads,
		Submission: forms.Submission{Answers: req.Answers, Respondent: forms.Respondent{Kind: "member", MemberID: p.UserID.String()}, Channel: "app", Submitted: time.Now(), Device: req.Device}}
	var after func(ctx context.Context) error
	if door != nil {
		// Answered through the link: the request is the other business's,
		// and the person is theirs to name as linked, not as a member.
		in.Tenant = door.From
		in.Submission.Respondent = forms.Respondent{Kind: "linked", MemberID: p.UserID.String(), Business: p.TenantID.String()}
		after = func(ctx context.Context) error {
			return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error { return forms.AnsweredDoorTx(ctx, tx, door.ID) })
		}
	}
	s.processMemberThen(w, r, in, after)
}

// readAnswerForm reads a multipart answer: answers and device as JSON
// fields, and each file part named by its question.
func readAnswerForm(w http.ResponseWriter, r *http.Request, answers *map[string]any, device **forms.Device) ([]forms.Upload, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAnswerBody)
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		return nil, fmt.Errorf("%w: send the answer as a multipart form, answers as JSON and each file by its question", errBadRequest)
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	if v := r.FormValue("answers"); v != "" {
		if err := json.Unmarshal([]byte(v), answers); err != nil {
			return nil, fmt.Errorf("%w: answers is a JSON object", errBadRequest)
		}
	}
	if v := r.FormValue("device"); v != "" {
		if err := json.Unmarshal([]byte(v), device); err != nil {
			return nil, fmt.Errorf("%w: device is a JSON object", errBadRequest)
		}
	}
	var out []forms.Upload
	for field, hs := range r.MultipartForm.File {
		for _, h := range hs {
			if len(out) >= 10 {
				return nil, fmt.Errorf("%w: at most 10 files", errBadRequest)
			}
			f, err := h.Open()
			if err != nil {
				return nil, fmt.Errorf("%w: a file could not be read", errBadRequest)
			}
			data, err := io.ReadAll(io.LimitReader(f, 25<<20+1))
			_ = f.Close()
			if err != nil || len(data) == 0 {
				return nil, fmt.Errorf("%w: a file could not be read", errBadRequest)
			}
			if len(data) > 25<<20 {
				return nil, fmt.Errorf("%w: %q is larger than 25 MB", errBadRequest, h.Filename)
			}
			out = append(out, forms.Upload{Meta: forms.FileMeta{Field: field, Name: h.Filename, Type: http.DetectContentType(data), Size: int64(len(data))}, Data: data})
		}
	}
	slices.SortStableFunc(out, func(a, b forms.Upload) int { return strings.Compare(a.Meta.Field, b.Meta.Field) })
	return out, nil
}

// RunForms takes form submissions from the inbox every second, and every
// 10 seconds sends form steps' links, reminders and codes and removes the
// stored files of submissions retention or erasure deleted.
func (s *Server) RunForms(ctx context.Context) error {
	s.chatHooks()
	if s.Forms == nil {
		<-ctx.Done()
		return nil
	}
	if s.Forms.Ask == nil {
		s.Forms.Ask = s.FormAsk
	}
	for _, job := range []string{jobwatch.Forms, jobwatch.OrderPages, jobwatch.FormFollowUps, jobwatch.FormFiles} {
		s.jobBegan(ctx, job)
	}
	drain, tick := time.NewTicker(time.Second), time.NewTicker(10*time.Second)
	defer drain.Stop()
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-drain.C:
			err := s.Forms.Drain(ctx)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("forms: inbox", "err", err)
			}
			kept := s.Forms.DrainKeeps(ctx)
			if kept != nil && ctx.Err() == nil {
				s.Logger.Error("forms: forms left half-filled", "err", kept)
			}
			s.jobBeat(ctx, jobwatch.Forms, err, kept)
			// "Your orders" pages' codes, sales and PDFs (orders_link.go).
			pages := s.OrdersLinksTick(ctx)
			if pages != nil && ctx.Err() == nil {
				s.Logger.Error("orders links", "err", pages)
			}
			s.jobBeat(ctx, jobwatch.OrderPages, pages)
		case <-tick.C:
			err := s.Forms.FollowUps(ctx)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("forms: following up forms left half-filled", "err", err)
			}
			asked := s.Forms.Tick(ctx)
			if asked != nil && ctx.Err() == nil {
				s.Logger.Error("forms: links and codes", "err", asked)
			}
			s.jobBeat(ctx, jobwatch.FormFollowUps, err, asked)
			gone := s.Forms.DrainDeletions(ctx)
			if gone != nil && ctx.Err() == nil {
				s.Logger.Error("forms: deleting stored files", "err", gone)
			}
			_, left := s.Forms.PurgeLeft(ctx)
			if left != nil && ctx.Err() == nil {
				s.Logger.Error("forms: purging forms left half-filled", "err", left)
			}
			s.jobBeat(ctx, jobwatch.FormFiles, gone, left)
		}
	}
}

// unsentAsks is why each of a run's form steps still waiting asked nobody,
// by step instance.
func unsentAsks(ctx context.Context, tx pgx.Tx, run uuid.UUID) (map[string]string, error) {
	rows, err := tx.Query(ctx, `SELECT step_id, note FROM form_requests WHERE run_id = $1 AND status = 'pending' AND note IS NOT NULL`, run)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	var step, note string
	_, err = pgx.ForEachRow(rows, []any{&step, &note}, func() error {
		// One noted before 31 December 2026 may hold the address it was for.
		if strings.Contains(note, "sender: ") {
			note = "The link could not be sent."
		}
		out[step] = note
		return nil
	})
	return out, err
}
