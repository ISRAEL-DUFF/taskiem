import { describe, expect, it } from "vitest";
import {
  areasLine,
  closeLine,
  hoursShort,
  pickupChoices,
  pickupMissing,
  pickupPart,
  placeBody,
  placeForm,
  placeLine,
  placeProblem,
  queuePlaceOptions,
  roleWords,
  routeLine,
  rowPlace,
  staffAt,
  staffBody,
  staffLine,
  staffPath,
  toMakePlaceOptions,
  toggleZone,
  type OrderStaff,
  type PickupPlace,
} from "./orderPlaces";
import type { OrderPlace } from "./orderSettings";

const IKEJA: OrderPlace = { id: "p1", name: "Ikeja kitchen", address: "12 Allen Avenue", pickup: true, zones: ["Ikeja", "Maryland", "Ogba"], main: true };
const LEKKI: OrderPlace = { id: "p2", name: "Lekki shop", address: "4 Admiralty Way", pickup: true, zones: ["Lekki", "Ajah", "VI"], main: false };
const SURULERE: OrderPlace = { id: "p3", name: "Surulere kitchen", pickup: false, zones: ["Surulere", "Yaba"], main: false };
const PLACES = [IKEJA, LEKKI, SURULERE];

const member = (name: string, role: string, places: string[], every_place = false): OrderStaff => ({ user_id: `u-${name}`, name, role, places, every_place });
const STAFF = [
  member("Bola", "owner", [], true),
  member("Chika", "manager", [], true),
  member("Tunde", "cashier", ["p2"]),
  member("Ada", "staff", ["p2", "p1"]),
  member("Emeka", "staff", ["p3"]),
];

describe("the places list", () => {
  it("says where each is and whether customers collect there", () => {
    expect(placeLine(IKEJA)).toBe("12 Allen Avenue · Pickup here");
    expect(placeLine(SURULERE)).toBe("Delivery only");
    expect(placeLine({ address: "2 Bode Thomas", pickup: false })).toBe("2 Bode Thomas · Delivery only");
    expect(placeLine({ pickup: true })).toBe("Pickup here");
  });
  it("names the areas and the staff who work it", () => {
    expect(staffAt(STAFF, "p2").map((s) => s.name)).toEqual(["Tunde", "Ada"]);
    expect(areasLine(LEKKI, staffAt(STAFF, "p2").length)).toBe("Lekki, Ajah, VI · 2 staff");
    expect(areasLine({ zones: [] }, 0)).toBe("No delivery areas · 0 staff");
    expect(areasLine(IKEJA)).toBe("Ikeja, Maryland, Ogba");
  });
  it("says where an order goes, and where a closed place's go", () => {
    expect(routeLine(PLACES)).toContain("Anything else goes to Ikeja kitchen.");
    expect(closeLine(PLACES)).toBe("Its open orders move to Ikeja kitchen. The main place can't be closed.");
  });
});

describe("a place's page", () => {
  it("sends its name, address, pickup, areas and hours, trimmed", () => {
    const f = placeForm(LEKKI);
    expect(placeBody({ ...f, name: "  Lekki shop ", address: " 4 Admiralty Way " })).toEqual({
      name: "Lekki shop",
      address: "4 Admiralty Way",
      pickup: true,
      zones: ["Lekki", "Ajah", "VI"],
      hours: null,
    });
  });
  it("a new place starts empty, taking pickups, and needs a name", () => {
    const f = placeForm();
    expect(f).toEqual({ name: "", address: "", pickup: true, zones: [], hours: null });
    expect(placeProblem(f)).toBe("Give the place a name.");
    expect(placeProblem({ ...f, name: "Yaba" })).toBeNull();
  });
  it("ticks an area on and off, in the shop's order", () => {
    const all = ["Lekki", "Ajah", "VI", "Ikoyi"];
    expect(toggleZone(["VI"], "Lekki", all)).toEqual(["Lekki", "VI"]);
    expect(toggleZone(["Lekki", "VI"], "Lekki", all)).toEqual(["VI"]);
  });
  it("says its hours short", () => {
    const span = [{ open: "08:00", close: "21:00" }];
    expect(hoursShort({ days: [span, span, span, span, span, span, null] })).toBe("Mon–Sat 8am–9pm · Sun closed");
    expect(hoursShort(null)).toBe("");
  });
});

describe("staff by place", () => {
  it("shows those who run the shop as All places", () => {
    expect(staffLine(STAFF[0]!, PLACES)).toBe("Owner · All places");
    expect(staffLine(STAFF[3]!, PLACES)).toBe("Staff · Lekki shop, Ikeja kitchen");
    expect(roleWords("")).toBe("Staff");
  });
  it("a save sends the places ticked, in the business's order", () => {
    expect(staffPath("u-Ada")).toBe("/v1/order-staff/u-Ada");
    expect(staffBody(new Set(["p3", "p1"]), PLACES)).toEqual({ place_ids: ["p1", "p3"] });
    // None ticked: every place.
    expect(staffBody([], PLACES)).toEqual({ place_ids: [] });
  });
});

describe("choosing a place", () => {
  it("two places show the queue's picker: All places and each", () => {
    expect(queuePlaceOptions([IKEJA, LEKKI])).toEqual([
      { value: "", label: "All places" },
      { value: "p1", label: "Ikeja kitchen" },
      { value: "p2", label: "Lekki shop" },
    ]);
    expect(toMakePlaceOptions([IKEJA, LEKKI])).toEqual([
      { value: "p1", label: "Ikeja kitchen" },
      { value: "p2", label: "Lekki shop" },
    ]);
  });
  it("one place shows nothing new", () => {
    expect(queuePlaceOptions([IKEJA])).toEqual([]);
    expect(queuePlaceOptions(undefined)).toEqual([]);
    expect(toMakePlaceOptions([IKEJA])).toEqual([]);
  });
  it("under All places each row names its place; under one, none", () => {
    expect(rowPlace("p2", "", PLACES)).toBe("Lekki shop");
    expect(rowPlace("p2", "p2", PLACES)).toBe("");
    expect(rowPlace("p1", "", [IKEJA])).toBe("");
    expect(rowPlace("gone", "", PLACES)).toBe("");
  });
});

describe("the customer's checkout", () => {
  const TWO: PickupPlace[] = [
    { id: "p1", name: "Ikeja kitchen", address: "12 Allen Avenue, Ikeja" },
    { id: "p2", name: "Lekki shop", address: "4 Admiralty Way, Lekki Phase 1" },
  ];
  it("asks where to pick up only with two or more", () => {
    expect(pickupChoices(TWO)).toHaveLength(2);
    expect(pickupChoices([TWO[0]!])).toEqual([]);
    expect(pickupChoices(undefined)).toEqual([]);
  });
  it("needs one chosen for pickup, and sends pickup_place_id", () => {
    expect(pickupMissing("pickup", TWO, "")).toBe(true);
    expect(pickupMissing("pickup", TWO, "p2")).toBe(false);
    expect(pickupMissing("delivery", TWO, "")).toBe(false);
    expect(pickupPart("pickup", TWO, "p2")).toEqual({ pickup_place_id: "p2" });
  });
  it("sends nothing new for delivery or with one pickup point", () => {
    expect(pickupPart("delivery", TWO, "p2")).toEqual({});
    expect(pickupPart("pickup", [], "")).toEqual({});
    expect(pickupMissing("pickup", [], "")).toBe(false);
  });
});
