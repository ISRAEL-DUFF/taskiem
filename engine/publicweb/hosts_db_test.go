package publicweb_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/publicweb"
)

func TestHostLookup(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	tn := d.SeedTenant(t, nil)
	site := uuid.New()
	if _, err := d.Admin.Exec(ctx, `INSERT INTO public_hosts (host, tenant_id, kind, site_id, verified_at) VALUES
		('ada-kitchen.shops.test', $1, 'storefront', $2, now()),
		('pending.shops.test', $1, 'storefront', $2, NULL),
		('paused.shops.test', $1, 'form', $2, now())`, tn.ID, site); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE public_hosts SET status = 'suspended' WHERE host = 'paused.shops.test'`); err != nil {
		t.Fatal(err)
	}
	lookup := publicweb.DBLookup(d.PublicPool(t, 2))

	s, ok, err := lookup(ctx, "Ada-Kitchen.Shops.Test")
	if err != nil || !ok || s.Tenant != tn.ID || s.ID != site || s.Kind != "storefront" || s.Suspended {
		t.Fatalf("verified host: %+v %v %v", s, ok, err)
	}
	if _, ok, err := lookup(ctx, "pending.shops.test"); err != nil || ok {
		t.Fatalf("an unverified host must not serve: %v %v", ok, err)
	}
	if _, ok, err := lookup(ctx, "nobody.shops.test"); err != nil || ok {
		t.Fatalf("unknown host: %v %v", ok, err)
	}
	if s, ok, _ := lookup(ctx, "paused.shops.test"); !ok || !s.Suspended {
		t.Fatalf("suspended host: %+v %v", s, ok)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, tn.ID); err != nil {
		t.Fatal(err)
	}
	if s, ok, _ := lookup(ctx, "ada-kitchen.shops.test"); !ok || !s.Suspended {
		t.Fatalf("a suspended tenant's host must answer as suspended: %+v %v", s, ok)
	}
}

// TestTLSAskOwnDomain: the proxy may obtain a certificate for a business's
// own domain only while it is verified.
func TestTLSAskOwnDomain(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	tn := d.SeedTenant(t, nil)
	sf := uuid.New()
	if _, err := d.Admin.Exec(ctx, `INSERT INTO storefronts (id, tenant_id, slug, created_by) VALUES ($1, $2, 'ada-kitchen', 'user:ada')`, sf, tn.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `INSERT INTO storefront_domains (id, tenant_id, storefront_id, host, token, created_by) VALUES
		($1, $2, $3, 'adakitchen.ng', 'taskiem-domain-verify=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 'user:ada'),
		($4, $2, $3, 'pending.example.com', 'taskiem-domain-verify=bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb', 'user:ada')`, uuid.New(), tn.ID, sf, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := db.InTenantTx(ctx, d.App, []uuid.UUID{tn.ID}, func(tx pgx.Tx) error {
		var ok bool
		return tx.QueryRow(ctx, `SELECT taskiem_storefront_claim_domain(id) FROM storefront_domains WHERE host = 'adakitchen.ng'`).Scan(&ok)
	}); err != nil {
		t.Fatal(err)
	}
	s := &publicweb.Server{Lookup: publicweb.DBLookup(d.PublicPool(t, 2))}
	s.Handler()
	for host, want := range map[string]int{"adakitchen.ng": 200, "pending.example.com": 404, "nobody.example.com": 404} {
		w := httptest.NewRecorder()
		s.TLSAsk(w, httptest.NewRequest("GET", "/tls/ask?domain="+host, nil))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", host, w.Code, want)
		}
	}
	// A draft page has no primary domain to redirect to.
	if site, ok, err := publicweb.DBLookup(d.PublicPool(t, 1))(ctx, "adakitchen.ng"); err != nil || !ok || site.Primary != "" {
		t.Fatalf("draft: %+v %v %v", site, ok, err)
	}
}

// TestPublicRoleReachesNothingElse: taskiem_public reads no table and may
// execute no privileged function but its own. A function Postgres lets
// PUBLIC execute by default would otherwise be open to it. Trigger
// functions are left out: Postgres refuses to call them directly.
func TestPublicRoleReachesNothingElse(t *testing.T) {
	d := dbtest.New(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tn := d.SeedTenant(t, nil)
	pub := d.PublicPool(t, 2)

	for _, q := range []string{`SELECT count(*) FROM tenants`, `SELECT count(*) FROM public_hosts`, `SELECT count(*) FROM runs`, `SELECT count(*) FROM users`} {
		var n int
		if err := pub.QueryRow(ctx, q).Scan(&n); err == nil {
			t.Errorf("taskiem_public ran %q", q)
		}
	}
	if _, err := pub.Exec(ctx, `INSERT INTO public_hosts (host, tenant_id, kind, site_id, verified_at) VALUES ('x.shops.test', $1, 'form', $1, now())`, tn.ID); err == nil {
		t.Error("taskiem_public wrote a host")
	}

	var tables []string
	rows, err := d.Admin.Query(ctx, `SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p', 'v', 'm')
		  AND (has_table_privilege('taskiem_public', c.oid, 'SELECT') OR has_table_privilege('taskiem_public', c.oid, 'INSERT')
		    OR has_table_privilege('taskiem_public', c.oid, 'UPDATE') OR has_table_privilege('taskiem_public', c.oid, 'DELETE'))`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, n)
	}
	rows.Close()
	if len(tables) > 0 {
		t.Errorf("taskiem_public has privileges on %v", tables)
	}

	var definers []string
	rows, err = d.Admin.Query(ctx, `SELECT p.oid::regprocedure::text FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'public' AND p.prosecdef AND p.prorettype <> 'trigger'::regtype
		  AND has_function_privilege('taskiem_public', p.oid, 'EXECUTE')
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		definers = append(definers, n)
	}
	rows.Close()
	allowed := map[string]bool{
		// Taskiem's own words in each language, as native speakers checked them (02350).
		"taskiem_content()": true, "taskiem_translations()": true,
		"taskiem_public_host(text)": true, "taskiem_public_embed_origins(uuid)": true,
		"taskiem_public_storefront(uuid)": true, "taskiem_public_storefront_catalogue(uuid)": true,
		// Fronts (F3): a front's list, by its table.
		"taskiem_public_storefront_list(uuid,text)": true,
		// How many are left of a page's counted products, and nothing else of its stock (what a business buys §4.1, 00502).
		"taskiem_product_left(uuid,text[])": true,
		// Which of those are sold out for today alone ("Sold out today", busy day phase 5), gated the same.
		"taskiem_product_out_today(uuid,text[])": true,
		// A published shop's pickup places, for its customers to choose where they collect (busy day phase 7).
		"taskiem_public_pickup_places(uuid)":                      true,
		"taskiem_public_submit(uuid,text,text,bytea,bytea,bytea)": true, "taskiem_public_order_status(text,bytea)": true, "taskiem_public_order_money(text,bytea)": true,
		// Whether that order is to be collected and its customer was told it is ready: a yes or no, by its status key.
		"taskiem_public_order_ready(text,bytea)": true,
		"taskiem_public_order_notes(text,bytea)": true,
		// An order's lines, how it is had and its front, for its status page; nothing of the customer (shopping plan P5).
		"taskiem_public_order_receipt(text,bytea)": true,
		// Bookings (S4): the services and free time, holding a slot, a booking's status and the customer's changes.
		"taskiem_public_storefront_services(uuid)": true, "taskiem_public_busy(uuid,timestamp with time zone,timestamp with time zone)": true,
		"taskiem_public_book(uuid,text,bytea,bytea,bytea,text,timestamp with time zone,timestamp with time zone,integer)": true,
		"taskiem_public_booking(text,bytea)": true, "taskiem_public_price_change(text,bytea)": true,
		"taskiem_public_change(text,bytea,text,integer,timestamp with time zone,timestamp with time zone,timestamp with time zone,integer)": true,
		// Fronts (F1): a submission and a booking to an action by its id; the two above are their wrappers for a release.
		"taskiem_public_submit_action(uuid,text,bytea,bytea,bytea)":                                                              true,
		"taskiem_public_book_action(uuid,text,bytea,bytea,bytea,text,timestamp with time zone,timestamp with time zone,integer)": true,
		// Hire (F5): a claim on a list's item for dates, and what is taken between two times.
		"taskiem_public_claim(uuid,text,bytea,bytea,bytea,text,integer,timestamp with time zone,timestamp with time zone)": true,
		"taskiem_public_taken(uuid,timestamp with time zone,timestamp with time zone)":                                     true,
		// A hire's or a space's cancel or move from its status link (shopping plan P6d).
		"taskiem_public_change_held(text,bytea,text,timestamp with time zone,timestamp with time zone)": true,
		// Several items in one hire, ticket or class order, all or none (shopping plan P6b).
		"taskiem_public_claim_lines(uuid,text,bytea,bytea,bytea,text[],integer[],timestamp with time zone,timestamp with time zone)": true,
		// Hosted forms (S7): a form, a one-time link, a form step's request, a submission and its files, codes and status links.
		"taskiem_public_form(text)": true, "taskiem_public_form_link(bytea)": true, "taskiem_public_form_request(bytea)": true,
		"taskiem_public_form_submit(uuid,uuid,uuid,bytea,text,bytea,bytea,bytea)": true, "taskiem_public_form_upload(uuid,text,bytea)": true,
		"taskiem_public_form_code(uuid,bytea,bytea,bytea)": true, "taskiem_public_form_code_check(uuid,bytea,bytea)": true,
		// A code asked for with who asks and the number across forms (E10, migration 00444).
		"taskiem_public_form_code_ask(uuid,bytea,bytea,bytea,bytea,bytea)": true,
		"taskiem_public_form_status(text,bytea)":                           true, "taskiem_public_report(text,text,text,text,bytea,bytea)": true,
		// A form over its own submission limit is guarded for an hour (forms 7.3, F68b).
		"taskiem_public_form_tripped(uuid)": true,
		// Own domains (S6): a storefront's primary domain, where its other hosts redirect.
		"taskiem_public_storefront_domain(uuid)": true,
		// Email triggers (N10): the mail role checks a recipient and leaves a sealed message.
		"taskiem_mail_recipient(text)": true, "taskiem_mail_receive(uuid,uuid,bytea,bytea,bytea)": true, "taskiem_public_brand(uuid)": true,
		// Updates for people outside a business (N11): a thank-you page's or standing page's link codes, where they point.
		"taskiem_reach_code_put(bytea,uuid,text,bytea)": true, "taskiem_reach_targets(uuid)": true, "taskiem_reach_page(text)": true,
		// Invoices (decision 0045, T3): an invoice's page, by its token, with nothing personal.
		"taskiem_public_customer_invoice(bytea)": true,
		// Paying an invoice (T4): asking for an account number or a payment link, and what the page shows of them.
		"taskiem_public_invoice_request(bytea,text,bigint)": true, "taskiem_public_invoice_payment(bytea)": true,
		"taskiem_public_order_request(text,bytea)": true, "taskiem_public_order_payment(text,bytea)": true,
		// Rating a delivery from the status page (dispatch D5).
		"taskiem_public_order_rate(text,bytea,integer)": true, "taskiem_public_order_delivery(text,bytea)": true,
		// The customer's own account number on their invoice's page (W3): the number and bank only.
		"taskiem_public_invoice_own_account(bytea)": true,
		// The business's own bank account on its invoice's page (01524): the bank, number and name it prints.
		"taskiem_public_invoice_bank_account(bytea)": true,
		// A school receipt's verification page (B5): Valid or Voided, the school, the amount and the date, by the receipt's token.
		"taskiem_public_school_receipt(bytea)": true,
		// Any business's receipt or credit note, and a school's, by its token (01496).
		"taskiem_public_receipt(bytea)":                 true,
		"taskiem_public_report_card(bytea)":             true,
		"taskiem_public_school_family_card(bytea,uuid)": true,
		// A school family's page (B6): the link, the family's students, invoices, receipts and requests, and what its forms send to the inbox.
		"taskiem_public_school_family(bytea)": true, "taskiem_public_school_family_students(bytea)": true, "taskiem_public_school_family_invoices(bytea)": true,
		"taskiem_public_school_family_receipts(bytea)": true, "taskiem_public_school_family_requests(bytea)": true,
		"taskiem_public_school_family_ask(bytea,text,uuid,bytea,bytea)": true,
		// The family's published results as they stand now (02600), by its live link's token: ids and states only,
		// and no card while held, so an older link can say that a result was corrected or released since.
		"taskiem_public_school_family_results(bytea)": true,
		// The family page's questions (docs/spec/voice.md §36): checked and counted, 20 a day, voice in the school's minutes.
		"taskiem_public_school_family_voice(bytea,text,integer,boolean)": true,
		// Business links: a business's link code, printed on its invoice's page (decision 0061).
		"taskiem_public_link_code(uuid)": true,
		// A customer's page (decision 0060, R5): their open lines with nothing personal, and paying towards the total.
		"taskiem_public_customer_link(bytea)": true, "taskiem_public_customer_link_request(bytea,text,bigint)": true,
		"taskiem_public_customer_link_payment(bytea)": true, "taskiem_public_customer_link_own_account(bytea)": true,
		// A customer's "Your orders" page (orderslink.go, 01502).
		"taskiem_public_orders_link(bytea)": true, "taskiem_public_orders_link_code_ask(bytea,bytea,bytea,bytea)": true,
		"taskiem_public_orders_link_code_check(bytea,bytea)": true, "taskiem_public_orders_link_refresh(bytea)": true,
		"taskiem_public_orders_link_pdf(bytea,text)": true,
		// Forms that sell (L0, L3 and its review): a keep only for an order form that follows up and was not sent, which of a
		// published storefront's forms follow up, and a restore link of the site's business: claimed once by its hash (the
		// choice only), its page before it is used (the form it restores), and its Stop (nothing read back).
		"taskiem_public_form_keep(uuid,bytea,bytea)": true, "taskiem_public_form_followups(uuid)": true,
		"taskiem_public_form_restore(bytea,uuid)": true, "taskiem_public_form_restore_ok(bytea,uuid)": true, "taskiem_public_form_stop(bytea,uuid)": true,
		// Forms that sell (L4): the category Meta gave the built-in follow-up template in a storefront's business's
		// own WhatsApp number's account, where it is approved with our words and the owner lets follow-ups go there
		// (one word or none; the founder's direction of 25 November 2026), and the storefront's address of a
		// follow-up's link not past its time, for the template's button on the form host.
		"taskiem_public_form_followup_whatsapp(uuid,text)": true, "taskiem_public_form_back_where(bytea)": true,
		// E-commerce (E6): a discount code of a published storefront's business as an order may use it now: what it
		// takes off and of which products, or nothing when it is unknown, off, past its day or used up. Asked only
		// when a form is sent, behind the form's rate limit.
		"taskiem_public_discount(uuid,text)": true,
		// E-commerce phase 4 (§10.5): adds a count of visits to an enabled order form of a published storefront's
		// active business, by source word and a day about today; writes totals only, reads nothing back.
		"taskiem_public_form_visits(uuid,uuid,text,date,integer)": true,
		// The mail server, which has this role, says whether it takes calls (02250): writes that one line, reads nothing back.
		"taskiem_mail_in_checked(text)": true,
		// What Taskiem pays for, such as putting a family's spoken question into words (02270): adds to a day's count, of nobody, reads nothing back.
		"taskiem_used(text,text,text,text,bigint,bigint,bigint,bigint,bigint,bigint)": true, "taskiem_switched_off()": true}
	for _, f := range definers {
		if !allowed[f] {
			t.Errorf("taskiem_public may execute the privileged function %s", f)
		}
	}
}
