import { describe, expect, it } from "vitest";
import {
  checkoutBody,
  checkoutMissing,
  checkoutTotal,
  checkoutWays,
  deliveryFee,
  deliveryWords,
  firstChoice,
  offersWay,
  placeLine,
  zoneLabel,
  type SellerCheckout,
} from "./sellercheckout";

const none: SellerCheckout = { pickup: false, delivery: false, zones: [], pickup_places: [], deliver_to: { address: "", phone: "" } };
const yaba = { name: "Yaba", fee_kobo: 250_000, from: "Ojota depot" };
const lekki = { name: "Lekki", fee_kobo: 0 };
const mill = { id: "p1", name: "Ikeja mill", address: "4 Mill Road", pickup: true, zones: [] };
const depot = { id: "p2", name: "Ojota depot", address: "12 Ojota Road", pickup: true, zones: ["Yaba"] };
const both: SellerCheckout = {
  pickup: true,
  delivery: true,
  zones: [yaba, lekki],
  pickup_places: [mill, depot],
  deliver_to: { address: "14 Herbert Macaulay Way", phone: "0803 123 4567" },
};

describe("seller checkout", () => {
  it("offers nothing when the seller turned neither on: nothing asked, nothing sent", () => {
    expect(checkoutWays(none)).toEqual([]);
    expect(offersWay(none)).toBe(false);
    expect(offersWay(null)).toBe(false);
    const ch = firstChoice(none);
    expect(ch.way).toBe("");
    expect(checkoutMissing(none, ch)).toBe("");
    expect(checkoutBody(none, ch)).toEqual({});
    expect(checkoutTotal(1000, none, ch)).toBe(1000);
  });

  it("starts on the one way offered, else delivery with a saved address, else pickup", () => {
    expect(firstChoice({ ...none, pickup: true }).way).toBe("pickup");
    expect(firstChoice({ ...none, delivery: true }).way).toBe("delivery");
    expect(firstChoice(both).way).toBe("delivery");
    expect(firstChoice(both).typing).toBe(false);
    const fresh = firstChoice({ ...both, deliver_to: { address: "", phone: "" } });
    expect(fresh.way).toBe("pickup");
    expect(fresh.typing).toBe(true);
    // One area: chosen for it.
    expect(firstChoice({ ...both, zones: [yaba] }).zone).toBe("Yaba");
    expect(firstChoice(both).zone).toBe("");
  });

  it("adds the area's fee to the total for a delivery only", () => {
    const ch = { ...firstChoice(both), zone: "Yaba" };
    expect(deliveryFee(both, ch)).toBe(250_000);
    expect(checkoutTotal(12_800_000, both, ch)).toBe(13_050_000);
    expect(deliveryFee(both, { ...ch, way: "pickup" })).toBe(0);
    expect(deliveryFee(both, { ...ch, zone: "Lekki" })).toBe(0);
  });

  it("says what still stops Place order", () => {
    const ch = firstChoice(both);
    expect(checkoutMissing(both, ch)).toBe("Choose a delivery area.");
    expect(checkoutMissing(both, { ...ch, zone: "Yaba" })).toBe("");
    expect(checkoutMissing(both, { ...ch, zone: "Yaba", typing: true, address: "  " })).toBe("Add your delivery address.");
    expect(checkoutMissing(both, { ...ch, way: "pickup" })).toBe("Choose where you pick it up.");
    expect(checkoutMissing(both, { ...ch, way: "pickup", placeId: "p2" })).toBe("");
    expect(checkoutMissing({ ...both, pickup_places: [] }, { ...ch, way: "pickup" })).toBe("");
    expect(checkoutMissing({ ...both, zones: [] }, ch)).toBe("");
    expect(checkoutMissing(both, { ...ch, way: "" })).toBe("Choose pickup or delivery.");
  });

  it("sends the way, the place, the area and a typed address", () => {
    const ch = firstChoice(both);
    expect(checkoutBody(both, { ...ch, way: "pickup", placeId: "p1" })).toEqual({ fulfilment: "pickup", pickup_place_id: "p1" });
    expect(checkoutBody({ ...both, pickup_places: [] }, { ...ch, way: "pickup" })).toEqual({ fulfilment: "pickup" });
    // The saved address: not sent, the server uses it.
    expect(checkoutBody(both, { ...ch, zone: "Yaba" })).toEqual({ fulfilment: "delivery", zone: "Yaba" });
    expect(checkoutBody(both, { ...ch, zone: "Yaba", typing: true, address: " 2 Broad St ", phone: "0802", save: false })).toEqual({
      fulfilment: "delivery",
      zone: "Yaba",
      deliver_to: { address: "2 Broad St", phone: "0802" },
      save_deliver_to: false,
    });
    expect(checkoutBody({ ...both, zones: [] }, ch)).toEqual({ fulfilment: "delivery" });
  });

  it("words an area, a place and the delivery line", () => {
    expect(zoneLabel(yaba)).toBe("Yaba · ₦2,500 · from Ojota depot");
    expect(zoneLabel(lekki)).toBe("Lekki · Free");
    expect(deliveryWords("Yaba")).toBe("Delivery · Yaba");
    expect(deliveryWords(undefined)).toBe("Delivery");
    const nine = { open: "09:00", close: "18:00" };
    const p = { ...mill, hours: { days: [[nine], [nine], [nine], [nine], [nine], [nine], [nine]] } };
    // Noon in Lagos (UTC+1).
    expect(placeLine(p, new Date("2026-12-16T11:00:00Z"))).toEqual({ address: "4 Mill Road", hours: "Open now, closes at 18:00", open: true });
    expect(placeLine(depot)).toEqual({ address: "12 Ojota Road", hours: "", open: false });
  });

  it("takes a partial answer as offering nothing", () => {
    const odd = {} as SellerCheckout;
    expect(offersWay(odd)).toBe(false);
    expect(firstChoice(odd).way).toBe("");
    expect(checkoutBody(odd, firstChoice(odd))).toEqual({});
  });
});
