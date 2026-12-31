import { afterEach, describe, expect, it, vi } from "vitest";
import { api, ApiError, getBlob, postOnce } from "../api";
import {
  apiHref,
  limitCheck,
  mayHaveReached,
  openProblem,
  pageLink,
  pinWay,
  refusalTitle,
  requestDone,
  requestKey,
  setYouMoney,
  stillGoing,
  tierWords,
  walletState,
  withdrawCheck,
  withdrawKey,
  withdrawKeyDone,
  withdrawalState,
  youPath,
  type YouWalletView,
} from "./youMoney";

describe("the person's own money at /v1/me/ (personal-money.md §5)", () => {
  it("sends each business money call to its /v1/me/ address", () => {
    const cases: [string, string][] = [
      ["/v1/payments", "/v1/me/payments"],
      ["/v1/payments?status=paid", "/v1/me/payments?status=paid"],
      ["/v1/payments/p1/confirm", "/v1/me/payments/p1/confirm"],
      ["/v1/payments/p1/receipt/pdf", "/v1/me/payments/p1/receipt/pdf"],
      ["/v1/payments/banks?account=0123456789", "/v1/me/payments/banks?account=0123456789"],
      ["/v1/payments/name-check", "/v1/me/payments/name-check"],
      ["/v1/payments/balance", "/v1/me/payments/balance"],
      ["/v1/bills/billers?category=airtime", "/v1/me/bills/billers?category=airtime"],
      ["/v1/bills/billers/mtn/products", "/v1/me/bills/billers/mtn/products"],
      ["/v1/bills/validate", "/v1/me/bills/validate"],
      ["/v1/bills/purchases", "/v1/me/bills/purchases"],
      // A voice note in the Taskiem chat on You (23 December 2026).
      ["/v1/taskiem-chat/files", "/v1/me/taskiem-chat/files"],
      ["/v1/taskiem-chat/n1/recording", "/v1/me/taskiem-chat/n1/recording"],
      ["/v1/money/entries?movements=true", "/v1/me/transactions?movements=true"],
      ["/v1/money/entries/e1?reveal=true", "/v1/me/transactions/e1?reveal=true"],
      ["/v1/money/exports/log?from=2026-12-01&to=2026-12-05&format=pdf", "/v1/me/statement?from=2026-12-01&to=2026-12-05&format=pdf"],
      ["/v1/taskiem-chat?after=x", "/v1/me/taskiem-chat?after=x"],
      ["/v1/taskiem-chat/menus/m1/close", "/v1/me/taskiem-chat/menus/m1/close"],
      ["/v1/chat/stream", "/v1/me/taskiem-chat/stream"],
      ["/v1/chat/actions", "/v1/me/chat/actions"],
      ["/v1/chat/actions/pay.person/choices", "/v1/me/chat/actions/pay.person/choices"],
      ["/v1/chat/actions/pay.person/run", "/v1/me/chat/actions/pay.person/run"],
      ["/v1/saved", "/v1/me/saved"],
      ["/v1/saved/group", "/v1/me/saved/group"],
      ["/v1/saved/s1/parts", "/v1/me/saved/s1/parts"],
      ["/v1/saved/s1/ungroup", "/v1/me/saved/s1/ungroup"],
      ["/v1/saved/suggestions", "/v1/me/saved/suggestions"],
      ["/v1/saved/suggestions/group", "/v1/me/saved/suggestions/group"],
      ["/v1/saved/suggestions/dismiss", "/v1/me/saved/suggestions/dismiss"],
      ["/v1/payments/p1/add-to-saved", "/v1/me/payments/p1/add-to-saved"],
    ];
    for (const [from, to] of cases) expect(youPath(from), from).toBe(to);
  });

  it("refuses a business's own money things, and leaves everything else", () => {
    for (const p of ["/v1/invoices", "/v1/payment-batches/b1", "/v1/money/leaks", "/v1/receive-money/withdraw", "/v1/settings/receive-money", "/v1/payroll/runs", "/v1/saved/provider", "/v1/link-chats", "/v1/bills"])
      expect(youPath(p), p).toBeNull();
    for (const p of ["/v1/me", "/v1/me/wallet", "/v1/me/saved/s1", "/v1/discover/search", "/v1/people/lookup", "/v1/auth/logout"]) expect(youPath(p), p).toBe(p);
  });

  it("asks the wallet's own step-up for money on You, and leaves the rest", () => {
    expect(youPath("/v1/me/step-up/options", { operation: "money.pay", target: "payment:p1" })).toBe("/v1/me/wallet/step-up/options");
    expect(youPath("/v1/me/step-up/options", { operation: "you.withdraw" })).toBe("/v1/me/wallet/step-up/options");
    expect(youPath("/v1/me/step-up/options", { operation: "account.reauth" })).toBe("/v1/me/step-up/options");
  });
});

