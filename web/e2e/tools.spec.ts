import { expect, test, type Page } from "@playwright/test";
import { axe } from "./a11y";
import { addStep, doneWithStep, newWorkflow } from "./builder";
import { confirmEmail } from "./confirm";

// Your tools (made tools M1, decision 0073): an owner makes a workflow
// started by hand a tool in the builder (Use it from chat), publishes it,
// finds it under Your tools in the chat's tools and by "/", runs it and
// sees its answer; made to always ask, it asks yes first.

// axe is injected into the page, which the Content Security Policy would refuse.
test.use({ bypassCSP: true });

const H = { headers: { "X-Taskiem-Request": "1" } };

async function signIn(page: Page) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
}

// What a workflow started by hand asks for is set under "When it runs", by
// picking, and is what its sheet in the chat then asks.
test("an owner says what a workflow asks for, and its tool asks it", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  await page.goto("/workflows");
  await newWorkflow(page, "Fuel bought");
  await page.getByRole("tab", { name: "Settings" }).click();
  const asks = page.getByTestId("start-asks");
  await expect(asks).toContainText("No questions yet");
  await asks.getByRole("button", { name: "+ Add a question" }).click();
  await asks.getByLabel("Question", { exact: true }).fill("What for");
  await asks.getByRole("checkbox", { name: "Required" }).check();
  await asks.getByRole("button", { name: "+ Add a question" }).click();
  await asks.getByLabel("Question", { exact: true }).fill("Amount");
  await asks.getByLabel("What kind of answer").selectOption({ label: "Money (naira)" });
  expect(await axe(page)).toEqual([]);
  await expect(page.getByTestId("use-from-chat")).toContainText("by a word, like /my-expense");

  // A step can use an answer, and the workflow asks for both when started.
  await page.getByRole("tab", { name: "Build" }).click();
  await addStep(page, "approval", /Ask for approval/);
  await expect(page.getByTestId("step-window").getByLabel("What came in")).toContainText("What for");
  await expect(page.getByTestId("step-window").getByLabel("What came in")).toContainText("Amount");
  await doneWithStep(page);
  await page.getByRole("tab", { name: "Settings" }).click();
  const card = page.getByTestId("use-from-chat");
  await card.getByRole("switch", { name: "Use it from chat" }).check();
  await card.getByLabel("What it is for").fill("Record fuel bought");
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText(/is published; new runs use it/)).toBeVisible();

  await page.goto("/tools/fuel-bought");
  const sheet = page.getByTestId("made-tool-sheet");
  await sheet.getByLabel("What for").fill("Diesel");
  await sheet.getByLabel("Amount").fill("4500");
  // In the order they were set.
  const [first, second] = [await sheet.getByLabel("What for").boundingBox(), await sheet.getByLabel("Amount").boundingBox()];
  expect((first?.y ?? 0) < (second?.y ?? 0)).toBe(true);
  await sheet.getByRole("button", { name: "Next" }).click();
  await expect(sheet.getByLabel("What will run")).toContainText("Diesel");
});

/** A draft workflow started by hand that gives back what it was told. */
async function draft(page: Page, name: string): Promise<string> {
  const definition = {
    schema: "wd/v1",
    id: `wf_${name.replace(/[^A-Za-z]+/g, "")}`,
    version: 1,
    name,
    trigger: { type: "manual" },
    inputs: {
      schema: {
        type: "object",
        required: ["what"],
        properties: {
          what: { type: "string", title: "What for" },
          amount: { type: "integer", title: "Amount" },
        },
      },
    },
    steps: [{ id: "note", type: "transform", config: { output: { said: "=trigger.body.what" } } }],
    outputs: [{ name: "what", type: "string", title: "What for", description: "What it was for", value: "=steps.note.output.said" }],
  };
  const r = await page.request.post("/v1/workflows", { ...H, data: { name, definition } });
  expect(r.ok(), await r.text()).toBeTruthy();
  return ((await r.json()) as { id: string }).id;
}

