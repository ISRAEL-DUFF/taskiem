import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Riders by voice on the web (docs/spec/voice.md §33, V6; drawings v6-1
// and v6-2): a rider business's Deliveries with the microphone, a voice
// note's quiet line with Wrong one? (never Undo), the question "Which one
// did you deliver?" answered by a tap, one delivery with what was said,
// "delivered" waiting for the photo, Customer not home, the business's
// order with what the rider said (never Play: the recording stays in the
// rider's business), and the rider's names. The
// business is the server's own; the e2e server has no speech service and
// no rider holding deliveries, so the deliveries and what each recording
// is heard as are stood in for here (the API's tests read rider words for
// real: api/voice_riders_test.go).
test.use({
  bypassCSP: true,
  viewport: { width: 390, height: 844 },
  permissions: ["microphone"],
  launchOptions: {
    args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"],
  },
});

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
const json = (route: Route, body: unknown, status = 200) => route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@riders.test`, name: "Bayo Rider", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
}

/** Voice on, with a speech service said to be set up (the e2e server has none). */
async function voiceOn(page: Page) {
  const on = await page.request.put("/v1/voice/settings", { headers: H, data: { on: true } });
  expect(on.ok(), await on.text()).toBeTruthy();
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    // A page navigating away mid-request disposes the answer: nothing to stand in then.
    try {
      const res = await route.fetch();
      await route.fulfill({ response: res, json: { ...(await res.json()), on: true, available: true } });
    } catch {
      // the page moved on
    }
  });
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  for (const width of [390, 360]) {
    await page.setViewportSize({ width, height: 844 });
    const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(over, `${where} at ${width}px`).toBeLessThanOrEqual(0);
  }
  await page.setViewportSize({ width: 390, height: 844 });
}

const today = (hhmm: string) => {
  const d = new Date();
  const day = new Intl.DateTimeFormat("en-CA", { timeZone: "Africa/Lagos", year: "numeric", month: "2-digit", day: "2-digit" }).format(d);
  return `${day}T${hhmm}:00+01:00`;
};

const command = (over: Record<string, unknown>) => ({
  said_at: new Date().toISOString(),
  state: "recorded",
  words: "",
  line: "",
  reason: "",
  where: "",
  seconds: 2,
  by: { id: "u1", name: "Bayo Rider" },
  can_undo: false,
  can_sort: true,
  has_recording: true,
  twice: false,
  twice_seen: false,
  ...over,
});

const O = {
  q7: "0192e2e0-0000-7000-8000-0000000d0001",
  l4: "0192e2e0-0000-7000-8000-0000000d0002",
  a1: "0192e2e0-0000-7000-8000-0000000d0003",
  p1: "0192e2e0-0000-7000-8000-0000000d0004",
};

/** The rider business's deliveries, as GET /v1/trade-orders answers them. */
function deliveries() {
  const base = { order_status: "accepted", link: "l1", buyer: "b1", reference: "PO-1", lines: [], invoice_at: "accepted", auto_accept: false, placed_by_seller: false, created_at: today("10:00"), updated_at: today("11:40") };
  return new Map<string, Record<string, unknown>>([
    [
      O.q7,
      {
        ...base, id: O.q7, order_reference: "TK-Q7R8", buyer_name: "Mama Put", total_kobo: 100_000, status: "arrived",
        delivery: { delivery_id: "d1", pickup: "Mama Put, 12 Herbert Macaulay Way", drop_area: "Yaba", proof_required: true, door_payment: true, picked_up_at: today("11:20"), arrived_at: today("11:40"), cash_kobo: 1_850_000, customer: { name: "Ngozi", phone: "08031234567", address: "4 Akoka Road, Yaba", landmark: "by the blue gate" } },
        said: [{ words: "I'm at the door", at: today("11:40"), step: "arrived", command_id: "0192e2e0-0000-7000-8000-0000000c0001", by: "Bayo Rider", told: "Ngozi", line: "TK-Q7R8: Ngozi told you're at the door", playable: true, wrong: true }],
      },
    ],
    [
      O.l4,
      {
        ...base, id: O.l4, order_reference: "TK-L4M5", buyer_name: "Ada Stores", total_kobo: 150_000, status: "arrived",
        delivery: { delivery_id: "d2", pickup: "Ada Stores, Lekki", drop_area: "Lekki", proof_required: false, door_payment: false, picked_up_at: today("11:52"), arrived_at: today("11:58"), customer: { name: "Ngozi", phone: "08039876543", address: "4 Akoka Road, Lekki" } },
      },
    ],
    [
      O.p1,
      {
        ...base, id: O.p1, order_reference: "TK-P1Q2", buyer_name: "Mama Put", total_kobo: 100_000, status: "dispatched", updated_at: today("11:30"),
        // "delivered" said while still on the way: it waits for the photo.
        needs_photo: true, needs_photo_command: "0192e2e0-0000-7000-8000-0000000c0020",
        delivery: { delivery_id: "d4", pickup: "Mama Put, 12 Herbert Macaulay Way", drop_area: "Surulere", proof_required: true, door_payment: false, picked_up_at: today("11:30"), customer: { name: "Tunde", phone: "08030000000", address: "2 Bode Thomas" } },
      },
    ],
    [
      O.a1,
      {
        ...base, id: O.a1, order_reference: "TK-A1B2C3", buyer_name: "Ada Stores", total_kobo: 150_000, status: "delivered", delivered_at: today("11:44"),
        delivery: { delivery_id: "d3", drop_area: "Ajah", proof_required: false, door_payment: false },
        said: [{ words: "delivered", at: today("11:44"), step: "delivered", command_id: "0192e2e0-0000-7000-8000-0000000c0003", by: "Bayo Rider", told: "Ngozi", playable: true, wrong: false }],
      },
    ],
  ]);
}

test("a rider says what happened: the line, Wrong one?, which one, the photo, not home", async ({ page }) => {
  test.setTimeout(150_000);
  await signUp(page, `Swift Dispatch ${letters()}`);
  await voiceOn(page);

  const orders = deliveries();
  const steps: string[] = [];
  const photos: string[] = [];
  const reasons: string[] = []; // why a delivery could not be made
  await page.route(/\/v1\/trade-orders(\/.*)?(\?.*)?$/, async (route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    // The list carries neither what was said nor the cash and Customer
    // not home: those are on one delivery's read, with what was said beside
    // the order (as the server answers).
    const bare = (o: Record<string, unknown>) => {
      const { said: _said, ...order } = o;
      void _said;
      return order;
    };
    if (path === "/v1/trade-orders")
      return json(route, {
        orders: [...orders.values()].map((o) => {
          const { cash_kobo: _c, not_home_at: _n, ...delivery } = o.delivery as Record<string, unknown>;
          void _c;
          void _n;
          return { ...bare(o), delivery };
        }),
      });
    const [, , , id = "", step] = path.split("/");
    const o = orders.get(id);
    if (!o) return json(route, { error: "not found" }, 404);
    if (req.method() === "POST" && step) {
      steps.push(`${id}:${step}`);
      if (step === "could_not") reasons.push((req.postDataJSON() as { reason: string }).reason);
      if (step === "delivered" || step === "cash") {
        photos.push(req.headers()["content-type"] ?? "");
        Object.assign(o, { status: "delivered", delivered_at: new Date().toISOString() });
      }
      if (step === "not_home") Object.assign(o, { delivery: { ...(o.delivery as object), not_home_at: today("12:04") } });
      return json(route, { order: bare(o) });
    }
    return json(route, { order: bare(o), said: o.said ?? [] });
  });

  // What each recording is heard as: on the list, a delivered with Ngozi
  // told; on TK-Q7R8, a delivered that waits for its photo. The which-one
  // question from an earlier note waits to be answered.
  const read = new Map<string, Record<string, unknown>>();
  const forms: string[] = [];
  const answers: unknown[] = [];
  const wrongs: string[] = [];
  const which = "0192e2e0-0000-7000-8000-0000000c0009";
  read.set(
    which,
    command({
      id: which, state: "unsorted", words: "delivered", reason: "both are at the door", ask: "delivery", made_kind: "delivery_step", question: "Which one did you deliver?",
      choices: [{ label: "TK-Q7R8 · Yaba", value: "TK-Q7R8" }, { label: "TK-L4M5 · Lekki", value: "TK-L4M5" }, { label: "Neither", value: "neither" }],
    }),
  );
  await page.route("**/v1/voice/commands**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    if (req.method() === "POST" && url.pathname === "/v1/voice/commands") {
      const body = req.postDataBuffer()?.toString("latin1") ?? "";
      forms.push(body);
      const id = /name="id"\r\n\r\n([^\r]+)/.exec(body)?.[1] ?? "";
      const where = /name="where"\r\n\r\n([^\r]+)/.exec(body)?.[1] ?? "";
      read.set(
        id,
        where.startsWith("delivery ")
          ? command({ id, state: "needs_photo", words: "delivered", line: "", delivery_ref: "TK-Q7R8", made_kind: "delivery_step", made_id: O.q7, delivery: { ref: "TK-Q7R8", business: "Mama Put", area: "Yaba", step: "delivered" } })
          : command({ id, words: "delivered TK-A1B2C3", line: "TK-A1B2C3 delivered · Ngozi told", made_kind: "delivery_step", made_id: O.a1, wrong: true, delivery: { ref: "TK-A1B2C3", business: "Ada Stores", area: "Ajah", step: "delivered", told: "Ngozi" } }),
      );
      return json(route, { id, state: "received" }, 202);
    }
    const id = url.pathname.split("/")[4] ?? "";
    if (req.method() === "POST" && url.pathname.endsWith("/answer")) {
      answers.push(req.postDataJSON());
      const done = { ...read.get(id), state: "recorded", question: "", choices: null, line: "TK-Q7R8 delivered · Ngozi told" };
      read.set(id, done);
      return json(route, done);
    }
    if (req.method() === "POST" && url.pathname.endsWith("/wrong") && id === "0192e2e0-0000-7000-8000-0000000c0001")
      return json(route, { error: "Wrong one? can be sent within 30 minutes of the step" }, 409);
    if (req.method() === "POST" && url.pathname.endsWith("/wrong")) {
      wrongs.push(id);
      return json(route, { ...(read.get(id) ?? command({ id })), wrong: false, line: id === O.a1 ? "" : "Ada Stores was told" });
    }
    const ids = url.searchParams.get("ids");
    const all = [...read.values()];
    const open = (c: Record<string, unknown>) => c.state === "unsorted" || c.state === "needs_photo";
    const list = ids ? all.filter((c) => ids.split(",").includes(String(c.id))) : url.searchParams.get("tab") === "to_sort" ? all.filter(open) : all;
    const unsorted = all.filter(open).length;
    return json(route, { commands: list, to_sort: unsorted, to_sort_by: { unsorted } });
  });

  // 1 · Deliveries: Held, Offered, Done today, the rows and what to say.
  await page.goto("/trade-orders");
  await expect(page.getByRole("heading", { name: "Deliveries", exact: true })).toBeVisible();
  const chips = page.getByRole("group", { name: "Show" });
  await expect(chips.getByRole("button", { name: "Held · 3" })).toBeVisible();
  await expect(chips.getByRole("button", { name: "Done today · 1" })).toBeVisible();
  const rows = page.getByTestId("rider-delivery");
  await expect(rows.filter({ hasText: "TK-Q7R8 · Mama Put" })).toContainText("to Yaba · at the door 11:40");
  await expect(rows.filter({ hasText: "TK-Q7R8 · Mama Put" })).toContainText("At the door");
  await expect(rows.filter({ hasText: "TK-A1B2C3" })).toContainText("to Ajah · delivered 11:44");
  await expect(page.getByTestId("rider-hint")).toContainText("Say what happened");
  // 4 · Which one? from an earlier note: a tap each, nothing done until then.
  const ask = page.getByTestId("rider-question");
  await expect(ask.getByRole("heading", { name: "Which one did you deliver?" })).toBeVisible();
  await expect(ask).toContainText("“delivered” · both are at the door · Asked");
  await axeBoth(page, "a rider's Deliveries");
  // A chip shows only its own.
  await chips.getByRole("button", { name: "Done today · 1" }).click();
  await expect(rows).toHaveCount(1);
  await chips.getByRole("button", { name: "Done today · 1" }).click();
  await expect(rows).toHaveCount(4);
  await ask.getByRole("button", { name: "TK-Q7R8 · Yaba" }).click();
  await expect.poll(() => answers).toEqual([{ value: "TK-Q7R8" }]);
  await expect(ask).toHaveCount(0);

  // 1 · One voice note on the list: the quiet line, Wrong one?, no Undo.
  const mic = page.getByTestId("voice-mic-top");
  await mic.click();
  await page.getByRole("dialog", { name: "I’m listening" }).getByRole("button", { name: "Start talking" }).click();
  const bar = page.getByTestId("voice-listening");
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await bar.getByRole("button", { name: "Done" }).click();
  const line = page.getByTestId("voice-line").filter({ hasText: "TK-A1B2C3 delivered · Ngozi told" });
  await expect(line).toBeVisible({ timeout: 10_000 });
  expect(forms[0]).toMatch(/name="where"\r\n\r\ndeliveries\r\n/);
  await expect(line.getByRole("button", { name: "Undo" })).toHaveCount(0);
  await axeBoth(page, "a rider's quiet line");
  await line.getByRole("button", { name: "Wrong one?" }).click();
  const sure = page.getByRole("dialog");
  await expect(sure).toContainText("Nothing is put back by itself: Ada Stores is told and puts it right.");
  await sure.getByRole("button", { name: "Tell Ada Stores" }).click();
  await expect(page.getByTestId("voice-line").filter({ hasText: "Ada Stores was told" })).toBeVisible();
  expect(wrongs).toHaveLength(1);

  // 6 · Cash said that is not what is due: asked, with Type it.
  const cashQ = "0192e2e0-0000-7000-8000-0000000c0010";
  read.set(
    cashQ,
    command({
      id: cashQ, state: "unsorted", words: "delivered, collected fifteen thousand cash", reason: "₦18,500 is due", ask: "cash", made_kind: "delivery_step", made_id: O.q7, question: "₦15,000 cash?",
      delivery: { ref: "TK-Q7R8", business: "Mama Put", area: "Yaba", step: "delivered", cash_kobo: 1_500_000 },
      choices: [{ label: "₦18,500, all of it", value: "all" }, { label: "₦15,000, short", value: "short" }, { label: "Type it", value: "type" }],
    }),
  );

  // 2 · One delivery: the steps, the pickup, the drop with Call, the cash,
  // and what was said with who was told.
  await page.goto(`/trade-orders/${O.q7}`);
  await expect(page.getByRole("heading", { name: "TK-Q7R8", exact: true })).toBeVisible();
  await expect(page.getByTestId("rider-hero")).toContainText("₦18,500");
  await expect(page.getByTestId("rider-steps").locator('[aria-current="step"]')).toHaveText("At the door");
  await expect(page.getByTestId("rider-drop")).toContainText("08031234567 · 4 Akoka Road, Yaba · by the blue gate");
  await expect(page.getByTestId("rider-drop").getByRole("link", { name: "Call Ngozi" })).toHaveAttribute("href", "tel:08031234567");
  await expect(page.getByTestId("rider-cash")).toContainText("₦18,500 to collect");
  const said = page.getByTestId("rider-said-line");
  await expect(said).toContainText("“I'm at the door”");
  await expect(said).toContainText("11:40 · Ngozi told you are there");
  const cashAsk = page.getByTestId("rider-question");
  await expect(cashAsk.getByRole("heading", { name: "₦15,000 cash?" })).toBeVisible();
  await axeBoth(page, "one delivery");
  // Type it: the figure goes as the answer's words.
  await cashAsk.getByRole("button", { name: "Type it" }).click();
  await cashAsk.getByLabel("Cash you collected (₦)").fill("₦16,000");
  await cashAsk.getByRole("button", { name: "Answer" }).click();
  await expect.poll(() => answers).toEqual([{ value: "TK-Q7R8" }, { words: "16000" }]);
  await expect(cashAsk).toHaveCount(0);
  // Wrong one? on a line no longer allowed: the server says why.
  await said.getByRole("button", { name: /Wrong one\?/ }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Tell Mama Put" }).click();
  await expect(page.getByText("Wrong one? can be sent within 30 minutes of the step")).toBeVisible();

  // 3 · "delivered" said here, and Mama Put asks for a photo: it waits.
  await mic.click();
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await bar.getByRole("button", { name: "Done" }).click();
  const photoLine = page.getByTestId("voice-line").filter({ hasText: "TK-Q7R8 needs a photo" });
  await expect(photoLine).toBeVisible({ timeout: 10_000 });
  expect(forms[1]).toMatch(/name="where"\r\n\r\ndelivery TK-Q7R8\r\n/);
  expect(steps).toEqual([]);
  await photoLine.getByRole("link", { name: "Take the photo" }).click();
  const sheet = page.getByRole("dialog", { name: "Delivered needs a photo" });
  await expect(sheet).toContainText("Mama Put asks for one on every delivery. You said “delivered”: take the photo and it is done.");
  await axeBoth(page, "the photo asked");
  // Not yet: nothing is done.
  await sheet.getByRole("button", { name: "Not yet" }).click();
  await expect(sheet).toHaveCount(0);
  expect(steps).toEqual([]);
  // ₦18,500 is due at the door: taking it is what delivers it. It is asked
  // first, then the photo sends the step.
  await expect(page.getByTestId("rider-next")).toHaveText("Cash received");
  await expect(page.getByTestId("rider-cash-hint")).toContainText("Paid by transfer?");
  await page.getByTestId("rider-next").click();
  const took = page.getByRole("dialog").filter({ hasText: "You took ₦18,500 in cash?" });
  await expect(took).toContainText("You hand the cash to Mama Put.");
  await took.getByRole("button", { name: "Cash received" }).click();
  await expect(page.getByTestId("rider-photo-ask")).toContainText("This records that you took ₦18,500 in cash.");
  await page.getByTestId("rider-photo-input").setInputFiles({ name: "door.png", mimeType: "image/png", buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64") });
  await expect.poll(() => steps).toEqual([`${O.q7}:cash`]);
  expect(photos[0]).toContain("multipart/form-data");
  await expect(page.getByTestId("rider-hero")).toContainText("Delivered");

  // 5 · Customer not home: asked first; the customer and the business are
  // told, and it stays at the door.
  await page.goto(`/trade-orders/${O.l4}`);
  await page.getByTestId("rider-not-home-button").click();
  await expect(page.getByRole("dialog")).toContainText("could not reach you");
  await page.getByRole("dialog").getByRole("button", { name: "Tell them" }).click();
  await expect(page.getByTestId("rider-not-home")).toContainText("Customer not home, 12:04");
  await expect(page.getByTestId("rider-not-home")).toContainText("Ada Stores was told.");
  await expect(page.getByTestId("rider-steps").locator('[aria-current="step"]')).toHaveText("At the door");
  expect(steps).toContain(`${O.l4}:not_home`);
  await axeBoth(page, "customer not home");

  // Could not deliver: why, one tap; the business is told.
  await page.getByRole("button", { name: "Could not deliver" }).click();
  await expect(page.locator(".toast")).toHaveCount(0, { timeout: 15_000 });
  await axeBoth(page, "why it could not be delivered");
  await page.getByTestId("rider-could-not").getByRole("button", { name: "The customer refused the goods" }).click();
  await expect.poll(() => reasons).toEqual(["refused"]);

  // A delivered said on the way (picked up, not yet at the door) waits for
  // its photo: Take the photo is offered there too (V6-9).
  await page.goto(`/trade-orders/${O.p1}`);
  await expect(page.getByTestId("rider-steps").locator('[aria-current="step"]')).toHaveText("Picked up");
  await expect(page.getByTestId("rider-next")).toHaveText("Take the photo");
  await page.getByTestId("rider-next").click();
  const onWay = page.getByRole("dialog", { name: "Delivered needs a photo" });
  await expect(onWay).toContainText("You said “delivered”: take the photo and it is done.");
  await axeBoth(page, "the photo asked on the way");
  await page.getByTestId("rider-photo-input").setInputFiles({ name: "door.png", mimeType: "image/png", buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64") });
  await expect.poll(() => steps).toContain(`${O.p1}:delivered`);

  // A voice note's "See the delivery" by its reference opens it.
  await page.goto("/trade-orders?ref=TK-L4M5");
  await expect(page).toHaveURL(new RegExp(`/trade-orders/${O.l4}$`));
});

test("the business's order says what the rider said, without Play; a rider's names", async ({ page }) => {
  await signUp(page, `Mama Put ${letters()}`);
  await voiceOn(page);
  const now = new Date().toISOString();
  await page.route("**/v1/storefront/orders/OR-5K2Q", (r) =>
    json(r, {
      revealed: false,
      order: {
        id: "0192e2e0-0000-7000-8000-00000000e501", reference: "OR-5K2Q", kind: "order", status: "delivered", fulfilment: "delivery", customer: { name: "Ngozi" },
        basket: [{ id: "1", name: "Jollof rice", quantity: 2, price_kobo: 325_000, line_kobo: 650_000 }], total_kobo: 650_000, payment: "before_accept", paid_by: "transfer", paid_at: now, created_at: now,
      },
    }),
  );
  await page.route("**/v1/storefront/orders/OR-5K2Q/deliveries", (r) =>
    json(r, {
      not_ready: "",
      deliveries: [
        {
          id: "x1", order_id: "o", reference: "OR-5K2Q", rider_id: "r1", rider: "Bayo", rider_phone: "08031112222", status: "delivered", offered_at: today("11:00"), accepted_at: today("11:02"), picked_up_at: today("11:20"), arrived_at: today("11:40"), delivered_at: today("11:44"), fee_kobo: 150_000,
          said: [
            { id: "0192e2e0-0000-7000-8000-0000000c0101", words: "picked up", at: today("11:20"), step: "picked_up", by: "Bayo", channel: "app", told: "" },
            { id: "0192e2e0-0000-7000-8000-0000000c0102", words: "I don reach", at: today("11:40"), step: "arrived", by: "Bayo", channel: "whatsapp", told: "Ngozi" },
            // Delivered with the cash said: step cash, which is Delivered said by voice (V6-10); who was told (V6-12).
            { id: "0192e2e0-0000-7000-8000-0000000c0103", words: "delivered, collected 6,500 cash", at: today("11:44"), step: "cash", by: "Bayo", channel: "app", told: "Ngozi" },
          ],
        },
      ],
    }),
  );
  await page.goto("/storefront/orders/OR-5K2Q");
  const d = page.getByTestId("order-delivery");
  await expect(d).toContainText("Delivered · said by voice");
  const said = page.getByTestId("order-rider-said");
  await expect(said.getByRole("heading", { name: "The rider said" })).toBeVisible();
  await expect(said).toContainText("“delivered, collected 6,500 cash”");
  await expect(said).toContainText("11:44 · by voice · Ngozi told");
  await expect(said).toContainText("11:40 · by voice on WhatsApp · Ngozi told you are there");
  await expect(said.getByText("11:20 · by voice", { exact: true })).toBeVisible();
  // The rider's recording stays in the rider's business: no Play here.
  await expect(said.locator("audio")).toHaveCount(0);
  await axeBoth(page, "the business's order, said by voice");

  // 9 · Names for a rider: what is sent, and customers' names never.
  // The server's own names, with a rider's words added (this business
  // holds no deliveries on the e2e server).
  await page.route("**/v1/voice/names", async (r) => {
    const res = await r.fetch();
    return r.fulfill({ response: res, json: { ...(await res.json()), rider_words: ["Ada Stores", "Mama Put", "TK-Q7R8", "TK-L4M5", "Yaba", "Lekki", "picked up", "at the door", "delivered"], customers_never_sent: true } });
  });
  await page.goto("/settings/voice/names");
  const rider = page.getByTestId("voice-names-rider");
  await expect(rider.getByRole("heading", { name: "For a rider · sent" })).toBeVisible();
  await expect(rider.getByRole("listitem")).toHaveCount(9);
  await expect(page.getByTestId("voice-names-customers")).toContainText("Matched here, after the words come back, to the deliveries you hold");
  await axeBoth(page, "names for a rider");
});
