import { execFileSync } from "node:child_process";
import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// School results, step R1 (docs/spec/school-results.md 4, 14): the set-up
// starts from the usual settings, says plainly what is wrong before saving,
// and its first save adds the results roles; subjects are added and a
// class is given its subjects and teachers. serve.sh turns Schools on.
test.use({ bypassCSP: true }); // axe is injected into the page

async function signIn(page: Page) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
}

const h = { headers: { "X-Taskiem-Request": "1" } };

test("a school sets up how it scores, its subjects, and who teaches a class", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  // A class and a session to set subjects for (made once).
  const classes = (await (await page.request.get("/v1/schools/classes")).json()) as { classes: { id: string; label: string }[] };
  if (!classes.classes.some((c) => c.label === "Results 1")) {
    expect((await page.request.post("/v1/schools/classes", { ...h, data: { name: "Results 1", order: 90 } })).status()).toBe(201);
  }
  const sessions = (await (await page.request.get("/v1/schools/sessions")).json()) as { sessions: unknown[] };
  if (sessions.sessions.length === 0) await page.request.post("/v1/schools/sessions", { ...h, data: { label: "2030/2031" } });

  await page.goto("/schools/results/setup");
  await expect(page.getByRole("heading", { level: 1, name: "Results set-up" })).toBeVisible();
  await expect(page.getByTestId("assessment")).toHaveCount(4);
  await expect(page.getByTestId("assessments-total")).toHaveText("Adds up to 100");
  await expect(page.getByTestId("band")).toHaveCount(6);

  // Plainly wrong, nothing saved.
  await page.getByLabel("Exam most marks").fill("60");
  await expect(page.getByTestId("assessments-total")).toHaveText("Adds up to 90: it must be 100");
  await page.getByRole("button", { name: "Save set-up" }).click();
  await expect(page.getByRole("alert")).toHaveText("The assessments add up to 90: they must add up to 100.");
  await page.getByLabel("Exam most marks").fill("70");
  await page.getByLabel("What teachers rate, 1 to 5").fill("Punctuality\nNeatness");
  await page.getByRole("button", { name: "Save set-up" }).click();
  await expect(page.getByTestId("roles-added")).toContainText("Exam officer, Head teacher and Teacher are now roles");

  // Subjects.
  const form = page.getByRole("form", { name: "Add a subject" });
  for (const [name, short] of [
    ["Mathematics", "Maths"],
    ["English Language", "English"],
  ] as const) {
    await form.getByLabel("Name", { exact: true }).fill(name);
    await form.getByLabel("Short name (optional)").fill(short);
    await form.getByRole("button", { name: "Add subject" }).click();
    await expect(page.getByTestId("subject").filter({ hasText: name })).toBeVisible();
  }

  // A class's subjects and teachers.
  await page.getByRole("button", { name: "Subjects and teachers of Results 1" }).click();
  const sheet = page.getByRole("dialog");
  await sheet.getByLabel("Results 1 takes Mathematics").check();
  await sheet.getByLabel("Mathematics teacher").selectOption({ label: "Owner" });
  await sheet.getByLabel("Class teacher").selectOption({ label: "Owner" });
  await page.screenshot({ path: "test-results/results-class-sheet.png", fullPage: true });
  await sheet.getByRole("button", { name: "Save Results 1" }).click();
  await expect(page.getByTestId("class-subjects").filter({ hasText: "Results 1" })).toContainText("1 subject · class teacher Owner");
  // A subject a class takes has no Remove.
  await expect(page.getByRole("button", { name: "Remove Mathematics" })).toHaveCount(0);

  for (const [scheme, width] of [
    ["light", 1280],
    ["dark", 390],
  ] as const) {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.reload();
    await expect(page.getByTestId("class-subjects")).not.toHaveCount(0);
    await expect(page.getByTestId("subject")).not.toHaveCount(0);
    await page.screenshot({ path: `test-results/results-setup-${scheme}-${width}.png`, fullPage: true });
    const vs = await axe(page);
    expect(vs, describe(`results set-up (${scheme})`, vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  }
});

// Step R2 (docs/spec/school-results.md 5, 12): a class's page takes a
// template out and a filled sheet back in. A sheet with mistakes saves
// nothing and lists them; a good one shows what it will save first.
const PASSWORD = "correct horse battery";
const STUDENTS = ["Name,Admission number,Class,Guardian name,Phone", "Ada Obi,RES/001,JSS 1 R,Uche Obi,08035553001", "Bayo Ade,RES/002,JSS 1 R,Kemi Ade,08035553002"].join("\n");

test("a class's score sheet is downloaded, checked and saved", async ({ page }) => {
  test.setTimeout(180_000);
  const email = `owner-${Date.now()}@resultsschool.test`;
  const r = await page.request.post("/v1/signup", { ...h, data: { tenant: "Obi Results Academy", email, name: "Owner", password: PASSWORD } });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { ...h, data: { enabled: true } })).ok()).toBeTruthy();
  const cl = await page.request.post("/v1/schools/classes", { ...h, data: { name: "JSS 1", arm: "R", order: 7 } });
  expect(cl.ok(), await cl.text()).toBeTruthy();
  const classID = ((await cl.json()) as { id: string }).id;
  const plan = await page.request.post("/v1/schools/students/import", { ...h, data: { csv: STUDENTS } });
  expect(plan.ok(), await plan.text()).toBeTruthy();
  expect((await page.request.post("/v1/schools/students/import", { ...h, data: { csv: STUDENTS, confirm: ((await plan.json()) as { hash: string }).hash } })).ok()).toBeTruthy();
  const sess = await page.request.post("/v1/schools/sessions", { ...h, data: { label: "2026/2027" } });
  expect(sess.ok(), await sess.text()).toBeTruthy();
  const sessionID = ((await sess.json()) as { id: string }).id;
  const term = await page.request.post(`/v1/schools/sessions/${sessionID}/terms`, { ...h, data: { name: "First term", starts_on: "2026-09-14", ends_on: "2026-12-11", fees_due_on: "2026-09-07" } });
  expect(term.ok(), await term.text()).toBeTruthy();
  const termID = ((await term.json()) as { id: string }).id;
  expect((await page.request.post(`/v1/schools/terms/${termID}/start`, { ...h })).ok()).toBeTruthy();
  const setup = (await (await page.request.get("/v1/schools/results/setup")).json()) as { defaults: Record<string, unknown> };
  const saved = await page.request.put("/v1/schools/results/setup", { ...h, data: { ...setup.defaults, ratings: [] } });
  expect(saved.ok(), await saved.text()).toBeTruthy();
  const sub = await page.request.post("/v1/schools/results/subjects", { ...h, data: { name: "Mathematics", short_name: "Maths" } });
  expect(sub.ok(), await sub.text()).toBeTruthy();
  const subjectID = ((await sub.json()) as { id: string }).id;
  const cs = await page.request.put(`/v1/schools/results/classes/${classID}/subjects?session=${sessionID}`, { ...h, data: { class_teacher_user_id: null, subjects: [{ subject_id: subjectID, teacher_user_id: null }] } });
  expect(cs.ok(), await cs.text()).toBeTruthy();

  await page.goto("/schools/results");
  await expect(page.getByRole("heading", { level: 1, name: "Results" })).toBeVisible();
  const row = page.getByTestId("results-class").filter({ hasText: "JSS 1 R" });
  await expect(row).toContainText("Not started");
  await expect(row).toContainText("2 students · 0 of 1 subject in");
  await row.click();
  await expect(page.getByRole("heading", { level: 1, name: "JSS 1 R" })).toBeVisible();
  await expect(page.getByTestId("results-in")).toHaveText("0 of 1 subject in");

  // The template, as Excel.
  await page.getByRole("button", { name: "Download template" }).click();
  const [download] = await Promise.all([page.waitForEvent("download"), page.getByRole("dialog").getByRole("button", { name: "Download" }).click()]);
  expect(download.suggestedFilename()).toBe("jss-1-r-first-term-2026-2027.xlsx");

  // A CSV with a mistake: nothing saved, the problem listed.
  const csv = await (await page.request.get(`/v1/schools/results/terms/${termID}/classes/${classID}/template?format=csv`)).text();
  const lines = csv.replace(/^\uFEFF/, "").trimEnd().split("\n");
  const fill = (scores: string[][]) => [...lines.slice(0, 3), ...lines.slice(3).map((l, i) => [...l.split(",").slice(0, 2), ...(scores[i] ?? [])].join(","))].join("\n");
  const bad = fill([["8", "9", "14", "60"], ["7", "", "8", "50"]]);
  await page.getByRole("button", { name: "Upload a sheet" }).click();
  await page.getByLabel("The filled-in sheet").setInputFiles({ name: "jss1r.csv", mimeType: "text/csv", buffer: Buffer.from(bad) });
  const problems = page.getByTestId("sheet-problems");
  await expect(problems).toContainText("Nothing was saved: 1 thing to fix");
  await expect(page.getByTestId("sheet-problem")).toContainText("14 is over 10");
  await page.screenshot({ path: "test-results/results-problems.png", fullPage: true });
  const vs = await axe(page);
  expect(vs, describe("sheet problems", vs)).toEqual([]);

  // Fixed: what it will save, then saved.
  await page.getByLabel("The filled-in sheet").setInputFiles({ name: "jss1r.csv", mimeType: "text/csv", buffer: Buffer.from(fill([["8", "9", "10", "60"], ["7", "", "8", "50"]])) });
  await expect(page.getByTestId("sheet-plan")).toContainText("Ready to save: nothing to fix");
  await expect(page.getByTestId("plan-changes")).toHaveText("New: nothing was in before");
  await expect(page.getByTestId("plan-blank")).toContainText("1 student has a blank Mathematics score before the exam: it counts as 0");
  await page.screenshot({ path: "test-results/results-plan.png", fullPage: true });
  await page.getByRole("button", { name: "Save these scores" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);

  // Step R3: the class's results, worked out. Ada 8+9+10+60 = 87 (A);
  // Bayo 7+blank+8+50 = 65 (B): a blank CA counts as zero.
  await expect(page.getByTestId("results-average")).toHaveText("76.0% class average");
  const ranked = page.getByTestId("results-student");
  await expect(ranked).toHaveCount(2);
  await expect(ranked.nth(0)).toContainText("Ada Obi");
  await expect(ranked.nth(0)).toContainText("87.0%");
  await expect(ranked.nth(0).getByTestId("results-student-line")).toHaveText("1 subject · A 1 · all passed");
  await expect(page.getByTestId("results-summary-row")).toContainText(["Mathematics76.087652 of 2"]);
  await expect(page.getByTestId("results-subject")).toHaveAttribute("data-in", "true");
  await page.getByRole("button", { name: "Upload history" }).click();
  await expect(page.getByTestId("results-upload")).toContainText("first upload");
  const [file] = await Promise.all([page.waitForEvent("download"), page.getByRole("button", { name: "Download results" }).click()]);
  expect(file.suggestedFilename()).toBe("jss-1-r-first-term-2026-2027-results.csv");
  const classURL = page.url();

  for (const [scheme, width] of [
    ["light", 1280],
    ["dark", 390],
  ] as const) {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.goto(classURL);
    await expect(page.getByTestId("results-student")).toHaveCount(2);
    await page.screenshot({ path: `test-results/results-class-${scheme}-${width}.png`, fullPage: true });
    const v = await axe(page);
    expect(v, describe(`results class (${scheme})`, v)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

    // One student.
    await page.getByTestId("results-student").filter({ hasText: "Bayo Ade" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "Bayo Ade" })).toBeVisible();
    await expect(page.getByTestId("student-average")).toHaveText("65.0% average");
    await expect(page.getByTestId("student-sub")).toHaveText("1 subject · all passed · 65 of 100");
    await expect(page.getByRole("link", { name: /Previous/ })).toBeVisible();
    await page.screenshot({ path: `test-results/results-student-${scheme}-${width}.png`, fullPage: true });
    const vs = await axe(page);
    expect(vs, describe(`results student (${scheme})`, vs)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);

    await page.goto("/schools/results");
    await expect(page.getByTestId("results-class")).toContainText("Ready to check");
    await page.screenshot({ path: `test-results/results-list-${scheme}-${width}.png`, fullPage: true });
    const v2 = await axe(page);
    expect(v2, describe(`results list (${scheme})`, v2)).toEqual([]);
  }
});

