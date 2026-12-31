// Sign-ups staff block (docs/operator-console.md#block-sign-ups): a way in
// that is paused, and email domains that may not sign up.

import { useState } from "react";
import { actorLabel } from "../lib/ops";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet, withStepUp, type OpsSignupStop } from "./client";
import { Ask } from "./Remind";
import { SIGNUP_WAYS, signupWay } from "./signups";

export function SignupStops() {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ stops: OpsSignupStop[] }>("/signups/stops"), []);
  const [form, setForm] = useState({ what: "domain", way: "signup", domain: "", reason: "" });
  const act = useAction();
  const set = (k: keyof typeof form, v: string) => setForm({ ...form, [k]: v });
  const name = form.what === "way" ? form.way : form.domain.replace(/\s/g, "").toLowerCase().replace(/^.*@/, "");
  return (
    <section className="card" aria-label="Blocked sign-ups" data-testid="ops-signup-stops">
      <h2>Blocked sign-ups</h2>
      <p className="hint">Throwaway email services are always blocked. Whoever has an account is not affected.</p>
      <ErrorBox error={error} />
      {data?.stops.length === 0 && <p>Every way in is open, and no other email domain is blocked.</p>}
      {data && data.stops.length > 0 && (
        <ul className="ops-bills">
          {data.stops.map((s) => (
            <li key={s.what + s.name}>
              <span>
                <strong>{s.what === "way" ? `${signupWay(s.name)}: paused` : s.name}</strong>
                <br />
                {s.reason}
              </span>
              <span className="hint">
                {actorLabel(s.by)}, {fmtTime(s.at)}
              </span>
              <Ask
                op="ops.signup.allow"
                target={`${s.what}/${s.name}`}
                path="/signups/allow"
                body={{ what: s.what, name: s.name }}
                button={s.what === "way" ? "Open it again" : "Allow it again"}
                hint={s.what === "way" ? "People can sign up this way again." : `People with an address at ${s.name} can sign up again.`}
                label="Why"
                done={s.what === "way" ? "Open again." : "Allowed again."}
                needs="trust"
                onDone={reload}
              />
            </li>
          ))}
        </ul>
      )}
      {can("trust") && (
        <form
          aria-label="Block sign-ups"
          onSubmit={(e) => {
            e.preventDefault();
            if (form.what === "way" && !confirm(`Nobody new can sign up by "${signupWay(form.way)}" until someone opens it again. Pause it?`)) return;
            void act.run(async () => {
              await withStepUp("ops.signup.stop", `${form.what}/${name}`, "/signups/stop", { what: form.what, name, reason: form.reason.trim() });
              setForm({ ...form, domain: "", reason: "" });
              reload();
            }, "Blocked");
          }}
        >
          <h3>Block more</h3>
          <Field label="What">
            <select value={form.what} onChange={(e) => set("what", e.target.value)}>
              <option value="domain">An email domain</option>
              <option value="way">A way to sign up</option>
            </select>
          </Field>
          {form.what === "domain" ? (
            <Field label="Domain" hint="The part after the @. Those under it are blocked too.">
              <input value={form.domain} onChange={(e) => set("domain", e.target.value)} placeholder="example.com" autoCapitalize="none" autoComplete="off" />
            </Field>
          ) : (
            <Field label="Way in">
              <select value={form.way} onChange={(e) => set("way", e.target.value)}>
                {SIGNUP_WAYS.map((w) => (
                  <option key={w} value={w}>
                    {signupWay(w)}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <Field label="Why">
            <input value={form.reason} onChange={(e) => set("reason", e.target.value)} maxLength={500} />
          </Field>
          <ErrorBox error={act.error} />
          <button className="danger" disabled={act.busy || !name || !form.reason.trim()}>
            {form.what === "way" ? "Pause it" : "Block it"} with passkey
          </button>
        </form>
      )}
    </section>
  );
}
