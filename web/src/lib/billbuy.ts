// Buying airtime, data, electricity and TV (docs/spec/bills-airtime.md):
// the words and sums the Pay sheet's "Airtime, data and bills" and a
// purchase's card show. A purchase is a payment of kind "bill": prepared
// (POST /v1/bills/purchases), shown with the name the biller found large,
// confirmed as any payment is. Not the bills a supplier sends (lib/bills.ts).

import { ApiError } from "../api";
import { naira } from "./invoices";
import { payAmountKobo, type Payment } from "./payments";

export type BillCategory = "airtime" | "data" | "electricity" | "tv";
export type CustomerField = "phone" | "meter_number" | "smartcard_number";
export type MeterType = "prepaid" | "postpaid";

/** GET /v1/bills/billers: a network, an electricity company, a TV provider. */
export interface BillBiller {
  id: string;
  name: string;
  short_name: string;
  category: BillCategory;
  customer_field: CustomerField;
  meter_types: MeterType[] | null;
  min_amount_kobo: number;
  max_amount_kobo: number;
  /** Bought by product (a data plan, a bouquet) at its price. */
  fixed_price: boolean;
}

/** GET /v1/bills/billers/{id}/products: a data plan or a bouquet. */
export interface BillProduct {
  code: string;
  name: string;
  amount_kobo: number;
  validity_days?: number;
}

/** POST /v1/bills/validate's answer. */
export interface BillCheckAnswer {
  valid: boolean;
  customer_name?: string;
  address?: string;
  current_product?: string;
  min_amount_kobo?: number;
  outstanding_kobo?: number;
  meter_type?: MeterType;
}

/** What a purchase buys, on its payment (Payment.bill). */
export interface PaymentBill {
  category: BillCategory;
  biller_id: string;
  biller: string;
  customer_field: CustomerField;
  /** The phone, meter or smartcard masked (••4567). */
  customer: string;
  customer_name?: string | null;
  product_code?: string | null;
  product?: string | null;
  meter_type?: MeterType | null;
  network_guess?: string | null;
  units?: string | null;
  has_token: boolean;
  /** A meter's address: on the payment read alone. */
  address?: string;
  /** A prepaid meter's token, once paid: on the payment read alone. */
  token?: string;
}

/** The four kinds, in the order the sheet offers them. */
export const BILL_KINDS: { category: BillCategory; title: string; line: string; icon: string }[] = [
  { category: "airtime", title: "Airtime", line: "MTN, Airtel, Glo, 9mobile", icon: "phone" },
  { category: "data", title: "Data", line: "A plan for a phone", icon: "data" },
  { category: "electricity", title: "Electricity", line: "Prepaid or postpaid meter", icon: "bolt" },
  { category: "tv", title: "TV", line: "DStv, GOtv and others", icon: "tv" },
];

export const billKindTitle = (c: BillCategory) => BILL_KINDS.find((k) => k.category === c)?.title ?? c;

/** Who sells it, as the sheet asks: "Which network?". */
export function billerQuestion(c: BillCategory): string {
  return { airtime: "Which network?", data: "Which network?", electricity: "Which electricity company?", tv: "Which TV provider?" }[c];
}

/** What is chosen from a biller: "Which plan?", "Which bouquet?". */
export const productQuestion = (c: BillCategory) => (c === "tv" ? "Which bouquet?" : "Which plan?");

/** The number's name: "Phone number", "Meter number", "Smartcard number". */
export function customerWords(f: CustomerField): string {
  return { phone: "Phone number", meter_number: "Meter number", smartcard_number: "Smartcard or IUC number" }[f];
}

/** Over the name a biller found: "The name on the meter". */
export function nameLabel(f: CustomerField): string {
  return { phone: "Buying for", meter_number: "The name on the meter", smartcard_number: "The name on the smartcard" }[f];
}

