# The `taskiem` CLI

One binary runs the engine and is the command-line tool (spec 10.4). `taskiem help` lists every command.

## Offline

| Command | What it does |
| --- | --- |
| `taskiem validate FILE...` | Checks workflow code and definitions as publishing would: the `wd/v1` contract, connectors and actions that exist in this binary, code that compiles, triggers it can serve. Also checks connector manifests (`*.yaml`) |
| `taskiem build [--check] [PATH...]` | Compiles workflow code (`*.flow.ts`, [SDK](sdk.md)) under the paths (default `flows/`) and writes the definition beside it (`*.wd.json`) when it changed. `--check` writes nothing and fails if a definition is out of date |
| `taskiem codegen [--write] FILE...` | Prints definitions as workflow code, or with `--write` writes `*.flow.ts` beside each |
| `taskiem test [-run RE] [-v] [PATH...]` | Runs workflow tests (`*.test.json`, [format](contracts/wd-test-v1.md)) under the paths (default `.`). Exits non-zero if a case fails, printing why and the run's events |

## Against a server

These use `$TASKIEM_URL` (default `http://localhost:8080`) and an API key in `$TASKIEM_API_KEY`, or `--url` and `--key`. Create a key in the web app under API keys with the permissions the command needs (`workflow.read`, `workflow.edit`, `workflow.publish`, `run.read`).

| Command | What it does |
| --- | --- |
| `taskiem diff [PATH...]` | Compares local `*.wd.json` files (default `flows/`) with the server, matched by the definition's `id`: new workflows, unchanged ones, and for changed ones which steps were added, removed or changed, against the published version |
| `taskiem deploy [--dry-run] [PATH...]` | Saves each changed workflow as a new version and publishes it. Publishing runs the server's checks; a version that fails them stays a draft and the problems are printed |
| `taskiem promote [--from staging] [--to prod] [PATH...]` | For each local workflow, runs in `--to` the version it runs in `--from`. `--to` must be gated on `--from` (see [Environments](environments.md)); needs `workflow.publish` |
| `taskiem runs tail [--workflow ID] [RUN_ID]` | Prints run events as they are recorded: one run until it ends, or every active run (of one workflow, by its id or `wf_...` key) until interrupted |

Deploy publishes to every environment not gated on another; `promote` carries a version into a gated one.

## Connectors and the catalogue

`taskiem connector init|build|validate|test|check|push` write, test and upload your own WebAssembly connectors; `keygen|package|verify|publisher|submit|submissions|publish|withdraw|revoke` take one through the public catalogue ([connector SDK](connector-sdk.md), [connector submissions](connector-submissions.md)). Operators review submissions, verify publishers and revoke versions with `taskiem catalogue reviewers|publishers|queue|show|review|revoke` (database access; audited), or from the [operator console](operator-console.md). `taskiem operators [add|enrol|reset|disable EMAIL]` makes the console's operator accounts and prints one-time passkey enrolment links. `taskiem connector` and `taskiem catalogue` without arguments print their usage.

`taskiem iswallet subscribe|status|unsubscribe [-mode live|test] [ID]` manages the webhook subscription of Taskiem's own iswallet client, for businesses that receive money with Taskiem: `subscribe` makes it and prints its signing secret once, `status` reads its health and iswallet's last delivery to us, `unsubscribe` removes it ([runbook](runbooks/iswallet-platform.md)).

`taskiem payments stuck|check|settle` is for payments, people's and businesses', that nobody knows the end of: `stuck` lists them, `check RUN` asks the payment company and changes nothing, `settle RUN --note WHY` settles one with its answer and tells them (audited; [runbook](runbooks/stuck-withdrawals.md)).

`taskiem alarms` lists the money alarms nobody has dealt with (a business owed a payment back, money for a wallet with no owner, a closed account holding money) and the [background jobs](runbooks/background-jobs.md), with those that stopped, the queues behind, the [message channels](runbooks/message-channels.md) and connected services that fail, the [work that waits too long](runbooks/stuck-work.md) and the server's own keys that fail or end soon; `alarms close ID --note HOW` says one was dealt with (audited), and `alarms check` prints a line for each kind up now, each job that stopped, each queue behind, channel or service that fails, kind of stuck work and key that fails or ends soon, old runs not deleted in time, and one for data requests due within a week, for the server's own check ([runbook](runbooks/money-alarms.md)). `taskiem ran backup|server_check [--failed WHY]` is how the server says that its own job ran.

`taskiem people requests [add | close]` is the log of what people asked about their data, each due in 30 days. `taskiem people find|warn|delete PHONE|EMAIL|ID` deletes an account for a person who cannot sign in: look at it, write to its owner, delete it three days later (audited; [runbook](runbooks/data-requests.md)).

`taskiem people keep-number PHONE --note WHY` says a number unused for 180 days is still its owner's, once support is sure of the person: they sign in with a code without being asked "Is this a new number for you?" (audited; [runbook](runbooks/reissued-numbers.md)).

## Local development

`taskiem dev` runs every engine role in one process with the web app (when `web/dist` is built) and watches a directory:

```sh
taskiem dev --flows flows
```

- **Database.** A private Postgres cluster in `.taskiem/dev/pg`, created with the Postgres 16 installed on the machine (`initdb` and `pg_ctl` on `PATH` or in the usual Debian and Homebrew locations), on a free loopback port, stopped on exit. Or pass `--dsn` (a schema owner) to use any database. Postgres is required because the engine needs `SKIP LOCKED`, row-level security, `LISTEN/NOTIFY` and partitioning.
- **First start.** Migrates, creates a tenant and a developer account (`dev@taskiem.local`; the password is in `.taskiem/dev/state.json`), and an API key for the CLI, which it prints.
- **Hot reload.** Whenever a `*.flow.ts`, `*.wd.json` or `*.test.json` changes, changed code is built to its definition, all workflow tests run, then every changed workflow whose tests pass is deployed. A workflow with a failing test keeps its running version.

`.taskiem/` holds keys and data; it is git-ignored.
