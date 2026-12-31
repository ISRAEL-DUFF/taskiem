// What a service's trigger needs to be told (its manifest's options): which
// audience, which tables. A list is written with commas.
import { useState } from "react";
import type { JSONSchema } from "../api";
import { cleanList, needsOf } from "../lib/triggerOptions";
import { Field } from "../ui";

export function TriggerOptions({ schema, value, onChange }: { schema: JSONSchema; value: Record<string, unknown>; onChange: (v: Record<string, unknown> | undefined) => void }) {
  const required = new Set(schema.required ?? []);
  const set = (k: string, v: unknown) => {
    const next = Object.fromEntries(Object.entries({ ...value, [k]: v }).filter(([, x]) => x !== undefined && x !== "" && x !== false));
    onChange(Object.keys(next).length ? next : undefined);
  };
  const missing = needsOf(schema, value);
  return (
    <>
      {Object.entries(schema.properties ?? {}).map(([k, p]) => {
        const title = p.title ?? k.replaceAll("_", " ");
        const label = required.has(k) ? title : `${title} (optional)`;
        if (p.type === "boolean")
          return (
            <label key={k} className="row">
              <input type="checkbox" checked={value[k] === true} onChange={(e) => set(k, e.target.checked)} />
              <span>
                {title}
                {p.description && <span className="hint"> {p.description}</span>}
              </span>
            </label>
          );
        return p.type === "array" ? (
          <ListField key={k} label={label} hint={`${p.description ?? ""}${p.description ? ". " : ""}Put a comma between them.`} value={value[k]} onChange={(v) => set(k, v)} />
        ) : (
          <Field key={k} label={label} hint={p.description}>
            <input value={typeof value[k] === "string" ? value[k] : ""} onChange={(e) => set(k, e.target.value.trim())} />
          </Field>
        );
      })}
      {missing.length > 0 && <p className="hint">Fill in {missing.join(" and ")} before you publish.</p>}
    </>
  );
}

/** Kept as it is typed, so a comma at the end is not taken away. */
function ListField({ label, hint, value, onChange }: { label: string; hint: string; value: unknown; onChange: (v: string[] | undefined) => void }) {
  const [text, setText] = useState(Array.isArray(value) ? value.join(", ") : "");
  return (
    <Field label={label} hint={hint}>
      <input
        value={text}
        onChange={(e) => {
          setText(e.target.value);
          onChange(cleanList(e.target.value));
        }}
      />
    </Field>
  );
}
