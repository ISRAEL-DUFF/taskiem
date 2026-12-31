import { useState } from "react";
import { get } from "../api";
import { roleWords as roleTitle } from "../lib/team";
import { useLoad } from "../ui";

/** A role an approval or form step can name (GET /v1/approver-roles). */
export interface ApproverRole {
  name: string;
  builtin: boolean;
  holders: number;
}

const roleWords = (s: string) => s.replace(/_/g, " ");

/** A role machine name from words: "Head of credit" is head_of_credit. */
export function roleName(words: string): string {
  return words
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .replace(/^([0-9])/, "r_$1")
    .slice(0, 63);
}

/** How a role reads in a picker: its words and who holds it. */
export function roleLabel(r: ApproverRole): string {
  if (r.name === "owner") return "Owner (the business's owners)";
  if (r.name === "approver") return `Approver${r.holders ? ` (${r.holders})` : " (nobody yet)"}`;
  return `${roleWords(r.name)}${r.holders ? ` (${r.holders})` : " (nobody yet)"}`;
}

/**
 * Picks a role from the business's roles, so nobody types one that must
 * match (no-technical-steps N3); a new one is typed in words. allowNone
 * offers "Anyone who approves" (no role). every offers every role of the
 * business, held or not, for whom a message goes to, not who decides.
 */
export function RolePicker({ value, onChange, allowNone = false, every = false, label = "Role" }: { value: string; onChange: (role: string) => void; allowNone?: boolean; every?: boolean; label?: string }) {
  const roles = useLoad(() => get<{ roles: ApproverRole[]; members: number }>(`/v1/approver-roles${every ? "?for=page" : ""}`), [every]);
  const known = every ? [{ name: "owner", builtin: true, holders: 1 }, ...(roles.data?.roles ?? [])] : (roles.data?.roles ?? []);
  const listed = value === "" || known.some((r) => r.name === value);
  const [adding, setAdding] = useState(false);
  const [words, setWords] = useState("");
  if (adding || (!listed && roles.data)) {
    return (
      <span className="toolbar">
        <input
          aria-label={`${label}: a new role`}
          placeholder="e.g. Head of credit"
          value={adding ? words : roleWords(value)}
          onChange={(e) => {
            setWords(e.target.value);
            onChange(roleName(e.target.value));
          }}
        />
        <button type="button" className="link" onClick={() => (setAdding(false), setWords(""), onChange(known[0]?.name ?? "owner"))}>
          Choose an existing role
        </button>
      </span>
    );
  }
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(e) => {
        if (e.target.value === "__new") {
          setAdding(true);
          onChange("");
          return;
        }
        onChange(e.target.value);
      }}
    >
      {allowNone && <option value="">Anyone who approves</option>}
      {!allowNone && value === "" && <option value="">Choose…</option>}
      {known.map((r) => (
        <option key={r.name} value={r.name}>
          {roleLabel(r)}
        </option>
      ))}
      {!every && <option value="__new">A new role…</option>}
    </select>
  );
}

/**
 * Who may start a workflow by hand (decision 0073): ticks over the
 * business's roles; none ticked is everyone who may start runs. Owners
 * always may, so they are not offered.
 */
export function StartRolesPicker({ value, onChange, title = "Who can start it", none }: { value: string[]; onChange: (roles: string[]) => void; title?: string; /** What none ticked means; else everyone who may start runs. */ none?: string }) {
  const roles = useLoad(() => get<{ roles: ApproverRole[]; members: number }>("/v1/approver-roles?for=start"), []);
  const known = (roles.data?.roles ?? []).filter((r) => r.name !== "owner");
  // A role named in the definition that the business no longer lists is
  // kept, and shown, so saving does not drop it unseen.
  const shown = [...known, ...value.filter((v) => !known.some((r) => r.name === v)).map((name) => ({ name, builtin: false, holders: 0 }))];
  const toggle = (name: string, on: boolean) => onChange(on ? [...value, name] : value.filter((v) => v !== name));
  return (
    <fieldset className="sf-choices" data-testid="start-roles">
      <legend>{title}</legend>
      <p className="hint">
        {value.length === 0
          ? (none ?? "Everyone who can start runs, on the web, in the app, by the API and with run in WhatsApp, Telegram and Slack.")
          : `Only owners and ${value.map(roleWords).join(", ")}, however they start it.`}
      </p>
      {shown.map((r) => (
        <label key={r.name} className="row">
          <input type="checkbox" checked={value.includes(r.name)} onChange={(e) => toggle(r.name, e.target.checked)} />
          <span>{roleLabel(r)}</span>
        </label>
      ))}
    </fieldset>
  );
}

/**
 * The roles a members form is for, ticked by their names; none ticked is
 * every member. Owners may always fill it in, so they are not offered.
 */
export function FormRolesPicker({ value, onChange }: { value: string[]; onChange: (roles: string[]) => void }) {
  const roles = useLoad(() => get<{ roles: ApproverRole[] }>("/v1/approver-roles?for=page"), []);
  const known = (roles.data?.roles ?? []).filter((r) => r.name !== "owner");
  // One the business no longer lists is kept, and shown.
  const shown = [...known, ...value.filter((v) => !known.some((r) => r.name === v)).map((name) => ({ name, builtin: false, holders: 0 }))];
  return (
    <fieldset className="sf-choices" data-testid="form-roles">
      <legend>Only these roles</legend>
      <p className="hint">{value.length === 0 ? "None ticked: every member can fill it in." : `Only owners and people who are: ${value.map(roleTitle).join(", ")}.`}</p>
      {shown.map((r) => (
        <label key={r.name} className="row">
          <input type="checkbox" checked={value.includes(r.name)} onChange={(e) => onChange(e.target.checked ? [...value, r.name] : value.filter((v) => v !== r.name))} />
          <span>
            {roleTitle(r.name)}
            {r.holders ? ` (${r.holders})` : " (nobody yet)"}
          </span>
        </label>
      ))}
    </fieldset>
  );
}
