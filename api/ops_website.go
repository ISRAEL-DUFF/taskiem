package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// The waiting list, and what people wrote from Taskiem's own website
// (docs/operator-console.md#waiting-list-and-messages). Both are forms of
// Taskiem's own business, so they are in its data tables
// (website/site/README.md): the console reads them there, and keeps only who
// was followed up. Which business that is nobody chooses: it is the one that
// proved Taskiem's website to be its own, so no other's table is ever read.

// websiteLists are the lists and their tables.
var websiteLists = map[string]string{"waiting-list": "waiting_list", "messages": "website_messages"}

const (
	websitePage = 50
	// websiteLook is how many pages are read to find some in the state asked for.
	websiteLook = 10
)

func (s *Server) opsWebsiteRoutes(r chi.Router) {
	r.Get("/website/{list}", s.opsWebsiteList)
	r.Post("/website/{list}/{row}/done", s.opsWebsiteSet(true))
	r.Post("/website/{list}/{row}/undo", s.opsWebsiteSet(false))
}

// opsFollowUp is that someone was answered: how, by whom and when.
type opsFollowUp struct {
	Row  int64     `json:"-"`
	Note string    `json:"note"`
	By   string    `json:"by"`
	At   time.Time `json:"at"`
}

// opsWebsiteRow is one who joined or wrote. Said is every column that has
// something in it, in the table's order.
type opsWebsiteRow struct {
	ID   int64        `json:"id"`
	At   *string      `json:"at"`
	Said []opsSaid    `json:"said"`
	Done *opsFollowUp `json:"done"`
}

type opsSaid struct {
	Column string `json:"column"`
	Title  string `json:"title"`
	Value  string `json:"value"`
}

// ownTable is Taskiem's own business and one of its tables. Missing is what
// is not there yet: "site" (nobody proved the website) or "table".
type ownTable struct {
	tenant  uuid.UUID
	table   datatables.Table
	missing string
}

func (s *Server) opsOwnTable(ctx context.Context, name string) (o ownTable, err error) {
	origins := make([]string, len(s.OwnSites))
	for i, h := range s.OwnSites {
		origins[i] = "https://" + h
	}
	var own []opsTenantRef
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		own, err = opsRows[opsTenantRef](ctx, tx, `SELECT id, name FROM taskiem_ops_own_business($1)`, origins)
		return err
	}); err != nil {
		return o, err
	}
	if len(own) == 0 {
		o.missing = "site"
		return o, nil
	}
	o.tenant, o.missing = own[0].ID, "table"
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{o.tenant}, func(tx pgx.Tx) error {
		tables, err := datatables.ListTables(ctx, tx)
		if i := slices.IndexFunc(tables, func(t datatables.Table) bool { return t.Name == name }); i >= 0 {
			o.table, o.missing = tables[i], ""
		}
		return err
	})
	return o, err
}

