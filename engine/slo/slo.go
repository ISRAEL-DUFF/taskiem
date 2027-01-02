// Package slo holds Taskiem's service-level objectives as code (spec 15.3,
// Phase 4 P4-4, decision 0023). From one list it generates the Prometheus
// recording and multi-window, multi-burn-rate alerting rules and the
// Grafana dashboard shipped under deploy/ and in the Helm chart; a test
// keeps the committed files, the runbooks in docs/reliability.md and the
// engine's metrics in step with it. Regenerate with go generate ./engine/slo.
package slo

//go:generate go run ./gen

import (
	"fmt"
	"strings"
)

// RunbookBase is where alerts' runbook_url points; the Helm chart lets an
// operator replace it (prometheusRule.runbookBaseURL).
const RunbookBase = "https://github.com/israel-duff/taskiem/blob/main/docs/reliability.md"

// Period is the SLO window: error budgets are per rolling 30 days.
const Period = "30d"

// SLO is one objective. Its SLI is the share of good events: Errors and
// Total are PromQL selectors (or expressions) of counters whose rate()
// gives bad and all events. For latency SLOs, Good is a histogram bucket
// selector and errors are Total minus Good.
type SLO struct {
	// Name is the slo label and the runbook anchor (runbook-<name with dashes>).
	Name, Title string
	// Description says exactly what is measured, for the dashboard.
	Description string
	// Target is the objective, e.g. 0.999.
	Target float64
	// Errors, Good and Total: see SLO.
	Errors, Good, Total string
	// Alert is the alert's name; it pages on fast burn and opens a ticket
	// on slow burn.
	Alert string
}

// excluded are routes outside the API SLIs: probes, the status page itself,
// and streams that stay open by design.
const excluded = `route!~"/healthz|/readyz|/status|/status.json|/status/feed.atom|/v1/runs/\\{run\\}/stream"`

// SLOs are Taskiem's objectives. Spec 15.3 sets the first (99.9% monthly
// API and webhook availability) and the dispatch latency (p95 under 50
// ms); the others are ours (decision 0023).
var SLOs = []SLO{
	{
		Name: "api_availability", Title: "API availability", Target: 0.999, Alert: "TaskiemAPIAvailabilityBudgetBurn",
		Description: "Share of API requests (every route but probes, the status page and run streams) answered without a 5xx.",
		Errors:      `taskiem_http_requests_total{` + excluded + `,code=~"5.."}`,
		Total:       `taskiem_http_requests_total{` + excluded + `}`,
	},
	{
		Name: "api_latency", Title: "API latency", Target: 0.99, Alert: "TaskiemAPILatencyBudgetBurn",
		Description: "Share of API requests (same routes) answered within 1 second.",
		Good:        `taskiem_http_request_duration_seconds_bucket{` + excluded + `,le="1"}`,
		Total:       `taskiem_http_request_duration_seconds_count{` + excluded + `}`,
	},
	{
		Name: "webhook_ingest", Title: "Webhook ingest", Target: 0.999, Alert: "TaskiemWebhookIngestBudgetBurn",
		Description: "Share of webhook and connector-event deliveries answered without a 5xx (a 4xx is the sender's problem: bad signature, limits).",
		Errors:      `taskiem_ingest_deliveries_total{kind=~"webhook|connector",result=~"5.."}`,
		Total:       `taskiem_ingest_deliveries_total{kind=~"webhook|connector"}`,
	},
	{
		Name: "run_start", Title: "Run start latency", Target: 0.99, Alert: "TaskiemRunStartBudgetBurn",
		Description: "Share of runs whose first worker step is claimed within 5 seconds of the trigger being accepted.",
		Good:        `taskiem_run_start_seconds_bucket{le="5"}`,
		Total:       `taskiem_run_start_seconds_count`,
	},
	{
		Name: "step_dispatch", Title: "Step dispatch latency", Target: 0.95, Alert: "TaskiemStepDispatchBudgetBurn",
		Description: "Share of steps, on every queue and in every worker pool, claimed within 50 ms of becoming ready (spec 15.3: p95 under 50 ms).",
		Good:        `taskiem_step_dispatch_delay_seconds_bucket{le="0.05"}`,
		Total:       `taskiem_step_dispatch_delay_seconds_count`,
	},
	{
		Name: "scheduler_timeliness", Title: "Scheduler timeliness", Target: 0.99, Alert: "TaskiemSchedulerTimelinessBudgetBurn",
		Description: "Share of timers and schedules fired within 5 seconds of being due.",
		Good:        `taskiem_scheduler_lateness_seconds_bucket{le="5"}`,
		Total:       `taskiem_scheduler_lateness_seconds_count`,
	},
}

