import { randomUUID } from "node:crypto";
import { expect, test, type Page, type Route } from "@playwright/test";
import { axe, describe } from "./a11y";

// Forms as a list with what is done to each on its row, one form's own
// page, and making a table. axe is injected, which the console's Content
// Security Policy would refuse.
test.use({ bypassCSP: true, viewport: { width: 1440, height: 900 } });

const H = { "X-Taskiem-Request": "1" };
const shot = async (page: Page, name: string) => {
  if (process.env.SCREENSHOT_DIR) await page.screenshot({ path: `${process.env.SCREENSHOT_DIR}/${name}.png`, fullPage: true });
};

async function send<T>(page: Page, url: string, data: unknown = {}): Promise<T> {
  const r = await page.request.post(url, { headers: H, data });
  expect(r.ok(), `${url}: ${await r.text()}`).toBe(true);
  return (await r.json().catch(() => ({}))) as T;
}

const signUp = (page: Page) => send(page, "/v1/signup", { tenant: "Forms Kitchen", email: `forms-${randomUUID().slice(0, 8)}@forms.test`, name: "Funke", password: "correct horse battery" });

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.emulateMedia({ colorScheme: "light" });
}

const fits = async (page: Page) => expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0);

/** A members form, published unless it is to stay a draft. */
async function makeForm(page: Page, title: string, live = true): Promise<string> {
  const definition = {
    schema: "wd/v1", id: `wf_${randomUUID().replaceAll("-", "").slice(0, 16)}`, version: 1, name: title,
    trigger: { type: "form", config: { title, access: "members" } },
    inputs: { schema: { type: "object", required: ["item"], properties: {
      item: { type: "string", title: "What do you need?", "x-form": { help: "One thing at a time.", order: 1 } },
      branch: { type: "string", title: "Which branch?", enum: ["Ikeja", "Yaba"], "x-form": { order: 2 } },
    } } },
    steps: [{ id: "keep", type: "transform", name: "Keep the answer", config: { output: { ok: true } } }],
  };
  const { id } = await send<{ id: string }>(page, "/v1/workflows", { name: title, definition });
  if (live) await send(page, `/v1/workflows/${id}/versions/1/publish`);
  return id;
}

