package channelwatch_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

type watch struct {
	*testing.T
	*dbtest.DB
	rec *channelwatch.Recorder
}

func newWatch(t *testing.T) watch {
	d := dbtest.New(t)
	return watch{t, d, &channelwatch.Recorder{Pool: d.App}}
}

func (w watch) states() []channelwatch.State {
	w.Helper()
	all, err := channelwatch.States(context.Background(), w.App)
	if err != nil {
		w.Fatal(err)
	}
	return all
}

func (w watch) is(channel, want string) channelwatch.State {
	w.Helper()
	for _, s := range w.states() {
		if s.Name == channel {
			if s.State != want {
				w.Errorf("%s is %s, want %s: %+v", channel, s.State, want, s)
			}
			return s
		}
	}
	w.Errorf("%s is not known", channel)
	return channelwatch.State{}
}

// later moves everything written so far into the past.
func (w watch) later(by string) {
	w.Helper()
	if _, err := w.Admin.Exec(context.Background(), `UPDATE channel_health SET checked_at = checked_at - $1::interval, check_ok_at = check_ok_at - $1::interval,
		check_bad_since = check_bad_since - $1::interval, sent_ok_at = sent_ok_at - $1::interval, send_bad_since = send_bad_since - $1::interval, send_bad_at = send_bad_at - $1::interval`, by); err != nil {
		w.Fatal(err)
	}
}

func (w watch) alarms(want ...string) {
	w.Helper()
	got := channelwatch.Problems(w.states())
	if len(got) != len(want) {
		w.Errorf("alarms: %q, want %q", got, want)
		return
	}
	for i := range want {
		if !strings.Contains(got[i], want[i]) {
			w.Errorf("alarm %q, want it to say %q", got[i], want[i])
		}
	}
}

// WhatsApp is switched off: two checks in a row raise the alarm, one that is
// said the same way while it lasts, and it goes when WhatsApp answers.
func TestAnOutageRaisesAnAlarm(t *testing.T) {
	ctx := context.Background()
	w := newWatch(t)
	if len(w.states()) != 0 {
		t.Error("a channel nobody set up is listed")
	}
	var down error
	checks := []channelwatch.Check{{Channel: channelwatch.WhatsApp, Ask: func(context.Context) (channelwatch.Found, error) { return channelwatch.Found{}, down }}}
	w.rec.Round(ctx, checks)
	w.is(channelwatch.WhatsApp, channelwatch.OK)
	w.alarms()

	down = errors.New("whatsapp: Meta refused the access token of +2348031234567")
	w.later("2 minutes")
	w.rec.Round(ctx, checks)
	w.is(channelwatch.WhatsApp, channelwatch.Look) // one is a slip
	w.later("61 seconds")
	w.rec.Round(ctx, checks) // another scheduler's, of the same two minutes
	w.is(channelwatch.WhatsApp, channelwatch.Look)
	w.alarms()
	w.later("1 minute")
	w.rec.Round(ctx, checks)
	s := w.is(channelwatch.WhatsApp, channelwatch.Down)
	if s.Since == nil || s.OKAt == nil || !strings.Contains(s.Error, "access token") || strings.Contains(s.Error, "8031234567") {
		t.Errorf("down: %+v", s)
	}
	w.alarms("WhatsApp does not answer")
	first := channelwatch.Problems(w.states())
	w.later("5 minutes")
	w.rec.Round(ctx, checks)
	if again := channelwatch.Problems(w.states()); !slices.Equal(first, again) {
		t.Errorf("the alarm changes while it lasts: %q, %q", first, again)
	}

	down = nil
	w.rec.Round(ctx, checks)
	w.is(channelwatch.WhatsApp, channelwatch.OK)
	w.alarms()
}

// Three messages refused in a row with none taken since is an outage too,
// though the service answers; old ones say nothing of now.
func TestRefusedMessagesRaiseAnAlarm(t *testing.T) {
	ctx := context.Background()
	w := newWatch(t)
	w.rec.Checked(ctx, channelwatch.WhatsApp, channelwatch.Found{}, nil)
	refused := errors.New("whatsapp (code 131042): the account is not paid for")
	w.rec.Sent(ctx, channelwatch.WhatsApp, refused)
	w.rec.Sent(ctx, channelwatch.WhatsApp, refused)
	w.later("2 minutes")
	w.is(channelwatch.WhatsApp, channelwatch.Look)
	w.rec.Sent(ctx, channelwatch.WhatsApp, nil)
	w.is(channelwatch.WhatsApp, channelwatch.OK)
	for range 3 {
		w.rec.Sent(ctx, channelwatch.WhatsApp, refused)
	}
	w.later("2 minutes")
	if s := w.is(channelwatch.WhatsApp, channelwatch.Down); !s.Sending || !strings.Contains(s.Error, "131042") {
		t.Errorf("refusing: %+v", s)
	}
	w.alarms("WhatsApp refuses what we send")
	// One that is taken ends it at once, though another was written just now.
	w.rec.Sent(ctx, channelwatch.WhatsApp, nil)
	w.is(channelwatch.WhatsApp, channelwatch.OK)

	for range 3 {
		w.rec.Sent(ctx, channelwatch.WhatsApp, refused)
	}
	w.later("25 hours")
	w.rec.Checked(ctx, channelwatch.WhatsApp, channelwatch.Found{}, nil)
	w.is(channelwatch.WhatsApp, channelwatch.OK)

	// USSD is never asked, and judged by its callers.
	w.rec.Came(ctx, channelwatch.USSD)
	w.is(channelwatch.USSD, channelwatch.Quiet)
	for range 3 {
		w.rec.Sent(ctx, channelwatch.USSD, errors.New("busy"))
	}
	w.later("2 minutes")
	w.is(channelwatch.USSD, channelwatch.Down)

	// Nothing is written by nobody.
	var none *channelwatch.Recorder
	none.Sent(ctx, channelwatch.Email, refused)
	none.Came(ctx, channelwatch.Email)
	none.Checked(ctx, channelwatch.Email, channelwatch.Found{}, nil)
}

