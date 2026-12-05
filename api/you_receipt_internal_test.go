package api

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/pdf"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// A receipt from a person's money space is in the person's name, as they
// are named now: "Sent with Taskiem by Tolu Ade" (personal-money.md §6).
func TestYouReceiptIsInThePersonsName(t *testing.T) {
	ctx := context.Background()
	e := rt.New(t)
	s := &Server{Store: e.Store, Vault: e.Vault, Registry: e.Registry, Logger: slog.New(slog.DiscardHandler)}
	person := uuid.Must(uuid.NewV7())
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, 'tolu@ade.test', 'Tolu  Ade')`, person); err != nil {
		t.Fatal(err)
	}
	space, err := s.moneySpace(ctx, person, true)
	if err != nil || space == uuid.Nil {
		t.Fatalf("the money space: %v %v", space, err)
	}
	if again, err := s.moneySpace(ctx, person, true); err != nil || again != space {
		t.Fatalf("made twice: %v %v", again, err)
	}
	id := uuid.New()
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by,
		status, finished_at) VALUES ($1, $2, 'MUSA BELLO', 'GTBank', '058', '{"$pii": "x"}', '6789', 4500000, 'other', $3, 'paid', now())`, id, space, person.String()); err != nil {
		t.Fatal(err)
	}
	read := func() receiptView {
		t.Helper()
		var rc receiptView
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
			var err error
			rc, _, err = s.paidReceiptTx(ctx, tx, space, id, true)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return rc
	}
	rc := read()
	out, err := renderPayReceipt(rc)
	if err != nil {
		t.Fatal(err)
	}
	if rc.Business != "Tolu Ade" || !drawn(t, out, "Sent with Taskiem by Tolu Ade.") {
		t.Fatalf("the receipt: %+v", rc)
	}
	// Renamed: the next receipt says the new name.
	if _, err := e.DB.Admin.Exec(ctx, `UPDATE users SET name = 'Tolulope Ade' WHERE id = $1`, person); err != nil {
		t.Fatal(err)
	}
	s.keepMoneySpaceName(ctx, person, space)
	if rc := read(); rc.Business != "Tolulope Ade" {
		t.Fatalf("renamed: %+v", rc)
	}
}

// drawn reports whether a PDF draws text, in either font.
func drawn(t *testing.T, doc []byte, text string) bool {
	t.Helper()
	reg, bld, err := pdf.Fonts()
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	rest := doc
	for {
		i := bytes.Index(rest, []byte("stream\n"))
		j := bytes.Index(rest, []byte("\nendstream"))
		if i < 0 || j < i {
			break
		}
		if r, err := zlib.NewReader(bytes.NewReader(rest[i+len("stream\n") : j])); err == nil {
			b, _ := io.ReadAll(r)
			all.Write(b)
		}
		rest = rest[j+len("\nendstream"):]
	}
	for _, f := range []*pdf.Font{reg, bld} {
		var hex strings.Builder
		for _, r := range text {
			fmt.Fprintf(&hex, "%04X", f.Glyph(r))
		}
		if strings.Contains(all.String(), hex.String()) {
			return true
		}
	}
	return false
}

// A receipt for electricity carries its token only: the meter's address
// is never opened for it, so an erased address does not break it, and an
// erased token is left off (never a failure).
func TestReceiptOpensTheTokenOnly(t *testing.T) {
	ctx := context.Background()
	e := rt.New(t)
	s := &Server{Store: e.Store, Vault: e.Vault, Registry: e.Registry, Logger: slog.New(slog.DiscardHandler)}
	person := uuid.Must(uuid.NewV7())
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, 'tolu@ade.test', 'Tolu Ade')`, person); err != nil {
		t.Fatal(err)
	}
	space, err := s.moneySpace(ctx, person, true)
	if err != nil {
		t.Fatal(err)
	}
	// An envelope whose subject has no key: erased.
	erased := `{"$pii": "address", "subject": "gone", "ct": "AAAA"}`
	bill := func(token string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by,
			status, finished_at, kind) VALUES ($1, $2, 'IKEJA ELECTRIC', 'Ikeja Electric', 'ikedc', '{"$pii": "x"}', '5678', 500000, 'utilities', $3, 'paid', now(), 'bill')`,
			id, space, person.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO payment_bills (payment_id, tenant_id, category, biller_id, biller_name, customer_field, meter_type, address_sealed, token_sealed, units)
			VALUES ($1, $2, 'electricity', 'ikedc', 'Ikeja Electric', 'meter_number', 'prepaid', $3::jsonb, $4::jsonb, '12.5 kWh')`, id, space, erased, token); err != nil {
			t.Fatal(err)
		}
		return id
	}
	var sealed map[string]any
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
		var err error
		sealed, err = e.Vault.SealTx(ctx, tx, space, "token", "1234567890123456")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(sealed)
	read := func(id uuid.UUID) (receiveView receiptView, err error) {
		err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
			var err error
			receiveView, _, err = s.paidReceiptTx(ctx, tx, space, id, true)
			return err
		})
		return
	}
	rc, err := read(bill(string(raw)))
	if err != nil || rc.Token != "1234567890123456" || rc.Units != "12.5 kWh" {
		t.Fatalf("the token with its address erased: %+v %v", rc, err)
	}
	rc, err = read(bill(strings.Replace(erased, "address", "token", 1)))
	if err != nil || rc.Token != "" {
		t.Fatalf("an erased token: %+v %v", rc, err)
	}
}
