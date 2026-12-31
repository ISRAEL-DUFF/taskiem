import { describe, expect, it } from "vitest";
import { reorderTotal, reorderWords, type ChatAlert } from "./alerts";

type Reorder = NonNullable<ChatAlert["reorder"]>;
import {
  bySupplier,
  fillOf,
  lowLine,
  lowTitle,
  parseLowStock,
  parseReorder,
  reorderBag,
  reorderFromWords,
  type LowItem,
  type SupplierGroup,
} from "./lowstock";

const DANGOTE = "11111111-1111-1111-1111-111111111111";
const BAYO = "22222222-2222-2222-2222-222222222222";

const item = (
  id: string,
  name: string,
  left: number,
  level: number,
  more: Partial<LowItem> = {},
): LowItem => ({
  key: `low_stock:${id}`,
  kind: "low_stock",
  at: "2026-12-10T09:00:00Z",
  id,
  name,
  title: `${name} is running low`,
  line: `${left} left · you reorder at ${level}`,
  left,
  reorder_level: level,
  ...more,
});
const from = (
  link: string,
  supplier: string,
  seller: string,
  quantity: number,
  price = 3950000,
) => ({
  reorder: {
    link,
    supplier,
    seller_item_id: seller,
    quantity,
    price_kobo: price,
  },
});

const rice = item("rice", "Rice, 25kg bag", 3, 5, {
  target_level: 13,
  ...from(DANGOTE, "Dangote Stores", "s-rice", 10),
});
const oil = item(
  "oil",
  "Vegetable oil, 5L",
  1,
  3,
  from(DANGOTE, "Dangote Stores", "s-oil", 5, 1200000),
);
const paste = item("paste", "Tomato paste, carton", 2, 4);
const salt = item(
  "salt",
  "Salt",
  0,
  2,
  from(BAYO, "Bayo Mills", "s-salt", 4, 50000),
);

describe("the grouped low-stock card", () => {
  it("is titled by its count; one alone keeps its own title", () => {
    expect(lowTitle([rice, oil, paste])).toBe("3 items are running low");
    expect(lowTitle([rice])).toBe("Rice, 25kg bag is running low");
    // Five are listed: the rest are counted, and said to be on the page.
    expect(lowTitle([{ ...rice, more_low: 3 }, paste])).toBe("5 items are running low");
    expect(lowLine([{ ...paste, more_low: 3 }])).toBe("3 more on the Stock page");
  });

  it("fills against the target level, else twice the reorder level", () => {
    expect(fillOf(rice)).toBeCloseTo(3 / 13);
    expect(fillOf(oil)).toBeCloseTo(1 / 6);
    expect(fillOf(salt)).toBe(0);
    // A product sold in sizes has no numbers: no bar.
    expect(fillOf({ ...paste, left: undefined })).toBeUndefined();
  });

  it("groups items by supplier, one Reorder each; no supplier, none", () => {
    const g = bySupplier([rice, paste, salt, oil]);
    expect(g.map((x) => [x.supplier, x.items.map((a) => a.id)])).toEqual([
      ["Dangote Stores", ["rice", "oil"]],
      ["Bayo Mills", ["salt"]],
    ]);
    expect(reorderFromWords(g[0] as SupplierGroup)).toBe(
      "Reorder from Dangote Stores",
    );
    // One item alone from a supplier: as its own card says it.
    expect(reorderFromWords(g[1] as SupplierGroup)).toBe(
      "Reorder 4 from Bayo Mills",
    );
    expect(lowLine([rice, oil, paste, salt])).toBe(
      "2 from Dangote Stores · 1 from Bayo Mills",
    );
    expect(lowLine([paste])).toBe("");
  });

  it("puts all of a supplier's items in one bag", () => {
    expect(reorderBag([rice, oil])).toEqual({
      qty: { "s-rice": 10, "s-oil": 5 },
    });
    const shoes = item("shoes", "Air Max 90", 0, 0, {
      reorder: {
        link: BAYO,
        supplier: "Bayo Mills",
        seller_item_id: "s-shoe",
        quantity: 3,
        price_kobo: 100,
        sizes: { "s-42": 2, "s-43": 1 },
      },
    });
    // A product's sizes alone open in its grid.
    expect(reorderBag([shoes])).toEqual({
      qty: { "s-42": 2, "s-43": 1 },
      itemId: "s-shoe",
    });
    expect(reorderBag([shoes, salt])).toEqual({
      qty: { "s-42": 2, "s-43": 1, "s-salt": 4 },
    });
  });

  it("keeps items on order out of the Reorders, and says so", () => {
    const onRice = { ...rice, reorder: undefined, on_order: "P-K2M9PA" };
    const onOil = { ...oil, reorder: undefined, on_order: "P-K2M9PA" };
    expect(bySupplier([onRice, onOil, paste])).toEqual([]);
    expect(lowLine([onRice, onOil, paste])).toBe("2 are on order P-K2M9PA");
    expect(lowLine([onRice, { ...onOil, on_order: "P-AAAAAA" }, salt])).toBe(
      "2 are on order · 1 from Bayo Mills",
    );
    // Ordered from the card just now: on order, no reference yet.
    expect(lowLine([{ ...rice, reorder: undefined, on_order: "" }])).toBe(
      "1 is on order",
    );
  });

  it("reads the answer to stock", () => {
    expect(
      parseLowStock(JSON.stringify({ items: [rice, paste] }))?.map((a) => a.id),
    ).toEqual(["rice", "paste"]);
    expect(parseLowStock("not json")).toBeUndefined();
    expect(parseLowStock(JSON.stringify({ items: [] }))).toBeUndefined();
  });
});

describe("Reorder under a stock answer", () => {
  it("reads its card and says its pills and total", () => {
    const r = parseReorder(
      JSON.stringify({
        name: "Rice, 25kg bag",
        ...from(DANGOTE, "Dangote Stores", "s-rice", 10),
      }),
    );
    expect(r?.name).toBe("Rice, 25kg bag");
    expect(reorderWords(r?.reorder ?? (rice.reorder as Reorder))).toBe(
      "Reorder 10 from Dangote Stores",
    );
    expect(reorderTotal(r?.reorder ?? (rice.reorder as Reorder))).toBe(
      "10 × ₦39,500 = ₦395,000",
    );
    expect(parseReorder(JSON.stringify({ name: "Rice" }))).toBeUndefined();
  });
});
