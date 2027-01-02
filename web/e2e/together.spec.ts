import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe as said } from "./a11y";

// Paying together on the web (docs/spec/pay-together.md, phase 2): the card
// of a bill in its group in each of its states, a share paid from the
// wallet, the second yes with its PIN, the bill's sheet, what who asked
// chooses, asking for one (the first time: who pays a share, the flats and the
// group's wallet), which flat is yours, and the flats in the group's info.
// The server is stood in for whole (its money is the server's own tests',
// api/together_repair_test.go), on a phone at 390 px and a small one at
// 360, light and dark, axe at each step. With TOGETHER_SHOTS=<folder> each
// step is pictured there.

const people = [
  ["me", "Ngozi Eze"],
  ["p1", "Musa Bello"],
  ["p2", "Tunde Ade"],
  ["p3", "Bisi Cole"],
  ["p4", "Amina Yusuf"],
  ["p5", "Sam Udo"],
  ["p6", "Chidi Okafor"],
] as const;

type J = Record<string, unknown>;
const person = (i: number) => ({ person_id: people[i]?.[0], name: people[i]?.[1] });
const soon = (days: number) => new Date(Date.now() + days * 86400_000 + 3600_000).toISOString().slice(0, 10);
const ago = (min: number) => new Date(Date.now() - min * 60_000).toISOString();

/** A bill of 7 flats, ₦5,000 each: Musa in Flat 1, the reader in Flat 7. */
function bill(paid: number, over: J = {}): J {
  return {
    id: "b1",
    group_id: "g1",
    what: "repair",
    title: "Water pump repair",
    building: true,
    total_kobo: 3_500_000,
    amount_kobo: 3_490_000,
    fee_kobo: 10_000,
    paid_kobo: paid * 500_000,
    state: "collecting",
    created_at: ago(90),
    due_on: soon(3),
    asker_id: "p1",
    asked_by: "Musa Bello",
    mine: false,
    more_days_left: 3,
    payee: { kind: "bank", name: "SUNDAY OJO", bank: "GTBank", last4: "6789", asker: false },
    shares: [1, 2, 3, 4, 5, 6, 0].map((who, i) => ({
      id: `s${i}`,
      unit_id: `u${i}`,
      name: `Flat ${i + 1}`,
      people: [person(who)],
      round: 1,
      amount_kobo: 500_000,
      state: i < paid ? "paid" : "asked",
      mine: who === 0,
      ...(i < paid ? { paid_at: ago(80 - i), paid_by: i === 2 ? "Musa Bello" : people[who]?.[1] } : {}),
    })),
    yeses: [],
    yes_needed: 2,
    careful: [],
    back: [],
    can: ["pay", "cant"],
    ...over,
  };
}

const units = (n: number, mine: number[], over: J = {}): J => ({
  building: true,
  can_edit: true,
  only_admins_ask: false,
  units: Array.from({ length: n }, (_, i) => ({ id: `u${i}`, label: `Flat ${i + 1}`, mine: mine.includes(i), people: mine.includes(i) ? [person(0)] : i < 3 ? [person(i + 1)] : [] })),
  ...over,
});

interface World {
  bill: J;
  units: J;
  money: J;
  card?: "together" | "units";
  sent: { method: string; path: string; body: J }[];
  on: Record<string, (body: J) => [number, unknown]>;
}

const world = (over: Partial<World> = {}): World => ({
  bill: bill(3),
  units: units(8, [6]),
  money: { available: true, open: true, name: "Unity House", bank_fee_kobo: 10_000 },
  card: "together",
  sent: [],
  on: {},
  ...over,
});

const payment = (over: J = {}) => ({
  id: "y1",
  status: "prepared",
  payee: "Unity House",
  payee_kind: "once",
  account_name: "Unity House",
  bank_name: "Taskiem",
  account: "••5566",
  amount_kobo: 500_000,
  fee_kobo: 0,
  from: "card",
  prepared_by: "Ngozi Eze",
  mine: true,
  created_at: ago(0),
  route: "wallet",
  pays: { kind: "together", title: "Your share: Water pump repair", group_id: "g1", reference: "b1", settled: false },
  ...over,
});

