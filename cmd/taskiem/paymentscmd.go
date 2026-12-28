package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/invoicing"
)

const paymentsUsage = `usage:
  taskiem payments stuck
      list the withdrawals, payments and purchases, people's and businesses', whose end nobody knows
  taskiem payments check RUN
      ask the payment company what became of one; changes nothing
  taskiem payments settle RUN --note WHY [--iswallet-told-us paid|not-paid]
      ask it again and settle it with its answer; the person, or the business's owners, are told.
      --iswallet-told-us is only for a payment iswallet took and whose own records do not say how
      it ended: what someone there told you, with who and when in the note
Each settlement is recorded, with the note, in the person's and the platform's audit chains.
A business can also settle one whose run still waits, on the run's page. See docs/runbooks/stuck-withdrawals.md`

// stuckPayments is what the command needs of the server.
type stuckPayments interface {
	StuckPayments(ctx context.Context) ([]api.StuckPayment, error)
	CheckStuckPayment(ctx context.Context, run uuid.UUID) (*api.StuckCheck, error)
	SettleStuckPayment(ctx context.Context, run uuid.UUID, note, by, told string) (*api.StuckCheck, error)
}

// paymentsCmd is an engineer's way to settle a payment out of a person's
// own wallet that is stuck (api/stuck_payments.go).
func paymentsCmd(ctx context.Context, args []string, stdout io.Writer) error {
	do, err := parsePayments(args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("payments: %w", err)
	}
	if err := configureEgress(nil); err != nil {
		return fmt.Errorf("payments: %w", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e, err := newEngine(ctx, cfg, log)
	if err != nil {
		return fmt.Errorf("payments: %w", err)
	}
	defer e.pool.Close()
	defer e.connectors.Pool.Close()
	srv := &api.Server{Store: e.store, Vault: e.vault, Registry: e.registry, Connectors: e.connectors, Logger: log, Invoices: e.invoices, Orders: e.orders,
		Egress: &egress.Guard{Logger: log, Loopback: connectorLoopback(e.registry, log)}}
	e.chat(srv)
	return do(ctx, srv, "cli:"+env("USER", "operator"), stdout)
}

// parsePayments reads the command's arguments, before anything is opened.
func parsePayments(args []string) (func(context.Context, stuckPayments, string, io.Writer) error, error) {
	usage := errors.New(paymentsUsage)
	if len(args) == 1 && args[0] == "stuck" {
		return listStuck, nil
	}
	if len(args) < 2 || args[0] != "check" && args[0] != "settle" {
		return nil, usage
	}
	run, err := uuid.Parse(args[1])
	if err != nil {
		return nil, fmt.Errorf("payments: %q is not a run's id\n%s", args[1], paymentsUsage)
	}
	if args[0] == "check" {
		if len(args) != 2 {
			return nil, usage
		}
		return func(ctx context.Context, s stuckPayments, _ string, w io.Writer) error {
			c, err := s.CheckStuckPayment(ctx, run)
			if err != nil {
				return fmt.Errorf("payments check: %w", err)
			}
			printStuck(w, c)
			fmt.Fprintln(w, "Nothing was changed.")
			return nil
		}, nil
	}
	fs := flag.NewFlagSet("payments settle", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	note := fs.String("note", "", "why")
	told := fs.String("iswallet-told-us", "", "paid or not-paid")
	if err := fs.Parse(args[2:]); err != nil || fs.NArg() > 0 || strings.TrimSpace(*note) == "" {
		return nil, usage
	}
	verdict, ok := map[string]string{"": "", "paid": api.StuckPaid, "not-paid": api.StuckNotPaid}[*told]
	if !ok {
		return nil, usage
	}
	return func(ctx context.Context, s stuckPayments, by string, w io.Writer) error {
		c, err := s.SettleStuckPayment(ctx, run, *note, by, verdict)
		if c != nil {
			printStuck(w, c)
		}
		if err != nil {
			return fmt.Errorf("payments settle: %w", err)
		}
		switch c.Verdict {
		case api.StuckPaid:
			fmt.Fprintln(w, "Settled: it was paid. They are told.")
		case api.StuckNotPaid:
			fmt.Fprintln(w, "Settled: it was not paid, and the money is back. They are told, and may try again.")
		default:
			fmt.Fprintln(w, "It goes on: Taskiem waits for the bank's word again, and they are told when it comes.")
		}
		return nil
	}, nil
}

func listStuck(ctx context.Context, s stuckPayments, _ string, w io.Writer) error {
	list, err := s.StuckPayments(ctx)
	if err != nil {
		return fmt.Errorf("payments stuck: %w", err)
	}
	if len(list) == 0 {
		fmt.Fprintln(w, "No payment is stuck.")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "RUN\tWHAT\tWHOSE\tAMOUNT\tTO\tSINCE\tWHY")
	for _, x := range list {
		amount := "-"
		if x.AmountKobo > 0 {
			amount = invoicing.Naira(x.AmountKobo)
		}
		whose := x.Business
		if whose == "" {
			whose = "a person"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", x.Run, x.Kind, whose, amount, x.To, x.At.UTC().Format("2006-01-02 15:04"), stuckWhy(x.State))
	}
	return tw.Flush()
}

func stuckWhy(state string) string {
	if state == "parked" {
		return "it may or may not have left"
	}
	return "it left, and the bank never said how it ended"
}

func printStuck(w io.Writer, c *api.StuckCheck) {
	fmt.Fprintf(w, "%s, %s (%s)\n%s.\n", c.Name(), c.At.UTC().Format(time.RFC1123), stuckWhy(c.State), c.Says)
}
