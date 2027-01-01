package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	schoolsconn "github.com/israel-duff/taskiem/connectors/schools"
	"github.com/israel-duff/taskiem/engine/schools"
)

// schoolWordsRig is a school (Schools on, no shop) with two arms of JSS 2
// and a JSS 1: two students called Ada Obi in different families, and
// the Okafors' two children; the term invoiced, sent and overdue. Cash at
// or over ₦20,000 waits for a second person.
type schoolWordsRig struct {
	g       *voiceRig
	owner   *client
	classes map[string]string
	ids     map[string]string
}

func newSchoolWordsRig(t *testing.T, email string) *schoolWordsRig {
	t.Helper()
	g := newVoiceRig(t, "Greenfield", email)
	w, owner := g.w, g.owner
	w.srv.Messages = w.srv.Invoices.Messages
	schools.WireReceipts(w.srv.Invoices, &schools.Schools{Pool: w.env.DB.App, Vault: w.env.Vault, Invoices: w.srv.Invoices})
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true, "cash_threshold_naira": 20000})
	owner.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false, "storefront": false}})
	r := &schoolWordsRig{g: g, owner: owner, classes: map[string]string{}, ids: map[string]string{}}
	for i, c := range [][2]string{{"JSS 1", "A"}, {"JSS 2", "A"}, {"JSS 2", "B"}} {
		r.classes[c[0]+" "+c[1]] = owner.must(201, "POST", "/v1/schools/classes", map[string]any{"name": c[0], "arm": c[1], "order": 7 + i})["id"].(string)
	}
	sess := owner.must(201, "POST", "/v1/schools/sessions", map[string]any{"label": "2026/2027"})
	tid := owner.must(201, "POST", "/v1/schools/sessions/"+sess["id"].(string)+"/terms",
		map[string]any{"name": "First term", "starts_on": "2026-09-01", "ends_on": "2099-12-11", "fees_due_on": "2026-09-07"})["id"].(string)
	csv := "Name,Admission number,Class,Guardian name,Phone\n" +
		"Ada Obi,GCA/001,JSS 2 A,Ngozi Obi,08031234567\n" +
		"Ada Obi,GCA/002,JSS 1 A,Emeka Obi,08035550000\n" +
		"Tolu Okafor,GCA/003,JSS 2 B,Chika Okafor,08039876543\n" +
		"Ike Okafor,GCA/004,JSS 2 A,Chika Okafor,08039876543\n"
	plan := owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv})
	owner.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv, "confirm": plan["hash"]})
	owner.must(200, "POST", "/v1/schools/terms/"+tid+"/start", nil)
	for _, id := range r.classes {
		owner.must(200, "PUT", "/v1/schools/terms/"+tid+"/fees/"+id, map[string]any{"items": []any{
			map[string]any{"name": "Tuition", "amount_kobo": 15_000_000, "kind": "required"}}})
	}
	p := owner.must(200, "POST", "/v1/schools/terms/"+tid+"/invoice", map[string]any{})["plan"].(map[string]any)
	owner.must(200, "POST", "/v1/schools/terms/"+tid+"/invoice", map[string]any{"confirm": p["hash"], "send": true})
	for _, n := range []string{"GCA/001", "GCA/002", "GCA/003", "GCA/004"} {
		r.ids[n] = owner.must(200, "GET", "/v1/schools/students/"+strings.ReplaceAll(n, "/", "%2F"), nil)["student"].(map[string]any)["id"].(string)
	}
	return r
}

// say types text in the Taskiem chat as c, and answers Taskiem's last
// message.
func schoolSays(t *testing.T, c *client, text string) string {
	t.Helper()
	out := c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
	got, _ := out[len(out)-1].(map[string]any)["text"].(string)
	return got
}

func wantSaid(t *testing.T, c *client, text string, want ...string) string {
	t.Helper()
	got := schoolSays(t, c, text)
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Fatalf("%q: %q, want %q", text, got, w)
		}
	}
	return got
}

