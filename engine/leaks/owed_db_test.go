package leaks_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Money in is a leak only when it could be owed (docs/spec/
// money-in-not-for-an-invoice.md 5.1): each of the four cases opens one
// saying why; money fitting none is not explained yet, never a leak;
// explaining money closes its leak as resolved; leaks of money that no
// longer looks owed close themselves (Q6).
func TestLeakOnlyWhenOwed(t *testing.T) {
	e := rt.New(t)
	in := func(fn func(pgx.Tx) error) {
		t.Helper()
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, fn); err != nil {
			t.Fatal(err)
		}
	}
	log := &moneylog.Log{Pool: e.DB.App, PII: e.Vault}
	inv := &invoicing.Invoices{Pool: e.DB.App, Vault: e.Vault, PageBase: "https://forms.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: e.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	m := &matching.Matcher{Invoices: inv, PII: e.Vault}
	send := func(c invoicing.Customer, kobo int64) invoicing.Invoice {
		t.Helper()
		var x invoicing.Invoice
		in(func(tx pgx.Tx) error {
			var err error
			x, err = inv.Create(ctx, tx, e.Tenant, invoicing.Draft{Customer: c, AmountKobo: kobo}, "user:ada")
			return err
		})
		if _, err := inv.Send(ctx, e.Tenant, x.Number, "user:ada", "k"+x.Number); err != nil {
			t.Fatal(err)
		}
		return x
	}
	heard := func(event string, f map[string]any) uuid.UUID {
		t.Helper()
		if event == "virtual_account.credited" && f["credit_id"] == nil {
			f["credit_id"] = "C-" + f["reference"].(string)
		}
		if _, err := log.RecordEvent(ctx, e.Tenant, "prod", "paystack", "main", event, f); err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		ref, _ := f["payment_id"].(string)
		if ref == "" {
			ref, _ = f["reference"].(string)
		}
		var id uuid.UUID
		in(func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE reference = $1 AND direction = 'in' ORDER BY recorded_at DESC LIMIT 1`, ref).Scan(&id)
		})
		return id
	}
	open := func() []leaks.Leak {
		t.Helper()
		var list []leaks.Leak
		in(func(tx pgx.Tx) error {
			var err error
			list, err = leaks.List(ctx, tx, e.Tenant, "open", 0)
			return err
		})
		return list
	}
	byEntry := func(list []leaks.Leak, id uuid.UUID) *leaks.Leak {
		for i := range list {
			if list[i].EntryID != nil && *list[i].EntryID == id {
				return &list[i]
			}
		}
		return nil
	}
	reject := func(entry uuid.UUID) {
		t.Helper()
		in(func(tx pgx.Tx) error {
			list, err := matching.Open(ctx, tx, e.Tenant, 50)
			for _, s := range list {
				if s.EntryID == entry {
					if _, err := tx.Exec(ctx, `UPDATE money_suggestions SET status = 'rejected' WHERE id = $1`, s.ID); err != nil {
						return err
					}
				}
			}
			return err
		})
	}
	d := &leaks.Detector{Pool: e.DB.App, Now: func() time.Time { return time.Now().Add(25 * time.Hour) }}

	ada := invoicing.Customer{Name: "Ada Obi", Phone: "+2348031234567"}
	bola := invoicing.Customer{Name: "Bola Ade", Phone: "+2348031234568"}

	// 1. Suggested: an invoice for the same amount, the suggestion open.
	send(bola, 1200000)
	suggested := heard("payment.received", map[string]any{"payment_id": "CASE-1", "amount_kobo": int64(1200000)})
	// 2. Due: an invoice for the same amount, its suggestion turned down.
	x2 := send(bola, 1300000)
	due := heard("payment.received", map[string]any{"payment_id": "CASE-2", "amount_kobo": int64(1300000)})
	reject(due)
	// 3. The payer paid for Ada before, and Ada has an invoice open.
	first := send(ada, 1000000)
	paid := heard("virtual_account.credited", map[string]any{"reference": "CASE-3A", "amount_kobo": int64(1000000), "payer_name": "ADA OBI", "payer_account": "0123456789"})
	if _, err := m.Match(ctx, e.Tenant, paid, first.Number, "user:ada"); err != nil {
		t.Fatal(err)
	}
	send(ada, 5000000)
	payer := heard("virtual_account.credited", map[string]any{"reference": "CASE-3B", "amount_kobo": int64(700000), "payer_name": "ADA OBI", "payer_account": "0123456789"})
	reject(payer)
	// 4. Held: a credit naming Ada's account with another account number.
	in(func(tx pgx.Tx) error {
		_, err := inv.RegisterAccount(ctx, tx, e.Tenant, invoicing.AccountIn{Customer: ada, Channel: "paystack/main", AccountNumber: "9900000001", Reference: "CUS_ADA",
			BankName: "Wema Bank"}, "user:ada")
		return err
	})
	held, _, err := log.Record(ctx, e.Tenant, moneylog.Entry{Direction: "in", Kind: "account_credit", Status: "settled", Channel: "paystack/main", Event: "virtual_account.credited",
		Source: "event", Reference: "CUS_ADA", AccountNumber: "9900000009", AmountKobo: ptr(int64(450000))})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	// None: nothing it could be for; and the owner moving money from their
	// wallet on You into the business (a wallet-to-wallet credit).
	stray := heard("payment.received", map[string]any{"payment_id": "STRAY-1", "amount_kobo": int64(333300)})
	wallet, _, err := log.Record(ctx, e.Tenant, moneylog.Entry{Direction: "in", Kind: "account_credit", Status: "settled", Channel: "taskiem/wallet", Event: "transfer",
		Source: "event", Reference: "transfer:" + uuid.NewString(), AmountKobo: ptr(int64(20000000))})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := d.Tenant(ctx, e.Tenant); err != nil {
		t.Fatal(err)
	}
	list := open()
	for _, c := range []struct {
		name  string
		entry uuid.UUID
		why   string
	}{
		{"suggested", suggested, "(Taskiem suggested it)"},
		{"due", due, "It could be for " + x2.Number + " (the same amount is due)"},
		{"payer", payer, "The payer paid before for a customer who still owes"},
		{"held", held, "Matching held it: " + matching.HeldOtherAccount},
	} {
		l := byEntry(list, c.entry)
		if l == nil || l.Kind != "unmatched" || !strings.Contains(l.Detail, "matches no invoice yet. ") || !strings.Contains(l.Detail, c.why) {
			t.Errorf("%s: %+v", c.name, l)
		}
	}
	for name, id := range map[string]uuid.UUID{"stray": stray, "wallet": wallet} {
		if l := byEntry(list, id); l != nil {
			t.Errorf("%s is a leak: %+v", name, l)
		}
	}
	// Not explained yet: counted, never a leak.
	in(func(tx pgx.Tx) error {
		n, kobo, err := matching.NotExplained(ctx, tx, e.Tenant)
		if err != nil {
			return err
		}
		if n != 2 || kobo != 333300+20000000 {
			t.Errorf("not explained yet: %d %d", n, kobo)
		}
		return nil
	})

	// Explaining the money closes its leak as resolved, saying who said
	// what it was.
	if _, err := m.Explain(ctx, e.Tenant, suggested, matching.Explain{Reason: matching.ReasonOwnerMoney}, "user:bisi"); err != nil {
		t.Fatal(err)
	}
	in(func(tx pgx.Tx) error {
		var status, by, note string
		if err := tx.QueryRow(ctx, `SELECT status, closed_by, note FROM money_leaks WHERE entry_id = $1`, suggested).Scan(&status, &by, &note); err != nil {
			return err
		}
		if status != "resolved" || by != "user:bisi" || note != "Said it was the owner's money" {
			t.Errorf("explained leak: %s %s %q", status, by, note)
		}
		return nil
	})
	// Not a leak, with a reason: the leak closes and the money leaves To
	// match.
	l := byEntry(list, due)
	in(func(tx pgx.Tx) error {
		if _, err := leaks.Close(ctx, tx, e.Tenant, l.ID, "not_a_leak", nil, "", "user:ada", time.Now()); err != nil {
			return err
		}
		_, err := matching.ExplainTx(ctx, tx, e.Tenant, due, matching.Explain{Reason: matching.ReasonSale}, "user:ada", time.Now())
		return err
	})
	in(func(tx pgx.Tx) error {
		u, err := matching.Unmatched(ctx, tx, e.Tenant, 50)
		for _, p := range u {
			if p.EntryID == due {
				t.Errorf("explained by Not a leak, still in To match: %+v", p)
			}
		}
		return err
	})

	// The switch-over (Q6): a leak opened under the old rule, about money
	// that could not be owed, closes itself.
	in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO money_leaks (id, tenant_id, kind, subject, entry_id, amount_kobo, detail) VALUES ($1, $2, 'unmatched', $3, $4, 333300, '₦3,333 came in and matches no invoice')`,
			uuid.New(), e.Tenant, stray.String(), stray)
		return err
	})
	if _, err := d.Tenant(ctx, e.Tenant); err != nil {
		t.Fatal(err)
	}
	in(func(tx pgx.Tx) error {
		var status, by, note string
		if err := tx.QueryRow(ctx, `SELECT status, closed_by, note FROM money_leaks WHERE entry_id = $1`, stray).Scan(&status, &by, &note); err != nil {
			return err
		}
		if status != "resolved" || by != "system:leaks" || note != leaks.NoLongerOwed {
			t.Errorf("old leak: %s %s %q", status, by, note)
		}
		return nil
	})
	// The rest stay open.
	if l := byEntry(open(), payer); l == nil {
		t.Error("the payer's leak closed")
	}
}

func ptr[T any](v T) *T { return &v }
