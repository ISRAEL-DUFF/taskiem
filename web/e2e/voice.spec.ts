import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Voice on the web (docs/spec/voice.md §8): turned on in Settings › Voice,
// the microphone in the top bar on a phone's width, what was said sent and
// told in a quiet line, and one command sorted. Settings are the server's
// own; the voice commands are answered here, as the e2e server has no file
// storage and nothing to hear with (the API's test reads them for real).
test.use({
  bypassCSP: true,
  viewport: { width: 390, height: 844 },
  permissions: ["microphone"],
  launchOptions: {
    args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"],
  },
});

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: {
      tenant,
      email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@voice.test`,
      name: `${tenant.split(" ")[0]} Owner`,
      password: "correct horse battery",
    },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(400);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
}

const command = (over: Record<string, unknown>) => ({
  said_at: new Date().toISOString(),
  state: "recorded",
  words: "",
  line: "",
  reason: "",
  where: "",
  seconds: 2,
  by: { id: "u1", name: "Bola Owner" },
  can_undo: false,
  has_recording: false,
  twice: false,
  twice_seen: false,
  ...over,
});

/** Nothing scrolls sideways at 390 and 360 px wide (web/AGENTS.md). */
async function narrow(page: Page, where: string) {
  const was = page.viewportSize();
  for (const width of [390, 360]) {
    await page.setViewportSize({ width, height: 800 });
    const over = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(over, `${where} at ${width}px`).toBeLessThanOrEqual(0);
  }
  await page.setViewportSize(was ?? { width: 1280, height: 800 });
}

test("say a sale on the web, then sort one that waits", async ({ page }) => {
  await signUp(page, `Bola Bakery ${letters()}`);

  // Voice is off until the owner turns it on: no microphone yet.
  await page.goto("/settings/voice");
  await expect(page.getByRole("heading", { name: "Voice", exact: true })).toBeVisible();
  await expect(page.getByTestId("voice-mic-top")).toHaveCount(0);
  await page.getByTestId("voice-on").getByLabel("Use your voice").check();
  await expect(page.getByTestId("voice-minutes")).toHaveText("0 of 300");
  await axeBoth(page, "Settings › Voice");

  // What was said is sent, then read: the quiet line says what was done.
  const sent: string[] = [];
  const waiting = "0192e2e0-0000-7000-8000-00000000a0a2";
  const read = new Map<string, Record<string, unknown>>();
  read.set(waiting, command({ id: waiting, state: "waiting", words: "sold one cake 90 thousand", reason: "A big figure: check it first", line: "Sale: 1 Cake, ₦90,000 cash", ask: "confirm", question: "₦90,000 for 1 cake: is that right?", choices: [{ label: "Yes", value: "yes" }, { label: "It was ₦9,000", value: "900000" }] }));
  const answers: unknown[] = [];
  const heldIds = ["0192e2e0-0000-7000-8000-00000000c0c1", "0192e2e0-0000-7000-8000-00000000c0c2"];
  heldIds.forEach((id, i) =>
    read.set(id, command({ id, state: "held", words: `invoice acme ${i + 2}0k`, reason: "Not sent yet: Send, or Don't send", line: `Invoice INV-000${i + 1}, Acme Ltd, ₦${i + 2}0,000: made, not sent`, made_kind: "invoice", made_id: `0192e2e0-0000-7000-8000-00000000d0d${i}`, can_undo: true })),
  );
  const note = "0192e2e0-0000-7000-8000-00000000e0e1";
  read.set(note, command({ id: note, state: "note", words: "Ada said she will pay on Friday", line: "Kept as a note · about Ada Obi · Friday 11 December", links: [{ kind: "customer", id: "key:book:1", name: "Ada Obi" }], about_on: "2026-12-11", made_kind: undefined, made_id: undefined }));
  read.set("0192e2e0-0000-7000-8000-00000000e0e2", command({ id: "0192e2e0-0000-7000-8000-00000000e0e2", state: "note", words: "remember to fix the shelf", line: "Kept as a note", made_kind: undefined, made_id: undefined }));
  // Asked about the notes (§25.2): answered from them.
  const asked = "0192e2e0-0000-7000-8000-00000000f0f1";
  const toSortOf = (c: Record<string, unknown>) => c.state === "waiting" || c.state === "held";
  const makes: unknown[] = [];
  // Notes back on their day, and last week's (the phone's Today).
  await page.route("**/v1/voice/today**", (route) => route.fulfill({ json: { back: [read.get(note)], last_week: { notes: 6, about: { customer: 3, product: 2 } } } }));
  await page.route("**/v1/voice/commands**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    if (req.method() === "POST" && url.pathname === "/v1/voice/commands") {
      const id = /name="id"\r\n\r\n([^\r]+)/.exec(req.postDataBuffer()?.toString("latin1") ?? "")?.[1] ?? "";
      sent.push(id);
      read.set(id, command({ id, words: "sold two bread cash", line: "Sale recorded: 2 Bread, ₦1,000 cash", made_kind: "sale", made_id: "0192e2e0-0000-7000-8000-00000000b0b1", can_undo: true }));
      return route.fulfill({ status: 202, json: { id, state: "received" } });
    }
    if (req.method() === "POST" && url.pathname === "/v1/voice/commands/send") {
      const ids = (req.postDataJSON() as { ids: string[] }).ids;
      for (const id of ids) read.set(id, { ...read.get(id), state: "sent", reason: "", can_undo: false });
      return route.fulfill({ json: { sent: ids.length, results: ids.map((id) => ({ id, sent: true })) } });
    }
    if (req.method() === "POST" && url.pathname.endsWith("/undo")) {
      const id = url.pathname.split("/")[4] ?? "";
      const done = { ...read.get(id), state: "undone", can_undo: false };
      read.set(id, done);
      return route.fulfill({ json: done });
    }
    if (req.method() === "POST" && url.pathname.endsWith("/answer")) {
      answers.push(req.postDataJSON());
      const done = { ...read.get(waiting), state: "recorded", reason: "", question: "", choices: null, line: "Sale recorded: 1 Cake, ₦9,000 cash" };
      read.set(waiting, done);
      return route.fulfill({ json: done });
    }
    if (req.method() === "POST" && url.pathname.endsWith("/send")) {
      const done = { ...read.get(waiting), state: "recorded", reason: "" };
      read.set(waiting, done);
      return route.fulfill({ json: done });
    }
    if (req.method() === "DELETE" && url.pathname.split("/").length === 5) {
      read.delete(url.pathname.split("/")[4] ?? "");
      return route.fulfill({ status: 204 });
    }
    if (url.searchParams.get("tab") === "notes" || url.searchParams.get("about")) {
      const q = (url.searchParams.get("q") ?? "").toLowerCase();
      const about = url.searchParams.get("about");
      const notes = [...read.values()].filter(
        (c) => c.state === "note" && String(c.words).toLowerCase().includes(q) && (!about || ((c.links as { kind: string; id: string }[] | undefined) ?? []).some((l) => `${l.kind}:${l.id}` === about)),
      );
      return route.fulfill({ json: { commands: notes, to_sort: 0, to_sort_by: {} } });
    }
    if (req.method() === "POST" && url.pathname.endsWith("/make")) {
      makes.push(req.postDataJSON());
      const id = "0192e2e0-0000-7000-8000-00000000f0f9";
      const made = command({ id, state: "recorded", words: "Ada Obi owes 5000", line: "Debt recorded: Ada Obi owes ₦5,000", from_note: url.pathname.split("/")[4], made_kind: undefined, made_id: undefined });
      read.set(id, made);
      return route.fulfill({ status: 201, json: made });
    }
    const fromNote = url.searchParams.get("from_note");
    if (fromNote) return route.fulfill({ json: { commands: [...read.values()].filter((c) => c.from_note === fromNote), to_sort: 0, to_sort_by: {} } });
    const ids = url.searchParams.get("ids");
    const all = [...read.values()];
    if (url.searchParams.get("made")) return route.fulfill({ json: { commands: [], to_sort: 0, to_sort_by: {} } });
    const list = ids ? all.filter((c) => ids.split(",").includes(String(c.id))) : url.searchParams.get("tab") === "to_sort" ? all.filter(toSortOf) : all;
    const by = { waiting: all.filter((c) => c.state === "waiting").length, held: all.filter((c) => c.state === "held").length };
    return route.fulfill({ json: { commands: list, to_sort: by.waiting + by.held, to_sort_by: by, sales_by_voice_today: 1 } });
  });

  await page.goto("/home");
  const mic = page.getByTestId("voice-mic-top");
  await expect(mic).toBeVisible();
  await mic.click();
  const bar = page.getByTestId("voice-listening");
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await axeBoth(page, "listening");
  await bar.getByRole("button", { name: "Done" }).click();
  const line = page.getByTestId("voice-line");
  await expect(line).toContainText("Sale recorded: 2 Bread, ₦1,000 cash", { timeout: 10_000 });
  expect(sent).toHaveLength(1);
  await line.getByRole("link", { name: "See it" }).click();
  await expect(page.getByRole("heading", { name: "Recorded" })).toBeVisible();
  await expect(page.getByTestId("voice-command")).toContainText("“sold two bread cash”");
  await expect(page.getByRole("link", { name: "See what it recorded" })).toHaveAttribute("href", "/storefront/stock");
  // Undo: said first, then done; the command stays, Undone.
  await page.getByRole("button", { name: "Undo this sale" }).click();
  await expect(page.getByRole("dialog")).toContainText("its stock goes back");
  await page.getByRole("dialog").getByRole("button", { name: "Undo" }).click();
  await expect(page.getByRole("heading", { name: "Undone" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Undo this sale" })).toHaveCount(0);

  // The list: what waits first, in words; the held messages sent at once.
  await page.getByRole("link", { name: "Back to Voice" }).click();
  await expect(page.getByRole("button", { name: "Questions (3)" })).toBeVisible();
  await expect(page.getByTestId("voice-sort-words")).toHaveText("2 messages · 1 waiting for a tap");
  // A note back on its day, and last week's notes in a line (§25.2).
  await expect(page.getByTestId("voice-back")).toContainText("“Ada said she will pay on Friday”");
  await expect(page.getByTestId("voice-back")).toContainText("Ada Obi");
  await expect(page.getByTestId("voice-last-week")).toContainText("6 notes last week");
  await expect(page.getByTestId("voice-last-week")).toContainText("3 about customers · 2 about products");
  await axeBoth(page, "Voice");
  await narrow(page, "Voice");
  await page.getByRole("button", { name: "Send the messages (2)" }).click();
  const sendAll = page.getByRole("dialog", { name: "Send the messages" });
  await expect(sendAll.getByRole("checkbox")).toHaveCount(2);
  await axeBoth(page, "Send the messages");
  await sendAll.getByRole("checkbox").first().uncheck();
  await sendAll.getByRole("button", { name: "Send 1" }).click();
  await expect(page.getByRole("button", { name: "Questions (2)" })).toBeVisible();
  await expect(page.getByTestId("voice-sort-words")).toHaveText("1 message · 1 waiting for a tap");
  // A question (§25.3): its sentence in the list and on its page, its
  // likely answers as taps; a tap answers it.
  await page.getByTestId("voice-row").filter({ hasText: "is that right?" }).click();
  await expect(page.getByRole("heading", { name: "Waiting for your tap" })).toBeVisible();
  await expect(page.getByTestId("voice-question")).toHaveText("₦90,000 for 1 cake: is that right?");
  await expect(page.getByRole("button", { name: "Type it" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Just keep it" })).toBeVisible();
  await axeBoth(page, "a question");
  await page.getByTestId("voice-answers").getByRole("button", { name: "It was ₦9,000" }).click();
  await expect(page.getByRole("heading", { name: "Recorded" })).toBeVisible();
  expect(answers).toEqual([{ value: "900000" }]);
  await expect(page.getByTestId("voice-answers")).toHaveCount(0);

  // Notes (§25.2): kept, about Ada, found by a search, opened, deleted.
  await page.getByRole("link", { name: "Back to Voice" }).click();
  await page.getByRole("group", { name: "Which voice notes" }).getByRole("button", { name: "Notes" }).click();
  await expect(page.getByTestId("voice-row")).toHaveCount(2);
  await expect(page.getByTestId("voice-row").first()).toContainText("Ada Obi · Friday 11 December");
  await axeBoth(page, "Voice › Notes");
  await page.getByTestId("voice-notes-search").fill("shelf");
  await expect(page.getByTestId("voice-row")).toHaveCount(1);
  await expect(page.getByTestId("voice-row")).toContainText("remember to fix the shelf");
  await page.getByTestId("voice-notes-search").fill("");
  await page.getByTestId("voice-row").filter({ hasText: "Ada said" }).click();
  await expect(page.getByRole("heading", { name: "Note", exact: true })).toBeVisible();
  await expect(page.getByTestId("voice-about")).toContainText("Friday 11 December");
  await axeBoth(page, "a note");
  // Make it into something: a debt, its words put as they should be read;
  // the note stays, and shows what it made.
  await page.getByRole("button", { name: "Make it into something" }).click();
  const make = page.getByRole("dialog", { name: "Make it into something" });
  await expect(make.getByRole("button", { name: "A debt" })).toHaveAttribute("aria-pressed", "true");
  await expect(make.getByLabel("Say it as I should read it")).toHaveValue("Ada Obi owes ");
  await axeBoth(page, "make it into something");
  await make.getByLabel("Say it as I should read it").fill("Ada Obi owes 5000");
  await make.getByRole("button", { name: "Make it" }).click();
  await expect(page.getByTestId("voice-made-from")).toContainText("Debt recorded: Ada Obi owes ₦5,000");
  expect(makes).toEqual([{ words: "Ada Obi owes 5000" }]);
  await narrow(page, "a note");
  await expect(page.getByRole("heading", { name: "Note", exact: true })).toBeVisible();
  await page.getByTestId("voice-about").getByRole("link", { name: "Ada Obi" }).click();
  await expect(page.getByRole("heading", { name: "Notes about Ada Obi" })).toBeVisible();
  await expect(page.getByTestId("voice-row")).toHaveCount(1);
  await axeBoth(page, "notes about a customer");
  await page.getByTestId("voice-row").click();
  await page.getByRole("button", { name: "Delete the note" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
  await expect(page).toHaveURL(/\/voice$/);

  // A question about the notes, answered from them (§25.2).
  read.set(note, command({ id: note, state: "note", words: "Ada said she will pay on Friday", line: "Kept as a note", links: [{ kind: "customer", id: "key:book:1", name: "Ada Obi" }], said_at: new Date(Date.now() - 3 * 86400000).toISOString(), made_kind: undefined, made_id: undefined }));
  read.set(asked, command({ id: asked, state: "answered", words: "what did Ada say about paying?", line: "You noted on Tuesday: “Ada said she will pay on Friday”", from_notes: [note], made_kind: undefined, made_id: undefined }));
  await page.goto(`/voice/${asked}`);
  await expect(page.getByTestId("voice-from-notes")).toContainText("“Ada said she will pay on Friday”");
  await expect(page.getByTestId("voice-from-notes")).toContainText("Ada Obi");
  await axeBoth(page, "answered from the notes");
  await narrow(page, "answered from the notes");

  // Settings › Voice: Bring notes back on their day, on.
  await page.goto("/settings/voice");
  await expect(page.getByTestId("voice-bring-back").getByLabel("Bring notes back on their day")).toBeChecked();
});

// Voice V2 (docs/spec/voice.md §27): several things said in one recording,
// a question answered with its page, and the names listened for.
test("V2: several things in one, a question answered, the names", async ({ page }) => {
  await signUp(page, `Ada Kitchen ${letters()}`);
  const first = "0192e2e0-0000-7000-8000-0000000a2a01";
  const second = "0192e2e0-0000-7000-8000-0000000a2a02";
  const asked = "0192e2e0-0000-7000-8000-0000000a2a03";
  const read = new Map<string, Record<string, unknown>>([
    [first, command({ id: first, part: 1, parts: 2, words: "sold 2 rice and 1 beans 6500 cash", line: "Sale recorded: 2 Rice, 1 Beans, ₦6,500 cash", made_kind: "sale", made_id: "0192e2e0-0000-7000-8000-0000000b2b01", can_undo: true, has_recording: true })],
    [second, command({ id: second, part: 2, parts: 2, part_of: first, words: "spent 12k on diesel", line: "Recorded ₦12,000 spent on diesel", made_kind: "money", made_id: "0192e2e0-0000-7000-8000-0000000b2b02", can_undo: true, has_recording: true })],
    [asked, command({ id: asked, state: "answered", words: "how much came in today?", line: "Sales today: ₦48,500", action: "sales.today", answer: { figure: "₦48,500", see: "money", lines: ["Sales today: ₦48,500", "12 sales · 9 cash, 3 transfer", "Biggest: Rice, ₦25,000"] } })],
  ]);
  await page.route("**/v1/voice/commands**", async (route) => {
    const url = new URL(route.request().url());
    const ids = url.searchParams.get("ids");
    const partsOf = url.searchParams.get("parts_of");
    const list = ids ? ids.split(",").map((i) => read.get(i)).filter(Boolean) : partsOf ? [read.get(second), read.get(first)] : [...read.values()];
    return route.fulfill({ json: { commands: list, to_sort: 0 } });
  });
  await page.route("**/v1/voice/names", (route) =>
    route.fulfill({ json: { products: ["Rice", "Beans", "Jollof rice", "Plantain"], products_count: 64, people: ["Musa", "Bola"], people_count: 2 } }),
  );

  // Everything: each thing its own row, "1 of 2".
  await page.goto("/voice");
  await page.getByRole("group", { name: "Which voice notes" }).getByRole("button", { name: "Everything" }).click();
  await expect(page.getByTestId("voice-row").filter({ hasText: "diesel" })).toContainText("2 of 2");

  // One of them: the things in its voice note, this one marked.
  await page.goto(`/voice/${first}`);
  await expect(page.getByTestId("voice-parts")).toContainText("2 things in this voice note");
  await expect(page.getByTestId("voice-parts")).toContainText("This one · Recorded");
  await expect(page.getByTestId("voice-parts").getByRole("link")).toContainText("Recorded ₦12,000 spent on diesel");
  await expect(page.getByTestId("voice-line-done")).toHaveCount(0);
  await axeBoth(page, "several things in one");
  await narrow(page, "several things in one");

  // A question: its figure, what is in it, and its page.
  await page.goto(`/voice/${asked}`);
  await expect(page.getByRole("heading", { name: "You asked" })).toBeVisible();
  await expect(page.getByTestId("voice-answer")).toContainText("₦48,500");
  await expect(page.getByRole("list", { name: "In it" })).toContainText("Biggest: Rice, ₦25,000");
  await expect(page.getByTestId("voice-see")).toHaveText("See your money");
  await axeBoth(page, "a question answered");
  await narrow(page, "a question answered");
  await page.getByTestId("voice-see").click();
  await expect(page).toHaveURL(/\/money$/);

  // Settings › Voice › Names I listen for.
  await page.goto("/settings/voice");
  await page.getByTestId("voice-names").click();
  await expect(page.getByRole("heading", { name: "Names I listen for" })).toBeVisible();
  await expect(page.getByTestId("voice-names-products")).toContainText("Your products · 64");
  await expect(page.getByTestId("voice-names-products")).toContainText("+60");
  await expect(page.getByTestId("voice-names-people")).toContainText("Musa");
  await axeBoth(page, "names I listen for");
  await narrow(page, "names I listen for");
});
