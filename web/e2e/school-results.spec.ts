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
