import { execFileSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { mkdirSync } from "node:fs";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Money Taskiem recognises on its own, phase 4 on the web
// (docs/spec/money-in-not-for-an-invoice.md §4, §8): the recognised
// suggestion at the top of a To match card with Yes and No, Always on the
// Not for an invoice sheet (and no_payer in plain words), What it was
// recognised by Taskiem with stopping the rule after Undo, and Money >
// Settings > Money that is not for an invoice. Checked with axe in both
// themes at 360, 390 and 1280 px against a stand-in; the last test marks an
// account ours and turns the switch off and on against the real server.
test.use({ bypassCSP: true }); // axe is injected into the page

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    try {
      if (!localStorage.getItem("taskiem-theme")) localStorage.setItem("taskiem-theme", "system");
    } catch {
      // no storage: light
    }
  });
});

const H = { "X-Taskiem-Request": "1" };
const SHOTS = process.env.MONEYIN_SHOTS ?? "";

async function signIn(page: Page) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
}

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const now = new Date().toISOString();
const ago = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

const OWN = "0192e2e0-0000-7000-8000-00000000b101";
const PAYER = "0192e2e0-0000-7000-8000-00000000b102";
const NO_PAYER = "0192e2e0-0000-7000-8000-00000000b103";
const RULED = "0192e2e0-0000-7000-8000-00000000b104";
const PAYOUT = "0192e2e0-0000-7000-8000-00000000b105";
const RULE = "0192e2e0-0000-7000-8000-00000000b106";
const OLD_RULE = "0192e2e0-0000-7000-8000-00000000b107";
const ACCOUNT = "0192e2e0-0000-7000-8000-00000000b108";
const ACCOUNT2 = "0192e2e0-0000-7000-8000-00000000b109";

const REASONS = {
  reasons: [
    { reason: "owner_money", label: "Owner's money", meaning: "The owner or a partner put their own money in", account: "Owner's money put in" },
    { reason: "loan", label: "A loan", meaning: "Money borrowed, to be paid back", account: "Loans received" },
    { reason: "own_transfer", label: "From our own account", meaning: "Moved from another of our accounts", account: "Transfers between own accounts" },
    { reason: "sale", label: "A sale with no invoice", meaning: "A customer paid for something we did not invoice", account: "Sales" },
    { reason: "not_ours", label: "Not ours: to send back", meaning: "Sent to us by mistake", account: "Money to send back" },
    { reason: "other", label: "Other", meaning: "Anything else, in your own words; counted as other income", account: "Other income" },
  ],
  words: [{ words: "POS settlement", uses: 6, last_used_at: ago(1) }],
};

const explanation = (over: Record<string, unknown> = {}) => ({
  id: "0192e2e0-0000-7000-8000-00000000b201",
  entry_id: OWN,
  reason: "own_transfer",
  amount_kobo: 40_000_000,
  what_it_was: "From our own account",
  account: "Transfers between own accounts",
  how: "person",
  by: "someone",
  at: ago(0),
  ...over,
});

type Asked = { method: string; path: string; body: unknown };

