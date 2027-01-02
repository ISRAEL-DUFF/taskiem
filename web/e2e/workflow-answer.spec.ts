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

async function publish(page: Page, definition: { name: string; [k: string]: unknown }): Promise<string> {
  const r = await page.request.post("/v1/workflows", { headers: H, data: { name: definition.name, definition } });
  expect(r.ok(), `${r.status()} ${await r.text()}`).toBeTruthy();
  const id = String(((await r.json()) as { id: string }).id);
  const pub = await page.request.post(`/v1/workflows/${id}/versions/1/publish`, { headers: H });
  expect(pub.ok(), await pub.text()).toBeTruthy();
  return id;
}

/** Another tool of theirs, which a button may open. */
const fitting = (tag: string) => ({
  schema: "wd/v1",
  id: `wf_fit${tag}`,
  version: 1,
  name: `Book a fitting ${tag}`,
  trigger: { type: "manual" },
  inputs: { schema: { type: "object", required: ["ref"], properties: { ref: { type: "string", title: "Order number", maxLength: 20 } } } },
  outputs: [{ name: "ref", type: "string", title: "Ref", description: "The order", value: "=steps.look.output.ref", public: true }],
  tool: { name: `Book ${tag}`, command: `fit-${tag}`, about: "Pick a day", for: "customers", answer: { type: "text", text: "=outputs.ref" } },
  steps: [{ id: "look", type: "transform", config: { output: { ref: "=trigger.body.ref" } } }],
});