// said is a cell as it is read.
func said(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case bool:
		if x {
			return "Yes"
		}
		return "No"
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func rowID(v any) int64 {
	n, _ := strconv.ParseInt(said(v), 10, 64)
	return n
}

func (o ownTable) row(m map[string]any) opsWebsiteRow {
	out := opsWebsiteRow{ID: rowID(m["id"]), Said: []opsSaid{}}
	if at := said(m["created_at"]); at != "" {
		out.At = &at
	}
	for _, c := range o.table.Columns {
		// status is the form's own: staff's follow-up says more.
		if v := said(m[c.Name]); v != "" && c.Name != "status" {
			title := c.Title
			if title == "" {
				title = c.Name
			}
			out.Said = append(out.Said, opsSaid{Column: c.Name, Title: title, Value: v})
		}
	}
	return out
}

// opsWebsiteList is GET /v1/ops/website/{list}?state=&cursor=: the newest
// first, those not followed up unless asked otherwise.
func (s *Server) opsWebsiteList(w http.ResponseWriter, r *http.Request) {
	name, ok := websiteLists[chi.URLParam(r, "list")]
	if !ok {
		writeErr(w, http.StatusNotFound, "no such list")
		return
	}
	state := r.URL.Query().Get("state")
	if state == "" {
		state = "open"
	}
	if !slices.Contains([]string{"open", "done", "all"}, state) {
		writeErr(w, http.StatusBadRequest, "state is open, done or all")
		return
	}
	ctx := r.Context()
	own, err := s.opsOwnTable(ctx, name)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if own.missing != "" {
		writeJSON(w, http.StatusOK, map[string]any{"missing": own.missing, "rows": []any{}, "next": ""})
		return
	}
	tr, err := s.tableRowsFor(ctx, own.tenant, own.table, "ops.website")
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	out, next := []opsWebsiteRow{}, r.URL.Query().Get("cursor")
	for range websiteLook {
		in := map[string]any{"table": own.table.Name, "limit": websitePage, "order": []any{map[string]any{"column": "id", "desc": true}}}
		if next != "" {
			in["cursor"] = next
		}
		page, err := tr.call(ctx, s, "read_rows", in, "")
		if err != nil {
			s.failTables(w, r, err)
			return
		}
		next, _ = page["next_cursor"].(string)
		rows := rowsOf(page)
		ids := make([]int64, 0, len(rows))
		for _, x := range rows {
			m, _ := x.(map[string]any)
			ids = append(ids, rowID(m["id"]))
		}
		var done []opsFollowUp
		if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) (err error) {
			done, err = opsRows[opsFollowUp](ctx, tx, `SELECT row_id, note, done_by, done_at FROM taskiem_ops_followups($1, $2)`, own.table.ID, ids)
			return err
		}); err != nil {
			s.opsDBFail(w, r, err)
			return
		}
		for _, x := range rows {
			m, _ := x.(map[string]any)
			row := own.row(m)
			if i := slices.IndexFunc(done, func(f opsFollowUp) bool { return f.Row == row.ID }); i >= 0 {
				row.Done = &done[i]
			}
			if state == "all" || (state == "done") == (row.Done != nil) {
				out = append(out, row)
			}
		}
		if next == "" || len(out) >= websitePage/2 {
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"missing": "", "rows": out, "next": next})
}

// opsWebsiteSet is POST /v1/ops/website/{list}/{row}/done, with what was done
// as its reason, and …/undo.
func (s *Server) opsWebsiteSet(done bool) http.HandlerFunc {
	op := "ops.website.undo"
	if done {
		op = "ops.website.done"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		list := chi.URLParam(r, "list")
		id, err := strconv.ParseInt(chi.URLParam(r, "row"), 10, 64)
		if err != nil || websiteLists[list] == "" {
			writeErr(w, http.StatusNotFound, "no such message")
			return
		}
		target := fmt.Sprintf("%s/%d", list, id)
		reason, ok := s.opsReasonFor(w, r, op, target)
		if !ok {
			return
		}
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		own, err := s.opsOwnTable(ctx, websiteLists[list])
		if err != nil {
			s.opsDBFail(w, r, err)
			return
		}
		if own.missing != "" {
			writeErr(w, http.StatusNotFound, "no such message")
			return
		}
		var note *string
		if done {
			note = &reason
			tr, err := s.tableRowsFor(ctx, own.tenant, own.table, "ops.website")
			if err != nil {
				s.failTables(w, r, err)
				return
			}
			page, err := tr.call(ctx, s, "read_rows", map[string]any{"table": own.table.Name, "limit": 1, "select": "id",
				"filters": []any{map[string]any{"column": "id", "op": "eq", "value": id}}}, "")
			if err != nil {
				s.failTables(w, r, err)
				return
			}
			if len(rowsOf(page)) == 0 {
				writeErr(w, http.StatusNotFound, "it is no longer in the list")
				return
			}
		}
		if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
			var did bool
			if err := tx.QueryRow(ctx, `SELECT taskiem_ops_followup_set($1, $2, $3, $4)`, own.table.ID, id, note, actor).Scan(&did); err != nil {
				return err
			}
			if !did {
				if done {
					return refuse("someone else has followed this up: open the page again")
				}
				return refuse("it is not marked as followed up now")
			}
			return ops.AuditTx(ctx, tx, actor, op, target, map[string]any{"reason": reason})
		}); err != nil {
			s.opsDataFail(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
