import type { JSONSchema } from "../api";
import type { FieldSchema } from "./forms";

// A business app's form as a person fills it in. A command a workflow
// answers brings the workflow's own form, with what its maker wrote for
// people (x-form): the words, the help, the order, and what is not asked.
// The phone app's schemaFields (chat/made_tools.dart) reads the same.

const hints = (s: JSONSchema) => (s as FieldSchema)["x-form"] ?? {};

/** The schema with each field said and placed as its maker wrote it. */
export function personSchema(schema: JSONSchema | undefined): JSONSchema | undefined {
  if (!schema?.properties) return schema;
  const all = Object.entries(schema.properties).filter(([, s]) => hints(s).hidden !== true);
  const place = (s: JSONSchema) => hints(s).order ?? Number.MAX_SAFE_INTEGER;
  all.sort(([, a], [, b]) => place(a) - place(b));
  const shown = new Set(all.map(([k]) => k));
  return {
    ...schema,
    properties: Object.fromEntries(all.map(([k, s]) => [k, { ...s, title: hints(s).label || s.title, description: hints(s).help || s.description }])),
    required: schema.required?.filter((k) => shown.has(k)),
  };
}

/** An amount in naira, and words of more than a line. */
export const isNaira = (s: JSONSchema) => (s.type === "integer" || s.type === "number") && !s.enum && hints(s).unit === "naira";
export const isLong = (s: JSONSchema) => s.type === "string" && !s.enum && !s.format && hints(s).widget === "textarea";
