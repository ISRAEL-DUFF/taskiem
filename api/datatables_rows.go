package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/csvsafe"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Rows go through the connector's actions on the data_tables connection,
// as a workflow step's would: the API checks values against the table's
// columns first, sends an Idempotency-Key with every write (the
// request's own, or a fresh one), and never puts a row in a log or an
// audit entry.

const (
	// importMaxRows is the most rows one CSV import takes.
	importMaxRows = 5000
	// importBatch is how many rows go to Xenibase in one write.
	importBatch = 500
	// exportMaxRows is the most rows one export writes.
	exportMaxRows = 100000
	// exportPage is the page size an export reads with.
	exportPage = 1000
	// maxImportBytes bounds the CSV file.
	maxImportBytes = 16 << 20
)

// keyCharset is what the data API takes as an Idempotency-Key, as the
// connector's manifest limits it.
var keyCharset = regexp.MustCompile(`^[A-Za-z0-9_-]{1,255}$`)

// idempotencyKey is the request's Idempotency-Key, or a fresh one.
func idempotencyKey(r *http.Request) (string, error) {
	k := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if k == "" {
		return "api-" + uuid.Must(uuid.NewV7()).String(), nil
	}
	if !keyCharset.MatchString(k) {
		return "", fmt.Errorf("%w: Idempotency-Key is 1 to 255 letters, digits, dashes and underscores", errBadRequest)
	}
	return k, nil
}

// optionalKey is the request's Idempotency-Key when it sent one, "" when
// it sent none.
func optionalKey(r *http.Request) (string, error) {
	k := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if k != "" && !keyCharset.MatchString(k) {
		return "", fmt.Errorf("%w: Idempotency-Key is 1 to 255 letters, digits, dashes and underscores", errBadRequest)
	}
	return k, nil
}

// tableRows is the table in the path with the connector ready to act on
// its rows.
type tableRows struct {
	tenant uuid.UUID
	table  datatables.Table
	conn   *connector.Connector
	creds  map[string]string
	hc     *http.Client
}

func (s *Server) tableRows(r *http.Request) (tableRows, error) {
	t, err := s.loadTable(r)
	if err != nil {
		return tableRows{}, err
	}
	return s.tableRowsFor(r.Context(), principalFrom(r.Context()).TenantID, t, tablesPurpose)
}

// tableRowsFor is a table with the connector ready to act on its rows,
// the connection read recorded under purpose (the API's, or the chat's).
func (s *Server) tableRowsFor(ctx context.Context, tenant uuid.UUID, t datatables.Table, purpose string) (tableRows, error) {
	conn, creds, hc, err := s.xenibaseConnection(ctx, tenant, datatables.ConnectionName, purpose)
	if err != nil {
		return tableRows{}, err
	}
	return tableRows{tenant: tenant, table: t, conn: conn, creds: creds, hc: hc}, nil
}

// writable refuses changing a kept table's rows (datatables.ErrKept).
func (tr tableRows) writable() error { return datatables.Writable(tr.table) }

// call runs one connector action on the table's connection. Every write
// to a kept table is refused here, whichever handler asked, before
// anything is sent.
func (tr tableRows) call(ctx context.Context, s *Server, action string, in map[string]any, key string) (map[string]any, error) {
	if datatables.WritesRows(action) {
		if err := tr.writable(); err != nil {
			return nil, err
		}
	}
	req := connector.Request{Input: in, Credentials: tr.creds, HTTP: tr.hc, Logger: s.Logger, Attempt: 1}
	if key != "" {
		req.IdempotencyKey, req.KeyFirstSent = key, time.Now()
	}
	resp, err := tr.conn.Actions[action].Execute(ctx, req)
	if err != nil {
		return nil, err
	}
	if datatables.WritesRows(action) && tr.tenant != uuid.Nil {
		// An open page over the table is told (pages §9, pages_live.go).
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tr.tenant}, func(tx pgx.Tx) error {
			return datatables.MarkRowsChanged(ctx, tx, tr.tenant, tr.table.Name)
		}); err != nil {
			s.Logger.Warn("tables: marking the rows changed", "err", err)
		}
	}
	out, _ := resp.Output.(map[string]any)
	return out, nil
}

