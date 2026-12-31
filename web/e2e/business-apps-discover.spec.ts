import { mkdirSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Companies' apps in Discover (docs/spec/business-apps.md §6.10): a person
// finds one, looks at its examples and adds it; its company writes what
// people read of it; and Taskiem's people look at that first. The answers
// are given here (api/business_apps_discover_test.go runs the real ones).
// Light and dark, on a phone and a computer. APPS_SHOTS keeps pictures.
test.use({ bypassCSP: true });

const shots = process.env.APPS_SHOTS;
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const letters = () => Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 8);

async function look(page: Page, name: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    if (shots) {
      mkdirSync(shots, { recursive: true });
      await page.screenshot({ path: `${shots}/${name}-${scheme}.png` });
    }
    const vs = await axe(page);
    expect(vs, describe(`${name} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  const wide = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(wide, `${name} scrolls sideways`).toBeLessThanOrEqual(0);
}

const found = (handle: string, name: string, colour: string, line: string, more: Record<string, unknown> = {}) => ({ handle, name, colour, line, company: `${name} Ltd`, kind: "money", added: false, known: false, ...more });
const APPS = [
  found("gorro", "Gorro", "purple", "Savings, loans and Ajo", { added: true }),
  found("adasalon", "Ada Salon", "orange", "Book your hair", { known: true, kind: "other" }),
  found("swiftgo", "SwiftGo", "teal", "Rides, and parcels you can follow", { kind: "transport" }),
  found("carewell", "CareWell", "blue", "Book a doctor", { kind: "health" }),
];
const KINDS = ["Money", "Transport", "Health", "School", "Fitness", "Food", "Other"].map((name) => ({ key: name.toLowerCase(), name }));
const SWIFT = {
  handle: "swiftgo",
  name: "SwiftGo",
  about: "Rides and parcels",
  colour: "teal",
  company: "SwiftGo Logistics Ltd",
  checked_at: "2026-12-20T09:00:00Z",
  status: "live",
  commands: [
    { name: "ride", title: "Ask for a ride", about: "From where you are, to where you say" },
    { name: "parcel", title: "Send a parcel", about: "" },
  ],
  asks: ["name", "phone"],
  sees: [],
  added: false,
  reminders: true,
  help: { phone: "+2348031234567" },
};
const EXAMPLES = [
  { command: "home", title: "Your SwiftGo", answer: { type: "home", title: "Your SwiftGo", tiles: [{ label: "Rides", value: "12" }, { label: "Parcels", value: "3" }] } },
  { command: "ride", title: "Ask for a ride", answer: { type: "card", title: "Bodija to Ring Road", sub: "Musa is 4 minutes away", pairs: [{ label: "Bike", value: "Red Bajaj" }, { label: "To pay", value: "₦1,200" }] } },
  { command: "track", title: "See where it is", answer: { type: "progress", title: "Your parcel", sub: "Out for delivery", progress: { value: "3", target: "4", percent: 78 } } },
];
const PERSON = {
  tenant_id: null,
  personal: true,
  roles: [],
  permissions: [],
  auth_method: "phone",
  user: { id: "0192e2e0-0000-7000-8000-00000000d001", email: "p@phone.taskiem.invalid", email_placeholder: true, name: "Tunde Bello", phone: "+2348031234567" },
  tenants: [],
};
const BUSINESS = {
  business: "b1", name: "Ada Salon", tagline: "Hair that stays", category: "beauty", category_name: "Beauty", area: "Bodija", photos: [], hours: {}, open_now: true, line: "Open now, closes at 18:00",
  can_chat: true, has_shop: true, has_book: true, app: { handle: "adasalon", name: "Ada Salon", about: "Book and change times by asking", added: false },
};

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1440, height: 900 }]] as const) {
  const at = viewport.width;

  test(`a person finds an app in Discover and adds it, on ${size}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    let shown = true;
    const asked: Record<string, unknown>[] = [];
    await page.route("**/v1/me", (r) => r.fulfill(json(PERSON)));
    await page.route("**/v1/me/**", (r) => r.fulfill(json({ error: "not found" }, 404)));
    await page.route("**/v1/me/pin", (r) => r.fulfill(json({ set: false, digits: 4, ways: ["code"], code_to: "" })));
    await page.route("**/v1/me/invitations", (r) => r.fulfill(json({ invitations: [] })));
    await page.route(/\/v1\/me\/(chats|conversations)(\?|$)/, (r) => r.fulfill(json({ chats: [], unread: 0, requests: 0 })));
    await page.route(/\/v1\/me\/apps\/find/, (r) => r.fulfill(json({ app: SWIFT })));
    await page.route("**/v1/me/apps", (r) => r.fulfill(json(r.request().method() === "POST" ? { messages: [] } : { apps: [] })));
    await page.route("**/v1/discover/categories", (r) => r.fulfill(json({ categories: [{ key: "food", name: "Food and drinks" }] })));
    await page.route("**/v1/discover/search", (r) => r.fulfill(json({ results: [], more: false })));
    await page.route("**/v1/discover/b1", (r) => r.fulfill(json(BUSINESS)));
    await page.route("**/v1/discover/apps", (r) => {
      const b = r.request().postDataJSON() as { q?: string; kind?: string };
      asked.push(b);
      const apps = APPS.filter((a) => (!b.kind || a.kind === b.kind) && (!b.q || a.handle === "swiftgo"));
      return r.fulfill(json({ shown, kinds: KINDS, apps: shown ? apps : [], more: false }));
    });
    await page.route("**/v1/discover/apps/swiftgo", (r) => r.fulfill(json({ app: SWIFT, kind: "transport", line: "Rides, and parcels you can follow", examples: EXAMPLES })));

    await page.goto("/you/discover");
    const part = page.getByTestId("discover-apps-part");
    await expect(part.getByRole("heading", { name: "Apps for your chat" })).toBeVisible();
    await look(page, `discover-start-${at}`);
    await page.getByTestId("discover-search").fill("bike ride");
    await expect(part.getByRole("heading", { name: "Apps", exact: true })).toBeVisible();
    await expect(part.getByTestId("found-app")).toHaveCount(1);
    expect(asked.at(-1)).toEqual({ q: "bike ride" });

    await page.goto("/you/discover/apps");
    for (const h of ["Yours", "From businesses you know", "More apps"]) await expect(page.getByRole("heading", { name: h })).toBeVisible();
    await look(page, `discover-apps-${at}`);
    await page.getByRole("button", { name: "Transport" }).click();
    await expect(page.getByTestId("found-app")).toHaveCount(1);
    expect(asked.at(-1)).toEqual({ kind: "transport" });
    await page.getByRole("link", { name: /^SwiftGo/ }).click();

    await expect(page.getByRole("heading", { level: 1 })).toContainText("SwiftGo");
    await expect(page.getByTestId("app-example")).toHaveCount(3);
    await expect(page.getByText("It asks for your name and phone number")).toBeVisible();
    await look(page, `discover-app-${at}`);
    await page.getByTestId("discover-app-add").click();
    await expect(page.getByTestId("app-add")).toContainText("SwiftGo Logistics Ltd");
    const added = page.waitForRequest((r) => r.url().endsWith("/v1/me/apps") && r.method() === "POST");
    await page.getByTestId("app-add-go").click();
    expect((await added).postDataJSON()).toEqual({ handle: "swiftgo", sees: ["name", "phone"], reminders: true });
    await expect(page).toHaveURL(/\/you\/taskiem$/);

    await page.goto("/you/discover/b1");
    await expect(page.getByTestId("discover-business-app")).toContainText("Ada Salon in your Taskiem chat");
    await look(page, `discover-business-${at}`);

    // Until enough are there, Discover says nothing of apps.
    shown = false;
    await page.goto("/you/discover");
    await expect(page.getByTestId("discover-nothing")).toBeVisible();
    await expect(part).toHaveCount(0);
    await page.goto("/you/discover/apps");
    await expect(page.getByTestId("discover-apps-none")).toContainText("No apps yet");
  });

  test(`a company writes what Discover says of its app, on ${size}`, async ({ browser }) => {
    const page = await (await browser.newContext({ viewport, bypassCSP: true })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: { "X-Taskiem-Request": "1" },
      data: { tenant: `Swift ${letters()}`, email: `${letters()}-${letters()}@apps.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    await page.route("**/v1/app", (q) =>
      q.fulfill(
        json({
          status: "live", rev: 7, problems: [], changed: false, live: { version: 3, state: "live", handle: "swiftgo", name: "SwiftGo", published_at: "2026-12-20T09:00:00Z" },
          document: { app: "app/v1", handle: "swiftgo", name: "SwiftGo", about: "Rides and parcels", colour: "teal", commands: SWIFT.commands },
          checked_as: "SwiftGo Logistics Ltd", checked_at: "2026-12-20T09:00:00Z", hosts: [], tools: [], people: 12, plan_ok: true, colours: ["teal"], sees: [], can_publish: true,
        }),
      ),
    );
    let l: Record<string, unknown> = {
      on: false, draft: { kind: "", line: "Rides and parcels", words: [], shown: [] }, examples: [], waiting: false, changed: true, kinds: KINDS, can_example: true, app_live: true, can_publish: true, open: true, from: 10,
    };
    const puts: Record<string, unknown>[] = [];
    await page.route("**/v1/app/listing", (q) => {
      if (q.request().method() === "PUT") {
        const { on, send, ...draft } = q.request().postDataJSON() as Record<string, unknown>;
        puts.push({ on, send, ...draft });
        l = { ...l, on, draft, waiting: !!send, changed: !send };
      }
      return q.fulfill(json(l));
    });
    await page.route("**/v1/app/listing/examples", (q) => {
      l = { ...l, examples: EXAMPLES, draft: { ...(l.draft as object), shown: ["home", "ride"] } };
      return q.fulfill(json(l));
    });
    await page.goto("/app?tab=discover");
    const send = page.getByTestId("app-listing-send");
    await expect(send).toBeDisabled();
    await page.getByRole("switch", { name: "In Discover" }).click();
    await expect(send).toBeEnabled();
    await page.getByRole("button", { name: "Transport" }).click();
    await page.getByLabel("One line about it").fill("Rides, and parcels you can follow");
    await page.getByLabel("Words people may search").fill("bike, okada, dispatch rider");
    // Making the examples keeps what is written and not saved yet.
    await page.getByTestId("app-examples").click();
    await expect(page.getByLabel("One line about it")).toHaveValue("Rides, and parcels you can follow");
    await expect(page.getByTestId("app-listing-preview").getByTestId("app-example")).toHaveCount(2);
    await page.getByRole("checkbox", { name: /See where it is/ }).check();
    await look(page, `listing-${at}`);
    await send.click();
    await expect(page.getByText("Taskiem is looking at it.")).toBeVisible();
    expect(puts.at(-1)).toEqual({ on: true, send: true, kind: "transport", line: "Rides, and parcels you can follow", words: ["bike", "okada", "dispatch rider"], shown: ["home", "ride", "track"] });
    await expect(send).toBeDisabled();
  });
}

test("Taskiem's people look at what an app says in Discover", async ({ page }) => {
  await page.route("**/v1/ops/me", (r) =>
    r.fulfill(
      json({
        operator: { id: "o1", email: "mod@taskiem.test", name: "Musa", auth_method: "passkey", expires_at: new Date(Date.now() + 3_600_000).toISOString(), roles: ["moderator"] },
        reviewer: false, can: ["home", "trust", "business.view"], alone: false, lock_minutes: 15,
      }),
    ),
  );
  const sent = { kind: "transport", line: "Rides, and parcels you can follow", words: ["bike", "okada"], examples: EXAMPLES };
  await page.route("**/v1/ops/app-listings**", (r) =>
    r.fulfill(
      json({
        listings: [{ tenant: "0192e2e0-0000-7000-8000-00000000e001", business: "SwiftGo", checked_as: "SwiftGo Logistics Ltd", handle: "swiftgo", name: "SwiftGo", colour: "teal", wanted: true, sent, sent_rev: 2, sent_at: "2026-12-31T09:00:00Z", sent_by: "ada@swiftgo.example", live: { ...sent, line: "Rides", examples: [] }, live_at: "2026-12-30T09:00:00Z" }],
        listed: 4, from: 10,
      }),
    ),
  );
  await page.goto("/ops/app-listings");
  await expect(page.getByTestId("ops-app-listed")).toHaveText("4 apps are in Discover. People see apps once 10 are there.");
  await expect(page.getByTestId("ops-app-listing")).toContainText("Found by: bike, okada.");
  await expect(page.getByRole("button", { name: "Put it in Discover with passkey" })).toBeEnabled();
  await expect(page.getByRole("button", { name: "Refuse with passkey" })).toBeDisabled();
  await look(page, "ops-app-listings");
});
