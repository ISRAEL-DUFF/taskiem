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
  await expect(page.getByTestId("plan-absent")).toContainText("1 student has a blank Mathematics score");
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
