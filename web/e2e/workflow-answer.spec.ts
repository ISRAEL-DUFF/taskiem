import { expect, test, type Page } from "@playwright/test";
import { axe } from "./a11y";

// "What should it say back?" (docs/spec/workflow-app-screens.md §4): a
// business picks the screen its customers see and what fills it, and sees
// it as they will, from made-up values and then from its last run.

// axe is put into the page, which its own rules would refuse.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };

async function signIn(page: Page) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
}

const given = (name: string, type: string, title: string, more: object = {}) => ({ name, type, title, description: title, value: `=steps.look.output.${name}`, ...more });

async function tool(page: Page, tag: string): Promise<string> {
  const r = await page.request.post("/v1/workflows", {
    headers: H,
    data: {
      name: `My order ${tag}`,
      definition: {
        schema: "wd/v1",
        id: `wf_order${tag}`,
        version: 1,
        name: `My order ${tag}`,
        trigger: { type: "manual" },
        inputs: { schema: { type: "object", properties: {} } },
        outputs: [
          given("item", "string", "What is being made", { public: true }),
          given("stage", "string", "Stage"),
          given("members", "list", "Members"),
          given("paid_kobo", "integer", "Paid so far", { public: true }),
          given("total_kobo", "integer", "To pay", { public: true }),
        ],
        tool: { name: "My order", command: `my-order-${tag}`, about: "See where your order has reached", for: "customers", answer: { type: "text", text: "=outputs.item" } },
        steps: [
          {
            id: "look",
            type: "transform",
            config: {
              output: {
                item: "Agbada, navy blue",
                stage: "Cutting",
                paid_kobo: 6000000,
                total_kobo: 10000000,
                members: [
                  { name: "Ada Obi", status: "Paid", collects: false },
                  { name: "Bola Ade", status: "Owing", collects: true },
                ],
              },
            },
          },
        ],
      },
    },
  });
  expect(r.ok(), `${r.status()} ${await r.text()}`).toBeTruthy();
  const id = String(((await r.json()) as { id: string }).id);
  const pub = await page.request.post(`/v1/workflows/${id}/versions/1/publish`, { headers: H });
  expect(pub.ok(), await pub.text()).toBeTruthy();
  return id;
}

for (const [width, scheme] of [[1440, "light"], [390, "dark"], [360, "light"]] as const)
  test(`picking what customers see, ${width} px, ${scheme}`, async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width, height: 900 });
    await page.addInitScript((t) => localStorage.setItem("taskiem-theme", t), scheme);
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await signIn(page);
    const tag = `${scheme[0]}${width}${Math.random().toString(36).slice(2, 6)}`;
    const id = await tool(page, tag);
    await page.goto(`/workflows/${id}?tab=settings`);
    const box = page.getByTestId("use-from-chat");
    const see = box.getByRole("complementary", { name: "What they see" });
    const kind = (name: string) => box.getByTestId("tool-says-back").getByRole("radio", { name: new RegExp(`^${name}`) });
    const shot = async (name: string) => {
      const dir = process.env.SHOTS;
      if (dir) await box.screenshot({ path: `${dir}/${name}-${width}-${scheme}.png` });
    };
    await expect(see).toContainText("What customers see");
    await expect(see).toContainText("With made-up values");

    // Steps: what is missing is said, and nothing is filled in by itself
    // that customers were not to see.
    await kind("Steps").check();
    await expect(see).toContainText("Write each step, in order.");
    await expect(see).toContainText("Pick the result that says which step it is at now.");
    await box.getByLabel("Step 1", { exact: true }).fill("Measured");
    for (const [i, word] of ["Cutting", "Ready to collect"].entries()) {
      await box.getByRole("button", { name: "Add a step" }).click();
      await box.getByLabel(`Step ${i + 2}`, { exact: true }).fill(word);
    }
    await box.getByLabel("Which one is it at now?", { exact: true }).selectOption({ label: "Stage" });
    await expect(see.getByRole("article")).toContainText("Ready to collect");
    await shot("steps-made-up");

    // Run once: the same card, from that run.
    const run = await page.request.post(`/v1/workflows/${id}/runs`, { headers: H, data: { input: {} } });
    const started = (await run.json()) as { run_id: string };
    await expect.poll(async () => ((await (await page.request.get(`/v1/runs/${started.run_id}`)).json()) as { run: { status: string } }).run.status, { timeout: 30_000 }).toBe("completed");
    await box.getByLabel("Step 3", { exact: true }).fill("Ready");
    await expect(see).toContainText("From its last run");
    await expect(see.getByRole("article")).toContainText("Agbada, navy blue");
    await shot("steps");

    // A word that is not one of the steps: a plain card, and why.
    await box.getByLabel("Step 2", { exact: true }).fill("Sewing");
    await expect(see).toContainText("Shown as a plain card: where it is now is “Cutting”, which is not one of the steps.");
    await shot("plain");

    // People: their own words, matched to what is drawn.
    await kind("People").check();
    await expect(see).toContainText("Pick the list of people.");
    await box.getByLabel("The list", { exact: true }).selectOption({ label: "Members" });
    await box.getByLabel("What they have done", { exact: true }).fill("status");
    await box.getByLabel("Whose turn it is").fill("collects");
    await expect(box).toContainText("Your last run also said “Paid”, “Owing”.");
    await box.getByRole("button", { name: "Add a word" }).click();
    await box.getByLabel("What Paid means").selectOption({ label: "Done" });
    await box.getByRole("button", { name: "Add a word" }).click();
    await box.getByLabel("What Owing means").selectOption({ label: "Late" });
    await expect(see.getByRole("article")).toContainText("BA");
    await expect(see).not.toContainText("plain card");
    await shot("people");

    await kind("Progress").check();
    await expect(see.getByRole("article")).toContainText("₦60,000");
    await shot("progress");
    await kind("Home").check();
    await expect(see.getByRole("article")).toContainText("Agbada, navy blue");
    await expect(see.getByRole("article")).not.toContainText("Cutting");
    await shot("home");

    // Words of their own: the box stays while it is empty.
    await kind("A card").check();
    await box.getByLabel("Its title", { exact: true }).selectOption({ label: "Words I type" });
    const own = box.getByLabel("Its title: the words");
    await expect(own).toHaveValue("");
    await own.fill("Your agbada");
    await expect(see.getByRole("article")).toContainText("Your agbada");
    await own.fill("");
    await expect(own).toHaveValue("");
    await own.fill("Your order");
    await expect(see.getByRole("article")).toContainText("Your order");

    const bad = await axe(page);
    expect(bad).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

    // What was picked is what is kept, and only it is theirs to see.
    await kind("Steps").check();
    await box.getByLabel("Step 1", { exact: true }).fill("Cutting");
    await box.getByLabel("Which one is it at now?", { exact: true }).selectOption({ label: "Stage" });
    await page.getByRole("button", { name: /^Save/ }).first().click();
    await expect
      .poll(async () => {
        const w = (await (await page.request.get(`/v1/workflows/${id}/versions/2`)).json()) as { definition?: { tool: { answer: unknown }; outputs: { name: string; public?: boolean }[] } };
        return w.definition && { answer: w.definition.tool.answer, members: !!w.definition.outputs.find((o) => o.name === "stage")?.public };
      })
      .toEqual({ answer: { type: "steps", title: "=outputs.item", stages: ["Cutting"], now: "=outputs.stage" }, members: true });
  });
