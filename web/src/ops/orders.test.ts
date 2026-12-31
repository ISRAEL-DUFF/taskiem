import { describe, expect, it } from "vitest";
import type { OpsOrder, OpsOrderDelivery } from "./client";
import { deliveryWords, paid, whatHolds } from "./orders";
import { faultWords, mayAsk, runIn, runWords, service, startsWords, stepWords } from "./work";

const time = (s: string) => s;
const order = (over: Partial<OpsOrder> = {}): OpsOrder => ({
  reference: "AK-7QX4KD", kind: "order", status: "accepted", stage: "to_prepare", created_at: "t0", expires_at: null, decided_at: null, by_itself: false, completed_at: null, starts_at: null, returned_at: null,
  waitlist: false, price_changed: false, in_app: false, fulfilment: "delivery", forgotten: false, payment: "at_order", total_kobo: 500000, deposit_kobo: null, extra_kobo: 0, paid_kobo: 500000, paid_at: "t1", has_link: true,
  refunded_at: null, part_refunded_kobo: 0, refund_kobo: 0, payments: [], refunds: [], shares: { count: 0, paid: 0, late_count: 0, late_kobo: 0 }, deliveries: [], steps: [], desk: null, trade: null, messages: [], run: null, run_gone: false,
  ...over,
});
const ride = (over: Partial<OpsOrderDelivery>): OpsOrderDelivery => ({
  status: "offered", offered_at: "t2", expires_at: null, accepted_at: null, picked_up_at: null, arrived_at: null, delivered_at: null, finished_at: null, failed_at: null, why: "", fee_kobo: null, paid_how: "", proof: false, ...over,
});
const run = { id: "r", status: "failed", environment: "prod", started_at: "t1", ended_at: "t2", queue: "", last_at: "t2", fault: null, approval: null };

describe("what holds an order", () => {
  it("says why it was not sent", () => {
    expect(whatHolds(order(), time)).toEqual(["The business accepted it, and no rider in Taskiem has been given it."]);
    expect(whatHolds(order({ status: "paid", stage: "to_accept" }), time)).toEqual(["It is paid, and the business has not accepted it."]);
    expect(whatHolds(order({ status: "awaiting_payment", paid_kobo: 0, paid_at: null, expires_at: "t9" }), time)).toEqual(["The customer has not paid. It closes t9 if it is not."]);
    expect(whatHolds(order({ status: "awaiting_payment", paid_kobo: 200000 }), time)).toEqual(["The customer paid ₦2,000 of ₦5,000."]);
  });
  it("says what a rider did", () => {
    expect(whatHolds(order({ deliveries: [ride({ status: "failed", failed_at: "t3", why: "not_home" })] }), time)).toEqual(["Not delivered t3: nobody was there. No rider in Taskiem has it now."]);
    expect(whatHolds(order({ deliveries: [ride({})] }), time)).toEqual(["Offered to a rider t2: no answer yet."]);
    expect(whatHolds(order({ deliveries: [ride({ status: "delivered", delivered_at: "t4" })] }), time)).toEqual([]);
    expect(deliveryWords(ride({ status: "delivered", delivered_at: "t4", proof: true }), time)).toBe("Delivered t4, with proof");
  });
  it("says nothing of a rider for what has none", () => {
    expect(whatHolds(order({ kind: "booking" }), time)).toEqual([]);
    expect(whatHolds(order({ fulfilment: "pickup", stage: "ready" }), time)).toEqual(["It is ready, and waits for the customer to pick it up."]);
  });
  it("stops at how a closed one ended", () => {
    const x = order({ status: "refund_due", refund_kobo: 500000, deliveries: [ride({})] });
    expect(whatHolds(x, time)).toEqual(["It is over, and the business owes the customer ₦5,000. The business sends it back: Taskiem does not."]);
    expect(whatHolds(order({ status: "completed" }), time)).toEqual([]);
  });
  it("says what stopped its workflow", () => {
    const fault = { class: "credential", http: 401, connector: "opay@1", action: "pay", at: null };
    expect(whatHolds(order({ status: "received", stage: "new", run: { ...run, fault } }), time)[0]).toContain("OPay refused the business’s connection");
    expect(runWords({ ...run, status: "waiting", approval: "t5" }, time)).toBe("Waiting since t5 for someone in the business to approve it.");
  });
});

describe("a business's automation", () => {
  it("says what starts a workflow and how a step went", () => {
    expect(startsWords({ starts: ["storefront", "schedule"], tool: true })).toBe("Started by its page, or the clock, or someone asking the assistant");
    expect(startsWords({ starts: [], tool: false })).toBe("Started by hand");
    const step = { kind: "connector", connector: "opay@1", action: "charge_card", tries: 3, state: "StepFailed", at: "t1", due_at: null };
    expect(stepWords(step, time)).toBe("OPay, charge card: Failed, tried 3 times");
    expect(stepWords({ ...step, kind: "wait_signal", connector: "", action: "", tries: 1, state: "StepScheduled", due_at: "t2" }, time)).toBe("Wait signal: Waiting to go, until t2");
  });
  it("finds the run's id in what was pasted", () => {
    const id = "01932b1c-7c1e-7a00-8000-0123456789ab";
    expect(runIn(`https://taskiem.com/runs/${id}?step=2`)).toBe(id);
    expect(runIn("01932b1c")).toBe("");
  });
});

describe("words", () => {
  it("counts an order paid at once, which has no parts", () => {
    expect(paid(order({ paid_kobo: 0 }))).toBe(500000);
    expect(paid(order({ paid_kobo: 0, deposit_kobo: 100000 }))).toBe(100000);
    expect(paid(order({ paid_kobo: 0, paid_at: null }))).toBe(0);
  });
  it("has one for every kind of error", () => {
    const said = ["transient", "credential", "data", "schema_drift", "logic", "unknown_outcome"].map((c) => faultWords({ class: c, http: 0, connector: "", action: "", at: null }));
    expect(new Set(said).size).toBe(6);
    expect(said.join()).not.toContain("undefined");
    expect(service("sheets@2")).toBe("Sheets");
  });
  it("asks a business once a day", () => {
    const now = Date.parse("2026-12-28T12:00:00Z");
    expect(mayAsk(null, now)).toBe(true);
    expect(mayAsk("2026-12-27T13:00:00Z", now)).toBe(false);
    expect(mayAsk("2026-12-27T11:00:00Z", now)).toBe(true);
  });
});