/** A plan or bouquet as a choice: "1GB, 7 days · ₦1,000". */
export const productLine = (p: Pick<BillProduct, "name" | "amount_kobo">) => `${p.name} · ${naira(p.amount_kobo)}`;

/** A number typed with spaces, dashes or +234, as its digits ("0803…"). */
export function billDigits(typed: string): string {
  const d = typed.replace(/[\s()-]/g, "");
  if (/^\+?234\d{10}$/.test(d)) return "0" + d.replace(/^\+?234/, "");
  return d;
}

/** What is wrong with a number typed, or null. */
export function customerProblem(f: CustomerField, typed: string): string | null {
  const d = billDigits(typed);
  if (!d) return null;
  if (!/^\d+$/.test(d)) return "Type the number in digits.";
  switch (f) {
    case "phone":
      return /^0[789]\d{9}$/.test(d) ? null : "A phone number is 11 digits, like 0803 123 4567.";
    case "meter_number":
      return d.length >= 10 && d.length <= 13 ? null : "A meter number is 10 to 13 digits.";
    case "smartcard_number":
      return d.length >= 10 && d.length <= 12 ? null : "A smartcard number is 10 to 12 digits.";
  }
}

/** What is wrong with an amount typed for a biller, or null. */
export function billAmountProblem(b: Pick<BillBiller, "min_amount_kobo" | "max_amount_kobo" | "short_name">, typed: string): string | null {
  const k = payAmountKobo(typed);
  if (k === undefined) return null;
  if (Number.isNaN(k)) return "Type an amount, like 500 or 1k.";
  if (b.min_amount_kobo > 0 && k < b.min_amount_kobo) return `${b.short_name} sells from ${naira(b.min_amount_kobo)}.`;
  if (b.max_amount_kobo > 0 && k > b.max_amount_kobo) return `${b.short_name} sells up to ${naira(b.max_amount_kobo)} at a time.`;
  return null;
}

/** A plan's name with "data" after its size: "1GB, 7 days" is "1GB data, 7 days". */
export function dataPlanWords(product: string): string {
  const [size, ...rest] = product.split(", ");
  return rest.length ? `${size} data, ${rest.join(", ")}` : `${size} data`;
}

/** What a purchase buys, in words: "₦500 MTN airtime", "MTN 1GB data, 7
 * days", "₦10,000 Ikeja Electric prepaid", "DStv Compact". */
export function billWhat(x: Pick<Payment, "amount_kobo" | "bank_name"> & { bill?: Pick<PaymentBill, "category" | "biller" | "product" | "meter_type"> | null }): string {
  const b = x.bill;
  if (!b) return naira(x.amount_kobo);
  // The biller's short name ("MTN"), where the bank's stands.
  const biller = x.bank_name || b.biller;
  switch (b.category) {
    case "airtime":
      return `${naira(x.amount_kobo)} ${biller} airtime`;
    case "data":
      return b.product ? `${biller} ${dataPlanWords(b.product)}` : `${biller} data`;
    case "electricity":
      return [naira(x.amount_kobo), biller, b.meter_type ?? ""].filter(Boolean).join(" ");
    case "tv":
      return b.product || `${biller} TV`;
  }
}

/** A prepaid meter's token in groups of four, as it is typed into the
 * meter: "1234 5678 9012 3456 7890". */
export function tokenGroups(code: string): string {
  const d = code.replace(/\D/g, "");
  if (!d) return code.trim();
  return d.replace(/(\d{4})(?=\d)/g, "$1 ");
}

/** Whether a payment is a purchase. */
export const isBill = (x: Pick<Payment, "kind" | "bill"> | undefined): boolean => !!x && (x.kind === "bill" || !!x.bill);

