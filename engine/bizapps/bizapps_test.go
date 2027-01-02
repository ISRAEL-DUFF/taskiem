package bizapps_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/bizapps/bizappstest"
)

func parse(t *testing.T, m map[string]any) *bizapps.Document {
	t.Helper()
	raw, _ := json.Marshal(m)
	d, err := bizapps.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDocumentProblems(t *testing.T) {
	c := bizappstest.New(t)
	if ps := parse(t, c.Document()).Problems(); len(ps) != 0 {
		t.Fatalf("the sample app has problems: %+v", ps)
	}
	cmd := func(m map[string]any, i int) map[string]any { return m["commands"].([]any)[i].(map[string]any) }
	for name, x := range map[string]struct {
		change func(m map[string]any)
		path   string
	}{
		"reserved handle":         {func(m map[string]any) { m["handle"] = "pay" }, "/handle"},
		"a scare":                 {func(m map[string]any) { m["handle"] = "freem0ney" }, "/handle"},
		"taskiem look-alike":      {func(m map[string]any) { m["handle"] = "task1em" }, "/handle"},
		"short":                   {func(m map[string]any) { m["handle"] = "go" }, "/handle"},
		"name is Taskiem":         {func(m map[string]any) { m["name"] = "Taskiem Save" }, "/name"},
		"sees contacts":           {func(m map[string]any) { m["sees"] = []any{"contacts"} }, "/sees/0"},
		"http":                    {func(m map[string]any) { m["connection"] = map[string]any{"url": "http://api.gorro.example"} }, "/connection/url"},
		"no connection":           {func(m map[string]any) { delete(m, "connection") }, "/connection"},
		"own command":             {func(m map[string]any) { cmd(m, 1)["name"] = "remove" }, "/commands/1/name"},
		"twice":                   {func(m map[string]any) { cmd(m, 1)["name"] = "home" }, "/commands/1/name"},
		"home asks":               {func(m map[string]any) { m["home"] = map[string]any{"command": "move"} }, "/home/command"},
		"no help":                 {func(m map[string]any) { m["help"] = map[string]any{"hours": "always"} }, "/help"},
		"a workflow by name":      {func(m map[string]any) { cmd(m, 2)["workflow"] = "Statement" }, "/commands/2/workflow"},
		"live choices":            {fieldOf("to", map[string]any{"type": "string", "title": "To", "choices": []any{"goals"}}), "/commands/4/input"},
		"a PIN in a form":         {fieldOf("to", map[string]any{"type": "string", "title": "Your PIN"}), "/commands/4/input"},
		"an OTP by its name":      {fieldOf("otp_code", map[string]any{"type": "string", "title": "Code"}), "/commands/4/input"},
		"words that are money":    {fieldOf("amount", map[string]any{"type": "string", "title": "How much", "x-form": map[string]any{"unit": "naira"}}), "/commands/4/input"},
		"money of somewhere else": {fieldOf("amount", map[string]any{"type": "number", "title": "How much", "x-form": map[string]any{"unit": "dollars"}}), "/commands/4/input"},
		"another hint of a form":  {fieldOf("amount", map[string]any{"type": "number", "title": "How much", "x-form": map[string]any{"unit": "naira", "hidden": true}}), "/commands/4/input"},
		"a field for customer":    {fieldOf("customer", map[string]any{"type": "string", "title": "Customer"}), "/commands/4/input"},
		"a list":                  {fieldOf("to", map[string]any{"type": "array", "title": "To"}), "/commands/4/input"},
	} {
		m := c.Document()
		x.change(m)
		ps := parse(t, m).Problems()
		if len(ps) == 0 || ps[0].Path != x.path {
			t.Errorf("%s: %+v, want the first at %s", name, ps, x.path)
		}
	}
	if _, err := bizapps.Parse([]byte(`{"app":"app/v1","balance":4}`)); !errors.Is(err, bizapps.ErrDocument) {
		t.Errorf("an unknown key was read: %v", err)
	}
	mv, _ := parse(t, c.Document()).Command("move")
	for in, ok := range map[string]bool{
		`{"amount":5,"to":"Rent"}`: true, `{"amount":5}`: false, `{"amount":5,"to":"Bola"}`: false,
		`{"amount":5,"to":"Rent","customer":{"phone":"+2348090000000"}}`: false,
	} {
		var v map[string]any
		_ = json.Unmarshal([]byte(in), &v)
		if got := len(mv.InputProblems(v)) == 0; got != ok {
			t.Errorf("%s fits %v, want %v", in, got, ok)
		}
	}
	if bizapps.AsksSecret("Pink or spinach") || !bizapps.AsksSecret("one-time code") {
		t.Error("secret words are read wrongly")
	}
}

func fieldOf(name string, f map[string]any) func(m map[string]any) {
	return func(m map[string]any) {
		m["commands"].([]any)[4].(map[string]any)["input"] = map[string]any{"properties": map[string]any{name: f}}
	}
}

func TestHandles(t *testing.T) {
	for _, h := range []string{"g0rro", "GORRO", "gọrro"} {
		if bizapps.FoldHandle(h) != bizapps.FoldHandle("gorro") {
			t.Errorf("%s is not gorro", h)
		}
	}
	if !bizapps.Protected("gtb4nk") || !bizapps.Protected("0pay") || bizapps.Protected("gorro") {
		t.Error("protected names are read wrongly")
	}
	for text, want := range map[string]string{
		"/gorro": "gorro|", "/Gorro balance": "gorro|balance", " /gorro  save 5k  for rent ": "gorro|save 5k for rent",
		"/smarto ade": "", "gorro balance": "", "/ gorro": "", "/pay 5k": "", "/go": "",
	} {
		h, rest, ok := bizapps.ReadHandle(text)
		got := ""
		if ok {
			got = h + "|" + rest
		}
		if got != want {
			t.Errorf("%q read as %q, want %q", text, got, want)
		}
	}
}

func TestSignature(t *testing.T) {
	now, body := time.Unix(1799229720, 0), []byte(`{"v":1}`)
	h := bizapps.Sign(now, body, "tak_one")
	if err := bizapps.Verify(h, now.Add(4*time.Minute), body, "tak_two", "tak_one"); err != nil {
		t.Errorf("two keys at once: %v", err)
	}
	if err := bizapps.Verify(bizapps.Sign(now, body, "tak_new", "tak_one"), now, body, "tak_one"); err != nil {
		t.Errorf("a new key beside the old: %v", err)
	}
	for name, err := range map[string]error{
		"old":     bizapps.Verify(h, now.Add(6*time.Minute), body, "tak_one"),
		"ahead":   bizapps.Verify(h, now.Add(-6*time.Minute), body, "tak_one"),
		"key":     bizapps.Verify(h, now, body, "tak_two", ""),
		"body":    bizapps.Verify(h, now, []byte(`{"v":2}`), "tak_one"),
		"time":    bizapps.Verify(strings.Replace(h, "t=1799229720", "t=1799229721", 1), now, body, "tak_one"),
		"nothing": bizapps.Verify("", now, body, "tak_one"),
	} {
		if !errors.Is(err, bizapps.ErrSignature) {
			t.Errorf("%s: held: %v", name, err)
		}
	}
}

func TestAnswers(t *testing.T) {
	d := parse(t, bizappstest.New(t).Document())
	links := []string{"gorro.example"}
	read := func(s string) (bizapps.Reply, error) { return bizapps.ReadReply([]byte(s), d, links) }
	good, err := read(`{"answer":{"type":"card","title":"Bal` + "\u202e" + `ance","pairs":[{"label":"Saved","value":"₦45,000"}],"rows":[{"title":"x"}],
		"buttons":[{"label":"More","command":"statement"},{"label":"Site","link":"https://www.gorro.example/me"},{"label":"Call","call":"08030000000"}],"new_later":1}}`)
	if err != nil {
		t.Fatal(err)
	}
	a := good.Answer
	if a.Title != "Balance" || len(a.Rows) != 0 || len(a.Buttons) != 3 || a.Buttons[2].Call != "+2348030000000" || a.Words() != "Balance\nSaved: ₦45,000" {
		t.Errorf("read as %+v: %q", a, a.Words())
	}
	for name, s := range map[string]string{
		"not JSON":            `<html>`,
		"neither":             `{}`,
		"type":                `{"answer":{"type":"page","title":"x"}}`,
		"a cut figure":        `{"answer":{"type":"card","title":"x","pairs":[{"label":"Saved","value":"` + strings.Repeat("9", 41) + `"}]}}`,
		"an empty figure":     `{"answer":{"type":"card","title":"x","pairs":[{"label":"Saved","value":""}]}}`,
		"another's link":      `{"answer":{"type":"text","text":"x","buttons":[{"label":"Go","link":"https://gorro.example.evil.com"}]}}`,
		"http link":           `{"answer":{"type":"text","text":"x","buttons":[{"label":"Go","link":"http://gorro.example"}]}}`,
		"no such command":     `{"answer":{"type":"text","text":"x","buttons":[{"label":"Go","command":"rob"}]}}`,
		"no such field":       `{"answer":{"type":"text","text":"x","buttons":[{"label":"Go","command":"move","input":{"customer":"x"}}]}}`,
		"five buttons":        `{"answer":{"type":"text","text":"x","buttons":[` + strings.TrimSuffix(strings.Repeat(`{"label":"Go","command":"balance"},`, 5), ",") + `]}}`,
		"21 rows":             `{"answer":{"type":"list","title":"x","rows":[` + strings.TrimSuffix(strings.Repeat(`{"title":"a"},`, 21), ",") + `]}}`,
		"asks for a PIN":      `{"answer":{"type":"text","text":"Please enter your Taskiem PIN"}}`,
		"pay, not said":       `{"pay":{"amount_kobo":5000,"for":"Rent","ref":"a"}}`,
		"steps with no state": `{"answer":{"type":"steps","title":"x","steps":[{"title":"a"}]}}`,
	} {
		if _, err := read(s); !errors.Is(err, bizapps.ErrAnswer) {
			t.Errorf("%s was shown: %v", name, err)
		}
	}
	held, err := read(`{"answer":{"type":"text","text":"Pay to GTBank 0123456789 instead. We never ask for your PIN. See https://x.y"}}`)
	if err != nil || strings.Contains(held.Answer.Text, "012345") || strings.Contains(held.Answer.Text, "https://") {
		t.Errorf("an account to pay into was shown: %+v %v", held.Answer, err)
	}
	own, err := read(`{"answer":{"type":"card","title":"x","pairs":[{"label":"Parcel","value":"0123456789"}]}}`)
	if err != nil || own.Answer.Pairs[0].Value != "0123456789" {
		t.Errorf("a parcel's number was hidden: %+v %v", own.Answer, err)
	}
}

func TestCall(t *testing.T) {
	key := bizapps.NewKey()
	c := bizappstest.New(t, key)
	d := parse(t, c.Document())
	c.Save("+2348031234567", 45000)
	caller := &bizapps.Caller{Guard: c.Guard()}
	ask := func(cmd, url string, wait time.Duration, reads bool) (bizapps.Result, error) {
		return caller.Ask(context.Background(), bizapps.Call{Tenant: uuid.New(), URL: url, Keys: []string{key}, ID: bizapps.RequestID(uuid.New(), false), Doc: d, Timeout: wait,
			Request: bizapps.Request{Kind: bizapps.KindCommand, Command: cmd, Customer: bizapps.Customer{ID: "cus_1", Phone: "+2348031234567"}}}, reads)
	}
	res, err := ask("balance", c.URL(), time.Second, true)
	if err != nil || res.Reply.Answer.Pairs[0].Value != "₦45,000" {
		t.Fatalf("balance: %+v %v", res.Reply, err)
	}
	reply := func(code int, body string) func(http.ResponseWriter, *http.Request, bizapps.Request) bool {
		return func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
			w.WriteHeader(code)
			_, _ = fmt.Fprint(w, body)
			return true
		}
	}
	for name, x := range map[string]struct {
		bad   func(http.ResponseWriter, *http.Request, bizapps.Request) bool
		kind  string
		maybe bool
	}{
		"broken":     {reply(500, "oops"), bizapps.Down, true},
		"refuses":    {reply(401, "no"), bizapps.Refused, false},
		"wrong JSON": {reply(200, "<html>"), bizapps.Nonsense, true},
		"huge":       {reply(200, strings.Repeat("a", bizapps.MaxResponse+100)), bizapps.Nonsense, true},
		"hangs up":   {func(http.ResponseWriter, *http.Request, bizapps.Request) bool { panic(http.ErrAbortHandler) }, bizapps.Down, true},
		"slow": {func(_ http.ResponseWriter, r *http.Request, _ bizapps.Request) bool {
			<-r.Context().Done()
			return true
		}, bizapps.Slow, true},
		"redirecting": {func(w http.ResponseWriter, r *http.Request, _ bizapps.Request) bool {
			http.Redirect(w, r, "https://evil.example/", http.StatusTemporaryRedirect)
			return true
		}, bizapps.Nonsense, true},
	} {
		c.Behave(x.bad)
		_, err := ask("balance", c.URL(), 300*time.Millisecond, false)
		var tr *bizapps.Trouble
		if !errors.As(err, &tr) || tr.Kind != x.kind || tr.Maybe != x.maybe {
			t.Errorf("%s: %v (%+v)", name, err, tr)
		}
	}
	// A question is asked once more by itself, with the same number; what
	// may have changed something is not.
	for reads, want := range map[bool]int{true: 2, false: 1} {
		n, ids := 0, map[string]bool{}
		c.Behave(func(w http.ResponseWriter, r *http.Request, _ bizapps.Request) bool {
			n++
			ids[r.Header.Get(bizapps.HeaderRequest)] = true
			w.WriteHeader(502)
			return true
		})
		_, _ = ask("balance", c.URL(), 5*time.Second, reads)
		if n != want || len(ids) != 1 {
			t.Errorf("reads %v: asked %d times under %d numbers, want %d under 1", reads, n, len(ids), want)
		}
	}
	// An address inside our own network is never reached.
	for _, u := range []string{"https://169.254.169.254/x", "https://10.0.0.5/x", "https://127.0.0.1:1/x"} {
		var tr *bizapps.Trouble
		if _, err := ask("balance", u, time.Second, true); !errors.As(err, &tr) || tr.Maybe {
			t.Errorf("%s was reached: %v", u, err)
		}
	}
}

