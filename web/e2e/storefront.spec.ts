import { expect, test } from "@playwright/test";
import { addDays, dayLabel, lagosDay } from "../src/lib/bookings";
import { axe, describe } from "./a11y";

// axe is injected into the page, which the Content Security Policy would refuse.
test.use({ bypassCSP: true });

test("an owner drafts a storefront", async ({ page }) => {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.getByRole("link", { name: "Storefront" }).click();
  await expect(page.getByRole("heading", { name: "Storefront", exact: true })).toBeVisible();
  await expect(page.getByText("You have no storefront yet.")).toBeVisible();

  // The address follows the name until one is typed.
  await page.getByLabel("Business name").fill("Mama Put Kitchen");
  await expect(page.getByLabel("Page address")).toHaveValue("mama-put-kitchen");
  await page.getByLabel("Tagline").fill("Hot jollof and swallow");
  await page.getByLabel("Phone").fill("0803 123 4567");

  // Hours: Monday open, Tuesday copies it.
  await page.getByRole("checkbox", { name: "Monday open" }).check();
  await page.getByLabel("Monday opens").fill("08:00");
  await page.getByLabel("Monday closes").fill("18:30");
  await page.getByRole("button", { name: "Tuesday: same as Monday" }).click();
  await expect(page.getByLabel("Tuesday closes")).toHaveValue("18:30");

  const vs = await axe(page);
  expect(vs, describe("/storefront", vs)).toEqual([]);

  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.getByRole("status").filter({ hasText: "Draft saved." })).toBeVisible();
  await expect(page.getByText("Not published yet")).toBeVisible();

  // It comes back as saved.
  await page.reload();
  await expect(page.getByLabel("Business name")).toHaveValue("Mama Put Kitchen");
  await expect(page.getByLabel("Tuesday opens")).toHaveValue("08:00");
});

