package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/egress"
)

const peopleUsage = `usage:
  taskiem people requests [--all]
      what people asked about their data, the first due first; each is answered within 30 days
  taskiem people requests add delete|copy|correct|object|other --from PHONE|EMAIL --note WHAT [--received YYYY-MM-DD]
      write one down (received today, unless you say)
  taskiem people requests close N --done|--refused --note HOW
      it was answered: say how
  taskiem people find PHONE|EMAIL|ID
      an account, and what stops it from being deleted; changes nothing
  taskiem people warn PHONE|EMAIL|ID --request N
      write to the account's own phone and email that it will be deleted, and begin the three days' wait
  taskiem people delete PHONE|EMAIL|ID --request N --note HOW [--though-used]
      delete it, for good, after the wait, and close the request: say how you made sure of the person.
      --though-used is only for an account someone else uses, once its person proved it is theirs
  taskiem people keep-number PHONE --note WHY
      the number is still its owner's (support made sure of the person): they are not asked
      "Is this a new number for you?" and sign in with a code (docs/runbooks/reissued-numbers.md)
Each is recorded in the platform's audit chain. See docs/runbooks/data-requests.md`

// peopleOps is what the command needs of the server.
type peopleOps interface {
	FindAccount(ctx context.Context, who, by string) (*api.Account, error)
	WarnDeletion(ctx context.Context, who string, request int64, by string) ([]string, time.Time, error)
	DeleteAccountFor(ctx context.Context, who string, request int64, note, by string, though bool) error
}

type peopleRun func(ctx context.Context, pool *pgxpool.Pool, s peopleOps, by string, w io.Writer) error

