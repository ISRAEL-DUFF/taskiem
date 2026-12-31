// The words of AI and message cost (docs/operator-console.md#costs).

import { dayWords, many } from "./business";
import type { OpsCost, OpsCosts, OpsCostKind, OpsCostThing, OpsPrice } from "./client";
import { duration, sentence } from "./jobs";

const count = (n: number) => n.toLocaleString("en-NG");

/** ₦1,234, with kobo only when it is small. */
export function naira(n: number): string {
  if (n > 0 && n < 0.01) return "Under 1 kobo";
  const small = n < 100 && !Number.isInteger(n);
  return `₦${n.toLocaleString("en-NG", { minimumFractionDigits: small ? 2 : 0, maximumFractionDigits: small ? 2 : 0 })}`;
}

/** What it cost, as far as there are prices. */
export function costWords(c: Pick<OpsCost, "naira" | "whole">): string {
  if (c.whole) return naira(c.naira);
  return c.naira > 0 ? `${naira(c.naira)}, and part has no price` : "No price yet";
}

export const monthWords = (m: string) => new Date(`${m}-01T12:00:00Z`).toLocaleDateString("en-GB", { month: "long", year: "numeric", timeZone: "UTC" });

const COUNTRIES: Record<string, string> = {
  "1": "United States or Canada", "20": "Egypt", "27": "South Africa", "33": "France", "44": "United Kingdom", "49": "Germany", "86": "China", "91": "India",
  "221": "Senegal", "225": "Ivory Coast", "228": "Togo", "229": "Benin", "233": "Ghana", "234": "Nigeria", "237": "Cameroon", "250": "Rwanda", "251": "Ethiopia", "254": "Kenya", "255": "Tanzania", "256": "Uganda", "260": "Zambia", "263": "Zimbabwe", "971": "United Arab Emirates",
};
export const countryWords = (code: string) => (code === "" ? "Country not known" : COUNTRIES[code] ? `${COUNTRIES[code]} (+${code})` : `+${code}`);

const PROVIDERS: Record<string, string> = { anthropic: "Anthropic", openai: "OpenAI", selfhosted: "Our own server", elevenlabs: "ElevenLabs", intron: "Intron", termii: "Termii", africastalking: "Africa’s Talking" };
const TEMPLATES: Record<string, string> = { authentication: "WhatsApp codes", utility: "WhatsApp notices", marketing: "WhatsApp marketing" };

/** A model or provider by name. */
export function itemWords(kind: OpsCostKind, item: string): string {
  if (kind === "rate") return "US dollar";
  if (kind === "whatsapp") return TEMPLATES[item] ?? `WhatsApp ${item}`;
  const [by = "", ...rest] = item.split("/");
  const name = PROVIDERS[by] ?? sentence(by);
  return rest.length ? `${rest.join("/")} (${name})` : name;
}

export const KINDS: Record<string, string> = { ai: "AI", speech: "Voice notes", sms: "Texts", whatsapp: "WhatsApp" };
const WAYS: Record<string, string> = { sms: "Text", whatsapp: "WhatsApp", telegram: "Telegram" };
export const wayWords = (way: string) => WAYS[way] ?? sentence(way);

/** How much of a thing was used. */
export function usedWords(t: OpsCostThing): string {
  const failed = t.failed ? `, ${count(t.failed)} failed` : "";
  switch (t.kind) {
    case "ai":
      return `${many(t.done, "call")}, ${tokens(t.units)}${failed}`;
    case "speech":
      return `${many(t.done, "voice note")}, ${duration(t.units)}${failed}`;
    case "sms":
      return `${many(t.done, "text")}, ${many(t.units, "part")}${failed}`;
    default:
      return `${many(t.done, "message")}${failed}`;
  }
}

/** Tokens, which people read in thousands and millions. */
export function tokens(n: number): string {
  const [x, unit] = n >= 1e6 ? [n / 1e6, " million"] : n >= 1e4 ? [Math.round(n / 1e3), " thousand"] : [n, ""];
  return `${x.toLocaleString("en-NG", { maximumFractionDigits: 1 })}${unit} ${n === 1 ? "token" : "tokens"}`;
}

