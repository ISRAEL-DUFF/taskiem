package api

// What people ask of Taskiem about their own data by writing to it
// (docs/runbooks/data-requests.md; migration 01905): a log of the requests
// with the day each is due (30 days, as /privacy promises), and deleting an
// account for its person, who cannot sign in to do it (/delete-account
// promises that). `taskiem people` runs these.
//
// Deleting cannot be undone, and an email's sender or a caller's number is
// easily faked. So it takes a request in the log, and two steps: the
// account's own phone and email are written to first, then nothing happens
// for three days; an account used meanwhile is not deleted (its owner is
// there, and can say so or delete it themselves). What stops a person from
// deleting their own account stops this too: money in their wallet, a
// business they are in.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	phonenum "github.com/israel-duff/taskiem/engine/phone"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// DataRequestKinds are the kinds of request, each with what is asked.
var DataRequestKinds = map[string]string{
	"delete":  "delete the account",
	"copy":    "see what we keep, or have a copy",
	"correct": "correct something",
	"object":  "object to a use, or limit it",
	"other":   "something else",
}

const (
	// deleteWait is how long an account waits after its owner was written to.
	deleteWait = 72 * time.Hour
	// dataRequestSoon is how many days before a request is due it is said.
	dataRequestSoon = 7
)

// DataRequest is one request in the log.
type DataRequest struct {
	ID         int64
	Kind       string
	Contact    string // masked once closed
	Note       string
	ReceivedOn time.Time
	DueOn      time.Time
	// The account to be deleted, once its owner was written to.
	Person   *uuid.UUID
	WarnedAt *time.Time

	ClosedAt    *time.Time
	ClosedBy    *string
	Outcome     *string // done, refused
	ClosingNote *string
}

// refusal is why something was not done, in words for whoever asked: the
// console says it as it is, and says nothing of any other error.
type refusal string

func (e refusal) Error() string        { return string(e) }
func (e refusal) Is(target error) bool { return target == errConflict }

func refuse(format string, a ...any) error { return refusal(fmt.Sprintf(format, a...)) }

func platformTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	return db.InTenantTx(ctx, pool, []uuid.UUID{ops.PlatformChain}, fn)
}

func aNote(s, what string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > 1000 {
		return "", refuse("say %s, in at most 1000 characters", what)
	}
	return s, nil
}

// dayInLagos is the calendar day of t in Lagos, as the database's dates are
// read (midnight UTC).
func dayInLagos(t time.Time) time.Time {
	y, m, d := t.In(lagos()).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// maskFrom hides where a request came from: an email, or a number.
func maskFrom(c string) string {
	if strings.Contains(c, "@") {
		return maskEmail(c)
	}
	if n, err := phonenum.Normalise(c); err == nil {
		return whatsapp.MaskNumber(n)
	}
	return "•••"
}

// AddDataRequest puts a request in the log, received on a day (zero: today).
func AddDataRequest(ctx context.Context, pool *pgxpool.Pool, kind, contact, note string, received time.Time, by string) (id int64, due time.Time, err error) {
	if DataRequestKinds[kind] == "" {
		return 0, due, refuse("%q is not a kind of request", kind)
	}
	contact = strings.TrimSpace(contact)
	if n, err := phonenum.Normalise(contact); err == nil {
		contact = n
	} else if !strings.Contains(contact, "@") || len(contact) > 200 {
		return 0, due, refuse("%q is not a phone number or an email: say where they wrote from, to answer them", contact)
	}
	if note, err = aNote(note, "what they ask"); err != nil {
		return 0, due, err
	}
	today := dayInLagos(time.Now())
	if received.IsZero() {
		received = today
	}
	if received.After(today) || received.Before(today.AddDate(-1, 0, 0)) {
		return 0, due, refuse("the day it was received is today or a day in the last year")
	}
	err = platformTx(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id, due_on FROM taskiem_ops_data_request_add($1, $2, $3, $4::date, $5)`, kind, contact, note, received, by).Scan(&id, &due); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "data_request.add", fmt.Sprint(id), map[string]any{"kind": kind, "from": maskFrom(contact), "due": due.Format(time.DateOnly)})
	})
	return id, due, err
}

// DataRequests lists the open requests, the first due first; with all,
// the closed ones after them.
func DataRequests(ctx context.Context, pool *pgxpool.Pool, all bool) (out []DataRequest, err error) {
	err = platformTx(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, kind, contact, note, received_on, due_on, person_id, warned_at, closed_at, closed_by, outcome, closing_note
			FROM taskiem_ops_data_requests($1)`, all)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[DataRequest])
		return err
	})
	return out, err
}

