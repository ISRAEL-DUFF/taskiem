package jobwatch_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

type watch struct {
	*testing.T
	*dbtest.DB
}

func (w watch) state(job string) jobwatch.State {
	w.Helper()
	all, err := jobwatch.States(context.Background(), w.App)
	if err != nil {
		w.Fatal(err)
	}
	for _, s := range all {
		if s.Name == job {
			return s
		}
	}
	w.Fatalf("%s is not known", job)
	return jobwatch.State{}
}

func (w watch) idle(job, since string) {
	w.Helper()
	if _, err := w.Admin.Exec(context.Background(), `UPDATE background_jobs SET last_ok_at = now() - $2::interval WHERE job = $1`, job, since); err != nil {
		w.Fatal(err)
	}
}

// A job is stopped once it has finished no round for its time, whether it is
// stuck or fails every round; a round in which only some businesses' work
// failed is a finished one, and says how many.
func TestJobsThatStop(t *testing.T) {
	ctx := context.Background()
	w := watch{t, dbtest.New(t)}
	const job = jobwatch.Matching
	if all, err := jobwatch.States(ctx, w.App); err != nil || len(all) != 0 {
		t.Fatalf("jobs that never ran: %v %v", all, err)
	}
	// Stuck in its first round ever.
	jobwatch.Began(ctx, w.App, nil, job)
	if w.state(job).Stopped {
		t.Fatal("stopped as it began")
	}
	w.idle(job, "2 hours")
	// Starting again finishes nothing, and nor does a round that fails.
	jobwatch.Began(ctx, w.App, nil, job)
	jobwatch.Beat(ctx, w.App, nil, job, nil, errors.New("the database said no to ada@shop.test"))
	s := w.state(job)
	if !s.Stopped || !strings.HasPrefix(s.Error, "the database said no") || strings.Contains(s.Error, "ada@") {
		t.Fatalf("a job that finishes nothing: %+v", s)
	}
	if p := jobwatch.Problems([]jobwatch.State{s}); len(p) != 1 || !strings.HasPrefix(p[0], "money: ") || !strings.Contains(p[0], "counting money towards invoices (matching)") {
		t.Fatalf("problems: %q", p)
	}
	// Two businesses' failures are not the job's.
	jobwatch.Beat(ctx, w.App, nil, job, errors.Join(nil, errors.New("one business's connection"), fmt.Errorf("more: %w", errors.New("x"))))
	if s := w.state(job); s.Stopped || s.Error != "" || s.Some != 2 || s.SomeError != "one business's connection" {
		t.Fatalf("a job that goes on: %+v", s)
	}
	// A day later that is over.
	if _, err := w.Admin.Exec(ctx, `UPDATE background_jobs SET some_at = now() - interval '25 hours'`); err != nil {
		t.Fatal(err)
	}
	if s := w.state(job); s.Some != 0 || s.SomeError != "" || s.SomeAt != nil {
		t.Fatalf("what failed a day ago: %+v", s)
	}
	// A round cut short by stopping says nothing.
	w.idle(job, "2 hours")
	over, cancel := context.WithCancel(ctx)
	cancel()
	jobwatch.Beat(over, w.App, nil, job)
	if !w.state(job).Stopped {
		t.Fatal("a round cut short counts as finished")
	}
}

// What the database does not know or allow is no business's doing, though
// the job joins it to theirs: the round is not a finished one.
func TestABrokenQueryIsTheJobs(t *testing.T) {
	ctx := context.Background()
	w := watch{t, dbtest.New(t)}
	jobwatch.Began(ctx, w.App, nil, jobwatch.Push)
	w.idle(jobwatch.Push, "1 hour")
	_, missing := w.App.Exec(ctx, `SELECT * FROM there_is_no_such_table`)
	if missing == nil {
		t.Fatal("no error to test with")
	}
	jobwatch.Beat(ctx, w.App, nil, jobwatch.Push, errors.Join(errors.New("one"), errors.Join(fmt.Errorf("reading: %w", missing))))
	if s := w.state(jobwatch.Push); !s.Stopped || !strings.Contains(s.Error, "there_is_no_such_table") {
		t.Fatalf("a query the database refuses: %+v", s)
	}
}

