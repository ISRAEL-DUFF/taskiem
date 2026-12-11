package api_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/sender"
)

// nextMonday is 09:00 Lagos on the Monday after the week now is in.
func nextMonday(now time.Time) time.Time {
	today, _ := moneyreport.Day(now)
	back := (int(today.Weekday()) + 6) % 7
	m := today.AddDate(0, 0, 7-back)
	return time.Date(m.Year(), m.Month(), m.Day(), 9, 0, 0, 0, moneyreport.Lagos)
}

// weekCards are the person's money_week cards in their Taskiem chat.
func weekCards(t *testing.T, c *client) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, m := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		msg := m.(map[string]any)
		if msg["kind"] != "money_week" {
			continue
		}
		var card map[string]any
		if err := json.Unmarshal([]byte(msg["text"].(string)), &card); err != nil {
			t.Fatalf("card %q: %v", msg["text"], err)
		}
		out = append(out, card)
	}
	return out
}

// The weekly card: on Monday morning, last week's money in the Taskiem
// chat of those who get the money summary (owners by default, not a
// viewer who did not turn it on), once however often the job runs; a
// week with no money at all sends nothing.
func TestMoneyWeekCard(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	viewer := addMember(t, w, owner, "vic", "viewer")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	quiet := w.tenant(t, "Quiet Shop", "q@quiet.test")
	if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "payment.received", map[string]any{"payment_id": "p1", "amount_kobo": int64(2486000)}); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	// Not before Monday 08:00.
	if n, err := w.srv.MoneyWeekTick(ctx, now); err != nil || (n != 0 && time.Now().In(moneyreport.Lagos).Weekday() > time.Tuesday) {
		t.Fatalf("mid-week: %d %v", n, err)
	}
	monday := nextMonday(now)
	if n, err := w.srv.MoneyWeekTick(ctx, monday.Add(-2*time.Hour)); err != nil || n != 0 {
		t.Fatalf("07:00: %d %v", n, err)
	}
	n, err := w.srv.MoneyWeekTick(ctx, monday)
	if err != nil || n != 1 {
		t.Fatalf("Monday: %d businesses, %v", n, err)
	}
	// Again (a second run, another replica): nothing more.
	if n, err := w.srv.MoneyWeekTick(ctx, monday.Add(time.Hour)); err != nil || n != 0 {
		t.Fatalf("again: %d %v", n, err)
	}
	cards := weekCards(t, owner)
	if len(cards) != 1 {
		t.Fatalf("%d cards", len(cards))
	}
	c := cards[0]
	week := monday.AddDate(0, 0, -7)
	if c["from"] != week.Format("2006-01-02") || c["to"] != monday.AddDate(0, 0, -1).Format("2006-01-02") || c["in_kobo"] != float64(2486000) || c["out_kobo"] != float64(0) {
		t.Fatalf("card %v", c)
	}
	for _, k := range []string{"invoices_paid", "invoices_paid_kobo", "fees_kobo", "not_explained", "not_explained_kobo", "leaks", "leaks_kobo"} {
		if _, ok := c[k]; !ok {
			t.Errorf("card has no %s: %v", k, c)
		}
	}
	if len(weekCards(t, viewer)) != 0 {
		t.Errorf("the viewer got a card without turning the money summary on")
	}
	if len(weekCards(t, quiet)) != 0 {
		t.Errorf("a week with no money sent a card")
	}
	// The week before had no money at all: taken as quiet, no card.
	if n, err := w.srv.MoneyWeekTick(ctx, monday.AddDate(0, 0, -7)); err != nil || n != 0 {
		t.Fatalf("the week before: %d %v", n, err)
	}
	var outcome string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT outcome FROM money_digests WHERE kind = 'weekly' AND tenant_id = $1 AND period = $2`, tenant, week.AddDate(0, 0, -7).Format("2006-01-02")).Scan(&outcome); err != nil || outcome != "quiet" {
		t.Errorf("the quiet week: %q %v", outcome, err)
	}
	if len(weekCards(t, owner)) != 1 {
		t.Errorf("the quiet week sent a card")
	}
}

// mailPart is a part of an email: its file name and bytes.
type mailPart struct {
	name string
	data []byte
}

// mailParts reads an email with files.
func mailParts(t *testing.T, raw string) (netmail.Header, []mailPart) {
	t.Helper()
	m, err := netmail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	r := multipart.NewReader(m.Body, params["boundary"])
	var out []mailPart
	for {
		p, err := r.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p)
		if p.Header.Get("Content-Transfer-Encoding") == "base64" {
			if b, err = base64.StdEncoding.DecodeString(strings.ReplaceAll(string(b), "\r\n", "")); err != nil {
				t.Fatal(err)
			}
		}
		out = append(out, mailPart{p.FileName(), b})
	}
	return m.Header, out
}

// Your accountant: saved once in Money's settings (invoice.manage), read
// by all who read Money, and emailed the chosen files of a week as
// attachments, without customers' names, with a diary line; limited.
func TestMoneyAccountant(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}}
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	viewer := addMember(t, w, owner, "vic", "viewer")
	tenant := tenantIDNamed(t, w, "Ada Foods")
	if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "payment.received", map[string]any{"payment_id": "p1", "amount_kobo": int64(250000)}); err != nil {
		t.Fatal(err)
	}
	x := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bola Customer", "email": "cust@example.com"}, "amount_kobo": 900000})
	owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "s1")

	got := viewer.must(200, "GET", "/v1/money/accountant", nil)
	if got["saved"] != false || got["name"] != "" || len(got["files"].([]any)) != 3 {
		t.Fatalf("before: %v", got)
	}
	today, _ := moneyreport.Day(time.Now())
	week := map[string]any{"from": today.AddDate(0, 0, -6).Format("2006-01-02"), "to": today.Format("2006-01-02")}
	viewer.must(409, "POST", "/v1/money/accountant/send", week) // no email set up here

	body := map[string]any{"name": "  Bola   Adeyemi ", "email": "bola@example.com", "files": []string{"journal", "statement", "log", "invoices"}}
	viewer.must(403, "PUT", "/v1/money/accountant", body)
	owner.must(400, "PUT", "/v1/money/accountant", map[string]any{"name": "Bola", "email": "not an email", "files": []string{"log"}})
	owner.must(400, "PUT", "/v1/money/accountant", map[string]any{"name": "Bola", "email": "bola@example.com", "files": []string{}})
	owner.must(400, "PUT", "/v1/money/accountant", map[string]any{"name": "", "email": "bola@example.com", "files": []string{"log"}})
	saved := owner.must(200, "PUT", "/v1/money/accountant", body)
	if saved["name"] != "Bola Adeyemi" || strings.Join(toStrings(saved["files"]), ",") != "statement,log,invoices,journal" {
		t.Fatalf("saved %v", saved)
	}
	owner.must(200, "PUT", "/v1/money/accountant", map[string]any{"name": "Bola Adeyemi", "email": "bola@example.com", "files": []string{"statement", "log", "invoices"}})

	mail := mailWorld(t, w)
	viewer.must(400, "POST", "/v1/money/accountant/send", map[string]any{"from": "2026-12-07", "to": "2026-12-01"})
	viewer.must(400, "POST", "/v1/money/accountant/send", map[string]any{"from": "2026-10-01", "to": "2026-12-01"})
	out := viewer.must(200, "POST", "/v1/money/accountant/send", week)
	if out["name"] != "Bola Adeyemi" || out["email"] != "bola@example.com" {
		t.Fatalf("sent %v", out)
	}
	msgs := out["messages"].([]any)
	if len(msgs) != 1 || msgs[0].(map[string]any)["kind"] != "diary" || msgs[0].(map[string]any)["text"] != "Sent the week's money to Bola Adeyemi" {
		t.Fatalf("diary %v", msgs)
	}
	sent := mail.all()
	if len(sent) != 1 {
		t.Fatalf("%d emails", len(sent))
	}
	hdr, parts := mailParts(t, sent[0])
	if !strings.Contains(hdr.Get("To"), "bola@example.com") || hdr.Get("Reply-To") != "vic@acme.test" || !strings.Contains(hdr.Get("From"), "Ada Foods via Taskiem") {
		t.Fatalf("headers %v", hdr)
	}
	if len(parts) != 4 {
		t.Fatalf("%d parts", len(parts))
	}
	if !strings.Contains(string(parts[0].data), "Hello Bola Adeyemi") || !strings.Contains(string(parts[0].data), "Statement (PDF)") {
		t.Errorf("words %q", parts[0].data)
	}
	stem := week["from"].(string) + "-to-" + week["to"].(string)
	if parts[1].name != "statement-"+stem+".pdf" || !bytes.HasPrefix(parts[1].data, []byte("%PDF")) {
		t.Errorf("statement %q", parts[1].name)
	}
	if parts[2].name != "log-"+stem+".csv" || !strings.Contains(string(parts[2].data), "2500.00") {
		t.Errorf("log %q %q", parts[2].name, parts[2].data)
	}
	if parts[3].name != "invoices-"+stem+".csv" || !strings.Contains(string(parts[3].data), x["number"].(string)) {
		t.Errorf("invoices %q %q", parts[3].name, parts[3].data)
	}
	for _, p := range parts {
		if strings.Contains(string(p.data), "Bola Customer") || strings.Contains(string(p.data), "cust@example.com") {
			t.Errorf("%s names the customer", p.name)
		}
	}
	// The diary line is in the chat.
	found := false
	for _, m := range viewer.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if m.(map[string]any)["text"] == "Sent the week's money to Bola Adeyemi" {
			found = true
		}
	}
	if !found {
		t.Error("no diary line in the chat")
	}

	// A few a minute per person...
	viewer.must(200, "POST", "/v1/money/accountant/send", week)
	viewer.must(200, "POST", "/v1/money/accountant/send", week)
	viewer.must(429, "POST", "/v1/money/accountant/send", week)
	// ...and ten a day per business.
	for range 7 {
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_accountant_sends (id, tenant_id, user_id, email, period_from, period_to, files)
			VALUES (gen_random_uuid(), $1, gen_random_uuid(), 'bola@example.com', current_date, current_date, '{log}')`, tenant); err != nil {
			t.Fatal(err)
		}
	}
	if st, o := owner.do("POST", "/v1/money/accountant/send", week); st != 429 || !strings.Contains(o["error"].(string), "Try again tomorrow") {
		t.Fatalf("the business's tenth: %d %v", st, o)
	}
}
