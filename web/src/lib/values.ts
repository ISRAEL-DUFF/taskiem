// Plain inputs (no-technical-steps N5): what a person types, kept as they
// mean it, and shown back without JSON.
import type { JSONSchema } from "../api";

/** A Nigerian phone number in any common form, as +234…; null when it is not one. */
export function phoneOf(text: string): string | null {
  const digits = text.replace(/[\s\-().]/g, "");
  let m = /^\+?234(\d{10})$/.exec(digits);
  if (m) return `+234${m[1] ?? ""}`;
  m = /^0([789][01]\d{8})$/.exec(digits);
  if (m) return `+234${m[1] ?? ""}`;
  return null;
}

/**
 * What a typed value means: true or false; a phone number (kept as text,
 * +234…); a plain number, 50000 or 50,000 (not one with a leading zero,
 * which is an id or a phone); otherwise the text as typed, without quotes.
 */
export function plainValue(text: string): unknown {
  const t = text.trim();
  if (/^(true|false)$/i.test(t)) return t.toLowerCase() === "true";
  const phone = phoneOf(t);
  if (phone) return phone;
  // 50,000 is fifty thousand: commas between groups of three are dropped.
  const n = /^-?[1-9]\d{0,2}(,\d{3}){1,4}(\.\d+)?$/.test(t) ? t.replaceAll(",", "") : t;
  if (/^-?(0|[1-9]\d{0,14})(\.\d+)?$/.test(n)) return Number(n);
  return t;
}

/** How a typed value will be kept, for the person typing it. */
export function keptAs(text: string): string {
  if (!text.trim()) return "";
  const v = plainValue(text);
  if (typeof v === "number") return `Kept as the number ${v}.`;
  if (typeof v === "boolean") return `Kept as ${v ? "yes" : "no"} (${v}).`;
  if (phoneOf(text.trim())) return `Kept as the phone number ${v as string}.`;
  return /\d/.test(text) && !/[A-Za-z]{2}/.test(text) ? "Kept as text, not as a number." : "Kept as text.";
}

/** A stored value as a person reads it: text without quotes, JSON only for structures. */
export function showValue(v: unknown): string {
  if (typeof v === "string") return v;
  if (typeof v === "number" || typeof v === "boolean") return String(v);
  if (v === null || v === undefined) return "";
  return JSON.stringify(v);
}

/** A workflow's inputs schema with its local $refs (#/types/…) resolved, for a form. */
export function resolveSchema(schema: JSONSchema | undefined, types: Record<string, JSONSchema> = {}, depth = 0): JSONSchema | undefined {
  if (!schema || depth > 8) return schema;
  const ref = (schema as { $ref?: string }).$ref;
  if (ref?.startsWith("#/types/")) return resolveSchema(types[ref.slice("#/types/".length)], types, depth + 1);
  if (!schema.properties) return schema;
  const props: Record<string, JSONSchema> = {};
  for (const [k, s] of Object.entries(schema.properties)) {
    const r = resolveSchema(s, types, depth + 1);
    if (r) props[k] = r;
  }
  return { ...schema, properties: props };
}

/** The needed boxes of a form left empty, by the names on it, in its order. */
export function emptyNeeded(schema: JSONSchema, value: unknown): string[] {
  const v = (value ?? {}) as Record<string, unknown>;
  return Object.entries(schema.properties ?? {})
    .filter(([k, p]) => schema.required?.includes(k) && p.default === undefined && (v[k] === undefined || v[k] === null || v[k] === ""))
    .map(([k, p]) => p.title ?? k);
}

/** "Amount", "Amount and Name", "Amount, Name and Date". */
export const listed = (names: string[]) => (names.length < 2 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1] ?? ""}`);