// What will stop a channel is told before it does, and what was known of it
// stands while it does not answer.
func TestWarnings(t *testing.T) {
	ctx := context.Background()
	w := newWatch(t)
	left := 1200.5
	low := channelwatch.Found{Balance: &left, Currency: "NGN", Low: true}
	w.rec.Checked(ctx, channelwatch.SMSTermii, low, nil)
	w.rec.Checked(ctx, channelwatch.WhatsApp, channelwatch.Found{Note: "2 message templates are not submitted to Meta"}, nil)
	if s := w.is(channelwatch.SMSTermii, channelwatch.Look); s.Bad() || !s.Warns() || *s.Balance != left || s.Currency != "NGN" {
		t.Errorf("low: %+v", s)
	}
	w.alarms("2 message templates are not submitted", "Texts by Termii is running out of money")
	w.rec.Checked(ctx, channelwatch.SMSTermii, channelwatch.Found{}, errors.New("no answer"))
	if s := w.is(channelwatch.SMSTermii, channelwatch.Look); !s.Warns() || s.Balance == nil {
		t.Errorf("a slip forgets what was known: %+v", s)
	}
}

// One no longer asked is an alarm until staff say that it was meant, or it
// is asked again.
func TestAChannelTakenOff(t *testing.T) {
	ctx := context.Background()
	w := newWatch(t)
	off := func(scope uuid.UUID, want bool) {
		t.Helper()
		var done bool
		err := db.InTenantTx(ctx, w.App, []uuid.UUID{scope}, func(tx pgx.Tx) (err error) {
			done, err = channelwatch.TakenOff(ctx, tx, channelwatch.Telegram, "operator:eng@taskiem.test", "We gave it up")
			return err
		})
		if done != want || scope == ops.PlatformChain && err != nil || scope != ops.PlatformChain && err == nil {
			t.Errorf("taken off: %v %v, want %v", done, err, want)
		}
	}
	w.rec.Checked(ctx, channelwatch.Telegram, channelwatch.Found{}, nil)
	off(ops.PlatformChain, false) // it is checked
	w.later("16 minutes")
	w.is(channelwatch.Telegram, channelwatch.Gone)
	w.alarms("Telegram is no longer set up")
	off(w.SeedTenant(t, nil).ID, false)
	off(ops.PlatformChain, true)
	if s := w.is(channelwatch.Telegram, channelwatch.Off); s.OffWhy == nil || *s.OffWhy != "We gave it up" {
		t.Errorf("off: %+v", s)
	}
	w.alarms()
	w.rec.Checked(ctx, channelwatch.Telegram, channelwatch.Found{}, nil)
	w.is(channelwatch.Telegram, channelwatch.OK)
}

// The task that asks is itself watched, and stopping writes no failure.
func TestRunBeatsAndStopsCleanly(t *testing.T) {
	w := newWatch(t)
	ctx, cancel := context.WithCancel(context.Background())
	asked := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.rec.Run(ctx, []channelwatch.Check{{Channel: channelwatch.Slack, Ask: func(ctx context.Context) (channelwatch.Found, error) {
			asked <- struct{}{}
			<-ctx.Done()
			return channelwatch.Found{}, ctx.Err()
		}}})
	}()
	<-asked
	cancel()
	<-done
	if s := w.states(); len(s) != 0 {
		t.Errorf("cut short, and written as a failure: %+v", s)
	}
	jobs, err := jobwatch.States(context.Background(), w.App)
	if err != nil || !slices.ContainsFunc(jobs, func(j jobwatch.State) bool { return j.Name == jobwatch.ChannelChecks }) {
		t.Errorf("the checks are not watched: %v %v", jobs, err)
	}
}

// The mail server's own login writes its line, and no other.
func TestTheMailServerWritesItsOwnLine(t *testing.T) {
	ctx := context.Background()
	w := newWatch(t)
	as := func(sql string) error {
		tx, err := w.Admin.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SET LOCAL ROLE taskiem_public`); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, sql); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if err := as(`SELECT taskiem_mail_in_checked(NULL)`); err != nil {
		t.Fatal(err)
	}
	w.is(channelwatch.EmailIn, channelwatch.OK)
	for _, sql := range []string{`SELECT taskiem_channel_checked('whatsapp', NULL, NULL, NULL, NULL, false)`, `SELECT taskiem_ops_channels()`, `SELECT * FROM channel_health`} {
		if as(sql) == nil {
			t.Errorf("the public login may do %s", sql)
		}
	}
}
