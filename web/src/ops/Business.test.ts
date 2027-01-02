import { describe, expect, it } from "vitest";
import { tenantKind } from "./Business";
import { against, foundBy, limitName, limitValue, nextWords, pausedWords, planWords, raiseWords, smallRaise, toLookAt, waiting } from "./business";
import type { BusinessCards, BusinessView, OpsSubscription } from "./client";

const sub = (over: Partial<OpsSubscription>): OpsSubscription => ({
  plan: "starter", interval: "monthly", status: "active", period_start: "2026-01-01T00:00:00Z", period_end: "2026-02-01T00:00:00Z", trial_end: null,
  comp_until: null, past_due_since: null, cancel_at_period_end: false, pending_plan: null, ...over,
});
const none = { count: 0, oldest: null };
const cards = (): BusinessCards => ({
  period: { now: {}, before: {} },
  selling: { page: null, fronts: [], items: 0, services: 0, discount_codes: 0, places: 0, websites: [], to_accept: none },
  money: { wallet: null, bank_set_at: null, withdrawals_waiting: none, withdrawals_failed: 0, payments_unknown: none, payments_failed: 0, invoices_open: 0, invoices_overdue: 0, invoices_disputed: 0 },
  schools: null,
  automation: { workflows: 0, live: 0, runs: 0, failed: 0, to_check: none, approvals: none, connections: [], refused: [] },
  channels: { whatsapp: [], sent: 0, failed: 0, staff_failed: 0, notices_failed: 0, sites: 0, sites_failing: 0, email_addresses: 0, email_addresses_stopped: 0, ussd: 0 },
  team: { owners: [{ id: "u", name: "Ada", status: "active" }], roles: [], invited: 0, riders: 0, last_seen: null },
  bills: null,
});
const view = (c: BusinessCards, s?: OpsSubscription): BusinessView => ({
  tenant: { id: "t", name: "Ada Foods", parent_id: null, status: "active", created_at: "", plan: null, subscription_status: null, pool: "shared", kind: "business" },
  subscription: s ?? null,
  cards: c,
});

describe("a business's page", () => {
  it("names a person's money space a personal wallet, never a business", () => {
    expect(tenantKind("personal")).toBe("Personal wallet");
    expect(tenantKind("group")).toBe("Group wallet");
    expect(tenantKind("business")).toBe("Business");
    expect(tenantKind("workflows")).toBe("Workflows");
  });
  it("says nothing is wrong when nothing is", () => {
    expect(toLookAt(view(cards()))).toEqual([]);
    expect(toLookAt({ tenant: view(cards()).tenant })).toEqual([]);
  });
  it("says what is wrong, in words", () => {
    const c = cards();
    c.selling.page = { address: "ada", url: "", status: "published", published_at: null, paused: "this month's 100 orders, the plan's limit", reopen_at: null, catalogue_synced_at: null, catalogue_failed: false };
    c.money.payments_unknown = { count: 1, oldest: null };
    c.automation = { ...c.automation, runs: 10, failed: 2, connections: [{ service: "paystack", status: "expired", count: 1 }] };
    c.team.owners = [{ id: "u", name: "Ada", status: "disabled" }];
    expect(toLookAt(view(c, sub({ status: "past_due" }))).map((l) => l.text)).toEqual([
      "Its plan is unpaid.",
      "Its page takes no orders or bookings: this month's 100 orders, the plan's limit.",
      "1 payment sent, and the bank has not said if it arrived.",
      "2 of 10 runs failed in 7 days.",
      "Its connection to paystack has expired.",
      "Nobody who can sign in owns it.",
    ]);
    // Closed and removed: nothing is left to look at.
    const gone = view(c, sub({ status: "past_due" }));
    expect(toLookAt({ ...gone, tenant: { ...gone.tenant, status: "deleted" } })).toEqual([]);
  });
  it("says why a page is paused for an unpaid plan, not the word kept for it", () => {
    expect(pausedWords("unpaid")).toBe("it has had no paid Taskiem plan for a month");
    expect(pausedWords("this month's 100 orders, the plan's limit")).toBe("this month's 100 orders, the plan's limit");
  });
  it("does not make much of a few failures", () => {
    const c = cards();
    c.automation = { ...c.automation, runs: 9, failed: 9 };
    c.channels = { ...c.channels, sent: 100, failed: 19 };
    expect(toLookAt(view(c))).toEqual([]);
  });
  it("says a plan's state", () => {
    expect(planWords(null)).toMatch(/^No subscription/);
    expect(planWords(sub({ status: "comped" }))).toBe("Free, with no end");
    expect(planWords(sub({ status: "trial", trial_end: "2026-02-01T00:00:00Z" }))).toMatch(/^On trial until /);
    expect(planWords(sub({ cancel_at_period_end: true }))).toMatch(/^Paid, and ends /);
  });
  it("says figures and limits", () => {
    expect(against(500000, undefined, true)).toBe("₦5,000 (₦0 before)");
    expect(waiting(none)).toBe("None");
    expect(limitName("max_running_runs")).toBe("Running runs");
    expect(limitName("ai_monthly_tokens")).toBe("AI monthly tokens");
    expect(limitValue(0, "runs (0: no limit)")).toBe("no limit");
    expect(limitValue(0, "minutes (0: container steps are off)")).toBe("container steps are off");
    expect(limitValue(12000, "runs (0: no limit)")).toBe("12,000");
    expect(foundBy("name")).toBe("");
    expect(foundBy("account")).toMatch(/paid into/);
  });
});

describe("raising a limit", () => {
  const small = { times: 2, days: 31 };
  const today = new Date("2026-12-27T10:00:00Z");
  it("takes one person up to twice as much for a month", () => {
    expect(smallRaise(100, 200, "2027-01-26", small, today)).toBe(true);
    expect(smallRaise(100, 201, "2026-12-30", small, today)).toBe(false);
    expect(smallRaise(100, 0, "2026-12-30", small, today)).toBe(false);
    expect(smallRaise(100, 150, "2027-01-28", small, today)).toBe(false);
  });
  it("says what follows a plan", () => {
    const at = "1 February";
    expect(nextWords({ plan: "starter", free: false, at }, at)).toBe("starter, from 1 February");
    expect(nextWords({ plan: "self_hosted", free: true, at }, at)).toBe("Back to self_hosted, free, from 1 February");
    expect(nextWords({ plan: "", free: false, at }, at)).toBe("Ends, 1 February");
  });
  it("says that container steps are off, not without a limit", () => {
    expect(raiseWords({ key: "container_minutes_monthly", was: 0, value: 600, until: "2027-01-31" })).toContain("from off to 600");
  });
  it("says what a request asks for", () => {
    expect(raiseWords({ key: "max_queued_runs", was: 10000, value: 0, until: "2027-01-31" })).toMatch(/: from 10,000 to no limit, until the end of 31 January 2027\.$/);
  });
});