// The school's words typed in the Taskiem chat (voice.md §29): who owes
// in a class or a level, a student's balance (two of one name picked by
// number), cash read back and posted (waiting for a second person over
// the school's limit), today's collections, a family reminded once, the
// head's results words that never approve or publish; and those without
// the right told so.
func TestSchoolWordsTyped(t *testing.T) {
	r := newSchoolWordsRig(t, "proprietor@swtyped.test")
	owner, g := r.owner, r.g

	wantSaid(t, owner, "who owes in JSS2A?", "JSS 2 A owes ₦300,000: 2 students, 2 overdue.", "Ada Obi, JSS 2 A: ₦150,000", "days late", "All 2 are on Debtors.")
	wantSaid(t, owner, "who still owes in JSS 2", "JSS 2 owes ₦450,000: 3 students")
	// The school's pages, with the chat's tools panel off.
	wantSaid(t, owner, "tools", "Your tools, on the web:", "• Students: ", "/schools/debtors", "• Receipts: ")
	wantSaid(t, owner, "who owes", "The whole school owes ₦600,000: 4 students")
	wantSaid(t, owner, "who owes in SS 3", "no class called SS 3")

	// Two of one name: picked by number.
	wantSaid(t, owner, "Ada Obi's balance", "Which Ada Obi?", "1. Ada Obi, JSS 2 A (GCA/001)", "2. Ada Obi, JSS 1 A (GCA/002)")
	wantSaid(t, owner, "2", "Ada Obi, JSS 1 A (GCA/002), owes ₦150,000.", "No payment yet.", "Family: Emeka Obi.")
	wantSaid(t, owner, "balance GCA/004", "Ike Okafor, JSS 2 A (GCA/004), owes ₦150,000.", "Family: Chika Okafor. With Tolu Okafor.")
	wantSaid(t, owner, "how much does Nobody Here owe", "can't find a student called Nobody Here")

	// Cash under the limit: read back, then posted with a receipt.
	wantSaid(t, owner, "Tolu Okafor paid 10k cash for school fees", "Record ₦10,000 cash from Tolu Okafor (JSS 2 B) for school fees? They owe ₦150,000 now.", "Reply yes or cancel.")
	wantSaid(t, owner, "yes", "Cash ₦10,000 from Tolu Okafor (JSS 2 B) recorded. They owe ₦140,000 now.", "Receipt RCT-")
	// Over it: how asked, then it waits for a second person.
	wantSaid(t, owner, "Mrs Okafor paid 50,000 for Ike", "How did Ike pay ₦50,000?")
	wantSaid(t, owner, "transfer", "Record ₦50,000 by transfer from Mrs Okafor for Ike Okafor (JSS 2 A) school fees?", "It waits for a second person to approve")
	wantSaid(t, owner, "yes", "Transfer ₦50,000 from Ike Okafor: waits for a second person to approve.")
	if n := g.count(t, `SELECT count(*) FROM school_pending_postings WHERE student_id = $1 AND status = 'pending' AND kind = 'cash_posting'`, uuid.MustParse(r.ids["GCA/004"])); n != 1 {
		t.Fatalf("%d waiting", n)
	}
	// No, and nothing is posted.
	wantSaid(t, owner, "Ada Obi paid 5k cash for GCA/001", "Record ₦5,000 cash from Ada Obi for Ada Obi (JSS 2 A)")
	wantSaid(t, owner, "no", "nothing was recorded")

	// The chat lets each person 20 messages at a go: the bursar carries on.
	bursar := addMember(t, g.w.world, owner, "swbursar", "admin")
	// Under the limit alone, over it with the ₦10,000 entered for Tolu
	// without a second person: read back as waiting, as posting weighs it.
	clerk := addMember(t, g.w.world, owner, "swclerk", "admin")
	wantSaid(t, clerk, "Tolu Okafor paid 15k cash for school fees", "Record ₦15,000 cash from Tolu Okafor (JSS 2 B)", "It waits for Owner to approve")
	wantSaid(t, clerk, "no", "nothing was recorded")
	wantSaid(t, bursar, "today's collections", "School fees today: ₦10,000 (1 paid).", "Cash: ₦10,000 (1)", "₦50,000 more waits")
	// Not a shop: "how much came in today" is the school's.
	wantSaid(t, bursar, "how much came in today?", "School fees today: ₦10,000")

	// A family reminded: read back with the message, sent once.
	wantSaid(t, bursar, "remind the Okafors", "Send reminder 1 to Chika Okafor, about Ike Okafor (JSS 2 A, ₦150,000); Tolu Okafor (JSS 2 B, ₦140,000)?", "The message:", "Reply yes or cancel.")
	wantSaid(t, bursar, "yes", "Reminders sent. Families: 1. Students: 2.")
	tenant := tenantID(t, owner)
	if n := g.count(t, `SELECT count(*) FROM school_reminders WHERE tenant_id = $1`, tenant); n != 2 {
		t.Fatalf("%d reminders", n)
	}
	// Again: the next rung, read back; cancelled, nothing goes.
	wantSaid(t, bursar, "remind the Okafors", "Send reminder 2 to Chika Okafor")
	wantSaid(t, bursar, "cancel", "")
	if n := g.count(t, `SELECT count(*) FROM school_reminders WHERE tenant_id = $1`, tenant); n != 2 {
		t.Fatalf("%d reminders after again", n)
	}

	// The head's words: approve never approves, publish is its button.
	wantSaid(t, owner, "approve JSS 2A results", "JSS 2 A")
	wantSaid(t, owner, "approve results", "results")
	wantSaid(t, owner, "publish results", "Publishing is done with its button on Results, naming the classes.")
	wantSaid(t, owner, "how did JSS 2 do?", "No results for JSS 2 yet.")
	if n := g.count(t, `SELECT count(*) FROM audit_log WHERE action LIKE 'school.results.%' AND tenant_id = $1`, tenant); n != 0 {
		t.Fatalf("results changed from the chat: %d", n)
	}

	// Without the right: told so.
	cashier := addMember(t, g.w.world, owner, "swcash", "cashier")
	wantSaid(t, cashier, "who owes in JSS 2A", "can't see the school's fees in Greenfield")
	wantSaid(t, cashier, "Ada Obi paid 5k cash for school fees", "can't record school fees")
	viewer := addMember(t, g.w.world, owner, "swview", "viewer")
	wantSaid(t, viewer, "who owes in JSS 2A", "JSS 2 A owes ₦300,000")
	// However it is typed, from the debtors, not the invoice book.
	wantSaid(t, viewer, "who hasnt paid", "The whole school owes ₦590,000: 4 students")
	wantSaid(t, viewer, "who hasn’t paid yet in JSS 2", "JSS 2 owes ₦440,000: 3 students")
	wantSaid(t, viewer, "remind the Okafors", "can't record school fees or send reminders")
	wantSaid(t, viewer, "approve JSS 2A results", "don't approve results")
}

