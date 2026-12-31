import { describe, expect, it } from "vitest";
import {
  canCancel,
  type ActionOptions,
  paystackLine,
  formRails,
  ORDER_FILTERS,
  ORDER_STATUS,
  BOOKING_PAYMENT_CHOICES,
  actionForm,
  actionProblem,
  actionRequest,
  customerLine,
  formURL,
  isMasked,
  itemsSummary,
  lineExtras,
  orderStatus,
  isShopOrder,
  orderTotal,
  orderWhat,
  ordersPath,
  paymentChoices,
  priceChangeLine,
  paymentSummary,
  refundDue,
  refundLine,
  refundWaits,
  tradeRefundLine,
  waitsForOwner,
  relativeAge,
  ridersCarry,
  setupRequest,
  telLink,
  timeLeft,
  whatsappLink,
  type StorefrontAction,
  deciderWords,
} from "./orders";

const order: StorefrontAction = {
  kind: "order",
  enabled: false,
  label: "Order now",
  payment: "after_accept",
  options: { pickup: true },
  workflow_id: "wf-1",
};

describe("setting a form up", () => {
  it("instantiates the form's template, named for it", () => {
    expect(setupRequest("order")).toEqual({
      path: "/v1/templates/storefront-order/instantiate",
      body: { params: {}, name: "Storefront orders" },
    });
    expect(setupRequest("enquiry")).toEqual({
      path: "/v1/templates/storefront-enquiry/instantiate",
      body: { params: {}, name: "Storefront questions" },
    });
    expect(setupRequest("callback").body.name).toBe("Storefront call-backs");
    expect(setupRequest("callback").path).toBe(
      "/v1/templates/storefront-callback/instantiate",
    );
    expect(setupRequest("booking")).toEqual({
      path: "/v1/templates/storefront-booking/instantiate",
      body: { params: {}, name: "Storefront bookings" },
    });
  });
});