describe("the switch, in the API's own requests", () => {
  afterEach(() => {
    setYouMoney(false);
    vi.unstubAllGlobals();
  });
  function serve(status = 200, body: object = { ok: true }) {
    const asked: { url: string; headers: Record<string, string>; method: string }[] = [];
    vi.stubGlobal("window", { dispatchEvent: () => true, location: { pathname: "/" } });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init: RequestInit) => {
        asked.push({ url, method: init.method ?? "GET", headers: init.headers as Record<string, string> });
        return new Response(JSON.stringify(body), { status });
      }),
    );
    return asked;
  }

  it("rewrites nothing for a business's session", async () => {
    const asked = serve();
    await api("GET", "/v1/payments");
    expect(asked[0]?.url).toBe("/v1/payments");
    expect(apiHref("/v1/payments/p1/receipt/pdf")).toBe("/v1/payments/p1/receipt/pdf");
    expect(pageLink("/payments/p1")).toBe("/payments/p1");
  });

  it("on You: the /v1/me/ address, and a business's thing refused before it is asked", async () => {
    setYouMoney(true);
    const asked = serve();
    await api("GET", "/v1/money/entries?movements=true");
    expect(asked[0]?.url).toBe("/v1/me/transactions?movements=true");
    await getBlob("/v1/payments/p1/receipt/pdf");
    expect(asked[1]?.url).toBe("/v1/me/payments/p1/receipt/pdf");
    await api("POST", "/v1/me/step-up/options", { operation: "money.pay", target: "payment:p1" });
    expect(asked[2]?.url).toBe("/v1/me/wallet/step-up/options");
    const e = await api("GET", "/v1/invoices").catch((x: unknown) => x);
    expect(e).toBeInstanceOf(ApiError);
    expect((e as ApiError).body.code).toBe("not_on_you");
    expect(asked).toHaveLength(3);
    expect(apiHref("/v1/money/exports/log?from=a")).toBe("/v1/me/statement?from=a");
    expect(pageLink("/payments/p1")).toBe("/you/payments/p1");
    expect(pageLink("/money/transactions/e1")).toBe("/you/wallet/transactions/e1");
    expect(pageLink("/chat?with=taskiem")).toBe("/you/taskiem");
  });

  it("pays and buys once per request: a retry after the network failed takes the same key", async () => {
    setYouMoney(true);
    const asked: { url: string; key?: string }[] = [];
    let fail = true;
    vi.stubGlobal("window", { dispatchEvent: () => true, location: { pathname: "/" } });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (url: string, init: RequestInit) => {
        asked.push({ url, key: (init.headers as Record<string, string>)["Idempotency-Key"] });
        if (fail) throw new TypeError("network");
        return new Response(JSON.stringify({ payment: { id: "p1" } }), { status: 201 });
      }),
    );
    const body = { payee: "@mum", amount_kobo: 500000 };
    await expect(api("POST", "/v1/payments", body)).rejects.toBeInstanceOf(ApiError);
    fail = false;
    await api("POST", "/v1/payments", body);
    expect(asked[0]?.url).toBe("/v1/me/payments");
    expect(asked[0]?.key).toBeTruthy();
    expect(asked[1]?.key).toBe(asked[0]?.key);
    // Made: the same words again are a new payment, with a new key.
    await api("POST", "/v1/payments", body);
    expect(asked[2]?.key).not.toBe(asked[0]?.key);
    // A bill too; a withdrawal keeps the key it was given.
    await api("POST", "/v1/bills/purchases", { category: "airtime" });
    expect(asked[3]?.url).toBe("/v1/me/bills/purchases");
    expect(asked[3]?.key).toBeTruthy();
    await postOnce("/v1/me/wallet/withdraw", "mine", { amount_kobo: 100 });
    expect(asked[4]?.key).toBe("mine");
  });

  it("keeps the key after a 429 or a 5xx (it may have been made), a new one after any other answer", async () => {
    setYouMoney(true);
    const asked: string[] = [];
    let status = 503;
    vi.stubGlobal("window", { dispatchEvent: () => true, location: { pathname: "/" } });
    vi.stubGlobal(
      "fetch",
      vi.fn(async (_url: string, init: RequestInit) => {
        asked.push((init.headers as Record<string, string>)["Idempotency-Key"] ?? "");
        return new Response(JSON.stringify(status < 300 ? { payment: { id: "p1" } } : { error: "x", code: "x" }), { status });
      }),
    );
    const body = { payee: "@ada", amount_kobo: 700000 };
    await expect(api("POST", "/v1/payments", body)).rejects.toBeInstanceOf(ApiError);
    status = 429;
    await expect(api("POST", "/v1/payments", body)).rejects.toBeInstanceOf(ApiError);
    status = 409;
    await expect(api("POST", "/v1/payments", body)).rejects.toBeInstanceOf(ApiError);
    status = 201;
    await api("POST", "/v1/payments", body);
    expect(asked[1]).toBe(asked[0]);
    expect(asked[2]).toBe(asked[0]);
    expect(asked[3]).not.toBe(asked[0]);
  });

  it("a withdrawal's key: one per amount, kept until Taskiem answered for it, and across leaving the page", () => {
    const store = new Map<string, string>();
    vi.stubGlobal("window", { sessionStorage: { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v) } });
    const a = withdrawKey(1000000);
    expect(a).toMatch(/^wd-/);
    expect(withdrawKey(1000000)).toBe(a);
    expect(withdrawKey(2000000)).not.toBe(a);
    expect(JSON.parse(store.get("taskiem.withdraw-keys") ?? "{}")["1000000"]).toBe(a);
    withdrawKeyDone(1000000);
    expect(withdrawKey(1000000)).not.toBe(a);
    // No storage at all (a private window): still one key while the page is open.
    vi.stubGlobal("window", {
      sessionStorage: {
        getItem: () => {
          throw new Error("blocked");
        },
        setItem: () => {
          throw new Error("blocked");
        },
      },
    });
    const b = withdrawKey(300000);
    expect(withdrawKey(300000)).toBe(b);
    expect(mayHaveReached(new ApiError(0, "offline"))).toBe(true);
    expect(mayHaveReached(new ApiError(502, "x"))).toBe(true);
    expect(mayHaveReached(new ApiError(409, "x"))).toBe(false);
  });

  it("a business's payment is asked with no key of the web's", async () => {
    const asked = serve(201, { payment: { id: "p1" } });
    await api("POST", "/v1/payments", { payee: "@mum" });
    expect(asked[0]?.headers["Idempotency-Key"]).toBeUndefined();
  });

  it("keys: the same body the same key until done", () => {
    const a = requestKey("/v1/me/payments", "x");
    expect(requestKey("/v1/me/payments", "x")).toBe(a);
    expect(requestKey("/v1/me/payments", "y")).not.toBe(a);
    requestDone("/v1/me/payments");
    expect(requestKey("/v1/me/payments", "y")).not.toBe(a);
  });
});

