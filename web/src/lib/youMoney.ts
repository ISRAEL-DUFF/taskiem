// Money on You (docs/spec/personal-money.md §4, §5, §7): a person's own
// wallet, transfers, bills, Taskiem chat and Smartos use the business's own
// pages, given the person's money in place of a business's. The server
// mounts the business's money handlers under /v1/me/ (/v1/me/payments,
// /v1/me/bills/…, /v1/me/transactions, /v1/me/taskiem-chat …), so the web
// does what the app does (mobile/lib/app/you_money.dart): while the session
// is the person's own (You), every business money call is sent to its
// /v1/me/ address (api.ts asks youPath), and anything else of a business's
// money is refused here, before it is asked (not_on_you). A business's
// session is untouched: there, nothing is rewritten.
//
// Pure helpers (and the one switch), tested on their own.

import { naira } from "./invoices";

/** A business money address and the /v1/me/ one that serves the person's
 * own money (api/you_pay.go, you_wallet.go, you_chat.go). */
export const YOU_ROUTES: [RegExp, string][] = [
  [/^\/v1\/payments(\/.*)?$/, "/v1/me/payments$1"],
  [/^\/v1\/bills\/(billers|billers\/[^/]+\/products|validate|purchases)$/, "/v1/me/bills/$1"],
  [/^\/v1\/money\/entries$/, "/v1/me/transactions"],
  [/^\/v1\/money\/entries\/([^/]+)$/, "/v1/me/transactions/$1"],
  [/^\/v1\/money\/exports\/log$/, "/v1/me/statement"],
  [/^\/v1\/taskiem-chat(\/menus\/[^/]+\/close|\/files|\/[^/]+\/recording)?$/, "/v1/me/taskiem-chat$1"],
  // The business's live stream: on You, the Taskiem chat's own.
  [/^\/v1\/chat\/stream$/, "/v1/me/taskiem-chat/stream"],
  [/^\/v1\/chat\/actions(\/[^/]+\/(choices|run))?$/, "/v1/me/chat/actions$1"],
  // Saved things and Smartos: the person's own (Mine).
  [/^\/v1\/saved$/, "/v1/me/saved"],
  [/^\/v1\/saved\/group$/, "/v1/me/saved/group"],
  [/^\/v1\/saved\/suggestions\/(group|dismiss)$/, "/v1/me/saved/suggestions/$1"],
  [/^\/v1\/saved\/step-up\/options$/, "/v1/me/saved/step-up/options"],
  [/^\/v1\/saved\/(?!(?:provider|check)$)([^/]+)(\/parts|\/ungroup|\/reveal)?$/, "/v1/me/saved/$1$2"],
];

/** Business money addresses: one of these with no /v1/me/ address is a
 * business's own thing (invoices, batches, payroll), refused on You. */
const MONEY = /^\/v1\/(payments|payment-batches|bills|money|taskiem-chat|chat\/|saved|receive-money|settings\/receive-money|invoices|payroll|pay-limits|chat-diary|supplier-prices|link-chats|stock|chat-refs|settings\/chat-tools)/;

/** The passkey confirmations the person's money asks for: on You they are
 * asked of the wallet's own step-up (POST /v1/me/wallet/step-up/options). */
export const YOU_STEP_UPS = new Set(["money.pay", "you.withdraw", "you.bank_account", "you.pay_limit"]);

/** The /v1/me/ address of a business money call; the path itself when it
 * is not a business money call; null for a business's own thing. */
export function youPath(path: string, body?: unknown): string | null {
  const q = path.indexOf("?");
  const bare = q < 0 ? path : path.slice(0, q);
  const rest = q < 0 ? "" : path.slice(q);
  if (bare === "/v1/me/step-up/options") {
    const op = body && typeof body === "object" ? (body as { operation?: unknown }).operation : undefined;
    return typeof op === "string" && YOU_STEP_UPS.has(op) ? `/v1/me/wallet/step-up/options${rest}` : path;
  }
  if (bare === "/v1/me" || bare.startsWith("/v1/me/")) return path;
  for (const [from, to] of YOU_ROUTES) {
    const m = from.exec(bare);
    if (!m) continue;
    return to.replace(/\$(\d)/g, (_, i: string) => m[Number(i)] ?? "") + rest;
  }
  return MONEY.test(bare) ? null : path;
}

