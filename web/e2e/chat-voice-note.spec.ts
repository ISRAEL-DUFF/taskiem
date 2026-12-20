import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// A voice note in the Taskiem chat, and the reply's "Heard:" quote
// (decided with the founder on 10 December 2026): the note drawn with its
// bars and length, playable while its recording is kept; "Delete the
// recording" on its menu, after which it says the recording is no longer
// kept; the reply with what was heard quoted at its top and the beta line
// under the answer. On a phone and a computer, in light and dark, with
// nothing scrolling sideways. The rows are the server's
// (api/chat_voice_note_test.go); here they are answered.
test.use({ bypassCSP: true });

const H = { "X-Taskiem-Request": "1" };
const letters = () => String(Date.now()).replace(/\d/g, (d) => "abcdefghij".charAt(Number(d)));
const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });
const NOTE = "0193a1b2-0000-7000-8000-000000000001";
const OLD = "0193a1b2-0000-7000-8000-000000000003";

async function axeBoth(page: Page, where: string) {
  for (const scheme of ["light", "dark"] as const) {
    await page.evaluate((t) => {
      if (t === "dark") document.documentElement.dataset.theme = "dark";
      else delete document.documentElement.dataset.theme;
    }, scheme);
    await page.waitForTimeout(300);
    const vs = await axe(page);
    expect(vs, describe(`${where} (${scheme})`, vs)).toEqual([]);
  }
  await page.evaluate(() => delete document.documentElement.dataset.theme);
}

function messages(at: string) {
  return [
    { id: OLD, channel: "web", inbound: true, kind: "voice", text: "Voice note", created_at: at, voice: { seconds: 12, playable: false } },
    { id: "0193a1b2-0000-7000-8000-000000000004", channel: "web", inbound: false, kind: "text", text: "Today: ₦52,000 in, 6 sales.", created_at: at,
      heard: { words: "status", note: "Voice notes are in beta, so please check this." } },
    { id: NOTE, channel: "web", inbound: true, kind: "voice", text: "Voice note", created_at: at, voice: { seconds: 4, playable: true } },
    { id: "0193a1b2-0000-7000-8000-000000000002", channel: "web", inbound: false, kind: "text", text: "Sold 3 Rice, 25kg bag: ₦144,000 (cash)", created_at: at,
      heard: { words: "sold three rice cash", note: "Voice notes are in beta, so please check this." } },
  ];
}

for (const [size, viewport] of [["a phone", { width: 360, height: 800 }], ["a computer", { width: 1280, height: 900 }]] as const) {
  test(`a voice note and what was heard on ${size}, in light and dark`, async ({ browser }) => {
    test.setTimeout(120_000);
    const page = await (await browser.newContext({ viewport })).newPage();
    const r = await page.request.post("/v1/signup", {
      headers: H,
      data: { tenant: `Ada Kitchen ${letters()}`, email: `${letters()}-${Math.random().toString(36).slice(2, 8)}@voicenote.test`, name: "Ada Obi", password: "correct horse battery" },
    });
    expect(r.status(), await r.text()).toBe(201);
    const at = new Date().toISOString();
    let list = messages(at);
    const deleted: string[] = [];
    await page.route("**/v1/taskiem-chat", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: list })) : q.fallback()));
    await page.route("**/v1/taskiem-chat?*", (q) => (q.request().method() === "GET" ? q.fulfill(json({ messages: [] })) : q.fallback()));
    await page.route("**/v1/chat-alerts", (q) => q.fulfill(json({ alerts: [] })));
    await page.route(`**/v1/taskiem-chat/*/recording`, (q) => {
      if (q.request().method() === "DELETE") {
        const id = q.request().url().split("/").at(-2) ?? "";
        deleted.push(id);
        list = list.map((m) => (m.id === id && m.voice ? { ...m, voice: { ...m.voice, playable: false } } : m));
        return q.fulfill({ status: 204, body: "" });
      }
      return q.fulfill({ status: 200, contentType: "audio/ogg", body: Buffer.from("OggS") });
    });
    await page.goto("/chat?with=taskiem");
    const pane = page.getByTestId("taskiem-pane");

    // The note: its bars and length, playable.
    const note = pane.getByTestId("taskiem-message").filter({ has: page.getByRole("button", { name: "Play your voice note" }) });
    await expect(note).toHaveCount(1);
    await expect(note.getByTestId("voice-play")).toContainText("0:04");
    // The one whose recording went: its length, and the words for it.
    await expect(pane.getByTestId("taskiem-voice-gone")).toHaveText("The recording is no longer kept.");
    await expect(pane.getByTestId("taskiem-voice-note").first()).toContainText("0:12");
    // The reply: what was heard at its top, the answer, the beta line.
    const reply = pane.getByTestId("taskiem-message").filter({ hasText: "Sold 3 Rice" });
    await expect(reply.getByTestId("taskiem-heard")).toHaveText("Heard: “sold three rice cash”");
    await expect(reply).toContainText("Voice notes are in beta, so please check this.");
    await expect(reply).not.toContainText("I heard");
    await axeBoth(page, "a voice note and what was heard");
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    expect(wide).toBeLessThanOrEqual(0);
    if (size === "a phone") {
      for (const scheme of ["light", "dark"] as const) {
        await page.evaluate((t) => (t === "dark" ? (document.documentElement.dataset.theme = "dark") : delete document.documentElement.dataset.theme), scheme);
        await reply.scrollIntoViewIfNeeded();
        await page.waitForTimeout(250);
        await page.screenshot({ path: `test-results/voice-note-${scheme}.png` });
      }
      await page.evaluate(() => delete document.documentElement.dataset.theme);
    }

    // Delete the recording, from the note's menu: asked first, then the
    // note says it is no longer kept, and no longer plays.
    await note.hover();
    await note.locator(".bubble-chevron").click({ force: true });
    await page.getByTestId("chat-more").getByRole("button", { name: "Delete the recording" }).click();
    await expect(page.getByRole("dialog")).toContainText("Delete the recording?");
    await page.getByTestId("confirm-ok").click();
    await expect(page.getByText("Recording deleted")).toBeVisible();
    expect(deleted).toEqual([NOTE]);
    await expect(pane.getByTestId("taskiem-voice-gone")).toHaveCount(2);
    await expect(page.getByRole("button", { name: "Play your voice note" })).toHaveCount(0);
    await axeBoth(page, "the deleted recording");
  });
}