async function stand(page: Page, w: World) {
  await page.addInitScript(() => localStorage.setItem("taskiem-theme", "system"));
  const message = (id: string, over: J) => ({ id, group_id: "g1", mine: false, sender_id: "p1", sender: "Musa Bello", kind: "text", body: "", created_at: ago(95), ...over });
  await page.route("**/v1/**", async (route: Route) => {
    const r = route.request();
    const path = new URL(r.url()).pathname;
    const key = `${r.method()} ${path}`;
    let body: J = {};
    try {
      body = (r.postDataJSON() as J) ?? {};
    } catch {
      body = {};
    }
    if (r.method() !== "GET") w.sent.push({ method: r.method(), path, body });
    const reply = (status: number, json: unknown) => route.fulfill({ status, contentType: "application/json", body: JSON.stringify(json) });
    const own = w.on[key];
    if (own) return reply(...own(body));
    switch (key) {
      case "GET /v1/me":
        return reply(200, { tenant_id: null, personal: true, businesses: [], roles: [], permissions: [], user: { id: "me", email: "ngozi@example.com", name: "Ngozi Eze", email_verified: true, phone: "+2348030000000" }, auth_method: "phone", factors: { passkey: false, totp: false, password: false } });
      case "GET /v1/me/groups/g1":
        return reply(200, { id: "g1", kind: "group", name: "Unity House", description: "", photo: null, members: 7, role: "admin", left: false, admins_only_post: false, admins_only_edit: false, approve_joins: false, can_post: true, can_edit: true, muted: false, archived: false, mentions: true, unread: 0, mentioned: false, last: "", last_mine: false, last_at: ago(90), joined_at: ago(9999) });
      case "GET /v1/me/groups/g1/members":
        return reply(200, { members: people.map(([id, name], i) => ({ person_id: id, name, role: i < 2 ? "admin" : "member", joined_at: ago(9999), you: i === 0 })), invited: [], waiting: [] });
      case "GET /v1/me/groups/g1/messages":
        return reply(200, {
          more: false,
          messages: [
            message("m1", { body: "Plumber is here. Pump is the problem, not the pipe" }),
            ...(w.card ? [message("m2", { kind: "card", body: "Pay together: Water pump repair", created_at: ago(90), card: w.card === "together" ? { type: "together", title: "Pay together: Water pump repair", together_id: "b1" } : { type: "units", title: "Which flat is yours?" } })] : []),
          ],
        });
      case "GET /v1/me/groups/g1/togethers/b1":
        return reply(200, { together: w.bill });
      case "GET /v1/me/groups/g1/units":
        return reply(200, w.units);
      case "GET /v1/me/groups/g1/money":
        return reply(200, w.money);
      default:
        return r.method() === "GET" ? reply(404, { error: "Not found." }) : reply(200, {});
    }
  });
}

/** axe light and dark, nothing wider than the page, and its picture. */
async function look(page: Page, name: string) {
  const found: string[] = [];
  for (const colorScheme of ["dark", "light"] as const) {
    await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
    await page.waitForTimeout(350);
    if (process.env.TOGETHER_SHOTS) await page.screenshot({ path: `${process.env.TOGETHER_SHOTS}/${name}-${colorScheme}.png` });
    const vs = await axe(page);
    if (vs.length) found.push(said(`${name} (${colorScheme})`, vs));
  }
  expect(found, found.join("\n\n")).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), name).toBeLessThanOrEqual(page.viewportSize()?.width ?? 0);
}

const card = (page: Page) => page.getByTestId("people-card");
const stepUp = (body: J): [number, unknown] | undefined => (body.pin ? undefined : [403, { error: "Confirm with your PIN.", code: "step_up", step_up: "required", methods: ["pin"], operation: "together.yes", target: "you" }]);

test.use({ viewport: { width: 390, height: 844 }, bypassCSP: true });

