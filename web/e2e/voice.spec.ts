import { readFileSync } from "node:fs";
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
const letters = () => String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));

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
  can_sort: true,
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
  const me = (await (await page.request.get("/v1/me")).json()) as { tenant_id: string };

  // The server's own settings; a speech service is said to be set up here
  // (the e2e server has none), and a save can be made to fail once.
  let failSave = false;
  await page.route("**/v1/voice/settings", async (route) => {
    const req = route.request();
    if (req.method() === "PUT" && failSave) {
      failSave = false;
      return route.fulfill({ status: 503, json: { error: "Taskiem is busy. Try again in a moment." } });
    }
    if (req.method() !== "GET") return route.fallback();
    const res = await route.fetch();
    return route.fulfill({ response: res, json: { ...(await res.json()), available: true, can_languages: true } });
  });

  // Voice is on for a new business (docs/spec/voice.md D13), so turn it off
  // first: the check below must not depend on the settings arriving late.
  const off = await page.request.put("/v1/voice/settings", { headers: H, data: { on: false } });
  expect(off.status(), await off.text()).toBe(200);
  // Off until the owner turns it on: no microphone yet.
  await page.goto("/settings/voice");
  await expect(page.getByRole("heading", { name: "Voice", exact: true })).toBeVisible();
  await expect(page.getByTestId("voice-mic-top")).toHaveCount(0);
  // The switch shows the server's answer, so it is ticked once the save is
  // back, not at the click (which .check() would ask of it).
  const useVoice = page.getByTestId("voice-on").getByLabel("Use your voice");
  await expect(useVoice).not.toBeChecked();
  await useVoice.click();
  await expect(useVoice).toBeChecked();
  // Saved: the microphone shows at once, without leaving the page.
  await expect(page.getByTestId("voice-mic-top")).toBeVisible();
  await expect(page.getByTestId("voice-minutes")).toHaveText("0 of 300");
  await expect(page.getByTestId("voice-languages")).toBeVisible();
  await axeBoth(page, "Settings › Voice");
  // A big figure of their own: what was typed stays until it is saved.
  await page.getByTestId("voice-big-figure").getByRole("button", { name: "Set your own amount" }).click();
  const own = page.getByLabel("A big figure waits over (₦)");
  await own.fill("50000");
  failSave = true;
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Taskiem is busy. Try again in a moment.").first()).toBeVisible();
  await expect(own).toHaveValue("50000");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(own).toHaveCount(0);
  await expect(page.getByTestId("voice-big-figure")).toContainText("₦50,000");

  // What was said is sent, then read: the quiet line says what was done.
  const sent: string[] = [];
  const forms: string[] = [];
  let failUploads = false;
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
  const joins: unknown[] = [];
  // The customers the chat's picker finds.
  await page.route("**/v1/chat-refs?*", (route) =>
    route.fulfill({ json: { refs: [{ kind: "customer", id: "0192e2e0-0000-7000-8000-0000000c0c0c", name: "Tunde Bello", party: "•••• 4421", when: new Date().toISOString() }] } }),
  );
  // Notes back on their day, and last week's (the phone's Today).
  await page.route("**/v1/voice/today**", (route) => route.fulfill({ json: { back: [read.get(note)], last_week: { notes: 6, about: { customer: 3, product: 2 } } } }));
  await page.route("**/v1/voice/commands**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    if (req.method() === "POST" && url.pathname === "/v1/voice/commands") {
      if (failUploads) return route.fulfill({ status: 503, json: { error: "Taskiem is busy" } });
      const body = req.postDataBuffer()?.toString("latin1") ?? "";
      forms.push(body);
      const id = /name="id"\r\n\r\n([^\r]+)/.exec(body)?.[1] ?? "";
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
    if (req.method() === "POST" && url.pathname.endsWith("/links")) {
      const id = url.pathname.split("/")[4] ?? "";
      const b = req.postDataJSON() as { kind: string; id: string; remove?: boolean };
      joins.push(b);
      const was = read.get(id) ?? {};
      const links = ((was.links as { kind: string; id: string; name: string }[] | undefined) ?? []).filter((l) => l.id !== b.id);
      if (!b.remove) links.push({ kind: b.kind, id: b.id, name: "Tunde Bello" });
      const done = { ...was, links };
      read.set(id, done);
      return route.fulfill({ json: done });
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
  // The first time: what voice does, and what is kept (§17).
  await mic.click();
  const intro = page.getByRole("dialog", { name: "I’m listening" });
  await expect(intro).toContainText("sent to a speech service");
  await axeBoth(page, "the first-time note");
  await intro.getByRole("button", { name: "Start talking" }).click();
  const bar = page.getByTestId("voice-listening");
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  // The keyboard is on Done; Listening is said once, not the time.
  await expect(bar.getByRole("button", { name: "Done" })).toBeFocused();
  await expect(bar.getByRole("status")).toHaveText("Listening");
  await axeBoth(page, "listening");
  await bar.getByRole("button", { name: "Done" }).click();
  const line = page.getByTestId("voice-line").filter({ hasText: "Sale recorded: 2 Bread, ₦1,000 cash" });
  await expect(line).toBeVisible({ timeout: 10_000 });
  expect(sent).toHaveLength(1);
  // Sent from the web, for the business it was said in.
  expect(forms[0]).toMatch(/name="channel"\r\n\r\nweb\r\n/);
  expect(forms[0]).toContain(`name="tenant_id"\r\n\r\n${me.tenant_id}\r\n`);
  await expect(line.getByRole("button", { name: "Undo" })).toBeVisible();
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
  // Tapping the microphone again ends a recording, and keeps it.
  await mic.click();
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await mic.click();
  await expect(bar).toHaveCount(0);
  const second = page.getByTestId("voice-line").filter({ hasText: "Sale recorded" });
  await expect(second).toHaveCount(1, { timeout: 10_000 });
  expect(sent).toHaveLength(2);
  // Undo from its line: asked first, then done.
  await second.getByRole("button", { name: "Undo" }).click();
  await expect(page.getByRole("dialog")).toContainText("its stock goes back");
  await page.getByRole("dialog").getByRole("button", { name: "Undo" }).click();
  await expect(second.getByRole("button", { name: "Undo" })).toHaveCount(0);
  await expect.poll(() => read.get(sent[1] ?? "")?.state).toBe("undone");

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
  // Joined by hand to a customer, then taken off (A7).
  await page.getByTestId("voice-join").click();
  const join = page.getByRole("dialog", { name: "Join it to a customer or product" });
  await join.getByLabel("Find a customer").fill("Tun");
  await axeBoth(page, "join it to a customer or product");
  await join.getByRole("button", { name: /Tunde Bello/ }).click();
  await expect(page.getByTestId("voice-about")).toContainText("Tunde Bello");
  await page.getByRole("button", { name: "Take off Tunde Bello" }).click();
  await expect(page.getByTestId("voice-about")).not.toContainText("Tunde Bello");
  expect(joins).toEqual([
    { kind: "customer", id: "0192e2e0-0000-7000-8000-0000000c0c0c", remove: false },
    { kind: "customer", id: "0192e2e0-0000-7000-8000-0000000c0c0c", remove: true },
  ]);
  // Make it into something: a debt, its words put as they should be read;
  // the note stays, and shows what it made.
  await page.getByRole("button", { name: "Make it into something" }).click();
  const make = page.getByRole("dialog", { name: "Make it into something" });
  await expect(make.getByRole("button", { name: "A debt" })).toHaveAttribute("aria-pressed", "true");
  await expect(make.getByLabel("Say it as I should read it")).toHaveValue("Ada Obi owes ");
  // Joined and Taken off have gone: their toasts no longer cover the box
  // (and its microphone for typing by voice).
  await expect(page.locator(".toast")).toHaveCount(0, { timeout: 10_000 });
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

  // Not sent (Taskiem busy): kept and tried again; signing out asks first.
  failUploads = true;
  await page.setViewportSize({ width: 1280, height: 800 });
  const navMic = page.getByTestId("voice-mic");
  await navMic.click();
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await bar.getByRole("button", { name: "Done" }).click();
  await expect(page.getByTestId("voice-line").filter({ hasText: "Sending what you said" })).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).click();
  const ask = page.getByRole("dialog", { name: "1 recording has not been sent. Sign out anyway?" });
  await expect(ask).toBeVisible();
  await ask.getByRole("button", { name: "Cancel" }).click();
  await expect(navMic).toBeVisible();
  failUploads = false;
  await expect.poll(() => sent.length, { timeout: 20_000 }).toBe(3);

  // Signing out while still saying something: it counts, and once signed
  // out it is not kept on this computer for the next sign-in.
  await navMic.click();
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await page.getByRole("button", { name: "Sign out" }).click();
  const still = page.getByRole("dialog", { name: "1 recording has not been sent. Sign out anyway?" });
  await expect(still).toBeVisible();
  await still.getByRole("button", { name: "Sign out" }).click();
  await expect(navMic).toBeHidden();
  await page.waitForTimeout(500);
  const kept = await page.evaluate(
    () =>
      new Promise<number>((done) => {
        const req = indexedDB.open("taskiem-voice", 1);
        req.onupgradeneeded = () => req.result.createObjectStore("waiting", { keyPath: "id" });
        req.onsuccess = () => {
          const n = req.result.transaction("waiting").objectStore("waiting").count();
          n.onsuccess = () => done(n.result);
        };
      }),
  );
  expect(kept).toBe(0);
  expect(sent.length).toBe(3);
});

