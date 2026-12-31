import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// A business's automation on the real server
// (docs/operator-console.md#automation-of-a-business): what failed and why
// in kind, what waits for a yes, and asking the business to act.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);

let support: Page;
let shop = "";
let failed = "";

test.beforeAll(async ({ browser }) => {
  // The business the demo owner is in, who may approve and connect.
  shop = sql(`SELECT m.tenant_id FROM memberships m JOIN users u ON u.id = m.user_id JOIN tenants t ON t.id = m.tenant_id WHERE u.email = 'owner@e2e.test' AND m.role = 'owner' AND t.kind <> 'personal' LIMIT 1`);
  const flow = sql(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES (gen_random_uuid(), '${shop}', 'Hidden ${stamp}', gen_random_uuid()) RETURNING id`);
  sql(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ('${flow}', '${shop}', 1, '{}', sha256('x'))`);
  const run = (status: string, ended: string) =>
    sql(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, status, ended_at) VALUES (gen_random_uuid(), '${shop}', '${flow}', 1, 'prod', now() - interval '1 hour', '${status}', ${ended}) RETURNING id`);
  const event = (id: string, seq: number, type: string, step: string, payload: object) =>
    sql(`INSERT INTO run_events (tenant_id, run_id, run_started_at, seq, type, step_id, payload, recorded_at) SELECT tenant_id, id, started_at, ${seq}, '${type}', '${step}', '${JSON.stringify(payload)}', now() FROM runs WHERE id = '${id}'`);
  failed = run("failed", "now()");
  event(failed, 1, "StepScheduled", "hidden_a", { kind: "connector", connector: "paystack@1", action: "verify_transaction" });
  event(failed, 2, "StepCompleted", "hidden_a", { output: "hidden" });
  event(failed, 3, "StepScheduled", "hidden_b", { kind: "connector", connector: "gmail@1", action: "send_email" });
  event(failed, 4, "StepFailed", "hidden_b", { error: { kind: "fatal", message: "http 401: hidden words" } });
  const waits = run("waiting", "NULL");
  event(waits, 1, "ApprovalRequested", "hidden_c", {});
  sql(`INSERT INTO approvals (tenant_id, run_id, step_id, policy, required, subject, requested_at, status, levels, level) VALUES ('${shop}', '${waits}', 'hidden_c', 'p', 1, '{}', now() - interval '2 days', 'open', '[]', 1)`);
  sql(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) VALUES (gen_random_uuid(), '${shop}', 'prod', 'gmail', 'hidden-${stamp}', 'oauth2', 'expired')`);
  support = await enrol(browser, invite(`uche-${stamp}@taskiem.test`, "support"), 1280);
});

test.afterAll(() => {
  // Runs with no whole history are not for the server to replay.
  sql(`DELETE FROM approvals WHERE run_id IN (SELECT r.id FROM runs r JOIN workflows w ON w.id = r.workflow_id WHERE w.name = 'Hidden ${stamp}')`);
  sql(`DELETE FROM runs WHERE workflow_id IN (SELECT id FROM workflows WHERE name = 'Hidden ${stamp}')`);
});

test("Support sees what failed in a business, and the run's steps", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  await support.getByRole("link", { name: "Its workflows, runs and connections" }).click();
  await expect(support.getByRole("heading", { name: "Workflows, runs and connections", level: 1 })).toBeVisible();
  await expect(support.getByTestId("ops-trouble")).toContainText("Gmail refused the business’s connection");
  await expect(support.getByText(/hidden/i)).toHaveCount(0);
  await check(support, "work", 1280);
  await support.goto(`${base}/ops/runs`);
  await support.getByLabel("A run’s id or address").fill(`https://taskiem.com/runs/${failed}`);
  await support.getByRole("button", { name: "Find" }).click();
  await expect(support.getByTestId("ops-run-steps").getByRole("listitem")).toHaveText([/^Paystack, verify transaction: Done/, /^Gmail, send email: Failed/]);
  await expect(support.getByText(/hidden/i)).toHaveCount(0);
  await check(support, "run", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
  await check(support, "run", 390);
});

test("and asks the business to approve, and to connect a service again", async () => {
  await support.goto(`${base}/ops/tenants/${shop}/work`);
  const waits = support.getByRole("region", { name: "Waiting for a yes" });
  await waits.getByRole("button", { name: "Remind who may approve it" }).first().click();
  await waits.getByLabel(/^Why/).fill("The owner asked where it stopped.");
  await check(support, "work", 390);
  await waits.getByRole("button", { name: "Remind with passkey" }).click();
  await expect(waits.getByText(/It can be reminded again a day later/)).toBeVisible();
  const links = support.getByRole("region", { name: "Connections" });
  await links.getByRole("button", { name: "Ask for Gmail to be connected again" }).first().click();
  await links.getByLabel(/^Why/).fill("Its emails stopped.");
  await links.getByRole("button", { name: "Remind with passkey" }).click();
  await expect(links.getByText(/It can be reminded again a day later/)).toBeVisible();
});