test("Forms: a table with its actions, and each form's own page", async ({ page }) => {
  await signUp(page);
  const supplies = await makeForm(page, "Ask for supplies");
  await makeForm(page, "Leave request");
  const draft = await makeForm(page, "Join the waiting list", false);
  const all = (await (await page.request.get("/v1/forms")).json()) as { forms: { id: string; workflow_id: string; environment: string }[] };
  const form = all.forms.find((f) => f.workflow_id === supplies && f.environment === "prod")?.id ?? "";
  await send(page, `/v1/forms/${form}/submissions`, { answers: { item: "Serving spoons", branch: "Yaba" } });

  await page.goto("/forms");
  const table = page.getByRole("table", { name: "Forms" });
  const row = table.getByTestId("form-row").filter({ hasText: "Ask for supplies" });
  await expect(row).toContainText("Taking answers");
  await expect(row).toContainText("Members, in the app");
  // The one not published is there too, with the way back into it.
  await expect(table.getByTestId("form-draft")).toContainText("Not published");
  await expect(table.getByRole("link", { name: "Finish it Join the waiting list" })).toHaveAttribute("href", `/workflows/${draft}?tab=settings`);
  await expect(row.getByRole("link", { name: "Edit Ask for supplies" })).toHaveAttribute("href", `/workflows/${supplies}?tab=settings`);
  await axeBoth(page, "/forms");
  await fits(page);
  await shot(page, "forms-1440");

  // A row's own button acts, and does not open the row.
  await row.getByRole("button", { name: "Pause Ask for supplies" }).click();
  await expect(row).toContainText("Paused");
  await expect(page).toHaveURL(/\/forms$/);
  await row.getByRole("button", { name: "Resume Ask for supplies" }).click();
  await expect(row).toContainText("Taking answers");

  // The rest of the row opens the form's page; Forms stays lit in the menu.
  const cell = await row.getByRole("cell", { name: "Members, in the app" }).boundingBox();
  if (!cell) throw new Error("no cell to press");
  await page.mouse.click(cell.x + 20, cell.y + cell.height / 2);
  await expect(page).toHaveURL(new RegExp(`/forms/${form}/manage$`));
  await expect(page.getByRole("heading", { level: 1, name: "Ask for supplies" })).toBeVisible();
  await expect(page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Forms", exact: true })).toHaveClass(/active/);
  const asks = page.getByRole("table", { name: "Questions" }).getByTestId("form-question");
  await expect(asks).toHaveCount(2);
  await expect(asks.first()).toContainText("What do you need?");
  await expect(asks.nth(1)).toContainText("Ikeja, Yaba");
  await expect(page.getByTestId("form-answer")).toHaveCount(1);
  await expect(page.getByRole("region", { name: "When someone fills it in" })).toContainText("Keep the answer");
  await axeBoth(page, "/forms/:id/manage");
  await fits(page);
  await shot(page, "form-1440");

  await page.getByRole("button", { name: "See it as people do" }).click();
  await expect(page.getByRole("dialog").getByLabel(/What do you need\?/)).toBeVisible();
  await page.getByRole("dialog").getByRole("button", { name: "Done" }).click();

  // A limit of one is reached already: it says so, here and on the list.
  await page.getByRole("button", { name: "Change times and limit" }).click();
  await page.getByRole("dialog").getByLabel("At most this many answers").fill("1");
  await page.getByRole("dialog").getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Full", { exact: true })).toBeVisible();
  page.once("dialog", (d) => void d.accept());
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await expect(page.getByRole("button", { name: "Reopen" })).toBeVisible();

  // A draft newer than what is live is said.
  const v1 = (await (await page.request.get(`/v1/workflows/${supplies}/versions/1`)).json()) as { definition: unknown };
  await send(page, `/v1/workflows/${supplies}/versions`, { definition: v1.definition });
  await page.reload();
  await expect(page.getByRole("note")).toContainText("not published");

  // On a phone: rows with the same buttons, and the page in one column.
  await page.setViewportSize({ width: 360, height: 800 });
  await fits(page);
  await shot(page, "form-360");
  await axeBoth(page, "/forms/:id/manage at 360");
  await page.goto("/forms");
  await expect(page.getByTestId("form-row").filter({ hasText: "Leave request" }).getByRole("button", { name: "Pause Leave request" })).toBeVisible();
  await fits(page);
  await axeBoth(page, "/forms at 360");
  await shot(page, "forms-360");
  await page.goto(`/forms/${randomUUID()}/manage`);
  await expect(page.getByText("This form is not here.")).toBeVisible();
});

test("Forms: one is deleted, its answers are kept, and it can come back", async ({ page }) => {
  await signUp(page);
  const supplies = await makeForm(page, "Ask for supplies");
  await makeForm(page, "Leave request");
  await makeForm(page, "Join the waiting list", false);
  const all = (await (await page.request.get("/v1/forms")).json()) as { forms: { id: string; workflow_id: string; environment: string }[] };
  const form = all.forms.find((f) => f.workflow_id === supplies && f.environment === "prod")?.id ?? "";
  await send(page, `/v1/forms/${form}/submissions`, { answers: { item: "Serving spoons", branch: "Yaba" } });
  await page.goto("/forms");
  const table = page.getByRole("table", { name: "Forms" });

  // Asked first, and saying no keeps it.
  let asked = "";
  page.once("dialog", (d) => ((asked = d.message()), void d.dismiss()));
  await table.getByRole("button", { name: "Delete Ask for supplies" }).click();
  expect(asked).toContain("The answers you have stay until");
  await expect(table.getByTestId("form-row")).toHaveCount(2);

  // From its own page, back to the list without it; a draft from its row.
  await page.goto(`/forms/${form}/manage`);
  page.once("dialog", (d) => void d.accept());
  await page.getByRole("button", { name: "Delete", exact: true }).click();
  await expect(page).toHaveURL(/\/forms$/);
  await expect(table.getByTestId("form-row")).toHaveCount(1);
  page.once("dialog", (d) => void d.accept());
  await table.getByRole("button", { name: "Delete Join the waiting list" }).click();
  await expect(table.getByTestId("form-draft")).toHaveCount(0);
  await axeBoth(page, "/forms after deleting");
  await shot(page, "forms-deleted-from");

  // Under Deleted, with its answers and the way back.
  await page.getByLabel("Which forms to show").selectOption({ label: "Deleted" });
  const row = table.getByTestId("form-row").filter({ hasText: "Ask for supplies" });
  await expect(row).toContainText("Deleted");
  await axeBoth(page, "/forms, the deleted ones");
  await shot(page, "forms-deleted");
  await row.getByRole("link", { name: "Answers Ask for supplies" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Answers: Ask for supplies" })).toBeVisible();
  await page.goto(`/forms/${form}/manage`);
  await expect(page.getByRole("note")).toContainText("This form was deleted");
  await expect(page.getByRole("button", { name: "Delete", exact: true })).toHaveCount(0);
  await axeBoth(page, "a deleted form's page");
  await shot(page, "form-deleted");
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/forms?show=deleted");
  await fits(page);
  await axeBoth(page, "the deleted forms at 360");
  await shot(page, "forms-deleted-360");

  // Brought back, at the same link.
  await page.getByRole("button", { name: "Bring it back Ask for supplies" }).click();
  await expect(page.getByText("The form is back, at the same link")).toBeVisible();
  await page.goto(`/forms/${form}/manage`);
  await expect(page.getByText("Taking answers")).toBeVisible();
});

test("Forms: found by name and by how they stand", async ({ page }) => {
  await signUp(page);
  for (const t of ["Leave request", "Ask for supplies", "Report a fault", "Join us"]) await makeForm(page, t);
  for (const t of ["Exit form", "Survey"]) await makeForm(page, t, false);
  await page.goto("/forms");
  const rows = page.getByRole("table", { name: "Forms" }).getByRole("row");
  await expect(rows).toHaveCount(7);
  await page.getByLabel("Which forms to show").selectOption({ label: "Not published" });
  await expect(rows).toHaveCount(3);
  await page.getByLabel("Which forms to show").selectOption({ label: "All forms" });
  await page.getByLabel("Search forms").fill("supplies");
  await expect(rows).toHaveCount(2);
  // The search is in the address, so Back from a form finds it as it was.
  await page.getByRole("link", { name: "Ask for supplies", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Ask for supplies" })).toBeVisible();
  await page.goBack();
  await expect(page.getByLabel("Search forms")).toHaveValue("supplies");
  await page.getByLabel("Search forms").fill("nothing like it");
  await page.getByRole("button", { name: "Show every form" }).click();
  await expect(rows).toHaveCount(7);
});

test("New table: columns in plain words, with the table beside as it is made", async ({ page }) => {
  await signUp(page);
  // No Xenibase here (serve.sh): the server's answers are its own shapes.
  const T = "0192e2e0-0000-7000-8000-00000000c0f1";
  const json = (r: Route, body: unknown, status = 200) => r.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });
  let sent: { name: string; title: string; columns: { name: string; title: string; type: string; required: boolean; personal: boolean }[] } | undefined;
  const now = new Date().toISOString();
  const asTable = () => ({ id: T, ...sent, description: "", connection: "data_tables", row_count: 0, created_at: now, updated_at: now });
  await page.route(/\/v1\/tables(\/|\?|$)/, (r) => {
    const { pathname } = new URL(r.request().url());
    if (pathname === "/v1/tables" && r.request().method() === "POST") {
      sent = r.request().postDataJSON() as typeof sent;
      return json(r, asTable(), 201);
    }
    if (pathname === "/v1/tables") return json(r, { tables: sent ? [asTable()] : [] });
    if (pathname === "/v1/tables/status") return json(r, { available: true, configured: true, status: "none", own: false, connection: "data_tables", tables: 0 });
    if (pathname === `/v1/tables/${T}`) return json(r, asTable());
    if (pathname === `/v1/tables/${T}/rows`) return json(r, { rows: [], next_cursor: null });
    return json(r, { error: "not here" }, 404);
  });
  await page.goto("/tables");
  await page.getByRole("link", { name: "Make your first table" }).click();
  await expect(page).toHaveURL(/\/tables\/new$/);
  await expect(page.getByLabel("What is it called?")).toBeFocused();

  // Nothing is said to be wrong until it is sent; then the first is found.
  await expect(page.locator(".error-text")).toHaveCount(0);
  await page.getByRole("button", { name: "Make the table" }).click();
  await expect(page.getByText("Give the table a name.")).toBeVisible();
  await expect(page.getByLabel("What is it called?")).toBeFocused();
  expect(sent).toBeUndefined();

  await page.getByRole("button", { name: "Debtors" }).click();
  await expect(page.getByLabel("What is it called?")).toHaveValue("Debtors");
  const lines = page.getByTestId("new-column");
  await expect(lines).toHaveCount(5);
  const picture = page.getByRole("region", { name: "Debtors" });
  await expect(picture.getByRole("columnheader", { name: "Amount owed (₦)" })).toBeVisible();

  // Enter goes to a new line; it can be taken away again.
  await lines.last().getByLabel("Name of column 5").press("Enter");
  await expect(lines).toHaveCount(6);
  await expect(page.getByLabel("Name of column 6")).toBeFocused();
  await page.getByRole("button", { name: "Make the table" }).click();
  await expect(page.getByText("Give this column a name, or remove it.")).toBeVisible();
  await expect(page.getByLabel("Name of column 6")).toBeFocused();
  await axeBoth(page, "/tables/new with a column to name");
  await page.getByLabel("Name of column 6").fill("Guarantor's phone");
  await page.getByLabel("What Guarantor's phone holds").selectOption({ label: "Phone number" });
  await expect(lines.nth(5).getByLabel("Private")).toBeChecked();
  await expect(picture.getByRole("columnheader", { name: "Guarantor's phone" })).toBeVisible();
  await page.getByRole("button", { name: "Remove Paid" }).click();
  await expect(lines).toHaveCount(5);
  await axeBoth(page, "/tables/new");
  await fits(page);
  await shot(page, "table-new-1440");

  await page.setViewportSize({ width: 360, height: 800 });
  await fits(page);
  await axeBoth(page, "/tables/new at 360");
  await shot(page, "table-new-360");
  await page.setViewportSize({ width: 1440, height: 900 });

  await page.getByRole("button", { name: "Make the table" }).click();
  await expect(page).toHaveURL(new RegExp(`/tables/${T}$`));
  await expect(page.getByRole("heading", { level: 1, name: "Debtors" })).toBeVisible();
  expect(sent?.name).toBe("debtors");
  expect(sent?.columns.map((c) => [c.name, c.type, c.required, c.personal])).toEqual([
    ["name", "text", true, true],
    ["phone", "phone", false, true],
    ["amount_owed", "number", false, false],
    ["pay_by", "date", false, false],
    ["guarantor_s_phone", "phone", false, true],
  ]);

  // The same line adds a column to a table that is there.
  await page.getByRole("button", { name: "Add a column" }).click();
  const dialog = page.getByRole("dialog", { name: "Add a column" });
  await dialog.getByLabel("Name").fill("Phone");
  await dialog.getByRole("button", { name: "Add the column" }).click();
  await expect(dialog.getByText("The table already has a column called Phone.")).toBeVisible();
  await axeBoth(page, "Add a column");
  await shot(page, "add-column");
});