async function tool(page: Page, tag: string, who: "customers" | "members" = "customers"): Promise<string> {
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
        tool: { name: "My order", command: `my-order-${tag}`, about: "See where your order has reached", for: who, answer: { type: "text", text: "=outputs.item" } },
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

for (const [width, scheme] of [[1440, "dark"], [390, "light"], [360, "dark"]] as const)
  test(`a photo, buttons and a longer page, ${width} px, ${scheme}`, async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width, height: 900 });
    await page.addInitScript((t) => localStorage.setItem("taskiem-theme", t), scheme);
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await signIn(page);
    const tag = `m${width}${Math.random().toString(36).slice(2, 6)}`;
    await publish(page, fitting(tag));
    const id = await tool(page, tag);
    await page.goto(`/workflows/${id}?tab=settings`);
    const box = page.getByTestId("use-from-chat");
    const see = box.getByRole("complementary", { name: "What they see" });
    const card = see.getByRole("article");
    const thing = (name: string) => box.getByRole("region", { name });
    const shot = async (name: string) => {
      const dir = process.env.SHOTS;
      if (dir) await box.screenshot({ path: `${dir}/${name}-${width}-${scheme}.png` });
    };
    await box.getByTestId("tool-says-back").getByRole("radio", { name: /^A card/ }).check();
    await box.getByLabel("Its title", { exact: true }).selectOption({ label: "What is being made" });

    // A photo: where it goes, before there is one.
    await box.getByRole("button", { name: "Add a photo" }).click();
    await expect(see).toContainText("Pick its photo.");
    await thing("A photo").getByLabel("Which picture?").selectOption({ label: "Stage" });
    await expect(see).toContainText("Say what the photo shows.");
    await thing("A photo").getByLabel("What it shows", { exact: true }).selectOption({ label: "Words I type" });
    await thing("A photo").getByLabel("What it shows: the words").fill("The cloth");
    await expect(card).toContainText("Your photo goes here");
    await shot("photo");

    // Buttons: one that calls, and one that opens another tool, filled in.
    await box.getByRole("button", { name: "Add buttons" }).click();
    const buttons = thing("Buttons");
    await buttons.getByLabel("What it says").fill("Call us");
    await expect(see).toContainText("Write the number “Call us” calls.");
    await buttons.getByLabel("The number").fill("0803 123 4567");
    await expect(card.getByRole("button", { name: /Call us/ }).or(card.getByRole("link", { name: /Call us/ }))).toBeVisible();
    await buttons.getByRole("button", { name: "Add a button" }).click();
    await buttons.getByLabel("What it says").fill("Book a fitting");
    await buttons.getByLabel("What it does").selectOption({ label: "Opens another tool" });
    await buttons.getByLabel("Which one?").selectOption({ label: `Book ${tag}` });
    await buttons.getByLabel("Order number").selectOption({ label: "What is being made" });
    await expect(card).toContainText("Book a fitting");
    // A card for a friend, with what they can press.
    await buttons.getByRole("button", { name: "Add a button" }).click();
    await buttons.getByLabel("What it does").first().selectOption({ label: "Shares a card with a friend" });
    await expect(card).toContainText("Show a friend");
    await shot("buttons");
    const bad = await axe(page);
    expect(bad).toEqual([]);

    // A longer page, seen as it opens.
    await box.getByRole("button", { name: "Add a longer page" }).click();
    const longer = thing("A longer page");
    await expect(see).toContainText("Add a part to the longer page.");
    await longer.getByLabel("Add a part").selectOption({ label: "Steps" });
    await expect(see).toContainText("Part 1 of the longer page: write each step, in order.");
    await longer.getByLabel("Step 1", { exact: true }).fill("Cutting");
    await longer.getByLabel("Which one is it at now?", { exact: true }).selectOption({ label: "Stage" });
    await longer.getByLabel("Add a part").selectOption({ label: "A sentence" });
    await longer.getByRole("button", { name: "Move part 2 up" }).click();
    await expect(longer.getByRole("button", { name: "Move part 1 up" })).toBeDisabled();
    await expect(card.getByRole("button", { name: "Open", exact: true })).toBeVisible();
    await see.getByRole("button", { name: "Opened" }).click();
    await expect(see.getByLabel("The longer page")).toContainText("Cutting");
    await shot("longer");
    expect(await axe(page)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);

    await box.getByRole("button", { name: "Remove a photo" }).click();
    await page.getByRole("button", { name: /^Save/ }).first().click();
    await expect
      .poll(async () => {
        const w = (await (await page.request.get(`/v1/workflows/${id}/versions/2`)).json()) as { definition?: { tool: { answer: { photo?: unknown; buttons: unknown[]; full: { sections: { type: string }[] } } } } };
        const a = w.definition?.tool.answer;
        return a && { photo: a.photo, buttons: a.buttons.slice(0, 2), parts: a.full.sections.map((x) => x.type) };
      })
      .toEqual({
        buttons: [
          { label: "Call us", call: "0803 123 4567" },
          { label: "Book a fitting", tool: `fit-${tag}`, inputs: { ref: "=outputs.item" } },
        ],
        parts: ["text", "steps"],
      });
  });