// known reports whether a column may be filtered or ordered on.
func (tr tableRows) known(col string) bool { return knownColumn(tr.table.Columns, col) }

func knownColumn(cols []datatables.Column, col string) bool {
	if col == "id" || col == "created_at" || col == "updated_at" {
		return true
	}
	for _, c := range cols {
		if c.Name == col {
			return true
		}
	}
	return false
}

// searchFilter is the read_rows filter for a search q: column:text on
// one of the table's columns, or text alone matched on every text column a
// person reads (a kept table's inside numbers, its ..._id columns, only
// when q has a figure in it); false when there is no column to search.
func searchFilter(t datatables.Table, q string) (map[string]any, bool) {
	on := func(col, text string) map[string]any {
		return map[string]any{"column": col, "op": "ilike", "value": "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(text)) + "%"}
	}
	if col, text, ok := strings.Cut(q, ":"); ok && knownColumn(t.Columns, col) {
		return on(col, text), true
	}
	var all []any
	word := !strings.ContainsAny(q, "0123456789")
	for _, c := range t.Columns {
		if c.Type != "text" && c.Type != "phone" && c.Type != "email" || word && t.Kept() && strings.HasSuffix(c.Name, "_id") {
			continue
		}
		if all = append(all, on(c.Name, q)); len(all) == maxAnyFilters {
			break
		}
	}
	switch len(all) {
	case 0:
		return nil, false
	case 1:
		return all[0].(map[string]any), true
	}
	return map[string]any{"any": all}, true
}

// pageLimit reads limit (1 to 1,000; default 50).
func pageLimit(v string, def int) (int, error) {
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 1000 {
		return 0, fmt.Errorf("%w: limit is 1 to 1000", errBadRequest)
	}
	return n, nil
}

// listTableRows is a page of rows, newest first: ?limit, ?cursor and ?q,
// a search as column:text (the column must be text, phone or email) or
// text alone, matched on every text column.
func (s *Server) listTableRows(w http.ResponseWriter, r *http.Request) {
	tr, err := s.tableRows(r)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	limit, err := pageLimit(r.URL.Query().Get("limit"), 50)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	in := map[string]any{"table": tr.table.Name, "limit": limit, "order": []any{map[string]any{"column": "id", "desc": true}}}
	if cur := r.URL.Query().Get("cursor"); cur != "" {
		in["cursor"] = cur
	}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		f, ok := searchFilter(tr.table, q)
		if !ok {
			writeErr(w, http.StatusBadRequest, "q searches a text column: give it as column:text")
			return
		}
		in["filters"] = []any{f}
	}
	out, err := tr.call(r.Context(), s, "read_rows", in, "")
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rowsOf(out), "next_cursor": out["next_cursor"]})
}

func rowsOf(out map[string]any) []any {
	rows, _ := out["rows"].([]any)
	if rows == nil {
		rows = []any{}
	}
	return rows
}

// maxAnyFilters is the most filters an any group holds (the connector's
// own limit).
const maxAnyFilters = 20

type rowsQuery struct {
	Filters []json.RawMessage `json:"filters"`
	Order   []json.RawMessage `json:"order"`
	Limit   int               `json:"limit"`
	Cursor  string            `json:"cursor"`
	Count   string            `json:"count"`
}

