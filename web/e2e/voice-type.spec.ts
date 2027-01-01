import { expect, test, type Page, type Request } from "@playwright/test";
import { axe, describe } from "./a11y";

// Typing by voice in long boxes (docs/spec/voice.md §11, §31): the
// microphone in the class teacher's and the head's comment boxes, listening
// in the box, the words in at the cursor, Take it out, over the limit, and
// what is said when it does not work. The browser's fake microphone
// records; POST /v1/voice/type is answered here (the e2e server has no
// speech service; the API's own test hears for real).
test.use({
  bypassCSP: true,
  viewport: { width: 390, height: 844 },
  permissions: ["microphone"],
  launchOptions: {
    args: ["--use-fake-device-for-media-stream", "--use-fake-ui-for-media-stream"],
  },
});

const shots = process.env.V5_SHOTS ?? "test-results/voice-type";
const H = { "X-Taskiem-Request": "1" };
const term = { id: "t3", name: "Third term", session_id: "s", session: "2026/2027", current: true };
const rec = (id: string, name: string, average: number, comment: string, head = "") => ({
  student_id: id, name, admission_number: id, average, position: 1, days_present: 58, comment, ratings: {}, done: !!comment,
  head_comment: head, head_template: average >= 70 ? "An excellent result. Keep it up." : "A good result. Aim higher next term.",
});

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    await page.screenshot({ path: `${shots}/${where.replace(/\W+/g, "-").toLowerCase()}-${scheme}-390.png`, fullPage: true });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  for (const width of [390, 360]) {
    await page.setViewportSize({ width, height: 844 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), `${where} at ${width}px`).toBeLessThanOrEqual(0);
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await page.evaluate(() => delete document.documentElement.dataset.theme);
  await page.emulateMedia({ colorScheme: "light" });
}