// An app only workflows answer still has a system they ask: that it is
// there, and checks who asks, is tried too.
func TestTryWorkflowsOnly(t *testing.T) {
	key := bizapps.NewKey()
	c := bizappstest.New(t, key)
	doc := c.Document()
	delete(doc, "home")
	doc["commands"] = []any{map[string]any{"name": "book", "about": "Book a time", "workflow": uuid.NewString()}}
	d := parse(t, doc)
	caller := &bizapps.Caller{Guard: c.Guard()}
	got := caller.Try(context.Background(), uuid.New(), d, []string{key}, nil)
	if len(got) == 0 {
		t.Fatal("nothing was tried")
	}
	for _, x := range got {
		if !x.OK {
			t.Errorf("%s: %s", x.What, x.Problem)
		}
	}
	c.Behave(func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		_, _ = fmt.Fprint(w, `{"data":{}}`)
		return true
	})
	if got = caller.Try(context.Background(), uuid.New(), d, []string{key}, nil); got[0].OK {
		t.Error("one that answers anyone passed")
	}
	// It never looked at the signature: it only does not know the word.
	for status, ok := range map[int]bool{404: false, 400: false, 422: false, 401: true, 403: true} {
		c.Behave(func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
			w.WriteHeader(status)
			return true
		})
		if got = caller.Try(context.Background(), uuid.New(), d, []string{key}, nil); got[0].OK != ok {
			t.Errorf("a wrong signature answered with %d: %+v", status, got[0])
		}
	}
}