describe("a form's settings", () => {
  it("round-trips an order's settings", () => {
    const f = actionForm({
      ...order,
      options: {
        connection: "shop",
        pickup: true,
        delivery: true,
        delivery_note: "Yaba only",
      },
    });
    expect(actionRequest("order", { ...f, enabled: true })).toEqual({
      enabled: true,
      label: "Order now",
      payment: "after_accept",
      options: {
        connection: "shop",
        pickup: true,
        delivery: true,
        delivery_note: "Yaba only",
      },
    });
  });

  it("leaves out empty options and a note without delivery", () => {
    const f = {
      ...actionForm(order),
      connection: "  ",
      deliveryNote: "Yaba only",
      label: " Buy ",
    };
    expect(actionRequest("order", f)).toEqual({
      enabled: false,
      label: "Buy",
      payment: "after_accept",
      options: { pickup: true },
    });
  });

  it("sends a hire's delivery and areas, keeping its deposit and late fee", () => {
    const f = actionForm({
      ...order,
      kind: "hire",
      label: "Hire now",
      options: { pickup: true, deposit_percent: 30, late_fee_kobo: 500000 } as ActionOptions,
    });
    const out = actionRequest("hire", { ...f, delivery: true, deliveryNote: " Lagos only ", zones: [{ name: "Yaba", fee: "2,000" }] });
    expect(out.payment).toBe("after_accept");
    expect(out.options).toEqual({
      pickup: true,
      delivery: true,
      delivery_note: "Lagos only",
      zones: [{ name: "Yaba", fee_kobo: 200000 }],
      deposit_percent: 30,
      late_fee_kobo: 500000,
    });
    // Delivery turned off takes its note and areas with it.
    expect(actionRequest("hire", { ...f, delivery: false, zones: [{ name: "Yaba", fee: "2,000" }] }).options).toEqual({
      pickup: true,
      deposit_percent: 30,
      late_fee_kobo: 500000,
    });
    expect(actionProblem("hire", { ...f, enabled: true, pickup: false, delivery: false })).toBe("Choose pickup, delivery or both.");
  });

  it("keeps a space's, tickets', class's or quote's payment and options as they came", () => {
    for (const kind of ["space", "tickets", "class", "quote"] as const) {
      const f = actionForm({
        ...order,
        kind,
        label: "Book",
        payment: "at_order",
        options: { deposit_percent: 50, connection: "paystack" } as ActionOptions,
      });
      const out = actionRequest(kind, { ...f, label: " Book a room " });
      expect(out).toEqual({
        enabled: f.enabled,
        label: "Book a room",
        payment: "at_order",
        options: { deposit_percent: 50, connection: "paystack" },
      });
      // Where its money goes is chosen here; the rest is kept.
      expect(actionRequest(kind, { ...f, connection: "iswallet/taskiem" }).options).toEqual({ deposit_percent: 50, connection: "iswallet/taskiem" });
    }
  });

  it("sends no payment or options for a question or call-back", () => {
    const f = {
      ...actionForm({ ...order, kind: "enquiry", label: "Ask" }),
      payment: "at_order" as const,
      delivery: true,
    };
    expect(actionRequest("enquiry", f)).toEqual({
      enabled: false,
      label: "Ask",
      payment: "none",
      options: {},
    });
  });

  it("names what the server would refuse", () => {
    const f = actionForm(order);
    expect(actionProblem("order", f)).toBeNull();
    expect(actionProblem("order", { ...f, label: "x".repeat(41) })).toMatch(
      /40 characters/,
    );
    expect(
      actionProblem("order", { ...f, deliveryNote: "x".repeat(121) }),
    ).toMatch(/120 characters/);
    expect(
      actionProblem("order", {
        ...f,
        enabled: true,
        pickup: false,
        delivery: false,
      }),
    ).toMatch(/pickup, delivery/);
    expect(
      actionProblem("enquiry", {
        ...f,
        pickup: false,
        deliveryNote: "x".repeat(200),
      }),
    ).toBeNull();
  });

  it("sends a booking's payment, connection and deposit", () => {
    const booking: StorefrontAction = {
      kind: "booking",
      enabled: true,
      label: "Book",
      payment: "at_order",
      options: { connection: "shop", deposit_percent: 30 },
      workflow_id: "wf-2",
    };
    const f = actionForm(booking);
    expect(f.deposit).toBe("30");
    expect(actionRequest("booking", f)).toEqual({
      enabled: true,
      label: "Book",
      payment: "at_order",
      options: { connection: "shop", deposit_percent: 30 },
    });
    // Blank is the full price; paying at the appointment drops the online options.
    expect(actionRequest("booking", { ...f, deposit: "" }).options).toEqual({
      connection: "shop",
    });
    expect(
      actionRequest("booking", { ...f, payment: "none", pickup: true }),
    ).toEqual({ enabled: true, label: "Book", payment: "none", options: {} });
    // Keeping the deposit on a customer's cancellation, only when paying online.
    expect(
      actionForm({ ...booking, options: { cancel_refund: "keep_deposit" } })
        .keepDeposit,
    ).toBe(true);
    expect(
      actionRequest("booking", { ...f, keepDeposit: true }).options
        .cancel_refund,
    ).toBe("keep_deposit");
    expect(
      actionRequest("booking", { ...f, keepDeposit: true, payment: "none" })
        .options,
    ).toEqual({});
  });

  it("sends an order's deposit, and holds it to 1 to 100 per cent", () => {
    const f = actionForm({
      kind: "order",
      enabled: false,
      label: "Order",
      payment: "after_accept",
      options: { deposit_percent: 40 },
      workflow_id: null,
    });
    expect(f.deposit).toBe("40");
    expect(actionRequest("order", f).options?.deposit_percent).toBe(40);
    // Blank, or the full price, sends no deposit.
    expect(
      actionRequest("order", { ...f, deposit: "" }).options,
    ).not.toHaveProperty("deposit_percent");
    expect(actionProblem("order", { ...f, deposit: "100" })).toBeNull();
    expect(actionProblem("order", { ...f, deposit: "0" })).toMatch(/1 to 100/);
  });

  it("holds a deposit to 1 to 100 per cent", () => {
    const f = actionForm({
      kind: "booking",
      enabled: false,
      label: "Book",
      payment: "after_accept",
      options: {},
      workflow_id: null,
    });
    expect(actionProblem("booking", f)).toBeNull();
    expect(actionProblem("booking", { ...f, deposit: "100" })).toBeNull();
    expect(actionProblem("booking", { ...f, deposit: "1" })).toBeNull();
    for (const bad of ["0", "101", "12.5", "half"])
      expect(actionProblem("booking", { ...f, deposit: bad })).toMatch(
        /1 to 100/,
      );
    // No deposit when paying at the appointment.
    expect(
      actionProblem("booking", { ...f, payment: "none", deposit: "0" }),
    ).toBeNull();
  });

  it("words a booking's payment choices for appointments", () => {
    expect(BOOKING_PAYMENT_CHOICES.map((c) => c.label)).toEqual([
      "Pay when booking",
      "Pay after I confirm",
      "Pay at the appointment",
    ]);
    expect(paymentChoices("booking")).toBe(BOOKING_PAYMENT_CHOICES);
    expect(paymentChoices("order")[0]?.label).toMatch(/after you accept/);
  });

  it("links to the public form", () => {
    expect(formURL("https://mama.taskiem.page", "order")).toBe(
      "https://mama.taskiem.page/a/order",
    );
    expect(formURL("https://mama.taskiem.page/", "callback")).toBe(
      "https://mama.taskiem.page/a/callback",
    );
  });
});

