package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/voice"
)

// The review of V7's server (docs/spec/voice.md §36, "Fixed after
// review").

// withDoorVoice gives the door world's business, and each business named,
// voice notes on, heard as the map says by their seconds.
func (w *doorShopWorld) withDoorVoice(t *testing.T, also ...*client) map[int]string {
	t.Helper()
	heard := map[int]string{}
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{Respond: func(a voice.Audio) (voice.Transcript, error) {
		d, _ := voice.Duration(a.Data, a.MimeType)
		return voice.Transcript{Text: heard[int(d.Round(time.Second)/time.Second)]}, nil
	}}, Limits: voice.Limits{MaxBytes: 64 << 10, MaxDuration: 60 * time.Second}, Retention: time.Hour}
	w.srv.OrderReadInline = true
	for _, c := range append([]*client{w.owner}, also...) {
		c.must(200, "PUT", "/v1/languages", map[string]any{"languages": []string{}, "voice_notes": true})
	}
	return heard
}

// newSchoolIn is a school in the door world with one family (Ebube and
// Chidi, their guardian on phone) invoiced for the term: its owner and id.
func (w *doorShopWorld) newSchoolIn(t *testing.T, phone string) (*client, uuid.UUID) {
	t.Helper()
	schools.WireReceipts(w.srv.Invoices, &schools.Schools{Pool: w.env.DB.App, Vault: w.env.Vault, Invoices: w.srv.Invoices})
	owner := w.tenant(t, "Greenfield", "proprietor@greenfield.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	// Its page published, so parents may start a chat in the app.
	verifyPhone(t, w.world, owner, "phone", "business")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "greenfield", "draft": map[string]any{"name": "Greenfield"}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	j1 := owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	tid := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-14", "ends_on": "2099-12-11", "fees_due_on": "2099-09-07"})["id"].(string)
	csv := "Name,Admission number,Class,Guardian name,Phone\nEbube Eze,GCA/001,JSS 1 A,Ngozi Eze," + phone + "\nChidi Eze,GCA/002,JSS 1 A,Ngozi Eze," + phone + "\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+tid+"/start", nil)
	owner.must(200, "PUT", "/v1/schools/terms/"+tid+"/fees/"+j1["id"].(string), map[string]any{"items": []any{
		map[string]any{"name": "Tuition", "amount_kobo": 10_000_000, "kind": "required"}}})
	p := owner.must(200, "POST", "/v1/schools/terms/"+tid+"/invoice", map[string]any{})["plan"].(map[string]any)
	owner.must(200, "POST", "/v1/schools/terms/"+tid+"/invoice", map[string]any{"confirm": p["hash"], "send": true})
	return owner, tenantIDNamed(t, w.world, "Greenfield")
}

// V7 review 1, privacy: an app thread is answered by its person's number
// now, never by the subject the thread was made with. Tolu changes their
// number; the old one goes to Ade, who orders from the shop, and to a
// school's guardian. Nothing of Ade's or of the guardian's family is ever
// answered to Tolu, typed or said, in the shop or at the school: with the
// change carried to the business (the thread's subject follows the
// number), and as if it never reached it (the subject as it was made).
// The number's holder now is answered about their own; their typed
// promise in the app reaches the bursar (V7 review 6).
func TestCustomerVoiceNumberRecycled(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	const old, newer = "+2348031110041", "+2348031110042"
	school, schoolID := w.newSchoolIn(t, "08031110041")
	heard := w.withDoorVoice(t, school)

	tolu, _ := w.personIn(t, old)
	toluID := personID(t, tolu)
	shopChat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	schoolChat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": schoolID})["id"].(string)
	w.changePhone(t, tolu, old, newer)

	// The old number, now Ade's: an order with the shop in the app.
	ade, _ := w.personIn(t, old)
	adeID := personID(t, ade)
	adeChat := ade.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	order := map[string]any{"lines": []any{map[string]any{"item_id": doorItem(t, w.owner, "Jollof rice"), "quantity": 2}}, "fulfilment": "pickup"}
	ref := ade.must(201, "POST", "/v1/me/chats/"+adeChat+"/orders", order, "Idempotency-Key", "a1")["order"].(map[string]any)["reference"].(string)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	subjectOf := func(tenant, person uuid.UUID) string {
		t.Helper()
		var s string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT subject_id FROM customer_conversations WHERE tenant_id = $1 AND person_id = $2 AND line = 'app'`, tenant, person).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	oldShop := subjectOf(w.biz, adeID)
	var oldSchool string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT subject_id FROM school_guardians WHERE tenant_id = $1`, schoolID).Scan(&oldSchool); err != nil {
		t.Fatal(err)
	}
	// The root: Tolu's threads' subject followed the number.
	if subjectOf(w.biz, toluID) == oldShop || subjectOf(schoolID, toluID) == oldSchool {
		t.Fatal("an app thread's subject stayed the number its person left")
	}

	seconds := 10
	never := func(stage string) {
		t.Helper()
		for _, q := range []struct{ chat, words, secret string }{
			{shopChat, "Is my order ready?", ref},
			{schoolChat, "How much I still owe for Ebube?", "Ebube"},
			{schoolChat, "Has Chidi result come out?", "Chidi"},
		} {
			before := len(tolu.must(200, "GET", "/v1/me/chats/"+q.chat+"/messages", nil)["messages"].([]any))
			tolu.must(201, "POST", "/v1/me/chats/"+q.chat+"/messages", map[string]any{"text": q.words})
			seconds++
			heard[seconds] = q.words
			if code, _ := tolu.postFile(t, "/v1/me/chats/"+q.chat+"/files", "note.ogg", voice.TestOgg(seconds, 100), nil); code != 201 {
				t.Fatalf("%s: a voice note: %d", stage, code)
			}
			msgs := tolu.must(200, "GET", "/v1/me/chats/"+q.chat+"/messages", nil)["messages"].([]any)
			for _, m := range msgs[before:] {
				m := m.(map[string]any)
				v, _ := m["voice"].(map[string]any)
				if m["mine"] == false || v != nil && v["answered"] != "" || strings.Contains(toJSON(m["card"]), q.secret) {
					t.Fatalf("%s: answered to Tolu from another's records (%q): %s", stage, q.words, toJSON(msgs[before:]))
				}
			}
		}
	}
	never("the change carried")

	// As if the change never reached either business.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_conversations SET subject_id = CASE WHEN tenant_id = $2 THEN $3 ELSE $4 END
		WHERE person_id = $1 AND line = 'app'`, toluID, w.biz, oldShop, oldSchool); err != nil {
		t.Fatal(err)
	}
	never("the subject as made")
	// Nor shown to the business as theirs: what they owe, a card of an
	// order or invoice of another's.
	shopThread := w.threadOf(t, toluID)
	w.owner.must(409, "POST", "/v1/customer-chats/"+shopThread+"/messages", map[string]any{"card": map[string]any{"type": "order", "reference": ref}})

	// Ade, the number's holder now, is answered about their own order.
	ade.must(201, "POST", "/v1/me/chats/"+adeChat+"/messages", map[string]any{"text": "Is my order ready?"})
	msgs := ade.must(200, "GET", "/v1/me/chats/"+adeChat+"/messages", nil)["messages"].([]any)
	if card, _ := msgs[len(msgs)-1].(map[string]any)["card"].(map[string]any); card == nil || card["reference"] != ref {
		t.Fatalf("Ade's own order: %s", toJSON(msgs[len(msgs)-1]))
	}
	// And at the school, Ade (the guardian's number) promises in the app,
	// typed: a card for the bursar.
	adeSchool := ade.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": schoolID})["id"].(string)
	ade.must(201, "POST", "/v1/me/chats/"+adeSchool+"/messages", map[string]any{"text": "I go pay half for Ebube on Friday, the rest next week"})
	var thread uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 AND person_id = $2 AND line = 'app'`, schoolID, adeID).Scan(&thread); err != nil {
		t.Fatal(err)
	}
	bm := school.must(200, "GET", "/v1/customer-chats/"+thread.String()+"/messages", nil)["messages"].([]any)
	if sp, _ := bm[len(bm)-1].(map[string]any)["suggested_plan"].(map[string]any); sp == nil || len(sp["parts"].([]any)) != 2 {
		t.Fatalf("the typed promise in the app: %s", toJSON(bm[len(bm)-1]))
	}
}