// Someone says that a job was switched off: it raises nothing, only while it
// does not run, and only one that stopped can be said to be.
func TestSwitchedOffOnPurpose(t *testing.T) {
	ctx := context.Background()
	w := watch{t, dbtest.New(t)}
	off := func(name string) (ok bool) {
		t.Helper()
		j, _ := jobwatch.Find(name)
		if err := db.InTenantTx(ctx, w.App, []uuid.UUID{ops.PlatformChain}, func(tx pgx.Tx) (err error) {
			ok, err = jobwatch.SwitchedOff(ctx, tx, j, "operator:ada", "We stopped using Git")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if off(jobwatch.GitSyncs) {
		t.Fatal("a job that never ran was switched off")
	}
	jobwatch.Began(ctx, w.App, nil, jobwatch.GitSyncs)
	if off(jobwatch.GitSyncs) {
		t.Fatal("a job that runs was switched off")
	}
	w.idle(jobwatch.GitSyncs, "3 hours")
	if !off(jobwatch.GitSyncs) || off(jobwatch.GitSyncs) {
		t.Fatal("not switched off once")
	}
	s := w.state(jobwatch.GitSyncs)
	if s.Stopped || s.Off == nil || *s.OffBy != "operator:ada" || *s.OffWhy != "We stopped using Git" || len(jobwatch.Problems([]jobwatch.State{s})) != 0 {
		t.Fatalf("switched off: %+v", s)
	}
	// Its process starts again: watched, from now.
	jobwatch.Began(ctx, w.App, nil, jobwatch.GitSyncs)
	if s := w.state(jobwatch.GitSyncs); s.Off != nil || s.Stopped {
		t.Fatalf("back on: %+v", s)
	}
	// Outside the platform's scope nobody may.
	tx, err := w.App.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	j, _ := jobwatch.Find(jobwatch.GitSyncs)
	if _, err := jobwatch.SwitchedOff(ctx, tx, j, "x", "y"); err == nil {
		t.Fatal("taken outside the platform's scope")
	}
}

// The server's own jobs say that they ran; a late backup is on the page and
// not in the check's lines, which the server's check says itself.
func TestTheServersOwnJobs(t *testing.T) {
	ctx := context.Background()
	w := watch{t, dbtest.New(t)}
	if err := jobwatch.Ran(ctx, w.App, jobwatch.Billing, nil); !errors.Is(err, jobwatch.ErrUnknown) {
		t.Fatalf("the server said a job of Taskiem's ran: %v", err)
	}
	if err := jobwatch.Ran(ctx, w.App, jobwatch.Backup, nil); err != nil {
		t.Fatal(err)
	}
	w.idle(jobwatch.Backup, "37 hours")
	if err := jobwatch.Ran(ctx, w.App, jobwatch.Backup, errors.New("no space in the bucket")); err != nil {
		t.Fatal(err)
	}
	if s := w.state(jobwatch.Backup); !s.Stopped || s.Error != "no space in the bucket" || len(jobwatch.Problems([]jobwatch.State{s})) != 0 {
		t.Fatalf("a late backup: %+v", s)
	}
}

// A queue is behind once a step has waited its time, with nobody to take it
// or too few.
func TestQueuesBehind(t *testing.T) {
	late := jobwatch.QueueLate
	list := []jobwatch.Queue{
		{Pool: "shared", Queue: "connector", Workers: 2, Ready: 900, Oldest: late / 2},
		{Pool: "shared", Queue: "ai", Workers: 0, Ready: 1, Oldest: late},
		{Pool: "acme", Queue: "sandbox", Workers: 1, Ready: 4, Oldest: 2 * late},
		{Pool: "shared", Queue: "sandbox"},
	}
	got := jobwatch.QueueProblems(list)
	if len(got) != 2 || !strings.Contains(got[0], "in ai of the shared pool, no worker takes them") || !strings.Contains(got[1], "in sandbox of the acme pool, its workers are not keeping up") {
		t.Fatalf("behind: %q", got)
	}
}

// Queues reads the workers that report, and the steps that wait.
func TestQueuesRead(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	if _, err := d.Admin.Exec(ctx, `INSERT INTO worker_pool_workers (pool, queue, worker_id, seen_at) VALUES
		('shared', 'ai', 'a', now()), ('shared', 'ai', 'b', now() - interval '10 minutes'), ('shared', 'sandbox', 'c', now() - interval '3 days')`); err != nil {
		t.Fatal(err)
	}
	list, err := jobwatch.Queues(ctx, d.App)
	if err != nil || len(list) != 1 || list[0].Queue != "ai" || list[0].Workers != 1 || list[0].Ready != 0 || list[0].Behind() {
		t.Fatalf("queues: %+v %v", list, err)
	}
}

// Loops that are not jobs: a request's own waits, or watched otherwise.
var notJobs = map[string]string{
	"api/chat_stream.go":             "an open stream's",
	"api/stream.go":                  "an open stream's",
	"api/pages_live.go":              "an open stream's",
	"api/people_live.go":             "an open stream's",
	"api/codegate.go":                "a lock's, while a request holds it",
	"engine/content/content.go":      "every process's look at what staff set; what stood before stands",
	"engine/runtime/worker.go":       "a worker's, watched as a queue",
	"engine/runtime/listen.go":       "the wake-ups; the scheduler looks without them",
	"engine/publicweb/visits.go":     "the public pages' process, which may not write here (docs/runbooks/background-jobs.md)",
	"engine/canary/canary.go":        "the canary's command; serve watches its own",
	"engine/container/kubernetes.go": "a container step's wait",
	"cmd/taskiem/dev.go":             "a developer's own machine",
}

// Every loop that goes round by a clock is watched, or said not to be a job;
// and every job in the list is written by something.
func TestEveryJobIsWatched(t *testing.T) {
	root := "../.."
	ticks := regexp.MustCompile(`time\.(NewTicker|Tick)\(`)
	all := ""
	for _, dir := range []string{"api", "engine", "cmd"} {
		if err := filepath.WalkDir(filepath.Join(root, dir), func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel := filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))
			if e.IsDir() && (rel == "engine/spike" || rel == "engine/jobwatch") {
				return filepath.SkipDir
			}
			if e.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			b, err := os.ReadFile(p) //nolint:gosec // the repository's own files
			if err != nil {
				return err
			}
			src := string(b)
			all += src
			if ticks.MatchString(src) && !strings.Contains(src, "jobwatch.") && notJobs[rel] == "" {
				t.Errorf("%s goes round by a clock and is not watched: name it in engine/jobwatch and say each round (jobwatch.Began, Beat), or say in this test why it is no job", rel)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile("jobwatch.go")
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`(?m)^\t([A-Z]\w+)\s+= "([a-z_]+)"$`).FindAllStringSubmatch(string(b), -1)
	if len(names) < 70 {
		t.Fatalf("only %d names read", len(names))
	}
	for _, n := range names {
		j, ok := jobwatch.Find(n[2])
		if !ok {
			t.Errorf("%s is not in Jobs", n[1])
		} else if !j.Outside && !regexp.MustCompile(`jobwatch\.`+n[1]+`\b`).MatchString(all) {
			t.Errorf("nothing says that %s runs", n[1])
		}
	}
	if len(names) != len(jobwatch.Jobs) {
		t.Errorf("%d names and %d jobs", len(names), len(jobwatch.Jobs))
	}
}
