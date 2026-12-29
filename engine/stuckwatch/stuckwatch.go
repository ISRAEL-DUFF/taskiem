// Package stuckwatch watches work that waits and should not: orders, forms
// and emails on their way in, copies between businesses, files to delete,
// webhooks and polls that stopped, data tables and customers' own keys
// (Counts, List); how the connected services answer (Recorder, Services);
// and the keys the server itself runs on (Checked, Keys).
//
// The same records raise an alarm in Stuck work, Connected services and Home
// in the staff console, in `taskiem alarms`, in the single server's own
// check (deploy/vm/taskiem-vps) and in Prometheus's rules (engine/slo).
// What to do about each: docs/runbooks/stuck-work.md.
package stuckwatch

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/pii"
)

// The kinds of work that wait (migration 02260 says when each does).
const (
	Orders      = "orders"
	Forms       = "forms"
	Family      = "family"
	Emails      = "emails"
	Kept        = "kept"
	Unread      = "unread"
	BillCopies  = "bill_copies"
	OrderCopies = "order_copies"
	Refunds     = "refunds"
	FormFiles   = "form_files"
	Webhooks    = "webhooks"
	Polls       = "polls"
	Tables      = "tables"
	TableKeys   = "table_keys"
	OwnKeys     = "own_keys"
)

// How loud a kind is.
const (
	Page   = "page"   // a customer waits: it wakes someone
	Ticket = "ticket" // someone is told
	None   = "none"   // often the business's own: a page shows it, and no alarm
)

// Kind is one kind of work that waits.
type Kind struct {
	Name string
	// What waits, in words that follow a number.
	One, More string
	Alarm     string
	// Queue is that trying again only takes the wait off.
	Queue bool
	// Again is that staff can have it tried again.
	Again bool
}

// Kinds are all of them, the worst first.
var Kinds = []Kind{
	{Orders, "order not taken in", "orders not taken in", Page, true, true},
	{Forms, "form not taken in", "forms not taken in", Page, true, true},
	{Refunds, "refund not sent back to a linked business", "refunds not sent back to linked businesses", Ticket, true, true},
	{Unread, "message to a business that could not be read", "messages to businesses that could not be read", Ticket, false, false},
	{Family, "request from a family not taken in", "requests from families not taken in", Ticket, true, true},
	{Emails, "email to a business not taken in", "emails to businesses not taken in", Ticket, true, true},
	{Kept, "form begun and not finished, not written down", "forms begun and not finished, not written down", Ticket, true, true},
	{BillCopies, "bill not copied to the business that owes it", "bills not copied to the businesses that owe them", Ticket, true, true},
	{OrderCopies, "order not copied between two businesses", "orders not copied between businesses", Ticket, true, true},
	{FormFiles, "file of a deleted form not deleted", "files of deleted forms not deleted", Ticket, true, true},
	{TableKeys, "data table key not renewed", "data table keys not renewed", Ticket, false, true},
	{Tables, "data table not set up", "data tables not set up", None, false, true},
	{Webhooks, "webhook that is lost or refused", "webhooks that are lost or refused", None, false, true},
	{Polls, "service that cannot be asked for news", "services that cannot be asked for news", None, false, false},
	{OwnKeys, "business whose own key does not work", "businesses whose own key does not work", None, false, true},
}

// Find is the kind of a name.
func Find(name string) (Kind, bool) {
	i := slices.IndexFunc(Kinds, func(k Kind) bool { return k.Name == name })
	if i < 0 {
		return Kind{}, false
	}
	return Kinds[i], true
}

// Count is how much of one kind waits.
type Count struct {
	Kind
	N, Businesses int64
	Oldest        *time.Time
	Newest        *time.Time // the last that began to wait
}

// Counts are every kind, those of which nothing waits too.
func Counts(ctx context.Context, pool *pgxpool.Pool) ([]Count, error) {
	rows, err := pool.Query(ctx, `SELECT kind, n, businesses, oldest, newest FROM taskiem_stuck_counts()`)
	if err != nil {
		return nil, err
	}
	by := map[string]Count{}
	var name string
	var c Count
	if _, err := pgx.ForEachRow(rows, []any{&name, &c.N, &c.Businesses, &c.Oldest, &c.Newest}, func() error {
		by[name] = c
		return nil
	}); err != nil {
		return nil, err
	}
	out := make([]Count, 0, len(Kinds))
	for _, k := range Kinds {
		c := by[k.Name]
		c.Kind = k
		out = append(out, c)
	}
	return out, nil
}

var lagos = time.FixedZone("WAT", 3600)

// Problems says each kind that raises an alarm, in a line that stays the
// same while nothing new waits: the day of the last one is in it, so that
// one which fails for good does not hide those that come after it.
func Problems(counts []Count) []string {
	var out []string
	for _, c := range counts {
		if c.N > 0 && c.Alarm != None {
			last := ""
			if c.Newest != nil {
				last = ", the last since " + c.Newest.In(lagos).Format("2 January")
			}
			out = append(out, "stuck: "+c.More+last+": open Stuck work in the staff console")
		}
	}
	return out
}

// Item is what waits of one kind in one business.
type Item struct {
	Kind     string
	Tenant   uuid.UUID
	Business *string // nil: a person's own space
	N        int64
	Oldest   *time.Time
	// Whats are the services, or the kinds of thing, it is.
	Whats []string
	// Error is the last thing said of it. It may name a business's own
	// things: staff see its kind alone.
	Error *string
}

// List is whose they are, of one kind or ("") of all, for staff.
func List(ctx context.Context, tx pgx.Tx, kind string) ([]Item, error) {
	rows, err := tx.Query(ctx, `SELECT kind, tenant_id, business, n, oldest, whats, error FROM taskiem_ops_stuck($1)`, kind)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
}

// Dropped writes down that something sent to a business could not be read,
// and was dropped: trying again cannot open it. The kind is an inbox's
// (Orders, Forms, Family, Emails, Kept).
func Dropped(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, kind string, tenant uuid.UUID) {
	if _, err := pool.Exec(ctx, `SELECT taskiem_inbox_dropped($1, $2)`, kind, tenant); err != nil && log != nil {
		log.Error("something dropped could not be written down", "kind", kind, "tenant", tenant, "err", err)
	}
}

// Words is an error as it is kept: no one's number or address.
func Words(err error) string {
	w := pii.Redact(strings.ToValidUTF8(strings.ReplaceAll(err.Error(), "\x00", ""), ""))
	if r := []rune(w); len(r) > 300 {
		w = string(r[:300])
	}
	return w
}
