import { describe, expect, it } from "vitest";
import {
  allDeliveries,
  notHomeWords,
  cashWords,
  withSaid,
  questionFor,
  riderRef,
  riderGroups,
  riderQuestion,
  riderRowSub,
  riderStepAt,
  riderStepWord,
  saidStepWords,
  saidSub,
  shortCashWords,
  stepSaid,
  wrongAsk,
  type SaidLine,
} from "./ridervoice";
import {
  riderDeliveryPath,
  riderLine,
  setVoicePlace,
  voiceLinesFor,
  voiceMadePath,
  voiceSeePath,
  voiceSeeWords,
  voiceStateWords,
  voiceTitle,
  voiceWhere,
  type VoiceCommand,
} from "./voice";
import { deliverySteps, type Delivery } from "./dispatch";
import type { TradeOrder } from "./tradeorders";

// Riders by voice (voice.md §33, V6): the rider's Deliveries, a delivery's
// said lines, Customer not home, the quiet line and Wrong one?, and the
// business's side.

const at = (hhmm: string) => `2026-12-07T${hhmm}:00+01:00`;
const NOW = new Date(at("12:30"));

const DROP = {
  delivery_id: "d1",
  drop_area: "Yaba",
  proof_required: false,
  door_payment: true,
  picked_up_at: at("11:20"),
  arrived_at: at("11:40"),
  cash_kobo: 1850000,
  customer: { name: "Ngozi", phone: "08031234567" },
};

const order = (over: Partial<TradeOrder>): TradeOrder => ({
  id: "o1",
  order_reference: "TK-Q7R8",
  order_status: "accepted",
  link: "l1",
  buyer: "b1",
  buyer_name: "Mama Put",
  reference: "PO-1",
  lines: [],
  total_kobo: 100000,
  status: "arrived",
  invoice_at: "accepted",
  auto_accept: false,
  placed_by_seller: false,
  created_at: at("10:00"),
  updated_at: at("11:40"),
  delivery: DROP,
  ...over,
});

const cmd = (over: Partial<VoiceCommand>): VoiceCommand => ({
  id: "c1",
  said_at: at("11:44"),
  state: "recorded",
  words: "delivered",
  line: "TK-A1B2C3 delivered · Ngozi told",
  reason: "",
  where: "deliveries",
  seconds: 2,
  by: { id: "u1", name: "Bayo" },
  has_recording: true,
  twice: false,
  twice_seen: false,
  ...over,
});

describe("a rider's Deliveries", () => {
  it("is a rider's list when every order is a delivery", () => {
    expect(allDeliveries([order({})])).toBe(true);
    expect(allDeliveries([order({}), order({ delivery: undefined })])).toBe(false);
    expect(allDeliveries([])).toBe(false);
  });

  it("groups held, offered and done today", () => {
    const g = riderGroups(
      [
        order({ id: "a", status: "arrived" }),
        order({ id: "b", status: "dispatched" }),
        order({ id: "c", status: "received" }),
        order({ id: "d", status: "delivered", delivered_at: at("11:44") }),
        order({ id: "e", status: "delivered", delivered_at: "2026-12-05T10:00:00+01:00" }),
      ],
      NOW,
    );
    expect(g.held.map((o) => o.id)).toEqual(["a", "b"]);
    expect(g.offered.map((o) => o.id)).toEqual(["c"]);
    expect(g.done.map((o) => o.id)).toEqual(["d"]);
  });

  it("says each row as drawn", () => {
    expect(riderRowSub(order({}))).toBe("to Yaba · at the door 11:40 · cash ₦18,500");
    expect(shortCashWords(order({}))).toBe("");
    const short = shortCashWords(order({ delivery: { ...DROP, cash_kobo: 1_850_000, short_kobo: 1_500_000 } }));
    expect(short).toContain("₦15,000 of the ₦18,500 due. Nothing is recorded");
    expect(riderRowSub(order({ status: "dispatched", delivery: { ...DROP, cash_kobo: 0 } }))).toBe("to Yaba · picked up 11:20");
    expect(
      riderRowSub(
        order({
          status: "delivered",
          delivered_at: at("11:44"),
          said: [{ words: "delivered", at: at("11:44"), step: "delivered" }],
        }),
      ),
    ).toBe("to Yaba · delivered 11:44 · said by voice");
    expect(riderRowSub(order({ status: "received", delivery: { ...DROP, cash_kobo: 0 } }))).toBe("to Yaba · fee ₦1,000");
  });

  it("names the steps", () => {
    expect(riderStepWord("arrived")).toBe("At the door");
    expect(riderStepWord("dispatched")).toBe("Picked up");
    expect(riderStepWord("received")).toBe("Offered");
    expect(riderStepAt("received")).toBe(-1);
    expect(riderStepAt("arrived")).toBe(2);
    expect(saidStepWords("not_home")).toBe("customer not home");
  });
});