async function standIn(page: Page, asked: Asked[]) {
  const note = (r: Route) => {
    const req = r.request();
    asked.push({ method: req.method(), path: new URL(req.url()).pathname, body: req.postData() ? req.postDataJSON() : undefined });
  };
  await page.route("**/v1/money/suggestions", (r) => r.fulfill(json({ suggestions: [] })));
  await page.route(/\/v1\/invoices(\?|$)/, (r) => r.fulfill(json({ invoices: [] })));
  await page.route(/\/v1\/money\/reasons(\?|$)/, (r) => r.fulfill(json(REASONS)));
  await page.route(/\/v1\/money\/unmatched(\?|$)/, (r) =>
    r.fulfill(
      json({
        payments: [
          {
            entry_id: OWN, amount_kobo: 40_000_000, channel: "statement/gtbank", reference: "NIP/111-222-3334", received_at: ago(0), kind: "statement", could_be_owed: false,
            recognised: { reason: "own_transfer", what_it_was: "From our own account", why: "From the account you withdraw to", paired_payout: PAYOUT },
          },
          { entry_id: PAYER, amount_kobo: 10_000_000, channel: "paystack/main", reference: "TRF-40120", received_at: ago(1), kind: "account_credit", could_be_owed: false },
          { entry_id: NO_PAYER, amount_kobo: 5_000_000, channel: "paystack/main", reference: "TRF-40121", received_at: ago(1), kind: "payment", could_be_owed: false },
        ],
        orders: [],
        claims: [],
        to_send_back: [],
      }),
    ),
  );
  await page.route(/\/v1\/money\/entries\/[^/]+\/explain$/, (r) => {
    note(r);
    const body = r.request().postDataJSON() as Record<string, unknown>;
    const entry = new URL(r.request().url()).pathname.split("/")[4];
    if (entry === NO_PAYER && body.always)
      return r.fulfill(json({ error: "Taskiem was not told who paid this, so it cannot know their money next time. Say what it was without Always.", code: "no_payer" }, 409));
    const what = body.reason === "loan" ? "A loan" : "From our own account";
    return r.fulfill(json(explanation({ entry_id: entry, reason: body.reason, what_it_was: what, ...(body.always ? { rule: { id: RULE, what_it_was: what } } : {}) })));
  });
  await page.route(/\/v1\/money\/explanations\/[^/]+\/undo$/, (r) => {
    note(r);
    return r.fulfill(json(explanation({ undone_at: now, undone_by: "someone" })));
  });
  await page.route(/\/v1\/money\/in-rules\/[^/?]+$/, (r) => {
    note(r);
    return r.fulfill(json({ id: RULE, reason: "loan", what_it_was: "A loan", by: "account", payer: "M•••", times: 2, created_by: "u", created_by_name: "Owner", created_at: ago(3), stopped_at: now }));
  });
  await page.route(/\/v1\/money\/in-rules(\?|$)/, (r) => {
    const q = new URL(r.request().url()).searchParams;
    const open = { id: RULE, reason: "loan", note: "From Mama Bisi", what_it_was: "A loan: From Mama Bisi", by: "account", payer: q.get("reveal") ? "MAMA BISI STORES" : "M•••", payer_account: "••4445", times: 3, created_by: "u", created_by_name: "Ada Obi", created_at: ago(3) };
    const byName = { id: "0192e2e0-0000-7000-8000-00000000b110", reason: "other", words: "POS settlement", what_it_was: "Other: POS settlement", by: "name", payer: q.get("reveal") ? "OPAY POS" : "O•••", times: 0, created_by: "u", created_by_name: "Ada Obi", created_at: ago(1) };
    const stopped = { id: OLD_RULE, reason: "owner_money", what_it_was: "Owner's money", by: "name", payer: "A•••", times: 1, created_by: "u", created_by_name: "Ada Obi", created_at: ago(20), stopped_at: ago(10), stopped_by: "u2", stopped_by_name: "Bisi Ade" };
    return r.fulfill(json({ rules: q.get("stopped") ? [byName, open, stopped] : [byName, open], revealed: !!q.get("reveal") }));
  });
  await page.route(/\/v1\/money\/settings$/, (r) => {
    if (r.request().method() === "PUT") {
      note(r);
      return r.fulfill(json(r.request().postDataJSON()));
    }
    return r.fulfill(json({ recognise: true }));
  });
  await page.route(/\/v1\/money\/own-accounts\/[^/]+$/, (r) => {
    note(r);
    return r.fulfill(json({ id: ACCOUNT2, name: "access", title: "Access savings", bank_name: "Access Bank", account: "••1200", ours: true }));
  });
  await page.route(/\/v1\/money\/own-accounts$/, (r) =>
    r.fulfill(
      json({
        withdrawal: { bank_name: "GTBank", account: "••3334" },
        accounts: [
          { id: ACCOUNT, name: "gtbank-main", title: "GTBank main", bank_name: "Guaranty Trust Bank", account: "••6789", ours: true, marked_by: "u", marked_by_name: "Ada Obi", marked_at: ago(4) },
          { id: ACCOUNT2, name: "access", title: "Access savings", bank_name: "Access Bank", account: "••1200", ours: false },
        ],
      }),
    ),
  );
  await page.route(/\/v1\/money\/words$/, (r) => {
    if (r.request().method() === "PUT") {
      note(r);
      return r.fulfill(json({ ...(r.request().postDataJSON() as object), uses: 6, last_used_at: ago(1) }));
    }
    return r.fulfill(
      json({
        words: [
          { words: "POS settlement", uses: 6, last_used_at: ago(1), hidden: false },
          { words: "Money back from a supplier", uses: 1, last_used_at: ago(9), hidden: true },
        ],
      }),
    );
  });
}

