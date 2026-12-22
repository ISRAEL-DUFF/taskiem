package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
)

// A person's phone number is read in their own scope, or by a business
// that already has them as a customer: never by a business with no
// conversation with them, and never with no scope at all.
func TestAPersonsPhoneIsReadOnlyInScope(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	const number = "+2348031110001"
	tolu, _ := w.personIn(t, number)
	person := personID(t, tolu)
	tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})
	w.tenant(t, "Other Shop", "owner@other.test")
	other := tenantIDNamed(t, w.world, "Other Shop")

	read := func(tx pgx.Tx) (string, error) {
		var phone *string
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_phone_of($1)`, person).Scan(&phone); err != nil || phone == nil {
			return "", err
		}
		return *phone, nil
	}
	refused := func(err error) bool {
		var pe *pgconn.PgError
		return errors.As(err, &pe) && pe.Code == "42501"
	}
	var got string
	err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{other}, func(tx pgx.Tx) (err error) { got, err = read(tx); return err })
	if !refused(err) {
		t.Errorf("a business with no conversation with the person read %q (%v)", got, err)
	}
	err = pgx.BeginFunc(ctx, w.env.DB.App, func(tx pgx.Tx) (err error) { got, err = read(tx); return err })
	if !refused(err) {
		t.Errorf("with no scope at all the phone read %q (%v)", got, err)
	}
	someone := uuid.Must(uuid.NewV7())
	err = db.InPersonTx(ctx, w.env.DB.App, someone, func(tx pgx.Tx) (err error) { got, err = read(tx); return err })
	if !refused(err) {
		t.Errorf("another person read %q (%v)", got, err)
	}
	if err := db.InPersonTx(ctx, w.env.DB.App, person, func(tx pgx.Tx) (err error) { got, err = read(tx); return err }); err != nil || got != number {
		t.Errorf("the person's own read: %q (%v)", got, err)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) (err error) { got, err = read(tx); return err }); err != nil || got != number {
		t.Errorf("the business they are a customer of: %q (%v)", got, err)
	}
	// The person's own pages still show it.
	if me := tolu.must(200, "GET", "/v1/me", nil); !strings.Contains(toJSON(me), number) {
		t.Errorf("the person's own account does not show their phone: %.300s", toJSON(me))
	}
}

// The business writes first to a person who ordered with it in the app
// and has no conversation yet: the thread is opened under the phone on
// the order, which the business was given, not under whatever phone the
// person's account has now.
func TestAppThreadForAnOrderIsOpenedUnderTheOrdersPhone(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	tolu, _ := w.personIn(t, "+2348031110001")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	var item string
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["items"].([]any) {
		if x.(map[string]any)["name"] == "Jollof rice" {
			item = x.(map[string]any)["id"].(string)
		}
	}
	ref := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": []any{map[string]any{"item_id": item, "quantity": 1}}, "fulfilment": "pickup"},
		"Idempotency-Key", uuid.NewString())["order"].(map[string]any)["reference"].(string)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	// The order becomes that of a person with no conversation with the
	// business, as one placed through a shared basket is, whose account
	// has another phone now.
	bisi, _ := w.personIn(t, "+2348031110002")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET person_id = $2 WHERE reference = $1`, ref, personID(t, bisi)); err != nil {
		t.Fatal(err)
	}
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref})["id"].(string)
	var same bool
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT c.subject_id = (SELECT o.subject_id FROM customer_conversations o WHERE o.tenant_id = c.tenant_id AND o.person_id = $2 AND o.line = 'app')
		FROM customer_conversations c WHERE c.id = $1`, thread, personID(t, tolu)).Scan(&same); err != nil {
		t.Fatal(err)
	}
	if !same {
		t.Error("the thread was opened under the person's current phone, which the business was never given, not the phone on the order")
	}
}