// Step R4 (docs/spec/school-results.md 7): comments, attendance and
// ratings typed for the whole class (a table; one student at a time on a
// phone) and for one student from their page, going on to the next.
test("a class's comments, attendance and ratings are typed in Taskiem", async ({ page }) => {
  test.setTimeout(180_000);
  const email = `owner-${Date.now()}@recordsschool.test`;
  const r = await page.request.post("/v1/signup", { ...h, data: { tenant: "Eze Records Academy", email, name: "Owner", password: PASSWORD } });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { ...h, data: { enabled: true } })).ok()).toBeTruthy();
  const cl = await page.request.post("/v1/schools/classes", { ...h, data: { name: "JSS 1", arm: "R", order: 7 } });
  const classID = ((await cl.json()) as { id: string }).id;
  const plan = await page.request.post("/v1/schools/students/import", { ...h, data: { csv: STUDENTS } });
  expect((await page.request.post("/v1/schools/students/import", { ...h, data: { csv: STUDENTS, confirm: ((await plan.json()) as { hash: string }).hash } })).ok()).toBeTruthy();
  const sess = await page.request.post("/v1/schools/sessions", { ...h, data: { label: "2026/2027" } });
  const sessionID = ((await sess.json()) as { id: string }).id;
  const term = await page.request.post(`/v1/schools/sessions/${sessionID}/terms`, { ...h, data: { name: "First term", starts_on: "2026-09-14", ends_on: "2026-12-11", fees_due_on: "2026-09-07" } });
  const termID = ((await term.json()) as { id: string }).id;
  expect((await page.request.post(`/v1/schools/terms/${termID}/start`, { ...h })).ok()).toBeTruthy();
  const setup = (await (await page.request.get("/v1/schools/results/setup")).json()) as { defaults: Record<string, unknown> };
  expect((await page.request.put("/v1/schools/results/setup", { ...h, data: { ...setup.defaults, ratings: ["Punctuality", "Neatness"] } })).ok()).toBeTruthy();
  const sub = await page.request.post("/v1/schools/results/subjects", { ...h, data: { name: "Mathematics" } });
  const subjectID = ((await sub.json()) as { id: string }).id;
  expect((await page.request.put(`/v1/schools/results/classes/${classID}/subjects?session=${sessionID}`, { ...h, data: { class_teacher_user_id: null, subjects: [{ subject_id: subjectID, teacher_user_id: null }] } })).ok()).toBeTruthy();
  const sheetPath = `/v1/schools/results/terms/${termID}/classes/${classID}/sheets`;
  const sheet = Buffer.from("Admission no.,Name,Mathematics CA1,Mathematics CA2,Mathematics CA3,Mathematics Exam\nRES/001,Ada,8,9,10,60\nRES/002,Bayo,7,6,8,50\n").toString("base64");
  const p = await page.request.post(sheetPath, { ...h, data: { file_name: "jss1r.csv", file: sheet } });
  expect(p.ok(), await p.text()).toBeTruthy();
  expect((await page.request.post(sheetPath, { ...h, data: { file_name: "jss1r.csv", file: sheet, confirm: ((await p.json()) as { hash: string }).hash } })).ok()).toBeTruthy();
  const classURL = `/schools/results/${termID}/${classID}`;

  // The class page: how much is in, and the way to fill it in.
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto(classURL);
  await expect(page.getByTestId("records-line")).toHaveText("Days present: 0 of 2 · comments: 0 of 2 · ratings: 0 of 2");
  await page.getByRole("link", { name: "Fill in for the class" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Comments, attendance and ratings" })).toBeVisible();
  await expect(page.getByTestId("record-row")).toHaveCount(2);
  await expect(page.getByTestId("record-row").nth(0)).toContainText("Ada Obi");

  // The whole class at once: days present over days open is stopped.
  await page.getByTestId("record-open").fill("62");
  await page.getByLabel("Ada Obi: days present").fill("61");
  await page.getByLabel("Ada Obi: class teacher's comment").fill("A brilliant term. Keep reaching higher.");
  await page.getByLabel("Ada Obi: Punctuality").selectOption("5");
  await page.getByLabel("Ada Obi: Neatness").selectOption("4");
  await page.getByLabel("Bayo Ade: days present").fill("63");
  await expect(page.getByRole("alert").filter({ hasText: "Bayo Ade: Only 62 days open" })).toBeVisible();
  await expect(page.getByTestId("records-save")).toBeDisabled();
  await page.getByLabel("Bayo Ade: days present").fill("47");
  await expect(page.getByTestId("record-row").nth(1)).toContainText("missed 15 days");
  await expect(page.getByTestId("records-save")).toHaveText("Save 3 changes");
  await page.screenshot({ path: "test-results/records-class-light-1280.png", fullPage: true });
  const v = await axe(page);
  expect(v, describe("records class (light)", v)).toEqual([]);
  await page.getByTestId("records-save").click();
  await expect(page.getByTestId("records-save")).toHaveText("Saved");
  await page.reload();
  await expect(page.getByLabel("Ada Obi: class teacher's comment")).toHaveValue("A brilliant term. Keep reaching higher.");
  await expect(page.getByLabel("Bayo Ade: days present")).toHaveValue("47");
  await expect(page.getByTestId("record-open")).toHaveValue("62");

  // One student from their page, then on to the next.
  await page.goto(classURL);
  await expect(page.getByTestId("records-line")).toHaveText("Days present: 2 of 2 · comments: 1 of 2 · ratings: 1 of 2");
  await page.getByTestId("results-student").filter({ hasText: "Ada Obi" }).click();
  await expect(page.getByTestId("student-days")).toHaveText("61 of 62 days open");
  await expect(page.getByTestId("student-ratings")).toHaveText("Punctuality 5 · Neatness 4");
  await page.getByTestId("record-change").click();
  const box = page.getByRole("dialog");
  await expect(box.getByTestId("record-comment")).toHaveValue("A brilliant term. Keep reaching higher.");
  await expect(box.getByRole("group", { name: "Punctuality" }).getByRole("button", { name: "5" })).toHaveAttribute("aria-pressed", "true");
  await box.getByRole("button", { name: "Save and go to Bayo Ade" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bayo Ade" })).toBeVisible();
  await expect(box).toBeVisible();
  await expect(box.getByTestId("record-days")).toHaveValue("47");
  await box.getByTestId("record-comment").fill("Can do better with more focus in class.");
  await box.getByRole("group", { name: "Neatness" }).getByRole("button", { name: "3" }).click();
  await page.screenshot({ path: "test-results/records-student-light-1280.png", fullPage: true });
  const vm = await axe(page);
  expect(vm, describe("records student modal (light)", vm)).toEqual([]);
  await box.getByTestId("record-save").click();
  await expect(box).toHaveCount(0);
  await expect(page.getByTestId("student-comment")).toContainText("Can do better with more focus in class.");
  await expect(page.getByTestId("student-ratings")).toHaveText("Neatness 3");

  // On a phone, one student at a time, starting with the first not done.
  await page.setViewportSize({ width: 390, height: 900 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await page.goto(`${classURL}/records`);
  await expect(page.getByRole("heading", { level: 2, name: "Bayo Ade" })).toBeVisible();
  await expect(page.getByTestId("record-done")).toHaveText("First term 2026/2027 · 1 of 2 done");
  await page.getByRole("group", { name: "Bayo Ade: Punctuality" }).getByRole("button", { name: "4" }).click();
  await expect(page.getByText("Done", { exact: true })).toBeVisible();
  await page.screenshot({ path: "test-results/records-class-dark-390.png", fullPage: true });
  const vp = await axe(page);
  expect(vp, describe("records phone (dark)", vp)).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await page.getByTestId("record-next").click();
  await expect(page.getByTestId("record-next")).toHaveText("Saved");
  await page.getByTestId("record-prev").click();
  await expect(page.getByRole("heading", { level: 2, name: "Ada Obi" })).toBeVisible();
  await expect(page.getByTestId("record-next")).toContainText("Save, next: Bayo ›");
  await page.goto(classURL);
  await expect(page.getByTestId("records-line")).toHaveText("Days present: 2 of 2 · comments: 2 of 2 · ratings: 2 of 2");
  await page.screenshot({ path: "test-results/records-strip-dark-390.png", fullPage: true });
});

// Results, step R5 (docs/spec/school-results.md 8): the head checks what
// stands out, types the head's comments and approves; one who brought the
// scores in does not approve while another approver exists; an approved
// class is sent back with why, approved again and published; after that a
// score changes only by a correction a second person approves.
test("a class's results are checked, approved, published and corrected by a second person", async ({ page, browser }) => {
  test.setTimeout(240_000);
  const email = `owner-${Date.now()}@checkschool.test`;
  const r = await page.request.post("/v1/signup", { ...h, data: { tenant: "Bello Check Academy", email, name: "Owner", password: PASSWORD } });
  expect(r.status(), await r.text()).toBe(201);
  expect((await page.request.put("/v1/settings/schools", { ...h, data: { enabled: true } })).ok()).toBeTruthy();
  const cl = await page.request.post("/v1/schools/classes", { ...h, data: { name: "JSS 1", arm: "R", order: 7 } });
  const classID = ((await cl.json()) as { id: string }).id;
  const plan = await page.request.post("/v1/schools/students/import", { ...h, data: { csv: STUDENTS } });
  expect((await page.request.post("/v1/schools/students/import", { ...h, data: { csv: STUDENTS, confirm: ((await plan.json()) as { hash: string }).hash } })).ok()).toBeTruthy();
  const sess = await page.request.post("/v1/schools/sessions", { ...h, data: { label: "2026/2027" } });
  const sessionID = ((await sess.json()) as { id: string }).id;
  const term = await page.request.post(`/v1/schools/sessions/${sessionID}/terms`, { ...h, data: { name: "First term", starts_on: "2026-09-14", ends_on: "2026-12-11", fees_due_on: "2026-09-07" } });
  const termID = ((await term.json()) as { id: string }).id;
  expect((await page.request.post(`/v1/schools/terms/${termID}/start`, { ...h })).ok()).toBeTruthy();
  const setup = (await (await page.request.get("/v1/schools/results/setup")).json()) as { defaults: Record<string, unknown> };
  expect((await page.request.put("/v1/schools/results/setup", { ...h, data: setup.defaults })).ok()).toBeTruthy();
  const sub = await page.request.post("/v1/schools/results/subjects", { ...h, data: { name: "Mathematics" } });
  const subjectID = ((await sub.json()) as { id: string }).id;
  expect((await page.request.put(`/v1/schools/results/classes/${classID}/subjects?session=${sessionID}`, { ...h, data: { class_teacher_user_id: null, subjects: [{ subject_id: subjectID, teacher_user_id: null }] } })).ok()).toBeTruthy();
  const sheetPath = `/v1/schools/results/terms/${termID}/classes/${classID}/sheets`;
  const sheet = Buffer.from("Admission no.,Name,Mathematics CA1,Mathematics CA2,Mathematics CA3,Mathematics Exam\nRES/001,Ada,8,9,10,60\nRES/002,Bayo,3,4,2,20\n").toString("base64");
  const p = await page.request.post(sheetPath, { ...h, data: { file_name: "jss1r.csv", file: sheet } });
  expect(p.ok(), await p.text()).toBeTruthy();
  expect((await page.request.post(sheetPath, { ...h, data: { file_name: "jss1r.csv", file: sheet, confirm: ((await p.json()) as { hash: string }).hash } })).ok()).toBeTruthy();
  // The head: a second person who approves results (adding a member needs the owner's email confirmed).
  sql(`UPDATE users SET email_verified_at = now() WHERE lower(email) = lower('${email}')`);
  const headEmail = `head-${Date.now()}@checkschool.test`;
  const added = await page.request.post("/v1/members", { ...h, data: { email: headEmail, password: PASSWORD, roles: ["head_teacher"] } });
  expect(added.status(), await added.text()).toBe(201);
  const head = await (await browser.newContext()).newPage();
  expect((await head.request.post("/v1/auth/login", { ...h, data: { email: headEmail, password: PASSWORD } })).ok()).toBeTruthy();
  const classURL = `/schools/results/${termID}/${classID}`;
  for (const x of [page, head]) {
    await x.setViewportSize({ width: 1280, height: 900 });
    await x.emulateMedia({ reducedMotion: "reduce" });
  }

  // The set-up offers the head's comment templates.
  await page.goto("/schools/results/setup");
  await expect(page.getByTestId("comment-template")).toHaveCount(5);
  await expect(page.getByLabel("Template 1 comment")).toHaveValue("An excellent result. Keep it up.");

  // Before approving, a score is changed from the student's page.
  await page.goto(classURL);
  await page.getByTestId("results-student").filter({ hasText: "Bayo Ade" }).click();
  await page.getByTestId("score-change").click();
  const sc = page.getByRole("dialog");
  await sc.getByLabel("Exam (70)").fill("71");
  await sc.getByRole("button", { name: "Save" }).click();
  await expect(sc.getByText("Type each score as a number up to its most marks")).toBeVisible();
  await sc.getByLabel("Exam (70)").fill("25");
  await sc.getByRole("button", { name: "Save" }).click();
  await expect(sc).toHaveCount(0);
  await expect(page.getByTestId("student-subject").first()).toContainText("34");

  // The owner brought the scores in and someone else approves: they may not.
  await page.goto(classURL);
  await expect(page.getByTestId("approve-blocked")).toContainText("You brought in some of these scores");
  await expect(page.getByRole("button", { name: "Approve JSS 1 R" })).toBeDisabled();

  // The head: what stands out, the head's comments, and approving.
  await head.goto(classURL);
  await expect(head.getByTestId("check-lines")).toContainText("Class teacher's comments: 0 of 2");
  await expect(head.getByTestId("check-lines")).toContainText("Head's comments: 0 of 2");
  await head.screenshot({ path: "test-results/check-ready-light-1280.png", fullPage: true });
  const v1 = await axe(head);
  expect(v1, describe("check (light)", v1)).toEqual([]);
  await head.getByRole("link", { name: "Head's comments" }).click();
  await expect(head.getByRole("heading", { level: 1, name: "Head's comments" })).toBeVisible();
  await expect(head.getByTestId("head-row")).toHaveCount(2);
  await expect(head.getByTestId("head-comment").first()).toHaveAttribute("placeholder", "An excellent result. Keep it up.");
  await head.getByLabel("Head's comment for Ada Obi").fill("A star pupil. Keep reaching higher.");
  await head.screenshot({ path: "test-results/head-comments-light-1280.png", fullPage: true });
  const v2 = await axe(head);
  expect(v2, describe("head's comments (light)", v2)).toEqual([]);
  await head.getByRole("button", { name: "Save 1 change" }).click();
  await expect(head.getByText("Head's comments saved")).toBeVisible();
  await expect(head.getByTestId("head-done")).toHaveText("1 typed · 1 from templates");
  await head.goto(classURL);
  await head.getByRole("button", { name: "Approve JSS 1 R" }).click();
  const ap = head.getByRole("dialog");
  await expect(ap).toContainText("1 typed · the other 1 from your templates, or blank");
  await head.screenshot({ path: "test-results/check-approve-light-1280.png" });
  await ap.getByRole("button", { name: "Approve", exact: true }).click();
  await expect(head.getByTestId("approved-card")).toBeVisible();
  await expect(head.getByTestId("results-hero")).toContainText("Approved");
  await head.screenshot({ path: "test-results/check-approved-light-1280.png", fullPage: true });

  // Sent back with why, then approved again.
  await head.getByRole("button", { name: "Send back" }).click();
  const sb = head.getByRole("dialog");
  await sb.getByRole("button", { name: "Send back" }).click();
  await expect(sb.getByText("Say why it goes back")).toBeVisible();
  await sb.getByLabel("Why").fill("The CA2 column was for JSS 2.");
  await sb.getByRole("button", { name: "Send back" }).click();
  await expect(head.getByTestId("sent-back")).toContainText("The CA2 column was for JSS 2.");
  await head.getByRole("button", { name: "Approve JSS 1 R" }).click();
  await head.getByRole("dialog").getByRole("button", { name: "Approve", exact: true }).click();
  await expect(head.getByTestId("approved-card")).toBeVisible();

  // On a phone, in the dark: the approved class, and publishing every approved class from the list.
  await head.setViewportSize({ width: 390, height: 900 });
  await head.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await head.reload();
  await expect(head.getByTestId("approved-card")).toBeVisible();
  await head.screenshot({ path: "test-results/check-approved-dark-390.png", fullPage: true });
  const v3 = await axe(head);
  expect(v3, describe("approved phone (dark)", v3)).toEqual([]);
  expect(await head.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
  await head.goto(`/schools/results?term=${termID}`);
  await expect(head.getByTestId("results-class-line")).toContainText("approved by");
  await head.getByRole("button", { name: "Publish 1 approved class" }).click();
  await head.getByRole("dialog").getByRole("button", { name: "Publish", exact: true }).click();
  await expect(head.getByTestId("results-class-line")).toContainText("published");
  await head.screenshot({ path: "test-results/results-list-dark-390.png", fullPage: true });

  // Published: the owner asks for a correction; the head approves it.
  await page.goto(classURL);
  await page.getByRole("button", { name: "Ask for a correction" }).click();
  const ask = page.getByRole("dialog");
  await ask.getByLabel("Student").selectOption({ label: "Bayo Ade" });
  await ask.getByLabel("Exam (70)").fill("35");
  await ask.getByLabel("Why").fill("Added up wrongly on the script");
  await ask.getByRole("button", { name: "Check the correction" }).click();
  await expect(ask.getByTestId("change-note")).toContainText("Exam 25 → 35 · total 34 → 44");
  await page.screenshot({ path: "test-results/correction-ask-light-1280.png" });
  const v4 = await axe(page);
  expect(v4, describe("ask for a correction (light)", v4)).toEqual([]);
  await ask.getByRole("button", { name: "Ask for this correction" }).click();
  await expect(ask).toHaveCount(0);
  await expect(page.getByTestId("correction")).toHaveAttribute("data-state", "waiting");
  await expect(page.getByTestId("correction").getByRole("button", { name: /Approve/ })).toHaveCount(0);
  await head.setViewportSize({ width: 1280, height: 900 });
  await head.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await head.goto(classURL);
  await expect(head.getByTestId("correction-line")).toContainText("Exam 25 → 35");
  await head.screenshot({ path: "test-results/corrections-light-1280.png", fullPage: true });
  const v5 = await axe(head);
  expect(v5, describe("corrections (light)", v5)).toEqual([]);
  // What it does is said before it is done.
  await head.getByTestId("correction").getByRole("button", { name: /^Approve/ }).click();
  await expect(head.getByTestId("correction-effect")).toContainText("1 new report card is made");
  await head.getByTestId("approve-correction").click();
  await expect(head.getByTestId("correction")).toHaveAttribute("data-state", "approved");
  await head.getByTestId("results-student").filter({ hasText: "Bayo Ade" }).click();
  await expect(head.getByTestId("student-subject").first()).toContainText("44");
  await expect(head.getByTestId("student-head")).toHaveText("A weak result. Work harder; we will help.");
});

function sql(text: string): string {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  return execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1"), "-v", "ON_ERROR_STOP=1", "-tAqc", text], { encoding: "utf8" }).trim();
}
