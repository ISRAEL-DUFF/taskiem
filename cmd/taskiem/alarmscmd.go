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
	"github.com/israel-duff/taskiem/engine/channelwatch"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
)

const alarmsUsage = `usage:
  taskiem alarms
      the money alarms nobody has dealt with, the background jobs, the queues behind,
      the message channels and connected services that fail, and work that waits too long
  taskiem alarms close ID --note HOW
      one was dealt with: say how (audited), and its alarm goes
  taskiem alarms check
      a line for each kind of money alarm, job that stopped, queue behind, message channel
      or connected service that fails, kind of work that waits too long and key of the server's
      that fails or ends soon, and one for data requests due within a week; nothing when there is none (the server's own check)
What to do about each: docs/runbooks/money-alarms.md, docs/runbooks/background-jobs.md, docs/runbooks/stuck-work.md`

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
			// Not money, but the same check tells a person: jobs that
			// stopped, queues behind, and what people asked about their data,
			// which has a day too.
			jobs, err2 := jobwatch.States(ctx, pool)
			queues, err3 := jobwatch.Queues(ctx, pool)
			old, err4 := oldRunProblems(ctx, pool, jobs)
			channels, err6 := channelwatch.States(ctx, pool)
			stuck, err7 := stuckProblems(ctx, pool)
			due, err5 := api.DataRequestProblems(ctx, pool)
			for _, l := range slices.Concat(jobwatch.Problems(jobs), jobwatch.QueueProblems(queues), channelwatch.Problems(channels), stuck, old, due) {
				fmt.Fprintln(w, l)
			}
			return errors.Join(err, err2, err3, err4, err5, err6, err7)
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
	jobs, err := jobwatch.States(ctx, pool)
	if err != nil {
		return err
	}
	queues, err := jobwatch.Queues(ctx, pool)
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
		fmt.Fprintln(w, "No background job has run here yet.")
	} else if err := printJobs(w, jobs); err != nil {
		return err
	}
	channels, err := channelwatch.States(ctx, pool)
	if err != nil {
		return err
	}
	stuck, err := stuckProblems(ctx, pool)
	if err != nil {
		return err
	}
	for _, l := range slices.Concat(jobwatch.QueueProblems(queues), channelwatch.Problems(channels), stuck) {
		fmt.Fprintln(w, l)
	}
	return nil
}

func printJobs(w io.Writer, jobs []jobwatch.State) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "JOB\tNOW\tLAST ROUND\tWHAT IT DOES")
	for _, j := range jobs {
		now := "runs"
		switch {
		case j.Stopped:
			now = "STOPPED"
		case j.Off != nil:
			now = "switched off"
		case j.Some > 0:
			now = fmt.Sprintf("runs, %d failed", j.Some)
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

// stuckProblems says what work waits too long, which connected services do
// not answer, and which of the server's own keys fail or end soon.
func stuckProblems(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	counts, err := stuckwatch.Counts(ctx, pool)
	if err != nil {
		return nil, err
	}
	services, err := stuckwatch.Services(ctx, pool)
	if err != nil {
		return nil, err
	}
	keys, err := stuckwatch.Keys(ctx, pool)
	if err != nil {
		return nil, err
	}
	return slices.Concat(stuckwatch.KeyProblems(keys), stuckwatch.Problems(counts), stuckwatch.ServiceProblems(services)), nil
}

// oldRunProblems says that old runs are not deleted in time, where they are
// deleted at all: people's details are kept past their time.
func oldRunProblems(ctx context.Context, pool *pgxpool.Pool, jobs []jobwatch.State) ([]string, error) {
	if !slices.ContainsFunc(jobs, func(j jobwatch.State) bool { return j.Name == jobwatch.RunCleanUp && j.Off == nil }) {
		return nil, nil
	}
	old, err := jobwatch.OldRuns(ctx, pool)
	if err != nil || !old.Behind() {
		return nil, err
	}
	return []string{"clean-up: old runs have waited over 6 hours to be deleted: open Background jobs in the staff console"}, nil
}

const ranUsage = `usage:
  taskiem ran backup|server_check [--failed WHY]
      the server says that its own job finished, or that it could not
      (deploy/vm/taskiem-vps runs this; docs/runbooks/background-jobs.md)`

func ranCmd(ctx context.Context, args []string) error {
	name, failed, err := parseRan(args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("ran: %w", err)
	}
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("ran: %w", err)
	}
	defer pool.Close()
	if err := jobwatch.Ran(ctx, pool, name, failed); err != nil {
		return fmt.Errorf("ran: %w", err)
	}
	return nil
}

func parseRan(args []string) (name string, failed, err error) {
	if len(args) == 0 {
		return "", nil, errors.New(ranUsage)
	}
	if j, ok := jobwatch.Find(args[0]); !ok || !j.Outside {
		return "", nil, fmt.Errorf("ran: %q: %w\n%s", args[0], jobwatch.ErrUnknown, ranUsage)
	}
	fs := flag.NewFlagSet("ran", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	why := fs.String("failed", "", "why it could not finish")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		return "", nil, errors.New(ranUsage)
	}
	if w := strings.TrimSpace(*why); w != "" {
		failed = errors.New(w)
	}
	return args[0], failed, nil
}