/** Said for a business's thing asked on You. */
export const NOT_ON_YOU = "That is for a business. Start something to have one.";

// --- the switch: the session is the person's own (You) ---

let on = false;

/** Turned on while the signed-in session is the person's own (auth.tsx). */
export function setYouMoney(v: boolean) {
  on = v;
  keys.clear();
}

/** Whether business money calls go to the person's /v1/me/ addresses. */
export const youMoneyOn = () => on;

/** An API address as the session asks it: a link (a PDF, a download). */
export const apiHref = (path: string) => (on ? (youPath(path) ?? path) : path);

/** A page's address on the web as You has it: a business money page's
 * place on You (a payment, Transactions, the Taskiem chat); others as
 * they are. */
export function pageLink(path: string): string {
  if (!on) return path;
  const m = /^\/payments\/([^/?#]+)$/.exec(path);
  if (m) return `/you/payments/${m[1]}`;
  if (path === "/payments") return "/you/pay";
  if (path.startsWith("/money/transactions")) return `/you/wallet/transactions${path.slice("/money/transactions".length)}`;
  if (path === "/chat?with=taskiem") return "/you/taskiem";
  if (path === "/account") return "/you/settings";
  return path;
}

// --- Idempotency-Keys for paying and buying on You (§5) ---

/** Asking to pay or buy on You: each is sent with an Idempotency-Key. */
export const KEYED = /^\/v1\/me\/(payments|bills\/purchases)$/;

const keys = new Map<string, { body: string; key: string }>();
let n = 0;

/**
 * The key for a request: the same request sent again (a retry after the
 * network failed) takes the same key, so it is made once; another
 * request, or one after it was made, a new key.
 */
export function requestKey(path: string, body: string): string {
  const was = keys.get(path);
  if (was && was.body === body) return was.key;
  const key = `web-${Date.now().toString(36)}-${(++n).toString(36)}-${Math.random().toString(36).slice(2, 8)}`;
  keys.set(path, { body, key });
  return key;
}

/** Made (or refused by the server): the next request is a new one. */
export function requestDone(path: string) {
  keys.delete(path);
}

// --- the wallet (GET /v1/me/wallet) ---

export interface YouBankAccount {
  bank: string;
  bank_code: string;
  account_number: string;
  account_name: string;
  checked: boolean;
  /** Withdrawals reach it from then (changed less than a day ago). */
  withdraw_from?: string;
}

export interface YouWallet {
  balance_kobo: number | null;
  balance_problem?: string;
  account_number: string | null;
  bank_name: string;
  account_name: string;
  account_problem?: string;
  tier: string;
  limits: { payment_kobo: number; day_kobo: number; words: string } | null;
  opened_at: string;
  /** active, on_hold or closed. */
  status?: string;
  /** Whose hold stops payments out of it now, when one does. */
  payouts_held?: "one" | "everyone";
}

/** Payments out are paused (docs/operator-console.md#payouts-on-hold). */
export const heldWords = (whose: "one" | "everyone") =>
  whose === "everyone"
    ? "Taskiem has paused payments out for everyone for now. Money still comes in, and nothing in the wallet is lost."
    : "Taskiem has paused payments out of this wallet. Money still comes in. Write to Taskiem's support to know why.";

export interface YouWalletView {
  available: boolean;
  wallet: YouWallet | null;
  asks: string[];
  why: Record<string, string>;
  withdraw_to: YouBankAccount | null;
  pay_limit_kobo: number | null;
  finish?: boolean;
}

/** Where the wallet stands, for the page: before opening, being finished,
 * on hold, closed, or open. */
export type WalletState = "unavailable" | "open_me" | "finish" | "on_hold" | "closed" | "open";

export function walletState(v: YouWalletView): WalletState {
  if (!v.wallet) return v.finish ? "finish" : v.available ? "open_me" : "unavailable";
  if (v.wallet.status === "on_hold") return "on_hold";
  if (v.wallet.status === "closed") return "closed";
  if (v.finish || !v.wallet.account_number) return "finish";
  return "open";
}

/** Ten digits, spaced as people read them: 012 345 6789. */
export const spaced = (n: string) => n.replace(/^(\d{3})(\d{3})(\d{4})$/, "$1 $2 $3");

/** The tier in words: "Starter wallet" and its limits. */
export function tierWords(w: Pick<YouWallet, "tier" | "limits">): string {
  const name = /^TIER_(\d+)$/.exec(w.tier)?.[1];
  const head = name === "1" ? "Starter wallet" : name ? `Level ${name} wallet` : "Your wallet";
  return w.limits?.words ? `${head}. ${w.limits.words}` : head;
}

/** The person's own account in a line: "GTBank · 012 345 6789 · Tolu Ade". */
export const bankLine = (a: YouBankAccount) => [a.bank, spaced(a.account_number), a.account_name].filter(Boolean).join(" · ");

/** What opening asks, with its label and how it is typed. */
export const OPEN_FIELDS: Record<string, { label: string; type: string; inputMode?: "numeric" | "email"; max: number }> = {
  email: { label: "Your email", type: "email", inputMode: "email", max: 200 },
  bvn: { label: "Your BVN", type: "text", inputMode: "numeric", max: 11 },
};

/** What is wrong with what opening was given, before it is sent. */
export function openProblem(asks: string[], v: Record<string, string>): string | null {
  if (asks.includes("email") && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test((v.email ?? "").trim())) return "Type your email, such as tolu@example.com.";
  if (asks.includes("bvn") && !/^\d{11}$/.test((v.bvn ?? "").replace(/\s/g, ""))) return "Your BVN is 11 digits.";
  return null;
}

// --- withdrawing (POST /v1/me/wallet/withdraw, GET …/withdrawals/{run}) ---

export interface YouWithdrawal {
  run_id: string;
  request_id?: string;
  amount_kobo: number;
  to: YouBankAccount;
  at?: string;
  /** sending, checking, paid, failed, unknown. */
  state?: string;
  words?: string;
}

/** A withdrawal still on its way: followed. */
export const stillGoing = (state?: string) => !state || state === "sending" || state === "checking";

/** A withdrawal's state in a few words and a tone. */
export function withdrawalState(w: Pick<YouWithdrawal, "state" | "amount_kobo" | "to" | "words">): { title: string; words: string; tone: "ok" | "warn" | "danger" | "info" } {
  const to = `${w.to.bank} ••${w.to.account_number.slice(-4)}`;
  switch (w.state) {
    case "paid":
      return { title: "Sent", words: w.words || `${naira(w.amount_kobo)} sent to ${to}.`, tone: "ok" };
    case "failed":
      return { title: "Not sent", words: w.words || "It was not sent: nothing left your wallet.", tone: "danger" };
    case "unknown":
      return { title: "Not known yet", words: w.words || "The bank has not said how it ended. Taskiem is checking; it counts in today's limits until then.", tone: "warn" };
    case "checking":
      return { title: "Being checked", words: "Taskiem is checking it with the bank.", tone: "info" };
    default:
      return { title: "On its way", words: `Sending ${naira(w.amount_kobo)} to ${to}…`, tone: "info" };
  }
}

/** The amount typed, in kobo, and what is wrong with it. */
export function withdrawCheck(typed: string, balance?: number | null): { kobo?: number; problem?: string } {
  const t = typed.replace(/[₦,\s]/g, "");
  if (!t) return {};
  if (!/^\d+(\.\d{1,2})?$/.test(t)) return { problem: "Type an amount in naira, such as 5000." };
  const kobo = Math.round(Number(t) * 100);
  if (kobo < 100) return { problem: "Withdraw at least ₦1." };
  if (balance != null && kobo > balance) return { kobo, problem: `Your wallet holds ${naira(balance)}. The bank's fee comes on top.` };
  return { kobo };
}

// --- a withdrawal's key ---

const WD_KEYS = "taskiem.withdraw-keys";

const readKeys = (): Record<string, string> => {
  try {
    const raw = window.sessionStorage.getItem(WD_KEYS);
    const v: unknown = raw ? JSON.parse(raw) : {};
    return v && typeof v === "object" ? (v as Record<string, string>) : {};
  } catch {
    return {};
  }
};

const writeKeys = (k: Record<string, string>) => {
  try {
    window.sessionStorage.setItem(WD_KEYS, JSON.stringify(k));
  } catch {
    // Not kept (a private window): the page's own copy still holds it.
  }
};

const mem = new Map<string, string>();

/** The key of a withdrawal of [kobo]: the same until Taskiem gave a
 * definite answer for it (made, or refused), kept across leaving the page
 * and coming back in this tab, so a withdrawal asked again after the
 * network failed, or after going away mid-request, is the same one. */
export function withdrawKey(kobo: number): string {
  const k = readKeys()[String(kobo)] ?? mem.get(String(kobo)) ?? `wd-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;
  mem.set(String(kobo), k);
  writeKeys({ ...readKeys(), [String(kobo)]: k });
  return k;
}

/** Taskiem answered for the withdrawal of [kobo]: the next is a new one. */
export function withdrawKeyDone(kobo: number) {
  mem.delete(String(kobo));
  writeKeys(Object.fromEntries(Object.entries(readKeys()).filter(([k]) => k !== String(kobo))));
}

/** Whether [e] leaves it unknown whether a request reached Taskiem (no
 * answer, too many at once, or Taskiem could not finish): asked again with
 * the same key. */
export const mayHaveReached = (e: unknown): boolean => {
  // An ApiError (not imported here: api.ts imports this file).
  const status = e instanceof Error ? (e as unknown as { status?: unknown }).status : undefined;
  return typeof status === "number" && (status === 0 || status === 429 || status >= 500);
};

/** Said when a withdrawal's answer never came. */
export const WITHDRAW_LOST = "We could not hear back. It may have gone: look at your wallet before you try again.";

// --- refusals in plain words ---

const TITLES: Record<string, string> = {
  tier_limit: "Over your wallet's limit",
  over_daily_limit: "Over your daily limit",
  pin_limit: "Over your PIN's limit",
  fingerprint_limit: "Over your fingerprint's limit",
  not_enough: "Not enough in your wallet",
  short: "Not enough in your wallet",
  no_wallet: "Open your wallet first",
  wallet_closed: "Your wallet is closed",
  on_hold: "Your wallet is on hold",
  payouts_held: "Payments out are paused",
  key_reused: "Start a new one",
  no_bank_account: "Add your bank account first",
  bank_account_unchecked: "Check your bank account",
  bank_account_new: "Your bank account is new",
  bank_account_changed: "Your bank account changed",
  not_your_name: "Not in your name",
  no_such_account: "The bank found no such account",
  no_number: "Your account number is not ready",
  pin_wrong: "Wrong PIN",
  pin_locked: "Your PIN is locked",
  no_pin: "No PIN yet",
  passkey_wrong: "Passkey not accepted",
  fingerprint_wrong: "Fingerprint not accepted",
  fingerprint_expired: "Too slow: try again",
  slow_down: "Too many tries",
  not_on_you: "That is for a business",
  provider: "The bank did not answer",
};

/** A refusal's title by its code (the server's own words go under it). */
export const refusalTitle = (code: unknown): string | undefined => (typeof code === "string" ? TITLES[code] : undefined);

/** Where the person's PIN is set and changed on You. */
export const YOUR_PIN = "/you/settings#acct-your-pin";

/** The button a PIN's refusal gets on You: setting one, or changing one
 * that is locked (with a code to the phone). Undefined for any other. */
export const pinWay = (code: unknown): string | undefined => (code === "no_pin" ? "Set a PIN" : code === "pin_locked" ? "Change your PIN" : undefined);

/** The daily limit typed, in kobo (null takes it away). */
export function limitCheck(typed: string): { kobo?: number; problem?: string } {
  const t = typed.replace(/[₦,\s]/g, "");
  if (!t) return { problem: "Type a limit in naira, such as 20000." };
  if (!/^\d+$/.test(t)) return { problem: "Type a whole number of naira, such as 20000." };
  const kobo = Number(t) * 100;
  if (kobo < 100) return { problem: "At least ₦1." };
  return { kobo };
}