describe("cancelling an order from its page", () => {
  it("cancels one taken, and a paid ticket or class place while it is new", () => {
    for (const status of ["accepted", "awaiting_payment", "paid", "price_changed"]) expect(canCancel({ kind: "order", status })).toBe(true);
    expect(canCancel({ kind: "order", status: "received" })).toBe(false); // declined instead
    expect(canCancel({ kind: "tickets", status: "received" })).toBe(true);
    expect(canCancel({ kind: "class", status: "received" })).toBe(true);
    expect(canCancel({ kind: "tickets", status: "refund_due" })).toBe(false);
    expect(canCancel({ kind: "booking", status: "accepted" })).toBe(false);
    expect(canCancel({ kind: "trade", status: "accepted" })).toBe(false);
  });
});

describe("order statuses", () => {
  it("labels and colours every status", () => {
    for (const s of Object.keys(ORDER_STATUS)) {
      const v = orderStatus(s);
      expect(v.label).not.toBe("");
      expect(["ok", "info", "warn", "danger", "muted"]).toContain(v.tone);
    }
    expect(orderStatus("refund_due")).toEqual({
      label: "Refund due",
      tone: "danger",
    });
    expect(orderStatus("completed").tone).toBe("ok");
    expect(orderStatus("received").tone).toBe("warn");
  });

  it("shows an unknown status in words", () => {
    expect(orderStatus("on_hold")).toEqual({ label: "on hold", tone: "muted" });
  });

  it("asks the API for the filter's status", () => {
    expect(ordersPath("open")).toBe("/v1/storefront/orders?status=open");
    expect(ordersPath("all", "f1")).toBe("/v1/storefront/orders?front=f1");
    expect(ordersPath("open", "f1")).toBe(
      "/v1/storefront/orders?status=open&front=f1",
    );
    expect(ordersPath("")).toBe("/v1/storefront/orders?status=open");
    expect(ordersPath("all")).toBe("/v1/storefront/orders");
    expect(ordersPath("all", "", 200)).toBe("/v1/storefront/orders?limit=200");
    expect(ordersPath("refund_due")).toBe(
      "/v1/storefront/orders?status=refund_due",
    );
    expect(ORDER_FILTERS.map((f) => f.label)).toEqual([
      "Open",
      "All",
      "Completed",
      "Declined",
      "Expired",
      "Refund due",
      "New prices to confirm",
      "Cancelled",
      "No-show",
      "Refunded",
    ]);
  });

  it("labels the booking and price statuses", () => {
    expect(orderStatus("no_show")).toEqual({ label: "No-show", tone: "muted" });
    expect(orderStatus("price_changed")).toEqual({
      label: "Waiting for the customer to confirm new prices",
      tone: "warn",
    });
  });
});

