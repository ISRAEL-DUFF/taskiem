import { describe, expect, it } from "vitest";
import { attachmentLabel, byDay, cardHref, cardLine, cardSub, dayLabel, fileSize, fileURL, listTime, matchChats, merge, previewLine, quoteLine, type Conversation, type LinkMessage } from "./linkchat";

const msg = (id: string, at: string, extra: Partial<LinkMessage> = {}): LinkMessage => ({ id, link: "l1", mine: false, kind: "text", body: id, created_at: at, ...extra });

describe("the conversation with a linked business", () => {
  const now = new Date("2026-10-31T15:00:00");
  it("says a card in words, from either side", () => {
    expect(cardLine({ doc: "bill", event: "bill", reference: "INV-0042" }, false, "Dangote Stores")).toBe("Dangote Stores sent invoice INV-0042");
    expect(cardLine({ doc: "purchase", event: "accept", reference: "P-7QX4KD" }, true, "Dangote Stores")).toBe("You accepted order P-7QX4KD");
    expect(cardLine({ doc: "order", event: "new_thing", reference: "P-7QX4KD" }, true, "X")).toBe("You new thing order P-7QX4KD");
    // An order's steps read as sentences, the reference last.
    const step = (event: string) => cardLine({ doc: "purchase", event, reference: "P-7QX4KD" }, false, "Grace");
    expect(step("ready")).toBe("Grace prepared order P-7QX4KD");
    expect(step("dispatched")).toBe("Grace sent out order P-7QX4KD");
    expect(step("cancel_agreed")).toBe("Grace agreed to cancel order P-7QX4KD");
    expect(step("short")).toBe("Grace said some is missing from order P-7QX4KD");
    expect(cardSub({ doc: "bill", event: "queried", reference: "INV-1", amount_kobo: 2_500_000, note: "Two bags torn" })).toBe("₦25,000 · “Two bags torn”");
  });
  it("opens a card's document", () => {
    expect(cardHref({ doc: "order", event: "x", reference: "P-1", id: "o1" })).toBe("/trade-orders/o1");
    expect(cardHref({ doc: "purchase", event: "x", reference: "P-1", id: "p1" })).toBe("/purchases/p1");
    expect(cardHref({ doc: "invoice", event: "x", reference: "INV-1" })).toBe("/invoices/INV-1");
    expect(cardHref({ doc: "bill", event: "x", reference: "INV-1" })).toBe("/bills/INV-1");
  });
  it("previews a message", () => {
    expect(previewLine({ mine: true, kind: "text", body: "Hello" }, "D")).toBe("You: Hello");
    expect(previewLine({ mine: false, kind: "text", body: "Hello" }, "D")).toBe("Hello");
    // Quoted, whose it is is said over it.
    expect(quoteLine({ mine: true, kind: "text", body: "Hello" }, "D")).toBe("Hello");
    expect(quoteLine({ mine: false, kind: "text", body: "You: fine" }, "D")).toBe("You: fine");
    expect(previewLine({ mine: false, kind: "card", card: { doc: "bill", event: "bill", reference: "INV-1" } }, "D")).toBe("D sent invoice INV-1");
  });
  it("groups by day, and says the day", () => {
    expect(dayLabel("2026-10-31T09:00:00", now)).toBe("Today");
    expect(dayLabel("2026-10-30T23:00:00", now)).toBe("Yesterday");
    expect(dayLabel("2026-10-28T10:00:00", now)).toBe("Wednesday");
    expect(dayLabel("2026-09-01T10:00:00", now)).toBe("1 September 2026");
    expect(listTime("2026-10-31T09:05:00", now)).toBe("09:05");
    const days = byDay([msg("a", "2026-10-30T10:00:00"), msg("b", "2026-10-31T09:00:00"), msg("c", "2026-10-31T10:00:00")], now);
    expect(days.map((d) => [d.day, d.messages.length])).toEqual([
      ["Yesterday", 1],
      ["Today", 2],
    ]);
  });
  it("merges pages by id, oldest first", () => {
    const a = [msg("a", "2026-10-31T09:00:00"), msg("b", "2026-10-31T09:01:00")];
    const b = [msg("b", "2026-10-31T09:01:00", { read_at: "x" }), msg("c", "2026-10-31T09:02:00")];
    const m = merge(a, b);
    expect(m.map((x) => x.id)).toEqual(["a", "b", "c"]);
    expect(m[1]?.read_at).toBe("x");
  });
});

