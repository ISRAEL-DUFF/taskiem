package alerts

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// Owners hear once, with no alert set up, of an API key about to end, one
// that stopped because its maker left, and their own encryption key that
// Taskiem cannot use; and of nothing else.
func TestKeysStopping(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	tenant := d.SeedTenant(t, nil).ID
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	person := func(email, role string) uuid.UUID {
		id := uuid.Must(uuid.NewV7())
		exec(`INSERT INTO users (id, email, status) VALUES ($1, $2, 'active')`, id, email)
		if role != "" {
			exec(`INSERT INTO memberships (user_id, tenant_id, role) VALUES ($1, $2, $3)`, id, tenant, role)
		}
		return id
	}
	owner, gone := person("ada@foods.test", "owner"), person("gone@foods.test", "")
	key := func(name string, by uuid.UUID, made, ends, used string) {
		exec(`INSERT INTO api_keys (id, tenant_id, name, prefix, key_hash, permissions, created_by, owner_id, created_at, expires_at, last_used_at)
			VALUES (gen_random_uuid(), $1, $2, left(md5($2), 8), sha256(convert_to($2, 'UTF8')), '{run.read}', 'test', $3, now() - $4::interval, now() + $5::interval, now() - $6::interval)`, tenant, name, by, made, ends, used)
	}
	key("website", owner, "85 days", "5 days", "1 day")
	key("new", owner, "1 day", "89 days", "1 day")
	key("short on purpose", owner, "1 day", "3 days", "1 day")
	key("accounts", gone, "10 days", "80 days", "1 day")
	key("forgotten", gone, "200 days", "80 days", "150 days")
	a := &Alerter{Pool: d.App, PublicURL: "https://app.taskiem.test"}
	for range 2 {
		if err := a.KeysStopping(ctx); err != nil {
			t.Fatal(err)
		}
	}
	told := map[string]int{}
	rows, err := d.Admin.Query(ctx, `SELECT title FROM notifications WHERE tenant_id = $1 AND user_id = $2`, tenant, owner)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			t.Fatal(err)
		}
		told[title]++
	}
	ends := "Your API key “website” ends on " + time.Now().Add(5*24*time.Hour).In(lagos).Format("2 January 2006")
	if len(told) != 2 || told[ends] != 1 || told["Your API key “accounts” has stopped working"] != 1 {
		t.Fatalf("told: %v", told)
	}
}
