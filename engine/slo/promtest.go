package slo

import (
	"fmt"

	"sigs.k8s.io/yaml"
)

var sprintf = fmt.Sprintf

// The rules' unit tests for promtool test rules: scenarios that must page
// and one that must not. Expected annotations are copied from the rules,
// so the scenarios test the expressions, not the wording.

type promSeries struct {
	Series string `json:"series"`
	Values string `json:"values"`
}

type promAlert struct {
	ExpLabels      map[string]string `json:"exp_labels"`
	ExpAnnotations map[string]string `json:"exp_annotations"`
}

type promAlertTest struct {
	EvalTime  string      `json:"eval_time"`
	Alertname string      `json:"alertname"`
	ExpAlerts []promAlert `json:"exp_alerts"`
}

type promSample struct {
	Labels string  `json:"labels"`
	Value  float64 `json:"value"`
}

type promExprTest struct {
	Expr       string       `json:"expr"`
	EvalTime   string       `json:"eval_time"`
	ExpSamples []promSample `json:"exp_samples"`
}

type promTest struct {
	Name           string          `json:"name,omitempty"`
	Interval       string          `json:"interval"`
	InputSeries    []promSeries    `json:"input_series"`
	AlertRuleTests []promAlertTest `json:"alert_rule_test,omitempty"`
	ExprTests      []promExprTest  `json:"promql_expr_test,omitempty"`
}

type promTestFile struct {
	RuleFiles          []string   `json:"rule_files"`
	EvaluationInterval string     `json:"evaluation_interval"`
	Tests              []promTest `json:"tests"`
}

func annotations(alert string, labels map[string]string) map[string]string {
	for _, g := range Rules().Groups {
		for _, r := range g.Rules {
			if r.Alert != alert {
				continue
			}
			match := true
			for k, v := range r.Labels {
				if labels[k] != v {
					match = false
				}
			}
			if match {
				return r.Annotations
			}
		}
	}
	return nil
}

func expect(alert string, labels map[string]string) promAlert {
	return promAlert{ExpLabels: labels, ExpAnnotations: annotations(alert, labels)}
}

// allBurns is every burn-rate window of an SLO's alert firing, in the
// rules' order.
func allBurns(alert, name string) []promAlert {
	out := make([]promAlert, 0, len(Burns))
	for _, b := range Burns {
		out = append(out, expect(alert, map[string]string{"severity": b.Severity, "slo": name, "window": b.Long}))
	}
	return out
}

