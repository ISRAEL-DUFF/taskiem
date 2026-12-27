package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/israel-duff/taskiem/api"
)

const peopleUsage = `usage: taskiem people keep-number PHONE --note WHY
  the number is still its owner's (support made sure of the person): they are not asked
  "Is this a new number for you?" and sign in with a code (audited; docs/runbooks/reissued-numbers.md)`

// peopleCmd is an engineer's help for a person whose number was unused
// for long (api/reissued.go).
func peopleCmd(args []string, stdout io.Writer) error {
	number, note, err := parsePeople(args)
	if err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := api.KeepNumber(ctx, pool, number, note, "cli:"+env("USER", "operator")); err != nil {
		return fmt.Errorf("people keep-number: %w", err)
	}
	fmt.Fprintf(stdout, "%s is still its owner's: they can sign in with a code now.\n", number)
	return nil
}

func parsePeople(args []string) (number, note string, err error) {
	usage := errors.New(peopleUsage)
	if len(args) < 2 || args[0] != "keep-number" {
		return "", "", usage
	}
	fs := flag.NewFlagSet("people keep-number", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	why := fs.String("note", "", "why")
	if err := fs.Parse(args[2:]); err != nil || fs.NArg() > 0 || strings.TrimSpace(*why) == "" {
		return "", "", usage
	}
	return args[1], *why, nil
}
