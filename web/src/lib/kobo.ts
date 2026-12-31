// Money boxes of a step whose service takes kobo (amount_kobo, or an
// amount its connector describes in kobo): a person types and reads naira,
// and the step keeps kobo, as it always has. A value from an earlier step
// is used as it is, so the box says it is read in kobo.
// engine/connector/kobo_test.go holds every connector and capability to saying it.
import type { JSONSchema } from "../api";
import { naira, toKobo } from "./invoices";
import type { Source } from "./plaincanvas";

const NUMBER = ["integer", "number"];

/** Whether a field's number is kobo. With a currency beside it, only while that is naira. */
export function isKobo(name: string, schema: JSONSchema | undefined, beside?: { schema: JSONSchema | undefined; value: Record<string, unknown> | undefined }): boolean {
  const types = Array.isArray(schema?.type) ? schema.type : [schema?.type ?? ""];
  if (!schema || schema.enum || !types.some((t) => NUMBER.includes(t))) return false;
  if (!name.endsWith("_kobo") && !/\bkobo\b/i.test(schema.description ?? "")) return false;
  const currency = beside?.schema?.properties?.currency;
  if (!currency) return true;
  const chosen = beside?.value?.currency ?? currency.default ?? (beside?.schema?.required?.includes("currency") ? undefined : "NGN");
  return typeof chosen === "string" && chosen.toUpperCase() === "NGN";
}

/** The kobo fields inside a list a person writes by hand (an invoice's lines), by name. */
export function koboInside(schema: JSONSchema | undefined): string[] {
  const props = schema?.items?.properties ?? {};
  return Object.entries(props)
    .filter(([k, s]) => isKobo(k, s))
    .map(([k]) => k);
}

/** A kobo field's name or description without the word: the box is in naira. */
export function withoutKobo(text: string): string {
  const t = text
    .replace(/^minor units[^(]*\([^)]*\)/i, "")
    .replace(/\bamount in kobo\b/i, "")
    .replace(/,? in kobo\b/gi, "")
    .replace(/\b(\w+)_kobo\b/g, "the $1")
    .replace(/^kobo\s*(?=[;,:]|$)/i, "")
    .replace(/^kobo\b/i, "The amount")
    .replace(/^[\s;,:]+/, "")
    .trim();
  return t.charAt(0).toUpperCase() + t.slice(1);
}

/** A kobo field's label: amount_kobo is "Amount". */
export const koboLabel = (name: string, title?: string) => {
  const words = (title ? withoutKobo(title) : name.replace(/_kobo$/, "").replaceAll("_", " ")) || "Amount";
  return words.charAt(0).toUpperCase() + words.slice(1);
};

/** Naira as typed, in kobo; "bad" when it is not an amount. */
export function typedKobo(text: string): number | undefined | "bad" {
  const k = toKobo(text);
  return k !== undefined && (Number.isNaN(k) || k < 0) ? "bad" : k;
}

const IN_NAIRA = /^=double\(([^()]+)\) \/ 100\.0$/;

/** Whether a value is an amount turned into naira, which a kobo box would read a hundred times too small. */
export const isInNaira = (expr: unknown) => typeof expr === "string" && IN_NAIRA.test(expr);

/**
 * The values a kobo box can take: an amount offered in naira elsewhere is
 * offered in kobo here, and a number that is not kobo by its name (one a
 * person typed in a form) can be turned from naira into kobo.
 */
export function koboSources(sources: Source[]): Source[] {
  const inKobo = (v: unknown) => (typeof v === "number" ? Math.round(v * 100) : undefined);
  return sources.flatMap((s) => {
    const m = IN_NAIRA.exec(s.expr);
    if (m) return [{ ...s, label: s.label.replace(/ \(₦\)$/, " (in kobo)"), expr: `=${m[1] ?? ""}`, sample: inKobo(s.sample) }];
    if (!s.number || /kobo/.test(s.expr) || !/^=[\w.]+$/.test(s.expr)) return [s];
    return [s, { ...s, label: `${s.label}, typed in naira`, expr: `=int(math.round(double(${s.expr.slice(1)}) * 100.0))`, sample: inKobo(s.sample) }];
  });
}

/** What the box says under a value from an earlier step. */
export function koboRead(sample: unknown): string {
  return typeof sample === "number" && Number.isInteger(sample)
    ? `This box reads the value in kobo. In the last test it was ${String(sample)}, which is ${naira(sample)}.`
    : "This box reads the value in kobo: 100 kobo is ₦1, so 450000 is ₦4,500.";
}
