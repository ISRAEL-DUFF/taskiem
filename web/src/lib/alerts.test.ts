import { describe, expect, it } from "vitest";
import {
  ago,
  notForInvoiceReply,
  pinLink,
  proofWords,
  reorderTotal,
  reorderWords,
  shownAlerts,
  type ChatAlert,
} from "./alerts";

describe("alerts", () => {
  it("says how long ago", () => {
    const now = Date.parse("2026-11-07T10:00:00Z");
    expect(ago("2026-11-07T09:59:30Z", now)).toBe("Just now");
    expect(ago("2026-11-07T09:58:00Z", now)).toBe("2 min ago");
    expect(ago("2026-11-07T07:00:00Z", now)).toBe("3 h ago");
    expect(ago("2026-11-06T08:00:00Z", now)).toBe("Yesterday");
    expect(ago("2026-11-01T08:00:00Z", now)).toBe("1 Nov");
  });
  it("words a reorder", () => {
    const r = {
      link: "l",
      supplier: "Bayo Rice Mills",
      seller_item_id: "p1",
      quantity: 20,
      price_kobo: 7_800_000,
    };
    expect(reorderWords(r)).toBe("Reorder 20 from Bayo Rice Mills");
    expect(reorderTotal(r)).toBe("20 × ₦78,000 = ₦1,560,000");
  });
  it("leaves out those dealt with", () => {
    const a = (key: string) =>
      ({ key, kind: "overdue", at: "", title: "", line: "" }) as ChatAlert;
    expect(
      shownAlerts([a("x"), a("y")], new Set(["x"])).map((x) => x.key),
    ).toEqual(["y"]);
    expect(shownAlerts(undefined, new Set())).toEqual([]);
  });

  it("says which proof was read by the phone and which was sent", () => {
    expect(
      proofWords({ mark: "said_by_rider", photo_source: "camera" }),
    ).toEqual({
      where: "Location sent by the rider (a pin they placed)",
      photo: "Photo taken in the app",
    });
    expect(
      proofWords({ mark: "confirmed_at_door", photo_source: "sent" }).where,
    ).toContain("read by the rider's phone, at the door");
    expect(proofWords({}).where).toBeUndefined();
    expect(proofWords({ signed: true }).signed).toBe("Signed by the customer");
    expect(proofWords({}).signed).toBeUndefined();
    expect(pinLink({ lat: 6.4281, lng: 3.4219, source: "device" })).toBe(
      "https://www.google.com/maps?q=6.428,3.422",
    );
  });

  it("offers Not for an invoice on a payment card that carries it, to those who match money", () => {
    const card = {
      key: "unmatched:e1",
      kind: "unmatched",
      at: "",
      title: "",
      line: "",
      not_for_invoice: "mx1.abc",
    } as ChatAlert;
    const all = () => true;
    expect(notForInvoiceReply(card, all)).toBe("mx1.abc");
    expect(notForInvoiceReply(card, (w) => w !== "invoice.manage")).toBe(
      undefined,
    );
    expect(
      notForInvoiceReply({ ...card, not_for_invoice: undefined }, all),
    ).toBe(undefined);
    expect(notForInvoiceReply({ ...card, kind: "overdue" }, all)).toBe(
      undefined,
    );
  });
});
