package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneydigest"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// moneyInChat is a business whose payments are asked about in chat.
type moneyInChat struct {
	log    *moneylog.Log
	m      *matching.Matcher
	tenant uuid.UUID
	owner  *client
	seq    int
}

func newMoneyInChat(t *testing.T, w *world, owner *client, tick func()) *moneyInChat {
	t.Helper()
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	x := &moneyInChat{log: log, owner: owner, tenant: tenantIDNamed(t, w, "Ada Foods")}
	x.m = &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault, Suggested: w.srv.MatchSuggested}
	return x
}

// paid sends an invoice for kobo and has the same amount come in from
// its customer: matching suggests it, and the members are asked. It
// answers the money's id.
func (x *moneyInChat) paid(t *testing.T, w *world, kobo int64, tick func()) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	x.seq++
	name := fmt.Sprintf("Customer %c", 'A'+x.seq)
	inv := x.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": name, "phone": fmt.Sprintf("+23480312345%02d", x.seq)}, "amount_kobo": kobo})
	x.owner.must(200, "POST", "/v1/invoices/"+inv["id"].(string)+"/send", nil, "Idempotency-Key", "send-"+name)
	ref := fmt.Sprintf("VA-%d", x.seq)
	if _, err := x.log.RecordEvent(ctx, x.tenant, "prod", "paystack", "main", "virtual_account.credited",
		map[string]any{"credit_id": "C-1", "reference": ref, "amount_kobo": kobo, "payer_name": strings.ToUpper(name)}); err != nil {
		t.Fatal(err)
	}
	return x.settle(t, w, ref, tick)
}

// unsuggested has money come in that fits no invoice.
func (x *moneyInChat) unsuggested(t *testing.T, w *world, kobo int64, tick func()) uuid.UUID {
	t.Helper()
	x.seq++
	ref := fmt.Sprintf("VA-U%d", x.seq)
	if _, err := x.log.RecordEvent(context.Background(), x.tenant, "prod", "paystack", "main", "virtual_account.credited",
		map[string]any{"credit_id": "C-1", "reference": ref, "amount_kobo": kobo, "payer_name": "SOMEONE ELSE"}); err != nil {
		t.Fatal(err)
	}
	return x.settle(t, w, ref, tick)
}