test("the card while it is collected; my share paid from my wallet", async ({ page }) => {
  const w = world({ bill: bill(6, { careful: ["not_contact"] }) });
  w.on["POST /v1/me/payments"] = () => [201, { payment: payment() }];
  w.on["POST /v1/me/payments/y1/confirm"] = (body) => {
    const ask = stepUp(body);
    if (ask) return ask;
    w.bill = bill(7, { state: "waiting_yes", can: [] });
    return [200, { payment: payment({ status: "paid", paid_at: ago(0) }) }];
  };
  await stand(page, w);
  await page.goto("/you/groups/g1");
  await expect(card(page).getByTestId("together-line")).toContainText("Musa Bello asked · by");
  await expect(card(page).getByTestId("together-count")).toContainText("6 of 7 paid");
  await look(page, "card");
  await card(page).getByRole("button", { name: /Pay my ₦5,000/ }).click();
  await expect(page.getByTestId("wallet-pay-careful")).toContainText("Musa Bello is not in your contacts");
  await expect(page.getByTestId("wallet-pay-note")).toContainText("Kept apart for this alone. It pays SUNDAY OJO");
  await look(page, "pay");
  expect(w.sent.find((x) => x.path === "/v1/me/payments")?.body).toEqual({ together: { group_id: "g1", id: "b1", unit_id: "u6" }, from: "card", amount_kobo: 500_000 });
  await page.getByTestId("pay-confirm").click();
  await page.getByTestId("pay-pin").fill("1234");
  await page.getByTestId("pay-pin-confirm").click();
  await page.getByTestId("wallet-pay-done").click();
  await expect(card(page)).toContainText("All 7 flats paid");
});

test("the second yes, with the PIN", async ({ page }) => {
  const musa = { person_id: "p1", name: "Musa Bello", yes: true, at: ago(5), mine: false };
  const w = world({ bill: bill(7, { state: "waiting_yes", yeses: [musa], yes_needed: 1, can: ["yes", "no"], photo_message_id: "m1" }) });
  w.on["POST /v1/me/groups/g1/togethers/b1/yes"] = (body) => {
    const ask = stepUp(body);
    if (ask) return ask;
    w.bill = bill(7, { state: "sending", yeses: [musa, { ...musa, person_id: "me", mine: true }], yes_needed: 0, can: [] });
    return [200, { together: w.bill }];
  };
  await stand(page, w);
  await page.goto("/you/groups/g1");
  await expect(card(page)).toContainText("Send to SUNDAY OJO?");
  await expect(card(page)).toContainText("Waiting for you");
  await look(page, "yes");
  await card(page).getByTestId("together-yes").click();
  const ask = page.getByRole("dialog");
  await expect(ask).toContainText("Send ₦34,900 to SUNDAY OJO");
  await ask.getByLabel("Your PIN").fill("1234");
  await ask.getByLabel("Your PIN").press("Enter");
  await expect(card(page).getByTestId("together-state")).toHaveText("Being sent");
  expect(w.sent.filter((x) => x.path.endsWith("/yes")).at(-1)?.body).toEqual({ yes: true, pin: "1234" });
});

test("not complete: who asked chooses, on a small phone, from a reminder's link", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  const short = { mine: true, asked_by: "You", asker_id: "me" };
  const w = world({ bill: bill(5, { ...short, state: "short", due_on: soon(-1), ends_at: new Date(Date.now() + 6 * 86400_000).toISOString(), gap: { kobo: 1_000_000, units: 2, payers: 5, each_kobo: 200_000 }, can: ["more_days", "share_gap", "give_back", "cancel"] }) });
  w.on["POST /v1/me/groups/g1/togethers/b1/choose"] = () => {
    w.bill = bill(5, { ...short, can: ["remind", "cancel", "pay"] });
    return [200, { together: w.bill }];
  };
  await stand(page, w);
  await page.goto("/you/groups/g1?pay=b1");
  const sheet = page.getByTestId("together-sheet");
  await expect(sheet.getByTestId("together-stands")).toHaveText("Not complete: 5 of 7 flats paid");
  await look(page, "short-sheet");
  await sheet.getByRole("button", { name: "Choose what to do" }).click();
  await expect(sheet).toContainText("₦10,000 short");
  await expect(sheet.getByTestId("together-share_gap")).toContainText("₦2,000 more from each of the 5");
  await look(page, "choose");
  await sheet.getByTestId("together-more_days").click();
  await expect(sheet.getByTestId("together-stands")).toHaveText("5 of 7 flats have paid");
  expect(w.sent.at(-1)?.body).toEqual({ choice: "more_days" });
  await expect(sheet.getByTestId("together-remind")).toHaveText("Remind 2 flats");
  await expect(sheet.getByTestId("together-paid")).toContainText("Paid by Musa Bello");
  await look(page, "sheet");
});

