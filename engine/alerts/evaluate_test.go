package alerts

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// A rule that cannot be looked at leaves the business's others looked at.
func TestOneRuleThatFailsLeavesTheOthers(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	tn := d.SeedTenant(t, nil).ID
	bad, good := uuid.New(), uuid.New()
	if _, err := d.Admin.Exec(ctx, `INSERT INTO alert_rules (id, tenant_id, name, kind, channel_ids, created_by, created_at) VALUES
		($1, $3, 'first', 'key_health', '{}', 'u', now() - interval '1 day'), ($2, $3, 'second', 'key_health', '{}', 'u', now())`, bad, good, tn); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `CREATE FUNCTION pg_temp_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.name = 'first' THEN RAISE 'not this one'; END IF; RETURN NEW; END $$;
		CREATE TRIGGER fail BEFORE UPDATE ON alert_rules FOR EACH ROW EXECUTE FUNCTION pg_temp_fail()`); err != nil {
		t.Fatal(err)
	}
	a := &Alerter{Pool: d.App, PublicURL: "https://app.example"}
	if err := a.Evaluate(ctx, tn); err == nil {
		t.Fatal("the one that fails is not told")
	}
	var looked bool
	if err := d.Admin.QueryRow(ctx, `SELECT checked_until > now() - interval '5 minutes' FROM alert_rules WHERE id = $1`, good).Scan(&looked); err != nil || !looked {
		t.Fatalf("the other rule was not looked at: %v", err)
	}
}
