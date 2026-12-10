import { describe, expect, it } from "vitest";
import {
  ScanKeys,
  addItem,
  cashChoices,
  changeOf,
  countWords,
  codeForm,
  findByCode,
  repriced,
  saleSignature,
  itemName,
  saleBody,
  saleTotal,
  searchItems,
  sellable,
  setPrice,
  setQuantity,
  stockNote,
  topItems,
  typedKobo,
  withoutCode,
  type CounterItem,
} from "./counter";

const item = (id: string, name: string, price: number | undefined, more: Partial<CounterItem> = {}): CounterItem => ({
  id,
  name,
  available: true,
  stock: 10,
  price_kobo: price,
  ...more,
});
const indomie = item("1", "Indomie Chicken 70g", 25_000, { code: "6151100050014", stock: 48 });
const milk = item("2", "Peak Milk tin", 70_000, { code: "6156000061122" });
const carton = item("3", "Indomie carton", 950_000, { code: "6151100050014", uses: 40, stock: 48 });
const water = item("4", "Pure water", 5_000, { stock: 2 });
const shoes = item("5", "Sneakers", 1_500_000, { choices: [{ name: "Size", values: ["42"] }], stock: null });
const size42 = item("6", "Sneakers", 1_500_000, { variant_of: "5", variant: { Size: "42" }, code: "SNK-42" });
const nylon = item("7", "Nylon bags", undefined, { material: true });
const unpriced = item("8", "Garri", undefined);
const all = [indomie, milk, carton, water, shoes, size42, nylon, unpriced];

describe("the counter's items", () => {
  it("sells what has a price, and a product's sizes in its place", () => {
    expect(sellable(all).map((x) => x.id)).toEqual(["1", "2", "3", "4", "6"]);
    expect(itemName(size42, all)).toBe("Sneakers (42)");
    expect(itemName(milk, all)).toBe("Peak Milk tin");
  });

  it("finds an item by its barcode: the single when a pack shares the code, and never guesses", () => {
    expect(findByCode(all, " 6151100050014 ")?.id).toBe("1");
    expect(findByCode(all, "SNK-42")?.id).toBe("6");
    expect(findByCode(all, "615110005001")).toBeUndefined();
    expect(findByCode(all, "")).toBeUndefined();
  });

  it("searches by every word of the name", () => {
    expect(searchItems(all, "indomie").map((x) => x.id)).toEqual(["1", "3"]);
    expect(searchItems(all, "milk peak").map((x) => x.id)).toEqual(["2"]);
    expect(searchItems(all, "sneak 42").map((x) => x.id)).toEqual(["6"]);
    expect(searchItems(all, "  ")).toEqual([]);
    expect(searchItems(all, "garri")).toEqual([]);
  });

  it("leads with the most sold, then fills from the list", () => {
    expect(topItems({ items: all, top: ["4", "gone", "2"] }, 3).map((x) => x.id)).toEqual(["4", "2", "1"]);
    expect(topItems({ items: all, top: [] }).map((x) => x.id)).toEqual(["1", "2", "3", "4", "6"]);
  });
});

describe("the sale so far", () => {
  it("adds one each time, and steps a row to nothing", () => {
    let rows = addItem([], indomie);
    rows = addItem(rows, indomie);
    rows = addItem(rows, milk);
    expect(rows).toEqual([
      { id: "1", quantity: 2, price_kobo: 25_000 },
      { id: "2", quantity: 1, price_kobo: 70_000 },
    ]);
    expect(saleTotal(rows)).toBe(120_000);
    expect(countWords(rows)).toBe("3 items");
    expect(countWords(setQuantity(rows, "1", 1).slice(0, 1))).toBe("1 item");
    expect(setQuantity(rows, "2", 0).map((r) => r.id)).toEqual(["1"]);
    expect(countWords([])).toBe("Nothing yet");
  });

  it("warns about stock before the sale and never refuses", () => {
    expect(stockNote(indomie, 5)).toBeUndefined();
    expect(stockNote(water, 1)).toBe("2 left");
    expect(stockNote(water, 3)).toBe("Only 2 in stock");
    expect(stockNote({ ...water, stock: 0 }, 1)).toBe("None in stock");
    expect(stockNote(carton, 2)).toBe("Only 1 in stock");
    expect(stockNote(shoes, 9)).toBeUndefined();
  });

  it("sends a price only where it was changed", () => {
    const rows = setPrice(addItem(addItem([], indomie), milk), "2", 60_000);
    expect(saleBody(rows, all, "cash", { tenderedKobo: 100_000 })).toEqual({
      lines: [
        { item_id: "1", quantity: 1 },
        { item_id: "2", quantity: 1, price_kobo: 60_000 },
      ],
      paid_how: "cash",
      via: "counter",
      expect_kobo: 85_000,
      tendered_kobo: 100_000,
    });
    const credit = saleBody(rows, all, "credit", { tenderedKobo: 1, customer: { key: "book:1" } });
    expect(credit.customer).toEqual({ key: "book:1" });
    expect(credit.tendered_kobo).toBeUndefined();
    expect(saleBody(rows, all, "transfer", { customer: { name: "Ada" } }).customer).toBeUndefined();
  });
});