// Windows are the rate windows recorded for every SLO.
var Windows = []string{"5m", "30m", "1h", "2h", "6h", "1d", "3d"}

// BurnRule is one multi-window burn-rate condition (Google SRE workbook,
// "Alerting on SLOs", table 5-8): both windows must burn faster than Rate.
type BurnRule struct {
	Long, Short string
	Rate        float64
	Severity    string // page | ticket
}

// Burns are the alerting conditions every SLO gets: 2% of the 30-day
// budget in an hour or 5% in six hours pages; 10% in three days or a
// steady burn of the whole budget opens a ticket.
var Burns = []BurnRule{
	{"1h", "5m", 14.4, "page"},
	{"6h", "30m", 6, "page"},
	{"1d", "2h", 3, "ticket"},
	{"3d", "6h", 1, "ticket"},
}

// Anchor is the runbook section's anchor for an alert.
func Anchor(alert string) string { return "runbook-" + strings.ToLower(alert) }

// RunbookURL is an alert's runbook.
func RunbookURL(alert string) string { return RunbookBase + "#" + Anchor(alert) }

// ErrorRatio is the PromQL for an SLO's error ratio over a window.
func (s SLO) ErrorRatio(window string) string {
	total := fmt.Sprintf("sum(rate(%s[%s]))", s.Total, window)
	if s.Errors != "" {
		return fmt.Sprintf("sum(rate(%s[%s])) / %s", s.Errors, window, total)
	}
	return fmt.Sprintf("1 - sum(rate(%s[%s])) / %s", s.Good, window, total)
}

// Record is the recording rule name for an SLO's error ratio over a window.
func Record(window string) string { return "taskiem:slo_errors:ratio_rate" + window }

// Alert is a non-SLO alert: a symptom an SLO cannot see quickly enough or
// at all (nothing to measure when nothing runs).
type Alert struct {
	Name, Expr, For, Severity, Summary, Description string
}

