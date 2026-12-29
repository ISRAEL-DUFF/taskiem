// Package content is what Taskiem's staff set for everyone in the console
// (docs/operator-console.md): the texts native speakers checked, the ready
// workflows taken down, and the terms and privacy notice in force. Each
// process looks every half minute, and uses what it finds.
package content

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/templates"
)

// Every is how often a process looks.
const Every = 30 * time.Second

// Watch reads what is set. A nil one has nothing set.
type Watch struct {
	Pool *pgxpool.Pool
	Log  *slog.Logger

	mu           sync.Mutex // one Look at a time
	translations string
	set          atomic.Pointer[set]
}

type set struct {
	terms, privacy string
	checked        []lang.Checked
}

// Versions are the terms and the privacy notice in force, each by the day it
// started ("2027-01-15"); "" is none published here.
func (w *Watch) Versions() (terms, privacy string) {
	if w == nil {
		return "", ""
	}
	if s := w.set.Load(); s != nil {
		return s.terms, s.privacy
	}
	return "", ""
}

// Checked is every text native speakers checked, as it was last read.
func (w *Watch) Checked() []lang.Checked {
	if w == nil {
		return nil
	}
	if s := w.set.Load(); s != nil {
		return s.checked
	}
	return nil
}

// Look reads what is set and uses it. What stood before stands when it
// cannot.
func (w *Watch) Look(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	var translations string
	var hidden []string
	var terms, privacy *string
	if err := w.Pool.QueryRow(ctx, `SELECT translations, hidden, terms, privacy FROM taskiem_content()`).Scan(&translations, &hidden, &terms, &privacy); err != nil {
		return err
	}
	next := set{checked: w.Checked()}
	if terms != nil {
		next.terms = *terms
	}
	if privacy != nil {
		next.privacy = *privacy
	}
	templates.Hide(hidden)
	if translations != w.translations {
		rows, err := w.Pool.Query(ctx, `SELECT language, id, words, english, reviewer, checked_on FROM taskiem_translations()`)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (c lang.Checked, err error) {
			err = r.Scan(&c.Language, &c.ID, &c.Text, &c.English, &c.Reviewer, &c.On)
			return c, err
		})
		if err != nil {
			return err
		}
		if err := lang.Use(list); err != nil {
			return err
		}
		next.checked, w.translations = list, translations
	}
	w.set.Store(&next)
	return nil
}

// Run looks until ctx ends.
func (w *Watch) Run(ctx context.Context) error {
	t := time.NewTicker(Every)
	defer t.Stop()
	for {
		if err := w.Look(ctx); err != nil && ctx.Err() == nil && w.Log != nil {
			w.Log.Warn("reading what staff set for everyone; what stood before stands", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
