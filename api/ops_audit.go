package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// auditBusinesses is how many businesses one search looks for at once; a
// name that fits more must be written out further.
const auditBusinesses = 20

// opsAudit searches the platform chain, newest first (docs/operator-console.md#the-record):
//
//	by      who did it: any part of their email
//	action  what it was: one or more beginnings, comma separated ("ops.tenant.,operator.")
//	about   a business (its id, or any part of its name) or a staff member's email
//	before  entries before this number, for the next page
//
// Someone who may see money changes only gets those, whatever they ask.
func (s *Server) opsAudit(w http.ResponseWriter, r *http.Request) {
	type entry struct {
		Seq       int64           `json:"seq"`
		ActorType string          `json:"actor_type"`
		ActorID   string          `json:"actor_id"`
		Action    string          `json:"action"`
		Target    string          `json:"target"`
		Detail    json.RawMessage `json:"detail"`
		At        time.Time       `json:"at"`
	}
	type business struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	if before <= 0 {
		before = 1 << 62
	}
	by, about := strings.ToLower(strings.TrimSpace(q.Get("by"))), strings.TrimSpace(q.Get("about"))
	for _, x := range []string{by, about, q.Get("action")} {
		if !utf8.ValidString(x) || strings.ContainsRune(x, 0) {
			s.fail(w, r, fmt.Errorf("%w: the search has a character that cannot be looked for", errBadRequest))
			return
		}
	}
	if len(by) > 254 || len(about) > 254 || len(q.Get("action")) > 500 {
		s.fail(w, r, fmt.Errorf("%w: a search is at most 254 characters", errBadRequest))
		return
	}
	actions := []string{}
	for _, a := range strings.Split(q.Get("action"), ",") {
		if a = strings.TrimSpace(a); a != "" {
			actions = append(actions, a)
		}
	}
	within := []string{""} // every action begins with nothing
	all := ops.Can(operatorFrom(r.Context()).Roles, ops.AuditView)
	if !all {
		within = ops.MoneyActions
	}
	if len(actions) == 0 {
		actions = []string{""}
	}

	// What it is about, as it is written in an entry: an id or an email.
	// Nothing is a search for anything; no business of that name, for none.
	ctx, terms, found := r.Context(), []string{""}, []business{}
	switch {
	case strings.Contains(about, "@"):
		terms = []string{strings.ToLower(about)}
	case about != "":
		rows, err := s.Store.Pool.Query(ctx, `SELECT id, name FROM taskiem_ops_tenants($1, $2, 0)`, likeEscaped(about), auditBusinesses+1)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if found, err = pgx.CollectRows(rows, pgx.RowToStructByPos[business]); err != nil {
			s.fail(w, r, err)
			return
		}
		if len(found) > auditBusinesses {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("more than %d businesses have a name like this: write more of it, or use the business's id", auditBusinesses))
			return
		}
		terms = make([]string, len(found))
		for i, b := range found {
			terms[i] = b.ID.String()
		}
		if id, err := uuid.Parse(about); err == nil && len(found) == 0 {
			terms = []string{id.String()} // a business that is gone is still on the record
		}
	}
	var out []entry
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT chain_seq, actor_type, actor_id, action, target, detail, at FROM audit_log a
			WHERE tenant_id = $1 AND chain_seq < $2
			  AND ($4 = '' OR strpos(lower(actor_id), $4) > 0)
			  AND EXISTS (SELECT 1 FROM unnest($5::text[]) p WHERE starts_with(a.action, p))
			  AND EXISTS (SELECT 1 FROM unnest($6::text[]) p WHERE starts_with(a.action, p))
			  AND EXISTS (SELECT 1 FROM unnest($7::text[]) t WHERE t = '' OR strpos(a.target, t) > 0 OR strpos(a.detail::text, t) > 0)
			ORDER BY chain_seq DESC LIMIT $3`, ops.PlatformChain, before, limit+1, by, actions, within, terms)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	more := len(out) > limit
	if more {
		out = slices.Clip(out[:limit])
	}
	writeJSON(w, http.StatusOK, map[string]any{"chain": ops.PlatformChain, "entries": nonNil(out), "has_more": more, "businesses": found, "money_only": !all})
}
