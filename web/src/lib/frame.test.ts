import { describe, expect, it } from "vitest";
import { asksSearch, newThings, pageKey, searchKeys } from "./frame";

const may =
  (...perms: string[]) =>
  (p: string) =>
    p.split("|").some((x) => perms.includes(x));

describe("what New offers", () => {
  const all = { money: true, stock: true };
  const labels = (can: (p: string) => boolean, areas: object = all) => newThings(can, areas as never).map((t) => t.label);
  it("only what the person may do", () => {
    expect(labels(may("invoice.manage", "table.read", "table.edit", "money.pay", "member.manage"))).toEqual(["Invoice", "Sale", "Payment", "Task"]);
    expect(labels(may("table.read", "table.edit"))).toEqual(["Sale"]);
    expect(labels(may("table.read"))).toEqual([]);
    expect(labels(may("member.manage"))).toEqual(["Task"]);
  });
  it("nothing of an area that is off", () => {
    expect(labels(may("invoice.manage", "table.read", "table.edit"), { money: false, stock: false })).toEqual(["Task"]);
  });
});

describe("the key a page is kept by", () => {
  it("is its address, so another one starts afresh", () => {
    expect(pageKey("/workflows/1", true)).toBe("/workflows/1");
    expect(pageKey("/money/transactions/1", false)).toBe("/money/transactions/1");
  });
  it("is the list's while one of its rows is open beside it", () => {
    expect(pageKey("/money/transactions", true)).toBe("/money/transactions");
    expect(pageKey("/money/transactions/1", true)).toBe("/money/transactions");
    expect(pageKey("/invoices/INV-0002", true)).toBe("/invoices");
    expect(pageKey("/payments/p1", true)).toBe("/payments");
    expect(pageKey("/staff/u1", true)).toBe("/staff");
    expect(pageKey("/money/things/t1", true)).toBe("/money/things");
    expect(pageKey("/voice/n1", true)).toBe("/voice");
    // The students' list is the area's first page.
    expect(pageKey("/schools", true)).toBe(pageKey("/schools/students/s1", true));
    expect(pageKey("/schools/students/s1", false)).toBe("/schools/students/s1");
    expect(pageKey("/money/transactions/1/more", true)).toBe("/money/transactions/1/more");
    expect(pageKey("/money/transactionsx", true)).toBe("/money/transactionsx");
  });
  it("is its own on a page under a list that is not one of its rows", () => {
    for (const p of ["/invoices/new", "/invoices/match", "/invoices/settings", "/payments/several", "/invoices/INV-0002/edit", "/schools/students/new", "/schools/families", "/voice/about"]) expect(pageKey(p, true)).toBe(p);
  });
});

describe("the search key", () => {
  const k = { key: "k", ctrlKey: false, metaKey: false, altKey: false, shiftKey: false };
  it("is Ctrl K or ⌘K, and nothing near it", () => {
    expect(asksSearch({ ...k, ctrlKey: true })).toBe(true);
    expect(asksSearch({ ...k, key: "K", metaKey: true })).toBe(true);
    expect(asksSearch(k)).toBe(false);
    expect(asksSearch({ ...k, ctrlKey: true, shiftKey: true })).toBe(false);
    expect(asksSearch({ ...k, ctrlKey: true, key: "j" })).toBe(false);
  });
  it("is written as the computer writes it", () => {
    expect(searchKeys("MacIntel")).toBe("⌘K");
    expect(searchKeys("Win32")).toBe("Ctrl K");
  });
});
