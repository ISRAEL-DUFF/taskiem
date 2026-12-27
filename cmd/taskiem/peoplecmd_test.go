package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

type fakePeople struct {
	account api.Account
	did     []string
	err     error
}

func (f *fakePeople) FindAccount(context.Context, string, string) (*api.Account, error) {
	return &f.account, f.err
}

func (f *fakePeople) WarnDeletion(_ context.Context, who string, request int64, by string) ([]string, time.Time, error) {
	f.did = append(f.did, fmt.Sprintf("warn %s %d %s", who, request, by))
	return []string{"+234••••••0201"}, time.Date(2027, 1, 3, 9, 0, 0, 0, time.UTC), f.err
}

func (f *fakePeople) DeleteAccountFor(_ context.Context, who string, request int64, note, by string, though bool) error {
	f.did = append(f.did, fmt.Sprintf("delete %s %d %s %s %v", who, request, note, by, though))
	return f.err
}

// taskiem people: nothing is read as an order to delete unless it names
// the account, the request and how the person was made sure of.
func TestPeopleArguments(t *testing.T) {
	for _, bad := range []string{"", "keep-number", "keep-number 0803", "drop 0803 --note x", "keep-number 0803 --note x y", "find", "find --request", "warn 0803", "warn 0803 --request 0",
		"delete 0803", "delete 0803 --request 3", "delete 0803 --note x", "delete --request 3 --note x", "delete 0803 --request 3 --note x y", "requests all",
		"requests add delete", "requests add drop --from 0803 --note x", "requests add copy --from 0803", "requests add copy --note x", "requests close 3 --note x",
		"requests close 3 --done", "requests close 3 --done --refused --note x", "requests close x --done --note x"} {
		if _, _, err := parsePeople(strings.Fields(bad)); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, _, err := parsePeople([]string{"keep-number", "0803", "--note", " "}); err == nil {
		t.Error("an empty note was read")
	}
	if _, _, err := parsePeople(strings.Fields("requests add copy --from a@b.test --note x --received 3/1/2027")); err == nil {
		t.Error("a day written another way was read")
	}
}

func TestPeopleCmd(t *testing.T) {
	number := "+2348031230201"
	f := &fakePeople{account: api.Account{Person: uuid.New(), Status: "active", Number: &number, Email: "tolu@example.test", Businesses: []string{"Mama T"},
		Stops: []string{"They own a business (Mama T)."}}}
	do := func(line string, more ...string) (string, error) {
		t.Helper()
		run, server, err := parsePeople(append(strings.Fields(line), more...))
		if err != nil {
			t.Fatal(err)
		}
		if !server {
			t.Fatalf("%s needs the server's parts", line)
		}
		var out bytes.Buffer
		err = run(context.Background(), nil, f, "cli:ada", &out)
		return out.String(), err
	}
	if out, err := do("find 0803"); err != nil || !strings.Contains(out, number) || !strings.Contains(out, "NOT confirmed") || !strings.Contains(out, "It cannot be deleted now:\n  - They own a business (Mama T).") {
		t.Errorf("find: %q %v", out, err)
	}
	if out, err := do("warn 0803 --request 3"); err != nil || !strings.Contains(out, "Written to: +234••••••0201") || !strings.Contains(out, "after 3 January 09:00 UTC") {
		t.Errorf("warn: %q %v", out, err)
	}
	if out, err := do("delete 0803 --request 3 --note", "wrote from the email"); err != nil || !strings.Contains(out, "Deleted, and request 3 is closed.") {
		t.Errorf("delete: %q %v", out, err)
	}
	f.err = errors.New("not deleted: why")
	if out, err := do("delete 0803 --request 3 --though-used --note", "knew it"); err == nil || out != "" {
		t.Errorf("refused: %q %v", out, err)
	}
	if got := strings.Join(f.did, "\n"); got != "warn 0803 3 cli:ada\ndelete 0803 3 wrote from the email cli:ada false\ndelete 0803 3 knew it cli:ada true" {
		t.Errorf("did:\n%s", got)
	}
}

// taskiem people requests: written down, listed by the day due, said by the
// server's check when that is near, and closed.
func TestPeopleRequestsCmd(t *testing.T) {
	ctx := context.Background()
	d := dbtest.New(t)
	do := func(line string, more ...string) (string, error) {
		t.Helper()
		run, server, err := parsePeople(append(strings.Fields(line), more...))
		if err != nil || server {
			t.Fatal(server, err)
		}
		var out bytes.Buffer
		err = run(ctx, d.App, nil, "cli:ada", &out)
		return out.String(), err
	}
	check := func() string {
		t.Helper()
		run, err := parseAlarms([]string{"check"})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := run(ctx, d.App, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if out, err := do("requests"); err != nil || out != "No data request is open.\n" {
		t.Fatalf("none: %q %v", out, err)
	}
	if out, err := do("requests add copy --from 08031230201 --note", "wants\na copy"); err != nil || !strings.HasPrefix(out, "Request 1: answer it by ") {
		t.Fatalf("add: %q %v", out, err)
	}
	if out := check(); out != "" {
		t.Fatalf("a request due in 30 days was said: %q", out)
	}
	late := time.Now().AddDate(0, 0, -40).Format(time.DateOnly)
	if out, err := do("requests add delete --from tolu@example.test --received " + late + " --note asked"); err != nil || !strings.HasPrefix(out, "Request 2: ") {
		t.Fatalf("add: %q %v", out, err)
	}
	if out := check(); !strings.HasPrefix(out, "data requests: 1 to answer, the first by ") || !strings.Contains(out, "(1 LATE)") {
		t.Fatalf("a late request: %q", out)
	}
	out, err := do("requests")
	if err != nil || strings.Index(out, "delete the account") > strings.Index(out, "wants a copy") || !strings.Contains(out, "LATE") {
		t.Fatalf("list: %v\n%s", err, out)
	}
	if out, err := do("requests close 2 --refused --note", "not their account"); err != nil || out != "Closed.\n" {
		t.Fatalf("close: %q %v", out, err)
	}
	if out := check(); out != "" {
		t.Fatalf("answered, and still said: %q", out)
	}
	if out, err := do("requests --all"); err != nil || !strings.Contains(out, "refused ") || strings.Contains(out, "tolu@example.test") || !strings.Contains(out, "t•••@example.test") {
		t.Fatalf("all: %v\n%s", err, out)
	}
}