describe("a sale sent again, and a list read again", () => {
  it("is the same sale only while nothing about it changed", () => {
    const rows = addItem(addItem([], indomie), milk);
    const sig = saleSignature(rows, "cash");
    expect(saleSignature(addItem([], indomie).concat(addItem([], milk)), "cash")).toBe(sig);
    expect(saleSignature(addItem(rows, milk), "cash")).not.toBe(sig);
    expect(saleSignature(rows, "transfer")).not.toBe(sig);
    expect(saleSignature(setPrice(rows, "2", 60_000), "cash")).not.toBe(sig);
    expect(saleSignature(rows, "credit", { key: "book:1" })).not.toBe(saleSignature(rows, "credit", { key: "book:2" }));
  });

  it("follows a new listed price, keeps a manager's, and drops what left the shelf", () => {
    const rows = setPrice(addItem(addItem(addItem([], indomie), milk), water), "4", 4_000);
    const now = [{ ...indomie, price_kobo: 30_000 }, { ...milk, available: false }, { ...water, price_kobo: 6_000 }];
    expect(repriced(rows, all, now)).toEqual([
      { id: "1", quantity: 1, price_kobo: 30_000 },
      { id: "4", quantity: 1, price_kobo: 4_000 },
    ]);
  });

  it("matches a code whatever its case, and a UPC-A read with a 0 in front", () => {
    expect(codeForm(" SNK-42 ")).toBe("snk-42");
    expect(codeForm("0036000291452")).toBe("036000291452");
    expect(findByCode(all, "snk-42")?.id).toBe("6");
    expect(findByCode([{ ...milk, code: "036000291452" }], "0036000291452")?.id).toBe("2");
    expect(sellable([{ ...milk, available: false }])).toEqual([]);
  });
});

describe("cash", () => {
  it("offers the total and the notes it rounds up to", () => {
    expect(cashChoices(120_000)).toEqual([120_000, 150_000, 200_000, 500_000]);
    expect(cashChoices(500_000)).toEqual([500_000, 600_000, 1_000_000, 2_000_000]);
  });

  it("reads what was typed and works out the change", () => {
    expect(typedKobo("2,000")).toBe(200_000);
    expect(typedKobo("₦1500.50")).toBe(150_050);
    expect(typedKobo("two")).toBeNaN();
    expect(changeOf(120_000, "")).toEqual({ kind: "none" });
    expect(changeOf(120_000, "2000")).toEqual({ kind: "change", kobo: 80_000 });
    expect(changeOf(120_000, "1200")).toEqual({ kind: "change", kobo: 0 });
    expect(changeOf(120_000, "1000")).toEqual({ kind: "short", kobo: 20_000 });
    expect(changeOf(120_000, "abc")).toEqual({ kind: "bad" });
  });
});

describe("a handheld scanner", () => {
  const type = (keys: ScanKeys, text: string, start: number, gap: number) => {
    let t = start;
    for (const ch of text) {
      expect(keys.press(ch, t)).toBeNull();
      t += gap;
    }
    return t;
  };

  it("takes fast keys ended by Enter as a scan", () => {
    const keys = new ScanKeys();
    const t = type(keys, "6151100050014", 1000, 8);
    expect(keys.press("Enter", t)).toBe("6151100050014");
    expect(keys.press("Enter", t + 5)).toBeNull();
  });

  it("never takes a person's typing for one", () => {
    const keys = new ScanKeys();
    let t = type(keys, "615110", 1000, 180);
    expect(keys.press("Enter", t)).toBeNull();
    // Short and fast is a person too (a quantity, a PIN).
    t = type(keys, "1234", t + 500, 8);
    expect(keys.press("Enter", t)).toBeNull();
  });

  it("starts again after slow typing, and passes over Shift", () => {
    const keys = new ScanKeys();
    let t = type(keys, "milk", 1000, 200);
    t += 300;
    for (const k of ["S", "Shift", "N", "K", "-", "4", "2", "X"]) {
      expect(keys.press(k, t)).toBeNull();
      t += 6;
    }
    expect(keys.press("Enter", t)).toBe("SNK-42X");
  });

  it("takes the code back out of the search box it was typed into", () => {
    expect(withoutCode("milk6151100050014", "6151100050014")).toBe("milk");
    expect(withoutCode("milk", "6151100050014")).toBe("milk");
  });
});