/** What a purchase's page and card say under its status. */
export function billOutcome(x: Pick<Payment, "status" | "reason" | "fee_kobo"> & { bill?: Pick<PaymentBill, "customer_field" | "has_token"> | null }): string {
  switch (x.status) {
    case "prepared":
      return x.bill?.customer_field === "phone"
        ? "Check the number, then confirm with your PIN, fingerprint or passkey."
        : "Check the name found, then confirm with your PIN, fingerprint or passkey.";
    case "sending":
    case "unknown":
      return "Paid from your wallet. This shows when it is done.";
    case "paid":
      return x.fee_kobo ? `Bought. The fee was ${naira(x.fee_kobo)}.` : "Bought.";
    case "failed":
      return x.reason ? `Not bought: ${x.reason}. Any money taken is back in your balance.` : "Not bought. Any money taken is back in your balance.";
    case "reversed":
      return "It came back: the money is in your balance again.";
    case "cancelled":
      return "Cancelled before it was bought. Nothing was paid.";
    default:
      return "";
  }
}

/** A purchase's diary line's state: "Bought", or failed with Try again. */
export function billDiaryWords(status: string): string | null {
  return ({ paid: "Bought", failed: "Not bought: refunded to your balance", reversed: "Came back: refunded to your balance", sending: "Buying…", unknown: "Buying…" } as Record<string, string>)[status] ?? null;
}

/** The network a number's prefix shows differs from the one bought on. */
export function guessWords(b: Pick<PaymentBill, "network_guess" | "biller"> | null | undefined): string | null {
  if (!b?.network_guess || b.network_guess === b.biller) return null;
  return `This number looks like ${b.network_guess}. It is bought on ${b.biller}, as chosen: check before you pay.`;
}

/** A purchase's form, as the body of POST /v1/bills/purchases. */
export interface BillForm {
  category: BillCategory;
  biller?: BillBiller;
  product?: BillProduct;
  /** A saved thing by its @name, or "" when a number is typed. */
  payee: string;
  number: string;
  amount: string;
  meterType?: MeterType;
}

export function billBody(f: BillForm, from: "tools" | "chat" = "tools", where?: string): Record<string, unknown> {
  const body: Record<string, unknown> = { category: f.category, from };
  if (where) body.where = where;
  if (f.biller) body.biller_id = f.biller.id;
  if (f.product) body.product_code = f.product.code;
  if (f.payee.trim()) body.payee = "@" + f.payee.trim().replace(/^@/, "");
  else body.customer = billDigits(f.number);
  if (!f.product) {
    const k = payAmountKobo(f.amount);
    if (k !== undefined && !Number.isNaN(k)) body.amount_kobo = k;
  }
  if (f.meterType) body.meter_type = f.meterType;
  return body;
}

/** The plain words for a refusal the sheet says itself: no bills set up. */
export const NO_BILLS = "Bills aren't set up for this business yet. Turn on Receive money with Taskiem, then buy from your wallet.";

/** A kind with nothing to buy just now: its list came back empty (or
 * iswallet's answer could not be read, docs/integrations/iswallet.md). */
export function billsNotAvailable(c: BillCategory): string {
  return {
    airtime: "Airtime isn't available just now. Try again later.",
    data: "Data plans aren't available just now. Try again later.",
    electricity: "Electricity isn't available just now. Try again later.",
    tv: "TV subscriptions aren't available just now. Try again later.",
  }[c];
}

/** Whether an error is the business having nothing that sells bills. */
export const noProvider = (e: unknown) => e instanceof ApiError && e.status === 409 && e.body.code === "no_provider";

/** A 409 which_biller or which_product: what to choose from, or null. */
export function whichOf(e: unknown): { code: "which_biller"; billers: BillBiller[]; message: string } | { code: "which_product"; products: BillProduct[]; message: string } | null {
  if (!(e instanceof ApiError) || e.status !== 409) return null;
  const opts = Array.isArray(e.body.options) ? (e.body.options as unknown[]) : [];
  if (e.body.code === "which_biller") return { code: "which_biller", billers: opts as BillBiller[], message: e.message };
  if (e.body.code === "which_product") return { code: "which_product", products: opts as BillProduct[], message: e.message };
  return null;
}