// queryTableRows is a page of rows by the connector's structured
// filters and order (read_rows), so a client can do what a workflow
// step can.
func (s *Server) queryTableRows(w http.ResponseWriter, r *http.Request) {
	var req rowsQuery
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	tr, err := s.tableRows(r)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	in := map[string]any{"table": tr.table.Name}
	in["limit"] = 50
	if req.Limit != 0 {
		if req.Limit < 1 || req.Limit > 1000 {
			writeErr(w, http.StatusBadRequest, "limit is 1 to 1000")
			return
		}
		in["limit"] = req.Limit
	}
	named := func(list []json.RawMessage, what string) ([]any, error) {
		out := make([]any, 0, len(list))
		for i, raw := range list {
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, fmt.Errorf("%w: %s[%d] is not an object", errBadRequest, what, i)
			}
			if group, has := m["any"]; has && what == "filters" {
				// One of these holds: a search across several columns.
				list, ok := group.([]any)
				if !ok || len(list) == 0 || len(list) > maxAnyFilters || len(m) != 1 {
					return nil, fmt.Errorf("%w: %s[%d]: any is a list of 1 to %d filters, alone in its object", errBadRequest, what, i, maxAnyFilters)
				}
				for j, sub := range list {
					sm, ok := sub.(map[string]any)
					if !ok || sm["any"] != nil {
						return nil, fmt.Errorf("%w: %s[%d].any[%d] is not a filter", errBadRequest, what, i, j)
					}
					if col, _ := sm["column"].(string); !tr.known(col) {
						return nil, fmt.Errorf("%w: %s[%d].any[%d]: the table has no column %q", errBadRequest, what, i, j, col)
					}
				}
				out = append(out, m)
				continue
			}
			col, _ := m["column"].(string)
			if !tr.known(col) {
				return nil, fmt.Errorf("%w: %s[%d]: the table has no column %q", errBadRequest, what, i, col)
			}
			out = append(out, m)
		}
		return out, nil
	}
	if len(req.Filters) > 0 {
		f, err := named(req.Filters, "filters")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		in["filters"] = f
	}
	if len(req.Order) > 0 {
		o, err := named(req.Order, "order")
		if err != nil {
			s.fail(w, r, err)
			return
		}
		in["order"] = o
	} else {
		in["order"] = []any{map[string]any{"column": "id", "desc": true}}
	}
	if req.Cursor != "" {
		in["cursor"] = req.Cursor
	}
	if req.Count != "" {
		if req.Count != "exact" && req.Count != "estimated" {
			writeErr(w, http.StatusBadRequest, "count is exact or estimated")
			return
		}
		in["count"] = req.Count
	}
	out, err := tr.call(r.Context(), s, "read_rows", in, "")
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	ans := map[string]any{"rows": rowsOf(out), "next_cursor": out["next_cursor"]}
	if req.Count != "" {
		ans["count"] = out["count"]
	}
	writeJSON(w, http.StatusOK, ans)
}

type rowsReq struct {
	Rows []map[string]any `json:"rows"`
	Row  map[string]any   `json:"row"`
}

// insertTableRows inserts one row or up to 1,000, checked against the
// columns, under the request's Idempotency-Key.
func (s *Server) insertTableRows(w http.ResponseWriter, r *http.Request) {
	var req rowsReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	key, err := idempotencyKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	rows := req.Rows
	if req.Row != nil {
		if rows != nil {
			writeErr(w, http.StatusBadRequest, "give rows or row, not both")
			return
		}
		rows = []map[string]any{req.Row}
	}
	if len(rows) == 0 || len(rows) > 1000 {
		writeErr(w, http.StatusBadRequest, "rows is a list of 1 to 1,000 objects, or row one object")
		return
	}
	tr, err := s.tableRows(r)
	if err == nil {
		err = tr.writable()
	}
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	checked := make([]any, 0, len(rows))
	for i, row := range rows {
		x, err := datatables.CheckRow(tr.table.Columns, row, true, false)
		if err != nil {
			msg := strings.TrimPrefix(err.Error(), "invalid: ")
			if len(rows) > 1 {
				msg = fmt.Sprintf("row %d: %s", i+1, msg)
			}
			writeErr(w, http.StatusBadRequest, msg)
			return
		}
		checked = append(checked, x)
	}
	out, err := tr.call(r.Context(), s, "insert_rows", map[string]any{"table": tr.table.Name, "rows": checked}, key)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	s.auditRows(r, tr, "table.row.insert", map[string]any{"rows": len(checked), "affected": out["affected"], "replayed": out["replayed"] == true})
	if out["replayed"] != true && len(rows) == 1 {
		s.rowDiary(r, tr.table, rows[0], true)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"affected": out["affected"], "rows": rowsOf(out), "replayed": out["replayed"] == true})
}

