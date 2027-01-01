package api_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// download gets a copy of someone's data and opens it: each file by name.
func (c *client) download(t *testing.T, path string) (int, map[string]string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, c.base+path, nil)
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil
	}
	if resp.Header.Get("Cache-Control") != "no-store" || !strings.Contains(resp.Header.Get("Content-Disposition"), "taskiem-data-") {
		t.Errorf("its headers: %v", resp.Header)
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r)
		out[f.Name] = string(b)
	}
	return resp.StatusCode, out
}

// A person downloads a copy of all that is theirs, after proving it is them
// now; another person's things are in none of it, and the link is theirs
// alone, for half an hour.
func TestACopyOfYourData(t *testing.T) {
	w := ordersWorld(t)
	const number = "+2348031150171"
	tolu, _ := w.personIn(t, number)
	bola, _ := w.personIn(t, "+2348031150172")
	id := personID(t, tolu)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	const said = 120 // more than two pages of messages
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/messages", map[string]any{"text": "Hello"})
	if _, err := w.env.DB.Admin.Exec(t.Context(), `INSERT INTO person_messages (id, person_id, conversation_id, tenant_id, mine, kind, body, sender_name, offer, created_at, line, edits)
		SELECT gen_random_uuid(), person_id, conversation_id, tenant_id, mine, kind, 'Message ' || lpad(g::text, 3, '0') || ' <b>', sender_name, offer, created_at - interval '1 day' + make_interval(secs => g), line, edits
		FROM person_messages, generate_series(0, $2::int - 1) g WHERE person_id = $1 AND body = 'Hello'`, id, said); err != nil {
		t.Fatal(err)
	}
	bola.must(201, "POST", "/v1/me/addresses", map[string]any{"label": "Home", "line": "9 Bola Close"})
	tolu.must(201, "POST", "/v1/me/addresses", map[string]any{"label": "Home", "line": "12 Allen Avenue"})
	tolu.must(201, "POST", "/v1/me/saved", map[string]any{"name": "mum", "title": "Mum", "bank_name": "Zenith Bank", "account_number": "2222222222"})
	order := w.placeByPhone(t, w.biz, number, storefront.ChatPayLater, &id)
	photo := pngPhoto(t, 90)
	if st, out := tolu.putFile(t, "/v1/me/photo", "me.png", photo); st >= 300 {
		t.Fatalf("a photo: %d %v", st, out)
	}

	// A fresh proof, good for this and nothing else.
	if e := tolu.must(403, "POST", "/v1/me/data-copy", map[string]any{}); e["reauth"] == nil {
		t.Fatalf("no proof: %v", e)
	}
	tolu.must(202, "POST", "/v1/me/data-copy/start", map[string]any{"via": "sms"})
	code := w.sms.code(t, number)
	tolu.must(401, "POST", "/v1/me/delete", map[string]any{"confirm": true, "code": code})
	tolu.must(401, "POST", "/v1/me/data-copy", map[string]any{"code": "111111"})
	w.srv.Push = pushSender(t)
	w.srv.Push.Validate = func(string) error { return nil }
	svc, br := newPushService(t), newPushBrowser(t)
	tolu.must(200, "PUT", "/v1/me/push", map[string]any{"endpoint": svc.srv.URL + "/tolu", "keys": map[string]any{"p256dh": br.p256dh, "auth": br.au}})
	link := tolu.must(201, "POST", "/v1/me/data-copy", map[string]any{"code": code})["url"].(string)
	tolu.must(401, "POST", "/v1/me/data-copy", map[string]any{"code": code}) // once
	// They are told, with what a person with no business can do about it
	// too (you_chat_signout_test.go).
	pushSettle(t, w.srv)
	if svc.count("/tolu") != 1 {
		t.Fatalf("pushes: %d", svc.count("/tolu"))
	}
	if p := br.decrypt(t, svc.bodies["/tolu"][0]); p.Link != "/you" || !strings.HasSuffix(p.Body, `open the Taskiem chat on You and type "sign out everywhere".`) {
		t.Errorf("the notice: %+v", p)
	}

	if st, _ := bola.download(t, link); st != 404 {
		t.Fatalf("another person's link: %d", st)
	}
	st, got := tolu.download(t, link)
	if st != 200 {
		t.Fatalf("the copy: %d", st)
	}
	if strings.Contains(got["README.txt"], "could not be read") {
		t.Errorf("something is missing: %s", got["README.txt"])
	}
	all := ""
	for name, body := range got {
		all += body
		if strings.HasSuffix(name, ".json") && !json.Valid([]byte(body)) {
			t.Errorf("%s is not JSON", name)
		}
	}
	for file, want := range map[string]string{"data/account.json": number, "data/addresses.json": "12 Allen Avenue", "data/saved.json": "Mum", "data/orders.json": order.Reference,
		"pages/businesses-001.html": "Message 000 &lt;b&gt;", "index.html": "pages/orders.html"} {
		if !strings.Contains(got[file], want) {
			t.Errorf("%s has no %q: %.400s", file, want, got[file])
		}
	}
	var talk struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(got["data/businesses-001.json"]), &talk); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range talk.Messages {
		if strings.HasPrefix(m.Body, "Message ") {
			if m.Body != fmt.Sprintf("Message %03d <b>", n) {
				t.Fatalf("message %d is %q", n, m.Body)
			}
			n++
		}
	}
	if n != said {
		t.Errorf("%d messages of %d", n, said)
	}
	if !strings.Contains(got["index.html"], "Mama's Kitchen") && !strings.Contains(got["index.html"], "Mama&#39;s Kitchen") {
		t.Errorf("the chat is not named by its business: %.900s", got["index.html"])
	}
	files := 0
	for name := range got {
		if strings.HasPrefix(name, "files/your-photo.") {
			files++
		}
	}
	if files != 1 {
		t.Error("no photo")
	}
	if strings.Contains(all, "2222222222") || strings.Contains(all, "9 Bola Close") {
		t.Error("a whole account number, or another person's address, is in it")
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'account.copy' AND target = $1`, id.String()) != 1 {
		t.Error("asking is not in the platform's audit log")
	}

	// Expired, and three a day.
	if _, err := w.env.DB.Admin.Exec(t.Context(), `UPDATE person_data_copies SET expires_at = now() WHERE person_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if st, _ := tolu.download(t, link); st != 404 {
		t.Errorf("an old link: %d", st)
	}
	if _, err := w.env.DB.Admin.Exec(t.Context(), `INSERT INTO person_data_copies (person_id, token_hash, how, expires_at) SELECT $1, sha256(g::text::bytea), 'password', now() FROM generate_series(1, 2) g`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(t.Context(), `DELETE FROM phone_codes`); err != nil {
		t.Fatal(err)
	}
	tolu.must(202, "POST", "/v1/me/data-copy/start", map[string]any{"via": "sms"})
	tolu.must(429, "POST", "/v1/me/data-copy", map[string]any{"code": w.sms.code(t, number)})
}

// Staff answer someone who asks for a copy, or a correction, with where
// they do it themselves: it says nothing of an account, and the request
// closes only once it went.
func TestStaffAnswerADataRequest(t *testing.T) {
	w := opsWorld(t)
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	mail := mailWorld(t, w)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	add := func(kind, from string) string {
		t.Helper()
		id := sup.must(201, "POST", "/v1/ops/data-requests", map[string]any{"kind": kind, "from": from, "note": "Wrote to us", "step_up": sup.stepUp(sk, "ops.data.add", kind)})["id"].(float64)
		return fmt.Sprintf("%.0f", id)
	}
	answer := func(want int, id string) map[string]any {
		t.Helper()
		return sup.must(want, "POST", "/v1/ops/data-requests/"+id+"/answer", map[string]any{"step_up": sup.stepUp(sk, "ops.data.answer", id)})
	}
	byMail, bySMS, object := add("copy", "chi@example.test"), add("correct", "+2348031230977"), add("object", "chi@example.test")
	sup.must(403, "POST", "/v1/ops/data-requests/"+byMail+"/answer", map[string]any{}) // no passkey
	fin.must(403, "POST", "/v1/ops/data-requests/"+byMail+"/answer", map[string]any{})
	answer(409, object)
	answer(200, byMail)
	if got := strings.Join(sentTo(t, w, mail, 0, "chi@example.test"), ""); !strings.Contains(got, "/you/settings/copy") {
		t.Errorf("the email: %s", got)
	}
	answer(200, bySMS)
	if got := sms.last("+2348031230977"); !strings.Contains(got, "/you/settings") {
		t.Errorf("the SMS: %q", got)
	}
	answer(404, byMail) // closed
	if open := sup.must(200, "GET", "/v1/ops/data-requests", nil)["requests"].([]any); len(open) != 1 {
		t.Errorf("still open: %v", open)
	}

	w.srv.CodeSMS = nil
	lost := add("copy", "+2348031230978")
	answer(409, lost)
	if w.one(t, `SELECT count(*) FROM data_requests WHERE id = $1::bigint AND closed_at IS NULL`, lost) != 1 {
		t.Error("closed though nothing was sent")
	}
}

// proofCopy asks for a copy with a code to number, and downloads it.
func proofCopy(t *testing.T, c *client, sms *fakeSMS, number string) map[string]string {
	t.Helper()
	c.must(202, "POST", "/v1/me/data-copy/start", map[string]any{"via": "sms"})
	link := c.must(201, "POST", "/v1/me/data-copy", map[string]any{"code": sms.code(t, number)})["url"].(string)
	st, got := c.download(t, link)
	if st != 200 || strings.Contains(got["README.txt"], "could not be read") {
		t.Fatalf("the copy: %d %s", st, got["README.txt"])
	}
	return got
}

// Chats with people and groups are in it, archived ones too, with their
// files.
func TestACopyHasPeopleAndGroups(t *testing.T) {
	w := newPeopleWorld(t)
	const number = "+2348031150181"
	ada, adaID := w.person(t, number, "Ada Obi")
	bola, bolaID := w.person(t, "+2348031150182", "Bola Ade")
	w.older(t, adaID)
	w.older(t, bolaID)
	chat := chatWith(t, ada, bolaID)
	send(t, ada, chat, "See you on Friday")
	if code, f := ada.postFile(t, "/v1/me/people/"+chat+"/files", "dress.png", pngPhoto(t, 80), map[string]string{"text": "This one?"}); code != 201 {
		t.Fatalf("a photo: %d %v", code, f)
	}
	gid, _ := newGroup(t, ada, "Estate")
	gsend(t, ada, gid, "Light is back")
	ada.must(200, "PUT", "/v1/me/people/"+chat, map[string]any{"archived": true})
	_ = bola
	got := proofCopy(t, ada, w.sms, number)
	photos := 0
	for name := range got {
		if strings.HasPrefix(name, "files/people-001/") && !strings.HasSuffix(name, ".bin") {
			photos++
		}
	}
	if !strings.Contains(got["data/people-001.json"], "See you on Friday") || !strings.Contains(got["index.html"], "Bola Ade") || photos != 1 {
		t.Errorf("the chat with Bola, %d files: %.600s", photos, got["data/people-001.json"])
	}
	if !strings.Contains(got["data/groups-001.json"], "Light is back") || !strings.Contains(got["index.html"], "Estate") {
		t.Errorf("the group: %.600s", got["data/groups-001.json"])
	}
}

// The wallet's money is in it, and someone who is in a business has a copy
// of their own side whichever side they are signed in to.
func TestACopyHasTheWallet(t *testing.T) {
	w := newStuckWorld(t)
	w.withdraw(t, 300_000)
	got := proofCopy(t, w.tolu, w.sms, "+2348031119401")
	var wallet struct {
		Money []struct {
			Amount int64 `json:"amount_kobo"`
		} `json:"money_in_and_out"`
	}
	if err := json.Unmarshal([]byte(got["data/wallet.json"]), &wallet); err != nil || len(wallet.Money) == 0 {
		t.Errorf("no money: %v %.600s", err, got["data/wallet.json"])
	}
	if p := got["pages/wallet.html"]; !strings.Contains(p, "₦3,000") || strings.Contains(p, "kobo") || strings.Contains(p, "iswallet/taskiem") || strings.Contains(p, "<dt>Movement</dt>") || strings.Contains(p, "<dt>Settled</dt>") {
		t.Errorf("money on its page: %.900s", p)
	}
}

func TestACopyForAnOwner(t *testing.T) {
	w := ordersWorld(t)
	link := w.owner.must(201, "POST", "/v1/me/data-copy", map[string]any{"password": "correct horse battery"})["url"].(string)
	st, got := w.owner.download(t, link)
	if st != 200 || strings.Contains(got["README.txt"], "could not be read") {
		t.Fatalf("the copy: %d %s", st, got["README.txt"])
	}
	if strings.Contains(got["data/orders.json"], "customer") {
		t.Errorf("the business's orders are not theirs: %.400s", got["data/orders.json"])
	}
}
