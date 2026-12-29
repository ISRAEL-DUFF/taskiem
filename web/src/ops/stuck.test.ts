import { expect, test } from "vitest";
import type { OpsPlatformKey, OpsService, OpsStuckKind } from "./client";
import { howItFails, keyBadge, keyWords, serviceBadge, servicesSummary, serviceWords, stuckAbout, stuckSummary, whatWaits } from "./stuck";

const k = (over: Partial<OpsStuckKind>): OpsStuckKind => ({ kind: "orders", one: "order not taken in", more: "orders not taken in", alarm: "page", again: true, count: 0, oldest_at: null, businesses: 0, list: [], ...over });
const s = (over: Partial<OpsService>): OpsService => ({ connector: "paystack", name: "Paystack", state: "ok", ok: 4, refused: 0, failed: 0, businesses: 0, day_ok: 4, day_refused: 0, day_failed: 0, last_ok_at: null, last_failed_at: null, failing_since: null, fault: null, ...over });
const key = (over: Partial<OpsPlatformKey>): OpsPlatformKey => ({ key: "data_tables", label: "The Xenibase key for data tables", down: false, bad: false, warns: false, checked_at: "2026-12-28T10:00:00Z", ok_at: null, bad_since: null, ends_at: null, ...over });

test("one line says what waits; a business's own connections are no alarm", () => {
  expect(stuckSummary([k({})])).toBe("Nothing waits too long.");
  expect(stuckSummary([k({ count: 1 }), k({ kind: "forms", one: "form not taken in", more: "forms not taken in", count: 3 })])).toBe("1 order not taken in, 3 forms not taken in.");
  expect(stuckSummary([k({ kind: "webhooks", alarm: "none", count: 2 })])).toContain("own connections need a look");
  for (const kind of ["orders", "forms", "unread", "family", "emails", "kept", "bill_copies", "order_copies", "refunds", "form_files", "table_keys", "tables", "webhooks", "polls", "own_keys"]) expect(stuckAbout(kind), kind).not.toBe("");
  expect(whatWaits("order_copies", "stock")).toBe("the stock");
  // Every kind of link_orders_due, but refunds: they are a kind of their own.
  for (const what of ["order", "mirror", "invoice", "receipt", "prices", "credit", "start", "stock", "adjust", "unpaid", "accept", "blocked", "switch"]) expect(whatWaits("order_copies", what), what).toContain(" ");
  expect(whatWaits("webhooks", "paystack@1")).toBeNull();
});

test("a service that fails says for how many, and how", () => {
  const f = s({ state: "failing", ok: 2, failed: 8, businesses: 3, fault: "http 503" });
  expect(serviceBadge(f).text).toBe("Failing");
  expect(serviceWords(f)).toBe("8 of 10 calls in the last hour got no answer, for 3 businesses: it answered with error 503.");
  expect(howItFails("too slow")).toBe("it took too long");
  expect(servicesSummary([f], [key({ warns: true })])).toBe("Paystack does not answer. 1 key or model of ours to look at.");
  expect(servicesSummary([s({})], [])).toBe("Every service used in the last hour answers.");
});

test("a key of the server's says when it ends", () => {
  expect(keyBadge(key({ warns: true })).text).toBe("Ends soon");
  expect(keyBadge(key({ down: true, bad: true })).text).toBe("Does not work");
  expect(keyWords(key({ ends_at: "2099-01-20T00:00:00Z" }))).toContain("It ends on 20 January 2099.");
  const past = key({ bad: true, ends_at: "2026-01-20T00:00:00Z" });
  expect(keyBadge(past).text).toBe("Ended");
  expect(keyWords(past)).toContain("It ended on 20 January 2026.");
});
