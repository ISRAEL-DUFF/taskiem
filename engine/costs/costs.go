// Package costs counts what Taskiem itself pays others for: calls to AI
// models, voice notes put into words, texts, and WhatsApp templates from its
// own number. It counts where each call leaves (WatchAI, WatchSpeech,
// Recorder.Text, Recorder.Template), so nothing is missed whichever part of
// Taskiem asked, and works out what a month came to at the prices staff give
// in the console (Prices). What it says is an estimate, never a bill.
//
// It keeps no business, no number and nothing that was said: a day, a model
// or provider, and a country's calling code.
package costs

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The kinds of thing paid for.
const (
	AI       = "ai"
	Speech   = "speech"
	SMS      = "sms"
	WhatsApp = "whatsapp"
	Telegram = "telegram" // free: counted for sign-in codes alone
)

const (
	flushAfter   = 20 * time.Second
	writeTimeout = 5 * time.Second
)

// Used is how much of something was used.
type Used struct {
	Done, Failed int64
	// Units are tokens in, seconds, parts of texts, or templates; Output is
	// tokens out.
	Units, Output, CacheWrite, CacheRead int64
}

func (u Used) add(o Used) Used {
	return Used{u.Done + o.Done, u.Failed + o.Failed, u.Units + o.Units, u.Output + o.Output, u.CacheWrite + o.CacheWrite, u.CacheRead + o.CacheRead}
}

// Tokens is every token of a model's.
func (u Used) Tokens() int64 { return u.Units + u.Output + u.CacheWrite + u.CacheRead }

type thing struct{ kind, item, use, country string }

// Recorder counts, and writes down every few seconds while there is
// anything to. A nil one counts nothing.
type Recorder struct {
	Pool *pgxpool.Pool
	Log  *slog.Logger
	// Off is an error while staff have AI switched off: nothing is then
	// asked of a model, nor any voice note put into words. Nil never is.
	Off func(ctx context.Context) error

	mu  sync.Mutex
	got map[thing]Used
}

func (r *Recorder) count(kind, item, use, country string, u Used) {
	if r == nil || r.Pool == nil || item == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.got == nil {
		r.got = map[thing]Used{}
		time.AfterFunc(flushAfter, r.Flush)
	}
	k := thing{kind, item, use, country}
	r.got[k] = r.got[k].add(u)
}

// Flush writes down what was counted. What cannot be written is kept for the
// next time.
func (r *Recorder) Flush() {
	if r == nil {
		return
	}
	r.mu.Lock()
	got := r.got
	r.got = nil
	r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	for k, u := range got {
		if _, err := r.Pool.Exec(ctx, `SELECT taskiem_used($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, k.kind, k.item, k.use, k.country,
			u.Done, u.Failed, u.Units, u.Output, u.CacheWrite, u.CacheRead); err != nil {
			if r.Log != nil {
				r.Log.Warn("costs: writing down what was used", "err", err)
			}
			r.count(k.kind, k.item, k.use, k.country, u)
		}
	}
}

func (r *Recorder) off(ctx context.Context) error {
	if r.Off == nil {
		return nil
	}
	return r.Off(ctx)
}

func tried(err error, u Used) Used {
	if err != nil {
		return Used{Failed: 1}
	}
	u.Done = 1
	return u
}

type codeKey struct{}

// ForCode says that what is sent with ctx is a sign-in code of Taskiem's.
func ForCode(ctx context.Context) context.Context { return context.WithValue(ctx, codeKey{}, true) }

func use(ctx context.Context) string {
	if ctx.Value(codeKey{}) != nil {
		return "code"
	}
	return ""
}

// Text counts one text to a number, in parts, by its provider.
func (r *Recorder) Text(ctx context.Context, provider, number string, parts int, err error) {
	r.count(SMS, provider, use(ctx), CallingCode(number), tried(err, Used{Units: int64(parts)}))
}

// Template counts one WhatsApp template from Taskiem's own number, by its
// category; code is that it is a sign-in code.
func (r *Recorder) Template(category, number string, code bool, err error) {
	u := ""
	if code {
		u = "code"
	}
	r.count(WhatsApp, category, u, CallingCode(number), tried(err, Used{Units: 1}))
}

// TelegramCode counts one sign-in code sent on Telegram, which is free.
func (r *Recorder) TelegramCode(err error) {
	r.count(Telegram, "message", "code", "", tried(err, Used{Units: 1}))
}