test("an owner makes a workflow a tool, uses it from chat, and makes it ask first", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  const id = await draft(page, "Petty cash note");

  // Use it from chat, in the builder's Settings.
  await page.goto(`/workflows/${id}`);
  await page.getByRole("tab", { name: "Settings" }).click();
  const card = page.getByTestId("use-from-chat");
  await card.getByRole("switch", { name: "Use it from chat" }).check();
  await expect(card.getByLabel("Its name")).toHaveValue("Petty cash note");
  await expect(card.getByLabel("The word to call it by")).toHaveValue("petty-cash-note");
  await expect(card).toContainText("Typed as /petty-cash-note");
  await card.getByLabel("What it is for").fill("Note what money went on");
  // A sentence, picked from what it gives back: words, then the value.
  await expect(card.getByRole("radio", { name: /A sentence/ })).toBeChecked();
  await card.getByLabel("Words, part 1").fill("Noted: ");
  await expect(card.getByLabel("Value, part 2")).toHaveValue("what");
  // As they will see it, with values made up until it has run.
  await expect(card.getByLabel("The answer", { exact: true })).toContainText("Noted: ");
  expect(await axe(page)).toEqual([]);
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(page.getByText(/is published; new runs use it/)).toBeVisible();
  await expect(card.getByTestId("tool-care")).toContainText("Answers at once");

  // Your tools in the Taskiem chat: "/" and the start of its name.
  await page.goto("/chat?with=taskiem");
  const box = page.getByLabel("Message to Taskiem");
  await box.fill("/petty");
  const panel = page.getByTestId("tools-panel");
  await expect(panel.getByTestId("your-tools")).toHaveText("Your tools");
  await panel.getByRole("button", { name: /Petty cash note/ }).click();
  const sheet = page.getByTestId("made-tool-sheet");
  await expect(sheet.getByRole("heading", { name: "Petty cash note" })).toBeVisible();
  await sheet.getByLabel("What for").fill("Diesel");
  await sheet.getByLabel("Amount").fill("4500");
  expect(await axe(page)).toEqual([]);
  await sheet.getByRole("button", { name: "Go" }).click();
  // It only reads: started at once, with what it read, then its answer.
  await expect(sheet.getByLabel("What was read")).toContainText("Diesel");
  await expect(sheet.getByTestId("tool-answer")).toHaveText(/Noted: Diesel/, { timeout: 30_000 });
  await expect(sheet.getByTestId("tool-answer")).toHaveAttribute("data-status", "completed");
  expect(await axe(page)).toEqual([]);
  await sheet.getByRole("button", { name: "Close" }).click();

  // The owner makes it always ask, on its page: then it asks yes first.
  await page.goto("/tools/petty-cash-note");
  const pageSheet = page.getByTestId("made-tool-sheet");
  await expect(pageSheet).toBeVisible();
  await pageSheet.getByRole("button", { name: "Close" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Petty cash note" })).toBeVisible();
  await page.getByRole("switch", { name: "Always ask before it runs" }).check();
  await expect(page.getByText("It asks yes before it runs")).toBeVisible();
  await expect(page.getByTestId("tool-page")).toContainText("Asks yes first");
  await page.getByRole("button", { name: "Use Petty cash note" }).click();
  await pageSheet.getByLabel("What for").fill("Fuel");
  await pageSheet.getByRole("button", { name: "Next" }).click();
  await expect(pageSheet.getByLabel("What will run")).toContainText("Fuel");
  await expect(pageSheet).toContainText("Check what will run, then say yes.");
  expect(await axe(page)).toEqual([]);
  await pageSheet.getByRole("button", { name: "Yes", exact: true }).click();
  await expect(pageSheet.getByTestId("tool-answer")).toHaveText(/Noted: Fuel/, { timeout: 30_000 });

  // A taken word is said plainly: another workflow asking for the same one.
  const other = await draft(page, "Another note");
  await page.goto(`/workflows/${other}`);
  await page.getByRole("tab", { name: "Settings" }).click();
  const second = page.getByTestId("use-from-chat");
  await second.getByRole("switch", { name: "Use it from chat" }).check();
  await second.getByLabel("The word to call it by").fill("petty-cash-note");
  // The version the refused publish saved is read back late, after the
  // next words are typed: what was typed stays (it once put the saved
  // draft back over them).
  let release = () => {};
  const held = new Promise<void>((done) => (release = done));
  await page.route(`**/v1/workflows/${other}/versions/2`, async (r) => {
    await held;
    await r.continue();
  });
  await page.getByRole("button", { name: "Publish" }).click();
  // What it is for is needed: said by the field's name, not the shape's.
  await expect(second.getByTestId("tool-problems")).toContainText("Say in a line what it is for");
  // The draft it saved is open before it is changed.
  await expect(page.getByRole("combobox", { name: "Version" })).toHaveValue("2");
  await expect(second.getByLabel("What it is for")).toHaveValue("");
  await second.getByLabel("What it is for").fill("Another note");
  release();
  await page.waitForResponse(`**/v1/workflows/${other}/versions/2`);
  await expect(second.getByLabel("What it is for")).toHaveValue("Another note");
  await page.getByRole("button", { name: "Publish" }).click();
  await expect(second.getByTestId("tool-problems")).toContainText("/petty-cash-note is already used by “Petty cash note”. Choose another word.");
});

/** Publishes a workflow (and so its tool) from its definition. */
async function publish(page: Page, definition: Record<string, unknown>): Promise<string> {
  const r = await page.request.post("/v1/workflows", { ...H, data: { name: definition.name, definition } });
  expect(r.ok(), await r.text()).toBeTruthy();
  const id = ((await r.json()) as { id: string }).id;
  const p = await page.request.post(`/v1/workflows/${id}/versions/1/publish`, H);
  expect(p.ok(), await p.text()).toBeTruthy();
  return id;
}

/** Opens one of the person's tools from the Taskiem chat by its word. */
async function openTool(page: Page, word: string, name: string) {
  await page.goto("/chat?with=taskiem");
  await page.getByLabel("Message to Taskiem").fill(`/${word}`);
  await page.getByTestId("tools-panel").getByRole("button", { name: new RegExp(name) }).click();
  const sheet = page.getByTestId("made-tool-sheet");
  await expect(sheet.getByRole("heading", { name })).toBeVisible();
  return sheet;
}

// Buttons (made tools M2): "Open tickets" lists, each row's Assign to me
// is pressed by its token and opens the assign tool filled in; the run it
// starts spends it, and the next person is told who took it.
test("a list's Assign to me opens its tool filled in, once: the next person is told who took it", async ({ page, browser }) => {
  test.setTimeout(120_000);
  await signIn(page);
  await publish(page, {
    schema: "wd/v1", id: "wf_assignTicket", version: 1, name: "Assign a ticket", trigger: { type: "manual" },
    inputs: { schema: { type: "object", required: ["ref"], properties: { ref: { type: "string", title: "Ticket" } } } },
    outputs: [{ name: "ref", type: "string", title: "Ticket", description: "The ticket", value: "=steps.take.output.ref" }],
    tool: { name: "Assign a ticket", command: "assign-ticket", about: "Take a ticket", answer: { type: "text", text: "='Yours: ' + outputs.ref" } },
    steps: [{ id: "take", type: "transform", config: { output: { ref: "=trigger.body.ref" } } }],
  });
  await publish(page, {
    schema: "wd/v1", id: "wf_openTickets", version: 1, name: "Open tickets", trigger: { type: "manual" },
    inputs: { schema: { type: "object", properties: {} } },
    outputs: [{ name: "tickets", type: "list", title: "Tickets", description: "Open ones", value: "=steps.find.output.tickets" }],
    tool: {
      name: "Open tickets", command: "open-tickets", about: "The open tickets",
      answer: {
        type: "list", from: "tickets", title: "Open tickets", item: { title: "=item.title", sub: "=item.ref" },
        actions: [{ label: "Assign to me", tool: "assign-ticket", inputs: { ref: "=item.ref" }, once: true }],
      },
    },
    steps: [{ id: "find", type: "transform", config: { output: { tickets: [{ ref: "T-1", title: "Printer jam" }, { ref: "T-2", title: "No Wi-Fi" }] } } }],
  });
  const add = await page.request.post("/v1/members", { ...H, data: { email: "tools-bo@e2e.test", password: "correct horse battery", roles: ["operator"] } });
  expect(add.ok(), await add.text()).toBeTruthy();
  confirmEmail("tools-bo@e2e.test");

  // The owner lists the tickets and takes No Wi-Fi.
  let sheet = await openTool(page, "open-tickets", "Open tickets");
  const listed = page.waitForResponse((r) => /\/v1\/runs\/[^/]+\/answer\?/.test(r.url()) && r.ok());
  await sheet.getByRole("button", { name: "Go" }).click();
  await expect(sheet.getByTestId("tool-answer")).toContainText("No Wi-Fi", { timeout: 30_000 });
  const run = /\/v1\/runs\/([^/]+)\/answer\?/.exec((await listed).url())?.[1] ?? "";
  await sheet.getByRole("button", { name: "See all" }).click();
  const pressed = page.waitForRequest((q) => q.url().includes("/v1/tools/buttons/") && q.method() === "POST");
  await sheet.getByRole("button", { name: /^Assign to me\s*: No Wi-Fi$/ }).click();
  const token = (await pressed).url().split("/v1/tools/buttons/")[1] ?? "";
  // The assign tool, filled in from the row.
  await expect(sheet.getByRole("heading", { name: "Assign a ticket" })).toBeVisible();
  await expect(sheet.getByLabel("Ticket", { exact: true })).toHaveValue("T-2");
  const started = page.waitForRequest((q) => q.url().endsWith("/v1/tools/assign-ticket/start"));
  await sheet.getByRole("button", { name: "Go" }).click();
  expect((await started).postDataJSON()).toMatchObject({ input: { ref: "T-2" }, button: token });
  await expect(sheet.getByTestId("tool-answer")).toHaveText(/Yours: T-2/, { timeout: 30_000 });
  await sheet.getByRole("button", { name: "Close" }).click();

  // Bo sees the same list (as one shared with the team would show it) and
  // presses the same row: already done, by the owner, and greyed.
  const ctx = await browser.newContext();
  const bo = await ctx.newPage();
  await bo.goto("/login?with=email");
  await bo.getByLabel("Email").fill("tools-bo@e2e.test");
  await bo.getByLabel("Password").fill("correct horse battery");
  await bo.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(bo.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
  await bo.route(/\/v1\/runs\/[^/]+\/answer\?/, async (route) =>
    route.fulfill({ response: await route.fetch({ url: route.request().url().replace(/runs\/[^/]+\/answer(?=\?)/, `runs/${run}/answer`) }) }),
  );
  sheet = await openTool(bo, "open-tickets", "Open tickets");
  await sheet.getByRole("button", { name: "Go" }).click();
  await expect(sheet.getByTestId("tool-answer")).toContainText("No Wi-Fi", { timeout: 30_000 });
  await sheet.getByRole("button", { name: "See all" }).click();
  const take = sheet.getByRole("button", { name: /^Assign to me\s*: No Wi-Fi$/ });
  await take.click();
  await expect(sheet.getByRole("status").filter({ hasText: "Already done" })).toContainText(/Already done: .+ took it at \d\d:\d\d/);
  await expect(take).toBeDisabled();
  await expect(sheet.getByRole("heading", { name: "Open tickets" })).toBeVisible();
  expect(await axe(bo)).toEqual([]);
  // The other row's button still opens the tool.
  await sheet.getByRole("button", { name: /^Assign to me\s*: Printer jam$/ }).click();
  await expect(sheet.getByLabel("Ticket", { exact: true })).toHaveValue("T-1");
  await ctx.close();
});

// A question inside a run (made tools M4): in the builder, a form step asks
// the person who started it and offers the business's saved places; run
// from the web's Taskiem chat, the run asks there with the place as a reply
// button, and the press (an "fq:" reply) answers it and the run goes on.
test("a run asks the person who started it in the Taskiem chat, with a saved place as a button", async ({ page }) => {
  test.setTimeout(150_000);
  // A business of its own, so its saved places are only this one.
  const signup = await page.request.post("/v1/signup", {
    ...H,
    data: { tenant: "Starter Stores", email: `starter-${Date.now()}@tools.test`, name: "Owner", password: "correct horse battery" },
  });
  expect(signup.status(), await signup.text()).toBe(201);
  const place = await page.request.post("/v1/saved", { ...H, data: { name: "ikeja", title: "Ikeja branch", kind: "place", details: { line: "12 Allen Avenue", area: "Ikeja" } } });
  expect(place.ok(), await place.text()).toBeTruthy();
  const made = await page.request.post("/v1/workflows", {
    ...H,
    data: {
      name: "Count stock",
      definition: {
        schema: "wd/v1", id: "wf_countStock", version: 1, name: "Count stock", trigger: { type: "manual" },
        inputs: { schema: { type: "object", properties: {} } },
        outputs: [{ name: "branch", type: "string", title: "Branch", description: "Where", value: "=steps.where.output.branch" }],
        tool: { name: "Count stock", command: "count-stock", about: "Count a branch's stock", answer: { type: "text", text: "='Counting at ' + outputs.branch" } },
        steps: [{ id: "where", type: "form", config: { title: "Which branch?", to: { role: "owner" }, schema: { type: "object", required: ["branch"], properties: { branch: { type: "string", title: "Branch" } } } } }],
      },
    },
  });
  expect(made.ok(), await made.text()).toBeTruthy();
  const id = ((await made.json()) as { id: string }).id;

  // The builder: who answers is the person who started it, said plainly;
  // its one text question offers the saved places.
  await page.goto(`/workflows/${id}`);
  await page.getByTestId("node-where").click();
  await page.getByLabel("Send to").selectOption({ label: "The person who started it" });
  await expect(page.getByTestId("form-step-starter")).toHaveText("Asked in the chat they started it from; else in the app, under To fill in.");
  await page.getByRole("checkbox", { name: /Offer “Our saved places” as the answers/ }).check();
  expect(await axe(page)).toEqual([]);
  await doneWithStep(page);
  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.locator(".builder-saved")).toHaveText("Saved");
  const latest = (await (await page.request.get(`/v1/workflows/${id}`)).json()) as { latest_version?: number };
  const v = latest.latest_version ?? 2;
  const def = (await (await page.request.get(`/v1/workflows/${id}/versions/${v}`)).json()) as {
    definition: { steps: { config: { to: unknown; schema: { properties: Record<string, Record<string, unknown>> } } }[] };
  };
  const step = def.definition.steps[0]?.config;
  expect(step?.to).toBe("starter");
  expect(step?.schema.properties.branch?.["x-saved"]).toBe("place");
  const pub = await page.request.post(`/v1/workflows/${id}/versions/${v}/publish`, H);
  expect(pub.ok(), await pub.text()).toBeTruthy();

  // Run from the Taskiem chat: it asks a person, so yes first.
  const sheet = await openTool(page, "count-stock", "Count stock");
  await sheet.getByRole("button", { name: "Next" }).click();
  const confirmed = page.waitForResponse((r) => r.url().endsWith("/v1/tools/count-stock/confirm") && r.ok());
  await sheet.getByRole("button", { name: "Yes", exact: true }).click();
  const run = ((await (await confirmed).json()) as { run_id: string }).run_id;
  await expect(sheet.getByTestId("tool-answer")).toBeVisible({ timeout: 30_000 });
  await sheet.getByRole("button", { name: "Close" }).click();

  // Asked in the chat, the saved place a reply button; pressed, its fq: id
  // goes back as the chat's reply, and the run goes on with it.
  const chat = page.getByRole("region", { name: "Conversation with Taskiem" });
  const asked = chat.getByRole("group", { name: "Replies" }).last();
  await expect(asked.getByRole("button", { name: "Ikeja branch" })).toBeVisible({ timeout: 60_000 });
  await expect(chat).toContainText("Which branch?");
  expect(await axe(page)).toEqual([]);
  const said = page.waitForRequest((q) => q.url().endsWith("/v1/taskiem-chat") && q.method() === "POST");
  await asked.getByRole("button", { name: "Ikeja branch" }).click();
  expect((await said).postDataJSON()).toMatchObject({ reply: expect.stringMatching(/^fq:/) as unknown, text: "Ikeja branch" });
  await expect(chat).toContainText("Which branch?: Ikeja branch. Thank you.");
  // The run went on with the answer.
  await expect
    .poll(async () => ((await (await page.request.get(`/v1/runs/${run}/answer`)).json()) as { text?: string }).text, { timeout: 60_000 })
    .toBe("Counting at Ikeja branch");
});

// The form fills from typed words (made tools M3): "/log-it diesel" sent
// in the Taskiem chat opens the tool's form filled in from the words (POST
// /v1/tools/{command}/read), and nothing starts before its own Go; the
// box at the top of the form reads more words, a saved thing not there
// said; a sentence that starts with a phrase it says offers it as a chip.
test("words typed to a tool open its form filled in, and nothing starts before Go", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  await publish(page, {
    schema: "wd/v1", id: "wf_logIt", version: 1, name: "Log it", trigger: { type: "manual" },
    inputs: { schema: { type: "object", required: ["what"], properties: { what: { type: "string", title: "What for" } } } },
    outputs: [{ name: "what", type: "string", title: "What for", description: "What it was for", value: "=steps.note.output.what" }],
    tool: { name: "Log it", command: "log-it", about: "Note what money went on", says: ["note down"], answer: { type: "text", text: "='Logged: ' + outputs.what" } },
    steps: [{ id: "note", type: "transform", config: { output: { what: "=trigger.body.what" } } }],
  });
  const starts: string[] = [];
  page.on("request", (q) => {
    if (q.url().endsWith("/v1/tools/log-it/start")) starts.push(q.url());
  });

  await page.goto("/chat?with=taskiem");
  const box = page.getByLabel("Message to Taskiem");
  const read = page.waitForRequest((q) => q.url().endsWith("/v1/tools/log-it/read") && q.method() === "POST");
  await box.fill("/log-it diesel for the van");
  await box.press("Enter");
  expect((await read).postDataJSON()).toEqual({ text: "diesel for the van" });
  const sheet = page.getByTestId("made-tool-sheet");
  await expect(sheet.getByRole("heading", { name: "Log it" })).toBeVisible();
  await expect(sheet.getByLabel("What for")).toHaveValue("diesel for the van");
  await expect(sheet.getByTestId("tool-words-said")).toContainText("Filled one field from your words");
  await expect(box).toHaveValue("");
  expect(await axe(page)).toEqual([]);

  // More words, in the box at the top: a saved thing not there is said.
  const words = sheet.getByLabel("Fill from words");
  await words.fill("@nowhere");
  await sheet.getByRole("button", { name: "Fill", exact: true }).click();
  await expect(sheet.getByTestId("tool-words-note")).toHaveText("Nothing the business saved is called @nowhere.");
  await expect(sheet.getByLabel("What for")).toHaveValue("diesel for the van");
  await words.fill("petrol");
  await words.press("Enter");
  await expect(sheet.getByLabel("What for")).toHaveValue("petrol");
  expect(starts).toEqual([]);
  await sheet.getByRole("button", { name: "Go" }).click();
  await expect(sheet.getByTestId("tool-answer")).toHaveText(/Logged: petrol/, { timeout: 30_000 });
  await sheet.getByRole("button", { name: "Close" }).click();

  // A sentence that starts with its phrase: a chip, which opens it filled in.
  await box.fill("note down rice for the shop");
  const chip = page.getByTestId("made-tool-chip");
  await expect(chip).toContainText("Open Log it, filled in");
  await chip.getByRole("button").click();
  await expect(sheet.getByLabel("What for")).toHaveValue("rice for the shop");
  expect(starts).toHaveLength(1);
});