// ErrNoDataRequest is a request that is not in the log, or closed.
var ErrNoDataRequest = refuse("no open request with that number")

// CloseDataRequest records how a request was answered.
func CloseDataRequest(ctx context.Context, pool *pgxpool.Pool, id int64, outcome, note, by string) error {
	if outcome != "done" && outcome != "refused" {
		return refuse("a request is closed as done or refused")
	}
	note, err := aNote(note, "how it was answered")
	if err != nil {
		return err
	}
	d, err := openDataRequest(ctx, pool, id)
	if err != nil {
		return err
	}
	return platformTx(ctx, pool, func(tx pgx.Tx) error {
		return closeDataRequestTx(ctx, tx, d, outcome, note, by)
	})
}

func closeDataRequestTx(ctx context.Context, tx pgx.Tx, d *DataRequest, outcome, note, by string) error {
	var closed bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_data_request_close($1, $2, $3, $4, $5)`, d.ID, outcome, note, maskFrom(d.Contact), by).Scan(&closed); err != nil {
		return err
	}
	if !closed {
		return ErrNoDataRequest
	}
	return ops.AuditTx(ctx, tx, by, "data_request.close", fmt.Sprint(d.ID), map[string]any{"kind": d.Kind, "outcome": outcome, "note": note})
}

func openDataRequest(ctx context.Context, pool *pgxpool.Pool, id int64) (*DataRequest, error) {
	list, err := DataRequests(ctx, pool, false)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, ErrNoDataRequest
}

// DataRequestProblems is a line when requests are late or due within a
// week, for the server's own check (taskiem alarms check); none otherwise.
// It names no one.
func DataRequestProblems(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	var due, late int
	var first *time.Time
	if err := pool.QueryRow(ctx, `SELECT due, late, first_due FROM taskiem_ops_data_requests_due($1::date, $2)`, dayInLagos(time.Now()), dataRequestSoon).Scan(&due, &late, &first); err != nil {
		return nil, err
	}
	if due == 0 {
		return nil, nil
	}
	line := "data requests: 1 to answer"
	if due > 1 {
		line = fmt.Sprintf("data requests: %d to answer", due)
	}
	line += ", the first by " + first.Format("2 January")
	if late > 0 {
		line += fmt.Sprintf(" (%d LATE)", late)
	}
	return []string{line + ": open Data requests in the staff console"}, nil
}

// --- deleting an account for its person ---

// Account is what staff see of an account before deleting it: enough to be
// sure whose it is, and nothing of what is in it.
type Account struct {
	Person         uuid.UUID
	Status         string // active, disabled, deleted
	Number         *string
	Email          string // empty without one
	EmailConfirmed bool
	CreatedAt      time.Time
	LastUsedAt     time.Time
	Businesses     []string
	Owns           bool
	Lawful         bool
	// Stops is why it cannot be deleted now, each in words; none when it can.
	Stops []string `db:"-"`
}

// FindAccount is the account with a phone number, an email or an id, and
// what stops it from being deleted. That staff looked is recorded, as
// /privacy promises.
func (s *Server) FindAccount(ctx context.Context, who, by string) (*Account, error) {
	a, err := s.accountFor(ctx, who)
	if err != nil {
		return nil, err
	}
	return a, platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return ops.AuditTx(ctx, tx, by, "account.look", a.Person.String(), nil)
	})
}

func (s *Server) accountFor(ctx context.Context, who string) (*Account, error) {
	who = strings.TrimSpace(who)
	var number, email *string
	var id *uuid.UUID
	if u, err := uuid.Parse(who); err == nil {
		id = &u
	} else if strings.Contains(who, "@") {
		email = &who
	} else if n, err := phonenum.Normalise(who); err == nil {
		number = &n
	} else {
		return nil, refuse("%q is not a phone number, an email or an account's id", who)
	}
	var a *Account
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT person_id, status, number, email, email_confirmed, created_at, last_used_at, businesses, owns, lawful
			FROM taskiem_ops_account($1, $2, $3)`, number, email, id)
		if err != nil {
			return err
		}
		a, err = pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByPos[Account])
		return err
	}); errors.Is(err, pgx.ErrNoRows) {
		return nil, refuse("%s is on no account", who)
	} else if err != nil {
		return nil, err
	}
	if strings.HasSuffix(a.Email, ".taskiem.invalid") {
		a.Email, a.EmailConfirmed = "", false
	}
	if a.Status != "active" {
		a.Stops = append(a.Stops, "The account is "+a.Status+".")
		return a, nil
	}
	var locked bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_account_locked($1)`, a.Person).Scan(&locked); err != nil {
		return nil, err
	}
	if locked {
		a.Stops = append(a.Stops, "The account is locked, as it may be in someone else's hands: unlock or recover it first.")
	}
	if len(a.Businesses) > 0 {
		words := "They are part of a business (" + strings.Join(a.Businesses, ", ") + "): its owner removes them first."
		if a.Owns {
			words = "They own a business (" + strings.Join(a.Businesses, ", ") + "): they close it, or make someone else its owner, first."
		}
		a.Stops = append(a.Stops, words)
	}
	code, _, err := s.walletHolds(ctx, a.Person)
	if err != nil {
		return nil, err
	}
	switch code {
	case "":
	case "wallet_sending":
		a.Stops = append(a.Stops, "A withdrawal from their wallet has not ended: wait for it, or have it settled on Money alarms if it is stuck.")
	case "wallet_unknown":
		a.Stops = append(a.Stops, "iswallet could not say what their wallet holds: try again later.")
	default:
		a.Stops = append(a.Stops, "Their wallet holds money, or some is on its way in: they withdraw it first.")
	}
	if a.Lawful {
		a.Stops = append(a.Stops, "An authority's request about this account is open (docs/runbooks/lawful-requests.md): ask the founders and counsel.")
	}
	return a, nil
}

func (a *Account) stopped() error {
	if len(a.Stops) == 0 {
		return nil
	}
	return refuse("the account cannot be deleted now. %s", strings.Join(a.Stops, " "))
}

// WarnDeletion writes to an account's own phone and email that it will be
// deleted, for a request in the log, and begins the wait. It answers where
// it wrote, masked, and when the account may be deleted.
func (s *Server) WarnDeletion(ctx context.Context, who string, request int64, by string) (sent []string, from time.Time, err error) {
	d, err := openDataRequest(ctx, s.Store.Pool, request)
	if err != nil {
		return nil, from, err
	}
	if d.Kind != "delete" {
		return nil, from, refuse("that request is not to delete an account")
	}
	a, err := s.accountFor(ctx, who)
	if err != nil {
		return nil, from, err
	}
	if err := a.stopped(); err != nil {
		return nil, from, err
	}
	from = time.Now().Add(deleteWait)
	// A minute over, so that the time said is never before the wait's end.
	day := from.Add(time.Minute).In(lagos()).Format("2 January, 3:04 PM")
	var failed []error
	if a.Number != nil && s.CodeSMS != nil {
		text := "Taskiem: we were asked to delete your account, and will after " + day + ". It cannot be undone. Not you? Sign in to Taskiem before then and it stays."
		if err := s.CodeSMS.SendCode(ctx, *a.Number, text); err != nil {
			failed = append(failed, fmt.Errorf("the SMS was not sent: %w", err))
		} else {
			sent = append(sent, whatsapp.MaskNumber(*a.Number))
		}
	}
	if a.Email != "" && s.mailOn() {
		body := "Someone wrote to us and asked us to delete your Taskiem account.\n\n" +
			"If it was you, there is nothing more to do: we delete it after " + day + " (Lagos time). It cannot be undone.\n\n" +
			"If it was not you, sign in to Taskiem before then, and it stays: " + strings.TrimRight(s.PublicURL, "/") + "/login"
		if s.SupportEmail != "" {
			body += "\n\nYou can also write to us at " + s.SupportEmail + "."
		}
		if err := s.sendMail(ctx, a.Email, "Your Taskiem account will be deleted", body); err != nil {
			failed = append(failed, fmt.Errorf("the email was not sent: %w", err))
		} else {
			sent = append(sent, maskEmail(a.Email))
		}
	}
	if len(sent) == 0 {
		return nil, from, errors.Join(append([]error{refuse("nobody could be written to on that account, so the wait has not begun")}, failed...)...)
	}
	s.tellYou(ctx, a.Person, "Your Taskiem account will be deleted", "We were asked to, and will after "+day+". Open Taskiem before then if it was not you, and it stays.", "/you/settings", "account-delete")
	err = platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_data_request_warned($1, $2)`, request, a.Person).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return ErrNoDataRequest
		}
		return ops.AuditTx(ctx, tx, by, "data_request.warn", fmt.Sprint(request), map[string]any{"person": a.Person.String(), "sent_to": sent})
	})
	return sent, from, err
}