describe("the wallet's words", () => {
  const view = (over: Partial<YouWalletView> = {}): YouWalletView => ({ available: true, wallet: null, asks: ["email", "bvn"], why: {}, withdraw_to: null, pay_limit_kobo: null, ...over });
  const wallet = { balance_kobo: 100, account_number: "0123456789", bank_name: "Wema Bank", account_name: "Tolu Ade", tier: "TIER_1", limits: { payment_kobo: 5000000, day_kobo: 5000000, words: "Up to ₦50,000 a payment and ₦50,000 a day." }, opened_at: "" };

  it("knows where the wallet stands", () => {
    expect(walletState(view())).toBe("open_me");
    expect(walletState(view({ available: false }))).toBe("unavailable");
    expect(walletState(view({ finish: true }))).toBe("finish");
    expect(walletState(view({ wallet }))).toBe("open");
    expect(walletState(view({ wallet: { ...wallet, account_number: null }, finish: true }))).toBe("finish");
    expect(walletState(view({ wallet: { ...wallet, status: "on_hold" } }))).toBe("on_hold");
    expect(walletState(view({ wallet: { ...wallet, status: "closed" } }))).toBe("closed");
  });

  it("says the tier and checks what opening is given", () => {
    expect(tierWords(wallet)).toBe("Starter wallet. Up to ₦50,000 a payment and ₦50,000 a day.");
    expect(tierWords({ tier: "TIER_2", limits: null })).toBe("Level 2 wallet");
    expect(openProblem(["email", "bvn"], { email: "tolu", bvn: "12345678901" })).toMatch(/email/);
    expect(openProblem(["email", "bvn"], { email: "tolu@example.com", bvn: "1234" })).toMatch(/11 digits/);
    expect(openProblem(["email", "bvn"], { email: "tolu@example.com", bvn: "123 4567 8901" })).toBeNull();
  });

  it("checks an amount to withdraw and a daily limit", () => {
    expect(withdrawCheck("")).toEqual({});
    expect(withdrawCheck("5,000")).toEqual({ kobo: 500000 });
    expect(withdrawCheck("abc").problem).toMatch(/naira/);
    expect(withdrawCheck("2000", 100000).problem).toMatch(/holds ₦1,000/);
    expect(limitCheck("20000")).toEqual({ kobo: 2000000 });
    expect(limitCheck("").problem).toBeTruthy();
  });

  it("follows a withdrawal until it ends", () => {
    const to = { bank: "GTBank", bank_code: "058", account_number: "0123456789", account_name: "Tolu Ade", checked: true };
    expect(stillGoing("sending")).toBe(true);
    expect(stillGoing("checking")).toBe(true);
    expect(stillGoing("paid")).toBe(false);
    expect(withdrawalState({ state: "paid", amount_kobo: 500000, to }).title).toBe("Sent");
    expect(withdrawalState({ state: "paid", amount_kobo: 500000, to }).words).toBe("₦5,000 sent to GTBank ••6789.");
    expect(withdrawalState({ state: "failed", amount_kobo: 1, to, words: "Your wallet's limit for today is reached." }).words).toMatch(/limit/);
    expect(withdrawalState({ state: "unknown", amount_kobo: 1, to }).title).toBe("Not known yet");
  });

  it("titles each refusal in plain words", () => {
    for (const c of ["tier_limit", "over_daily_limit", "pin_limit", "fingerprint_limit", "not_enough", "no_wallet", "wallet_closed", "on_hold", "key_reused"]) expect(refusalTitle(c), c).toBeTruthy();
    // Every code of the person's money, and bank_account_new.
    for (const c of [
      "short", "no_number", "no_bank_account", "bank_account_unchecked", "bank_account_new", "bank_account_changed", "not_your_name", "no_such_account",
      "pin_wrong", "pin_locked", "no_pin", "passkey_wrong", "fingerprint_wrong", "fingerprint_expired", "slow_down", "provider", "not_on_you",
    ])
      expect(refusalTitle(c), c).toBeTruthy();
    expect(refusalTitle("no_bank_account")).toBe("Add your bank account first");
    expect(refusalTitle("whatever")).toBeUndefined();
    // The PIN's own get a button to it.
    expect([pinWay("no_pin"), pinWay("pin_locked"), pinWay("pin_wrong"), pinWay(undefined)]).toEqual(["Set a PIN", "Change your PIN", undefined, undefined]);
  });
});