// RulesTestYAML is deploy/prometheus/taskiem-rules.test.yaml.
func RulesTestYAML() ([]byte, error) {
	const api = `taskiem_http_requests_total{route="/v1/workflows",method="GET",code="%s"}`
	burn := func(window, severity string) promAlert {
		return expect("TaskiemAPIAvailabilityBudgetBurn", map[string]string{"severity": severity, "slo": "api_availability", "window": window})
	}
	f := promTestFile{
		RuleFiles:          []string{"taskiem-rules.yaml"},
		EvaluationInterval: "1m",
		Tests: []promTest{
			{
				Name:     "2% of API requests fail for an hour: every burn-rate window fires",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: sprintf(api, "200"), Values: "0+98x80"},
					{Series: sprintf(api, "500"), Values: "0+2x80"},
					// Health checks fail too, and must not count.
					{Series: `taskiem_http_requests_total{route="/readyz",method="GET",code="503"}`, Values: "0+1000x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemAPIAvailabilityBudgetBurn", ExpAlerts: []promAlert{
					burn("1h", "page"), burn("6h", "page"), burn("1d", "ticket"), burn("3d", "ticket"),
				}}},
			},
			{
				Name:     "a healthy API and a draining pod's readiness failures do not alert",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: sprintf(api, "200"), Values: "0+100x80"},
					{Series: sprintf(api, "500"), Values: "0+0x80"},
					{Series: `taskiem_http_requests_total{route="/readyz",method="GET",code="503"}`, Values: "0+1000x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemAPIAvailabilityBudgetBurn", ExpAlerts: []promAlert{}}},
			},
			{
				Name:     "slow step dispatch on any queue burns the dispatch budget",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_step_dispatch_delay_seconds_bucket{queue="container",le="0.05"}`, Values: "0+20x80"},
					{Series: `taskiem_step_dispatch_delay_seconds_count{queue="container"}`, Values: "0+100x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemStepDispatchBudgetBurn", ExpAlerts: []promAlert{
					expect("TaskiemStepDispatchBudgetBurn", map[string]string{"severity": "page", "slo": "step_dispatch", "window": "1h"}),
					expect("TaskiemStepDispatchBudgetBurn", map[string]string{"severity": "page", "slo": "step_dispatch", "window": "6h"}),
					expect("TaskiemStepDispatchBudgetBurn", map[string]string{"severity": "ticket", "slo": "step_dispatch", "window": "1d"}),
					expect("TaskiemStepDispatchBudgetBurn", map[string]string{"severity": "ticket", "slo": "step_dispatch", "window": "3d"}),
				}}},
			},
			{
				// An hour's own ratio is NaN when nothing happened in it; the
				// 30-day figures must not be.
				Name:     "a quiet hour leaves the 30-day budget readable",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: sprintf(api, "200"), Values: "0+100x60 6000x60"},
					{Series: sprintf(api, "500"), Values: "0x120"},
				},
				ExprTests: []promExprTest{{
					Expr: `taskiem:slo_error_budget_remaining:ratio{slo="api_availability"}`, EvalTime: "120m",
					ExpSamples: []promSample{{Labels: `taskiem:slo_error_budget_remaining:ratio{slo="api_availability"}`, Value: 1}},
				}},
			},
			{
				Name:     "the scheduler stops ticking",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_scheduler_last_tick_timestamp_seconds{mode="scheduler"}`, Values: "0+60x5 300x10"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "5m", Alertname: "TaskiemSchedulerStalled", ExpAlerts: []promAlert{}},
					{EvalTime: "12m", Alertname: "TaskiemSchedulerStalled", ExpAlerts: []promAlert{expect("TaskiemSchedulerStalled", map[string]string{"severity": "page"})}},
				},
			},
			{
				Name:     "the canary keeps failing",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_canary_probes_total{result="ok"}`, Values: "0+1x10 10x20"},
					{Series: `taskiem_canary_probes_total{result="complete"}`, Values: "0x10 0+1x20"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "10m", Alertname: "TaskiemCanaryFailing", ExpAlerts: []promAlert{}},
					{EvalTime: "28m", Alertname: "TaskiemCanaryFailing", ExpAlerts: []promAlert{expect("TaskiemCanaryFailing", map[string]string{"severity": "page"})}},
				},
			},
			{
				Name:     "a queue nobody serves, in any pool",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_pool_oldest_ready_seconds{pool="shared",queue="sandbox"}`, Values: "0+60x20"},
					{Series: `taskiem_pool_oldest_ready_seconds{pool="shared",queue="container"}`, Values: "0+60x20"},
					{Series: `taskiem_pool_oldest_ready_seconds{pool="acme",queue="ai"}`, Values: "0+60x20"},
					// Served: tasks are claimed within seconds.
					{Series: `taskiem_pool_oldest_ready_seconds{pool="acme",queue="connector"}`, Values: "0+0x20"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "18m", Alertname: "TaskiemQueueBacklog", ExpAlerts: []promAlert{
					expect("TaskiemQueueBacklog", map[string]string{"severity": "page", "pool": "acme", "queue": "ai"}),
					expect("TaskiemQueueBacklog", map[string]string{"severity": "page", "pool": "shared", "queue": "container"}),
					expect("TaskiemQueueBacklog", map[string]string{"severity": "page", "pool": "shared", "queue": "sandbox"}),
				}}},
			},
			{
				Name:     "2% of webhook deliveries are answered with a 5xx: every burn-rate window fires",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_ingest_deliveries_total{kind="webhook",result="200"}`, Values: "0+98x80"},
					{Series: `taskiem_ingest_deliveries_total{kind="connector",result="502"}`, Values: "0+2x80"},
					// Schedules are not deliveries from outside, and do not count.
					{Series: `taskiem_ingest_deliveries_total{kind="schedule",result="500"}`, Values: "0+1000x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemWebhookIngestBudgetBurn", ExpAlerts: allBurns("TaskiemWebhookIngestBudgetBurn", "webhook_ingest")}},
			},
			{
				// A 4xx is the sender's problem (a bad signature, a limit).
				Name:     "refused webhook deliveries do not burn the ingest budget",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_ingest_deliveries_total{kind="webhook",result="200"}`, Values: "0+50x80"},
					{Series: `taskiem_ingest_deliveries_total{kind="webhook",result="401"}`, Values: "0+50x80"},
					{Series: `taskiem_ingest_deliveries_total{kind="webhook",result="500"}`, Values: "0x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemWebhookIngestBudgetBurn", ExpAlerts: []promAlert{}}},
			},
			{
				Name:     "half of API requests take over a second: the latency budget burns",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_http_request_duration_seconds_bucket{route="/v1/workflows",method="GET",le="1"}`, Values: "0+50x80"},
					{Series: `taskiem_http_request_duration_seconds_count{route="/v1/workflows",method="GET"}`, Values: "0+100x80"},
					// A run's stream stays open by design, and does not count.
					{Series: `taskiem_http_request_duration_seconds_bucket{route="/v1/runs/{run}/stream",method="GET",le="1"}`, Values: "0x80"},
					{Series: `taskiem_http_request_duration_seconds_count{route="/v1/runs/{run}/stream",method="GET"}`, Values: "0+1000x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemAPILatencyBudgetBurn", ExpAlerts: allBurns("TaskiemAPILatencyBudgetBurn", "api_latency")}},
			},
			{
				Name:     "most runs wait over 5 seconds for their first step: the run-start budget burns",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_run_start_seconds_bucket{le="5"}`, Values: "0+20x80"},
					{Series: `taskiem_run_start_seconds_count`, Values: "0+100x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemRunStartBudgetBurn", ExpAlerts: allBurns("TaskiemRunStartBudgetBurn", "run_start")}},
			},
			{
				Name:     "most timers fire over 5 seconds late: the scheduler budget burns",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_scheduler_lateness_seconds_bucket{le="5"}`, Values: "0+20x80"},
					{Series: `taskiem_scheduler_lateness_seconds_count`, Values: "0+100x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemSchedulerTimelinessBudgetBurn", ExpAlerts: allBurns("TaskiemSchedulerTimelinessBudgetBurn", "scheduler_timeliness")}},
			},
			{
				Name:     "timers on time do not alert",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_scheduler_lateness_seconds_bucket{le="5"}`, Values: "0+100x80"},
					{Series: `taskiem_scheduler_lateness_seconds_count`, Values: "0+100x80"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "70m", Alertname: "TaskiemSchedulerTimelinessBudgetBurn", ExpAlerts: []promAlert{}}},
			},
			{
				// One a minute: 15 in 15 minutes, over the 10 allowed, and it
				// must last 15 minutes before anyone is told.
				Name:     "leases keep expiring",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_lease_expiries_total{kind="task"}`, Values: "0+1x50"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "8m", Alertname: "TaskiemLeaseExpiries", ExpAlerts: []promAlert{}},
					{EvalTime: "45m", Alertname: "TaskiemLeaseExpiries", ExpAlerts: []promAlert{expect("TaskiemLeaseExpiries", map[string]string{"severity": "ticket"})}},
				},
			},
			{
				Name:     "a few leases expiring in a deploy do not alert",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_lease_expiries_total{kind="task"}`, Values: "0+1x5 5x45"},
				},
				AlertRuleTests: []promAlertTest{{EvalTime: "45m", Alertname: "TaskiemLeaseExpiries", ExpAlerts: []promAlert{}}},
			},
			{
				Name:     "the canary stops probing",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_canary_probes_total{result="ok"}`, Values: "0+1x10 10x50"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "20m", Alertname: "TaskiemCanaryStopped", ExpAlerts: []promAlert{}},
					{EvalTime: "50m", Alertname: "TaskiemCanaryStopped", ExpAlerts: []promAlert{expect("TaskiemCanaryStopped", map[string]string{"severity": "ticket"})}},
				},
			},
			{
				Name:     "a Taskiem pod cannot be scraped",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `up{job="taskiem-api",instance="a"}`, Values: "1x5 0x30"},
					{Series: `up{job="taskiem-api",instance="b"}`, Values: "1x35"},
					// Someone else's target is not Taskiem's alert.
					{Series: `up{job="postgres",instance="c"}`, Values: "0x35"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "10m", Alertname: "TaskiemTargetDown", ExpAlerts: []promAlert{}},
					{EvalTime: "25m", Alertname: "TaskiemTargetDown", ExpAlerts: []promAlert{
						expect("TaskiemTargetDown", map[string]string{"severity": "ticket", "job": "taskiem-api", "instance": "a"}),
					}},
				},
			},
			{
				Name:     "the retention purge falls behind on one scheduler",
				Interval: "1m",
				InputSeries: []promSeries{
					// Overdue from 5h50m, growing; the other scheduler last
					// measured an empty backlog.
					{Series: `taskiem_retention_purge_oldest_overdue_seconds{instance="a"}`, Values: "21000+60x60"},
					{Series: `taskiem_retention_purge_oldest_overdue_seconds{instance="b"}`, Values: "0x60"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "20m", Alertname: "TaskiemRetentionPurgeBehind", ExpAlerts: []promAlert{}},
					{EvalTime: "50m", Alertname: "TaskiemRetentionPurgeBehind", ExpAlerts: []promAlert{expect("TaskiemRetentionPurgeBehind", map[string]string{"severity": "ticket"})}},
				},
			},
			{
				Name:     "a business is charged twice, until someone deals with it; the other money alarms stay down",
				Interval: "1m",
				InputSeries: []promSeries{
					// Two pods read the same database.
					{Series: `taskiem_money_alarms_open{kind="charged_twice",instance="a"}`, Values: "0x10 1x20 0x20"},
					{Series: `taskiem_money_alarms_open{kind="charged_twice",instance="b"}`, Values: "0x10 1x20 0x20"},
					{Series: `taskiem_money_alarms_open{kind="no_owner",instance="a"}`, Values: "0x50"},
					{Series: `taskiem_money_alarms_open{kind="closed_wallet",instance="a"}`, Values: "0x50"},
					{Series: `taskiem_money_alarms_open{kind="records_differ",instance="a"}`, Values: "0x50"},
					{Series: `taskiem_money_alarms_open{kind="app_untold",instance="a"}`, Values: "0x50"},
					{Series: `taskiem_money_alarms_open{kind="group_back",instance="a"}`, Values: "0x50"},
					{Series: `taskiem_money_alarms_open{kind="group_out",instance="a"}`, Values: "0x50"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "5m", Alertname: "TaskiemBusinessChargedTwice", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemBusinessChargedTwice", ExpAlerts: []promAlert{expect("TaskiemBusinessChargedTwice", map[string]string{"severity": "ticket"})}},
					{EvalTime: "20m", Alertname: "TaskiemMoneyNoOwner", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemClosedAccountMoney", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemRecordsDiffer", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemAppPaymentUntold", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemGroupMoneyBack", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemGroupPaymentStuck", ExpAlerts: []promAlert{}},
					{EvalTime: "40m", Alertname: "TaskiemBusinessChargedTwice", ExpAlerts: []promAlert{}},
				},
			},
			{
				Name:     "a money job stops and it pages, by its name; another job is a ticket, and one that runs is neither",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_job_stopped{background_job="matching",money="yes",instance="a"}`, Values: "0x10 1x30"},
					{Series: `taskiem_job_stopped{background_job="billing",money="yes",instance="a"}`, Values: "0x40"},
					{Series: `taskiem_job_stopped{background_job="push",money="no",instance="a"}`, Values: "0x10 1x30"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "9m", Alertname: "TaskiemMoneyJobStopped", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemMoneyJobStopped", ExpAlerts: []promAlert{expect("TaskiemMoneyJobStopped", map[string]string{"severity": "page", "background_job": "matching"})}},
					{EvalTime: "9m", Alertname: "TaskiemJobStopped", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemJobStopped", ExpAlerts: []promAlert{expect("TaskiemJobStopped", map[string]string{"severity": "ticket", "background_job": "push"})}},
				},
			},
			{
				Name:     "WhatsApp goes down and it pages; Telegram down is a ticket, as is a texts provider whose money runs out",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_channel_down{channel="whatsapp",main="yes",instance="a"}`, Values: "0x10 1x30"},
					{Series: `taskiem_channel_down{channel="email",main="yes",instance="a"}`, Values: "0x40"},
					{Series: `taskiem_channel_down{channel="telegram",main="no",instance="a"}`, Values: "0x10 1x30"},
					{Series: `taskiem_channel_warns{channel="sms_termii",instance="a"}`, Values: "0x10 1x30"},
					{Series: `taskiem_channel_warns{channel="email",instance="a"}`, Values: "0x40"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "9m", Alertname: "TaskiemChannelDown", ExpAlerts: []promAlert{}},
					{EvalTime: "15m", Alertname: "TaskiemChannelDown", ExpAlerts: []promAlert{expect("TaskiemChannelDown", map[string]string{"severity": "page", "channel": "whatsapp"})}},
					{EvalTime: "15m", Alertname: "TaskiemOtherChannelDown", ExpAlerts: []promAlert{expect("TaskiemOtherChannelDown", map[string]string{"severity": "ticket", "channel": "telegram"})}},
					{EvalTime: "15m", Alertname: "TaskiemChannelWarns", ExpAlerts: []promAlert{}},
					{EvalTime: "30m", Alertname: "TaskiemChannelWarns", ExpAlerts: []promAlert{expect("TaskiemChannelWarns", map[string]string{"severity": "ticket", "channel": "sms_termii"})}},
				},
			},
			{
				Name:     "orders wait and it pages, copies that wait are a ticket, and a webhook that is lost is neither",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_stuck_work{kind="orders",alarm="page",instance="a"}`, Values: "0x10 3x40"},
					{Series: `taskiem_stuck_work{kind="bill_copies",alarm="ticket",instance="a"}`, Values: "0x10 1x40"},
					{Series: `taskiem_stuck_work{kind="webhooks",alarm="none",instance="a"}`, Values: "2x50"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "9m", Alertname: "TaskiemOrdersStuck", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemOrdersStuck", ExpAlerts: []promAlert{expect("TaskiemOrdersStuck", map[string]string{"severity": "page", "kind": "orders"})}},
					{EvalTime: "9m", Alertname: "TaskiemWorkStuck", ExpAlerts: []promAlert{}},
					{EvalTime: "30m", Alertname: "TaskiemWorkStuck", ExpAlerts: []promAlert{expect("TaskiemWorkStuck", map[string]string{"severity": "ticket", "kind": "bill_copies"})}},
				},
			},
			{
				Name:     "a connected service stops answering, and the server's own keys fail or end",
				Interval: "1m",
				InputSeries: []promSeries{
					{Series: `taskiem_service_failing{connector="paystack",instance="a"}`, Values: "0x10 1x40"},
					{Series: `taskiem_service_failing{connector="gmail",instance="a"}`, Values: "0x50"},
					{Series: `taskiem_server_key_trouble{key="root_key",urgent="yes",instance="a"}`, Values: "0x10 1x40"},
					{Series: `taskiem_server_key_trouble{key="data_tables",urgent="no",instance="a"}`, Values: "0x10 1x40"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "9m", Alertname: "TaskiemServiceFailing", ExpAlerts: []promAlert{}},
					{EvalTime: "20m", Alertname: "TaskiemServiceFailing", ExpAlerts: []promAlert{expect("TaskiemServiceFailing", map[string]string{"severity": "ticket", "connector": "paystack"})}},
					{EvalTime: "15m", Alertname: "TaskiemServerKeyFailing", ExpAlerts: []promAlert{expect("TaskiemServerKeyFailing", map[string]string{"severity": "page", "key": "root_key"})}},
					{EvalTime: "30m", Alertname: "TaskiemServerKeyEnds", ExpAlerts: []promAlert{expect("TaskiemServerKeyEnds", map[string]string{"severity": "ticket", "key": "data_tables"})}},
				},
			},
			{
				Name: "people chats' storage grows past its line",
				// A sample every 5 minutes: Prometheus counts a sample as current
				// for 5 minutes only, so hourly samples would leave the rule
				// without a value for most of each hour and its "for: 1h" would
				// never be met.
				Interval: "5m",
				InputSeries: []promSeries{
					// 60 GiB for a day, then growing 100 MiB every 5 minutes
					// (about 28 GiB a day); with 1 GiB of messages, still under
					// 150 GiB at 40h, so only the growth sets it off.
					{Series: `taskiem_people_storage_bytes{table="people_files",instance="a"}`, Values: "64424509440x288 64424509440+104857600x288"},
					{Series: `taskiem_people_storage_bytes{table="people_messages",instance="a"}`, Values: "1073741824x600"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "20h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{}},
					{EvalTime: "40h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{expect("TaskiemPeopleStorageLarge", map[string]string{"severity": "ticket"})}},
				},
			},
			{
				Name: "groups' storage counts with people chats'",
				// Every 5 minutes, as above, so "for: 1h" holds.
				Interval: "5m",
				InputSeries: []promSeries{
					// People chats steady at 100 GiB, groups' files steady at
					// 40 GiB: 140 GiB, under the line and not growing. From 30h
					// groups' files grow 50 MiB every 5 minutes (about 14 GiB
					// a day): past 150 GiB within the day, and over 8 GiB more.
					{Series: `taskiem_people_storage_bytes{table="people_files",instance="a"}`, Values: "107374182400x600"},
					{Series: `taskiem_people_storage_bytes{table="group_files",instance="a"}`, Values: "42949672960x360 42949672960+52428800x240"},
					{Series: `taskiem_people_storage_bytes{table="group_messages",instance="a"}`, Values: "1073741824x600"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "29h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{}},
					{EvalTime: "49h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{expect("TaskiemPeopleStorageLarge", map[string]string{"severity": "ticket"})}},
				},
			},
			{
				Name: "two pods report the same tables, counted once",
				// Every 5 minutes, as above, so "for: 1h" holds.
				Interval: "5m",
				InputSeries: []promSeries{
					// Each of two pods reports people chats' files at 80 GiB for
					// 40h, then 151 GiB; groups' files at 1 GiB growing 25 MiB
					// every 5 minutes (about 7 GiB a day). Added up across pods
					// that would be 160 GiB and 14 GiB a day, past both lines
					// from the start; counted once a table it is under both
					// until the files pass 150 GiB at 40h.
					{Series: `taskiem_people_storage_bytes{table="people_files",instance="a"}`, Values: "85899345920x480 162134446080x120"},
					{Series: `taskiem_people_storage_bytes{table="people_files",instance="b"}`, Values: "85899345920x480 162134446080x120"},
					{Series: `taskiem_people_storage_bytes{table="group_files",instance="a"}`, Values: "1073741824+26214400x600"},
					{Series: `taskiem_people_storage_bytes{table="group_files",instance="b"}`, Values: "1073741824+26214400x600"},
				},
				AlertRuleTests: []promAlertTest{
					{EvalTime: "10h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{}},
					{EvalTime: "39h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{}},
					{EvalTime: "49h", Alertname: "TaskiemPeopleStorageLarge", ExpAlerts: []promAlert{expect("TaskiemPeopleStorageLarge", map[string]string{"severity": "ticket"})}},
				},
			},
		},
	}
	b, err := yaml.Marshal(f)
	if err != nil {
		return nil, err
	}
	head := "# Generated by go generate ./engine/slo. Do not edit.\n# promtool test rules deploy/prometheus/taskiem-rules.test.yaml\n"
	return append([]byte(head), b...), nil
}
