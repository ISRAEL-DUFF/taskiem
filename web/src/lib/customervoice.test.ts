import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import {
  answeredShort,
  changeItSteps,
  doorVoiceSub,
  draftChanged,
  makeOrderBody,
  makeOrderShops,
  doorVoiceURL,
  isNotice,
  keptDay,
  makeOrderPath,
  orderLine,
  planLine,
  recordPlanPath,
  staffVoiceURL,
  toStaffLine,
  voiceClock,
  voiceNotice,
  voiceQuote,
  voiceSub,
  wentToStaff,
} from "./customervoice";

describe("customers' voice notes (voice V7)", () => {
  it("says a note's length and words", () => {
    expect(voiceClock(6)).toBe("0:06");
    expect(voiceClock(65.4)).toBe("1:05");
    expect(voiceClock(-1)).toBe("0:00");
    expect(voiceQuote(" Is my order ready? ")).toBe("“Is my order ready?”");
  });

  it("says how long a note is kept, in Lagos", () => {
    expect(keptDay("2027-01-05T23:30:00Z")).toBe("6 Jan");
    expect(keptDay("not a day")).toBe("");
  });

  it("puts the line under a note on the business's side", () => {
    const v = { seconds: 6, words: "Send me two jollof", kept_until: "2027-01-06T10:00:00Z", playable: true };
    expect(voiceSub(v)).toBe("Voice note · kept to 6 Jan");
    expect(voiceSub({ ...v, answered: "on its way with Bayo" })).toBe("Answered at once: on its way with Bayo");
    // Never the private link, nor the whole answer, which is the next message.
    expect(voiceSub({ ...v, answered: "Your order AD-78HN2Q is on its way. See where it is: https://shops.test/o/abc?k=secret" })).toBe("Answered at once: Your order AD-78HN2Q is on its way");
    expect(answeredShort("Your order is ready: https://shops.test/o/abc")).toBe("Your order is ready");
    // Over the month's minutes: kept, not put in words.
    expect(voiceSub({ ...v, words: "" })).toBe("Voice note · kept to 6 Jan · not put in words: this month's voice minutes are used up");
    expect(voiceSub({ ...v, words: "", too_long: true })).toBe("Voice note · kept to 6 Jan · not put in words: it is over a minute long, so play it");
    expect(voiceSub({ ...v, words: "", state: "to_business" })).toBe("Voice note · kept to 6 Jan · it could not be put in words, so play it");
    expect(voiceSub({ ...v, playable: false, kept_until: null })).toBe("Voice note · not kept");
    expect(voiceSub({ ...v, words: "", state: "reading" })).toBe("Voice note · kept to 6 Jan · being put in words");
    expect(voiceSub({ ...v, words: "", state: "nothing_heard" })).toBe("Voice note · kept to 6 Jan · nothing was heard in it");
  });

  it("says kept_until as the server sends it, and a recording the customer deleted", () => {
    const v = { seconds: 6, words: "Send me two jollof", kept_until: "2027-01-06T10:00:00Z", playable: true };
    // The keeping time moved: the line follows the server, nothing kept here.
    expect(voiceSub({ ...v, kept_until: "2027-02-05T10:00:00Z" })).toBe("Voice note · kept to 5 Feb");
    // Swept (null): not kept, whatever playable said before.
    expect(voiceSub({ ...v, kept_until: null })).toBe("Voice note · not kept");
    expect(doorVoiceSub({ ...v, kept_until: null })).toBe("");
    // The customer replied DELETE: the business's thread says so.
    expect(voiceSub({ ...v, playable: false, kept_until: null, deleted_by: "customer" })).toBe("Voice note · recording deleted by the customer");
    expect(voiceSub({ ...v, playable: false, kept_until: null, deleted_by: "customer", answered: "₦12,500" })).toBe("Answered at once: ₦12,500 · recording deleted by the customer");
  });

  it("sends the order's version and reads draft_changed", () => {
    expect(makeOrderBody({ version: 3 })).toEqual({ version: 3 });
    expect(makeOrderBody({ version: 0 })).toEqual({ version: 0 });
    expect(makeOrderBody({})).toEqual({});
    expect(makeOrderBody({ version: 3 }, "p2")).toEqual({ version: 3, pickup_place_id: "p2" });
    expect(draftChanged(new ApiError(409, "draft_changed", [], { error: "draft_changed", message: "The order changed: look again." }))).toBe("The order changed: look again.");
    expect(draftChanged(new ApiError(409, "draft_changed", [], { error: "draft_changed" }))).toMatch(/changed since it was shown/);
    expect(draftChanged(new ApiError(409, "other", [], { error: "other" }))).toBeNull();
    expect(draftChanged(new Error("x"))).toBeNull();
  });

  it("puts only what helps the person under their own note", () => {
    const v = { seconds: 3, words: "Is my order ready?", kept_until: "2027-01-06T10:00:00Z", playable: true };
    expect(doorVoiceSub(v)).toBe("Kept to 6 Jan");
    expect(doorVoiceSub({ ...v, answered: "OR-5K2Q on its way" })).toBe("Answered at once");
    expect(doorVoiceSub({ ...v, playable: false })).toBe("");
  });

  it("says the notice and the quiet line", () => {
    expect(voiceNotice("Mama Put", 30)).toBe("Voice notes you send are kept 30 days so Mama Put can play them back.");
    expect(voiceNotice("we", 90)).toBe("Voice notes you send are kept 90 days so we can play them back.");
    expect(toStaffLine("Ada Stores")).toBe("Sent to Ada Stores: they answer this one themselves.");
    expect(isNotice({ kind: "notice" })).toBe(true);
    const v = { seconds: 2, words: "Abeg I go pay Friday", playable: true };
    expect(wentToStaff({ ...v, state: "to_business" })).toBe(true);
    expect(wentToStaff({ ...v, quiet: "Sent to Ada Stores: they answer this one themselves." })).toBe(true);
    expect(wentToStaff({ ...v, state: "answered", answered: "₦12,500" })).toBe(false);
    expect(wentToStaff({ ...v, state: "reading" })).toBe(false);
    expect(isNotice({ kind: "text" })).toBe(false);
  });

  it("names the routes, staff's and the person's own", () => {
    expect(staffVoiceURL("c 1", "m1")).toBe("/v1/customer-chats/c%201/messages/m1/voice");
    expect(doorVoiceURL("c1", "m1")).toBe("/v1/me/chats/c1/messages/m1/voice");
    expect(makeOrderPath("c1", "m1")).toBe("/v1/customer-chats/c1/messages/m1/make_order");
    expect(recordPlanPath("c1", "m1")).toBe("/v1/customer-chats/c1/messages/m1/record_plan");
  });

  const order = {
    lines: [
      { name: "Jollof rice", qty: 2, price_kobo: 250_000, product_id: "p1" },
      { name: "Chapman", qty: 1, price_kobo: 150_000, product_id: "p2" },
    ],
    delivery: "Akoka",
    total_kobo: 650_000,
  };

  it("says an order in their words in a line", () => {
    expect(orderLine(order)).toBe("2 × Jollof rice · 1 × Chapman · delivery to Akoka · ₦6,500");
    expect(orderLine({ lines: [{ name: "Bread", qty: 3 }], total_kobo: 0 })).toBe("3 × Bread");
  });

  it("fills the order form with it (Change it), never ordering", () => {
    expect(changeItSteps(order)).toEqual([
      { op: "add", item_id: "p1", quantity: 2 },
      { op: "add", item_id: "p2", quantity: 1 },
      { op: "details", fulfilment: "delivery", address: "Akoka" },
    ]);
    expect(changeItSteps({ lines: [{ name: "Zobo", qty: 2 }], total_kobo: 0 })).toEqual([{ op: "details", note: "Also asked for: 2 × Zobo" }]);
    expect(changeItSteps({ lines: [], total_kobo: 0 })).toEqual([]);
  });

  it("says a promise to pay in a line", () => {
    expect(
      planLine({
        student_id: "s1",
        parts: [
          { amount_kobo: 2_250_000, on: "2026-12-11" },
          { amount_kobo: 2_250_000, on: "2026-12-18" },
        ],
      }),
    ).toBe("₦22,500 on Fri 11 Dec · ₦22,500 the week after");
    expect(
      planLine({
        student_id: "s1",
        parts: [
          { amount_kobo: 1_000_000, on: "2026-12-11" },
          { amount_kobo: 3_500_000, on: "2027-01-08" },
        ],
      }),
    ).toBe("₦10,000 on Fri 11 Dec · ₦35,000 on Fri 8 Jan");
  });
});