test("a comment typed by voice: listening, the words in, Take it out, over the limit, problems", async ({ page }) => {
  test.setTimeout(120_000);
  const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Typing ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@typing.test`, name: "Ada Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { headers: H, data: { enabled: true } })).ok()).toBeTruthy();

  // Voice on, and a speech service set up here (the e2e server has none).
  let voiceOn = true;
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const res = await route.fetch();
    return route.fulfill({ response: res, json: { ...(await res.json()), on: voiceOn, available: true, month: { seconds: 41 * 60, commands: 3, people: 1, limit_minutes: 300 } } });
  });
  await page.route(
    (u) => u.pathname === "/v1/schools/results/terms/t3/classes/c1/records",
    (q) =>
      q.fulfill({
        json: {
          term, class_id: "c1", class: "JSS 1A", class_teacher: "Mrs Bello", traits: [], days_open: 62,
          filled: { students: 3, days: 3, comments: 0, ratings: 0, done: 0, traits: 0, head: 0 },
          may_edit: true, may_head: true, state: "ready",
          templates: [{ from: 70, to: 100, text: "An excellent result. Keep it up." }, { from: 0, to: 69, text: "A good result. Aim higher next term." }],
          students: [rec("a", "Amina Yusuf", 74.2, ""), rec("b", "Bola Ade", 61.4, ""), rec("c", "Chidinma Okafor", 58, "")],
        },
      }),
  );

  // POST /v1/voice/type, answered in turn.
  const answers: ((route: Parameters<Parameters<Page["route"]>[1]>[0]) => Promise<void>)[] = [];
  const sent: Request[] = [];
  await page.route("**/v1/voice/type*", async (route) => {
    sent.push(route.request());
    const next = answers.shift();
    if (next) return next(route);
    return route.fulfill({ status: 500, json: { error: "no answer set" } });
  });
  const say = async (answer: (typeof answers)[number]) => {
    answers.push(answer);
    await page.getByTestId("voice-type-mic").first().click();
    await expect(page.getByTestId("voice-type-listening")).toBeVisible();
    await page.waitForTimeout(1200);
    await page.getByTestId("voice-type-listening").getByRole("button", { name: "Done" }).click();
  };

  // 1. The class teacher's comment, one student at a time on a phone: the
  // microphone in the long box only (days present keeps the keyboard).
  await page.goto("/schools/results/t3/c1/records");
  await expect(page.getByRole("heading", { level: 2, name: "Amina Yusuf" })).toBeVisible();
  const box = page.getByTestId("record-comment");
  await expect(page.getByTestId("voice-type-mic")).toHaveCount(1);
  await expect(page.getByRole("button", { name: "Type by voice" })).toBeVisible();
  await box.focus();
  await expect(page.getByText("“Full stop”, “comma” and “new line” are made the marks: pause after “new line”.")).toBeVisible();

  // 2. Listening in the box: the time out of five minutes, and Done.
  answers.push((route) =>
    // The server's words, the spoken marks made there (engine/voice): put in as they come.
    route.fulfill({ json: { text: "amina is a careful and hardworking pupil. She takes part in class, and helps others.", seconds: 21 } }),
  );
  await page.getByTestId("voice-type-mic").click();
  const listening = page.getByTestId("voice-type-listening");
  await expect(listening).toContainText("Listening… the words go in when you finish.");
  await expect(page.getByTestId("voice-type-time")).toContainText("/ 5:00");
  await expect(page.getByText("Up to five minutes. Nothing is kept but the words.")).toBeVisible();
  await expect(listening.getByRole("button", { name: "Done" })).toBeFocused();
  await page.waitForTimeout(1200);
  await axeBoth(page, "Listening in the comment box");
  await listening.getByRole("button", { name: "Done" }).click();

  // 3. The words go in where the cursor is, with the marks made.
  await expect(box).toHaveValue("Amina is a careful and hardworking pupil. She takes part in class, and helps others.");
  expect(sent).toHaveLength(1);
  const req = sent[0];
  if (!req) throw new Error("nothing sent");
  expect(req.method()).toBe("POST");
  expect(req.headers()["content-type"]).toMatch(/^audio\/(webm|ogg|mp4)/);
  expect((req.postDataBuffer() ?? Buffer.alloc(0)).length).toBeGreaterThan(0);
  const typed = page.getByTestId("voice-type-typed");
  await expect(typed).toContainText("Typed by voice");
  await axeBoth(page, "The words typed by voice");

  // Take it out removes exactly what went in.
  await typed.getByRole("button", { name: "Take it out" }).click();
  await expect(box).toHaveValue("");
  await expect(typed).toHaveCount(0);

  // A second time, after what is typed: in at the cursor, spaced.
  await box.fill("A good term.");
  // "period" mid-phrase is the server's word, not a mark: never made one here (V5-5).
  await say((route) => route.fulfill({ json: { text: "the school period ends at two", seconds: 3 } }));
  await expect(box).toHaveValue("A good term. The school period ends at two");
  // Typing after them leaves them as they went in: Take it out stays.
  await box.press("End");
  await box.pressSequentially(".");
  await expect(typed).toBeVisible();
  // Changed by hand: they are the box's own words; Take it out goes.
  await box.press("ControlOrMeta+Home");
  await box.pressSequentially("Truly, ");
  await expect(typed).toHaveCount(0);

  // Said over a selection: Take it out puts the selected words back (V5-6).
  await box.fill("She is lazy at times.");
  await box.press("ControlOrMeta+Home");
  for (let i = 0; i < 7; i++) await box.press("ArrowRight");
  for (let i = 0; i < 4; i++) await box.press("Shift+ArrowRight");
  await say((route) => route.fulfill({ json: { text: "careful", seconds: 1 } }));
  await expect(box).toHaveValue("She is careful at times.");
  await typed.getByRole("button", { name: "Take it out" }).click();
  await expect(box).toHaveValue("She is lazy at times.");
  // The selection is put back after the click's focus settles: waited for.
  await expect.poll(() => box.evaluate((el: HTMLTextAreaElement) => el.value.slice(el.selectionStart, el.selectionEnd))).toBe("lazy");

  // 4. Over the limit: the words go in whole, the count is red, Save waits.
  const long = `${"Amina is a careful pupil. ".repeat(18)}`.slice(0, 480);
  await box.fill(long);
  await say((route) => route.fulfill({ json: { text: "she takes part in every lesson and asks good questions.", seconds: 6 } }));
  await expect(box).toHaveValue(/She takes part in every lesson and asks good questions\.$/);
  const length = (await box.inputValue()).length;
  expect(length).toBeGreaterThan(500);
  await expect(page.getByTestId("voice-type-over")).toHaveText(`${length - 500} over: shorten it to save, as you would a typed one.`);
  await expect(box).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByTestId("record-next")).toBeDisabled();
  await axeBoth(page, "Over the limit");
  // While over, the quiet line offers Take it out.
  await page.getByTestId("voice-type-typed").getByRole("button", { name: "Take it out" }).click();
  await expect(box).toHaveValue(long);
  await expect(page.getByTestId("voice-type-over")).toHaveCount(0);
  await expect(page.getByTestId("record-next")).toBeEnabled();

  // Problems, in words.
  await box.fill("");
  await say((route) => route.fulfill({ status: 422, json: { error: "nothing_heard" } }));
  await expect(page.getByTestId("voice-type-problem")).toHaveText("Nothing heard: try again closer to the microphone.");
  await say((route) => route.fulfill({ status: 429, json: { error: "over_day", message: "Over today's voice minutes: type it, or say it tomorrow." } }));
  await expect(page.getByTestId("voice-type-problem")).toHaveText("Over today's voice minutes: type it, or say it tomorrow.");
  await say((route) => route.abort("internetdisconnected"));
  await expect(page.getByTestId("voice-type-problem")).toHaveText("No network, so what you said is not written down yet. It is kept here: try again when you are back online.");
  await expect(box).toHaveValue("");
  // Kept in the box: tried again, its words go in; or thrown away.
  answers.push((route) => route.fulfill({ json: { text: "Settled well.", seconds: 1 } }));
  await page.getByTestId("voice-type-kept").getByRole("button", { name: "Try again" }).click();
  await expect(box).toHaveValue("Settled well.");
  await expect(page.getByTestId("voice-type-kept")).toHaveCount(0);
  await box.fill("");
  await say((route) => route.abort("internetdisconnected"));
  await page.getByTestId("voice-type-kept").getByRole("button", { name: "Throw it away" }).click();
  await expect(page.getByTestId("voice-type-problem")).toHaveCount(0);
  await expect(box).toHaveValue("");
  // Voice turned off for the business meanwhile: said, and the microphone goes.
  voiceOn = false;
  await say((route) => route.fulfill({ status: 409, json: { error: "voice_off" } }));
  await expect(page.getByTestId("voice-type-problem")).toHaveText("Voice is off for this business: type it instead.");
  await expect(page.getByTestId("voice-type-mic")).toHaveCount(0);
  voiceOn = true;

  // 5. The head's comments down the class: students as rows, one open as
  // its box with the microphone. Say it, Next, say the next one: Next opens
  // the next box ready (focused) and never starts listening by itself.
  await page.goto("/schools/results/t3/c1/head");
  await expect(page.getByTestId("head-row")).toHaveCount(3);
  await expect(page.getByTestId("head-comment")).toHaveCount(1);
  await expect(page.getByTestId("voice-type-mic")).toHaveCount(1);
  await expect(page.getByText("Amina Yusuf · 74.2")).toBeVisible();
  const answeredBefore = sent.length;
  await expect(page.getByRole("button", { name: /^Bola Ade/ })).toContainText("from the template when you approve");
  await expect(page.getByRole("button", { name: /^Bola Ade/ })).toContainText("61.4");
  // While the box listens, and while it writes the words down, Next and
  // the other rows wait: the words on their way are never thrown away (V5-3).
  let release!: () => void;
  const held = new Promise<void>((r) => (release = r));
  answers.push(async (route) => {
    await held;
    await route.fulfill({ json: { text: "a good term. Keep it up, Amina.", seconds: 4 } });
  });
  await page.getByTestId("voice-type-mic").click();
  await expect(page.getByTestId("voice-type-listening")).toBeVisible();
  await expect(page.getByTestId("head-next")).toBeDisabled();
  // Leaving the page now asks first; staying keeps it listening.
  let asked = "";
  page.once("dialog", (d) => {
    asked = d.message();
    void d.dismiss();
  });
  await page.locator(".crumbs").getByRole("link", { name: "JSS 1A" }).click();
  await expect.poll(() => asked).toBe("Your words are still being written. Leave anyway?");
  await expect(page).toHaveURL(/\/head$/);
  await expect(page.getByTestId("voice-type-listening")).toBeVisible();
  // Closing or reloading the tab: the browser asks too.
  expect(await page.evaluate(() => {
    const e = new Event("beforeunload", { cancelable: true });
    window.dispatchEvent(e);
    return e.defaultPrevented;
  })).toBe(true);
  await expect(page.getByRole("button", { name: /^Bola Ade/ })).toBeDisabled();
  await page.waitForTimeout(1200);
  await page.getByTestId("voice-type-listening").getByRole("button", { name: "Done" }).click();
  await expect(page.getByTestId("voice-type-writing")).toBeVisible();
  await expect(page.getByTestId("head-next")).toBeDisabled();
  await expect(page.getByTestId("head-save")).toBeDisabled();
  release();
  await expect(page.getByLabel("Head's comment for Amina Yusuf")).toHaveValue("A good term. Keep it up, Amina.");
  await page.getByTestId("head-next").click();
  const bola = page.getByLabel("Head's comment for Bola Ade");
  await expect(bola).toBeFocused();
  await expect(page.getByTestId("voice-type-listening")).toHaveCount(0);
  expect(sent).toHaveLength(answeredBefore + 1);
  await expect(page.getByRole("button", { name: /^Amina Yusuf/ })).toContainText("A good term. Keep it up, Amina.");
  await expect(page.getByTestId("head-next")).toHaveText("Next: Chidinma");
  await axeBoth(page, "Head's comments down the class");
  await say((route) => route.fulfill({ json: { text: "a fair term. Aim higher.", seconds: 3 } }));
  await expect(bola).toHaveValue("A fair term. Aim higher.");
  await page.getByTestId("head-next").click();
  await expect(page.getByLabel("Head's comment for Chidinma Okafor")).toBeFocused();
  await expect(page.getByTestId("head-next")).toHaveText("Done");
  // Over the limit, by voice: Save waits until it is shortened.
  await say((route) => route.fulfill({ json: { text: "A careful and steady worker. ".repeat(20), seconds: 40 } }));
  await expect(page.getByTestId("voice-type-over")).toBeVisible();
  await expect(page.getByTestId("head-save")).toBeDisabled();
  // Use the template: the box blank again for the template, and the box closes on the last.
  await page.getByTestId("head-template").click();
  await expect(page.getByTestId("head-comment")).toHaveCount(0);
  await expect(page.getByRole("button", { name: /^Chidinma Okafor/ })).toContainText("from the template when you approve");
  await expect(page.getByTestId("head-save")).toHaveText("Save 2 changes");
  await expect(page.getByTestId("head-save")).toBeEnabled();
  // A row tapped opens it again, the draft kept.
  await page.getByRole("button", { name: /^Bola Ade/ }).click();
  await expect(bola).toHaveValue("A fair term. Aim higher.");
  await expect(bola).toBeFocused();

  // 9. Settings › Voice: typing by voice, on or off for this person.
  await page.goto("/settings/voice");
  const section = page.getByTestId("voice-type");
  await expect(section.getByRole("heading", { name: "Typing by voice" })).toBeVisible();
  await expect(section).toContainText("Only the words you keep in the box. The recording is not kept.");
  await expect(section).toContainText("In this month's voice minutes · 41 of 300 used");
  await expect(section).toContainText("Voice off for the business turns this off too.");
  await axeBoth(page, "Settings Voice typing by voice");
  await section.getByRole("checkbox", { name: "Typing by voice" }).uncheck();
  await page.goto("/schools/results/t3/c1/head");
  await expect(page.getByTestId("head-row")).toHaveCount(3);
  await expect(page.getByTestId("head-comment")).toHaveCount(1);
  await expect(page.getByTestId("voice-type-mic")).toHaveCount(0);
  await page.goto("/settings/voice");
  await page.getByTestId("voice-type").getByRole("checkbox", { name: "Typing by voice" }).check();
  await page.goto("/schools/results/t3/c1/head");
  await expect(page.getByTestId("voice-type-mic")).toHaveCount(1);
});

test("stopped while the browser asks for the microphone: it is let go, and nothing is recorded", async ({ page }) => {
  const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Typing ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@typing.test`, name: "Ada Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { headers: H, data: { enabled: true } })).ok()).toBeTruthy();
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const res = await route.fetch();
    return route.fulfill({ response: res, json: { ...(await res.json()), on: true, available: true } });
  });
  await page.route(
    (u) => u.pathname === "/v1/schools/results/terms/t3/classes/c1/records",
    (q) =>
      q.fulfill({
        json: {
          term, class_id: "c1", class: "JSS 1A", class_teacher: "Mrs Bello", traits: [], days_open: 62,
          filled: { students: 1, days: 1, comments: 0, ratings: 0, done: 0, traits: 0, head: 0 },
          may_edit: true, may_head: true, state: "ready", templates: [], students: [rec("a", "Amina Yusuf", 74.2, "")],
        },
      }),
  );
  const typed: string[] = [];
  await page.route("**/v1/voice/type*", (route) => (typed.push(route.request().url()), route.fulfill({ json: { text: "never", seconds: 1 } })));
  // The browser takes its time to give the microphone (a prompt, a slow device).
  await page.addInitScript(() => {
    const w = window as unknown as { __streams: MediaStream[] };
    w.__streams = [];
    const md = navigator.mediaDevices;
    const real = md.getUserMedia.bind(md);
    md.getUserMedia = (c) =>
      new Promise((ok, no) =>
        setTimeout(
          () =>
            real(c).then((s) => {
              w.__streams.push(s);
              ok(s);
            }, no),
          1500,
        ),
      );
  });
  await page.goto("/schools/results/t3/c1/records");
  await page.getByTestId("voice-type-mic").click();
  const listening = page.getByTestId("voice-type-listening");
  await expect(listening).toBeVisible();
  // Cancel before the microphone came: the box is back at once.
  await listening.getByRole("button", { name: "Cancel" }).click();
  await expect(listening).toHaveCount(0);
  await expect(page.getByTestId("record-comment")).toBeVisible();
  // When it comes, it is let go: no track left live, nothing recorded or sent.
  await expect.poll(() => page.evaluate(() => (window as unknown as { __streams: MediaStream[] }).__streams.length), { timeout: 5_000 }).toBe(1);
  await page.waitForTimeout(300);
  expect(await page.evaluate(() => (window as unknown as { __streams: MediaStream[] }).__streams.flatMap((s) => s.getTracks().map((t) => t.readyState)))).toEqual(["ended"]);
  await expect(listening).toHaveCount(0);
  expect(typed).toEqual([]);
});