test("asked before the person joined", async ({ page }) => {
  const w = world();
  w.on["GET /v1/me/groups/g1/togethers/b1"] = () => [404, { error: "Not here.", code: "not_found" }];
  await stand(page, w);
  await page.goto("/you/groups/g1");
  await expect(card(page)).toContainText("Asked before you joined");
  await expect(card(page).getByRole("button")).toHaveCount(0);
});

test("the first time in a group, then the bill", async ({ page }) => {
  const w = world({ card: undefined, money: { available: true, open: false, suggested_name: "Unity House", bank_fee_kobo: 10_000 } });
  w.on["POST /v1/me/groups/g1/money"] = () => [201, { available: true, open: true, name: "Unity House", bank_fee_kobo: 10_000 }];
  w.on["PUT /v1/me/groups/g1/units"] = () => [200, units(7, [6])];
  w.on["POST /v1/me/groups/g1/togethers"] = () => [201, { together: bill(0, { mine: true }) }];
  w.on["GET /v1/me/payments/banks"] = () => [200, { from: "iswallet/taskiem", banks: [{ code: "058", name: "Guaranty Trust Bank", likely: true }, { code: "044", name: "Access Bank" }] }];
  w.on["POST /v1/me/payments/name-check"] = () => [200, { account: "••6789", banks: [{ bank_code: "058", bank_name: "Guaranty Trust Bank", account_name: "SUNDAY OJO" }] }];
  await stand(page, w);
  await page.goto("/you/groups/g1");
  await page.getByTestId("group-share-button").click();
  await page.getByTestId("share-pay").click();
  const sheet = page.getByTestId("together-ask-sheet");
  await expect(sheet).toContainText("Who pays a share?");
  // Nothing is picked for them.
  await expect(page.getByTestId("together-next")).toBeDisabled();
  await sheet.getByText("Each flat, shop or house").click();
  await look(page, "building");
  await page.getByTestId("together-next").click();
  await page.getByTestId("together-flats-count").fill("7");
  await sheet.getByRole("button", { name: /Flat 7/ }).click();
  await look(page, "flats");
  await page.getByTestId("together-next").click();
  await look(page, "wallet");
  await page.getByTestId("together-next").click();
  await expect(page.getByTestId("together-ask")).toHaveText("Ask 7 flats");
  expect(w.sent.find((x) => x.path.endsWith("/money"))?.body).toEqual({ name: "Unity House", email: "ngozi@example.com" });
  const put = w.sent.find((x) => x.path.endsWith("/units"))?.body as { units: unknown[]; mine: number[] };
  expect([put.units.length, put.mine]).toEqual([7, [6]]);

  // Refused here first, in words.
  await page.getByTestId("together-ask").click();
  await expect(sheet.getByRole("alert")).toContainText("Say how much, like 35,000.");
  await page.getByTestId("together-amount").fill("34,900");
  await page.getByTestId("together-title").fill("Water pump repair");
  await expect(page.getByTestId("together-who")).toContainText("7 flats, ₦5,000 each");
  await page.getByTestId("together-to").click();
  await page.getByTestId("together-account").fill("0123456789");
  await sheet.getByRole("button", { name: "Guaranty Trust Bank" }).click();
  await expect(page.getByTestId("together-name")).toHaveText("SUNDAY OJO");
  await look(page, "to");
  await page.getByTestId("together-to-done").click();
  await expect(page.getByTestId("together-to")).toContainText("SUNDAY OJO");
  await look(page, "ask");
  await page.getByTestId("together-who").click();
  await sheet.getByRole("checkbox", { name: /Flat 6/ }).uncheck();
  await expect(sheet).toContainText("6 of 7 flats");
  await look(page, "who");
  await page.getByTestId("together-next").click();
  await page.getByTestId("together-ask").click();
  await expect(sheet).toHaveCount(0);
  const asked = w.sent.find((x) => x.path.endsWith("/togethers"))?.body;
  expect(asked).toEqual({ what: "repair", title: "Water pump repair", amount_kobo: 3_490_000, due_on: soon(7), payee: { bank_code: "058", account_number: "0123456789" }, shares: [0, 1, 2, 3, 4, 6].map((i) => ({ unit_id: `u${i}` })) });
});