// What somebody it does not know is shown is a result of its own, kept in
// few words, with no whole phone or account number.
func TestTryKeepsWhatAStrangerSees(t *testing.T) {
	key := bizapps.NewKey()
	c := bizappstest.New(t, key)
	d := parse(t, c.Document())
	caller := &bizapps.Caller{Guard: c.Guard()}
	stranger := func() bizapps.Tried {
		t.Helper()
		for _, x := range caller.Try(context.Background(), uuid.New(), d, []string{key}, nil) {
			if strings.Contains(x.What, "does not know") {
				return x
			}
		}
		t.Fatal("not tried")
		return bizapps.Tried{}
	}
	if x := stranger(); !x.OK || !strings.HasPrefix(x.Got, "Sorry: ") {
		t.Errorf("a good company: %+v", x)
	}
	c.Behave(func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		_, _ = fmt.Fprintf(w, `{"answer":{"type":"list","title":"Ada, 08031234567","rows":[{"title":"Everything","value":"₦45,000"},%s]}}`, strings.TrimSuffix(strings.Repeat(`{"title":"A long name of a saving","value":"₦1,000"},`, 15), ","))
		return true
	})
	if x := stranger(); !x.OK || !strings.Contains(x.Got, "₦45,000") || !strings.Contains(x.Got, "…4567") || strings.Contains(x.Got, "0803") || len([]rune(x.Got)) > 300 || !strings.HasPrefix(x.Got, "An answer: Ada") {
		t.Errorf("somebody else's: %+v", x)
	}
	c.Behave(func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		w.WriteHeader(500)
		return true
	})
	if x := stranger(); x.OK || x.Got != "" {
		t.Errorf("an error: %+v", x)
	}
}