describe("Make the order on a pickup with two or more shops", () => {
  const draft = (over: Record<string, unknown> = {}) =>
    ({ id: "d1", chat_id: "c1", status: "open", lines: [], delivery_kobo: 0, items_kobo: 0, total_kobo: 0, questions: 0, ready: true, version: 1, by_reader: false, created_at: "", updated_at: "", ...over }) as never;
  const SHOPS = [
    { id: "p1", name: "Ikeja kitchen" },
    { id: "p2", name: "Lekki shop", address: "4 Admiralty Way" },
  ];
  it("asks which shop first when none is chosen on its draft", () => {
    expect(makeOrderShops({ draft_id: "d1", delivery: "" }, { orders: [draft({ fulfilment: "pickup" })], pickup_places: SHOPS })).toEqual(SHOPS);
  });
  it("does not ask with one chosen, one shop, a delivery, or no draft", () => {
    expect(makeOrderShops({ draft_id: "d1" }, { orders: [draft({ fulfilment: "pickup", pickup_place_id: "p2" })], pickup_places: SHOPS })).toEqual([]);
    expect(makeOrderShops({ draft_id: "d1" }, { orders: [draft({ fulfilment: "pickup" })], pickup_places: SHOPS.slice(0, 1) })).toEqual([]);
    expect(makeOrderShops({ draft_id: "d1", delivery: "Yaba" }, { orders: [draft({ fulfilment: "delivery" })], pickup_places: SHOPS })).toEqual([]);
    expect(makeOrderShops({ draft_id: "d1" }, { orders: [draft({ fulfilment: "delivery" })], pickup_places: SHOPS })).toEqual([]);
    expect(makeOrderShops({ draft_id: "gone" }, { orders: [draft({ fulfilment: "pickup" })], pickup_places: SHOPS })).toEqual([]);
    expect(makeOrderShops({ draft_id: "d1" }, null)).toEqual([]);
  });
});