test("a picture chosen now, or its address on their website", async ({ page }) => {
  await signIn(page);
  const id = await tool(page, `p${Math.random().toString(36).slice(2, 6)}`);
  // The test server keeps no photos and has no website proved: both are
  // answered here, and by the real code in TestAnswerPreviewParts.
  const url = "https://media.e2e.example/agbada.png";
  const png = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==", "base64");
  let sent = "";
  let go = () => {};
  const slow = new Promise<void>((done) => (go = done));
  await page.route(/\/answer-photo/, async (r) => {
    if (r.request().method() === "GET") return r.fulfill({ contentType: "image/png", body: png });
    sent = r.request().headers()["content-type"] ?? "";
    await slow;
    return r.fulfill({ status: 201, json: { url } });
  });
  await page.route(/\/answer-preview/, async (r) => {
    const res = await r.fetch();
    return r.fulfill({ response: res, json: { ...((await res.json()) as object), sites: ["ada.example"] } });
  });
  await page.goto(`/workflows/${id}?tab=settings`);
  const box = page.getByTestId("use-from-chat");
  await box.getByTestId("tool-says-back").getByRole("radio", { name: /^A card/ }).check();
  await box.getByLabel("Its title", { exact: true }).selectOption({ label: "What is being made" });
  await box.getByRole("button", { name: "Add a photo" }).click();
  const photo = box.getByRole("region", { name: "A photo" });
  await photo.getByLabel("Which picture?").selectOption({ label: "One I choose now" });

  // Its address, typed a letter at a time: the box stays.
  const address = photo.getByLabel("Or its address on your website");
  await address.pressSequentially("https://ada.example/agbada.png");
  await expect(address).toHaveValue("https://ada.example/agbada.png");
  await address.fill("");

  await photo.getByLabel("A picture", { exact: true }).setInputFiles({ name: "agbada.png", mimeType: "image/png", buffer: png });
  // What is changed while it is on its way stays changed.
  await expect.poll(() => sent).toMatch(/image\/png|multipart/);
  await photo.getByLabel("What it shows", { exact: true }).selectOption({ label: "Words I type" });
  await photo.getByLabel("What it shows: the words").fill("A navy blue agbada");
  await box.getByLabel("Its title", { exact: true }).selectOption({ label: "Stage" });
  go();
  await expect(photo.getByRole("button", { name: "Change it" })).toBeVisible();
  await expect(photo.locator("img")).toBeVisible();
  await expect(photo.getByLabel("What it shows: the words")).toHaveValue("A navy blue agbada");
  await expect(box.getByLabel("Its title", { exact: true })).toHaveValue("stage");
  await page.getByRole("button", { name: /^Save/ }).first().click();
  await expect
    .poll(async () => ((await (await page.request.get(`/v1/workflows/${id}/versions/2`)).json()) as { definition?: { tool: { answer: { photo?: unknown } } } }).definition?.tool.answer.photo)
    .toEqual({ value: url, words: "A navy blue agbada" });
});

test("a tool for the business's own people has all of it too, but nothing to share", async ({ page }) => {
  await signIn(page);
  const tag = `m${Math.random().toString(36).slice(2, 6)}`;
  const id = await tool(page, tag, "members");
  const other = fitting(tag);
  await publish(page, { ...other, tool: { ...other.tool, for: "members" } });
  await page.goto(`/workflows/${id}?tab=settings`);
  const box = page.getByTestId("use-from-chat");
  const see = box.getByLabel("The answer", { exact: true });

  // The word for where each one is beside the name, as the chat shows it
  // (made up, until it has run).
  await box.getByTestId("tool-says-back").getByRole("radio", { name: /^People/ }).check();
  await box.getByLabel("What they have done", { exact: true }).fill("status");
  await expect(see).toContainText("Ada ObiDone");

  // A figure of money is money from the first.
  await box.getByTestId("tool-says-back").getByRole("radio", { name: /^Home/ }).check();
  const home = box.getByTestId("tool-home");
  for (let n = await home.getByRole("button", { name: /^Remove figure/ }).count(); n > 0; n--) await home.getByRole("button", { name: /^Remove figure/ }).first().click();
  await home.getByRole("button", { name: "Add a figure" }).click();
  await home.getByLabel("Figure 1: its value").selectOption({ label: "Paid so far" });
  await expect(see).toContainText("₦");

  await box.getByRole("button", { name: "Add buttons" }).click();
  const buttons = box.getByRole("region", { name: "Buttons" });
  await buttons.getByLabel("What it says").fill("Book it");
  await expect(buttons.getByLabel("What it does").locator("option")).toHaveText(["Calls a number", "Opens a page on my website", "Opens another tool"]);
  await buttons.getByLabel("What it does").selectOption({ label: "Opens another tool" });
  await buttons.getByLabel("Which one?").selectOption({ label: `Book ${tag}` });
  await expect(see).toContainText("Book it");
  await expect(box.getByRole("button", { name: "Add a longer page" })).toBeVisible();
  await page.getByRole("button", { name: /^Save/ }).first().click();
  await expect
    .poll(async () => ((await (await page.request.get(`/v1/workflows/${id}/versions/2`)).json()) as { definition?: { tool: { answer: unknown } } }).definition?.tool.answer)
    .toMatchObject({ type: "home", tiles: [{ amount: "=outputs.paid_kobo" }], buttons: [{ label: "Book it", tool: `fit-${tag}` }] });
});
