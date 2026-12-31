// Package channelwatch watches the services that carry Taskiem's messages:
// WhatsApp, texts, email, Telegram, Slack, email in and USSD. Each is asked
// every two minutes whether it answers (Run), and real messages say whether
// they go through (Recorder), so that an outage raises an alarm before
// anyone reports it (docs/runbooks/message-channels.md).
//
// The same records raise it in Message channels and Home in the staff
// console, in `taskiem alarms`, in the single server's own check
// (deploy/vm/taskiem-vps) and in Prometheus's rules (engine/slo).
package channelwatch

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/pii"
)

// The channels.
const (
	WhatsApp      = "whatsapp"
	SMSTermii     = "sms_termii"
	SMSAfricas    = "sms_africastalking"
	Email         = "email"
	Telegram      = "telegram"
	Slack         = "slack"
	EmailIn       = "email_in"
	USSD          = "ussd"
	checkEvery    = 2 * time.Minute
	checkTimeout  = 25 * time.Second
	writeOKEvery  = 30 * time.Second
	recordTimeout = 3 * time.Second
)

// A channel is down when it did not answer twice in a row, or refused three
// messages in a row and has taken none since; one of either is a slip.
const (
	badChecks = 2
	badSends  = 3
	badFor    = time.Minute
	// GoneAfter is how long without being asked means that it is no longer
	// set up on the server.
	GoneAfter = 15 * time.Minute
	// sendsStand is how long refused messages say anything of now.
	sendsStand = 24 * time.Hour
)

// Channel is one service that carries messages.
type Channel struct {
	Name  string
	Label string
	// Main is that sign-in codes or most messages go by it: an outage wakes
	// someone.
	Main bool
}

// Channels are all of them. One that is not set up is not known, and raises
// nothing.
var Channels = []Channel{
	{WhatsApp, "WhatsApp", true},
	{SMSTermii, "Texts by Termii", true},
	{SMSAfricas, "Texts by Africa's Talking", true},
	{Email, "Email", true},
	{Telegram, "Telegram", false},
	{Slack, "Slack", false},
	{EmailIn, "Email in", false},
	{USSD, "USSD", false},
}

// Find is the channel of a name.
func Find(name string) (Channel, bool) {
	i := slices.IndexFunc(Channels, func(c Channel) bool { return c.Name == name })
	if i < 0 {
		return Channel{}, false
	}
	return Channels[i], true
}

// How a channel is.
const (
	OK    = "ok"
	Look  = "look"  // it works, and something is to be looked at
	Down  = "down"  // it does not answer, or messages do not go through
	Gone  = "gone"  // no longer asked: taken off the server, or out of its settings
	Off   = "off"   // gone, and staff said that is meant
	Quiet = "quiet" // never asked, and nothing went wrong (USSD: callers come to us)
)

// State is how a channel is now.
type State struct {
	Channel
	State string
	// Since is when what is wrong began, by our clock.
	Since *time.Time
	// Sending is that it answers, but refuses messages.
	Sending bool
	// Error is what it answered, kept without anyone's number or address.
	Error                           string
	Note                            string
	Balance                         *float64
	Currency                        string
	BalanceLow                      bool
	CheckedAt, OKAt, SentAt, CameAt *time.Time
	OffAt                           *time.Time
	OffBy, OffWhy                   *string
}

type row struct {
	Channel       string
	At            time.Time
	CheckedAt     *time.Time
	CheckOKAt     *time.Time
	CheckFails    int
	CheckBad      *time.Time
	CheckError    *string
	Note          *string
	Balance       *float64
	Currency      *string
	BalanceLow    bool
	SentOKAt      *time.Time
	SendFails     int
	SendBad       *time.Time
	SendBadAt     *time.Time
	SendError     *string
	CameAt        *time.Time
	OffAt         *time.Time
	OffBy, OffWhy *string
}