// peopleCmd is staff's help for a person: their data requests, deleting
// their account for them (api/data_requests.go), and a number unused for
// long (api/reissued.go).
func peopleCmd(ctx context.Context, args []string, stdout io.Writer) error {
	do, server, err := parsePeople(args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("people: %w", err)
	}
	by := "cli:" + env("USER", "operator")
	if !server {
		pool, err := openPool(ctx, cfg)
		if err != nil {
			return fmt.Errorf("people: %w", err)
		}
		defer pool.Close()
		return said(do(ctx, pool, nil, by, stdout))
	}
	if err := configureEgress(nil); err != nil {
		return fmt.Errorf("people: %w", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e, err := newEngine(ctx, cfg, log)
	if err != nil {
		return fmt.Errorf("people: %w", err)
	}
	defer e.pool.Close()
	defer e.connectors.Pool.Close()
	alerter, err := cfg.alerter(e, log)
	if err != nil {
		return fmt.Errorf("people: %w", err)
	}
	srv := &api.Server{Store: e.store, Vault: e.vault, Registry: e.registry, Connectors: e.connectors, Logger: log, Invoices: e.invoices, Orders: e.orders,
		Egress: &egress.Guard{Logger: log, Loopback: connectorLoopback(e.registry, log)}, Alerts: alerter, PublicURL: cfg.PublicURL, SupportEmail: cfg.SupportEmail}
	e.chat(srv)
	return said(do(ctx, e.pool, srv, by, stdout))
}

func said(err error) error {
	if err != nil {
		return fmt.Errorf("people: %w", err)
	}
	return nil
}

// parsePeople reads the command's arguments, before anything is opened, and
// whether it needs the server's parts (wallets, SMS, email) or only the
// database.
func parsePeople(args []string) (run peopleRun, server bool, err error) {
	usage := errors.New(peopleUsage)
	if len(args) == 0 {
		return nil, false, usage
	}
	if args[0] == "requests" {
		run, err = parseRequests(args[1:])
		return run, false, err
	}
	if len(args) < 2 || strings.HasPrefix(args[1], "-") {
		return nil, false, usage
	}
	who := args[1]
	fs := flag.NewFlagSet("people "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var note string
	var request int64
	var though bool
	switch args[0] {
	case "find":
	case "warn":
		fs.Int64Var(&request, "request", 0, "the request's number")
	case "delete":
		fs.Int64Var(&request, "request", 0, "the request's number")
		fs.StringVar(&note, "note", "", "how you made sure")
		fs.BoolVar(&though, "though-used", false, "someone else uses it")
	case "keep-number":
		fs.StringVar(&note, "note", "", "why")
	default:
		return nil, false, usage
	}
	if err := fs.Parse(args[2:]); err != nil || fs.NArg() > 0 ||
		fs.Lookup("note") != nil && strings.TrimSpace(note) == "" || fs.Lookup("request") != nil && request <= 0 {
		return nil, false, usage
	}
	switch args[0] {
	case "find":
		return func(ctx context.Context, _ *pgxpool.Pool, s peopleOps, by string, w io.Writer) error {
			a, err := s.FindAccount(ctx, who, by)
			if err != nil {
				return err
			}
			printAccount(w, a)
			return nil
		}, true, nil
	case "warn":
		return func(ctx context.Context, _ *pgxpool.Pool, s peopleOps, by string, w io.Writer) error {
			sent, from, err := s.WarnDeletion(ctx, who, request, by)
			if len(sent) > 0 {
				fmt.Fprintf(w, "Written to: %s.\n", strings.Join(sent, ", "))
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "If the account is not used meanwhile, it can be deleted after %s UTC, with taskiem people delete.\n", from.UTC().Format("2 January 15:04"))
			return nil
		}, true, nil
	case "delete":
		return func(ctx context.Context, _ *pgxpool.Pool, s peopleOps, by string, w io.Writer) error {
			if err := s.DeleteAccountFor(ctx, who, request, note, by, though); err != nil {
				return err
			}
			fmt.Fprintf(w, "Deleted, and request %d is closed. Answer the person that it is done.\n", request)
			return nil
		}, true, nil
	}
	return func(ctx context.Context, pool *pgxpool.Pool, _ peopleOps, by string, w io.Writer) error {
		if err := api.KeepNumber(ctx, pool, who, note, by); err != nil {
			return err
		}
		fmt.Fprintf(w, "%s is still its owner's: they can sign in with a code now.\n", who)
		return nil
	}, false, nil
}

func parseRequests(args []string) (peopleRun, error) {
	usage := errors.New(peopleUsage)
	if len(args) == 0 || len(args) == 1 && args[0] == "--all" {
		return func(ctx context.Context, pool *pgxpool.Pool, _ peopleOps, _ string, w io.Writer) error {
			return listRequests(ctx, pool, len(args) == 1, w)
		}, nil
	}
	if len(args) < 2 {
		return nil, usage
	}
	fs := flag.NewFlagSet("people requests "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	note := fs.String("note", "", "what, or how")
	switch args[0] {
	case "add":
		from := fs.String("from", "", "where they wrote from")
		received := fs.String("received", "", "the day it came")
		if err := fs.Parse(args[2:]); err != nil || fs.NArg() > 0 || api.DataRequestKinds[args[1]] == "" || strings.TrimSpace(*from) == "" || strings.TrimSpace(*note) == "" {
			return nil, usage
		}
		var day time.Time
		if *received != "" {
			var err error
			if day, err = time.Parse(time.DateOnly, *received); err != nil {
				return nil, fmt.Errorf("people: %q is not a day (YYYY-MM-DD)", *received)
			}
		}
		return func(ctx context.Context, pool *pgxpool.Pool, _ peopleOps, by string, w io.Writer) error {
			id, due, err := api.AddDataRequest(ctx, pool, args[1], *from, *note, day, by)
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "Request %d: answer it by %s.\n", id, due.Format("2 January 2006"))
			return nil
		}, nil
	case "close":
		done := fs.Bool("done", false, "it was done")
		refused := fs.Bool("refused", false, "it was refused")
		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil || fs.Parse(args[2:]) != nil || fs.NArg() > 0 || *done == *refused || strings.TrimSpace(*note) == "" {
			return nil, usage
		}
		outcome := "done"
		if *refused {
			outcome = "refused"
		}
		return func(ctx context.Context, pool *pgxpool.Pool, _ peopleOps, by string, w io.Writer) error {
			if err := api.CloseDataRequest(ctx, pool, id, outcome, *note, by); err != nil {
				return err
			}
			fmt.Fprintln(w, "Closed.")
			return nil
		}, nil
	}
	return nil, usage
}

func listRequests(ctx context.Context, pool *pgxpool.Pool, all bool, w io.Writer) error {
	list, err := api.DataRequests(ctx, pool, all)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintln(w, "No data request is open.")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NO.\tDUE\tASKS TO\tFROM\tNOW\tNOTE")
	for _, d := range list {
		now := "open"
		switch {
		case d.ClosedAt != nil:
			now = *d.Outcome + " " + d.ClosedAt.UTC().Format(time.DateOnly) + ": " + oneLine(*d.ClosingNote)
		case time.Now().After(d.DueOn.AddDate(0, 0, 1)):
			now = "LATE"
		case d.WarnedAt != nil:
			now = "owner written to " + d.WarnedAt.UTC().Format("2 January 15:04")
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n", d.ID, d.DueOn.Format("2 Jan 2006"), api.DataRequestKinds[d.Kind], oneLine(d.Contact), now, oneLine(d.Note))
	}
	return tw.Flush()
}

// oneLine keeps a note within its row.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func printAccount(w io.Writer, a *api.Account) {
	fmt.Fprintf(w, "Account %s (%s)\n", a.Person, a.Status)
	if a.Number != nil {
		fmt.Fprintf(w, "  phone      %s\n", *a.Number)
	}
	if a.Email != "" {
		confirmed := "confirmed"
		if !a.EmailConfirmed {
			confirmed = "NOT confirmed: writing from it proves nothing"
		}
		fmt.Fprintf(w, "  email      %s (%s)\n", a.Email, confirmed)
	}
	fmt.Fprintf(w, "  made       %s\n  last used  %s\n", a.CreatedAt.UTC().Format(time.DateOnly), a.LastUsedAt.UTC().Format("2006-01-02 15:04"))
	if len(a.Businesses) > 0 {
		fmt.Fprintf(w, "  businesses %s\n", strings.Join(a.Businesses, ", "))
	}
	if len(a.Stops) == 0 {
		fmt.Fprintln(w, "Nothing stops it from being deleted.")
		return
	}
	fmt.Fprintln(w, "It cannot be deleted now:")
	for _, s := range a.Stops {
		fmt.Fprintf(w, "  - %s\n", s)
	}
}
