import { expect, test, type Page } from "@playwright/test";
import { allNeeds, base, check, enrol, invite, sql } from "./ops-kit";

// AI and message cost (docs/operator-console.md#costs) on the real server,
// from use put in: the models and providers of a test cost nothing.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const shop = `Bola Stores ${stamp}`;
let fin: Page;
let wide: Page;
let eng: Page;
let id = "";
const clean = () => {
  sql(`DELETE FROM platform_prices`);
  sql(`DELETE FROM platform_usage`);
};

test.beforeAll(async ({ browser }) => {
  clean();
  id = sql(`INSERT INTO tenants (id, name, plan_id) SELECT gen_random_uuid(), '${shop}', plan_id FROM tenants WHERE plan_id IS NOT NULL LIMIT 1 RETURNING id`);
  const today = `(now() AT TIME ZONE 'Africa/Lagos')::date`;
  sql(`INSERT INTO platform_usage (day, kind, item, use, country, done, failed, units, output, cache_write, cache_read) VALUES
      (${today}, 'ai', 'anthropic/model-one', '', '', 812, 3, 2300000, 410000, 120000, 5100000), (${today}, 'speech', 'openai/hears', '', '', 96, 1, 2760, 0, 0, 0),
      (${today}, 'sms', 'termii', 'code', '234', 340, 6, 340, 0, 0, 0), (${today}, 'sms', 'termii', '', '234', 120, 0, 260, 0, 0, 0), (${today}, 'sms', 'termii', 'code', '233', 4, 0, 4, 0, 0, 0),
      (${today}, 'whatsapp', 'authentication', 'code', '234', 1210, 14, 1210, 0, 0, 0), (${today}, 'whatsapp', 'utility', '', '234', 530, 2, 530, 0, 0, 0), (${today}, 'telegram', 'message', 'code', '', 12, 0, 12, 0, 0, 0),
      (${today} - interval '1 month', 'sms', 'termii', '', '234', 90, 0, 150, 0, 0, 0)`);
  for (const [kind, n] of [["draft", 1200000], ["intent", 400000]] as const)
    sql(`INSERT INTO ai_interactions (id, tenant_id, round, kind, actor, provider, model, system_digest, messages, outcome, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_tokens)
         VALUES (gen_random_uuid(), '${id}', 0, '${kind}', 'x', 'anthropic', 'model-one', 'd', '[]', 'answer', ${n}, 90000, 0, 0, ${n + 90000})`);
  fin = await enrol(browser, invite(`c-fin-${stamp}@taskiem.test`, "finance"), 390);
  wide = await enrol(browser, invite(`c-two-${stamp}@taskiem.test`, "finance"), 1280);
  eng = await enrol(browser, invite(`c-eng-${stamp}@taskiem.test`, "engineer"), 390);
});
test.afterAll(clean);

test("Finance says what things cost, and sees what the month came to", async () => {
  await fin.goto(`${base}/ops/home`);
  await allNeeds(fin);
  await fin.getByRole("link", { name: /no full price/ }).click();
  await expect(fin.getByRole("heading", { name: "AI and message cost", level: 1 })).toBeVisible();
  await expect(fin.getByTestId("ops-costs-summary")).toContainText("₦0 so far this month, without");
  await check(fin, "costs-none", 390);

  await fin.getByRole("button", { name: "Set the rate" }).click();
  await fin.getByLabel("Naira for one US dollar").fill("1,500");
  await fin.getByLabel(/^Why/).fill("The bank’s rate");
  await fin.getByRole("button", { name: "Set it with passkey" }).click();
  await expect(fin.getByTestId("ops-costs-rate")).toContainText("One US dollar is ₦1,500");

  const ai = fin.getByTestId("ops-cost").filter({ hasText: "model-one" });
  await ai.getByRole("button", { name: "Set its price" }).click();
  await ai.getByLabel("A million tokens in").fill("free");
  for (const [part, v] of [["A million tokens out", "4"], [/kept for later/, "1.25"], [/used again/, "0.1"]] as const) await ai.getByLabel(part).fill(v);
  await ai.getByLabel(/^Why/).fill("The provider’s price list");
  await ai.getByRole("button", { name: "Set it with passkey" }).click();
  await expect(ai.getByRole("alert")).toContainText("as a number");
  await ai.getByLabel("A million tokens in").fill("1");
  await check(fin, "costs-price", 390);
  await ai.getByRole("button", { name: "Set it with passkey" }).click();
  // 2.3 at $1, 0.41 at $4, 0.12 at $1.25 and 5.1 at $0.1, at 1,500.
  await expect(ai).toContainText("₦6,900");

  const texts = fin.getByTestId("ops-cost").filter({ hasText: "Termii, Nigeria (+234)" });
  await texts.getByRole("button", { name: "Set its price" }).click();
  await texts.getByLabel("One part of a text").fill("5");
  await texts.getByLabel("For").selectOption("");
  await texts.getByLabel(/^Why/).fill("Their bill");
  await texts.getByRole("button", { name: "Set it with passkey" }).click();
  await expect(texts).toContainText("₦3,000");
  await expect(fin.getByTestId("ops-cost").filter({ hasText: "Ghana" })).toContainText("₦20");
  await expect(fin.getByTestId("ops-costs-summary")).toContainText("₦9,920 so far this month, without 3 things");
  await expect(fin.getByTestId("ops-cost-business").filter({ hasText: shop })).toBeVisible();
  await check(fin, "costs", 390);
  await wide.goto(`${base}/ops/costs`);
  await expect(wide.getByTestId("ops-costs-summary")).toContainText("₦9,920");
  await check(wide, "costs", 1280);

  await fin.getByRole("combobox", { name: "Month" }).selectOption({ index: 1 });
  await expect(fin.getByTestId("ops-costs-summary")).toContainText("₦0 in");
});

test("an Engineer sees the costs and gives no price; a price can be taken away", async () => {
  await eng.goto(`${base}/ops/costs`);
  await expect(eng.getByTestId("ops-costs-summary")).toContainText("₦9,920");
  await expect(eng.getByRole("button", { name: /price|rate|Take it away/ })).toHaveCount(0);

  await wide.reload();
  const given = wide.getByTestId("ops-price").filter({ hasText: "Termii" });
  await given.getByRole("button", { name: "Take it away" }).click();
  await given.getByLabel("Why").fill("Not their price");
  await given.getByRole("button", { name: "Take it away with passkey" }).click();
  await expect(given).toHaveCount(0);
  await expect(wide.getByTestId("ops-costs-summary")).toContainText("₦6,900");
});
