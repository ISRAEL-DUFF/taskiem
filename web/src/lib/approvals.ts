// What an approval asks, in words for its card and its confirm sheet
// (pages/Approvals.tsx, Home's Needs you): an approval's subject is
// whatever its workflow put there, so the card leads with an amount and
// who it goes to only when the subject names them, and lists the rest.
import { formatPrice } from "./storefront";

export interface SubjectWords {
  /** "₦45,000" (a field in kobo), or the number as written. */
  amount?: string;
  /** Who it goes to: "Kunle Supplies". */
  to?: string;
  /** The account: "GTBank ••4821". */
  account?: string;
  /** Every other plain field, as [label, value]. */
  rest: [string, string][];
}

const AMOUNT = ["amount_kobo", "total_kobo", "total_naira", "amount_naira", "amount", "total"];

/** Why a payment asks for the owner's OK, and what it is for, as the payment
 * steps' subjects keep them (templates/library/pay-person.json, buy-bill.json). */
const PAY_WHY: Record<string, string> = {
  limit: "It is over the limit of the person who asked",
  changed: "The account changed since it was last paid",
  first: "Your business never paid this account before",
};
const PAY_FOR: Record<string, string> = {
  bill: "A bill",
  wages: "Wages",
  delivery: "A delivery",
  refund: "A refund",
  stock: "Stock bought",
  airtime: "Airtime",
  data: "Data",
  electricity: "Electricity",
  tv: "TV",
  utilities: "Electricity",
  subscriptions: "A TV subscription",
};
const TO = ["to", "payee", "recipient", "beneficiary", "account_name", "supplier", "customer", "name"];
const BANK = ["bank", "bank_name"];
const ACCOUNT = ["account_number", "account", "nuban"];

const plain = (v: unknown): v is string | number | boolean => typeof v === "string" || typeof v === "number" || typeof v === "boolean";

/** "amount_kobo" → "Amount", "due_date" → "Due date". */
export function fieldLabel(key: string): string {
  const words = key.replace(/_(kobo|naira)$/, "").replace(/[_-]+/g, " ").trim();
  return words ? words.charAt(0).toUpperCase() + words.slice(1) : key;
}

/** A field's value in words: kobo fields as naira, numbers with separators. */
export function fieldValue(key: string, v: string | number | boolean): string {
  if (typeof v === "number" && /_kobo$/.test(key)) return formatPrice(v);
  if (typeof v === "number" && /_naira$/.test(key)) return formatPrice(Math.round(v * 100));
  if (typeof v === "number") return v.toLocaleString("en-NG");
  if (typeof v === "boolean") return v ? "Yes" : "No";
  return v;
}

/** Which one is asked about, when no amount or payee says it: a booking's
 * number, service and time ("Booking BK-7QX4KD · Haircut · Sat 24 Oct,
 * 10:30"). Not what each answer does, nor yes or no fields. */
export function askedOf(rest: [string, string][]): string {
  return rest
    .filter(([k, v]) => k !== "Action" && v !== "Yes" && v !== "No" && v !== "")
    .slice(0, 3)
    .map(([, v]) => v)
    .join(" · ");
}

/** The subject's amount, payee, account and other fields; nothing for a subject that is not an object of fields. */
export function subjectWords(subject: unknown): SubjectWords {
  const out: SubjectWords = { rest: [] };
  if (!subject || typeof subject !== "object" || Array.isArray(subject)) return out;
  const s = subject as Record<string, unknown>;
  const used = new Set<string>();
  const first = (keys: string[], ok: (v: unknown) => boolean) => keys.find((k) => k in s && ok(s[k]));
  const amountKey = first(AMOUNT, (v) => typeof v === "number") ?? Object.keys(s).find((k) => /_kobo$/.test(k) && typeof s[k] === "number");
  if (amountKey) {
    out.amount = fieldValue(amountKey, s[amountKey] as number);
    used.add(amountKey);
  }
  const toKey = first(TO, (v) => typeof v === "string" && v.trim() !== "");
  if (toKey) {
    out.to = s[toKey] as string;
    used.add(toKey);
  }
  const bankKey = first(BANK, (v) => typeof v === "string" && v.trim() !== "");
  const accKey = first(ACCOUNT, (v) => (typeof v === "string" || typeof v === "number") && String(v).replace(/\D/g, "").length >= 4);
  if (accKey) {
    const digits = String(s[accKey]).replace(/\D/g, "");
    out.account = `${bankKey ? `${String(s[bankKey])} ` : ""}••${digits.slice(-4)}`;
    used.add(accKey);
    if (bankKey) used.add(bankKey);
  }
  // The riders' payout (templates/library/pay-riders-weekly.json): who gets
  // what, one a line, and who is not paid for want of a bank account.
  if (typeof s.riders === "number" && typeof s.pay === "string" && "total_naira" in s) {
    out.to = `${s.riders} ${s.riders === 1 ? "rider" : "riders"}`;
    out.rest = s.pay.split("; ").filter(Boolean).map((line) => {
      const [who = "", ...gets] = line.split(": ");
      return [who, gets.join(": ").replace(/NGN ([\d.]+)/g, (_, n: string) => formatPrice(Math.round(Number(n) * 100)))];
    });
    if (typeof s.not_paid === "string" && s.not_paid.trim()) out.rest.push(["Not paid: no bank account yet", s.not_paid]);
    return out;
  }
  // A payment's: its codes in words, and no bare yes or no.
  const pays = typeof s.needs_ok === "boolean" && typeof s.why === "string";
  for (const [k, v] of Object.entries(s)) {
    if (used.has(k) || !plain(v)) continue;
    if (pays && k === "needs_ok") continue;
    if (pays && k === "why") {
      const why = String(v).split(",").map((n) => PAY_WHY[n.trim()]).filter(Boolean).join(". ");
      if (why) out.rest.push(["Why it needs an OK", why]);
      continue;
    }
    if (pays && k === "for") {
      const what = PAY_FOR[String(v)];
      if (what) out.rest.push(["What for", what]);
      continue;
    }
    if (pays && k === "account_name") {
      if (v !== "") out.rest.push(["The bank says", String(v)]);
      continue;
    }
    out.rest.push([fieldLabel(k), fieldValue(k, v)]);
  }
  return out;
}
