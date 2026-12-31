// The settings a service's trigger takes (config.options), by its schema.
import type { JSONSchema } from "../api";

/** "orders, shop.items," is ["orders", "shop.items"]; nothing is undefined. */
export function cleanList(text: string): string[] | undefined {
  const list = text
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
  return list.length ? list : undefined;
}

/** The names of the needed settings not filled in yet. */
export function needsOf(schema: JSONSchema, value: Record<string, unknown>): string[] {
  return (schema.required ?? []).filter((k) => value[k] === undefined || value[k] === "").map((k) => schema.properties?.[k]?.title ?? k.replaceAll("_", " "));
}