// rowKey reads the row id in the path.
func rowKey(r *http.Request) (int64, error) {
	n, err := strconv.ParseInt(chi.URLParam(r, "row"), 10, 64)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("row: %w", datatables.ErrNotFound)
	}
	return n, nil
}

// updateTableRow sets columns on one row by its id: {"set": {...}}.
func (s *Server) updateTableRow(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Set map[string]any `json:"set"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	key, err := idempotencyKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := rowKey(r)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	tr, err := s.tableRows(r)
	if err == nil {
		err = tr.writable()
	}
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	set, err := datatables.CheckRow(tr.table.Columns, req.Set, false, false)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	out, err := tr.call(r.Context(), s, "update_rows", map[string]any{"table": tr.table.Name, "key": id, "set": set, "max_affected": 1}, key)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	rows := rowsOf(out)
	if n, _ := out["affected"].(int); n == 0 && len(rows) == 0 {
		writeErr(w, http.StatusNotFound, "no row "+strconv.FormatInt(id, 10))
		return
	}
	var row any
	if len(rows) > 0 {
		row = rows[0]
	}
	s.auditRows(r, tr, "table.row.update", map[string]any{"row_id": id, "replayed": out["replayed"] == true})
	if out["replayed"] != true {
		s.rowDiary(r, tr.table, req.Set, false)
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": out["affected"], "row": row, "replayed": out["replayed"] == true})
}

func (s *Server) deleteTableRow(w http.ResponseWriter, r *http.Request) {
	key, err := idempotencyKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := rowKey(r)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	tr, err := s.tableRows(r)
	if err == nil {
		err = tr.writable()
	}
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	out, err := tr.call(r.Context(), s, "delete_rows", map[string]any{"table": tr.table.Name, "key": id, "max_affected": 1}, key)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	if n, _ := out["affected"].(int); n == 0 {
		writeErr(w, http.StatusNotFound, "no row "+strconv.FormatInt(id, 10))
		return
	}
	s.auditRows(r, tr, "table.row.delete", map[string]any{"row_id": id, "replayed": out["replayed"] == true})
	writeJSON(w, http.StatusOK, map[string]any{"affected": out["affected"], "replayed": out["replayed"] == true})
}

// --- CSV ---

// importTableRows takes a CSV file (multipart field file) whose header
// names columns, up to 5,000 rows, in batches of 500 upserted on id when
// the file has an id column and inserted otherwise, each batch under its
// own key from the import id and the batch's index. The import id is
// derived from the request's Idempotency-Key, or without one from the
// file itself, and the table: a retried import (a timeout, a batch that
// failed) sends the same keys, and the batches that already went in are
// answered from Xenibase's replay instead of being written again. Sending
// the same file again on purpose needs a new Idempotency-Key.
func (s *Server) importTableRows(w http.ResponseWriter, r *http.Request) {
	tr, err := s.tableRows(r)
	if err == nil {
		err = tr.writable()
	}
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	given := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if given != "" && !keyCharset.MatchString(given) {
		s.fail(w, r, fmt.Errorf("%w: Idempotency-Key is 1 to 255 letters, digits, dashes and underscores", errBadRequest))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	if err := r.ParseMultipartForm(1 << 20); err != nil { //nolint:gosec // the body is bounded by MaxBytesReader above
		writeErr(w, http.StatusBadRequest, "send the CSV as a multipart form with a file field (at most 16 MB)")
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "the form has no file field")
		return
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "the file could not be read")
		return
	}
	// Headers matching no column by name or title, matched by the person
	// (the mapping field: {"Header": "column"}, "" to leave one out).
	var mapping map[string]string
	if m := r.FormValue("mapping"); m != "" {
		if err := json.Unmarshal([]byte(m), &mapping); err != nil {
			writeErr(w, http.StatusBadRequest, "the mapping is not a list of header to column")
			return
		}
	}
	rows, hasID, err := readCSV(bytes.NewReader(data), tr.table.Columns, mapping)
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w. Nothing came in: mend the file and import it again", err))
		return
	}
	importID := importIDFor(tr.table.ID, given, data)
	var unknown []int64
	if hasID {
		if unknown, err = s.unknownRows(r.Context(), tr, rows); err != nil {
			s.failTables(w, r, err)
			return
		}
	}
	res, err := s.importRows(r.Context(), tr, rows, hasID, importID)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "table.import", tr.table.Name, map[string]any{"table_id": tr.table.ID, "import_id": importID, "rows": len(rows), "imported": res.Imported, "batches": res.Batches, "upsert": hasID})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"import_id": importID, "rows": len(rows), "imported": res.Imported, "batches": res.Batches, "replayed_batches": res.Replayed, "mode": res.Mode,
		"already": res.Already, "new_ids": append([]int64{}, unknown[:min(len(unknown), 20)]...), "new_id_rows": len(unknown)})
}

// unknownRows are the ids an import's rows carry that no row of the table
// has: each comes in as a new row under that id, and the person is told.
func (s *Server) unknownRows(ctx context.Context, tr tableRows, rows []any) ([]int64, error) {
	var unknown []int64
	for start := 0; start < len(rows); start += importBatch {
		var ids []any
		for _, row := range rows[start:min(start+importBatch, len(rows))] {
			m, _ := row.(map[string]any)
			if id, ok := m["id"].(int64); ok {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			continue
		}
		out, err := tr.call(ctx, s, "read_rows", map[string]any{"table": tr.table.Name, "limit": importBatch, "select": "id",
			"filters": []any{map[string]any{"column": "id", "op": "in", "values": ids}}}, "")
		if err != nil {
			return nil, err
		}
		have := map[string]bool{}
		for _, r := range rowsOf(out) {
			m, _ := r.(map[string]any)
			have[cell(m["id"])] = true
		}
		for _, id := range ids {
			if !have[cell(id)] {
				unknown = append(unknown, id.(int64))
			}
		}
	}
	return unknown, nil
}

// importResult is what an import wrote: rows, batches, the batches
// answered from Xenibase's replay and the rows in them (Already: they came
// in before, from the same file), and insert_rows or upsert_rows.
type importResult struct {
	Imported, Batches, Replayed, Already int
	Mode                                 string
}

// importRows writes checked rows to the table in batches of 500, each under
// its own key from the import id and the batch's index, upserted on id when
// the rows carry one: a retried import sends the same keys, and the batches
// that went in are answered from Xenibase's replay instead of written
// again. The API's import and a file sent in chat both use it.
func (s *Server) importRows(ctx context.Context, tr tableRows, rows []any, hasID bool, importID string) (importResult, error) {
	res := importResult{Mode: "insert_rows"}
	if hasID {
		res.Mode = "upsert_rows"
	}
	for start := 0; start < len(rows); start += importBatch {
		end := min(start+importBatch, len(rows))
		in := map[string]any{"table": tr.table.Name, "rows": rows[start:end], "return": "minimal"}
		if hasID {
			in["on_conflict"] = []any{"id"}
		}
		out, err := tr.call(ctx, s, res.Mode, in, "imp-"+importID+"-"+strconv.Itoa(res.Batches))
		if err != nil {
			if start == 0 {
				return res, fmt.Errorf("rows 1 to %d did not come in: %w", end, err)
			}
			return res, fmt.Errorf("rows 1 to %d came in, rows %d to %d did not: %w. Import the same file again: nothing comes in twice", start, start+1, end, err)
		}
		res.Batches++
		if n, ok := out["affected"].(int); ok {
			res.Imported += n
		} else {
			res.Imported += end - start
		}
		if out["replayed"] == true {
			res.Replayed++
			res.Already += end - start
		}
	}
	return res, nil
}

// importIDFor is an import's id: from the caller's Idempotency-Key when
// given, else from the file's contents, and always the table's.
func importIDFor(table uuid.UUID, key string, file []byte) string {
	h := sha256.New()
	h.Write(table[:])
	if key != "" {
		h.Write([]byte("key\x00" + key))
	} else {
		h.Write([]byte("file\x00"))
		h.Write(file)
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// readCSV parses a CSV whose header row names the table's columns (id
// allowed; created_at and updated_at ignored) into checked rows.
// headerKey is a header or column name as matched: lower case, letters
// and digits only ("Phone Number", "phone_number" and "PhoneNumber" match).
func headerKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// readCSV reads an import: each header is the column it names, by name or
// title loosely (N5), or by mapping (header -> column, "" to leave it
// out), for the headers that match none.
func readCSV(rd io.Reader, cols []datatables.Column, mapping ...map[string]string) ([]any, bool, error) {
	cr := csv.NewReader(rd)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, false, fmt.Errorf("%w: the file has no header row", errBadRequest)
	}
	var recs [][]string
	rows := 0
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, false, fmt.Errorf("%w: line %d: %w", errBadRequest, line, err)
		}
		if strings.TrimSpace(strings.Join(rec, "")) == "" {
			recs = append(recs, nil) // kept, so lines keep their numbers
			continue
		}
		if rows++; rows > importMaxRows {
			return nil, false, fmt.Errorf("%w: at most %d rows per import; split the file", errBadRequest, importMaxRows)
		}
		recs = append(recs, rec)
	}
	var mapped map[string]string
	if len(mapping) > 0 {
		mapped = mapping[0]
	}
	return importRecords(header, recs, cols, mapped)
}

// importRecords checks a file's records as rows of the table: each header
// the column it names (headerColumns), each cell checked as the API
// checks a value; a record numbered as its line in the file (the header
// is line 1). Blank records are left out. Every record is checked before
// any is refused, so the first few that are wrong are told together.
func importRecords(header []string, recs [][]string, cols []datatables.Column, mapped map[string]string) (rows []any, hasID bool, err error) {
	names, unmatched, err := headerColumns(header, cols, mapped)
	if err != nil {
		return nil, false, err
	}
	if len(unmatched) > 0 {
		return nil, false, fmt.Errorf("%w: the table has no column for %s: match each to a column, or leave it out", errBadRequest, strings.Join(quoteAll(unmatched), ", "))
	}
	types := map[string]string{}
	for _, c := range cols {
		types[c.Name] = c.Type
	}
	hasID = slices.Contains(names, "id")
	var wrong []string
	refused := 0
	refuse := func(line int, why string) {
		if refused++; refused <= 3 {
			wrong = append(wrong, fmt.Sprintf("line %d: %s", line, why))
		}
	}
	for i, rec := range recs {
		line := i + 2
		raw := map[string]any{}
		empty := true
		for i, v := range rec {
			if i >= len(names) {
				return nil, false, fmt.Errorf("%w: line %d has more cells than the header", errBadRequest, line)
			}
			if names[i] == "" || names[i] == "created_at" || names[i] == "updated_at" {
				continue
			}
			if strings.TrimSpace(v) != "" {
				empty = false
			}
			raw[names[i]] = csvUnescape(types[names[i]], v)
		}
		if empty {
			continue
		}
		row, err := datatables.CheckRow(cols, raw, !hasID, hasID)
		if err != nil {
			refuse(line, strings.TrimPrefix(err.Error(), "invalid: "))
			continue
		}
		if hasID {
			if _, ok := row["id"]; !ok {
				refuse(line, "id is empty; leave the id column out to add new rows")
				continue
			}
		}
		rows = append(rows, row)
	}
	switch {
	case refused == 1:
		return nil, false, fmt.Errorf("%w: %s", errBadRequest, wrong[0])
	case refused > 1:
		return nil, false, fmt.Errorf("%w: %d rows were refused. %s", errBadRequest, refused, strings.Join(wrong, "; "))
	}
	if len(rows) == 0 {
		return nil, false, fmt.Errorf("%w: the file has no rows", errBadRequest)
	}
	return rows, hasID, nil
}

// headerColumns are the columns a file's headers name, by name or title
// loosely (N5), or by mapped (header -> column, "" to leave it out), and
// the headers that match none.
func headerColumns(header []string, cols []datatables.Column, mapped map[string]string) (names, unmatched []string, err error) {
	known := map[string]bool{"id": true, "created_at": true, "updated_at": true}
	byKey := map[string]string{"id": "id", "createdat": "created_at", "updatedat": "updated_at"}
	for _, c := range cols {
		known[c.Name] = true
		byKey[headerKey(c.Name)] = c.Name
		if c.Title != "" {
			if _, taken := byKey[headerKey(c.Title)]; !taken {
				byKey[headerKey(c.Title)] = c.Name
			}
		}
	}
	names = make([]string, len(header))
	for i, h := range header {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))
		if to, ok := mapped[h]; ok {
			if to != "" && !known[to] {
				return nil, nil, fmt.Errorf("%w: the table has no column %q to put %q in", errBadRequest, to, h)
			}
			names[i] = to
		} else if n, ok := byKey[headerKey(h)]; ok {
			names[i] = n
		} else {
			unmatched = append(unmatched, h)
		}
	}
	return names, unmatched, nil
}

// titleHeadings heads an export with what the owner calls each column. One
// whose title an import would read as another column keeps its name.
func titleHeadings(header []string, cols []datatables.Column) []string {
	key := map[string]int{"id": 1, "createdat": 1, "updatedat": 1}
	for _, c := range cols {
		key[headerKey(c.Name)]++
		if k := headerKey(c.Title); k != headerKey(c.Name) {
			key[k]++
		}
	}
	out := slices.Clone(header)
	for i, h := range out {
		if j := slices.IndexFunc(cols, func(c datatables.Column) bool { return c.Name == h }); j >= 0 && headerKey(cols[j].Title) != "" && key[headerKey(cols[j].Title)] == 1 {
			out[i] = cols[j].Title
		}
	}
	return out
}

// exportTableRows writes the table as CSV: id, the columns, created_at
// and updated_at, paging through read_rows up to 100,000 rows.
func (s *Server) exportTableRows(w http.ResponseWriter, r *http.Request) {
	tr, err := s.tableRows(r)
	if err != nil {
		s.failTables(w, r, err)
		return
	}
	header := []string{"id"}
	types := map[string]string{}
	for _, c := range tr.table.Columns {
		header = append(header, c.Name)
		types[c.Name] = c.Type
	}
	header = append(header, "created_at", "updated_at")
	w.Header().Set("Content-Type", mime.FormatMediaType("text/csv", map[string]string{"charset": "utf-8"}))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": tr.table.Name + ".csv"}))
	cw := csv.NewWriter(w)
	cursor := ""
	written := 0
	first := true
	for written < exportMaxRows {
		in := map[string]any{"table": tr.table.Name, "limit": min(exportPage, exportMaxRows-written), "order": []any{map[string]any{"column": "id"}}}
		if cursor != "" {
			in["cursor"] = cursor
		}
		out, err := tr.call(r.Context(), s, "read_rows", in, "")
		if err != nil {
			if first {
				s.failTables(w, r, err)
				return
			}
			// The 200 and the first rows are out: abort the response, so
			// the download fails rather than looking complete.
			s.Logger.Warn("data tables: export stopped early", "table", tr.table.Name, "written", written, "err", pii.Redact(err.Error()))
			s.auditRows(r, tr, "table.export", map[string]any{"rows": written, "complete": false})
			panic(http.ErrAbortHandler)
		}
		if first {
			if r.URL.Query().Get("headings") == "titles" {
				_ = cw.Write(titleHeadings(header, tr.table.Columns))
			} else {
				_ = cw.Write(header)
			}
			first = false
		}
		rows := rowsOf(out)
		for _, row := range rows {
			m, _ := row.(map[string]any)
			rec := make([]string, len(header))
			for i, h := range header {
				rec[i] = csvSafe(types[h], cell(m[h]))
			}
			_ = cw.Write(rec)
			written++
		}
		cursor, _ = out["next_cursor"].(string)
		if cursor == "" || len(rows) == 0 {
			break
		}
	}
	cw.Flush()
	s.auditRows(r, tr, "table.export", map[string]any{"rows": written, "complete": true, "capped": written >= exportMaxRows})
}

// auditRows records a change to a table's rows, or an export, in the
// tenant's audit chain: the table, counts and row ids, never values. The
// write has happened by then, so a failure to record it is logged, not
// answered as a failure (a retry would not undo it).
func (s *Server) auditRows(r *http.Request, tr tableRows, action string, detail map[string]any) {
	detail["table_id"] = tr.table.ID
	if err := s.tx(r, func(tx pgx.Tx) error { return auditTx(r, tx, action, tr.table.Name, detail) }); err != nil {
		s.Logger.Error("data tables: recording the audit entry", "action", action, "table", tr.table.Name, "err", err)
	}
}

// csvSafe guards an exported text cell against formula injection with the
// guard every export shares (engine/csvsafe). Only text-like columns: a
// number stays a number. Import takes the apostrophe off again
// (csvUnescape), so an export imports back unchanged.
func csvSafe(colType, v string) string {
	switch colType {
	case "text", "phone", "email", "json":
		return csvsafe.Text(v)
	}
	return v
}

// csvUnescape undoes csvSafe on an imported text cell.
func csvUnescape(colType, v string) string {
	switch colType {
	case "text", "phone", "email", "json":
		return csvsafe.Unguard(v)
	case "number", "integer":
		return datatables.FileNumber(v) // 5,000 and ₦5,000
	}
	return v
}

// cell renders a value as a CSV cell.
func cell(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case json.Number:
		return x.String()
	}
	raw, _ := json.Marshal(v)
	return string(raw)
}

func quoteAll(list []string) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = strconv.Quote(s)
	}
	return out
}

// rowDiary tells a row added or changed by a person as a diary line
// (chat_changes.go): a service, when the table is the storefront's
// services; another table's row only when a chat tool saved it
// (X-Taskiem-Diary), so imports and page edits stay quiet.
func (s *Server) rowDiary(r *http.Request, t datatables.Table, row map[string]any, added bool) {
	p := principalFrom(r.Context())
	if p == nil || p.UserID == uuid.Nil {
		return
	}
	var sf storefront.Storefront
	_ = s.tx(r, func(tx pgx.Tx) (err error) {
		sf, err = storefront.Get(r.Context(), tx, p.TenantID)
		return err
	})
	if sf.ServicesTable != nil && *sf.ServicesTable == t.ID {
		m := sf.ServicesColumns
		name, _ := row[m.Name].(string)
		if name == "" && added {
			return
		}
		if !added {
			if name == "" {
				name = "a service"
			}
			s.diaryChange(r.Context(), p, "Changed the service "+name)
			return
		}
		line := "New service: " + name
		if v, ok := row[m.Duration]; ok && m.Duration != "" {
			line += fmt.Sprintf(", %v min", v)
		}
		if v, ok := row[m.Price]; ok && m.Price != "" {
			if f, ok := v.(float64); ok {
				line += ", " + naira(int64(f*100))
			}
		}
		s.diaryChange(r.Context(), p, line)
		return
	}
	if r.Header.Get("X-Taskiem-Diary") == "" {
		return
	}
	title := t.Title
	if title == "" {
		title = t.Name
	}
	if added {
		s.diaryChange(r.Context(), p, "Added a row to "+title)
	} else {
		s.diaryChange(r.Context(), p, "Changed a row of "+title)
	}
}
