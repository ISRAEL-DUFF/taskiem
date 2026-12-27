package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneywatch"
)

const alarmsUsage = `usage:
  taskiem alarms
      the money alarms nobody has dealt with, and the money jobs that stopped
  taskiem alarms close ID --note HOW
      one was dealt with: say how (audited), and its alarm goes
  taskiem alarms check
      a line for each kind of alarm up now, and one for data requests due within a week;
      nothing when there is none (the server's own check)
What to do about each: docs/runbooks/money-alarms.md`

// alarmsCmd is an engineer's view of the money alarms (engine/moneywatch).
func alarmsCmd(ctx context.Context, args []string, stdout io.Writer) error {
	do, err := parseAlarms(args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("alarms: %w", err)
	}
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("alarms: %w", err)
	}
	defer pool.Close()
	if err := do(ctx, pool, stdout); err != nil {
		return fmt.Errorf("alarms: %w", err)
	}
	return nil
}

func parseAlarms(args []string) (func(context.Context, *pgxpool.Pool, io.Writer) error, error) {
	usage := errors.New(alarmsUsage)
	switch {
	case len(args) == 0:
		return listAlarms, nil
	case len(args) == 1 && args[0] == "check":
		return func(ctx context.Context, pool *pgxpool.Pool, w io.Writer) error {
			lines, err := moneywatch.Problems(ctx, pool)
			for _, l := range lines {
				fmt.Fprintln(w, l)
			}
			// Not money, but the same check tells a person: what people
			// asked about their data has a day too.
			due, err2 := api.DataRequestProblems(ctx, pool)
			for _, l := range due {
				fmt.Fprintln(w, l)
			}
			return errors.Join(err, err2)
		}, nil
	case len(args) < 2 || args[0] != "close":
		return nil, usage
	}
	id, err := uuid.Parse(args[1])
	if err != nil {
		return nil, fmt.Errorf("alarms: %q is not an alarm's id\n%s", args[1], alarmsUsage)
	}
	fs := flag.NewFlagSet("alarms close", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	note := fs.String("note", "", "how it was dealt with")
	if err := fs.Parse(args[2:]); err != nil || fs.NArg() > 0 || strings.TrimSpace(*note) == "" {
		return nil, usage
	}
	return func(ctx context.Context, pool *pgxpool.Pool, w io.Writer) error {
		if err := moneywatch.Close(ctx, pool, id, *note, "cli:"+env("USER", "operator")); err != nil {
			return err
		}
		fmt.Fprintln(w, "Closed.")
		return nil
	}, nil
}

func listAlarms(ctx context.Context, pool *pgxpool.Pool, w io.Writer) error {
	open, err := moneywatch.Open(ctx, pool)
	if err != nil {
		return err
	}
	jobs, err := moneywatch.States(ctx, pool)
	if err != nil {
		return err
	}
	if len(open) == 0 {
		fmt.Fprintln(w, "No money alarm is open.")
	}
	for _, k := range moneywatch.Kinds {
		first := true
		for _, a := range open {
			if a.Kind != k.Kind {
				continue
			}
			if first {
				fmt.Fprintf(w, "%s:\n", strings.ToUpper(k.One[:1])+k.One[1:])
				first = false
			}
			amount := "amount not known"
			if a.AmountKobo != nil {
				amount = invoicing.Naira(*a.AmountKobo)
			}
			fmt.Fprintf(w, "  %s  %s  %s\n    ref %s", a.ID, a.At.UTC().Format("2006-01-02 15:04"), amount, a.Ref)
			if a.Tenant != nil {
				fmt.Fprintf(w, "  tenant %s", a.Tenant)
			}
			for _, key := range slices.Sorted(maps.Keys(a.Detail)) {
				fmt.Fprintf(w, "  %s %s", key, a.Detail[key])
			}
			fmt.Fprintln(w)
		}
	}
	fmt.Fprintln(w)
	if len(jobs) == 0 {
		fmt.Fprintln(w, "No money job has run here yet.")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "MONEY JOB\tNOW\tLAST ROUND\tWHAT IT DOES")
	for _, j := range jobs {
		now := "runs"
		if j.Stopped {
			now = "STOPPED"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s ago\t%s\n", j.Name, now, j.Idle.Round(1e9), j.What)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	for _, j := range jobs {
		if j.Error != "" {
			fmt.Fprintf(w, "%s could not finish: %s\n", j.Name, j.Error)
		}
	}
	return nil
}