// States is every channel set up here, in the order of Channels.
func States(ctx context.Context, pool *pgxpool.Pool) ([]State, error) {
	rows, err := pool.Query(ctx, `SELECT channel, at, checked_at, check_ok_at, check_fails, check_bad_since, check_error, note, balance, currency, balance_low,
		sent_ok_at, send_fails, send_bad_since, send_bad_at, send_error, came_at, off_at, off_by, off_why FROM taskiem_ops_channels()`)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return nil, err
	}
	out := []State{}
	for _, c := range Channels {
		for _, r := range list {
			if r.Channel == c.Name {
				out = append(out, r.state(c))
			}
		}
	}
	return out, nil
}

func (r row) state(c Channel) State {
	s := State{Channel: c, State: OK, Note: str(r.Note), Balance: r.Balance, Currency: str(r.Currency), BalanceLow: r.BalanceLow,
		CheckedAt: r.CheckedAt, OKAt: r.CheckOKAt, SentAt: r.SentOKAt, CameAt: r.CameAt, OffAt: r.OffAt, OffBy: r.OffBy, OffWhy: r.OffWhy}
	past := func(t *time.Time, d time.Duration) bool { return t != nil && r.At.Sub(*t) >= d }
	refused := r.SendFails > 0 && !past(r.SendBadAt, sendsStand)
	switch {
	case r.OffAt != nil:
		s.State = Off
	case past(r.CheckedAt, GoneAfter):
		s.State, s.Since, s.Error = Gone, r.CheckedAt, str(r.CheckError)
	case r.CheckFails >= badChecks && past(r.CheckBad, badFor):
		s.State, s.Since, s.Error = Down, r.CheckBad, str(r.CheckError)
	case refused && r.SendFails >= badSends && past(r.SendBad, badFor):
		s.State, s.Since, s.Error, s.Sending = Down, r.SendBad, str(r.SendError), true
	case r.CheckFails > 0:
		s.State, s.Since, s.Error = Look, r.CheckBad, str(r.CheckError)
	case refused:
		s.State, s.Since, s.Error, s.Sending = Look, r.SendBad, str(r.SendError), true
	case s.Note != "" || s.BalanceLow:
		s.State = Look
	case r.CheckedAt == nil:
		s.State = Quiet
	}
	return s
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Bad is that a person must act now.
func (s State) Bad() bool { return s.State == Down || s.State == Gone }

// Warns is that a person must act before it goes wrong: a slip is not that.
func (s State) Warns() bool { return !s.Bad() && s.State != Off && (s.Note != "" || s.BalanceLow) }

// Problems says each in a line that stays the same while it lasts.
func Problems(states []State) []string {
	const open = ": open Message channels in the staff console"
	var out []string
	for _, s := range states {
		switch {
		case s.State == Gone:
			out = append(out, "messages: "+s.Label+" is no longer set up on the server, or is not checked"+open)
		case s.Bad() && s.Sending:
			out = append(out, "messages: "+s.Label+" refuses what we send"+open)
		case s.Bad():
			out = append(out, "messages: "+s.Label+" does not answer"+open)
		case s.Warns() && s.BalanceLow:
			out = append(out, "messages: "+s.Label+" is running out of money"+open)
		case s.Warns():
			out = append(out, "messages: "+s.Label+": "+s.Note+open)
		}
	}
	return out
}

// TakenOff marks a channel that is gone as taken off on purpose; false when
// it is not gone.
func TakenOff(ctx context.Context, tx pgx.Tx, channel, by, why string) (bool, error) {
	var done bool
	err := tx.QueryRow(ctx, `SELECT taskiem_ops_channel_off($1, make_interval(secs => $2), $3, $4)`, channel, GoneAfter.Seconds(), by, why).Scan(&done)
	return done, err
}

// Recorder writes down what is seen of the channels. A nil one writes
// nothing.
type Recorder struct {
	Pool *pgxpool.Pool
	Log  *slog.Logger

	mu   sync.Mutex
	last map[string]time.Time // when "it works" was last written, by what
}

// recently is whether what was written within d, and marks it as written
// now otherwise.
func (r *Recorder) recently(what string, d time.Duration) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.last == nil {
		r.last = map[string]time.Time{}
	}
	if time.Since(r.last[what]) < d {
		return true
	}
	r.last[what] = time.Now()
	return false
}