// deletionHolds are why an account waits (taskiem_ops_data_request_hold).
var deletionHolds = map[string]string{
	"closed":     "the request is closed, or not to delete an account",
	"not_warned": "its owner was not written to for this request: write to them first",
	"waiting":    "its owner was written to less than three days ago",
	"lawful":     "an authority's request about this account is open (docs/runbooks/lawful-requests.md): ask the founders and counsel",
	"used":       "it was used since its owner was written to: they can delete it themselves, in Settings",
}

// DeleteAccountFor deletes an account for its person, for a request in the
// log, which it closes. With though, one used since the warning is deleted
// all the same: only where the person proved it is theirs, and someone
// else uses it.
func (s *Server) DeleteAccountFor(ctx context.Context, who string, request int64, note, by string, though bool) error {
	note, err := aNote(note, "how you made sure it is them")
	if err != nil {
		return err
	}
	d, err := openDataRequest(ctx, s.Store.Pool, request)
	if err != nil {
		return err
	}
	a, err := s.accountFor(ctx, who)
	if err != nil {
		return err
	}
	if err := a.stopped(); err != nil {
		return err
	}
	return platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		return s.deleteAccountForTx(ctx, tx, a, d, note, by, though)
	})
}

// deleteAccountForTx is DeleteAccountFor in a transaction of the platform's
// chain, for an account that nothing stops. It leaves that chain in scope.
func (s *Server) deleteAccountForTx(ctx context.Context, tx pgx.Tx, a *Account, d *DataRequest, note, by string, though bool) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.person_scope', $1, true)`, a.Person.String()); err != nil {
		return err
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1 FOR UPDATE`, a.Person).Scan(&status); err != nil {
		return err
	}
	if status != "active" {
		return refuse("the account is not active")
	}
	if err := deletionHeldTx(ctx, tx, d.ID, a.Person, though); err != nil {
		return err
	}
	if _, err := s.deletePersonTx(ctx, tx, a.Person, "asked", ""); err != nil {
		return err
	}
	return closeDataRequestTx(ctx, tx, d, "done", note, by)
}

// deletionHeldTx refuses, saying why, to delete an account for a request
// yet.
func deletionHeldTx(ctx context.Context, tx pgx.Tx, request int64, person uuid.UUID, though bool) error {
	var hold string
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_data_request_hold($1, $2, $3::interval)`, request, person, deleteWait.String()).Scan(&hold); err != nil {
		return err
	}
	if hold != "" && (hold != "used" || !though) {
		return refuse("not deleted: %s", deletionHolds[hold])
	}
	return nil
}