test("an owner picks the look of their public pages", async ({ page }) => {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.getByRole("link", { name: "Storefront" }).click();
  await page.getByRole("link", { name: "Look", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Theme" })).toBeVisible();
  await expect(page.getByRole("radio", { name: /Clean/ })).toBeChecked();

  await page.getByRole("radio", { name: /Bold/ }).check();
  await page.getByRole("button", { name: "#1d4ed8" }).click();
  await expect(page.getByLabel("Colour code")).toHaveValue("#1d4ed8");
  await expect(page.getByText("You have changes that are not saved.")).toBeVisible();

  const vs = await axe(page);
  expect(vs, describe("/storefront/look", vs)).toEqual([]);

  await page.getByRole("button", { name: "Save the look" }).click();
  await expect(page.getByText("Saved. Your pages show the new look within a minute.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Save the look" })).toBeDisabled();

  // It comes back as saved, and the storefront page says so.
  await page.reload();
  await expect(page.getByRole("radio", { name: /Bold/ })).toBeChecked();
  await expect(page.getByLabel("Colour code")).toHaveValue("#1d4ed8");
  await page.getByRole("link", { name: "Page", exact: true }).click();
  await expect(page.getByText("theme, in #1d4ed8")).toBeVisible();
});

test("an owner sets up the question form and finds the orders", async ({ page }) => {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.getByRole("link", { name: "Storefront" }).click();
  // The draft from the test above has the forms.
  const forms = page.getByRole("region", { name: "Forms" });
  const questions = forms.getByRole("article", { name: "Questions" });
  await expect(questions.getByText("No workflow set up yet.")).toBeVisible();
  await expect(forms.getByRole("article", { name: "Orders" }).getByRole("button", { name: "Set up orders" })).toBeVisible();

  // Set up adds the default workflow and publishes it to prod.
  await questions.getByRole("button", { name: "Set up questions" }).click();
  await expect(questions.getByRole("link", { name: "Open its workflow for questions" })).toBeVisible();
  await questions.getByRole("switch", { name: "Show this form on your page" }).check();
  await questions.getByLabel("Button label").fill("Ask us anything");
  await questions.getByRole("button", { name: "Save questions" }).click();
  await expect(questions.getByRole("status")).toHaveText("Saved. It shows on your page once you publish it.");
  await expect(questions.getByText("On", { exact: true })).toBeVisible();

  // An order offers payment, the Paystack connection and how it is collected.
  const orders = forms.getByRole("article", { name: "Orders" });
  await orders.getByRole("button", { name: "Set up orders" }).click();
  await expect(orders.getByRole("radio", { name: /Customer pays after you accept/ })).toBeChecked();
  await orders.getByRole("checkbox", { name: "Delivery" }).check();
  await orders.getByLabel("Delivery note").fill("Yaba and Surulere only");
  await orders.getByRole("radio", { name: /No online payment/ }).check();
  await expect(orders.getByLabel("Paystack connection")).toHaveCount(0);

  const vs = await axe(page);
  expect(vs, describe("/storefront (forms)", vs)).toEqual([]);

  // It comes back as saved.
  await page.reload();
  await expect(questions.getByLabel("Button label")).toHaveValue("Ask us anything");
  await expect(questions.getByRole("switch", { name: "Show this form on your page" })).toBeChecked();

  // Orders opens the queue (busy day, phase 2); every customer order is a link on it.
  await page.getByRole("navigation", { name: "Storefront" }).getByRole("link", { name: "Orders" }).click();
  await expect(page).toHaveURL(/\/orders/);
  await page.getByRole("link", { name: "All customer orders" }).click();
  await expect(page.getByTestId("queue-head")).toHaveCount(0); // the queue, which says Orders too, is gone
  await expect(page.getByRole("heading", { name: "Orders", exact: true })).toBeVisible();
  await expect(page.getByText("No orders yet.")).toBeVisible();
  await page.getByLabel("Show").selectOption("All");
  await expect(page).toHaveURL(/status=all/);
});

test("a second workflow on a form offers to replace the first", async ({ page }) => {
  // One workflow per form (docs/spec/fronts.md F0): the question form's
  // workflow, set up above, is copied as another workflow, whose publish is
  // refused with Replace it with this one.
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).not.toHaveURL(/login/);
  const h = { headers: { "X-Taskiem-Request": "1" } };
  type List = { workflows: { id: string; name: string }[] };
  const all = ((await (await page.request.get("/v1/workflows")).json()) as List).workflows;
  const first = all.find((w) => /question/i.test(w.name));
  expect(first, "the question form's workflow").toBeTruthy();
  const v1 = (await (await page.request.get(`/v1/workflows/${first?.id ?? ""}/versions/1`)).json()) as { definition: { name: string } };
  const made = (await (
    await page.request.post("/v1/workflows", { ...h, data: { name: "Questions, answered by Bisi", definition: { ...v1.definition, name: "Questions, answered by Bisi" } } })
  ).json()) as { id: string };

  await page.goto(`/workflows/${made.id}`);
  await page.getByRole("button", { name: "Publish", exact: true }).click();
  const held = page.getByTestId("action-taken");
  await expect(held).toContainText("This action already runs");
  await expect(held).toContainText(first?.name ?? "");
  await expect(held).toContainText("question form");

  const vs = await axe(page);
  expect(vs, describe("/workflows/:id (a form held)", vs)).toEqual([]);

  await held.getByRole("button", { name: "Replace it with this one" }).click();
  await expect(page.getByRole("status").filter({ hasText: "The form starts this workflow now." })).toBeVisible();
  await expect(held).toHaveCount(0);
});