// Gap: who has it. An order on its way is answered with the first name of
// the rider who holds it.
func TestCustomerAnswerWhoHasIt(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	w.withDoorVoice(t)
	w.srv.Riders = &riders.Riders{Pool: w.env.DB.App, Vault: w.env.Vault}
	w.srv.Dispatch = &dispatch.Dispatch{Pool: w.env.DB.App, Vault: w.env.Vault, Riders: w.srv.Riders, Orders: w.srv.Orders}
	tolu, _ := w.personIn(t, "+2348031120151")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	order := map[string]any{"lines": []any{map[string]any{"item_id": doorItem(t, w.owner, "Jollof rice"), "quantity": 1}},
		"fulfilment": "delivery", "zone": "Yaba", "address": "12 Herbert Macaulay Way"}
	ref := tolu.must(201, "POST", "/v1/me/chats/"+id+"/orders", order, "Idempotency-Key", "w1")["order"].(map[string]any)["reference"].(string)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	ask := func() map[string]any {
		t.Helper()
		tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "Where is my order?"})
		msgs := tolu.must(200, "GET", "/v1/me/chats/"+id+"/messages", nil)["messages"].([]any)
		card, _ := msgs[len(msgs)-1].(map[string]any)["card"].(map[string]any)
		if card == nil || card["reference"] != ref {
			t.Fatalf("not answered: %s", toJSON(msgs[len(msgs)-1]))
		}
		return card
	}
	if strings.Contains(toJSON(ask()), "bringing it") {
		t.Fatal("a rider named before one has it")
	}
	rider := uuid.New()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		name, err := w.env.Vault.SealTx(ctx, tx, w.biz, "name", "Musa Bello")
		if err != nil {
			return err
		}
		phone, err := w.env.Vault.SealTx(ctx, tx, w.biz, "phone", "+2348031120159")
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO riders (id, tenant_id, phone_hash, phone, name, created_by) VALUES ($1, $2, $3, $4, $5, 'test')`, rider, w.biz, make([]byte, 32), phone, name)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO deliveries (id, tenant_id, order_id, rider_id, status, offered_by, expires_at, accepted_at, picked_up_at)
		SELECT gen_random_uuid(), $1, o.id, $2, 'picked_up', 'test', now() + interval '1 hour', now() - interval '10 minutes', now() FROM storefront_orders o WHERE o.reference = $3`,
		w.biz, rider, ref); err != nil {
		t.Fatal(err)
	}
	if card := ask(); !strings.Contains(toJSON(card["lines"]), "With Musa, who is bringing it.") || strings.Contains(toJSON(card), "Bello") {
		t.Fatalf("who has it: %s", toJSON(card))
	}
}
