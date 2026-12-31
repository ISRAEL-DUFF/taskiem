import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Partners, moderation figures, and what comes from Taskiem's website
// (docs/operator-console.md#partners, #moderation-figures,
// #waiting-list-and-messages) on the real server. All of it is put back.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const H = { "X-Taskiem-Request": "1" };
const name = `Wagely ${stamp}`;
const clean = () =>
  sql(`DELETE FROM operator_requests WHERE kind IN ('partner.set', 'partner.app.on'); DELETE FROM partner_stops; DELETE FROM partners WHERE tenant_id IN (SELECT id FROM tenants WHERE name LIKE 'Wagely %'); DELETE FROM page_reports WHERE message = 'e2e-figures'`);
let own: Page;
let two: Page;
let con: Page;
let shop: Page;
let biz = "";

test.beforeAll(async ({ browser }) => {
  own = await enrol(browser, invite(`p-own-${stamp}@taskiem.test`, "owner"), 1280);
  two = await enrol(browser, invite(`p-two-${stamp}@taskiem.test`, "owner"), 390);
  con = await enrol(browser, invite(`p-con-${stamp}@taskiem.test`, "content"), 390);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email IN ('p-own-${stamp}@taskiem.test', 'p-two-${stamp}@taskiem.test')`);
  shop = await (await browser.newContext({ bypassCSP: true, baseURL: base })).newPage();
  const up = await shop.request.post("/v1/signup", { headers: H, data: { tenant: name, email: `wagely-${stamp}@e2e.test`, name: "Ada", password: "correct horse battery" } });
  expect(up.status(), await up.text()).toBe(201);
  biz = sql(`SELECT id FROM tenants WHERE name = '${name}'`);
});
test.afterAll(clean);

const both = async (page: Page, shot: string) => {
  for (const width of [390, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    await check(page, shot, width);
  }
};
const approve = async (about: string) => {
  await two.goto(`${base}/ops/requests`);
  const q = two.getByTestId("ops-request").filter({ hasText: about });
  await expect(q).toHaveCount(1);
  return { q, yes: async () => { await q.getByRole("button", { name: "Approve with passkey" }).click(); await expect(q).toHaveCount(0); } };
};

test("two make a partner, one switches it and its app off, and two put them back", async () => {
  await own.goto(`${base}/ops/tenants/${biz}`);
  await own.getByRole("link", { name: /^As a partner/ }).click();
  await expect(own.getByRole("heading", { name, level: 1 })).toBeVisible();
  await expect(own.getByText("Not a partner")).toBeVisible();
  await own.getByRole("button", { name: "Make it a partner" }).click();
  await own.getByLabel(/^Businesses under it/).fill("fifty");
  await expect(own.getByText("Write a whole number, or leave it empty.")).toBeVisible();
  await own.getByLabel(/^Businesses under it/).fill("50");
  await own.getByLabel(/^Runs a day/).fill("10,000");
  await own.getByLabel(/^Leave out Taskiem/).check();
  await own.getByLabel(/^Why/).fill("Signed on 20 December");
  await both(own, "partner-make");
  await own.getByRole("button", { name: "Ask a second person" }).click();
  await expect(own.getByText("A change waits for a second person in")).toBeVisible();
  const made = await approve(name);
  await expect(made.q).toContainText("It becomes a partner");
  await expect(made.q).toContainText("10,000");
  await both(two, "partner-request");
  await made.yes();

  sql(`INSERT INTO embed_apps (id, tenant_id, name, allowed_origins, created_by) SELECT gen_random_uuid(), '${biz}', x, ARRAY['https://' || x || '.wagely.example'], 'e2e' FROM unnest(ARRAY['payroll', 'shop']) x`);
  sql(`INSERT INTO tenants (id, name, status, parent_id, plan_id) SELECT gen_random_uuid(), x || ' ${stamp}', 'active', t.id, t.plan_id FROM tenants t, unnest(ARRAY['Bola Foods', 'Chidi Motors']) x WHERE t.id = '${biz}'`);
  await own.reload();
  const app = own.getByTestId("ops-embed-app").filter({ hasText: "payroll" });
  await expect(app).toContainText("payroll.wagely.example");
  await expect(own.getByTestId("ops-partner-child")).toHaveCount(2);
  await app.getByRole("button", { name: "Switch it off" }).click();
  await app.getByLabel(/^Why/).fill("It asks people for their PIN");
  await app.getByRole("button", { name: "Switch it off with passkey" }).click();
  await expect(app).toContainText("Switched off by Taskiem");
  await both(own, "partner");
  await app.getByRole("button", { name: "Switch it on again" }).click();
  await app.getByLabel("Why").fill("They took it out");
  await app.getByRole("button", { name: "Ask a second person" }).click();
  await expect(app).toContainText("waits for a second person");
  await (await approve("payroll")).yes();
  await own.reload();
  await expect(app.getByText("On", { exact: true })).toBeVisible();

  await own.getByRole("button", { name: "Switch off this partner" }).click();
  await own.getByLabel(/^Why/).fill("It has not paid since October");
  await both(own, "partner-switch-off");
  await own.getByRole("button", { name: "Switch it off with passkey" }).click();
  await expect(own.locator(".notice")).toContainText("It has not paid since October");
  await expect(app).toContainText("Not working");
  await own.goto(`${base}/ops/partners`);
  await expect(own.getByTestId("ops-partner").filter({ hasText: name })).toContainText("Switched off");
  await both(own, "partners");
  await own.getByRole("link", { name }).click();
  await own.getByRole("button", { name: "Switch it on again" }).click();
  await expect(own.getByLabel(/^Businesses under it/)).toHaveValue("50");
  await own.getByLabel(/^Why/).fill("They paid");
  await own.getByRole("button", { name: "Ask a second person" }).click();
  await (await approve(name)).yes();
  await own.reload();
  await expect(own.getByText("Partner", { exact: true })).toBeVisible();
});

test("an Owner sees how much is reviewed and how fast", async () => {
  sql(`INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, message, ip_hash, status, handled_by, handled_at, created_at)
    SELECT gen_random_uuid(), '${biz}', 'form', gen_random_uuid(), 'scam', 'e2e-figures', sha256(n::text::bytea), 'actioned', 'operator:' || CASE WHEN n % 3 = 0 THEN 'musa' ELSE 'ngozi' END || '@taskiem.test', now() - interval '6 days' + make_interval(mins => n * 40), now() - interval '6 days' FROM generate_series(1, 12) n`);
  await own.goto(`${base}/ops/moderation-figures`);
  const q = own.getByTestId("ops-queue-figures").filter({ hasText: "Reports of pages and forms" });
  await expect(q).toContainText("acted on");
  await expect(own.getByTestId("ops-reviewer").filter({ hasText: "ngozi@taskiem.test" })).toContainText("8");
  await both(own, "moderation-figures");
  await own.getByRole("button", { name: "7 days" }).click();
  await expect(own).toHaveURL(/days=7/);
  await con.goto(`${base}/ops/moderation-figures`);
  await expect(con.getByRole("heading", { name: "Not in your role" })).toBeVisible();
});

test("Content reads the waiting list and messages, and marks one followed up", async () => {
  await con.goto(`${base}/ops/waiting-list`);
  await expect(con.getByRole("heading", { name: "Not set up yet" })).toBeVisible();
  await both(con, "website-not-set-up");
  // The server under test has no table store: its answers are made here.
  const done = new Set<number>();
  const row = (id: number, said: Record<string, string>) => ({
    id, at: new Date(Date.now() - id * 3_600_000).toISOString(),
    said: Object.entries(said).map(([column, value]) => ({ column, title: column[0]?.toUpperCase() + column.slice(1), value })),
    done: done.has(id) ? { note: "Called back", by: "operator:con@taskiem.test", at: new Date().toISOString() } : null,
  });
  const rows = () => [
    row(1, { name: "Ada Obi", phone: "+2348031234567", email: "ada@kitchen.example", about: "Prices", message: "Good morning.\nDo you have a plan for a school with two branches? <b>Please call.</b>" }),
    row(2, { name: "Musa Bello", phone: "0803 765 4321", about: "Something else", message: "It works well. Thank you." }),
  ];
  await con.route("**/v1/ops/website/messages?*", (r) => r.fulfill({ json: { missing: "", rows: rows().filter((x) => !x.done === !r.request().url().includes("state=done")), next: "" } }));
  await con.route("**/v1/ops/website/messages/1/done", (r) => { done.add(1); return r.fulfill({ status: 204 }); });
  await con.goto(`${base}/ops/website-messages`);
  const ada = con.getByTestId("ops-website-row").filter({ hasText: "Ada Obi" });
  await expect(ada).toContainText("<b>Please call.</b>");
  await expect(ada.getByRole("link", { name: "Write on WhatsApp" })).toHaveAttribute("href", "https://wa.me/2348031234567");
  await ada.getByRole("button", { name: "Followed up", exact: true }).click();
  await ada.getByLabel("What you did").fill("Called back");
  await both(con, "website-messages");
  await ada.getByRole("button", { name: "Do it with passkey" }).click();
  await expect(ada).toHaveCount(0);
  await con.getByRole("group", { name: "Show" }).getByRole("button", { name: "Followed up" }).click();
  await expect(ada).toContainText("Called back");
  await both(con, "website-messages-done");
});
