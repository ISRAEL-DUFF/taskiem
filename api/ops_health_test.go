package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Everyone with platform health sees which job stopped; why, and saying that
// it was switched off on purpose, is an Engineer's.
func TestBackgroundJobsPage(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	w.srv.Ops = &api.OpsSettings{GrafanaURL: "https://grafana.taskiem.test"}
	exec := func(q string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO background_jobs (job, last_ok_at, last_error, error_at, some_failed, some_error, some_at) VALUES
		('push', now() - interval '3 hours', 'the push service said no', now(), 0, NULL, NULL),
		('forms', now(), NULL, NULL, 2, 'its connection ended', now()),
		('run_clean_up', now(), NULL, NULL, 0, NULL, NULL),
		('an_old_job', now() - interval '1 year', NULL, NULL, 0, NULL, NULL)`)
	exec(`INSERT INTO worker_pool_workers (pool, queue, worker_id) VALUES ('shared', 'ai', 'a')`)
	eng, key := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	content, _ := enrolOperator(t, w, "con@taskiem.test", ops.Content)
	job := func(c *opsClient, name string) map[string]any {
		t.Helper()
		for _, j := range c.must(200, "GET", "/v1/ops/health/jobs", nil)["jobs"].([]any) {
			if j := j.(map[string]any); j["job"] == name {
				return j
			}
		}
		t.Fatalf("no %s", name)
		return nil
	}
	page := eng.must(200, "GET", "/v1/ops/health/jobs", nil)
	if n := len(page["jobs"].([]any)); n != 3 { // one no longer in the code is not shown
		t.Errorf("%d jobs: %v", n, page["jobs"])
	}
	if c := page["clean_up"].(map[string]any); c["on"] != true || c["behind"] != false {
		t.Errorf("the clean-up: %v", c)
	}
	if q := page["queues"].([]any); len(q) != 1 || q[0].(map[string]any)["state"] != "ok" || page["grafana_url"] != "https://grafana.taskiem.test" {
		t.Errorf("queues, dashboards: %v %v", q, page["grafana_url"])
	}
	if j := job(eng, "push"); j["state"] != "stopped" || j["error"] != "the push service said no" {
		t.Errorf("stopped, to an Engineer: %v", j)
	}
	if j := job(eng, "forms"); j["state"] != "running" || j["some_failed"] != float64(2) || j["some_error"] != "its connection ended" {
		t.Errorf("fails for some, to an Engineer: %v", j)
	}
	if j := job(sup, "push"); j["state"] != "stopped" || j["error"] != nil {
		t.Errorf("stopped, to Support: %v", j)
	}
	if j := job(sup, "forms"); j["some_failed"] != float64(2) || j["some_error"] != nil {
		t.Errorf("fails for some, to Support: %v", j)
	}
	content.must(403, "GET", "/v1/ops/health/jobs", nil)

	const off = "/v1/ops/health/jobs/push/off"
	sup.must(403, "POST", off, map[string]any{"reason": "x", "step_up": sup.stepUp(sk, "ops.job.off", "push")})
	eng.must(403, "POST", off, map[string]any{"reason": "We stopped sending them"})
	eng.must(403, "POST", off, map[string]any{"reason": "x", "step_up": eng.stepUp(key, "ops.job.off", "forms")})
	eng.must(422, "POST", off, map[string]any{"reason": " ", "step_up": eng.stepUp(key, "ops.job.off", "push")})
	eng.must(404, "POST", "/v1/ops/health/jobs/nothing/off", map[string]any{"reason": "x"})
	eng.must(409, "POST", "/v1/ops/health/jobs/forms/off", map[string]any{"reason": "x", "step_up": eng.stepUp(key, "ops.job.off", "forms")})
	eng.must(204, "POST", off, map[string]any{"reason": "We stopped sending them", "step_up": eng.stepUp(key, "ops.job.off", "push")})
	if j := job(eng, "push"); j["state"] != "off" || j["off_why"] != "We stopped sending them" || j["off_by"] != "operator:eng@taskiem.test" {
		t.Errorf("switched off: %v", j)
	}
	if j := job(sup, "push"); j["state"] != "off" || j["off_why"] != nil {
		t.Errorf("switched off, to Support: %v", j)
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.job.off' AND target = 'push' AND actor_id = 'operator:eng@taskiem.test' AND detail->>'reason' = 'We stopped sending them'`) != 1 {
		t.Error("not in the record")
	}
}
