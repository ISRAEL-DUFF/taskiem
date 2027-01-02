import { describe, expect, it } from "vitest";
import {
  dayAfter,
  lagosDay,
  togetherAskBody,
  togetherBackWords,
  togetherCareful,
  togetherCount,
  togetherDay,
  togetherEach,
  togetherHomes,
  togetherLeft,
  togetherMine,
  togetherNames,
  togetherPayers,
  togetherPlace,
  togetherSays,
  togetherShares,
  togetherSplit,
  togetherStamp,
  togetherUnder,
  togetherWhatsFor,
  togetherWhere,
  togetherWrong,
  type GroupUnits,
  type Together,
  type TogetherShare,
} from "./together";

const now = new Date("2026-11-17T23:30:00Z"); // the 18th in Lagos

const share = (i: number, over: Partial<TogetherShare> = {}): TogetherShare => ({
  id: `s${i}`,
  unit_id: `u${i}`,
  name: `Flat ${i + 1}`,
  people: [{ person_id: `p${i}`, name: `Person ${i}` }],
  round: 1,
  amount_kobo: 500_000,
  state: "asked",
  mine: false,
  ...over,
});

const bill = (over: Partial<Together> = {}): Together => ({
  id: "b1",
  group_id: "g1",
  what: "repair",
  title: "Water pump repair",
  total_kobo: 1_500_000,
  amount_kobo: 1_490_000,
  fee_kobo: 10_000,
  paid_kobo: 500_000,
  state: "collecting",
  due_on: "2026-11-20",
  asked_by: "Musa Bello",
  mine: false,
  created_at: "2026-11-17T09:20:00Z",
  building: true,
  shares: [share(0, { state: "paid" }), share(1, { mine: true }), share(2)],
  yeses: [],
  yes_needed: 2,
  more_days_left: 3,
  careful: [],
  back: [],
  can: ["pay"],
  payee: { kind: "bank", name: "SUNDAY OJO", bank: "GTBank", last4: "6789", asker: false },
  ...over,
});

describe("paying together: words", () => {
  it("says a day from now, in Lagos", () => {
    expect(lagosDay(now)).toBe("2026-11-18");
    expect(dayAfter("2026-11-28", 7)).toBe("2026-12-05");
    expect(["2026-11-18", "2026-11-19", "2026-11-20", "2026-11-17", "2027-01-08"].map((d) => togetherDay(d, now))).toEqual(["today", "tomorrow", "Friday", "yesterday", "8 January"]);
  });

  it("says what each pays", () => {
    expect(togetherEach([500_000, 500_000])).toBe("₦5,000 each");
    expect(togetherEach([500_100, 500_000])).toBe("about ₦5,000 each");
    expect(togetherEach([800_000, 500_000])).toBe("");
    expect(togetherNames(["Flat 4", "Flat 7", "Flat 8", "Flat 9"])).toBe("Flat 4, Flat 7 and 2 more");
  });

  it("says how it stands", () => {
    expect(togetherUnder(bill(), now)).toBe("Musa Bello asked · by Friday");
    expect(togetherUnder(bill({ state: "done" }), now)).toBe("All 3 flats paid");
    expect(togetherStamp({ state: "collecting" })).toBeUndefined();
    expect(togetherStamp({ state: "short" })).toEqual({ label: "Not complete", tone: "warn" });
    expect(togetherSays(bill({ state: "done" }))).toBe("SUNDAY OJO has been paid.");
    expect(togetherSays(bill({ state: "short", mine: true }))).toBe("The day passed. You asked, so you choose what happens.");
    expect(togetherWhere(bill().payee!)).toBe("GTBank ••6789");
    expect(togetherCareful(bill({ careful: ["not_contact"] }))).toEqual(["Musa Bello is not in your contacts. Be sure you know who is asking."]);
  });

  it("never says in the group's words who is late", () => {
    for (const state of ["short", "returning", "returned"] as const) expect(togetherSays(bill({ state }))).not.toMatch(/Flat|Person/);
  });

  it("says money coming back", () => {
    expect(togetherBackWords([])).toBe("");
    expect(togetherBackWords([{ amount_kobo: 500_000, state: "going", reason: "ended" }])).toBe("₦5,000 is on its way back to you.");
    expect(togetherBackWords([{ amount_kobo: 500_000, state: "back", reason: "ended" }])).toBe("₦5,000 is back in your wallet.");
    expect(togetherBackWords([{ amount_kobo: 1_000, state: "back", reason: "change" }])).toBe("₦10, your part of what the bank did not take, is back in your wallet.");
  });
});

