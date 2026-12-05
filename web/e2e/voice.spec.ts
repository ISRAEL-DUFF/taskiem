import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// Voice on the web (docs/spec/voice.md §8): turned on in Settings › Voice,
// the microphone in the top bar on a phone's width, what was said sent and
// told in a quiet line, and one command sorted. Settings are the server's
// own; the voice commands are answered here, as the e2e server has no file
// storage and nothing to hear with (the API's test reads them for real).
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

async function signUp(page: Page, tenant: string) {
  const r = await page.request.post("/v1/signup", {
    headers: H,
    data: {
      tenant,
      email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@voice.test`,
      name: `${tenant.split(" ")[0]} Owner`,
      password: "correct horse battery",
    },
  });
  expect(r.status(), await r.text()).toBe(201);
}

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(400);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
}

const command = (over: Record<string, unknown>) => ({
  said_at: new Date().toISOString(),
  state: "recorded",
  words: "",
  line: "",
  reason: "",
  where: "",
  seconds: 2,
  by: { id: "u1", name: "Bola Owner" },
  can_undo: false,
  has_recording: false,
  twice: false,
  twice_seen: false,
  ...over,
});

test("say a sale on the web, then sort one that waits", async ({ page }) => {
  await signUp(page, `Bola Bakery ${letters()}`);

  // Voice is off until the owner turns it on: no microphone yet.
  await page.goto("/settings/voice");
  await expect(page.getByRole("heading", { name: "Voice", exact: true })).toBeVisible();
  await expect(page.getByTestId("voice-mic-top")).toHaveCount(0);
  await page.getByTestId("voice-on").getByLabel("Use your voice").check();
  await expect(page.getByTestId("voice-minutes")).toHaveText("0");
  await axeBoth(page, "Settings › Voice");

  // What was said is sent, then read: the quiet line says what was done.
  const sent: string[] = [];
  const waiting = "0192e2e0-0000-7000-8000-00000000a0a2";
  const read = new Map<string, Record<string, unknown>>();
  read.set(waiting, command({ id: waiting, state: "waiting", words: "sold one cake 90 thousand", reason: "A big figure: check it first", line: "Sale: 1 Cake, ₦90,000 cash" }));
  await page.route("**/v1/voice/commands**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    if (req.method() === "POST" && url.pathname === "/v1/voice/commands") {
      const id = /name="id"\r\n\r\n([^\r]+)/.exec(req.postDataBuffer()?.toString("latin1") ?? "")?.[1] ?? "";
      sent.push(id);
      read.set(id, command({ id, words: "sold two bread cash", line: "Sale recorded: 2 Bread, ₦1,000 cash", made_kind: "sale", made_id: "0192e2e0-0000-7000-8000-00000000b0b1" }));
      return route.fulfill({ status: 202, json: { id, state: "received" } });
    }
    if (req.method() === "POST" && url.pathname.endsWith("/send")) {
      const done = { ...read.get(waiting), state: "recorded", reason: "" };
      read.set(waiting, done);
      return route.fulfill({ json: done });
    }
    const ids = url.searchParams.get("ids");
    const all = [...read.values()];
    const list = ids ? all.filter((c) => ids.split(",").includes(String(c.id))) : url.searchParams.get("tab") === "to_sort" ? all.filter((c) => c.state === "waiting") : all;
    const toSort = all.filter((c) => c.state === "waiting").length;
    return route.fulfill({ json: { commands: list, to_sort: toSort, to_sort_by: toSort ? { waiting: toSort } : {}, sales_by_voice_today: 1 } });
  });

  await page.goto("/home");
  const mic = page.getByTestId("voice-mic-top");
  await expect(mic).toBeVisible();
  await mic.click();
  const bar = page.getByTestId("voice-listening");
  await expect(bar).toContainText("Listening 0:01", { timeout: 5_000 });
  await axeBoth(page, "listening");
  await bar.getByRole("button", { name: "Done" }).click();
  const line = page.getByTestId("voice-line");
  await expect(line).toContainText("Sale recorded: 2 Bread, ₦1,000 cash", { timeout: 10_000 });
  expect(sent).toHaveLength(1);
  await line.getByRole("link", { name: "See it" }).click();
  await expect(page.getByRole("heading", { name: "Recorded" })).toBeVisible();
  await expect(page.getByTestId("voice-command")).toContainText("“sold two bread cash”");
  await expect(page.getByRole("link", { name: "See what it recorded" })).toHaveAttribute("href", "/storefront/stock");

  // The list: what waits first, in words.
  await page.getByRole("link", { name: "Back to Voice commands" }).click();
  await expect(page.getByRole("button", { name: "To sort (1)" })).toBeVisible();
  await expect(page.getByTestId("voice-sort-words")).toHaveText("1 waiting for a tap");
  await axeBoth(page, "Voice commands");
  await page.getByTestId("voice-row").first().click();
  await expect(page.getByRole("heading", { name: "Waiting for your tap" })).toBeVisible();
  await expect(page.getByTestId("voice-reason")).toContainText("A big figure: check it first");
  await axeBoth(page, "a voice command waiting for a tap");
  await page.getByRole("button", { name: "Do it" }).click();
  await expect(page.getByRole("heading", { name: "Recorded" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Do it" })).toHaveCount(0);
});
