import { describe, expect, it } from "vitest";
import {
  itemsWords,
  sendAgainAsk,
  sendAgainRequest,
  sentWords,
  waitingRow,
  type WaitingDraft,
} from "./waitingorders";

const draft = (o: Partial<WaitingDraft>): WaitingDraft => ({
  id: "d1",
  chat_id: "c1",
  status: "asked",
  lines: [{ name: "Chapman", quantity: 2, price_kobo: 150000 }],
  delivery_kobo: 0,
  items_kobo: 300000,
  total_kobo: 300000,
  questions: 0,
  ready: true,
  version: 4,
  by_reader: false,
  created_at: "2026-12-10T09:00:00Z",
  updated_at: "2026-12-10T09:00:00Z",
  to_confirm: true,
  customer_name: "Bola Ade",
  ...o,
});

const now = new Date(2026, 11, 10, 18, 30);
const today = new Date(2026, 11, 10, 18, 3).toISOString();
const yesterday = new Date(2026, 11, 9, 9, 10).toISOString();

describe("Waiting for the customer", () => {
  it("counts the things on the order", () => {
    expect(itemsWords(1)).toBe("1 item");
    expect(itemsWords(3)).toBe("3 items");
  });

  it("says when it went, in the line's case", () => {
    expect(sentWords(today, now)).toBe("sent today, 18:03");
    expect(sentWords(yesterday, now)).toBe("sent yesterday, 09:10");
    expect(sentWords(undefined, now)).toBe("");
  });

  it("is waiting while the customer has the order as it is", () => {
    const r = waitingRow(draft({ asked_at: today }), now);
    expect(r).toEqual({
      id: "d1",
      name: "Bola Ade",
      to: "/chat?with=c-c1",
      state: "waiting",
      stateWords: "Waiting",
      sub: "1 item · sent today, 18:03",
      total: "₦3,000",
    });
  });

  it("is changed once the order changed after it went", () => {
    const r = waitingRow(
      draft({
        asked_at: today,
        changed_since_sent: true,
        lines: [
          { name: "Chapman", quantity: 3, price_kobo: 150000 },
          { name: "Crate", quantity: 1, price_kobo: 50000, own: true },
        ],
        total_kobo: 500000,
      }),
      now,
    );
    expect(r.state).toBe("changed");
    expect(r.stateWords).toBe("Changed since you sent it");
    expect(r.sub).toBe("2 items · sent today, 18:03");
    expect(r.total).toBe("₦5,000");
  });

  it("names a customer it does not know as a customer", () => {
    const r = waitingRow(draft({ customer_name: undefined }), now);
    expect(r.name).toBe("A customer");
    expect(r.sub).toBe("1 item");
  });

  it("asks before sending again, saying what goes", () => {
    expect(sendAgainAsk(draft({ total_kobo: 450000 }))).toEqual({
      title: "Send the order to Bola Ade again?",
      body: "They get it as it is now: 1 item, ₦4,500 in all. Their yes confirms it.",
      ok: "Send again",
    });
    expect(sendAgainAsk(draft({ customer_name: "" })).title).toBe(
      "Send the order to the customer again?",
    );
  });

  it("sends again with the draft's ask, on the version shown", () => {
    expect(sendAgainRequest(draft({ id: "a/b", version: 7 }))).toEqual({
      path: "/v1/order-drafts/a%2Fb/ask",
      body: { version: 7 },
    });
  });
});