describe("what was said", () => {
  const l: SaidLine = { words: "I'm at the door", at: at("11:40"), step: "arrived", told: "Ngozi", command_id: "c9" };
  it("says who was told, on each side", () => {
    expect(saidSub(l, "rider")).toBe("11:40 · Ngozi told you are there");
    expect(saidSub({ ...l, step: "delivered" }, "rider")).toBe("11:40 · Ngozi told");
    expect(saidSub({ ...l, wrong_at: at("11:50") }, "rider")).toBe("11:40 · Ngozi told you are there · Wrong one? sent");
    // The business's side: where it was said, and who was told (V6-12).
    const biz: SaidLine = { id: "s1", words: "delivered", at: at("11:44"), step: "delivered", by: "Bayo", channel: "app", playable: false };
    expect(saidSub(biz, "business")).toBe("11:44 · by voice");
    expect(saidSub({ ...biz, channel: "whatsapp" }, "business")).toBe("11:44 · by voice on WhatsApp");
    expect(saidSub({ ...biz, wrong_at: at("11:50") }, "business")).toBe("11:44 · by voice · the rider said it was the wrong one");
    expect(saidSub({ ...biz, told: "Ngozi" }, "business")).toBe("11:44 · by voice · Ngozi told");
    expect(saidSub({ ...biz, step: "arrived", told: "Ngozi", channel: "whatsapp" }, "business")).toBe("11:44 · by voice on WhatsApp · Ngozi told you are there");
    expect(saidSub({ ...biz, told: "" }, "business")).toBe("11:44 · by voice");
  });

  it("takes the lines beside the order", () => {
    const o = withSaid({ order: order({}), said: [l] });
    expect(o.said).toEqual([l]);
    expect(withSaid({ order: order({}) }).said).toEqual([]);
  });

  it("marks the business's steps said by voice", () => {
    const d = {
      id: "x",
      order_id: "o",
      reference: "OR-5K2Q",
      rider_id: "r",
      rider: "Bayo",
      status: "delivered",
      offered_at: at("11:00"),
      picked_up_at: at("11:20"),
      delivered_at: at("11:44"),
      fee_kobo: 150000,
      said: [{ words: "delivered", at: at("11:44"), step: "delivered" }],
    } as Delivery;
    const steps = deliverySteps(d).map((s) => s.label);
    expect(steps).toContain("Delivered · said by voice");
    expect(steps).toContain("Picked up");
  });

  it("counts Delivered said with cash (step cash) as Delivered said by voice", () => {
    const d = {
      id: "x",
      order_id: "o",
      reference: "OR-5K2Q",
      rider_id: "r",
      rider: "Bayo",
      status: "delivered",
      offered_at: at("11:00"),
      delivered_at: at("11:44"),
      paid_how: "cash",
      fee_kobo: 150000,
      said: [{ words: "delivered, collected 18,500 cash", at: at("11:44"), step: "cash" }],
    } as Delivery;
    expect(deliverySteps(d).map((s) => s.label)).toContain("Delivered, paid in cash · said by voice");
    // A line the server marks delivered counts too; short never does.
    expect(stepSaid([{ words: "x", at: at("11:44"), step: "other", delivered: true }], "delivered")).toBe(true);
    expect(stepSaid([{ words: "x", at: at("11:44"), step: "short" }], "delivered")).toBe(false);
    expect(stepSaid([{ words: "x", at: at("11:44"), step: "cash" }], "arrived")).toBe(false);
  });
});

describe("customer not home", () => {
  it("tells what the customer was sent and who was told", () => {
    expect(notHomeWords(order({}))).toBeNull();
    const o = order({ delivery: { ...DROP, not_home_at: at("12:04") } });
    expect(notHomeWords(o)).toEqual({
      title: "Customer not home, 12:04",
      body: "Ngozi was sent: “Your rider is at your door and could not reach you.” Mama Put was told.",
    });
  });
});