describe("ages", () => {
  const now = Date.parse("2026-10-20T12:00:00Z");
  const ago = (s: number) => new Date(now - s * 1000).toISOString();
  it("says how long ago", () => {
    expect(relativeAge(ago(10), now)).toBe("just now");
    expect(relativeAge(ago(-30), now)).toBe("just now");
    expect(relativeAge(ago(5 * 60), now)).toBe("5 min ago");
    expect(relativeAge(ago(3600), now)).toBe("1 hour ago");
    expect(relativeAge(ago(5 * 3600), now)).toBe("5 hours ago");
    expect(relativeAge(ago(30 * 3600), now)).toBe("yesterday");
    expect(relativeAge(ago(3 * 86400), now)).toBe("3 days ago");
    expect(relativeAge(ago(30 * 86400), now)).toBe("20 Sept 2026");
    expect(relativeAge("not a date", now)).toBe("");
  });

  it("says how long is left", () => {
    expect(timeLeft(new Date(now + 5 * 60_000).toISOString(), now)).toBe(
      "in 5 min",
    );
    expect(timeLeft(new Date(now + 3 * 3600_000).toISOString(), now)).toBe(
      "in 3 hours",
    );
    expect(timeLeft(new Date(now - 1000).toISOString(), now)).toBe("now");
  });
});

