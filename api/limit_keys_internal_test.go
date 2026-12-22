package api

import (
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// A limit kept per address keys an IPv6 address by its /64 (limitIP): one
// subscriber holds the whole /64, so a key of the full address is no limit.
func TestNoLimitIsKeyedOnAFullAddress(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	bad := regexp.MustCompile(`(?m)^.*\b(attempt|loginAttempt|limiter)\([^\n]*clientIP\(r\).*$`)
	for _, f := range files {
		if filepath.Ext(f) != ".go" || regexp.MustCompile(`_test\.go$`).MatchString(f) {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range bad.FindAll(src, -1) {
			t.Errorf("%s: a limit keyed on the full address: %s", f, line)
		}
	}
}

// Codes sent to phones have a ceiling over every address and number, and
// a lower one for numbers outside Nigeria.
func TestCodeSendsHaveACeilingOverAll(t *testing.T) {
	s := &Server{Store: &runtime.Store{Pool: dbtest.New(t).App}, Logger: slog.New(slog.DiscardHandler), CodeSendsHourly: 5, CodeSendsAbroadHourly: 2}
	ctx := t.Context()
	for i, n := range []string{"+447700900001", "+12025550101"} {
		if !s.codeSendRoom(ctx, n) {
			t.Fatalf("code %d to a number abroad was refused early", i)
		}
	}
	if s.codeSendRoom(ctx, "+33612345678") {
		t.Fatal("a third code to a number abroad was sent")
	}
	// Numbers at home still have room, up to the ceiling over all.
	for i, n := range []string{"+2348030000001", "+2348030000002", "+2348030000003"} {
		if !s.codeSendRoom(ctx, n) {
			t.Fatalf("code %d to a number at home was refused early", i)
		}
	}
	if s.codeSendRoom(ctx, "+2348030000004") {
		t.Fatal("a code past the ceiling was sent")
	}
}
