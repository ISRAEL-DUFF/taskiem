// Command taskiem is the single Taskiem binary: it migrates the database,
// validates contracts, runs any engine role (spec 15.4), and verifies audit
// exports.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/audit"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/flowcode"
	"github.com/israel-duff/taskiem/engine/wdcheck"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `taskiem — workflow automation engine

Usage:
  taskiem migrate [--dsn DSN]        apply database migrations (as the schema owner)
  taskiem validate FILE...           validate workflow code (*.flow.ts), definitions (*.wd.json) and connector manifests (*.yaml)
  taskiem build [--check] [PATH...]  compile workflow code (*.flow.ts) to definitions (*.wd.json) beside it
  taskiem codegen [--write] FILE...  print definitions (*.wd.json) as workflow code (*.flow.ts)
  taskiem test [-run RE] [-v] [PATH...]
                                     run workflow tests (*.test.json) with mocked steps, offline
  taskiem diff [PATH...]             show what deploying local *.wd.json files would change (default path: flows)
  taskiem deploy [--dry-run] [PATH...]
                                     save and publish changed workflows through the API
                                     (to every environment not gated on another)
  taskiem promote [--from staging] [--to prod] [PATH...]
                                     run in --to the version each workflow runs in --from
  taskiem dev [--flows DIR] [--dsn DSN]
                                     run a local engine with the web app; reload workflows and tests on change
  taskiem runs tail [--workflow ID] [RUN_ID]
                                     stream run events as they are recorded
  taskiem connector init [--id ID | --publisher SLUG] DIR
                                     start a WebAssembly connector from the example
  taskiem connector build [-o FILE] [DIR]
                                     compile a Go connector (sdk/connectorsdk) to WebAssembly
  taskiem connector validate MANIFEST [MODULE]
                                     lint a manifest strictly (classes, hosts, personal data) and check the module
  taskiem connector test [-v] [DIR]  run its conformance cases against the module in the sandbox, offline
  taskiem connector check MANIFEST MODULE
                                     load a connector as an upload would, offline
  taskiem connector push MANIFEST MODULE
                                     upload a connector version to your tenant
  taskiem connector keygen|package|verify|publisher|submit|submissions|publish|withdraw|revoke
                                     sign a package and take it through the public catalogue (taskiem connector, for details)
  taskiem catalogue reviewers|publishers|queue|show|review|revoke
                                     review catalogue submissions, verify publishers, revoke versions (operators; audited)
  taskiem serve [--role ROLE]        run an engine role: api, edge, orchestrator, scheduler, worker, all (default)
  taskiem bootstrap --tenant NAME --email EMAIL
                                     create the first tenant and its owner (password from $TASKIEM_BOOTSTRAP_PASSWORD)
  taskiem push keys [--subject ADDRESS]
                                     make the VAPID keys for chat push (put them in TASKIEM_VAPID_*)
  taskiem audit verify FILE          verify an audit export (GET /v1/audit/export) offline
  taskiem passkeys reset --email EMAIL
                                     remove someone's passkeys when no owner can (recovery; audited)
  taskiem tenants limits TENANT_ID [--set KEY=VALUE]...
                                     show a tenant's plan limits and usage, or change them (audited)
  taskiem tenants partner TENANT_ID [--max-subtenants N] [--subtenant-runs-per-day N] [--subtenant-runs-per-month N]
                          [--capabilities white_label,custom_domains] [--disable]
                                     make a tenant a partner (embedding), set its partner-wide caps (audited)
  taskiem tenants keys TENANT_ID [status | rotate [--wait] | rewrap | check]
                                     show a tenant's encryption keys (BYOK), rotate, re-wrap, check (audited)
  taskiem billing plans [--file FILE] [--load]
                                     validate the plan catalogue (deploy/plans.yaml), or load it into the database
  taskiem billing grant TENANT_ID PLAN [--until YYYY-MM-DD]
                                     put a tenant on a plan without payment (design partners; audited)
  taskiem pools [assign POOL | unassign] [--tenant TENANT_ID | --plan PLAN] [--force]
                                     list worker pools, or route a tenant or plan to a dedicated pool (audited)
  taskiem status show|list|open|maintenance|update|resolve|token
                                     declare incidents and maintenance on the public status page (operators; recorded)
  taskiem operators [add|enrol|reset|disable EMAIL]
                                     operator accounts for the operator console: passkey enrolment links (audited)
  taskiem messages test --sms NUMBER|--email ADDRESS
                                     send one test message through the platform's SMS or mail (docs/messages.md)
  taskiem whatsapp templates [list | submit NAME|all | check]
                                     the platform number's WhatsApp templates: their statuses, submit them to Meta, check now (docs/whatsapp.md)
  taskiem iswallet subscribe|status|unsubscribe [-mode live|test] [ID]
                                     Taskiem's own iswallet client's subscription: make it and print its secret, read its health, remove it (docs/runbooks/iswallet-platform.md)
  taskiem payments stuck|check RUN|settle RUN --note WHY [--iswallet-told-us paid|not-paid]
                                     payments nobody knows the end of: list them, ask the payment company, settle one (audited; docs/runbooks/stuck-withdrawals.md)
  taskiem alarms [check | close ID --note HOW]
                                     money only a person can put right (a business charged twice, money with no owner, a closed account's money)
                                     and background jobs that stopped: list them, say one was dealt with (audited; docs/runbooks/money-alarms.md)
  taskiem ran backup|server_check [--failed WHY]
                                     the server says its own job finished, or could not (docs/runbooks/background-jobs.md)
  taskiem people requests [--all | add KIND --from WHO --note WHAT | close N --done|--refused --note HOW]
                                     what people asked about their data, each due in 30 days (audited; docs/runbooks/data-requests.md)
  taskiem people find|warn|delete PHONE|EMAIL|ID [--request N] [--note HOW]
                                     delete an account for a person who cannot sign in: look at it, write to its owner, delete it three days later
                                     (audited; docs/runbooks/data-requests.md)
  taskiem people keep-number PHONE --note WHY
                                     a long unused number is still its owner's: let them sign in with a code (audited; docs/runbooks/reissued-numbers.md)
  taskiem canary setup|probe|run     set up and run the synthetic end-to-end probe (docs/reliability.md)
  taskiem media check TENANT_ID      round trip through a tenant's Xenibase storage (docs/media.md)
  taskiem healthcheck [ADDR]         probe the local API, or ADDR's /readyz (container health checks)
  taskiem scram-verifier             read a password on stdin, print its SCRAM-SHA-256 verifier (for CREATE ROLE)
  taskiem version                    print the version

diff, deploy, promote, runs and connector push use $TASKIEM_URL (default http://localhost:8080) and an
API key in $TASKIEM_API_KEY, or --url and --key.
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "taskiem:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return errors.New("missing command")
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, version)
		return nil
	case "migrate":
		return migrate(args[1:], stdout)
	case "validate":
		return validate(args[1:], stdout)
	case "test":
		return testCmd(args[1:], stdout)
	case "build":
		return buildCmd(args[1:], stdout)
	case "codegen":
		return codegenCmd(args[1:], stdout)
	case "diff":
		return diffCmd(args[1:], stdout)
	case "deploy":
		return deployCmd(args[1:], stdout)
	case "promote":
		return promoteCmd(args[1:], stdout)
	case "dev":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return devCmd(ctx, args[1:], stdout)
	case "runs":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return runsCmd(ctx, args[1:], stdout)
	case "serve":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return serve(ctx, args[1:])
	case "bootstrap":
		return bootstrap(args[1:], stdout)
	case "audit":
		return auditCmd(args[1:], stdout)
	case "passkeys":
		return passkeysCmd(args[1:], stdout)
	case "tenants":
		return tenantsCmd(context.Background(), args[1:], stdout)
	case "billing":
		return billingCmd(context.Background(), args[1:], stdout)
	case "people":
		return peopleCmd(context.Background(), args[1:], stdout)
	case "alarms":
		return alarmsCmd(context.Background(), args[1:], stdout)
	case "ran":
		return ranCmd(context.Background(), args[1:])
	case "payments":
		return paymentsCmd(context.Background(), args[1:], stdout)
	case "pools":
		return poolsCmd(context.Background(), args[1:], stdout)
	case "connector":
		return connectorCmd(context.Background(), args[1:], stdout)
	case "catalogue":
		return catalogueCmd(context.Background(), args[1:], stdout)
	case "media":
		return mediaCmd(context.Background(), args[1:], stdout)
	case "status":
		return statusCmd(context.Background(), args[1:], stdout)
	case "operators":
		return operatorsCmd(context.Background(), args[1:], stdout)
	case "push":
		return pushCmd(args[1:], stdout)
	case "messages":
		return messagesCmd(context.Background(), args[1:], stdout)
	case "whatsapp":
		return whatsappCmd(context.Background(), args[1:], stdout)
	case "iswallet":
		return iswalletCmd(context.Background(), args[1:], stdout)
	case "canary":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return canaryCmd(ctx, args[1:], stdout)
	case "healthcheck":
		return healthcheck(args[1:])
	case "scram-verifier":
		return scramVerifierCmd(os.Stdin, stdout)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return nil
	}
	if cmd, ok := testCommands[args[0]]; ok {
		return cmd(context.Background(), args[1:], stdout)
	}
	fmt.Fprint(stderr, usage)
	return fmt.Errorf("unknown command %q", args[0])
}

// testCommands are commands that exist only in a build with `-tags e2e`
// (the browser tests' binary): fixtures no deployed Taskiem should carry.
// A tagged file registers one from its init.
var testCommands = map[string]func(context.Context, []string, io.Writer) error{}

func migrate(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	dsn := fs.String("dsn", os.Getenv("TASKIEM_DATABASE_URL"), "Postgres DSN (default $TASKIEM_DATABASE_URL)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dsn == "" {
		return errors.New("migrate: --dsn or TASKIEM_DATABASE_URL is required")
	}
	// How long each statement may wait for a lock before the migration
	// fails (and the Job retries): never long enough to stall live pods.
	lockTimeout := db.DefaultLockTimeout
	if v := os.Getenv("TASKIEM_MIGRATE_LOCK_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 || d > time.Hour {
			return fmt.Errorf("TASKIEM_MIGRATE_LOCK_TIMEOUT must be a duration from 0 (no limit) to 1h, not %q", v)
		}
		lockTimeout = d
	}
	results, err := db.MigrateWith(context.Background(), *dsn, lockTimeout)
	if err != nil {
		return err
	}
	if len(results) == 0 {
		fmt.Fprintln(stdout, "migrate: up to date")
	}
	for _, r := range results {
		fmt.Fprintf(stdout, "migrate: applied %s (%s)\n", r.Source.Path, r.Duration.Round(1e6))
	}
	// The pods' own login (the Helm chart's migrate Job passes the pods'
	// TASKIEM_DATABASE_URL here): made a member of taskiem_app, never the
	// owner (docs/kubernetes.md#database-logins).
	if appDSN := os.Getenv("TASKIEM_APP_DATABASE_URL"); appDSN != "" {
		login, err := db.EnsureAppLogin(context.Background(), *dsn, appDSN)
		if err != nil {
			return fmt.Errorf("migrate: TASKIEM_APP_DATABASE_URL: %w", err)
		}
		fmt.Fprintf(stdout, "migrate: %s signs in as a member of taskiem_app\n", login)
	}
	return nil
}

func validate(files []string, stdout io.Writer) error {
	if len(files) == 0 {
		return errors.New("validate: no files given")
	}
	reg, err := builtinRegistry()
	if err != nil {
		return err
	}
	failed := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var probs []string
		if strings.HasSuffix(f, ".flow.ts") {
			def, err := flowcode.CompileFile(context.Background(), f)
			if err != nil {
				probs = append(probs, err.Error())
			} else {
				for _, p := range wdcheck.Check(def, reg) {
					probs = append(probs, p.String())
				}
			}
		}
		switch {
		case strings.HasSuffix(f, ".flow.ts"):
		case strings.HasSuffix(f, ".wd.json"):
			// The contract, plus this binary's connectors, code compilation
			// and trigger checks: what publishing would check.
			for _, p := range wdcheck.Check(src, reg) {
				probs = append(probs, p.String())
			}
		case strings.HasSuffix(f, ".yaml"), strings.HasSuffix(f, ".yml"):
			_, probs = connector.Parse(src)
		default:
			return fmt.Errorf("validate: %s: expected *.flow.ts, *.wd.json or a connector manifest (*.yaml)", filepath.Base(f))
		}
		if len(probs) == 0 {
			fmt.Fprintf(stdout, "ok    %s\n", f)
			continue
		}
		failed++
		fmt.Fprintf(stdout, "FAIL  %s\n", f)
		for _, p := range probs {
			fmt.Fprintf(stdout, "      %s\n", p)
		}
	}
	if failed > 0 {
		return fmt.Errorf("validate: %d of %d files invalid", failed, len(files))
	}
	return nil
}

func bootstrap(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("bootstrap", flag.ContinueOnError)
	tenant := fs.String("tenant", "", "tenant name")
	email := fs.String("email", "", "owner's email")
	name := fs.String("name", "", "owner's name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pw := os.Getenv("TASKIEM_BOOTSTRAP_PASSWORD")
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	ctx := context.Background()
	pool, err := openPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	defer pool.Close()
	t, u, err := api.CreateTenant(ctx, pool, *tenant, *email, *name, pw)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	fmt.Fprintf(stdout, "tenant %s\nowner  %s (%s)\n", t, u, *email)
	return nil
}

// passkeysCmd recovers someone who lost every passkey, when no other owner
// can reset theirs from the web app.
func passkeysCmd(args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "reset" {
		return errors.New("usage: taskiem passkeys reset --email EMAIL")
	}
	fs := flag.NewFlagSet("passkeys reset", flag.ContinueOnError)
	email := fs.String("email", "", "the person's email")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" {
		return errors.New("usage: taskiem passkeys reset --email EMAIL")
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
	operator := "cli:" + env("USER", "operator")
	n, err := api.ResetPasskeys(ctx, pool, *email, operator)
	if err != nil {
		return fmt.Errorf("passkeys reset: %w", err)
	}
	fmt.Fprintf(stdout, "removed %d passkey(s) of %s and signed them out; they sign in with their password and enrol a new one\n", n, *email)
	return nil
}

func auditCmd(args []string, stdout io.Writer) error {
	usage := errors.New("usage: taskiem audit verify [--anchors FILE (--key BASE64 [--key BASE64 ...] | --unsigned-ok)] FILE (an export from GET /v1/audit/export; - for stdin)")
	if len(args) < 1 || args[0] != "verify" {
		return usage
	}
	fs := flag.NewFlagSet("audit verify", flag.ContinueOnError)
	anchorsFile := fs.String("anchors", "", "anchors to check the export against: the JSON lines delivered outside the database, or GET /v1/audit/anchors")
	var keys []string
	fs.Func("key", "an anchor public key (base64), from GET /v1/audit/anchors; repeat it for each retired key (TASKIEM_ANCHOR_PUBLIC_KEYS is read too)", func(v string) error {
		keys = append(keys, v)
		return nil
	})
	unsignedOK := fs.Bool("unsigned-ok", false, "compare the export with the anchors without checking who signed them")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return usage
	}
	var r io.Reader = os.Stdin
	if fs.Arg(0) != "-" {
		f, err := os.Open(fs.Arg(0))
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	if *anchorsFile == "" {
		res, err := audit.Verify(r)
		if err != nil {
			return err
		}
		if res.FirstBroken != 0 {
			return fmt.Errorf("audit chain BROKEN at entry %d: %s (%d entries verified before it)", res.FirstBroken, res.Reason, res.Entries)
		}
		fmt.Fprintf(stdout, "audit chain intact: %d entries, every hash and link recomputed\n", res.Entries)
		return nil
	}
	raw, err := os.ReadFile(*anchorsFile)
	if err != nil {
		return err
	}
	anchors, err := readAnchorsFile(raw)
	if err != nil {
		return err
	}
	pubs, err := audit.ParsePublicKeys(strings.Join(append(keys, os.Getenv("TASKIEM_ANCHOR_PUBLIC_KEYS")), ","))
	if err != nil {
		return fmt.Errorf("audit verify: --key and TASKIEM_ANCHOR_PUBLIC_KEYS must be base64 Ed25519 public keys: %w", err)
	}
	if len(pubs) == 0 && !*unsignedOK {
		return errors.New("audit verify: nothing was verified: without --key no anchor's signature can be checked, and anyone could have written the anchors file. Give the anchor public key with --key (and each retired one), or pass --unsigned-ok to compare without checking signatures")
	}
	res, err := audit.VerifyWithAnchors(r, anchors, pubs...)
	if err != nil {
		return err
	}
	if res.FirstBroken != 0 {
		return fmt.Errorf("audit chain BROKEN at entry %d: %s", res.FirstBroken, res.Reason)
	}
	if len(anchors) == 0 && res.Entries > 0 {
		return fmt.Errorf("audit verify: no anchors in %s: the chain's %d entries link up, but nothing shows it was not rewritten", *anchorsFile, res.Entries)
	}
	signed := "every signature checked"
	if len(pubs) == 0 {
		signed = "signatures NOT checked: this shows only that the export and the anchors file agree, not who made the anchors"
	}
	fmt.Fprintf(stdout, "audit chain intact: %d entries, and it matches all %d anchors (%s)\n", res.Entries, res.Anchors, signed)
	return nil
}

// readAnchorsFile accepts anchors as JSON lines, or the API's response.
func readAnchorsFile(raw []byte) ([]audit.Anchor, error) {
	var resp struct {
		Anchors []audit.Anchor `json:"anchors"`
	}
	if json.Unmarshal(raw, &resp) == nil && resp.Anchors != nil {
		return resp.Anchors, nil
	}
	return audit.ReadAnchors(bytes.NewReader(raw))
}

// healthcheck probes the local API's /readyz, for container health checks
// in images without a shell; with an address (the public role's metrics
// port, :9090), that one.
func healthcheck(args []string) error {
	addr := env("TASKIEM_LISTEN", ":8080")
	if len(args) == 1 {
		addr = args[0] //nolint:gosec // the length is checked
	}
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	// Only this machine: it is a container's own health check.
	host, _, err := net.SplitHostPort(addr)
	if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
		return fmt.Errorf("healthcheck: %q is not a loopback address and port", addr)
	}
	c := &http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://" + addr + "/readyz") //nolint:gosec // a loopback address, checked above
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("readyz: %s", resp.Status)
	}
	return nil
}
