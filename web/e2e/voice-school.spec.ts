import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Voice V4 on the web (docs/spec/voice.md §29, drawings 5 to 8): a teacher
// reads CA2 aloud down the register. The school, its class, students,
// subject and term are the server's own; the microphone is the browser's
// stand-in device, and the parts it records are really cut and sent in
// order (one failing once, kept and tried again). The e2e server has no
// speech service, so what each part is heard as is stood in for here (the
// API's tests read parts for real: api/schools_readings_test.go). Without
// a speech service the server's own readings refuse, and the page says so.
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
const NAMES = ["Amina Yusuf", "Bola Ade", "Chidinma Okafor", "Kelechi Umeh"];

/** A school with one class of four, a term started, Mathematics in the class. */
async function school(page: Page) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: { tenant: `Okon Academy ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@reading.test`, name: "Mr Okon", password: "correct horse battery" },
  });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { headers: H, data: { enabled: true } })).ok()).toBeTruthy();
  const cl = await page.request.post("/v1/schools/classes", { headers: H, data: { name: "SS 1", arm: "S", order: 10 } });
  expect(cl.ok(), await cl.text()).toBeTruthy();
  const classID = ((await cl.json()) as { id: string }).id;
  const label = ((await (await page.request.get("/v1/schools/classes")).json()) as { classes: { id: string; label: string }[] }).classes.find((c) => c.id === classID)?.label ?? "SS 1 S";
  const csv = ["Name,Admission number,Class,Guardian name,Phone", ...NAMES.map((n, i) => `${n},SS1/${i + 1},${label},Guardian ${i + 1},0803555400${i}`)].join("\n");
  const plan = await page.request.post("/v1/schools/students/import", { headers: H, data: { csv } });
  expect(plan.ok(), await plan.text()).toBeTruthy();
  expect((await page.request.post("/v1/schools/students/import", { headers: H, data: { csv, confirm: ((await plan.json()) as { hash: string }).hash } })).ok()).toBeTruthy();
  const sess = await page.request.post("/v1/schools/sessions", { headers: H, data: { label: "2026/2027" } });
  const sessionID = ((await sess.json()) as { id: string }).id;
  const term = await page.request.post(`/v1/schools/sessions/${sessionID}/terms`, { headers: H, data: { name: "First term", starts_on: "2026-09-14", ends_on: "2026-12-18", fees_due_on: "2026-09-07" } });
  expect(term.ok(), await term.text()).toBeTruthy();
  const termID = ((await term.json()) as { id: string }).id;
  expect((await page.request.post(`/v1/schools/terms/${termID}/start`, { headers: H })).ok()).toBeTruthy();
  const setup = (await (await page.request.get("/v1/schools/results/setup")).json()) as { defaults: Record<string, unknown> };
  expect((await page.request.put("/v1/schools/results/setup", { headers: H, data: { ...setup.defaults, ratings: [] } })).ok()).toBeTruthy();
  const sub = await page.request.post("/v1/schools/results/subjects", { headers: H, data: { name: "Mathematics", short_name: "Maths" } });
  const subjectID = ((await sub.json()) as { id: string }).id;
  const cs = await page.request.put(`/v1/schools/results/classes/${classID}/subjects?session=${sessionID}`, { headers: H, data: { class_teacher_user_id: null, subjects: [{ subject_id: subjectID, teacher_user_id: null }] } });
  expect(cs.ok(), await cs.text()).toBeTruthy();
  const students = ((await (await page.request.get(`/v1/schools/results/terms/${termID}/classes/${classID}`)).json()) as { results: { students: { student_id: string; name: string }[] } }).results.students;
  return { classID, label, termID, subjectID, students };
}

/** Voice on, with a speech service said to be set up (the e2e server has none). */
async function voiceOn(page: Page) {
  const on = await page.request.put("/v1/voice/settings", { headers: H, data: { on: true } });
  expect(on.ok(), await on.text()).toBeTruthy();
  await page.route("**/v1/voice/settings", async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const res = await route.fetch();
    return route.fulfill({ response: res, json: { ...(await res.json()), on: true, available: true } });
  });
}

