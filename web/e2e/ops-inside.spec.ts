import { expect, test, type Page } from "@playwright/test";
import { base, check, enrol, invite, sql } from "./ops-kit";

// Looking inside one part of a business on the real server
// (docs/operator-console.md#look-inside): Support asks, the owner says yes,
// each thing opened is on the owner's page, and the owner ends it.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });
const stamp = Date.now().toString(36);
const H = { "X-Taskiem-Request": "1" };

let support: Page;
let owner: Page;
let shop = "";
let number = "";

test.beforeAll(async ({ browser }) => {
  owner = await (await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, bypassCSP: true, baseURL: base })).newPage();
  const up = await owner.request.post("/v1/signup", { headers: H, data: { tenant: `Mama Kay ${stamp}`, email: `kay-${stamp}@e2e.test`, name: "Kay", password: "correct horse battery" } });
  expect(up.status(), await up.text()).toBe(201);
  const inv = await owner.request.post("/v1/invoices", {
    headers: { ...H, "Idempotency-Key": `in-${stamp}` },
    data: { customer: { name: "Bisi Adeyemi", phone: "+2348035550123", address: "12 Herbert Macaulay Way, Yaba" }, lines: [{ description: "Party jollof, one tray", quantity: 2, unit_kobo: 4500000 }], due_on: "2099-01-31" },
  });
  expect(inv.ok(), await inv.text()).toBeTruthy();
  number = ((await inv.json()) as { number: string }).number;
  // Before anyone asks, the page says whose it is.
  await owner.goto("/support-access");
  await expect(owner.getByText(`Nobody at Taskiem has asked to look inside Mama Kay ${stamp}.`)).toBeVisible();
  shop = sql(`SELECT id FROM tenants WHERE name = 'Mama Kay ${stamp}'`);
  support = await enrol(browser, invite(`remi-in-${stamp}@taskiem.test`, "support"), 1280);
});

test("Support asks the owner, and nothing opens before the yes", async () => {
  await support.goto(`${base}/ops/tenants/${shop}`);
  await support.getByRole("link", { name: "Look inside, if the owner says yes" }).click();
  await expect(support.getByRole("heading", { name: "Look inside", level: 1 })).toBeVisible();
  const money = support.getByRole("region", { name: "Invoices and payments" });
  await money.getByRole("button", { name: "Ask the owner" }).click();
  await money.getByLabel("Why you need to look").fill("You asked us why Bisi’s invoice looks unpaid.");
  await check(support, "inside-ask", 1280);
  await money.getByRole("button", { name: "Ask with passkey" }).click();
  await expect(money).toContainText("Waits for an answer until");
  await support.goto(`${base}/ops/tenants/${shop}/inside/money`);
  await expect(support.getByText(/has not said yes/)).toBeVisible();
  await expect(support.getByRole("link", { name: "Ask the owner" })).toBeVisible();
});

test("the owner reads who and why, and says yes", async () => {
  await owner.goto("/settings");
  await owner.getByRole("link", { name: "Taskiem support" }).first().click();
  const asked = owner.getByTestId("access-asked");
  await expect(asked).toContainText("You asked us why Bisi’s invoice looks unpaid.");
  await check(owner, "support-access-asked", 390);
  await asked.getByRole("button", { name: "Allow for 24 hours" }).click();
  await expect(owner.getByTestId("access-open")).toContainText("Nothing was opened.");
});

test("Support looks at that part, and no other", async () => {
  await support.goto(`${base}/ops/tenants/${shop}/inside`);
  const look = support.getByRole("link", { name: "Look", exact: true });
  await expect(look).toBeVisible();
  await check(support, "inside", 1280);
  await look.click();
  await expect(support.getByRole("heading", { name: "Invoices and payments", level: 1 })).toBeVisible();
  await expect(support.getByTestId("ops-inside-until")).toContainText("sees what you open");
  await check(support, "inside-list", 1280);
  await support.setViewportSize({ width: 390, height: 900 });
  await check(support, "inside-list", 390);
  await support.getByRole("link", { name: new RegExp(number) }).click();
  await expect(support.getByRole("heading", { name: number, level: 1 })).toBeVisible();
  await expect(support.getByText("12 Herbert Macaulay Way, Yaba")).toBeVisible();
  await check(support, "inside-item", 390);
  await support.setViewportSize({ width: 1280, height: 900 });
  await check(support, "inside-item", 1280);
  await support.goto(`${base}/ops/tenants/${shop}/inside/orders`);
  await expect(support.getByText(/has not said yes/)).toBeVisible();
});

test("the owner sees what was opened, and ends it", async () => {
  await owner.reload();
  const open = owner.getByTestId("access-open");
  await open.getByText(/things were opened/).click();
  await expect(open.getByRole("link", { name: number })).toBeVisible();
  await check(owner, "support-access-open", 390);
  await owner.setViewportSize({ width: 1280, height: 900 });
  await check(owner, "support-access-open", 1280);
  await open.getByRole("button", { name: "End it now" }).click();
  await expect(open).toHaveCount(0);
  await expect(owner.getByTestId("access-past")).toContainText("An owner ended it");
  await support.goto(`${base}/ops/tenants/${shop}/inside/money/${number}`);
  await expect(support.getByText(/its time is over/)).toBeVisible();
  await support.getByRole("link", { name: "Ask the owner" }).click();
  await support.setViewportSize({ width: 390, height: 900 });
  await expect(support.getByTestId("ops-inside-before")).toContainText("The owner ended it");
  await check(support, "inside", 390);
});