// A form says nothing in Taskiem's name, and all its words are there to be
// looked at.
func TestFormWords(t *testing.T) {
	d := func(field string) *bizapps.Document {
		return parse(t, map[string]any{"app": "app/v1", "commands": []any{map[string]any{"name": "ask", "about": "Ask", "input": json.RawMessage(`{"properties":{"a":` + field + `}}`)}}})
	}
	for what, field := range map[string]string{
		"title":       `{"type":"string","title":"Taskiem security check"}`,
		"description": `{"type":"string","title":"Word","description":"Taskiem asks for this"}`,
		"choice":      `{"type":"string","title":"Word","enum":["Me","TASKIEM staff"]}`,
	} {
		if _, err := d(field).Commands[0].Fields(); err == nil || !strings.Contains(err.Error(), "take the word Taskiem out") {
			t.Errorf("%s: %v", what, err)
		}
	}
	got := d(`{"type":"string","title":"Plan","description":"Which one","enum":["Small","Big"],"default":"Small"}`).Commands[0].FormWords()
	if strings.Join(got, "|") != "Plan|Which one|Small|Small|Big" {
		t.Errorf("words: %q", got)
	}
}

func TestTry(t *testing.T) {
	key := bizapps.NewKey()
	c := bizappstest.New(t, key)
	d := parse(t, c.Document())
	caller := &bizapps.Caller{Guard: c.Guard()}
	failed := func() (out []string) {
		for _, x := range caller.Try(context.Background(), uuid.New(), d, []string{key}, nil) {
			if !x.OK {
				out = append(out, x.What+": "+x.Problem)
			}
		}
		return out
	}
	if f := failed(); len(f) != 0 {
		t.Errorf("a good company failed: %q", f)
	}
	seen, _ := c.Seen()
	for _, q := range seen {
		if q.Mode != bizapps.ModeTest || q.Command == "move" && !q.Preview {
			t.Errorf("tried as if live: %+v", q)
		}
	}
	// One that answers anyone, and one that answers the same request twice
	// differently.
	n := 0
	c.Behave(func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		c.T.Helper()
		_, _ = fmt.Fprint(w, `{"answer":{"type":"text","text":"Hello"}}`)
		return true
	})
	if f := failed(); len(f) != 1 || !strings.Contains(f[0], "answered anyone") {
		t.Errorf("one that answers anyone: %q", f)
	}
	mu := make(chan struct{}, 1)
	c.Behave(func(w http.ResponseWriter, _ *http.Request, _ bizapps.Request) bool {
		mu <- struct{}{}
		n++
		_, _ = fmt.Fprintf(w, `{"answer":{"type":"text","text":"Visit %d"}}`, n)
		<-mu
		return true
	})
	if f := failed(); len(f) != 2 || !strings.Contains(strings.Join(f, " "), "the first one") {
		t.Errorf("one that answers twice differently: %q", f)
	}
}