async function check(page: Page, where: string, width: number, scheme: string, shot?: string) {
  const vs = await axe(page);
  expect(vs, describe(where, vs)).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), `${where} fits ${width} px`).toBeLessThanOrEqual(width);
  if (SHOTS && shot && (width === 360 || width === 1280)) {
    mkdirSync(SHOTS, { recursive: true });
    const sheet = (await page.locator(".modal").count()) > 0;
    if (sheet) await page.setViewportSize({ width, height: 2000 });
    await page.screenshot({ path: `${SHOTS}/${shot}-${width}-${scheme}.png`, fullPage: !sheet });
    if (sheet) await page.setViewportSize({ width, height: 900 });
  }
}

for (const scheme of ["light", "dark"] as const)
  for (const width of [360, 390, 1280])
    test(`money Taskiem recognises passes axe and fits ${width} px, ${scheme} theme`, async ({ page }) => {
      test.setTimeout(120_000);
      await page.setViewportSize({ width, height: 900 });
      await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
      await signIn(page);
      const asked: Asked[] = [];
      await standIn(page, asked);

      // To match: the recognised suggestion at the top of its card.
      await page.goto("/invoices/match");
      const own = page.getByTestId("waiting-payment").filter({ hasText: "₦400,000" });
      const rec = own.getByTestId("recognised");
      await expect(rec.getByRole("heading")).toHaveText("Looks like your own money");
      await expect(rec).toContainText("From our own account: From the account you withdraw to");
      await check(page, "To match with a recognised suggestion", width, scheme, "p4-01-recognised");
      // No sends nothing and hides it for this view.
      await rec.getByRole("button", { name: /^No/ }).click();
      await expect(own.getByTestId("recognised")).toHaveCount(0);
      expect(asked).toEqual([]);
      await page.reload();
      // Yes explains it as suggested, the paired payout named.
      await page.getByTestId("recognised").getByRole("button", { name: /^Yes/ }).click();
      await expect(page.getByTestId("match-status")).toContainText("₦400,000 marked as From our own account");
      expect(asked.at(-1)).toEqual({ method: "POST", path: `/v1/money/entries/${OWN}/explain`, body: { reason: "own_transfer", payout: PAYOUT } });

      // The sheet: Always, for an owner.
      const payer = page.getByTestId("waiting-payment").filter({ hasText: "TRF-40120" });
      await payer.getByRole("button", { name: /^Not for an invoice/ }).click();
      let sheet = page.getByTestId("explain-sheet");
      await sheet.getByRole("radio", { name: /A loan/ }).check();
      await sheet.getByLabel("Note (optional)").fill("From Mama Bisi");
      await sheet.getByRole("checkbox", { name: /^Always treat money from this payer as this/ }).check();
      await check(page, "the sheet with Always ticked", width, scheme, "p4-02-always");
      await sheet.getByRole("button", { name: "Save" }).click();
      await expect(sheet).toHaveCount(0);
      await expect(page.getByTestId("match-status")).toContainText("Money from this payer will be marked the same way from now on");
      expect(asked.at(-1)).toEqual({ method: "POST", path: `/v1/money/entries/${PAYER}/explain`, body: { reason: "loan", note: "From Mama Bisi", always: true } });

      // No payer: refused in plain words.
      await page.getByTestId("waiting-payment").filter({ hasText: "TRF-40121" }).getByRole("button", { name: /^Not for an invoice/ }).click();
      sheet = page.getByTestId("explain-sheet");
      await sheet.getByRole("radio", { name: /Owner's money/ }).check();
      await sheet.getByRole("checkbox", { name: /^Always treat money/ }).check();
      await sheet.getByRole("button", { name: "Save" }).click();
      await expect(sheet.getByRole("alert")).toContainText("Taskiem was not told who paid this, so it cannot know their money next time.");
      await check(page, "the sheet refused for no payer", width, scheme, "p4-03-no-payer");
      await sheet.getByRole("button", { name: "Cancel" }).click();

      // What it was: recognised by Taskiem with why, the paired payout; Undo of a rule's mark offers to stop the rule.
      await page.route(`**/v1/money/entries/${RULED}`, (r) =>
        r.fulfill(
          json({
            revealed: false,
            payer: "M•••",
            payer_account: "••4445",
            entry: {
              id: RULED, movement: RULED, kind: "account_credit", direction: "in", amount_kobo: 4_000_000, status: "settled", channel: "paystack/main", reference: "TRF-40130",
              when: ago(0), recorded_at: ago(0), source: "event", to_match: false, what_it_was: "A loan: From Mama Bisi", statuses: 1,
              history: [{ status: "settled", kind: "account_credit", amount_kobo: 4_000_000, at: ago(0), source: "event" }],
              counts: [],
            },
            explanations: [
              explanation({ id: "0192e2e0-0000-7000-8000-00000000b202", entry_id: RULED, reason: "loan", note: "From Mama Bisi", amount_kobo: 4_000_000, what_it_was: "A loan: From Mama Bisi", account: "Loans received", how: "rule", by: "system:rule", by_name: "Taskiem", why: "You said to always treat money from this payer as a loan", rule_id: RULE, rule_open: true }),
              explanation({ id: "0192e2e0-0000-7000-8000-00000000b203", entry_id: RULED, amount_kobo: 1_000_000, how: "recognised", by: "system:recognised", by_name: "Taskiem", why: "The same amount as the ₦10,000 sent to our own account on 5 Dec", paired_payout: PAYOUT, at: ago(1), undone_at: ago(0), undone_by: "someone" }),
            ],
          }),
        ),
      );
      await page.goto(`/money/transactions/${RULED}`);
      const what = page.getByTestId("tx-what");
      await expect(what.locator('[data-state="counts"]')).toContainText("Recognised by Taskiem");
      await expect(what.locator('[data-state="counts"]').getByTestId("tx-why")).toHaveText("You said to always treat money from this payer as a loan");
      await expect(what.getByTestId("tx-paired")).toContainText("Paired with money sent to our own account");
      await check(page, "What it was recognised by Taskiem", width, scheme, "p4-04-what-it-was");
      await what.getByRole("button", { name: "Undo: A loan: From Mama Bisi" }).click();
      const stop = page.getByTestId("stop-rule");
      await expect(stop.getByRole("heading")).toHaveText("Stop treating money from this payer this way?");
      await check(page, "stopping the rule after Undo", width, scheme, "p4-05-stop-rule");
      await stop.getByRole("button", { name: "Stop it" }).click();
      await expect(stop).toHaveCount(0);
      await expect(page.getByTestId("tx-status")).toContainText("Taskiem no longer marks money from this payer");
      expect(asked.at(-1)).toEqual({ method: "DELETE", path: `/v1/money/in-rules/${RULE}`, body: undefined });

      // Money > Settings > Money that is not for an invoice.
      await page.goto("/money/settings");
      await expect(page.getByRole("heading", { level: 1 })).toHaveText("Money that is not for an invoice");
      await expect(page.getByTestId("recognise-switch")).toBeChecked();
      await expect(page.getByTestId("withdrawal-account")).toContainText("GTBank ••3334");
      await expect(page.getByTestId("own-account").first()).toContainText("Marked as ours by Ada Obi");
      await expect(page.getByTestId("payer-rule")).toHaveCount(2);
      await expect(page.getByTestId("payer-rule").filter({ hasText: "A loan: From Mama Bisi" })).toContainText("M••• (••4445) · By the account they pay from");
      await expect(page.getByTestId("payer-rule").filter({ hasText: "A loan: From Mama Bisi" })).toContainText("Marked 3 payments");
      await expect(page.getByTestId("own-word").filter({ hasText: "Money back" })).toContainText("Hidden");
      await check(page, "Money settings", width, scheme, "p4-06-settings");
      await page.getByTestId("show-stopped").check();
      await expect(page.locator('[data-testid="payer-rule"][data-state="stopped"]')).toContainText("Stopped by Bisi Ade");
      await check(page, "Money settings with stopped payers", width, scheme);

      await page.getByTestId("recognise-switch").uncheck();
      await expect(page.getByTestId("recognise-switch")).not.toBeChecked();
      expect(asked.at(-1)).toEqual({ method: "PUT", path: "/v1/money/settings", body: { recognise: false } });
      await page.getByRole("switch", { name: "This is our account: Access savings" }).check();
      await expect.poll(() => asked.at(-1)).toEqual({ method: "PUT", path: `/v1/money/own-accounts/${ACCOUNT2}`, body: { ours: true } });
      await page.getByRole("button", { name: "Stop: A loan: From Mama Bisi, M••• (••4445)" }).click();
      await page.getByRole("button", { name: "Stop", exact: true }).click();
      await expect.poll(() => asked.at(-1)).toEqual({ method: "DELETE", path: `/v1/money/in-rules/${RULE}`, body: undefined });
      await page.getByRole("button", { name: "Show: Money back from a supplier" }).click();
      await expect.poll(() => asked.at(-1)).toEqual({ method: "PUT", path: "/v1/money/words", body: { words: "Money back from a supplier", hidden: false } });
    });

// Who is not an owner sees the settings and the suggestion, changes nothing
// the owners decide, and is never offered Always; a reader sees no Yes.
test("a member who is not an owner sees the settings but changes only words", async ({ page }) => {
  await signIn(page);
  const asked: Asked[] = [];
  await standIn(page, asked);
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", async (r: Route) => {
    const res = await r.fetch();
    const me = (await res.json()) as { roles?: string[]; permissions?: string[] };
    me.roles = ["admin"];
    me.permissions = (me.permissions ?? []).filter((p) => p !== "pii.reveal");
    return r.fulfill(json(me));
  });
  await page.goto("/money/settings");
  await expect(page.getByTestId("owners-change")).toBeVisible();
  await expect(page.getByTestId("recognise-state")).toHaveText("On");
  await expect(page.getByRole("switch")).toHaveCount(0);
  await expect(page.getByRole("button", { name: /^Stop/ })).toHaveCount(0);
  await expect(page.getByRole("checkbox", { name: "Show payers' names" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Hide: POS settlement" })).toBeVisible();

  await page.goto("/invoices/match");
  await page.getByTestId("waiting-payment").filter({ hasText: "TRF-40120" }).getByRole("button", { name: /^Not for an invoice/ }).click();
  await expect(page.getByTestId("explain-sheet")).toBeVisible();
  await expect(page.getByRole("checkbox", { name: /^Always treat money/ })).toHaveCount(0);
});

test("a reader sees the recognised suggestion but no Yes or No", async ({ page }) => {
  await signIn(page);
  await standIn(page, []);
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", async (r: Route) => {
    const res = await r.fetch();
    const me = (await res.json()) as { permissions?: string[] };
    me.permissions = (me.permissions ?? []).filter((p) => p !== "invoice.manage");
    return r.fulfill(json(me));
  });
  await page.goto("/invoices/match");
  await expect(page.getByTestId("recognised")).toContainText("Looks like your own money");
  await expect(page.getByTestId("recognised").getByRole("button")).toHaveCount(0);
  await page.goto("/money/settings");
  await expect(page.getByRole("button", { name: /^(Hide|Show):/ })).toHaveCount(0);
});

// --- against the real server ---

function dsn(): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1");
}