func (x *moneyInChat) settle(t *testing.T, w *world, ref string, tick func()) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	if err := x.m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	tick()
	var id uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND reference = $2 ORDER BY recorded_at DESC LIMIT 1`, x.tenant, ref).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// reasons are what was said of the money and not undone.
func reasonsOf(t *testing.T, w *world, entry uuid.UUID) []string {
	t.Helper()
	rows, err := w.env.DB.Admin.Query(context.Background(), `SELECT reason || ':' || words || ':' || note FROM money_entry_reasons r
		WHERE entry_id = $1 AND undoes IS NULL AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = r.id) ORDER BY created_at`, entry)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// Not for an invoice on WhatsApp (docs/spec/money-in-not-for-an-invoice.md
// §3.5): the third button under a payment asked about offers the reasons
// as a list; a reason is recorded and said back with the transaction's
// link; Other… asks for the words, which come back as a quick choice; a
// member who may no longer match money is refused; a reply quoting the
// question says what the money was, shown first and recorded on yes.
func TestNotForAnInvoiceOnWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	manager := w.member(t, owner, "op@adafoods.test", "operator")
	const on, mn = "+2348010000071", "+2348010000072"
	w.bind(t, owner, on)
	w.bind(t, manager, mn)
	for _, n := range []string{on, mn} {
		w.say(t, n, "help")
	}
	tick := func() { w.tick(t) }
	x := newMoneyInChat(t, w.world, owner, tick)
	asked := func(n string) []whatsapptest.Sent {
		var out []whatsapptest.Sent
		for _, s := range w.graph.Sent(n) {
			if strings.Contains(s.Text, "came in on") && len(s.Buttons) == 3 {
				out = append(out, s)
			}
		}
		return out
	}
	list := func(from, id string) whatsapptest.Sent {
		t.Helper()
		got := w.send(t, from, whatsapptest.ButtonReply(id, "Not for an invoice"))
		if len(got) != 1 || len(got[0].List) == 0 {
			t.Fatalf("the reasons: %+v", got)
		}
		return got[0]
	}
	choose := func(from string, rows []whatsapptest.Sent, title string) string {
		t.Helper()
		for _, r := range rows[0].List {
			if r.Title == title {
				got := w.send(t, from, whatsapptest.ListReply(r.ID, r.Title))
				if len(got) != 1 {
					t.Fatalf("%s: %+v", title, got)
				}
				return got[0].Text
			}
		}
		t.Fatalf("no row %q in %+v", title, rows[0].List)
		return ""
	}

	// The third button, signed for each member asked.
	e1 := x.paid(t, w.world, 900000, tick)
	q := asked(mn)
	if len(q) != 1 || q[0].Buttons[2].Title != "Not for an invoice" || !strings.HasPrefix(q[0].Buttons[2].ID, "mx1.") || len(q[0].Buttons[2].ID) > 200 {
		t.Fatalf("asked: %+v", q)
	}
	if r := w.send(t, on, whatsapptest.ButtonReply(q[0].Buttons[2].ID, "x")); len(r) != 1 || !strings.Contains(r[0].Text, "sent to someone else") {
		t.Fatalf("someone else's: %+v", r)
	}
	l := list(mn, q[0].Buttons[2].ID)
	var titles []string
	for _, r := range l.List {
		titles = append(titles, r.Title)
		if len(r.ID) > 200 || len([]rune(r.Title)) > 24 {
			t.Errorf("a row past WhatsApp's limits: %+v", r)
		}
	}
	if !strings.Contains(l.Text, "What was the ₦9,000 that came in on ") || strings.Join(titles, "|") != "Owner's money|A loan|Our own account|Sale, no invoice|Not ours: send back|Other…" {
		t.Fatalf("the list: %q %q", l.Text, titles)
	}
	// Without invoice.manage now, refused.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE memberships SET role = 'viewer' WHERE user_id = (SELECT id FROM users WHERE email = 'op@adafoods.test')`); err != nil {
		t.Fatal(err)
	}
	if r := choose(mn, []whatsapptest.Sent{l}, "Owner's money"); !strings.Contains(r, "You cannot match payments in Ada Foods") {
		t.Fatalf("without invoice.manage: %q", r)
	}
	if got := reasonsOf(t, w.world, e1); len(got) != 0 {
		t.Fatalf("recorded without invoice.manage: %v", got)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE memberships SET role = 'operator' WHERE user_id = (SELECT id FROM users WHERE email = 'op@adafoods.test')`); err != nil {
		t.Fatal(err)
	}
	// A reason: recorded, said back with where to undo it.
	r := choose(mn, []whatsapptest.Sent{l}, "Owner's money")
	if r != "[Ada Foods] Marked as the owner's money. Undo on the transaction's page: "+waPublicURL+"/money/transactions/"+e1.String() {
		t.Fatalf("recorded: %q", r)
	}
	if got := reasonsOf(t, w.world, e1); len(got) != 1 || got[0] != "owner_money::" {
		t.Fatalf("explained: %v", got)
	}
	page := owner.must(200, "GET", "/v1/money/entries/"+e1.String(), nil)
	if ex := page["explanations"].([]any); len(ex) != 1 || ex[0].(map[string]any)["by_name"] == "" {
		t.Fatalf("the transaction's page: %v", page)
	}
	var audits int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'money.explain' AND detail->>'channel' = 'whatsapp'`).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audit: %d %v", audits, err)
	}
	// Twice: nothing left.
	if r := choose(mn, []whatsapptest.Sent{l}, "A loan"); !strings.Contains(r, "I could not mark it: nothing is left") {
		t.Fatalf("again: %q", r)
	}
	// Yes, match on it now: the suggestion closed.
	if r := w.send(t, mn, whatsapptest.ButtonReply(q[0].Buttons[0].ID, "Yes")); len(r) != 1 || strings.Contains(r[0].Text, "Matched to") {
		t.Fatalf("yes after it was explained: %+v", r)
	}

	// Other…: the words in the next message.
	e2 := x.paid(t, w.world, 450000, tick)
	q = asked(mn)
	l = list(mn, q[len(q)-1].Buttons[2].ID)
	if r := choose(mn, []whatsapptest.Sent{l}, "Other…"); !strings.Contains(r, "What was it? Say it in a few words") {
		t.Fatalf("other: %q", r)
	}
	if r := w.say(t, mn, strings.Repeat("a long grant ", 6)); !strings.Contains(r, "more than 60 characters") {
		t.Fatalf("too long: %q", r)
	}
	if r := w.say(t, mn, "POS settlement"); !strings.Contains(r, "Marked as other income: POS settlement. Undo on the transaction's page: ") {
		t.Fatalf("other's words: %q", r)
	}
	if got := reasonsOf(t, w.world, e2); len(got) != 1 || got[0] != "other:POS settlement:" {
		t.Fatalf("other: %v", got)
	}
	// The business's words come back as a quick choice.
	e3 := x.paid(t, w.world, 330000, tick)
	q = asked(mn)
	l = list(mn, q[len(q)-1].Buttons[2].ID)
	if r := choose(mn, []whatsapptest.Sent{l}, "POS settlement"); !strings.Contains(r, "Marked as other income: POS settlement.") {
		t.Fatalf("quick words: %q", r)
	}
	var uses int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT uses FROM money_in_words WHERE tenant_id = $1 AND folded = 'pos settlement'`, x.tenant).Scan(&uses); err != nil || uses != 2 {
		t.Fatalf("uses: %d %v", uses, err)
	}
	if got := reasonsOf(t, w.world, e3); len(got) != 1 || got[0] != "other:POS settlement:" {
		t.Fatalf("quick words: %v", got)
	}

	// A reply quoting the question: shown first, recorded on yes.
	quote := func(n string, entry uuid.UUID, text string) []whatsapptest.Sent {
		t.Helper()
		var wamid string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT message_id FROM chat_money_sent WHERE entry_id = $1 AND channel = 'whatsapp'
			AND user_id = (SELECT id FROM users WHERE email = 'op@adafoods.test')`, entry).Scan(&wamid); err != nil {
			t.Fatalf("the question was not kept: %v", err)
		}
		msg := whatsapptest.Text(text)
		msg["context"] = map[string]any{"from": "15550001111", "id": wamid}
		return w.send(t, n, msg)
	}
	e4 := x.paid(t, w.world, 520000, tick)
	got := quote(mn, e4, "that was a loan from Mama Bisi")
	if len(got) != 1 || !strings.Contains(got[0].Text, "Mark the ₦5,200 that came in on ") || !strings.HasSuffix(got[0].Text, " as a loan?") || len(got[0].Buttons) != 2 {
		t.Fatalf("the reply: %+v", got)
	}
	if len(reasonsOf(t, w.world, e4)) != 0 {
		t.Fatal("recorded before yes")
	}
	if r := w.say(t, mn, "yes"); !strings.Contains(r, "Marked as a loan.") {
		t.Fatalf("yes: %q", r)
	}
	if got := reasonsOf(t, w.world, e4); len(got) != 1 || got[0] != "loan::from Mama Bisi" {
		t.Fatalf("the reply's: %v", got)
	}
	// No: nothing recorded.
	e5 := x.paid(t, w.world, 610000, tick)
	if got := quote(mn, e5, "sale"); len(got) != 1 || !strings.HasSuffix(got[0].Text, " as a sale with no invoice?") {
		t.Fatalf("sale: %+v", got)
	}
	if r := w.say(t, mn, "no"); !strings.Contains(r, "Left as it was.") || len(reasonsOf(t, w.world, e5)) != 0 {
		t.Fatalf("no: %q %v", r, reasonsOf(t, w.world, e5))
	}
	// "for POS settlement": Other in those words.
	if got := quote(mn, e5, "for POS settlement"); len(got) != 1 || !strings.HasSuffix(got[0].Text, " as other income: POS settlement?") {
		t.Fatalf("for: %+v", got)
	}
	_ = w.say(t, mn, "yes")
	if got := reasonsOf(t, w.world, e5); len(got) != 1 || got[0] != "other:POS settlement:" {
		t.Fatalf("for: %v", got)
	}
	// "not for an invoice": the reasons.
	e6 := x.paid(t, w.world, 710000, tick)
	if got := quote(mn, e6, "not for an invoice"); len(got) != 1 || len(got[0].List) != 7 || !strings.Contains(got[0].Text, "What was the ₦7,100") {
		t.Fatalf("not for an invoice: %+v", got)
	}
	// Words that say nothing of the money go on as any message.
	if got := quote(mn, e6, "help"); len(got) == 0 || strings.Contains(got[0].Text, "Mark the") {
		t.Fatalf("help quoting it: %+v", got)
	}
}

