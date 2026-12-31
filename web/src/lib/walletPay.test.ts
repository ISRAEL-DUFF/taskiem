import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, postOnce } from "../api";
import { refusalTitle } from "./youMoney";
import { keepWalletPay, orderWalletPays, showWalletPay, walletPayBody, walletPayDuePath, walletPayHead, walletPayKey, walletPayKeyAfter, walletPayLookAgain, walletPayNewAmount, walletPayRetry, walletPayTitle, WALLET_PAY_WORDS } from "./walletPay";
import { threadWithLive } from "./peoplelive";
import { groupThreadWithLive, type GroupMessage } from "./groups";
import type { PeopleMessage } from "./people";

describe("Pay from my wallet (personal-money.md phase 5)", () => {
  it("is offered only where the server says pay_from_wallet: true", () => {
    expect(showWalletPay({ pay_from_wallet: true })).toBe(true);
    expect(showWalletPay({ pay_from_wallet: false })).toBe(false);
    expect(showWalletPay({})).toBe(false);
    expect(showWalletPay(undefined)).toBe(false);
    expect(showWalletPay(null)).toBe(false);
    expect(WALLET_PAY_WORDS).toBe("Pay from my wallet");
  });

  it("pays an order by its business's id: none without it (the shop sheet is given the chat's)", () => {
    expect(orderWalletPays("b1", "MA-7KQ2")).toEqual({ order: { business_id: "b1", reference: "MA-7KQ2" } });
    expect(orderWalletPays(undefined, "MA-7KQ2")).toBeUndefined();
    expect(orderWalletPays("", "MA-7KQ2")).toBeUndefined();
    expect(walletPayBody(orderWalletPays("b1", "MA-7KQ2") ?? { order: { business_id: "", reference: "" } }, 450_000)).toEqual({ order: { business_id: "b1", reference: "MA-7KQ2" }, amount_kobo: 450_000, from: "card" });
  });

  it("says paid only when it is", () => {
    expect(["prepared", "sending", "unknown", "paid", "failed", "cancelled"].map(walletPayHead)).toEqual(["Check and pay", "Sending", "Sending", "Paid from your wallet", "Not paid", "Not paid"]);
  });

  it("asks for exactly one thing, with the amount the person saw", () => {
    expect(walletPayBody({ order: { business_id: "b1", reference: "MA-7KQ2" } }, 450000)).toEqual({
      order: { business_id: "b1", reference: "MA-7KQ2" },
      amount_kobo: 450000,
      from: "card",
    });
    expect(walletPayBody({ invoice: { chat_id: "c1", invoice_id: "i1" } })).toEqual({ invoice: { chat_id: "c1", invoice_id: "i1" }, from: "card" });
    expect(walletPayBody({ share: { chat_id: "c1", message_id: "m1" } }, 300000)).toEqual({ share: { chat_id: "c1", message_id: "m1" }, amount_kobo: 300000, from: "card" });
    expect(walletPayBody({ share: { group_id: "g1", message_id: "m1" } }, 0)).toEqual({ share: { group_id: "g1", message_id: "m1" }, from: "card" });
    const b = walletPayBody({ order: { business_id: "b1", reference: "R" } }, 100);
    for (const k of ["payee", "saved_id", "account_number", "bank_name", "mine"]) expect(b).not.toHaveProperty(k);
  });

  it("keeps its key for Try again, and takes a new one once the server answered", () => {
    const k = walletPayKey();
    expect(walletPayKeyAfter(k, new ApiError(0, "offline"))).toBe(k);
    expect(walletPayKeyAfter(k, new ApiError(502, "down"))).toBe(k);
    expect(walletPayKeyAfter(k, new ApiError(429, "slow"))).toBe(k);
    expect(walletPayKeyAfter(k, new ApiError(409, "paid", [], { code: "already_paid" }))).not.toBe(k);
    expect(walletPayKeyAfter(k)).not.toBe(k);
    expect(walletPayRetry(new ApiError(409, "x"))).toBe(false);
    expect(walletPayLookAgain(new ApiError(409, "x", [], { code: "amount_changed" }))).toBe(true);
    expect(walletPayLookAgain(new ApiError(409, "x", [], { code: "changed" }))).toBe(true);
    expect(walletPayLookAgain(new ApiError(409, "x", [], { code: "no_account" }))).toBe(false);
  });

  it("titles every refusal in plain words", () => {
    const codes = ["already_paid", "being_paid", "closed", "not_payable", "amount_changed", "changed", "no_account", "no_way", "own_share", "not_a_share", "not_accepted", "blocked", "not_your_share", "not_found", "earlier", "area_off", "other_currency"];
    for (const c of codes) expect(walletPayTitle(c), c).toBeTruthy();
    // The wallet's own, and the limits, as every payment on You.
    for (const c of ["no_wallet", "wallet_closed", "on_hold", "payouts_held", "tier_limit", "over_daily_limit", "pin_limit", "not_enough"]) expect(refusalTitle(c), c).toBeTruthy();
    expect(walletPayTitle("anything else")).toBeUndefined();
    expect(walletPayTitle(undefined)).toBeUndefined();
  });

  it("after amount_changed, offers what is due now: read from the order or the invoice's transfer", () => {
    expect(walletPayDuePath({ order: { business_id: "b 1", reference: "MK-1" } })).toBe("/v1/me/orders/b%201/MK-1");
    expect(walletPayDuePath({ invoice: { chat_id: "c1", invoice_id: "inv1" } })).toBe("/v1/me/chats/c1/invoices/inv1/transfer");
    expect(walletPayDuePath({ share: { chat_id: "c1", message_id: "m1" } })).toBeUndefined();
    const changed = new ApiError(409, "It is ₦5,000 now.", [], { code: "amount_changed" });
    expect(walletPayNewAmount(changed, 500000, 450000)).toBe(500000);
    expect(walletPayNewAmount(new ApiError(409, "x", [], { code: "amount_changed", due_kobo: 600000 }), 500000, 450000)).toBe(600000);
    expect(walletPayNewAmount(changed, 450000, 450000)).toBeUndefined();
    expect(walletPayNewAmount(changed, 0, 450000)).toBeUndefined();
    expect(walletPayNewAmount(new ApiError(409, "x", [], { code: "closed" }), 500000, 450000)).toBeUndefined();
  });

  it("keeps the last known offer when a share comes again live", () => {
    const card: { type: "split"; title: string; amount_kobo: number; what: string; paid?: boolean; pay_from_wallet?: boolean } = { type: "split", title: "Share", amount_kobo: 300000, what: "The cake" };
    const was: { id: string; card: typeof card } = { id: "m1", card: { ...card, pay_from_wallet: true } };
    expect(keepWalletPay(was, { id: "m1", card }).card?.pay_from_wallet).toBe(true);
    // Paid now: no longer offered.
    expect(keepWalletPay(was, { id: "m1", card: { ...card, paid: true } }).card?.pay_from_wallet).toBeUndefined();
    // Never offered: nothing added.
    expect(keepWalletPay({ id: "m1", card }, { id: "m1", card }).card?.pay_from_wallet).toBeUndefined();
    const m = { id: "m1", mine: false, kind: "card", body: "", created_at: "2026-12-05T10:00:00Z", card: { ...card, pay_from_wallet: true } } as unknown as PeopleMessage;
    const live = { ...m, card };
    expect(threadWithLive([m], "c1", { chat_id: "c1", message: live } as never)?.[0]?.card?.pay_from_wallet).toBe(true);
    const g = m as unknown as GroupMessage;
    expect(groupThreadWithLive([g], "g1", { group_id: "g1", message: { ...g, card } } as never)?.[0]?.card?.pay_from_wallet).toBe(true);
  });
});