test("Back while a box listens asks first: Cancel stays, still listening; Leave goes", async ({ page }) => {
  const stamp = String(Date.now()).replace(/\d/g, (d) => "kmpqrtvwxz".charAt(Number(d)));
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Typing ${stamp}`, email: `${stamp}-${Math.random().toString(36).slice(2, 8)}@typing.test`, name: "Ada Owner", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { headers: H, data: { enabled: true } })).ok()).toBeTruthy();
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const res = await route.fetch();
    return route.fulfill({ response: res, json: { ...(await res.json()), on: true, available: true } });
  });
  await page.route(
    (u) => u.pathname === "/v1/schools/results/terms/t3/classes/c1/records",
    (q) =>
      q.fulfill({
        json: {
          term, class_id: "c1", class: "JSS 1A", class_teacher: "Mrs Bello", traits: [], days_open: 62,
          filled: { students: 2, days: 2, comments: 0, ratings: 0, done: 0, traits: 0, head: 0 },
          may_edit: true, may_head: true, state: "ready", templates: [], students: [rec("a", "Amina Yusuf", 74.2, ""), rec("b", "Bola Ade", 61.4, "")],
        },
      }),
  );
  const typed: string[] = [];
  await page.route("**/v1/voice/type*", (route) => (typed.push(route.request().url()), route.fulfill({ json: { text: "never", seconds: 1 } })));
  // The class teacher's records, then the head's comments in the app (one page, an entry of its own).
  await page.goto("/schools/results/t3/c1/records");
  await expect(page.getByTestId("record-comment")).toBeVisible();
  // Touched first: the browser skips an entry nobody used when going Back.
  await page.getByTestId("record-comment").click();
  await page.evaluate(() => {
    window.history.pushState(window.history.state, "", "/schools/results/t3/c1/head");
    window.dispatchEvent(new PopStateEvent("popstate", { state: window.history.state }));
  });
  await expect(page.getByTestId("head-comment")).toBeVisible();
  await page.getByTestId("voice-type-mic").click();
  const listening = page.getByTestId("voice-type-listening");
  await expect(listening).toBeVisible();

  // Back: asked; Cancel keeps the page, its address, and the listening.
  const asked: string[] = [];
  page.once("dialog", (d) => {
    asked.push(d.message());
    void d.dismiss();
  });
  await page.goBack({ waitUntil: "commit" }).catch(() => undefined);
  await expect.poll(() => asked).toEqual(["Your words are still being written. Leave anyway?"]);
  await expect(page).toHaveURL(/\/head$/);
  await expect(listening).toBeVisible();
  await expect(page.getByTestId("head-next")).toBeDisabled();

  // Back again, and Leave: the records page, the listening let go, nothing sent.
  page.once("dialog", (d) => {
    asked.push(d.message());
    void d.accept();
  });
  await page.goBack({ waitUntil: "commit" }).catch(() => undefined);
  await expect.poll(() => asked.length).toBe(2);
  await expect(page).toHaveURL(/\/records$/);
  await expect(page.getByTestId("record-comment")).toBeVisible();
  await expect(listening).toHaveCount(0);
  expect(typed).toEqual([]);
});
