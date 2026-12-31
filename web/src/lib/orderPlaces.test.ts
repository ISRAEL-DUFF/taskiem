import { describe, expect, it } from "vitest";
import {
  ALL_PLACES,
  areasLine,
  itemPlaceAt,
  itemPlaceOptions,
  movePlaceInOrder,
  movePlaceOptions,
  movedLine,
  myPlaces,
  orderPlacePath,
  orderedLine,
  placesInOrder,
  toMakeChosen,
  weekLine,
  worksAt,
  canMovePlace,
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

/** The list's nth item, failing the test when it has none. */
function one<T>(list: T[], n: number): T {
  const x = list[n];
  if (x === undefined) throw new Error(`no item ${n}`);
  return x;
}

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
    expect(staffLine(one(STAFF, 0), PLACES)).toBe("Owner · All places");
    expect(staffLine(one(STAFF, 3), PLACES)).toBe("Staff · Lekki shop, Ikeja kitchen");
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
      { value: "all", label: "All places" },
      { value: "p1", label: "Ikeja kitchen" },
      { value: "p2", label: "Lekki shop" },
    ]);
  });
  it("the queue's picker says what the stage holds at each, once counted", () => {
    expect(queuePlaceOptions([IKEJA, LEKKI], { p1: 12, p2: 0 })).toEqual([
      { value: "", label: "All places" },
      { value: "p1", label: "Ikeja kitchen · 12" },
      { value: "p2", label: "Lekki shop · 0" },
    ]);
    expect(queuePlaceOptions([IKEJA, LEKKI], { p2: 4 }).map((o) => o.label)).toEqual(["All places", "Ikeja kitchen", "Lekki shop · 4"]);
  });
  it("To make today chooses among the places the person works", () => {
    expect(myPlaces({ places: PLACES, my_places: ["p3", "p2"] }).map((p) => p.id)).toEqual(["p2", "p3"]);
    expect(myPlaces({ places: PLACES }).map((p) => p.id)).toEqual(["p1", "p2", "p3"]);
    expect(myPlaces(null)).toEqual([]);
    // Works one place of three: no picker.
    expect(toMakePlaceOptions(myPlaces({ places: PLACES, my_places: ["p2"] }))).toEqual([]);
    expect(worksAt({ my_places: ["p2"] }, "p1")).toBe(false);
    expect(worksAt({ my_places: ["p2"] }, "p2")).toBe(true);
    expect(worksAt({}, "p1")).toBe(true);
  });
  it("To make today's choice: asked, else the answer's place or All places", () => {
    const opts = toMakePlaceOptions([IKEJA, LEKKI]);
    expect(toMakeChosen(opts, "p2", { place_id: "p1" })).toBe("p2");
    expect(toMakeChosen(opts, ALL_PLACES, { all: true })).toBe("all");
    expect(toMakeChosen(opts, "", { place_id: "p1" })).toBe("p1");
    expect(toMakeChosen(opts, "", { all: true })).toBe("all");
    // A place no longer theirs: what the server answered for.
    expect(toMakeChosen(opts, "gone", { place_id: "p2" })).toBe("p2");
    expect(toMakeChosen(opts, "", undefined)).toBe("all");
    expect(toMakeChosen([], "p1", { place_id: "p1" })).toBe("");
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

describe("an order handed to another place", () => {
  it("offers the other places, with two or more", () => {
    expect(orderPlacePath("P-AB 1")).toBe("/v1/orders/P-AB%201/place");
    expect(movePlaceOptions(PLACES, "p1")).toEqual([
      { value: "p2", label: "Lekki shop" },
      { value: "p3", label: "Surulere kitchen" },
    ]);
    // Its own place not known: every place.
    expect(movePlaceOptions([IKEJA, LEKKI])).toHaveLength(2);
    expect(movePlaceOptions([IKEJA])).toEqual([]);
    expect(movePlaceOptions(undefined)).toEqual([]);
  });
  it("says where it went", () => {
    expect(movedLine(PLACES, "p2")).toBe("Moved to Lekki shop. Those who work there see it now.");
    expect(movedLine(PLACES, "gone")).toBe("Moved to the other place. Those who work there see it now.");
  });
});

describe("an item's page at a place", () => {
  const TODAY = [
    { place_id: "p2", sold: 3, made: 0, out: false },
    { place_id: "p1", sold: 9, made: 10, out: true },
  ];
  it("chooses among today's places, first first, with two or more", () => {
    expect(itemPlaceOptions(TODAY, PLACES)).toEqual([
      { value: "p2", label: "Lekki shop" },
      { value: "p1", label: "Ikeja kitchen" },
    ]);
    expect(itemPlaceOptions(TODAY.slice(0, 1), PLACES)).toEqual([]);
    expect(itemPlaceOptions(TODAY, undefined).map((o) => o.label)).toEqual(["Place 1", "Place 2"]);
  });
  it("acts at the place chosen, else the first", () => {
    expect(itemPlaceAt(TODAY, "p1")?.place_id).toBe("p1");
    expect(itemPlaceAt(TODAY, "")?.place_id).toBe("p2");
    expect(itemPlaceAt(TODAY, "gone")?.place_id).toBe("p2");
    expect(itemPlaceAt([], "p1")).toBeUndefined();
    expect(itemPlaceAt(undefined, "p1")).toBeUndefined();
  });
});

describe("the places in order", () => {
  const ids = ["p1", "p2", "p3"];
  it("moves one up or down, not past either end", () => {
    expect(movePlaceInOrder(ids, "p2", -1)).toEqual(["p2", "p1", "p3"]);
    expect(movePlaceInOrder(ids, "p2", 1)).toEqual(["p1", "p3", "p2"]);
    expect(movePlaceInOrder(ids, "p1", -1)).toBe(ids);
    expect(movePlaceInOrder(ids, "p3", 1)).toBe(ids);
    expect(movePlaceInOrder(ids, "gone", 1)).toBe(ids);
  });
  it("the main place stays first", () => {
    const places = [{ main: true }, { main: false }, {}];
    expect([0, 1, 2].map((i) => [canMovePlace(places, i, -1), canMovePlace(places, i, 1)])).toEqual([
      [false, false],
      [false, true],
      [true, false],
    ]);
  });
  it("puts the places in the order given", () => {
    expect(placesInOrder(PLACES, ["p3", "p1", "p2"]).map((p) => p.id)).toEqual(["p3", "p1", "p2"]);
    expect(placesInOrder(PLACES, ["p2"]).map((p) => p.id)).toEqual(["p2", "p1", "p3"]);
  });
  it("says what moved", () => {
    expect(orderedLine(LEKKI, -1)).toBe("Lekki shop moved up. An area two places serve goes to the first.");
    expect(orderedLine(SURULERE, 1)).toBe("Surulere kitchen moved down. An area two places serve goes to the first.");
  });
});

describe("a pickup point's hours, as the phone says them", () => {
  const span = (open: string, close: string) => [{ open, close }];
  it("one run of days", () => {
    expect(weekLine({ days: [...Array(6).fill(span("08:00", "21:00")), null] })).toBe("Mon to Sat, 08:00–21:00");
    expect(weekLine({ days: Array(7).fill(span("08:00", "20:00")) })).toBe("Every day, 08:00–20:00");
    expect(weekLine({ days: [null, null, span("10:00", "14:00"), null, null, null, null] })).toBe("Wed, 10:00–14:00");
  });
  it("two kinds of day, the same hours apart, and more", () => {
    const wk = span("09:00", "17:00");
    expect(weekLine({ days: [wk, wk, wk, wk, wk, span("10:00", "14:00"), null] })).toBe("Mon to Fri 09:00–17:00, Sat 10:00–14:00");
    expect(weekLine({ days: [wk, null, wk, null, wk, null, null] })).toBe("Mon, Wed and Fri, 09:00–17:00");
    expect(weekLine({ days: [wk, span("10:00", "18:00"), span("11:00", "19:00"), null, null, null, null] })).toBe("Hours differ by day");
    expect(weekLine({ days: [[{ open: "08:00", close: "12:00" }, { open: "14:00", close: "18:00" }], null, null, null, null, null, null] })).toBe("Mon, 08:00–12:00, 14:00–18:00");
  });
  it("none with no day open or no hours", () => {
    expect(weekLine({ days: Array(7).fill(null) })).toBe("");
    expect(weekLine({ days: [] })).toBe("");
    expect(weekLine(undefined)).toBe("");
  });
});

describe("the customer's checkout", () => {
  const TWO: PickupPlace[] = [
    { id: "p1", name: "Ikeja kitchen", address: "12 Allen Avenue, Ikeja" },
    { id: "p2", name: "Lekki shop", address: "4 Admiralty Way, Lekki Phase 1" },
  ];
  it("asks where to pick up only with two or more", () => {
    expect(pickupChoices(TWO)).toHaveLength(2);
    expect(pickupChoices(TWO.slice(0, 1))).toEqual([]);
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