describe("paying together: who pays a share", () => {
  it("calls them what the group calls them, as the server does", () => {
    expect(togetherPlace(["Flat 1", "Flat 2", "Boys' quarters"])).toBe("flat");
    expect(togetherPlace(["Shop 1", "shop 2"])).toBe("shop");
    expect(togetherPlace(["1", "2"])).toBe("place");
    expect(togetherPlace(["Flat 1", "Shop 1"])).toBe("place");
    expect([togetherCount(1, "flat"), togetherCount(7, "shop"), togetherCount(1, ""), togetherCount(7, "")]).toEqual(["1 flat", "7 shops", "1 person", "7 people"]);
  });

  it("says shops in a market's bill, and people in friends'", () => {
    const shops = bill({ state: "done", shares: [0, 1, 2].map((i) => share(i, { name: `Shop ${i + 1}`, state: "paid" })) });
    expect(togetherUnder(shops, now)).toBe("All 3 shops paid");
    expect(togetherUnder({ ...shops, building: false }, now)).toBe("All 3 people paid");
  });

  it("offers every choice to both, the likelier first", () => {
    const keys = (b: boolean) => togetherWhatsFor(b).map((w) => w.key);
    expect(keys(true)[0]).toBe("water");
    expect(keys(false).slice(0, 3)).toEqual(["event", "trip", "gift"]);
    expect([...keys(false)].sort()).toEqual([...keys(true)].sort());
  });
});

describe("paying together: whose share is whose", () => {
  it("joins a flat's rounds, and leaves out who is left out", () => {
    const b = bill({ shares: [share(0, { state: "paid", mine: true }), share(1, { state: "left_out" }), share(0, { id: "s9", round: 2, amount_kobo: 250_000, mine: true }), share(2, { state: "paid" })] });
    expect(togetherHomes(b).map((h) => [h.name, h.paid, h.kobo])).toEqual([
      ["Flat 1", false, 750_000],
      ["Flat 3", true, 500_000],
    ]);
    expect(togetherMine(b)?.next?.id).toBe("s9");
    expect(togetherLeft(b)).toBe(250_000);
  });
});

describe("paying together: sharing it out", () => {
  const units: GroupUnits = { building: true, only_admins_ask: false, can_edit: true, units: [0, 1, 2].map((i) => ({ id: `u${i}`, label: `Flat ${i + 1}`, people: [], mine: false })) };
  const payers = togetherPayers(units, []);
  const all = new Set(payers.map((p) => p.id));

  it("shares whole naira, the rest to the first", () => {
    expect(togetherSplit(10_000, 3)).toEqual([3_400, 3_300, 3_300]);
    expect(togetherSplit(200, 3)).toEqual([]);
  });

  it("says what is wrong", () => {
    const typed = (a: string, b: string) => togetherShares(payers, new Set(["u0", "u1"]), 10_000, new Map([["u0", a], ["u1", b]]));
    expect(togetherWrong(togetherShares(payers, new Set(["u0"]), 10_000), 10_000, false)).toBe("It takes two or more to pay together.");
    expect(togetherWrong(typed("40", "50"), 10_000, true)).toBe("₦10 more to share out.");
    expect(togetherWrong(typed("60", "50"), 10_000, true)).toBe("₦10 too much.");
    expect(togetherWrong(typed("50", "50"), 10_000, true)).toBe("");
    expect(togetherWrong(typed("", "100"), 10_000, true)).toBe("Each one in it pays ₦1 or more.");
  });

  it("sends the shares only where they are not everyone's, equally", () => {
    const ask = { what: "repair" as const, title: " Pump ", kobo: 10_000, due: "2026-11-24", payee: { person_id: "p1" }, building: true, payers };
    expect(togetherAskBody({ ...ask, shares: togetherShares(payers, all, 10_000), typed: false })).toEqual({ what: "repair", title: "Pump", amount_kobo: 10_000, payee: { person_id: "p1" }, due_on: "2026-11-24" });
    expect(togetherAskBody({ ...ask, shares: togetherShares(payers, new Set(["u0", "u2"]), 10_000), typed: false }).shares).toEqual([{ unit_id: "u0" }, { unit_id: "u2" }]);
  });
});