// Saved things as a tool's inputs (made tools M1): an input a saved kind
// fits (by its x-saved hint, its format or its words) has a Saved button,
// and a pick fills it: a place its address, a phone its number.
test("a tool's form offers saved places and phones beside the inputs they fit", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  const saved = await page.request.post("/v1/saved", {
    ...H,
    data: { name: "yaba-shop", title: "Yaba shop", kind: "place", details: { line: "3 Herbert Macaulay Way", area: "Yaba", phone: "08031234567" } },
  });
  expect(saved.ok(), await saved.text()).toBeTruthy();
  await publish(page, {
    schema: "wd/v1", id: "wf_sendParcel", version: 1, name: "Send a parcel", trigger: { type: "manual" },
    inputs: {
      schema: {
        type: "object", required: ["deliver_to"],
        properties: {
          deliver_to: { type: "string", title: "Deliver to" },
          customer_phone: { type: "string", title: "Their phone" },
          what: { type: "string", title: "What it is" },
        },
      },
    },
    outputs: [{ name: "to", type: "string", title: "To", description: "Where", value: "=steps.note.output.to" }],
    tool: { name: "Send a parcel", command: "send-parcel", about: "Where a parcel goes", answer: { type: "text", text: "='Going to ' + outputs.to" } },
    steps: [{ id: "note", type: "transform", config: { output: { to: "=trigger.body.deliver_to" } } }],
  });
  const sheet = await openTool(page, "send-parcel", "Send a parcel");
  // Two inputs a saved kind fits; What it is has none.
  await expect(sheet.getByTestId("saved-fill")).toHaveCount(2);
  await sheet.getByRole("button", { name: "Saved places for deliver to" }).click();
  await expect(sheet.getByTestId("saved-fill-list")).toBeVisible();
  expect(await axe(page)).toEqual([]);
  await sheet.getByTestId("saved-fill-pick").filter({ hasText: "Yaba shop" }).click();
  await expect(sheet.getByLabel("Deliver to")).toHaveValue("3 Herbert Macaulay Way, Yaba");
  await sheet.getByRole("button", { name: "Saved phones for their phone" }).click();
  await sheet.getByTestId("saved-fill-pick").filter({ hasText: "Yaba shop" }).click();
  await expect(sheet.getByLabel("Their phone")).toHaveValue(/08031234567|\+2348031234567/);
  await sheet.getByRole("button", { name: "Go" }).click();
  await expect(sheet.getByTestId("tool-answer")).toHaveText(/Going to 3 Herbert Macaulay Way, Yaba/, { timeout: 30_000 });
});