describe("an order as the list reads it", () => {
  it("summarises the basket", () => {
    expect(
      itemsSummary([
        { name: "Jollof rice", quantity: 2 },
        { name: "Chapman", quantity: 1 },
        { quantity: 3 },
      ]),
    ).toBe("2 × Jollof rice, 1 × Chapman");
    expect(itemsSummary(null)).toBe("");
  });

  it("shows a line's choices and the buyer's note", () => {
    expect(
      lineExtras({
        name: "Jollof rice",
        options: [
          { name: "Size", choice: "Large" },
          { name: "Extras", choice: "Plantain", price_kobo: 30000 },
        ],
        note: "no pepper",
      }),
    ).toBe("Large, Plantain · Note: no pepper");
    expect(lineExtras({ name: "Chapman" })).toBe("");
  });

  it("says how the customer pays", () => {
    expect(
      paymentSummary({ kind: "order", payment: "after_accept", paid_at: null }),
    ).toBe("Pays after you accept · not paid");
    expect(
      paymentSummary({
        kind: "order",
        payment: "at_order",
        paid_at: "2026-10-20T12:00:00Z",
      }),
    ).toBe("Pays when ordering · paid");
    // Its deposit paid is not the whole of it.
    expect(paymentSummary({ kind: "order", payment: "at_order", paid_at: "2026-10-20T12:00:00Z", deposit_kobo: 300000, paid_kobo: 300000, total_kobo: 1000000 })).toContain(
      "₦3,000 paid, ₦7,000 still to pay",
    );
    expect(paymentSummary({ kind: "order", payment: "none" })).toBe(
      "No online payment",
    );
    expect(paymentSummary({ kind: "enquiry", payment: "after_accept" })).toBe(
      "No online payment",
    );
    const paid_at = "2026-12-20T12:00:00Z";
    expect(paymentSummary({ kind: "order", payment: "none", paid_at, paid_by: "cash" })).toBe("Paid in cash");
    expect(paymentSummary({ kind: "order", payment: "none", paid_at, paid_by: "transfer" })).toBe("Paid");
    expect(refundLine(500000, "cash")).toContain("They paid in cash");
    expect(refundLine(500000, "other")).not.toContain("bank transfer");
  });

  it("treats an order made in the app or in a chat as any order", () => {
    for (const kind of ["app", "chat"] as const) {
      expect(orderTotal({ kind, total_kobo: 300000 })).toBe("₦3,000");
      expect(paymentSummary({ kind, payment: "after_accept", paid_at: "2026-12-24T07:30:00Z" })).toBe("Pays after you accept · paid");
      expect(ridersCarry(kind)).toBe(true);
    }
    expect(ridersCarry("trade")).toBe(true);
    expect(isShopOrder("trade")).toBe(false);
    expect(ridersCarry("booking")).toBe(false);
  });

  it("shows a booking's service and time instead of a basket", () => {
    const booking = {
      kind: "booking" as const,
      basket: null,
      service_name: "Haircut",
      starts_at: "2026-10-24T09:30:00Z",
      total_kobo: 0,
    };
    expect(orderWhat(booking)).toBe("Haircut · Sat 24 Oct, 10:30");
    expect(
      orderWhat({ kind: "order", basket: [{ name: "Chapman", quantity: 2 }] }),
    ).toBe("2 × Chapman");
    expect(orderTotal(booking)).toBe("Price on the day");
    expect(orderTotal({ ...booking, total_kobo: 500000 })).toBe("₦5,000");
    expect(orderTotal({ kind: "enquiry", total_kobo: 0 })).toBe("—");
  });

  it("says how a booking is paid", () => {
    expect(paymentSummary({ kind: "booking", payment: "none" })).toBe(
      "Pays at the appointment",
    );
    expect(
      paymentSummary({
        kind: "booking",
        payment: "at_order",
        paid_at: null,
        deposit_kobo: 150000,
      }),
    ).toBe("Pays when booking · deposit ₦1,500 · not paid");
    expect(
      paymentSummary({
        kind: "booking",
        payment: "after_accept",
        paid_at: "2026-10-20T12:00:00Z",
      }),
    ).toBe("Pays after you confirm · paid");
  });

  it("shows the new prices", () => {
    expect(priceChangeLine({ basket: [], total_kobo: 520000 })).toBe(
      "New total ₦5,200.",
    );
    expect(
      priceChangeLine({ basket: [], total_kobo: 520000, gone: ["Chapman"] }),
    ).toBe("New total ₦5,200. No longer offered: Chapman.");
    expect(priceChangeLine(null)).toBe("");
  });

  it("owes back what was paid, not the order's total", () => {
    expect(refundDue({ refund_due_kobo: 300000, total_kobo: 1050000 })).toBe(300000);
    expect(refundDue({ refund_due_kobo: 0, total_kobo: 1050000 })).toBe(0);
    expect(refundDue({ deposit_kobo: 500000, total_kobo: 1050000 })).toBe(500000);
  });
  it("says what to refund", () => {
    expect(refundLine(450000)).toBe(
      "₦4,500 is due back to the customer. Refund it here through Paystack, or refund it yourself in Paystack.",
    );
    expect(refundLine(450000, "transfer")).toContain(
      "send it back from your bank, then mark it refunded",
    );
    expect(refundLine(450000, "card")).toContain("through Paystack");
  });
});

describe("the customer, masked or shown", () => {
  it("knows a masked value", () => {
    expect(isMasked("A•••")).toBe(true);
    expect(isMasked("•••4567")).toBe(true);
    expect(isMasked("Ada")).toBe(false);
    expect(isMasked(undefined)).toBe(false);
  });

  it("shows the masked name and phone", () => {
    expect(customerLine({ name: "A•••", phone: "•••4567" })).toBe(
      "A••• · •••4567",
    );
    expect(customerLine({})).toBe("—");
  });

  it("links a shown phone, never a masked one", () => {
    expect(telLink("+234 803 123 4567")).toBe("tel:+2348031234567");
    expect(telLink("•••4567")).toBeNull();
    expect(whatsappLink("0803 123 4567")).toBe("https://wa.me/2348031234567");
    expect(whatsappLink("+2348031234567")).toBe("https://wa.me/2348031234567");
    expect(whatsappLink("•••4567")).toBeNull();
    expect(whatsappLink("")).toBeNull();
  });
});