const SHOTS = process.env.FIX_SHOTS ?? "test-results/voice-school";

/** Axe in both themes (a picture of each), and nothing sideways at 390 and 360. */
async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    await page.screenshot({ path: `${SHOTS}/${where.replace(/\W+/g, "-").toLowerCase()}-${scheme}.png` });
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

const json = (route: Route, body: unknown, status = 200) => route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

test("a teacher reads CA2 aloud: the register fills, the doubts are settled, Submit, Undo", async ({ page }) => {
  test.setTimeout(180_000);
  const s = await school(page);
  await voiceOn(page);
  const id = (name: string) => s.students.find((x) => x.name === name)?.student_id ?? name;

  // The reading, as the server keeps it: what each part is heard as is stood in for.
  type Row = { student_id: string; name: string; value: number | null; absent: boolean; heard: string; doubt: boolean };
  const rows: Row[] = NAMES.map((n) => ({ student_id: id(n), name: n, value: null, absent: false, heard: "", doubt: false }));
  const said: Record<number, { heard: string; set: [string, number, string][] }> = {
    1: { heard: "Amina Yusuf eight Bola Ade twelve", set: [["Amina Yusuf", 8, "eight"], ["Bola Ade", 12, "twelve"]] },
    2: { heard: "Chidinma Okafor seven Chinedu six", set: [["Chidinma Okafor", 7, "seven"]] },
  };
  let doubts: Record<string, unknown>[] = [];
  const parts: { seq: number; seconds: number; heard: string }[] = [];
  const sent: number[] = [];
  const opened: unknown[] = [];
  let state = "draft";
  let failOnce = true;
  const reading = (rid = "r1", assessment = rid === "r1" ? "CA2" : "CA3") => {
    const scores = rows.filter((r) => r.value != null || r.absent).length;
    const lastAt = rows.reduce((at, r, i) => (r.value != null ? i : at), -1);
    const next = rows.slice(lastAt + 1).find((r) => r.value == null && !r.absent)?.student_id ?? null;
    return {
      id: rid, term_id: s.termID, term: "First term 2026/2027", class_id: s.classID, class: s.label, subject_id: s.subjectID, subject: "Mathematics", assessment, max: 10, state: rid === "r1" ? state : "draft",
      saved_at: new Date().toISOString(), submitted_at: state === "submitted" ? new Date().toISOString() : null, upload_id: state === "submitted" ? "up1" : null, by: { id: "u", name: "Mr Okon" },
      seconds: parts.reduce((t, p) => t + p.seconds, 0), parts: rid === "r1" ? parts : [], rows: rid === "r1" ? rows : rows.map((r) => ({ ...r, value: null, heard: "", doubt: false })),
      next_student_id: rid === "r1" ? next : rows[0]?.student_id, doubts: rid === "r1" ? doubts : [], can_submit: state === "draft" && doubts.length === 0 && scores > 0 && rid === "r1", scores: rid === "r1" ? scores : 0,
    };
  };
  const discarded: string[] = [];
  await page.route(/\/v1\/schools\/results\/(terms\/[^/]+\/classes\/[^/]+\/readings|readings\/.*)$/, async (route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    if (path.endsWith("/readings") && req.method() === "POST") {
      const body = req.postDataJSON() as { assessment: string };
      opened.push(body);
      return json(route, reading(body.assessment === "CA2" ? "r1" : "r2", body.assessment));
    }
    const rid = path.split("/")[5] ?? "";
    if (req.method() === "DELETE") {
      discarded.push(rid);
      return route.fulfill({ status: 204 });
    }
    if (path.endsWith("/parts") && req.method() === "POST") {
      const seq = Number(/name="seq"\r\n\r\n(\d+)/.exec(req.postDataBuffer()?.toString("latin1") ?? "")?.[1]);
      sent.push(seq);
      // The line drops once: the part is kept and sent again, before the next.
      if (failOnce) {
        failOnce = false;
        return json(route, { error: "Taskiem is busy. Try again in a moment." }, 503);
      }
      const p = said[seq];
      if (p && !parts.some((x) => x.seq === seq)) {
        parts.push({ seq, seconds: 3, heard: p.heard });
        for (const [n, v, h] of p.set) Object.assign(rows.find((r) => r.name === n) ?? {}, { value: v, heard: h, doubt: v > 10 });
        if (seq === 1) doubts.push({ id: "d1", kind: "over_max", student_id: id("Bola Ade"), title: "Bola Ade: 12?", sub: "CA2 is out of 10 · heard “twelve”", choices: [{ label: "1.2", value: "1.2" }, { label: "10", value: "10" }] });
        if (seq === 2) doubts.push({ id: "d2", kind: "name", student_id: null, title: `“Chinedu”: not in ${s.label}`, sub: "heard last · 6", value: 6, choices: [{ label: "Kelechi Umeh", value: id("Kelechi Umeh") }, { label: "Not in this class", value: "none" }] });
      }
      return json(route, reading(rid));
    }
    const doubt = /\/doubts\/([^/]+)$/.exec(path)?.[1];
    if (doubt) {
      const v = (req.postDataJSON() as { value: string }).value;
      if (doubt === "d1") Object.assign(rows.find((r) => r.name === "Bola Ade") ?? {}, { value: Number(v), doubt: false });
      if (doubt === "d2" && v !== "none") Object.assign(rows.find((r) => r.student_id === v) ?? {}, { value: 6, heard: "Chinedu" });
      doubts = doubts.filter((d) => d.id !== doubt);
      return json(route, reading(rid));
    }
    const row = /\/rows\/([^/]+)$/.exec(path)?.[1];
    if (row) {
      const b = req.postDataJSON() as { value?: number; absent?: boolean };
      Object.assign(rows.find((r) => r.student_id === row) ?? {}, b.absent ? { value: null, absent: true } : { value: b.value, absent: false, doubt: false });
      return json(route, reading(rid));
    }
    if (path.endsWith("/submit")) {
      if (doubts.length > 0) return json(route, { error: "settle what is in doubt first", code: "doubts" }, 409);
      state = "submitted";
      return json(route, reading(rid));
    }
    if (path.endsWith("/undo")) {
      state = "undone";
      return json(route, reading(rid));
    }
    if (req.method() === "GET" && /\/readings\/[^/]+$/.test(path)) return json(route, reading(rid));
    return route.fallback();
  });
  // Once submitted, the class has CA2 in, read aloud, under Uploads.
  await page.route(
    (u) => u.pathname === `/v1/schools/results/terms/${s.termID}/classes/${s.classID}`,
    async (route) => {
      const res = await route.fetch();
      const c = (await res.json()) as {
        uploads: unknown[];
        subjects: { subject_id: string; assessments?: { name: string; in: number; from: string; at: string | null }[] }[];
        results: { students: { student_id: string; subjects: { subject_id: string; scores: (number | null)[] }[] }[] };
      };
      if (state === "submitted") {
        const ca2 = c.subjects.find((x) => x.subject_id === s.subjectID)?.assessments?.find((a) => a.name === "CA2");
        if (ca2) Object.assign(ca2, { in: 4, from: "voice", at: new Date().toISOString() });
        c.uploads.unshift({ id: "up1", subject: "Mathematics", subjects: ["Mathematics"], file_name: "CA2, read aloud", by: "Mr Okon", at: new Date().toISOString(), students: 4, changes: [], kind: "voice", note: "", student: "", reading_id: "r1", seconds: 6, playable: true, can_undo: false });
        for (const st of c.results.students) {
          const r = rows.find((x) => x.student_id === st.student_id);
          const sub = st.subjects.find((x) => x.subject_id === s.subjectID);
          if (sub) sub.scores[1] = r?.value ?? null;
          else st.subjects.push({ subject_id: s.subjectID, scores: [null, r?.value ?? null, null, null] });
        }
      }
      return route.fulfill({ response: res, json: c });
    },
  );

  // The class: Read the scores beside its subject; the subject's page says what is in.
  await page.goto(`/schools/results/${s.termID}/${s.classID}`);
  await page.getByRole("link", { name: "Read the scores for Mathematics" }).click();
  await expect(page.getByRole("heading", { level: 1, name: `${s.label} · Mathematics` })).toBeVisible();
  await expect(page.getByTestId("scores-in-row").first()).toContainText("none yet");
  await expect(page.getByRole("heading", { name: "Read CA1 aloud" })).toBeVisible();
  await page.getByTestId("read-which").selectOption("CA2");
  await expect(page.getByRole("heading", { name: "Read CA2 aloud" })).toBeVisible();
  await page.getByRole("button", { name: "Read the scores" }).click();

  // Reading: listening at once; Pause sends what was said so far.
  await expect(page.getByTestId("reading-sub")).toHaveText(`${s.label} · out of 10 · listening`);
  expect(opened).toEqual([{ subject_id: s.subjectID, assessment: "CA2" }]);
  await expect(page.getByTestId("voice-mic-top")).toHaveCount(0);
  await page.waitForTimeout(2500);
  await page.getByRole("button", { name: "Pause" }).click();
  await expect(page.getByTestId("reading-sub")).toHaveText(`${s.label} · out of 10 · paused`);
  // The part failed once, was kept, and went again: the register filled.
  await expect(page.getByTestId("reading-count")).toHaveText("2 of 4", { timeout: 15_000 });
  await expect(page.locator(`[data-student="${id("Bola Ade")}"]`)).toContainText("12?");
  await expect(page.locator('[data-last="true"]')).toContainText("Bola Ade");
  await expect(page.locator(`[data-student="${id("Chidinma Okafor")}"]`)).toContainText("next");
  await expect(page.getByTestId("reading-words")).toContainText("Bola Ade twelve");
  // Read on, then Done: the last part goes and the check opens.
  await page.getByRole("button", { name: "Read on" }).click();
  await expect(page.getByTestId("reading-sub")).toHaveText(`${s.label} · out of 10 · listening`);
  await page.waitForTimeout(2500);
  await page.getByRole("button", { name: "Done" }).click();
  await expect(page.getByTestId("reading-doubt")).toHaveCount(2, { timeout: 15_000 });
  expect(sent).toEqual([1, 1, 2]);

  // The check: Submit waits until both are settled.
  const submit = page.getByTestId("reading-submit");
  await expect(submit).toBeDisabled();
  await expect(page.getByTestId("reading-note")).toContainText("Submit waits until both are settled");
  const vs = await axe(page);
  expect(vs, describe("a reading's check", vs)).toEqual([]);
  await page.getByTestId("reading-doubt").filter({ hasText: "Bola Ade: 12?" }).getByRole("button", { name: "10", exact: true }).click();
  await expect(page.getByTestId("reading-doubt")).toHaveCount(1);
  await expect(submit).toBeDisabled();
  await page.getByTestId("reading-doubt").getByRole("button", { name: "Kelechi Umeh" }).click();
  await expect(page.getByTestId("reading-doubt")).toHaveCount(0);
  await expect(submit).toBeEnabled();
  await expect(submit).toHaveText("Submit 4 scores");
  // A row changed by hand.
  await page.getByRole("button", { name: "Change Amina Yusuf’s score" }).click();
  await page.getByRole("dialog").getByLabel("Score, out of 10").fill("11");
  await page.getByRole("dialog").getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("dialog").getByRole("alert")).toHaveText("This one is out of 10: type 10 or less.");
  await page.getByRole("dialog").getByLabel("Score, out of 10").fill("7.5");
  await page.getByRole("dialog").getByRole("button", { name: "Save" }).click();
  await expect(page.locator(`[data-student="${id("Amina Yusuf")}"]`)).toContainText("7.5");

  // Submit: back on the subject, CA2 in, read aloud, with Undo; kept under Uploads with Play.
  await submit.click();
  await expect(page.getByTestId("reading-in")).toContainText("CA2 in: 4 scores, read aloud");
  await expect(page.getByTestId("scores-in-row").nth(1)).toContainText("4 of 4 · read aloud");
  const upload = page.locator('[data-kind="voice"]');
  await expect(upload).toContainText("CA2, read aloud");
  await expect(upload.getByRole("button", { name: "Play CA2, read aloud" })).toBeVisible();
  await page.getByTestId("reading-in").getByRole("button", { name: "Undo" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Undo" }).click();
  await expect(page.getByTestId("reading-in")).toContainText("CA2: read aloud, undone");

  // Another reading started and thrown away: Discard asks first.
  await page.getByTestId("read-which").selectOption("CA3");
  await page.getByRole("button", { name: "Read the scores" }).click();
  await expect(page.getByTestId("reading-sub")).toContainText("listening");
  await page.getByRole("button", { name: "Done" }).click();
  await page.getByRole("button", { name: "Discard" }).click();
  await expect(page.getByRole("dialog")).toContainText("Discard this reading of CA3?");
  await page.getByRole("dialog").getByRole("button", { name: "Discard" }).click();
  await expect(page.getByRole("heading", { level: 1, name: `${s.label} · Mathematics` })).toBeVisible();
  expect(discarded).toEqual(["r2"]);
});

test("while the server cannot hear, Read the scores says so and nothing is opened", async ({ page }) => {
  test.setTimeout(120_000);
  const s = await school(page);
  // The page is told a speech service is set up; the server's own readings know better.
  await voiceOn(page);
  await page.goto(`/schools/results/${s.termID}/${s.classID}?subject=${s.subjectID}`);
  await expect(page.getByRole("heading", { level: 1, name: `${s.label} · Mathematics` })).toBeVisible();
  await page.getByRole("button", { name: "Read the scores" }).click();
  await expect(page.getByRole("alert")).toContainText("voice is off for this business");
  await expect(page).toHaveURL(new RegExp(`/schools/results/${s.termID}/${s.classID}`));
});

test("the head's words, a reading under Uploads, a reason over its limit, Debtors by level", async ({ page }) => {
  test.setTimeout(120_000);
  const s = await school(page);
  await voiceOn(page);
  const now = new Date().toISOString();
  let state = "collecting";
  let undone = false;
  const posts: string[] = [];
  await page.route(/\/v1\/schools\/results\/(readings\/[^/]+\/undo|terms\/[^/]+\/classes\/[^/]+\/reopen)$/, (route) => {
    posts.push(new URL(route.request().url()).pathname);
    if (route.request().url().endsWith("/undo")) undone = true;
    return json(route, {});
  });
  await page.route(
    (u) => u.pathname === `/v1/schools/results/terms/${s.termID}/classes/${s.classID}`,
    async (route) => {
      const res = await route.fetch();
      const c = (await res.json()) as Record<string, unknown> & { uploads: unknown[] };
      const voice = { subject: "Mathematics", subjects: ["Mathematics"], by: "Mr Okon", at: now, students: 4, changes: [], kind: "voice", note: "", student: "", seconds: 38 };
      // Read by another teacher: no Play for this viewer, no Undo. Its own: both, until undone.
      c.uploads = [
        { ...voice, id: "u1", file_name: "CA1, read aloud", reading_id: "r1", playable: false, can_undo: false },
        ...(undone ? [] : [{ ...voice, id: "u2", file_name: "CA2, read aloud", reading_id: "r2", playable: true, can_undo: true }]),
        ...c.uploads,
      ];
      if (state === "approved") Object.assign(c, { state: "approved", may_publish: true, may_approve: false, approval: { state: "approved", approved_by: "Mr Okon", approved_at: now } });
      return route.fulfill({ response: res, json: c });
    },
  );

  // Opened by the head's words: what they said, and approving stays their tap.
  await page.goto(`/schools/results/${s.termID}/${s.classID}?said=${encodeURIComponent("approve SS 1 results")}`);
  const said = page.getByTestId("you-said");
  await expect(said).toContainText("You said “approve SS 1 results”");
  await expect(said).toContainText(`Here is ${s.label}`);
  await axeBoth(page, "the class opened by the head's words");

  // Uploads: Play only where it may be heard; Undo on the row while it may be.
  const rows = page.locator('[data-kind="voice"]');
  const theirs = rows.filter({ hasText: "CA1, read aloud" });
  const mine = rows.filter({ hasText: "CA2, read aloud" });
  await expect(theirs.getByRole("button", { name: /^Play/ })).toHaveCount(0);
  await expect(theirs.getByTestId("upload-undo")).toHaveCount(0);
  await expect(mine.getByRole("button", { name: "Play CA2, read aloud" })).toBeVisible();
  await mine.getByTestId("upload-undo").click();
  await page.getByRole("dialog").getByRole("button", { name: "Undo" }).click();
  await expect.poll(() => posts).toEqual(["/v1/schools/results/readings/r2/undo"]);
  await expect(mine).toHaveCount(0);
  await said.getByRole("button", { name: "Close" }).click();
  await expect(said).toHaveCount(0);
  await expect(page).not.toHaveURL(/said=/);

  // Send back, its reason typed by voice past 500: it waits to be shortened.
  state = "approved";
  await page.reload();
  await page.getByTestId("approved-card").getByRole("button", { name: "Send back" }).click();
  const sb = page.getByRole("dialog");
  await page.route("**/v1/voice/type*", (route) => route.fulfill({ json: { text: "The scores in Mathematics were entered for the wrong term. ".repeat(10), seconds: 30 } }));
  await expect(sb.getByRole("heading", { name: `Send ${s.label} back?` })).toBeVisible();
  // Tapped with the box focused (its hint showing), in a centred dialog: the tap lands.
  await expect(sb.getByText("Tap the microphone and say it.", { exact: false })).toBeVisible();
  await sb.getByTestId("voice-type-mic").click();
  await expect(sb.getByTestId("voice-type-listening")).toBeVisible();
  await page.waitForTimeout(1200);
  await sb.getByTestId("voice-type-listening").getByRole("button", { name: "Done" }).click();
  await expect(sb.getByTestId("voice-type-over")).toBeVisible();
  await expect(sb.getByTestId("send-back")).toBeDisabled();
  // Even sent another way (Enter in a field, a script), the form waits.
  await sb.locator("form").evaluate((f: HTMLFormElement) => f.requestSubmit());
  await page.waitForTimeout(500);
  expect(posts.filter((p) => p.endsWith("/reopen"))).toEqual([]);
  await axeBoth(page, "send back over its limit");
  await sb.getByRole("button", { name: "Cancel" }).click();

  // Debtors for a level: every arm of it, from the head's words.
  const asked: string[] = [];
  page.on("request", (q) => {
    if (new URL(q.url()).pathname === "/v1/schools/debtors") asked.push(new URL(q.url()).search);
  });
  await page.goto("/schools/debtors?level=SS%201");
  await expect(page.getByTestId("debtors-class")).toHaveValue("level:SS 1");
  await expect(page.getByTestId("debtors-class").locator("option:checked")).toHaveText("SS 1, every arm");
  await expect.poll(() => asked).toContain("?level=SS+1");
  await page.getByTestId("debtors-class").selectOption("");
  await expect(page).not.toHaveURL(/level=/);
  await expect.poll(() => asked.at(-1)).toBe("");
});