// "Waiting for your answer" (made tools §7): a tool's run that asks the
// person who started it says so, with the way to To fill in.
test("a tool's run waiting on a form says who it waits for", async ({ page }) => {
  test.setTimeout(120_000);
  await signIn(page);
  await publish(page, {
    schema: "wd/v1", id: "wf_askCount", version: 1, name: "Ask the count", trigger: { type: "manual" },
    inputs: { schema: { type: "object", properties: {} } },
    outputs: [{ name: "n", type: "integer", title: "Count", description: "How many", value: "=steps.ask.output.n" }],
    tool: { name: "Ask the count", command: "ask-count", about: "Count the stock", answer: { type: "text", text: "='Counted ' + string(outputs.n)" } },
    steps: [{ id: "ask", type: "form", config: { title: "How many bags?", to: { role: "owner" }, schema: { type: "object", required: ["n"], properties: { n: { type: "integer", title: "Bags" } } } } }],
  });
  const sheet = await openTool(page, "ask-count", "Ask the count");
  await sheet.getByRole("button", { name: "Next" }).click();
  await sheet.getByRole("button", { name: "Yes", exact: true }).click();
  const answer = sheet.getByTestId("tool-answer");
  await expect(answer).toContainText("Waiting for you", { timeout: 30_000 });
  await expect(answer).toContainText("Waiting for your answer: open To fill in.");
  await expect(answer.getByRole("link", { name: "To fill in", exact: true })).toHaveAttribute("href", /\/forms\/requests\//);
  expect(await axe(page)).toEqual([]);
});
