import { expect, test, type Page } from "@playwright/test";
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { base, check, enrol, invite, sql } from "./ops-kit";

// What staff set for everyone (docs/operator-console.md#translations,
// #ready-workflows, #terms-and-privacy) on the real server: a sheet goes out
// and comes back, a ready workflow is taken down, and the terms are published
// by two. All of it is put back: the specs share the server.
test.use({ bypassCSP: true });
test.describe.configure({ mode: "serial" });

const stamp = Date.now().toString(36);
const H = { "X-Taskiem-Request": "1" };
const clean = () =>
  sql(`DELETE FROM translation_entries; DELETE FROM translation_loads; DELETE FROM hidden_templates; DELETE FROM legal_texts; DELETE FROM operator_requests WHERE kind = 'legal.publish'`);
const day = (ahead: number) => sql(`SELECT ((now() AT TIME ZONE 'Africa/Lagos')::date + ${ahead})::text`);
let con: Page;
let boss: Page;
let two: Page;
let shop: Page;

test.beforeAll(async ({ browser }) => {
  clean();
  con = await enrol(browser, invite(`c-con-${stamp}@taskiem.test`, "content"), 390);
  boss = await enrol(browser, invite(`c-own-${stamp}@taskiem.test`, "owner"), 1280);
  two = await enrol(browser, invite(`c-two-${stamp}@taskiem.test`, "owner"), 390);
  sql(`UPDATE operators SET approves_from = now() - interval '1 minute' WHERE email = 'c-two-${stamp}@taskiem.test'`);
  shop = await (await browser.newContext({ bypassCSP: true, baseURL: base })).newPage();
  const up = await shop.request.post("/v1/signup", { headers: H, data: { tenant: `Ada Cakes ${stamp}`, email: `cakes-${stamp}@e2e.test`, name: "Ada", password: "correct horse battery" } });
  expect(up.status(), await up.text()).toBe(201);
});
test.afterAll(clean);

test("a native speaker's sheet goes out, comes back and is taken back", async () => {
  const info = test.info();
  await con.goto(`${base}/ops/translations`);
  const yo = con.getByTestId("language-yo");
  await expect(yo).toContainText("0% reviewed.");
  const down = con.waitForEvent("download");
  await yo.getByRole("link", { name: /Download what is left/ }).click();
  const file = info.outputPath("yoruba.xlsx");
  await (await down).saveAs(file);
  // As a reviewer would in Excel: the row of a text, answered.
  const out = info.outputPath("filled.csv");
  execFileSync("python3", ["-c", FILL, file, out]);
  expect(readFileSync(out, "utf8")).toContain("yes");
  await yo.getByRole("button", { name: "Load a filled sheet" }).click();
  await yo.getByLabel("The filled sheet").setInputFiles(out);
  const read = yo.getByTestId("sheet-read");
  await expect(read).toContainText("1 right as it is, 1 with better words");
  await expect(read).toContainText("(button.approve): a button holds 20 letters");
  await expect(read).toContainText("Not right, with no better words (1)");
  await yo.getByLabel("Who checked it").fill("Mrs Adeyemi");
  await check(con, "translations", 390);
  await con.setViewportSize({ width: 1280, height: 900 });
  await check(con, "translations", 1280);
  await yo.getByRole("button", { name: "Load 2 with passkey" }).click();
  await expect(yo).toContainText("2 of");
  const load = con.getByTestId("translation-load");
  await expect(load).toContainText("Yoruba, checked by Mrs Adeyemi: 1 right as it is, 1 with better words.");
  await load.getByRole("button", { name: "Take it back" }).click();
  await load.getByLabel("Why").fill("It was the wrong file");
  await load.getByRole("button", { name: "Take it back with passkey" }).click();
  await expect(load).toContainText("It was the wrong file");
  await expect(yo).toContainText("0% reviewed.");

  // A file that is not one of Taskiem's says so.
  const other = info.outputPath("prices.csv");
  writeFileSync(other, "Item,Price\nRice,100\n");
  await yo.getByRole("button", { name: "Load a filled sheet" }).click();
  await yo.getByLabel("The filled sheet").setInputFiles(other);
  await expect(yo.getByRole("alert")).toContainText("fill in the sheet downloaded here");
});

test("a broken ready workflow is taken down, and put back", async () => {
  await con.goto(`${base}/ops/workflow-templates`);
  await con.getByRole("searchbox", { name: "Find" }).fill("daily-reminder");
  const one = con.getByTestId("ready-workflow").first();
  await expect(one).toBeVisible();
  await one.getByRole("button", { name: "Take it down" }).click();
  await one.getByLabel("Why").fill("It sends twice");
  await one.getByRole("button", { name: "Take it down with passkey" }).click();
  await expect(con.getByRole("heading", { name: "Taken down", level: 2 })).toBeVisible();
  await expect(con.getByTestId("ready-workflow").first()).toContainText("It sends twice");
  await con.getByRole("searchbox", { name: "Find" }).fill("");
  await check(con, "ready-workflows", 1280);
  await con.setViewportSize({ width: 390, height: 900 });
  await check(con, "ready-workflows", 390);
  const res = await shop.request.get("/v1/templates/daily-reminder");
  expect(res.status()).toBe(409);
  await con.getByRole("button", { name: "Offer it again" }).click();
  await con.getByLabel("Why").fill("It is put right");
  await con.getByRole("button", { name: "Offer it with passkey" }).click();
  await expect(con.getByRole("heading", { name: "Taken down", level: 2 })).toHaveCount(0);
  expect((await shop.request.get("/v1/templates/daily-reminder")).status()).toBe(200);
});