const USES: Record<string, string> = {
  draft: "Building workflows and pages", correct: "Building workflows and pages: put right", repair: "Repairing failed runs", repair_correct: "Repairing failed runs: put right",
  step: "AI steps in workflows", step_correct: "AI steps in workflows: put right", intent: "Understanding chat messages", understand: "Understanding chat messages, and answers", table_query: "Questions about tables",
  understanding: "Reading payment instructions", photo_text: "Reading photos", voice: "Understanding voice notes", tool_request: "Asking for a tool in chat", tool_values: "Filling in a tool", order_read: "Reading orders from messages",
};
export const useWords = (kind: string) => USES[kind] ?? sentence(kind.replaceAll("_", " "));

/** The parts of a price, in order, and what each is for. */
export function priceParts(kind: OpsCostKind): { part: string; label: string }[] {
  switch (kind) {
    case "ai":
      return [
        { part: "input", label: "A million tokens in" },
        { part: "output", label: "A million tokens out" },
        { part: "cache_write", label: "A million tokens kept for later (cache write)" },
        { part: "cache_read", label: "A million tokens used again (cache read)" },
      ];
    case "speech":
      return [{ part: "unit", label: "A minute" }];
    case "sms":
      return [{ part: "unit", label: "One part of a text (160 letters)" }];
    case "rate":
      return [{ part: "unit", label: "Naira for one US dollar" }];
    default:
      return [{ part: "unit", label: "One message" }];
  }
}

const money = (n: number, currency: string) => `${currency === "USD" ? "$" : "₦"}${n.toLocaleString("en-NG", { maximumFractionDigits: 6 })}`;
const PER: Record<string, string> = { speech: " a minute", sms: " a part", whatsapp: " a message" };

export function priceWords(p: Pick<OpsPrice, "kind" | "currency" | "prices">): string {
  const m = (part: string) => money(p.prices[part] ?? 0, p.currency);
  if (p.kind === "ai") return `${m("input")} in, ${m("output")} out, ${m("cache_write")} kept, ${m("cache_read")} used again, for a million tokens`;
  return `${m("unit")}${PER[p.kind] ?? ""}`;
}

/** The price of a thing on a day: its own country's before any country's, as the server has it (engine/costs). */
export function priceOn(prices: OpsPrice[], kind: OpsCostKind, item: string, country: string, day: string): OpsPrice | undefined {
  const begun = prices.filter((p) => p.kind === kind && p.item === item && p.from <= day).sort((a, b) => (a.from < b.from ? 1 : -1));
  return begun.find((p) => p.country === country) ?? begun.find((p) => p.country === "");
}

/** What a typed price is, or what is wrong with it. */
export function readPrice(typed: string): { value: number } | { error: string } {
  const s = typed.trim().replace(/^[₦$]\s*/, "").replaceAll(",", "");
  if (!/^\d+(\.\d+)?$/.test(s)) return { error: "Type every price as a number, such as 4.50. One that costs nothing is 0." };
  if ((s.split(".")[1] ?? "").length > 6) return { error: "A price has at most 6 decimal places." };
  return { value: Number(s) };
}

export function costSummary(d: OpsCosts): string {
  const now = d.month === d.today.slice(0, 7);
  const none = d.things.filter((t) => !t.whole).length;
  if (d.things.length === 0) return `Nothing was used in ${monthWords(d.month)}.`;
  const total = `${naira(d.naira)} ${now ? "so far this month" : `in ${monthWords(d.month)}`}`;
  return none ? `${total}, without ${many(none, "thing that has", "things that have")} no full price.` : `${total}.`;
}

export const rateWords = (d: OpsCosts): string => {
  const r = priceOn(d.prices, "rate", "USD", "", d.today);
  return r ? `One US dollar is ${money(r.prices.unit ?? 0, "NGN")}, from ${dayWords(r.from)}.` : "There is no rate for the US dollar yet: prices in dollars are not counted.";
};