// Cash in with what it was: a reason when its words name one, Other in
// the words after "for", and as always without; the journal credits the
// reason's account instead of Owner's cash movements. With a question of
// the model's waiting, it stands alone.
func TestCashInWithAReason(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	viewer := w.member(t, owner, "vic@adafoods.test", "viewer")
	const on, vn = "+2348010000081", "+2348010000082"
	w.bind(t, owner, on)
	w.bind(t, viewer, vn)
	w.say(t, vn, "help")
	tick := func() { w.tick(t) }
	newMoneyInChat(t, w.world, owner, tick)
	for _, tc := range []struct {
		text, confirm, done, reason string
	}{
		{"cash in 50,000 loan from Ade", "Record ₦50,000 cash in: loan from Ade, as a loan?", "Recorded. ₦50,000 in, marked as a loan.", "loan::from Ade"},
		{"cash in 200k my money", "Record ₦200,000 cash in: my money, as the owner's money?", "Recorded. ₦200,000 in, marked as the owner's money.", "owner_money::"},
		{"cash in 30k sale", "Record ₦30,000 cash in: sale, as a sale with no invoice?", "Recorded. ₦30,000 in, marked as a sale with no invoice.", "sale::"},
		{"cash in 40k from our account", "as money from our own account?", "marked as money from our own account.", "own_transfer::"},
		{"cash in 5k sent by mistake", "as not ours, to send back?", "marked as not ours, to send back.", "not_ours::"},
		{"cash in 50k for POS settlement", "Record ₦50,000 cash in: POS settlement, as other income: POS settlement?", "marked as other income: POS settlement.", "other:POS settlement:"},
		{"cash in 20,000 till", "Record ₦20,000 cash in: till?", "Recorded. ₦20,000 in, cash.", ""},
	} {
		if r := w.say(t, on, tc.text); !strings.Contains(r, tc.confirm) {
			t.Errorf("%q: %q", tc.text, r)
			continue
		}
		if r := w.say(t, on, "yes"); !strings.Contains(r, tc.done) {
			t.Errorf("%q yes: %q", tc.text, r)
		}
		var entry uuid.UUID
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id FROM money_entries WHERE kind = 'cash' ORDER BY recorded_at DESC LIMIT 1`).Scan(&entry); err != nil {
			t.Fatal(err)
		}
		got := reasonsOf(t, w.world, entry)
		if tc.reason == "" && len(got) != 0 || tc.reason != "" && (len(got) != 1 || got[0] != tc.reason) {
			t.Errorf("%q: %v", tc.text, got)
		}
	}
	// The journal: each reason's account, cash with none as before.
	_, _, journal := owner.rawGet(t, "/v1/money/exports/journal")
	for _, account := range []string{"Loans received", "Owner's money put in", "Sales", "Transfers between own accounts", "Money to send back", "Other income"} {
		if !strings.Contains(journal, ","+account+",") {
			t.Errorf("no %s in the journal: %s", account, journal)
		}
	}
	if n := strings.Count(journal, "Owner's cash movements"); n != 1 {
		t.Errorf("owner's cash movements %d times: %s", n, journal)
	}
	// Without invoice.manage, nothing is recorded.
	if r := w.say(t, vn, "cash in 50,000 loan"); !strings.Contains(r, "You cannot record money in Ada Foods") {
		t.Errorf("viewer: %q", r)
	}
	// In Pidgin, the person's own words.
	w.say(t, on, "language pidgin")
	if r := w.say(t, on, "cash in 15k na loan"); !strings.Contains(r, "15,000") || !strings.Contains(r, "loan?") {
		t.Errorf("pidgin: %q", r)
	}
	_ = w.say(t, on, "no")
	w.say(t, on, "language english")

	// With a terminal's sales in the log, "POS settlement" is a payout of
	// them, not other income (docs/spec/reconciliation-plan.md, R0).
	kobo, at := int64(6000000), time.Now()
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	if _, _, err := log.Record(context.Background(), tenantIDNamed(t, w.world, "Ada Foods"), moneylog.Entry{Direction: "in", Kind: "pos_sale", Status: "settled",
		Channel: "moniepoint_pos/shop", Reference: "POS-1", AmountKobo: &kobo, OccurredAt: &at, Terminal: "P1", Source: "event"}); err != nil {
		t.Fatal(err)
	}
	if r := w.say(t, on, "cash in 50k for POS settlement"); strings.Contains(r, "other income") || !strings.Contains(r, "payout") {
		t.Errorf("with sales: %q", r)
	}
	if r := w.say(t, on, "yes"); !strings.Contains(r, "payout") {
		t.Errorf("with sales, yes: %q", r)
	}
	var entry uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT id FROM money_entries WHERE kind = 'cash' ORDER BY recorded_at DESC LIMIT 1`).Scan(&entry); err != nil {
		t.Fatal(err)
	}
	if got := reasonsOf(t, w.world, entry); len(got) != 1 || got[0] != "settlement::POS settlement" {
		t.Errorf("with sales: %v", got)
	}
}