describe("a rider's voice note", () => {
  const step = cmd({
    made_kind: "delivery_step",
    made_id: "o9",
    delivery: { ref: "TK-A1B2C3", business: "Ada Stores", area: "Ajah", step: "delivered", told: "Ngozi" },
    wrong: true,
    can_undo: false,
  });

  it("gives a quiet line with Wrong one?, never Undo", () => {
    const [l] = voiceLinesFor([step], 1);
    expect(l?.text).toBe("TK-A1B2C3 delivered · Ngozi told");
    expect(l?.undo).toBeUndefined();
    expect(l?.wrong).toEqual({ id: "c1", business: "Ada Stores", ref: "TK-A1B2C3" });
    expect(l?.link).toEqual({ to: "/trade-orders/o9", text: "See it" });
    // Once sent, or not theirs to sort: no Wrong one?.
    expect(riderLine({ ...step, wrong: false })?.wrong).toBeUndefined();
    expect(riderLine({ ...step, can_sort: false })?.wrong).toBeUndefined();
    expect(riderLine({ ...step, line: "" })?.text).toBe("TK-A1B2C3 delivered · Ngozi told");
  });

  it("asks for the photo when Delivered needs one", () => {
    const c = cmd({ state: "needs_photo", delivery_ref: "TK-Q7R8", line: "" });
    expect(riderLine(c)).toEqual({
      id: "c1",
      text: "TK-Q7R8 needs a photo: take it and it is done",
      link: { to: "/trade-orders?ref=TK-Q7R8&photo=1", text: "Take the photo" },
    });
    expect(riderDeliveryPath({ made_id: "o1" }, true)).toBe("/trade-orders/o1?photo=1");
    expect(riderLine({ ...c, question: "TK-Q7R8: take the photo and it is delivered" })?.text).toBe("TK-Q7R8: take the photo and it is delivered");
    expect(voiceStateWords(c)).toBe("Waiting for the photo");
    expect(voiceTitle(c)).toBe("Delivered needs a photo");
  });

  it("leaves other commands to their own lines", () => {
    expect(riderLine(cmd({ made_kind: "sale" }))).toBeNull();
  });

  it("opens the delivery", () => {
    expect(voiceMadePath(step)).toBe("/trade-orders/o9");
    expect(voiceSeePath("delivery", "ref=TK-Q7R8")).toBe("/trade-orders?ref=TK-Q7R8");
    expect(voiceSeeWords("delivery", "ref=TK-Q7R8")).toBe("See the delivery");
    expect(voiceSeePath("delivery")).toBe("/trade-orders");
  });

  it("says where it was said", () => {
    expect(voiceWhere("/trade-orders")).toBe("deliveries");
    expect(voiceWhere("/trade-orders/o1")).toBe("web /trade-orders/o1");
    setVoicePlace({ path: "/trade-orders/o1", where: "delivery TK-Q7R8" });
    expect(voiceWhere("/trade-orders/o1")).toBe("delivery TK-Q7R8");
    expect(voiceWhere("/home")).toBe("web /home");
    setVoicePlace(null);
    expect(voiceWhere("/trade-orders/o1")).toBe("web /trade-orders/o1");
  });

  it("knows a rider's question, and which delivery it is about", () => {
    const which = cmd({ state: "unsorted", ask: "delivery", made_kind: "delivery_step", question: "Which one did you deliver?", choices: [{ label: "TK-Q7R8 · Yaba", value: "TK-Q7R8" }, { label: "Neither", value: "neither" }] });
    expect(riderQuestion(which)).toBe(true);
    expect(riderQuestion({ ...which, choices: [] })).toBe(false);
    expect(riderQuestion({ ...which, ask: "amount", made_kind: "sale" })).toBe(false);
    const cash = cmd({ state: "unsorted", ask: "cash", made_kind: "delivery_step", made_id: "o1", delivery: { ref: "TK-Q7R8", business: "Mama Put", step: "delivered", cash_kobo: 500000 }, choices: [{ label: "Type it", value: "type" }] });
    expect(riderQuestion(cash)).toBe(true);
    expect(questionFor(cash, "TK-Q7R8")).toBe(true);
    expect(questionFor(cash, "TK-L4M5")).toBe(false);
    expect(questionFor(which, "TK-Q7R8")).toBe(true);
    expect(questionFor({ delivery_ref: "TK-L4M5" }, "TK-Q7R8")).toBe(false);
    expect(questionFor({ delivery_ref: "TK-Q7R8" }, "TK-Q7R8")).toBe(true);
    // The rider's own order of it ends in "-D": the same delivery.
    expect(questionFor({ delivery_ref: "TK-Q7R8" }, "TK-Q7R8-D")).toBe(true);
    expect(riderRef("TK-Q7R8-D")).toBe("TK-Q7R8");
    expect(riderRef("TK-Q7R8-D4K")).toBe("TK-Q7R8");
    expect(riderRef("TK-Q7R8")).toBe("TK-Q7R8");
  });

  it("reads typed cash as the answer's words", () => {
    expect(cashWords("₦6,500")).toBe("6500");
    expect(cashWords(" 5000.50 ")).toBe("5000.50");
    expect(cashWords("five")).toBe("");
    expect(cashWords("0")).toBe("");
  });

  it("asks before Wrong one? tells the business", () => {
    expect(wrongAsk({ business: "Mama Put", ref: "TK-L4M5" })).toEqual({
      title: "Tell Mama Put TK-L4M5 was wrong?",
      body: "The customer was already told. Nothing is put back by itself: Mama Put is told and puts it right.",
      ok: "Tell Mama Put",
    });
  });
});