// The school's words by voice: who owes with a class opens Debtors on
// it; a balance of two of one name asks which, with taps; cash is posted
// at once and waits for its second person, who is named, and is undone
// while it waits; a reminder is held for Send and sent once; a cashier
// told they may not; the names sent with a recording never a student's.
func TestSchoolWordsByVoice(t *testing.T) {
	r := newSchoolWordsRig(t, "proprietor@swvoice.test")
	owner, g := r.owner, r.g

	v := g.say(t, owner, "who owes in JSS 2A")
	a, _ := v["answer"].(map[string]any)
	if v["state"] != "answered" || a == nil || a["see"] != "school_debtors" || a["see_query"] != "class="+r.classes["JSS 2 A"] || a["figure"] != "₦300,000" {
		t.Fatalf("who owes by voice: %v", v)
	}

	v = g.say(t, owner, "Ada Obi's balance")
	choices, _ := v["choices"].([]any)
	if v["state"] != "unsorted" || v["ask"] != "customer" || v["question"] != "Which Ada Obi?" || len(choices) != 3 || choices[2].(map[string]any)["value"] != "continue" { // the two, and Continue in chat
		t.Fatalf("two of one name: %v", v)
	}
	c := choices[0].(map[string]any)
	if c["label"] != "Ada Obi, JSS 2 A" || c["value"] != "GCA/001" {
		t.Fatalf("choice %v", c)
	}
	v = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "GCA/001"})
	a, _ = v["answer"].(map[string]any)
	if v["state"] != "answered" || a == nil || a["see"] != "school_student" || a["see_query"] != "id="+r.ids["GCA/001"] {
		t.Fatalf("answered: %v", v)
	}

	// Cash over the school's limit, under the big figure: at once, waiting
	// for the one other who may approve, by name.
	second := addMember(t, g.w.world, owner, "swbola", "owner")
	if _, err := g.w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = 'Bola Ade' WHERE id = $1`, userID(t, second)); err != nil {
		t.Fatal(err)
	}
	v = g.say(t, owner, "Ike Okafor paid 50,000 cash for school fees")
	if v["state"] != "recorded" || v["made_kind"] != "school_payment" || v["can_undo"] != true || !strings.Contains(v["line"].(string), "Cash ₦50,000 from Ike Okafor: waits for Bola Ade to approve.") {
		t.Fatalf("cash by voice: %v", v)
	}
	posting := uuid.MustParse(v["made_id"].(string))
	if n := g.count(t, `SELECT count(*) FROM school_pending_postings WHERE id = $1 AND status = 'pending'`, posting); n != 1 {
		t.Fatalf("not waiting")
	}
	// On the approvals inbox: who will decide it, and whose it is.
	for _, x := range []struct {
		who  *client
		mine bool
	}{{owner, true}, {second, false}} {
		reqs := x.who.must(200, "GET", "/v1/schools/approvals", nil)["requests"].([]any)
		q := reqs[0].(map[string]any)
		if len(reqs) != 1 || q["id"] != posting.String() || q["approver"] != "Bola Ade" || (q["yours"] == true) != x.mine {
			t.Fatalf("approvals: %v", reqs)
		}
	}
	// The payments list the phone and web read says the same.
	ps := owner.must(200, "GET", "/v1/schools/payments?status=pending", nil)["postings"].([]any)
	if len(ps) != 1 || ps[0].(map[string]any)["approver"] != "Bola Ade" || ps[0].(map[string]any)["yours"] != true {
		t.Fatalf("payments: %v", ps)
	}
	owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/undo", nil)
	if n := g.count(t, `SELECT count(*) FROM school_pending_postings WHERE id = $1 AND status = 'declined'`, posting); n != 1 {
		t.Fatalf("not withdrawn")
	}
	// Under the limit: posted, no undo.
	v = g.say(t, owner, "Tolu Okafor paid 5,000 cash for school fees")
	if v["state"] != "recorded" || v["made_kind"] != "school_payment" || v["can_undo"] != false || !strings.Contains(v["line"].(string), "recorded. They owe ₦145,000 now.") {
		t.Fatalf("posted by voice: %v", v)
	}
	// How not said: asked, with taps.
	v = g.say(t, owner, "Tolu Okafor paid 5,000 for school fees")
	if v["state"] != "unsorted" || len(v["choices"].([]any)) != 4 { // cash, transfer, POS, and Continue in chat
		t.Fatalf("how asked: %v", v)
	}
	v = owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "transfer"})
	if v["state"] != "recorded" || v["made_kind"] != "school_payment" {
		t.Fatalf("how answered: %v", v)
	}

	// A reminder: held for Send; sent once, however often Send is tapped.
	tenant := tenantID(t, owner)
	v = g.say(t, owner, "remind the Obis")
	if v["state"] != "held" || !strings.Contains(v["line"].(string), "Send reminders to 2 families") {
		t.Fatalf("held: %v", v)
	}
	rem, _ := v["reminder"].(map[string]any)
	if rem == nil || rem["to"] != "the Obis" || rem["owed_kobo"] != float64(30_000_000) || rem["families"] != float64(2) || len(rem["students"].([]any)) != 2 ||
		!strings.Contains(rem["message"].(string), "school fees") {
		t.Fatalf("reminder: %v", rem)
	}
	if gd, _ := rem["guardian"].(map[string]any); gd == nil || !strings.HasSuffix(gd["name"].(string), "Obi") || gd["via"] != "SMS" {
		t.Fatalf("guardian: %v", rem)
	}
	if st := rem["students"].([]any)[0].(map[string]any); st["name"] != "Ada Obi" || !strings.HasPrefix(st["class"].(string), "JSS ") {
		t.Fatalf("student: %v", st)
	}
	if n := g.count(t, `SELECT count(*) FROM school_reminders WHERE tenant_id = $1`, tenant); n != 0 {
		t.Fatalf("sent before Send")
	}
	sent := owner.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	if sent["state"] != "sent" || !strings.Contains(sent["line"].(string), "Reminders sent. Families: 2.") {
		t.Fatalf("sent: %v", sent)
	}
	owner.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
	if n := g.count(t, `SELECT count(*) FROM school_reminders WHERE tenant_id = $1`, tenant); n != 2 {
		t.Fatalf("%d reminders", n)
	}

	// Approve by voice never approves.
	v = g.say(t, owner, "approve JSS 2A results")
	if v["state"] != "answered" {
		t.Fatalf("approve by voice: %v", v)
	}

	// A cashier: told, nothing posted.
	cashier := addMember(t, g.w.world, owner, "swvcash", "cashier")
	v = g.say(t, cashier, "Ada Obi paid 5,000 cash for GCA/002")
	if v["made_id"] != nil || !strings.Contains(v["line"].(string)+v["reason"].(string), "can't record school fees") {
		t.Fatalf("cashier: %v", v)
	}
	v = g.say(t, cashier, "who owes in JSS 2A")
	if a, _ := v["answer"].(map[string]any); v["state"] != "answered" || !strings.Contains(v["line"].(string), "can't see") || a != nil && a["see"] != nil {
		t.Fatalf("cashier who owes: %v", v)
	}

	// The names sent: the school's words, never a student's.
	names := owner.must(200, "GET", "/v1/voice/names", nil)
	words, _ := names["school_words"].([]any)
	if names["students_never_sent"] != true || len(words) == 0 {
		t.Fatalf("names: %v", names)
	}
	for _, w := range words {
		if s := w.(string); strings.Contains(s, "Obi") || strings.Contains(s, "Okafor") {
			t.Fatalf("a name sent: %v", words)
		}
	}
}

// Words that were not understood, or answered wrongly, in a school.
func TestSchoolWordsPutRight(t *testing.T) {
	r := newSchoolWordsRig(t, "putright@school.test")
	g, owner := r.g, r.owner
	if err := g.w.env.Registry.Register(schoolsconn.New(nil)); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"who is not cleared", "who is not cleared?", "who isn't cleared"} {
		wantSaid(t, owner, q, "0 of 4 students cleared", "Not cleared:")
	}
	// One sum for two children: nobody is taken.
	for _, q := range []string{"Tolu and Ike paid 5000 cash for school fees", "Tolu & Ike Okafor paid 5k cash"} {
		wantSaid(t, owner, q, "That payment names more than one child, so nothing was recorded.", "“Tolu paid 5,000 cash”")
	}
	// No: what to do next.
	wantSaid(t, owner, "Tolu Okafor paid 10k by POS for school fees", "Record ₦10,000 by POS from Tolu Okafor")
	wantSaid(t, owner, "no", "OK, nothing was recorded.", "say it again as it was, like “Tolu Okafor paid 5,000 cash”")
	wantSaid(t, owner, "Tolu Okafor paid 10k by POS for school fees", "Record ₦10,000 by POS from Tolu Okafor")
	wantSaid(t, owner, "yes", "POS ₦10,000 from Tolu Okafor (JSS 2 B) recorded.")
	wantSaid(t, owner, "today's collections", "• POS: ₦10,000 (1)")
	wantSaid(t, owner, "is Tolu Okafor cleared", "partly paid, ₦140,000 left")
	// Undone where it is kept: on its invoice.
	wantSaid(t, owner, "undo that", "undone on its invoice: open the invoice and press Undo")
	second := addMember(t, g.w.world, owner, "prsecond", "owner")
	// An automation stopped with yes, kept with no; anything else is a new
	// message.
	wf := owner.must(201, "POST", "/v1/templates/school-receipt/instantiate", map[string]any{"params": map[string]any{}, "name": "Fees receipt"})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	on := func() int {
		return g.count(t, `SELECT count(*) FROM triggers WHERE workflow_id = $1 AND environment = 'prod'`, uuid.MustParse(wf))
	}
	wantSaid(t, second, "stop Fees receipt", "Stop Fees receipt?")
	wantSaid(t, second, "no", "OK, Fees receipt is still on.")
	wantSaid(t, second, "stop Fees receipt", "Stop Fees receipt?")
	wantSaid(t, second, "who owes in JSS 2A", "JSS 2 A owes")
	wantSaid(t, second, "yes", "")
	if on() != 1 {
		t.Fatal("stopped with no Yes to the question")
	}
	wantSaid(t, second, "stop Fees receipt", "Stop Fees receipt?")
	wantSaid(t, second, "yes", "Fees receipt")
	if on() != 0 {
		t.Fatal("yes did not stop it")
	}
}