func (r *Recorder) forget(what string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.last, what)
}

func (r *Recorder) write(ctx context.Context, sql string, args ...any) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if _, err := r.Pool.Exec(ctx, sql, args...); err != nil {
		if r.Log != nil {
			r.Log.Warn("message channels: writing down how one is", "err", err)
		}
		return false
	}
	return true
}

// Sent says that a real message went through (fault nil), or that the
// channel refused it for a reason of its own: never for the person's, whose
// number is wrong or who blocked us.
func (r *Recorder) Sent(ctx context.Context, channel string, fault error) {
	if r == nil {
		return
	}
	if fault == nil {
		if !r.recently("sent/"+channel, writeOKEvery) && !r.write(ctx, `SELECT taskiem_channel_sent($1, NULL)`, channel) {
			r.forget("sent/" + channel)
		}
		return
	}
	// The next one that works is written at once.
	r.forget("sent/" + channel)
	r.write(ctx, `SELECT taskiem_channel_sent($1, $2)`, channel, words(fault))
}

// Came says that something came in.
func (r *Recorder) Came(ctx context.Context, channel string) {
	if r != nil && !r.recently("came/"+channel, writeOKEvery) && !r.write(ctx, `SELECT taskiem_channel_came($1)`, channel) {
		r.forget("came/" + channel)
	}
}

// Found is what a channel that answers says of itself.
type Found struct {
	// Note is what is to be looked at, in words that stay the same.
	Note     string
	Balance  *float64
	Currency string
	Low      bool
}

// Checked says what asking a channel came to.
func (r *Recorder) Checked(ctx context.Context, channel string, f Found, failed error) {
	if r == nil {
		return
	}
	var why, note, currency *string
	if failed != nil {
		w := words(failed)
		why = &w
	}
	if f.Note != "" {
		note = &f.Note
	}
	if f.Currency != "" {
		currency = &f.Currency
	}
	r.write(ctx, `SELECT taskiem_channel_checked($1, $2, $3, $4, $5, $6)`, channel, why, note, f.Balance, currency, f.Low)
}

// words is an error as staff read it: no one's number or address.
func words(err error) string {
	w := pii.Redact(strings.ToValidUTF8(strings.ReplaceAll(err.Error(), "\x00", ""), ""))
	if r := []rune(w); len(r) > 300 {
		w = string(r[:300])
	}
	return w
}

// Check asks one channel whether it answers, sending nothing to anyone.
type Check struct {
	Channel string
	Ask     func(ctx context.Context) (Found, error)
}

// Round asks every channel once, all at the same time.
func (r *Recorder) Round(ctx context.Context, checks []Check) {
	var wg sync.WaitGroup
	for _, c := range checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cctx, cancel := context.WithTimeout(ctx, checkTimeout)
			defer cancel()
			f, err := c.Ask(cctx)
			if ctx.Err() == nil { // else stopping: cut short, not refused
				r.Checked(ctx, c.Channel, f, err)
			}
		}()
	}
	wg.Wait()
}

// Run asks at start and every two minutes until ctx ends.
func (r *Recorder) Run(ctx context.Context, checks []Check) {
	jobwatch.Began(ctx, r.Pool, r.Log, jobwatch.ChannelChecks)
	for {
		r.Round(ctx, checks)
		jobwatch.Beat(ctx, r.Pool, r.Log, jobwatch.ChannelChecks)
		select {
		case <-ctx.Done():
			return
		case <-time.After(checkEvery):
		}
	}
}
