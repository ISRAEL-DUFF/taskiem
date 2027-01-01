package api_test

import (
	"bufio"
	"encoding/json"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// The sample a developer copies (examples/company-app) passes Check and
// publish as it is, and does what its app says: a home card, a payment
// counted once, and a withdrawal with its own PIN.
func TestBusinessAppSample(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not here")
	}
	w := newAppWorld(t)
	dir := filepath.Join("..", "examples", "company-app")
	raw, err := exec.Command(node, "--input-type=module", "-e", `import {newPinKey} from "./`+filepath.ToSlash(filepath.Join(dir, "taskiem.mjs"))+`"; console.log(JSON.stringify(newPinKey()))`).Output() //nolint:gosec // the sample
	if err != nil {
		t.Fatal(err)
	}
	var pair struct {
		Priv string         `json:"priv"`
		Pub  bizapps.PinKey `json:"pub"`
	}
	if err := json.Unmarshal(raw, &pair); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "server.mjs") //nolint:gosec // the sample
	cmd.Dir, cmd.Stderr = dir, os.Stderr
	cmd.Env = append(os.Environ(), "PORT=0", "TASKIEM_APP_KEY="+w.key, "TASKIEM_PIN_KEY="+pair.Priv)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	said, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	at, err := url.Parse("http://127.0.0.1:" + strings.TrimSpace(strings.TrimPrefix(said, "Listening on ")))
	if err != nil {
		t.Fatalf("%q: %v", said, err)
	}
	w.gorro.Relay(httputil.NewSingleHostReverseProxy(at))

	file, err := os.ReadFile(filepath.Join(dir, "app.json")) //nolint:gosec // the sample
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(file, &doc); err != nil {
		t.Fatal(err)
	}
	doc["connection"] = map[string]any{"url": w.gorro.URL()}
	doc["pin"] = map[string]any{"why": "To take money out", "digits": 4, "key": pair.Pub, "forgot": map[string]any{"command": "statement"}}
	doc["commands"] = append(doc["commands"].([]any), map[string]any{"name": "withdraw", "about": "Take savings out", "input": map[string]any{
		"required": []any{"amount"}, "properties": map[string]any{"amount": map[string]any{"type": "number", "title": "How much"}}}})
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": doc, "rev": 1})
	if got := w.owner.must(200, "POST", "/v1/app/check", nil); got["ok"] != true {
		t.Fatalf("the check: %s", toJSON(got))
	}
	w.live(t)
	// A test is answered from made-up data, never a real member's.
	try := func(phone string, want string) {
		t.Helper()
		got := w.owner.must(200, "POST", "/v1/app/try", map[string]any{"command": "home", "phone": phone})
		if s := toJSON(got["answer"]); !strings.Contains(s, want) || strings.Contains(s, "₦40,000") {
			t.Fatalf("tried for %q: %v", phone, got)
		}
	}
	try("", "₦25,000")
	try("+2348031234567", "₦25,000")

	tolu, person, _, _ := w.person(t, "+2348031234567")
	w.pin(t, person)
	tolu.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "savingsclub", "sees": []any{"name", "phone"}})
	does := func(command string, in map[string]any, view string) map[string]any {
		t.Helper()
		return oneCard(t, tolu.must(200, "POST", "/v1/me/apps/savingsclub/commands/"+command, map[string]any{"input": in}), view)
	}
	card := onRequest(t, tolu, does("save", map[string]any{"amount": 5000, "goal": "rent"}, "confirm"), "confirm", nil, "pay")
	if p := w.paid(t, tolu, prepareApp(t, tolu, card)["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	w.settle(t)
	w.round(t)
	if now := payCard(t, tolu, card); now["state"] != "paid" || !strings.Contains(toJSON(now["answer"]), "₦45,000") {
		t.Fatalf("saved: %v", now)
	}
	card = onRequest(t, tolu, does("withdraw", map[string]any{"amount": 2000}, "ask"), "answer", map[string]any{"value": "rent"}, "confirm")
	card = onRequest(t, tolu, card, "confirm", nil, "pin")
	lock := func(pin string) string {
		t.Helper()
		jwe, err := bizapps.LockPIN(pin, pair.Pub, card["pin"].(map[string]any)["request"].(string))
		if err != nil {
			t.Fatal(err)
		}
		return jwe
	}
	card = onRequest(t, tolu, card, "pin", map[string]any{"pin": lock("0000")}, "pin")
	onRequest(t, tolu, card, "pin", map[string]any{"pin": lock("4821")}, "answer")
	if h := does("home", map[string]any{}, "answer"); !strings.Contains(toJSON(h["answer"]), "₦43,000") {
		t.Fatalf("what is left: %v", h)
	}
	// Someone the club does not know sees nobody's.
	ada, _, _, _ := w.person(t, "+2348031119301")
	ada.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "savingsclub", "sees": []any{"name", "phone"}})
	oneCard(t, ada.must(200, "POST", "/v1/me/apps/savingsclub/commands/home", map[string]any{"input": map[string]any{}}), "sorry")
}