// The Taskiem chat in the app and on the web: a payment not matched
// carries Not for an invoice as a reply to send; the reasons come back as
// buttons, a reason is recorded; a viewer gets none; Other… asks for the
// words.
func TestNotForAnInvoiceInTheTaskiemChat(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	viewer := w.member(t, owner, "vic@adafoods.test", "viewer")
	tick := func() { w.tick(t) }
	x := newMoneyInChat(t, w.world, owner, tick)
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	e := x.unsuggested(t, w.world, 1250000, tick)
	alert := func(c *client) map[string]any {
		t.Helper()
		for _, a := range c.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
			if m := a.(map[string]any); m["kind"] == "unmatched" && m["id"] == e.String() {
				return m
			}
		}
		return nil
	}
	a := alert(owner)
	if a == nil || !strings.HasPrefix(fmt.Sprint(a["not_for_invoice"]), "mx1.") {
		t.Fatalf("the card: %v", a)
	}
	if v := alert(viewer); v == nil || v["not_for_invoice"] != nil {
		t.Fatalf("the viewer's card: %v", v)
	}
	say := func(c *client, body map[string]any) []any {
		t.Helper()
		return c.must(200, "POST", "/v1/taskiem-chat", body)["messages"].([]any)
	}
	out := say(owner, map[string]any{"reply": a["not_for_invoice"], "text": "Not for an invoice"})
	ask := out[len(out)-1].(map[string]any)
	bs := ask["buttons"].([]any)
	if !strings.Contains(ask["text"].(string), "What was the ₦12,500") || len(bs) != 6 {
		t.Fatalf("the reasons: %v", ask)
	}
	// The viewer cannot use the owner's.
	if v := say(viewer, map[string]any{"reply": a["not_for_invoice"], "text": "Not for an invoice"}); !strings.Contains(fmt.Sprint(v), "sent to someone else") {
		t.Fatalf("the viewer pressing the owner's: %v", v)
	}
	loan := bs[1].(map[string]any)
	if loan["title"] != "A loan" {
		t.Fatalf("buttons: %v", bs)
	}
	done := say(owner, map[string]any{"reply": loan["id"], "text": loan["title"]})
	if !strings.Contains(fmt.Sprint(done), "Marked as a loan. Undo on the transaction's page: "+waPublicURL+"/money/transactions/"+e.String()) {
		t.Fatalf("recorded: %v", done)
	}
	if got := reasonsOf(t, w.world, e); len(got) != 1 || got[0] != "loan::" {
		t.Fatalf("explained: %v", got)
	}
	if alert(owner) != nil {
		t.Fatal("still a card")
	}
	// Other…, and the words.
	e2 := x.unsuggested(t, w.world, 70000, tick)
	a = nil
	for _, c := range owner.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
		if m := c.(map[string]any); m["id"] == e2.String() {
			a = m
		}
	}
	out = say(owner, map[string]any{"reply": a["not_for_invoice"], "text": "Not for an invoice"})
	bs, _ = out[len(out)-1].(map[string]any)["buttons"].([]any)
	if len(bs) == 0 {
		t.Fatalf("the reasons again: %v", out)
	}
	other := bs[len(bs)-1].(map[string]any)
	if other["title"] != "Other…" {
		t.Fatalf("buttons: %v", bs)
	}
	if r := say(owner, map[string]any{"reply": other["id"], "text": other["title"]}); !strings.Contains(fmt.Sprint(r), "What was it?") {
		t.Fatalf("other: %v", r)
	}
	if r := say(owner, map[string]any{"text": "Grant from LSETF"}); !strings.Contains(fmt.Sprint(r), "Marked as other income: Grant from LSETF.") {
		t.Fatalf("words: %v", r)
	}
	// Cash in with a reason, typed in the Taskiem chat.
	if r := say(owner, map[string]any{"text": "cash in 200k my money"}); !strings.Contains(fmt.Sprint(r), "as the owner's money?") {
		t.Fatalf("cash in: %v", r)
	}
	if r := say(owner, map[string]any{"text": "yes"}); !strings.Contains(fmt.Sprint(r), "marked as the owner's money") {
		t.Fatalf("cash in yes: %v", r)
	}
}