const sql = (text: string) => execFileSync("psql", [dsn(), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();

async function savedAccount(page: Page, title: string): Promise<string> {
  const saved = await page.request.post("/v1/saved", {
    headers: H,
    data: { kind: "bank_account", name: `e2e-ours-${randomUUID().slice(0, 8)}`, title, bank_name: "Guaranty Trust Bank", account_number: "0123456789" },
  });
  expect(saved.status(), await saved.text()).toBeLessThan(300);
  return ((await saved.json()) as { saved: { id: string } }).saved.id;
}

const settingsNow = async (page: Page) => ((await (await page.request.get("/v1/money/settings", { headers: H })).json()) as { recognise: boolean }).recognise;

test("an owner turns recognising my own money off and on", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  await page.goto("/money/settings");
  const sw = page.getByTestId("recognise-switch");
  await expect(sw).toBeChecked();
  await sw.uncheck();
  await expect(sw).not.toBeChecked();
  await expect.poll(() => settingsNow(page)).toBe(false);
  await page.reload();
  await expect(page.getByTestId("recognise-switch")).not.toBeChecked();
  await page.getByTestId("recognise-switch").check();
  await expect(page.getByTestId("recognise-switch")).toBeChecked();
  await expect.poll(() => settingsNow(page)).toBe(true);
  const tenant = sql("SELECT id FROM tenants WHERE name = 'E2E'");
  expect(sql(`SELECT count(*) FROM audit_log WHERE tenant_id = '${tenant}' AND action = 'money.recognise'`)).not.toBe("0");
});

test("an owner marks a saved bank account as ours, and unmarks it", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  const id = await savedAccount(page, "Our GTBank");
  await page.goto("/money/settings");
  const row = page.getByTestId("own-account").filter({ hasText: "Our GTBank" });
  await expect(row).toContainText("Guaranty Trust Bank ••6789");
  await expect(row).toContainText("Not marked as ours");
  const marked = page.waitForResponse((r) => r.url().endsWith(`/v1/money/own-accounts/${id}`) && r.request().method() === "PUT");
  await row.getByRole("switch", { name: "This is our account: Our GTBank" }).check();
  const answer = await marked;
  expect(answer.status()).toBe(200);
  expect(((await answer.json()) as { ours: boolean }).ours).toBe(true);
  const tenant = sql("SELECT id FROM tenants WHERE name = 'E2E'");
  expect(sql(`SELECT count(*) FROM audit_log WHERE tenant_id = '${tenant}' AND action = 'money.own_account'`)).not.toBe("0");

  // Unmarked again, so other tests see the account as before.
  const unmarked = page.waitForResponse((r) => r.url().endsWith(`/v1/money/own-accounts/${id}`) && r.request().method() === "PUT");
  await row.getByRole("switch", { name: "This is our account: Our GTBank" }).uncheck();
  expect(((await (await unmarked).json()) as { ours: boolean }).ours).toBe(false);
  await expect(row).toContainText("Not marked as ours");
});

test("a marked account is listed with who marked it", async ({ page }) => {
  await signIn(page);
  const id = await savedAccount(page, "Our Access");
  const put = await page.request.put(`/v1/money/own-accounts/${id}`, { headers: H, data: { ours: true } });
  expect(put.status()).toBe(200);
  const listed = await page.request.get("/v1/money/own-accounts", { headers: H });
  expect(listed.status(), await listed.text()).toBe(200);
  await page.goto("/money/settings");
  await expect(page.getByTestId("own-account").filter({ hasText: "Our Access" })).toContainText("Marked as ours by you");
  await page.request.put(`/v1/money/own-accounts/${id}`, { headers: H, data: { ours: false } });
});