test("a second workflow on a form can have a new form of its own", async ({ page }) => {
  // Make a new action for this workflow (docs/spec/fronts.md F2): another
  // copy of the question form's workflow gets its own question form, off,
  // and the first keeps the form it has.
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).not.toHaveURL(/login/);
  const h = { headers: { "X-Taskiem-Request": "1" } };
  type List = { workflows: { id: string; name: string }[] };
  const all = ((await (await page.request.get("/v1/workflows")).json()) as List).workflows;
  type Actions = { actions: { kind: string; builtin?: boolean; workflow_id: string | null }[] };
  const forms = ((await (await page.request.get("/v1/storefront/actions")).json()) as Actions).actions;
  const holder = forms.find((a) => a.kind === "enquiry" && a.builtin !== false)?.workflow_id;
  const first = all.find((w) => w.id === holder);
  expect(first, "the question form's workflow").toBeTruthy();
  const v1 = (await (await page.request.get(`/v1/workflows/${first?.id ?? ""}/versions/1`)).json()) as { definition: { name: string } };
  const made = (await (
    await page.request.post("/v1/workflows", { ...h, data: { name: "Questions for the bakery", definition: { ...v1.definition, name: "Questions for the bakery" } } })
  ).json()) as { id: string };

  await page.goto(`/workflows/${made.id}`);
  await page.getByRole("button", { name: "Publish", exact: true }).click();
  const held = page.getByTestId("action-taken");
  await expect(held).toContainText("Or make a new action for this workflow");
  await held.getByRole("button", { name: "Make a new action for this workflow" }).click();
  await expect(page.getByRole("status").filter({ hasText: "It starts on a new form" })).toBeVisible();
  await expect(held).toHaveCount(0);

  await page.goto("/storefront");
  const card = page.getByRole("article", { name: "Questions (another form)" });
  await expect(card).toBeVisible();
  await expect(card).toContainText("Off");
  const vs = await axe(page);
  expect(vs, describe("/storefront (a second question form)", vs)).toEqual([]);
});