const TERMS = `## Who we are\n\nTaskiem helps a business run its work: orders, money, stock and staff.\n\n## What you agree to\n\n- You are 18 or older.\n- What you tell us is true.\n- You keep your **PIN** to yourself.\n\n## Money\n\nTaskiem moves your money only when you say so. Every payment is recorded, and you can see it.\n\n| What | How long we keep it |\n| --- | --- |\n| Payments | 6 years |\n| Chats | 90 days |\n`;

test("two Owners publish the terms from a day, and anyone reads them", async () => {
  // Until one is published, the notice that comes with the app stands.
  await shop.goto(`${base}/privacy`);
  await expect(shop.getByRole("heading", { name: "Privacy notice", level: 1 })).toBeVisible();

  await boss.goto(`${base}/ops/legal`);
  await boss.getByRole("button", { name: "Write new terms" }).click();
  await boss.getByLabel("The whole text").fill(TERMS);
  await boss.getByLabel("The day it starts").fill(day(3));
  await boss.getByRole("button", { name: "See how it will look" }).click();
  await expect(boss.frameLocator("iframe").getByRole("heading", { name: "Who we are" })).toBeVisible();
  await boss.getByLabel(/^Why/).fill("The lawyer's text of today");
  await check(boss, "legal-write", 1280);
  await boss.getByRole("button", { name: "Ask a second person" }).click();
  await expect(boss.getByText("A new one waits in")).toBeVisible();

  await two.goto(`${base}/ops/requests`);
  const q = two.getByTestId("ops-request").filter({ hasText: "Terms from" });
  await expect(q.frameLocator("iframe").getByText("What you tell us is true.")).toBeVisible();
  await check(two, "legal-request", 390);
  await q.getByRole("button", { name: "Approve with passkey" }).click();
  await expect(q).toHaveCount(0);
  await two.goto(`${base}/ops/legal`);
  await expect(two.getByTestId("legal-text")).toContainText("Not yet");
  await check(two, "legal", 390);

  // Its day comes.
  sql(`UPDATE legal_texts SET starts_on = '${day(0)}'`);
  await two.reload();
  await expect(two.getByTestId("legal-text")).toContainText("In force");
  await expect(two.getByText("Only the terms are published here.")).toBeVisible();
  for (const [width, scheme] of [[390, "light"], [1280, "dark"]] as const) {
    await shop.setViewportSize({ width, height: 900 });
    await shop.emulateMedia({ colorScheme: scheme });
    await shop.goto(`${base}/terms`);
    await expect(shop.getByRole("heading", { name: "Terms", level: 1 })).toBeVisible();
    await expect(shop.getByText("What you tell us is true.")).toBeVisible();
    expect(await shop.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    await check(shop, "terms-page", width);
  }
});

const FILL = `
import csv, sys, zipfile, re
import xml.etree.ElementTree as ET
ns = {"m": "http://schemas.openxmlformats.org/spreadsheetml/2006/main"}
z = zipfile.ZipFile(sys.argv[1])
shared = []
if "xl/sharedStrings.xml" in z.namelist():
    shared = ["".join(t.text or "" for t in si.iter("{%s}t" % ns["m"])) for si in ET.fromstring(z.read("xl/sharedStrings.xml")).findall("m:si", ns)]
rows = []
for r in ET.fromstring(z.read("xl/worksheets/sheet1.xml")).iter("{%s}row" % ns["m"]):
    row = [""] * 7
    for c in r.findall("m:c", ns):
        i = ord(re.match("[A-Z]+", c.get("r")).group(0)) - 65
        v = c.find("m:v", ns)
        text = "".join(t.text or "" for t in c.iter("{%s}t" % ns["m"]))
        if c.get("t") == "s": text = shared[int(v.text)]
        elif not text and v is not None: text = v.text
        if i < 7: row[i] = text
    rows.append(row)
answers = {"lang.switched": ("yes", ""), "button.undo": ("no", "Dá a padà"), "button.cancel": ("no", ""), "button.approve": ("", "Ọ̀rọ̀ tó gùn jù fún bọ́tìnì")}
for row in rows:
    if row[0] in answers: row[4], row[5] = answers[row[0]]
csv.writer(open(sys.argv[2], "w", newline="", encoding="utf-8")).writerows(rows)
`;