// Alerts are the alerts beside the burn rates.
var Alerts = []Alert{
	{
		Name: "TaskiemCanaryFailing", Severity: "page", For: "0m",
		Summary:     "The synthetic canary has not completed a run in 15 minutes",
		Description: "Five or more canary probes failed in 15 minutes and none passed: a webhook through the public hooks URL did not become a finished run. Customers' runs are probably affected.",
		Expr:        `sum(increase(taskiem_canary_probes_total{result!="ok"}[15m])) >= 5 unless sum(increase(taskiem_canary_probes_total{result="ok"}[15m])) > 0`,
	},
	{
		Name: "TaskiemCanaryStopped", Severity: "ticket", For: "15m",
		Summary:     "The synthetic canary stopped probing",
		Description: "No canary probes ran in 15 minutes although the canary is configured. The availability signal it gives (and the status page's automatic check) is missing.",
		Expr:        `sum(increase(taskiem_canary_probes_total[15m])) == 0`,
	},
	{
		Name: "TaskiemSchedulerStalled", Severity: "page", For: "2m",
		Summary:     "No scheduler has completed a tick in 2 minutes",
		Description: "Timers, schedules, lease recovery, the orchestrator sweep and admission of queued runs have stopped (or no scheduler is running).",
		Expr:        `(time() - max(taskiem_scheduler_last_tick_timestamp_seconds{mode="scheduler"}) > 120) or absent(taskiem_scheduler_last_tick_timestamp_seconds{mode="scheduler"})`,
	},
	{
		Name: "TaskiemQueueBacklog", Severity: "page", For: "5m",
		Summary:     "Steps have waited over 10 minutes in a queue",
		Description: "The oldest ready task in a queue of a worker pool is over 10 minutes old: that pool's workers for the queue are down, stuck, saturated or were never started. The dispatch SLO only sees steps that are claimed, so this catches a queue or pool nobody serves.",
		Expr:        `max by (pool, queue) (taskiem_pool_oldest_ready_seconds) > 600`,
	},
	{
		Name: "TaskiemLeaseExpiries", Severity: "ticket", For: "15m",
		Summary:     "Task leases are expiring",
		Description: "More than 10 task or timer leases were recovered after expiring in 15 minutes: processes are dying or being killed before they drain.",
		Expr:        `sum(increase(taskiem_lease_expiries_total[15m])) > 10`,
	},
	{
		Name: "TaskiemRetentionPurgeBehind", Severity: "ticket", For: "30m",
		Summary:     "Runs past retention have waited over 6 hours to be purged",
		Description: "The oldest run past its retention date has not been archived and deleted for over 6 hours (a healthy purge takes minutes): the archive is refusing writes, a run keeps failing to purge, or purging cannot keep up. Personal data is kept past its retention, and run_events grows.",
		Expr:        `max(taskiem_retention_purge_oldest_overdue_seconds) > 21600`,
	},
	{
		Name: "TaskiemFormUnderAttack", Severity: "ticket", For: "0m",
		Summary:     "A form is over its own submission limit",
		Description: "The form host turned away submissions because a form went over its limit for every address together (500 an hour after a burst of 100): someone may be flooding it. The form now asks for a phone code first for an hour, and its business's owners are alerted.",
		Expr:        `sum(increase(taskiem_form_limit_trips_total[15m])) > 0`,
	},
	// Every pod measures the same tables (taskiem_people_storage_bytes is a
	// gauge of the database, not of the pod): one figure a table, however
	// many pods are scraped.
	{
		Name: "TaskiemPeopleStorageLarge", Severity: "ticket", For: "1h",
		Summary:     "People chats and groups take over 150 GiB, or grew over 8 GiB in a day",
		Description: "People chats and groups are kept until the people delete them (decision 0069), so their tables only grow; a group keeps one copy of its messages and files (5b). Together they take over 150 GiB on disk, or grew by over 8 GiB in a day: plan the database's disk, and whether photos and files leave Postgres for object storage.",
		Expr:        `sum(max by (table) (taskiem_people_storage_bytes)) > 161061273600 or (sum(max by (table) (taskiem_people_storage_bytes)) - sum(max by (table) (taskiem_people_storage_bytes offset 1d))) > 8589934592`,
	},
	// The money alarms (engine/moneywatch), the database's figures, which
	// every pod says alike. Each stays up until someone deals with it.
	{
		Name: "TaskiemBusinessChargedTwice", Severity: "ticket", For: "0m",
		Summary:     "A business paid Taskiem twice",
		Description: "A business paid an invoice that was already paid, or cancelled. The payment changed nothing for it, so it is owed back. Up until someone refunds it and says so (Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="charged_twice"}) > 0`,
	},
	{
		Name: "TaskiemMoneyNoOwner", Severity: "ticket", For: "0m",
		Summary:     "Money came in for a wallet nobody holds",
		Description: "Money reached a wallet at iswallet, under Taskiem's client, that no business or person on Taskiem holds: a closed account, or a connection removed by hand. Up until someone finds whose it is and says so (Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="no_owner"}) > 0`,
	},
	{
		Name: "TaskiemClosedAccountMoney", Severity: "ticket", For: "0m",
		Summary:     "An account was closed with money in its wallet",
		Description: "Moderators closed a person's account while its Taskiem wallet held money, or could not say that it was empty. The money is still the person's. Up until someone pays it out and says so (Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="closed_wallet"}) > 0`,
	},
	{
		Name: "TaskiemRecordsDiffer", Severity: "ticket", For: "0m",
		Summary:     "A day of Taskiem's money records does not agree with the payment company's",
		Description: "The daily check found payments that iswallet or Paystack has and Taskiem does not, or the other way round, or could not look at all. Up until someone looks into it and says so (Records check and Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="records_differ"}) > 0`,
	},
	{
		Name: "TaskiemAppPaymentUntold", Severity: "ticket", For: "0m",
		Summary:     "A company was paid in its app and never answered",
		Description: "A person paid a company in its app, and the company's system did not say for a day that it has the payment. The money is in the company's wallet, and the person was sent to the company. Up until someone reaches the company and says so (Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="app_untold"}) > 0`,
	},
	{
		Name: "TaskiemGroupMoneyBack", Severity: "ticket", For: "0m",
		Summary:     "Money a group owes back to someone has not gone",
		Description: "A bill a group was paying together ended, or a payment came too late for it, and the money has not gone back to the person who paid for a day, or cannot go. It is still in the group's wallet. Up until someone deals with it and says so (Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="group_back"}) > 0`,
	},
	{
		Name: "TaskiemGroupPaymentStuck", Severity: "ticket", For: "0m",
		Summary:     "A payment a group agreed to has not gone",
		Description: "A group paid a bill together and agreed to send the money, and for a day and a half the bank has not taken it, or does not say whether it arrived; or it took a larger fee than the bill held. Up until someone deals with it and says so (Money alarms in the staff console).",
		Expr:        `max(taskiem_money_alarms_open{kind="group_out"}) > 0`,
	},
	{
		Name: "TaskiemMoneyJobStopped", Severity: "page", For: "2m",
		Summary:     "A background job that moves or counts money has stopped",
		Description: "A background job that moves or counts money has not finished a round for 15 minutes to an hour, by the job: payments wait, or are not seen. Background jobs in the staff console lists the jobs, and why one cannot finish.",
		Expr:        `max by (background_job) (taskiem_job_stopped{money="yes"}) > 0`,
	},
	{
		Name: "TaskiemJobStopped", Severity: "ticket", For: "2m",
		Summary:     "A background job has stopped",
		Description: "A background job that does not move money has not finished a round for 15 minutes to a day and a half, by the job: messages, orders, forms, copies or the backup wait. Background jobs in the staff console lists the jobs, and why one cannot finish.",
		Expr:        `max by (background_job) (taskiem_job_stopped{money="no"}) > 0`,
	},
	{
		Name: "TaskiemChannelDown", Severity: "page", For: "1m",
		Summary:     "WhatsApp, texts or email are down",
		Description: "A service that sign-in codes and most messages go by has not answered for some minutes, refuses what Taskiem sends, or is no longer set up on the server. Message channels in the staff console says which, since when, and what it answers.",
		Expr:        `max by (channel) (taskiem_channel_down{main="yes"}) > 0`,
	},
	{
		Name: "TaskiemOtherChannelDown", Severity: "ticket", For: "1m",
		Summary:     "Telegram, Slack, email in or USSD are down",
		Description: "A service that carries some messages has not answered for some minutes, refuses what Taskiem sends, or is no longer set up on the server. Message channels in the staff console says which, since when, and what it answers.",
		Expr:        `max by (channel) (taskiem_channel_down{main="no"}) > 0`,
	},
	{
		Name: "TaskiemChannelWarns", Severity: "ticket", For: "10m",
		Summary:     "A service that carries messages will not work for long",
		Description: "The money left with a texts provider runs out, Meta warns of the shared WhatsApp number, or message templates wait to be submitted or put right. Message channels in the staff console says what.",
		Expr:        `max by (channel) (taskiem_channel_warns) > 0`,
	},
	{
		Name: "TaskiemOrdersStuck", Severity: "page", For: "5m",
		Summary:     "Orders or forms are not taken in",
		Description: "Orders placed on businesses' pages, or forms filled in, have waited over 10 minutes to be taken in: the customers have had no answer. Stuck work in the staff console says whose, and since when.",
		Expr:        `max by (kind) (taskiem_stuck_work{alarm="page"}) > 0`,
	},
	{
		Name: "TaskiemWorkStuck", Severity: "ticket", For: "10m",
		Summary:     "Work has waited too long",
		Description: "Emails to businesses are not taken in, copies between linked businesses fail again and again, files of deleted forms are not deleted, data table keys are not renewed, or something sent to a business could not be read. Stuck work in the staff console says whose, and since when.",
		Expr:        `max by (kind) (taskiem_stuck_work{alarm="ticket"}) > 0`,
	},
	{
		Name: "TaskiemServiceFailing", Severity: "ticket", For: "5m",
		Summary:     "A connected service does not answer",
		Description: "Most calls to a service that businesses connect, for more than one of them, got no answer in the last hour. Connected services in the staff console says which, since when, and how it fails.",
		Expr:        `max by (connector) (taskiem_service_failing) > 0`,
	},
	{
		Name: "TaskiemServerKeyFailing", Severity: "page", For: "1m",
		Summary:     "One of the server's own keys does not work, or ends within a week",
		Description: "The key that seals every secret does not open them, the Xenibase key for data tables is refused, or one of the two, or the model that hears voice notes, ends within a week. Connected services in the staff console says which.",
		Expr:        `max by (key) (taskiem_server_key_trouble{urgent="yes"}) > 0`,
	},
	{
		Name: "TaskiemServerKeyEnds", Severity: "ticket", For: "10m",
		Summary:     "One of the server's own keys ends within a month",
		Description: "The Xenibase key for data tables, or the model that hears voice notes, ends within a month and is to be replaced before. Connected services in the staff console says which, and when.",
		Expr:        `max by (key) (taskiem_server_key_trouble{urgent="no"}) > 0`,
	},
	{
		Name: "TaskiemTargetDown", Severity: "ticket", For: "10m",
		Summary:     "A Taskiem pod's metrics cannot be scraped",
		Description: "Prometheus cannot scrape a Taskiem pod. If it serves traffic, the API and ingest SLIs miss its requests.",
		Expr:        `up{job=~".*taskiem.*"} == 0`,
	},
}

// AllAlerts lists every alert name, burn-rate alerts first.
func AllAlerts() []string {
	var out []string
	for _, s := range SLOs {
		out = append(out, s.Alert)
	}
	for _, a := range Alerts {
		out = append(out, a.Name)
	}
	return out
}