test("an owner adds a front of questions with its own form", async ({ page }) => {
  // Fronts (docs/spec/fronts.md F3): a Questions front, made from its kind
  // with its form, off; its form is set up with a workflow of its own and
  // the front turned on. (A Food front makes its menu table, which needs
  // the data tables this test server has not: TestFronts covers it.)
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).not.toHaveURL(/login/);

  await page.goto("/storefront/fronts");
  await expect(page.getByTestId("front").first()).toContainText("Your home page");
  await page.getByRole("button", { name: "Add a front" }).click();
  const dialog = page.getByRole("dialog", { name: "Add a front" });
  await dialog.getByLabel("Name").fill("Ask the baker");
  await dialog.getByRole("radio", { name: /Questions/ }).check();
  await dialog.getByRole("button", { name: "Add the front" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Ask the baker" })).toBeVisible();
  await expect(page.getByText("This front has no list of items")).toBeVisible();

  const vs = await axe(page);
  expect(vs, describe("/storefront/fronts/:id", vs)).toEqual([]);

  const forms = page.getByRole("region", { name: "Forms" });
  await forms.getByRole("button", { name: /^Set up/ }).click();
  await expect(forms.getByRole("link", { name: /Open its workflow/ })).toBeVisible();
  await page.getByRole("button", { name: "Turn on" }).click();
  await expect(page.getByRole("button", { name: "Turn off" })).toBeVisible();

  await page.getByRole("link", { name: "All fronts" }).click();
  const row = page.getByTestId("front").filter({ hasText: "Ask the baker" });
  await expect(row).toContainText("/ask-the-baker");
  await expect(row).toContainText("On");
});

test("an owner sets booking hours and the booking form", async ({ page }) => {
  // About 50 steps and an axe run: on a busy runner (a click taking 2 to 6
  // seconds) more than the default 60 seconds.
  test.setTimeout(120_000);
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill("owner@e2e.test");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.getByRole("link", { name: "Storefront", exact: true }).click();
  await page.getByRole("navigation", { name: "Storefront" }).getByRole("link", { name: "Bookings" }).click();
  await expect(page.getByRole("heading", { name: "Bookings", exact: true })).toBeVisible();
  // On a computer the week first; the list is one press away.
  await expect(page.getByText("No bookings this week.")).toBeVisible();
  await page.getByRole("group", { name: "Show bookings as" }).getByRole("button", { name: "List" }).click();
  await expect(page.getByText("No bookings in the next 30 days.")).toBeVisible();
  await page.getByRole("search", { name: "Filter bookings" }).getByLabel("Show").selectOption("This week");
  await expect(page).toHaveURL(/range=week/);
  await expect(page.getByText("No bookings this week.")).toBeVisible();

  // Bookings follow the opening hours from the draft until told otherwise.
  const hours = page.getByRole("region", { name: "Booking hours" });
  const same = hours.getByRole("switch", { name: /Same as opening hours/ });
  await expect(same).toBeChecked();
  await expect(hours.getByText("08:00 to 18:30").first()).toBeVisible();
  await same.uncheck();
  await hours.getByLabel("Monday bookings from").fill("09:00");
  await hours.getByLabel("Monday bookings until").fill("13:00");
  await hours.getByRole("button", { name: "Add a booking period on Monday" }).click();
  await hours.getByLabel("Monday bookings from (period 2)").fill("14:00");
  await hours.getByLabel("Monday bookings until (period 2)").fill("18:00");
  await hours.getByRole("checkbox", { name: "Saturday takes bookings" }).check();
  // A period must end after it starts.
  await hours.getByLabel("Saturday bookings until").fill("08:00");
  await expect(page.getByText("Booking hours on Saturday must end after they start, the same day.")).toBeVisible();
  await hours.getByLabel("Saturday bookings until").fill("15:00");
  // A day still to come, whenever this runs: a past one is folded away.
  const off = addDays(lagosDay(Date.now()), 30);
  await hours.getByLabel("Add a day off").fill(off);
  await hours.getByRole("button", { name: "Add day off" }).click();
  await expect(hours.getByText(dayLabel(off))).toBeVisible();

  const rules = page.getByRole("region", { name: "Booking rules" });
  await rules.getByLabel("How far ahead (days)").fill("60");
  await rules.getByLabel("How soon, amount").fill("1");
  await rules.getByRole("switch", { name: /Confirm bookings automatically/ }).check();

  const vs = await axe(page);
  expect(vs, describe("/storefront/bookings", vs)).toEqual([]);

  await rules.getByRole("button", { name: "Save booking settings" }).click();
  await expect(rules.getByRole("status")).toContainText("Saved.");

  // It comes back as saved.
  await page.reload();
  await expect(hours.getByRole("switch", { name: /Same as opening hours/ })).not.toBeChecked();
  await expect(hours.getByLabel("Monday bookings from (period 2)")).toHaveValue("14:00");
  await expect(hours.getByLabel("Saturday bookings until")).toHaveValue("15:00");
  await expect(hours.getByText(dayLabel(off))).toBeVisible();
  await expect(rules.getByLabel("How far ahead (days)")).toHaveValue("60");
  await expect(rules.getByLabel("How soon, amount")).toHaveValue("1");
  await expect(rules.getByRole("switch", { name: /Confirm bookings automatically/ })).toBeChecked();

  // The booking form: payment said for appointments, a deposit, and the
  // server's refusal without a services table.
  await page.getByRole("navigation", { name: "Storefront" }).getByRole("link", { name: "Page" }).click();
  const booking = page.getByRole("region", { name: "Forms" }).getByRole("article", { name: "Bookings" });
  await booking.getByRole("button", { name: "Set up bookings" }).click();
  await expect(booking.getByRole("radio", { name: /Pay after I confirm/ })).toBeChecked();
  await booking.getByRole("radio", { name: /Pay when booking/ }).check();
  await booking.getByLabel("Deposit (per cent)").fill("150");
  await expect(booking.getByText("The deposit is 1 to 100 per cent, or leave it empty for the full price.")).toBeVisible();
  await booking.getByLabel("Deposit (per cent)").fill("30");
  await booking.getByRole("radio", { name: /Pay at the appointment/ }).check();
  await expect(booking.getByLabel("Deposit (per cent)")).toHaveCount(0);
  await booking.getByRole("switch", { name: "Show this form on your page" }).check();
  await booking.getByRole("button", { name: "Save bookings" }).click();
  await expect(booking.getByRole("alert")).toContainText("Choose the services table before taking bookings");
});