// Voice V2 (docs/spec/voice.md §27): several things said in one recording,
// a question answered with its page, and the names listened for.
test("V2: several things in one, a question answered, the names", async ({ page }) => {
  await signUp(page, `Ada Kitchen ${letters()}`);
  const first = "0192e2e0-0000-7000-8000-0000000a2a01";
  const second = "0192e2e0-0000-7000-8000-0000000a2a02";
  const asked = "0192e2e0-0000-7000-8000-0000000a2a03";
  const beingRead = "0192e2e0-0000-7000-8000-0000000a2a04";
  const noPage = "0192e2e0-0000-7000-8000-0000000a2a05";
  const all = "sold 2 rice and 1 beans 6500 cash and spent 12k on diesel";
  const read = new Map<string, Record<string, unknown>>([
    [first, command({ id: first, part: 1, parts: 2, all_words: all, words: "sold 2 rice and 1 beans 6500 cash", line: "Sale recorded: 2 Rice, 1 Beans, ₦6,500 cash", made_kind: "sale", made_id: "0192e2e0-0000-7000-8000-0000000b2b01", can_undo: true, has_recording: true })],
    [second, command({ id: second, part: 2, parts: 2, part_of: first, all_words: all, words: "spent 12k on diesel", line: "Recorded ₦12,000 spent on diesel", made_kind: "money", made_id: "0192e2e0-0000-7000-8000-0000000b2b02", can_undo: true, has_recording: true })],
    [asked, command({ id: asked, state: "answered", words: "how much came in today?", line: "Sales today: ₦48,500", action: "sales.today", answer: { figure: "₦48,500", see: "money", lines: ["Sales today: ₦48,500", "12 sales · 9 cash, 3 transfer", "Biggest: Rice, ₦25,000"] } })],
    [noPage, command({ id: noPage, state: "answered", words: "remove Kemi from staff", line: "That is not done by voice, to keep you safe.", answer: { lines: ["That is not done by voice, to keep you safe."] } })],
  ]);
  await page.route("**/v1/voice/commands**", async (route) => {
    const url = new URL(route.request().url());
    const ids = url.searchParams.get("ids");
    const partsOf = url.searchParams.get("parts_of");
    // A full page (100), then one older when asked before the last.
    const fillers = Array.from({ length: 100 - read.size }, (_, i) =>
      command({ id: `0192e2e0-0000-7000-8000-0000000f${String(i).padStart(4, "0")}`, words: `sold ${i + 1} bread`, line: "Sale recorded", said_at: new Date(Date.now() - (i + 1) * 60_000).toISOString() }),
    );
    const older = command({ id: "0192e2e0-0000-7000-8000-0000000e0e0e", words: "said long ago", line: "Sale recorded", said_at: "2026-01-02T10:00:00Z" });
    const list = ids
      ? ids.split(",").map((i) => read.get(i)).filter(Boolean)
      : partsOf
        ? [read.get(second), read.get(first)]
        : url.searchParams.get("before")
          ? [older]
          : [...read.values(), ...fillers];
    return route.fulfill({ json: { commands: list, to_sort: 0 } });
  });
  await page.route("**/v1/voice/names", (route) =>
    route.fulfill({ json: { products: ["Rice", "Beans", "Jollof rice", "Plantain"], products_count: 64, people: ["Musa", "Bola"], people_count: 2 } }),
  );

  // Everything: each thing its own row, "1 of 2".
  await page.goto("/voice");
  await page.getByRole("group", { name: "Which voice notes" }).getByRole("button", { name: "Everything" }).click();
  await expect(page.getByTestId("voice-row").filter({ hasText: "diesel" })).toContainText("2 of 2");
  // A full page: Show older adds the page before it (A8).
  await expect(page.getByTestId("voice-row")).toHaveCount(100);
  await page.getByTestId("voice-older").click();
  await expect(page.getByTestId("voice-row").filter({ hasText: "said long ago" })).toBeVisible();
  await expect(page.getByTestId("voice-older")).toHaveCount(0);
  // Another tab: the old rows go while its own load.
  await page.getByRole("group", { name: "Which voice notes" }).getByRole("button", { name: "Notes" }).click();
  await expect(page.getByTestId("voice-row").filter({ hasText: "said long ago" })).toHaveCount(0);

  // One of them: the things in its voice note, this one marked.
  await page.goto(`/voice/${first}`);
  await expect(page.getByTestId("voice-parts")).toContainText("2 things in this voice note");
  await expect(page.getByTestId("voice-parts")).toContainText("This one · Recorded");
  await expect(page.getByTestId("voice-parts").getByRole("link")).toContainText("Recorded ₦12,000 spent on diesel");
  await expect(page.getByTestId("voice-line-done")).toHaveCount(0);
  // All that was said, under the recording (A5).
  await expect(page.getByTestId("voice-all-words")).toHaveText(`“${all}”`);
  await axeBoth(page, "several things in one");
  // Saved as a file, by whoever may play it.
  let fails = true;
  await page.route(`**/v1/voice/commands/${first}/recording`, (r) =>
    fails ? r.fulfill({ status: 410, json: { error: "The recording is no longer kept." } }) : r.fulfill({ contentType: "audio/webm", body: "what was said" }),
  );
  await expect(page.getByRole("list", { name: "The recording" })).toContainText("A sound file of all 2 things said in it");
  await page.getByRole("button", { name: "Save the recording" }).click();
  // Beside the button, and in a toast too when that is off the screen.
  await expect(page.getByText("The recording is no longer kept.").first()).toBeVisible();
  fails = false;
  const saving = page.waitForEvent("download");
  await page.getByRole("button", { name: "Save the recording" }).click();
  const saved = await saving;
  expect(saved.suggestedFilename()).toMatch(/^voice-\d{4}-\d\d-\d\d-\d{4}\.webm$/);
  expect(readFileSync(await saved.path(), "utf8")).toBe("what was said");
  // Deleting the recording of one of several: it goes for all of them.
  await page.getByRole("button", { name: "Delete the recording" }).click();
  await expect(page.getByRole("dialog")).toContainText("The recording goes for all 2 things said in it.");
  await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();

  // One being read: the page asks again until it has been.
  read.set(beingRead, command({ id: beingRead, state: "heard", words: "" }));
  await page.goto(`/voice/${beingRead}`);
  await expect(page.getByRole("heading", { name: "Being read" })).toBeVisible();
  read.set(beingRead, command({ id: beingRead, state: "recorded", words: "sold 3 bread", line: "Sale recorded: 3 Bread" }));
  await expect(page.getByRole("heading", { name: "Recorded" })).toBeVisible({ timeout: 6_000 });
  await expect(page.getByTestId("voice-line-done")).toHaveText("Sale recorded: 3 Bread");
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

  // An answer with no page of its own has no button to one.
  await page.goto(`/voice/${noPage}`);
  await expect(page.getByTestId("voice-answer")).toContainText("not done by voice");
  await expect(page.getByTestId("voice-see")).toHaveCount(0);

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

// Continue in chat (docs/spec/build-plan-voice-more.md VC0, option B): a
// question the chat asked back offers Continue in chat; tapped, the
// Taskiem chat opens, where it goes on; the command says so.
test("Continue in chat opens the Taskiem chat", async ({ page }) => {
  await signUp(page, `Ada Kitchen ${letters()}`);
  const id = "0192e2e0-0000-7000-8000-00000000c0c1";
  let c: Record<string, unknown> = command({
    id,
    state: "unsorted",
    words: "invoice Bisi 5,000 for cake",
    reason: "What is Bisi's phone number or email? The invoice goes there.",
    ask: "chat",
    question: "What is Bisi's phone number or email? The invoice goes there.",
    choices: [{ label: "Continue in chat", value: "continue" }],
  });
  const answers: unknown[] = [];
  await page.route("**/v1/voice/commands**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    if (req.method() === "POST" && url.pathname.endsWith("/answer")) {
      answers.push(req.postDataJSON());
      c = { ...c, state: "answered", ask: undefined, question: undefined, choices: undefined, line: "Continued in your Taskiem chat", continued: "web" };
      return route.fulfill({ json: c });
    }
    return route.fulfill({ json: { commands: [c], to_sort: 1, to_sort_by: {} } });
  });
  await page.goto(`/voice/${id}`);
  await expect(page.getByTestId("voice-question")).toHaveText("What is Bisi's phone number or email? The invoice goes there.");
  await axeBoth(page, "a question with Continue in chat");
  await page.getByTestId("voice-answers").getByRole("button", { name: "Continue in chat" }).click();
  await expect(page).toHaveURL(/\/chat\?with=taskiem$/);
  expect(answers).toEqual([{ value: "continue" }]);
  // Back on the command: where it went on, and the way back to it.
  await page.goto(`/voice/${id}`);
  await expect(page.getByTestId("voice-continued").getByRole("link", { name: "Open the chat" })).toBeVisible();
});