// On Telegram: the third button, the reasons as buttons, a reason
// recorded; a reply to the question with yes.
func TestNotForAnInvoiceOnTelegram(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	const ada = int64(7100001)
	w.link(t, owner, ada, "ada")
	tick := func() { w.tick(t) }
	x := newMoneyInChat(t, w.world, owner, tick)
	press := func(call telegramtest.Call, title string) []telegramtest.Call {
		t.Helper()
		for _, row := range call.Keyboard {
			for _, b := range row {
				if b.Text == title {
					return w.update(t, ada, func(id int64) []byte { return telegramtest.Callback(id, ada, call.MessageID, "q", b.Data) })
				}
			}
		}
		t.Fatalf("no %q in %+v", title, call.Keyboard)
		return nil
	}
	question := func() telegramtest.Call {
		t.Helper()
		for _, c := range slicesBackward(w.bot.Sent(ada)) {
			if strings.Contains(c.Text, "came in on") {
				return c
			}
		}
		t.Fatal("not asked")
		return telegramtest.Call{}
	}
	e := x.paid(t, w.world, 880000, tick)
	q := question()
	if len(q.Keyboard) != 3 || q.Keyboard[2][0].Text != "Not for an invoice" {
		t.Fatalf("the question: %+v", q)
	}
	got := press(q, "Not for an invoice")
	var reasons telegramtest.Call
	for _, c := range got {
		if strings.Contains(c.Text, "What was the ₦8,800") {
			reasons = c
		}
	}
	if len(reasons.Keyboard) != 6 {
		t.Fatalf("the reasons: %+v", got)
	}
	got = press(reasons, "Our own account")
	if !strings.Contains(fmt.Sprint(got), "Marked as money from our own account.") {
		t.Fatalf("recorded: %+v", got)
	}
	if r := reasonsOf(t, w.world, e); len(r) != 1 || r[0] != "own_transfer::" {
		t.Fatalf("explained: %v", r)
	}
	// A reply to the question.
	e2 := x.paid(t, w.world, 990000, tick)
	q = question()
	var kept string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT message_id FROM chat_money_sent WHERE entry_id = $1 AND channel = 'telegram'`, e2).Scan(&kept); err != nil || kept != fmt.Sprint(q.MessageID) {
		t.Fatalf("kept %q for message %d: %v", kept, q.MessageID, err)
	}
	reply := w.update(t, ada, func(id int64) []byte {
		return []byte(fmt.Sprintf(`{"update_id":%d,"message":{"message_id":%d,"from":{"id":%d,"first_name":"Ada"},"chat":{"id":%d,"type":"private"},
			"text":"that was my money","reply_to_message":{"message_id":%d,"chat":{"id":%d,"type":"private"},"text":"₦9,900 came in"}}}`, id, id, ada, ada, q.MessageID, ada))
	})
	if len(reply) != 1 || !strings.Contains(reply[0].Text, "as the owner's money?") {
		t.Fatalf("the reply: %+v", reply)
	}
	if r := w.say(t, ada, "yes"); !strings.Contains(r.Text, "Marked as the owner's money.") {
		t.Fatalf("yes: %+v", r)
	}
	if r := reasonsOf(t, w.world, e2); len(r) != 1 || r[0] != "owner_money::" {
		t.Fatalf("the reply's: %v", r)
	}
}

func slicesBackward[T any](s []T) []T {
	out := make([]T, len(s))
	for i, v := range s {
		out[len(s)-1-i] = v
	}
	return out
}

// The morning summary: how much came in that is not explained yet, with
// To match's link, to whoever gets it; and to owners only, what a member
// who is not an owner said money was since the last summary, once.
func TestMoneyDailyNotForAnInvoice(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	bisi := w.member(t, owner, "bisi@adafoods.test", "operator")
	const on, bn = "+2348010000091", "+2348010000092"
	w.bind(t, owner, on)
	w.bind(t, bisi, bn)
	for _, n := range []string{on, bn} {
		w.say(t, n, "help")
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET name = 'Bisi' WHERE email = 'bisi@adafoods.test'`); err != nil {
		t.Fatal(err)
	}
	// Bisi gets the summary too.
	bisi.must(200, "PUT", "/v1/me/notification-settings", map[string]any{"settings": []map[string]any{{"group": "money", "chat": true, "email": false}}})
	tick := func() { w.tick(t) }
	x := newMoneyInChat(t, w.world, owner, tick)
	a := x.unsuggested(t, w.world, 5000000, tick)
	x.unsuggested(t, w.world, 3500000, tick)
	explained := x.unsuggested(t, w.world, 4000000, tick)
	bisi.must(200, "POST", "/v1/money/entries/"+explained.String()+"/explain", map[string]any{"reason": "other", "words": "POS settlement"})
	// The owner's own word is not listed to them.
	mine := x.unsuggested(t, w.world, 100000, tick)
	owner.must(200, "POST", "/v1/money/entries/"+mine.String()+"/explain", map[string]any{"reason": "loan"})
	_ = a

	today, _ := moneyreport.Day(time.Now())
	tomorrow := today.AddDate(0, 0, 1)
	d := &moneydigest.Digester{Pool: w.env.DB.App, Channels: []string{"whatsapp"}, PublicURL: "https://taskiem.test",
		Now: func() time.Time {
			return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 8, 5, 0, 0, moneyreport.Lagos)
		}}
	summaries := func(n string) []string {
		var out []string
		for _, s := range w.graph.Sent(n) {
			if strings.Contains(s.Text, "Yesterday: ") {
				out = append(out, s.Text)
			}
		}
		return out
	}
	if _, err := d.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	o, b := summaries(on), summaries(bn)
	if len(o) != 1 || len(b) != 1 {
		t.Fatalf("summaries: %q %q", o, b)
	}
	notExplained := "2 payments, ₦85,000, not explained yet.\nSay what it was in To match: " + waPublicURL + "/invoices/match"
	if !strings.Contains(o[0], notExplained) || !strings.Contains(b[0], notExplained) {
		t.Errorf("not explained: %q / %q", o[0], b[0])
	}
	said := "Said by your team since the last summary:\nBisi said ₦40,000 was other income: POS settlement."
	if !strings.Contains(o[0], said) || strings.Count(o[0], " said ") != 1 {
		t.Errorf("the owner's: %q", o[0])
	}
	if strings.Contains(b[0], "Said by your team") {
		t.Errorf("listed to Bisi: %q", b[0])
	}
	// The next morning's does not list it again.
	amount, when := int64(100000), tomorrow.Add(10*time.Hour)
	if _, _, err := x.log.Record(ctx, x.tenant, moneylog.Entry{Direction: "out", Kind: "payout", Status: "settled", Channel: "paystack/main", Reference: "OUT-1",
		Event: "transfer.success", AmountKobo: &amount, OccurredAt: &when, Source: "event"}); err != nil {
		t.Fatal(err)
	}
	d.Now = func() time.Time { return tomorrow.AddDate(0, 0, 1).Add(8*time.Hour + 5*time.Minute) }
	if _, err := d.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	w.tick(t)
	if o = summaries(on); len(o) != 2 || strings.Contains(o[1], "Said by your team") || !strings.Contains(o[1], "not explained yet") {
		t.Errorf("the next morning: %q", o)
	}
}