describe("the request", () => {
  afterEach(() => vi.unstubAllGlobals());
  it("sends POST /v1/me/payments with its key, and the same key again on Try again", async () => {
    const asked: { url: string; key?: string; body: string }[] = [];
    let fail = true;
    vi.stubGlobal("window", { dispatchEvent: () => true, location: { pathname: "/" } });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init: RequestInit) => {
        asked.push({ url, key: (init.headers as Record<string, string>)["Idempotency-Key"], body: String(init.body) });
        if (fail) throw new TypeError("network");
        return new Response(JSON.stringify({ payment: { id: "p1", pays: { kind: "order", title: "Order R", reference: "R", settled: false } } }), { status: 201 });
      }),
    );
    const body = walletPayBody({ order: { business_id: "b1", reference: "R" } }, 450000);
    const key = walletPayKey();
    const e = await postOnce("/v1/me/payments", key, body).catch((x: unknown) => x);
    expect(e).toBeInstanceOf(ApiError);
    const again = walletPayKeyAfter(key, e);
    fail = false;
    await postOnce("/v1/me/payments", again, body);
    expect(asked.map((a) => a.url)).toEqual(["/v1/me/payments", "/v1/me/payments"]);
    expect(asked[1]?.key).toBe(asked[0]?.key);
    expect(JSON.parse(asked[0]?.body ?? "{}")).toEqual({ order: { business_id: "b1", reference: "R" }, amount_kobo: 450000, from: "card" });
  });
});
