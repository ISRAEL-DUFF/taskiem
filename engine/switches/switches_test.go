package switches_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/ai"
	"github.com/israel-duff/taskiem/engine/costs"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/switches"
	"github.com/israel-duff/taskiem/engine/voice"
)

func off(t *testing.T, d *dbtest.DB, what, name string) {
	t.Helper()
	if _, err := d.Admin.Exec(context.Background(), `INSERT INTO platform_switches (what, name, reason, off_by) VALUES ($1, $2, 'a test', 'operator:x')`, what, name); err != nil {
		t.Fatal(err)
	}
}

type hosted struct{ *voice.Fake }

func (hosted) Host() string { return "speech.test" }

// While AI is off no model is asked and no voice note leaves; what asks goes
// on as where no model is set up.
func TestAIOffAsksNothing(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	model := &ai.Fake{Script: []ai.Response{{Text: "hi"}, {Text: "hi"}}}
	ask := func() error {
		r := &costs.Recorder{Pool: d.App, Off: (&switches.Watch{Pool: d.App}).AI}
		_, err := costs.WatchAI(model, r).Complete(ctx, ai.Request{})
		if err == nil {
			_, err = costs.WatchSpeech(hosted{&voice.Fake{Text: "hi"}}, "m", r).Transcribe(ctx, voice.Audio{})
		}
		return err
	}
	off(t, d, switches.Connector, "paystack")
	if err := ask(); err != nil {
		t.Fatalf("on: %v", err)
	}
	off(t, d, switches.AI, "")
	err := ask()
	if !errors.As(err, new(*switches.OffError)) || !errors.Is(err, ai.ErrNotConfigured) || len(model.Requests()) != 1 {
		t.Fatalf("off: %v, asked %d times", err, len(model.Requests()))
	}
}

// While a connector is off no call of it leaves, whoever makes it; another's
// do, and so do Taskiem's own and what keeps a connection signed in.
func TestAConnectorOffIsNotReached(t *testing.T) {
	d := dbtest.New(t)
	reached := 0
	sv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }))
	defer sv.Close()
	u, _ := url.Parse(sv.URL)
	g := &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	call := func(purpose string) error {
		resp, err := g.Client(egress.Policy{Hosts: []string{u.Hostname()}, Purpose: purpose}, 5*time.Second).Get(sv.URL)
		if err == nil {
			_ = resp.Body.Close()
		}
		return err
	}
	off(t, d, switches.Connector, "paystack")
	egress.SetStops((&switches.Watch{Pool: d.App}).Purpose)
	defer egress.SetStops(nil)
	for _, p := range []string{"connector:paystack", "connector:paystack:ingest", "picker:paystack"} {
		err := call(p)
		if effects.Classify(err) != effects.KindNotSent || !strings.Contains(err.Error(), "paused") {
			t.Errorf("%s: %v", p, err)
		}
	}
	if reached != 0 {
		t.Fatalf("it was reached %d times", reached)
	}
	for _, p := range []string{"connector:flutterwave", "oauth:paystack", "http_step", "platform_sms:termii"} {
		if err := call(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

// When the database cannot say, what it said last stands.
func TestWhatWasOffStaysOff(t *testing.T) {
	d := dbtest.New(t)
	off(t, d, switches.AI, "")
	pool := d.AppPool(t, 1)
	w := &switches.Watch{Pool: pool}
	if w.AI(context.Background()) == nil {
		t.Fatal("it is off")
	}
	pool.Close()
	w.Forget()
	if w.AI(context.Background()) == nil {
		t.Error("it came on by itself")
	}
	if (*switches.Watch)(nil).AI(context.Background()) != nil {
		t.Error("with nothing to ask, nothing is off")
	}
}