describe("the storefront's Paystack", () => {
  it("says whether payments are real", () => {
    expect(paystackLine(undefined)).toBe(
      "Connect Paystack so customers can pay.",
    );
    expect(paystackLine({ status: "active", mode: "test" })).toContain(
      "practice, not real money",
    );
    expect(paystackLine({ status: "active", mode: "live" })).toContain(
      "real money into this Paystack account",
    );
    expect(paystackLine({ status: "expired" })).toContain("connect it again");
  });

  it("offers a form Paystack and any rail that takes bank transfers", () => {
    const rails = formRails(
      [
        {
          connector: "paystack",
          name: "main",
          environment: "prod",
          status: "active",
        },
        {
          connector: "iswallet",
          name: "taskiem",
          environment: "prod",
          status: "active",
        },
        {
          connector: "moniepoint",
          name: "main",
          environment: "prod",
          status: "active",
        },
        {
          connector: "paystack",
          name: "main",
          environment: "dev",
          status: "active",
        },
      ],
      [
        {
          id: "paystack",
          name: "Paystack",
          capabilities: ["collect_link", "collect_transfer"],
        },
        {
          id: "iswallet",
          name: "iswallet",
          capabilities: ["collect_transfer"],
        },
        {
          id: "moniepoint",
          name: "Moniepoint",
          capabilities: ["collect_link"],
        },
      ],
    );
    expect(rails).toEqual([
      {
        value: "main",
        label: "main (Paystack: card or bank transfer)",
        card: true,
      },
      {
        value: "iswallet/taskiem",
        label: "Your Taskiem wallet (bank transfer)",
        card: false,
      },
    ]);
  });
});

describe("a linked business's order it paid for", () => {
  const o = (trade_pay?: "to_pay" | "paid" | "refund_due" | "refund_short" | "refund_by_hand") => ({ kind: "trade" as const, payment: "none" as const, status: "refund_due" as const, trade_pay });
  it("says whether it is paid", () => {
    expect(paymentSummary(o("to_pay"))).toBe("Pays before you prepare it · not paid");
    expect(paymentSummary(o("paid"))).toBe("Pays before you prepare it · paid");
    expect(paymentSummary(o())).toBe("Not paid yet");
    expect(orderTotal({ kind: "trade", total_kobo: 1200000 })).toBe("₦12,000");
  });
  it("says what is paid of an order paid in part", () => {
    const part = { kind: "order" as const, payment: "none" as const, paid_kobo: 500000, total_kobo: 750000 };
    expect(paymentSummary(part)).toBe("₦5,000 paid, ₦2,500 still to pay");
    expect(paymentSummary({ ...part, payment: "after_accept" })).toBe("Pays after you accept · ₦5,000 paid, ₦2,500 still to pay");
    expect(paymentSummary({ ...part, paid_kobo: 0 })).toBe("No online payment");
  });
  it("waits for the owner only when the refund needs them", () => {
    expect(refundWaits(o("refund_due"))).toBe(false);
    expect(refundWaits(o("refund_short"))).toBe(true);
    expect(refundWaits(o("refund_by_hand"))).toBe(true);
    expect(refundWaits(o())).toBe(true);
    expect(waitsForOwner({ status: "received" })).toBe(true);
    expect(waitsForOwner({ status: "awaiting_payment", trade_pay: "to_pay" })).toBe(false);
  });
  it("never sends the owner to Paystack", () => {
    for (const p of ["refund_due", "refund_short", "refund_by_hand"] as const) expect(tradeRefundLine(5_600_000, p)).not.toContain("Paystack");
    expect(tradeRefundLine(5_600_000, "refund_due")).toBe("₦56,000 is on its way back to them from your wallet.");
  });
});

describe("who decided an order", () => {
  it("names a person, says the rider, and never shows an id", () => {
    expect(deciderWords("Ada")).toBe(" by Ada");
    expect(deciderWords("rider:01a2c1cf-2ba8-7932-9696-4f6831d1b1c1")).toBe(" by the rider");
    expect(deciderWords("user:01a2c1cf-2ba8-7932-9696-4f6831d1b1c1")).toBe("");
  });
});