describe("files in the conversation", () => {
  it("says what came, in a word, with the caption", () => {
    expect(attachmentLabel({ kind: "photo", type: "image/jpeg", size: 1 })).toBe("Photo");
    expect(attachmentLabel({ kind: "voice", type: "audio/ogg", size: 1 })).toBe("Voice note");
    expect(attachmentLabel({ kind: "file", type: "application/pdf", size: 1, name: "waybill.pdf" })).toBe("waybill.pdf");
    expect(previewLine({ mine: false, kind: "text", attachment: { kind: "photo", type: "image/jpeg", size: 1 } }, "D")).toBe("Photo");
    expect(previewLine({ mine: true, kind: "text", body: "The bags", attachment: { kind: "photo", type: "image/jpeg", size: 1 } }, "D")).toBe("You: Photo: The bags");
  });
  it("sizes and streams it", () => {
    expect(fileSize(300)).toBe("1 KB");
    expect(fileSize(820 * 1024)).toBe("820 KB");
    expect(fileSize(1.4 * 1024 * 1024)).toBe("1.4 MB");
    expect(fileURL({ link: "L1", id: "M1" })).toBe("/v1/link-chats/L1/files/M1");
  });
});

describe("narrowing the chat list as the person types", () => {
  const conv = (link: string, name: string, last?: LinkMessage): Conversation => ({ link, business: "b" + link, name, state: "active", last, unread: 0, muted: false, archived: false, pinned: false, typing: false });
  const list = [
    conv("1", "Dangote Depot", msg("m1", "2026-10-31T10:00:00", { body: "Rice is back in stock" })),
    conv("2", "Ada's Bakery"),
    conv("3", "Danfo Logistics", msg("m3", "2026-10-30T09:00:00", { body: "Your delivery is on its way" })),
  ];
  it("matches from the first letter, by name", () => {
    expect(matchChats(list, "d").map((c) => c.link)).toEqual(["1", "3"]);
    expect(matchChats(list, "dan").map((c) => c.link)).toEqual(["1", "3"]);
    expect(matchChats(list, "danf").map((c) => c.link)).toEqual(["3"]);
    expect(matchChats(list, "ADA").map((c) => c.link)).toEqual(["2"]);
  });
  it("matches the last message too, and every word typed", () => {
    expect(matchChats(list, "rice").map((c) => c.link)).toEqual(["1"]);
    expect(matchChats(list, "dangote rice").map((c) => c.link)).toEqual(["1"]);
    expect(matchChats(list, "dangote delivery")).toEqual([]);
  });
  it("matches nothing for nothing typed", () => {
    expect(matchChats(list, "")).toEqual([]);
    expect(matchChats(list, "   ")).toEqual([]);
  });
});

describe("a receipt's line and how it was paid (§6.7)", () => {
  it("takes the server's note; says a voiding; words the method", async () => {
    const { cardLine, receiptMethod } = await import("./linkchat");
    expect(cardLine({ doc: "receipt", event: "issued", reference: "RCT-2026-0042", note: "Vedhub paid ₦1,400 by transfer" }, true, "Vedhub")).toBe("Vedhub paid ₦1,400 by transfer");
    expect(cardLine({ doc: "receipt", event: "voided", reference: "RCT-2026-0042" }, false, "Kola")).toBe("Receipt RCT-2026-0042 was voided");
    expect(cardLine({ doc: "credit", event: "issued", reference: "CRN-2026-0003", note: "Kept as credit.\nCredit note CRN-2026-0003" }, false, "Kola")).toBe("Kept as credit.");
    expect(receiptMethod({ method: "transfer", method_detail: "Wema Bank" })).toBe("Bank transfer, Wema Bank");
    expect(receiptMethod({ method: "wallet", method_detail: "x" })).toBe("Taskiem wallet");
  });
  it("says Paid in full when nothing is left, else what is still to pay", async () => {
    const { receiptFacts } = await import("./linkchat");
    const r = { invoice_number: "INV-0008", order_reference: "P-F8N6E3", method: "transfer", method_detail: "Wema Bank", left_kobo: 0 };
    expect(receiptFacts(r)).toBe("INV-0008 · order P-F8N6E3 · Paid by Bank transfer, Wema Bank · Paid in full");
    expect(receiptFacts({ ...r, order_reference: undefined, left_kobo: 60000 })).toBe("INV-0008 · Paid by Bank transfer, Wema Bank · ₦600 still to pay");
    expect(receiptFacts({ ...r, voided: true, void_reason: "the match was undone" })).toBe("INV-0008 · order P-F8N6E3 · Paid by Bank transfer, Wema Bank · Voided: the match was undone");
  });
  it("gives the PDF to both sides: the seller's own, the buyer's through the link", async () => {
    const { paperPDF } = await import("./linkchat");
    const receipt = { receipt: { id: "r 1" } as never };
    const credit = { credit: { id: "c1" } as never };
    expect(paperPDF(receipt, true, "L1")).toBe("/v1/receipts/r%201/pdf");
    expect(paperPDF(credit, true, "L1")).toBe("/v1/credit-notes/c1/pdf");
    expect(paperPDF(receipt, false, "L 1")).toBe("/v1/link-chats/L%201/receipts/r%201/pdf");
    expect(paperPDF(credit, false, "L1")).toBe("/v1/link-chats/L1/credit-notes/c1/pdf");
    expect(paperPDF({}, false, "L1")).toBe("");
    expect(paperPDF(receipt, false, "")).toBe("");
  });
});