test("friends: each person has a share, and a trip; a market line says shops", async ({ page }) => {
  const w = world({ card: undefined, units: { ...units(0, []), building: undefined } });
  w.on["PUT /v1/me/groups/g1/units"] = (body) => [200, { ...units(0, []), building: body.building }];
  await stand(page, w);
  await page.goto("/you/groups/g1");
  const sheet = page.getByTestId("together-ask-sheet");
  const open = async () => {
    await page.getByTestId("group-share-button").click();
    await page.getByTestId("share-pay").click();
  };
  await open();
  await sheet.getByText("Each person").click();
  await page.getByTestId("together-next").click();
  await expect(page.getByTestId("together-ask")).toHaveText(/^Ask \d+ people$/);
  expect(w.sent.find((x) => x.path.endsWith("/units"))?.body).toMatchObject({ building: false });
  await sheet.getByText("Trip", { exact: true }).click();
  await expect(page.getByTestId("together-title")).toHaveAttribute("placeholder", "Bus to Badagry");
  await expect(sheet).not.toContainText(/flat/i);
  await look(page, "trip");

  await page.reload();
  await open();
  await sheet.getByText("Each flat, shop or house").click();
  await page.getByTestId("together-next").click();
  await page.getByTestId("together-called").selectOption("Shop");
  await expect(sheet).toContainText("How many shops?");
  await expect(sheet.getByRole("button", { name: /Shop 2/ })).toBeVisible();
  await look(page, "shops");
});

test("which flat is yours, and the flats in the group's info", async ({ page }) => {
  const w = world({ card: "units", units: units(8, []) });
  w.on["PUT /v1/me/groups/g1/units/mine"] = (body) => {
    w.units = units(8, (body.unit_ids as string[]).map((x) => Number(x.slice(1))));
    return [200, w.units];
  };
  w.on["PUT /v1/me/groups/g1/units"] = (body) => {
    w.units = { ...w.units, ...(body.only_admins_ask !== undefined ? { only_admins_ask: body.only_admins_ask } : {}) };
    return [200, w.units];
  };
  await stand(page, w);
  await page.goto("/you/groups/g1");
  await card(page).getByRole("button", { name: /Flat 5/ }).click();
  await look(page, "units");
  await card(page).getByTestId("together-flats-done").click();
  await expect(card(page).getByTestId("together-flats-done")).toHaveText("Saved");
  expect(w.sent.at(-1)?.body).toEqual({ unit_ids: ["u4"] });
  await page.goto("/you/groups/g1/info");
  const section = page.getByTestId("group-together");
  await expect(section).toContainText("8 flats");
  await section.scrollIntoViewIfNeeded();
  await look(page, "info");
  await page.getByTestId("together-only-admins").click();
  await expect(page.getByTestId("together-only-admins")).toBeChecked();
  await section.getByRole("button", { name: "Change Flat 8" }).click();
  await page.getByTestId("together-flat-name").fill("Boys' quarters");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect.poll(() => (w.sent.at(-1)?.body.units as { label: string }[] | undefined)?.at(-1)?.label).toBe("Boys' quarters");
});
