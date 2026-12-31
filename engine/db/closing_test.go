package db_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// Every table with a business's rows says what becomes of them when it is
// closed and removed (migration 02210): they are deleted, or closing_kept.tsv
// says why they stay. And nothing that stays keeps what goes from going.
func TestClosingReachesEveryTable(t *testing.T) {
	d := dbtest.New(t)
	kept := map[string]bool{}
	for _, l := range lines(t, "closing_kept.tsv") {
		f := strings.Split(l, "\t")
		if len(f) != 2 || strings.TrimSpace(f[1]) == "" {
			t.Errorf("closing_kept.tsv: want table and reason separated by a tab: %q", l)
			continue
		}
		kept[f[0]] = true
	}
	goes := map[string]bool{}
	for _, x := range query(t, d, `SELECT c.relname::text FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid WHERE p.polname = 'closing'`) {
		goes[x] = true
	}
	for _, x := range query(t, d, `SELECT c.relname::text FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition`) {
		switch {
		case goes[x] && kept[x]:
			t.Errorf("%s has the policy closing and is in closing_kept.tsv: one or the other", x)
		case !goes[x] && !kept[x]:
			t.Errorf("%s: say what becomes of a removed business's rows. Delete them with\n  GRANT SELECT, DELETE ON %s TO taskiem_closing; CREATE POLICY closing ON %s TO taskiem_closing USING (true);\nor say in closing_kept.tsv why they stay", x, x, x)
		}
		delete(kept, x)
	}
	for x := range kept {
		t.Errorf("closing_kept.tsv lists %s, which has no tenant_id: remove it", x)
	}
	for _, x := range query(t, d, `SELECT c.relname::text FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid WHERE p.polname = 'closing' AND NOT has_table_privilege('taskiem_closing', c.oid, 'DELETE')`) {
		t.Errorf("taskiem_closing may not delete from %s", x)
	}
	// The two references taskiem_closing_remove empties first.
	emptied := map[string]bool{"storefront_actions.workflow_id": true, "school_score_uploads.reading_id": true}
	next := map[string][]string{}
	for _, l := range query(t, d, `SELECT concat_ws(' ', f.conrelid::regclass::text, f.confrelid::regclass::text, (SELECT string_agg(attname::text, ',') FROM pg_attribute WHERE attrelid = f.conrelid AND attnum = ANY (f.conkey) AND attname <> 'tenant_id'))
		FROM pg_constraint f WHERE f.contype = 'f' AND f.conparentid = 0 AND f.confdeltype IN ('a', 'r') AND f.conrelid <> f.confrelid`) {
		p := strings.Fields(l)
		if !goes[p[1]] || len(p) > 2 && emptied[p[0]+"."+p[2]] {
			continue
		}
		if !goes[p[0]] {
			t.Errorf("%s.%s keeps rows of %s from being removed: empty it first in taskiem_closing_remove, or keep %s", p[0], p[2], p[1], p[1])
			continue
		}
		next[p[0]] = append(next[p[0]], p[1])
	}
	state := map[string]int{}
	var walk func(x string, path []string)
	walk = func(x string, path []string) {
		if state[x] == 1 {
			t.Errorf("rows that keep each other from being removed: %s", strings.Join(append(path, x), " -> "))
		}
		if state[x] != 0 {
			return
		}
		state[x] = 1
		for _, y := range next[x] {
			walk(y, append(path, x))
		}
		state[x] = 2
	}
	for x := range next {
		walk(x, nil)
	}
	var member bool
	if err := d.Admin.QueryRow(t.Context(), `SELECT pg_has_role('taskiem_app', 'taskiem_closing', 'MEMBER') OR EXISTS (SELECT 1 FROM pg_auth_members m JOIN pg_roles r ON r.oid = m.member WHERE m.roleid = 'taskiem_closing'::regrole AND r.rolcanlogin AND NOT r.rolsuper)`).Scan(&member); err != nil || member {
		t.Errorf("a login may become taskiem_closing (%v)", err)
	}
}
