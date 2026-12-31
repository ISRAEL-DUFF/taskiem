// Getting someone back into an account they lost every way in to
// (docs/operator-console.md#recover-an-account): Support asks with two
// proofs, an Owner agrees, their contacts can stop it for 72 hours.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction } from "../ui";
import { useAlone, useCan } from "./can";
import type { AccountRecovery, PersonAccount } from "./client";
import { PROOFS } from "./recoverAsked";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";

const by = (actor: string) => actor.replace(/^operator:/, "");

/** How a recovery stands, in words. */
export function recoveryWords(r: AccountRecovery): string {
  if (r.stopped_by === "a contact") return "Stopped by someone with a contact of the account, who said it was not them.";
  if (r.stopped_by === "the new number") return "Stopped from the new number, which said it did not ask.";
  if (r.stopped_by === "lapsed") return "Ended by itself: the new number never said yes.";
  if (r.stopped_at) return `Stopped by ${by(r.stopped_by ?? "")}: “${r.stopped_why}”`;
  if (r.done_at) return r.paid_at ? "Done. Payments out work again." : `Done. Payments out are on hold until ${fmtTime(r.pays_from ?? "")}.`;
  if (r.problem) return `${r.problem}.`;
  if (!r.confirmed_at) return "Waiting for the new number to say yes, from the link it was sent.";
  return `The new number said yes. It opens on ${fmtTime(r.ends_at)}, unless one of their contacts stops it.`;
}

/** Under a locked account: the recovery that goes on, or the way to ask. */
export function Recovery({ p, onDone }: { p: PersonAccount; onDone: () => void }) {
  const can = useCan();
  const now = p.recoveries.find((r) => !r.stopped_at && !r.done_at);
  const locked = p.locks.some((l) => !l.ended_at);
  const last = p.recoveries.find((r) => r !== now);
  return (
    <div data-testid="ops-recovery">
      {now ? (
        <>
          <h3>Being recovered, to {now.number}</h3>
          <p>{recoveryWords(now)}</p>
          <p className="hint">
            Asked by {by(now.asked_by)}, agreed by {by(now.started_by)}, {fmtTime(now.started_at)}: “{now.note}”
          </p>
          {can("person.help") && !now.confirmed_at && (
            <Ask op="ops.person.recovery_resend" target={p.id} path={`/accounts/${p.id}/recovery/resend`} button="Text the new number again" hint="The link sent before stops working. At most 3 times a day." label="Why" done="Sent again." needs="person.help" onDone={onDone} />
          )}
          {can("account.lock") && (
            <Ask op="ops.person.recovery_stop" target={p.id} path={`/accounts/${p.id}/recovery/stop`} button="Stop the recovery" hint="At once. The account stays locked as it is." label="Why" done="Stopped. The account stays locked." needs="account.lock" onDone={onDone} />
          )}
        </>
      ) : (
        locked && can("person.help") && <AskRecovery p={p} stopped={last?.stopped_by === "a contact"} onDone={onDone} />
      )}
      {last && (
        <p className="hint">
          {now ? "The one before" : "The last recovery"}, {fmtTime(last.started_at)}, to {last.number}: {recoveryWords(last)}
        </p>
      )}
    </div>
  );
}

function AskRecovery({ p, stopped, onDone }: { p: PersonAccount; stopped: boolean; onDone: () => void }) {
  const alone = useAlone();
  const owned = p.businesses.filter((b) => b.roles.includes("owner"));
  const held = p.locks.find((l) => !l.ended_at)?.businesses ?? [];
  const free = owned.filter((b) => !held.some((h) => h.id === b.id));
  const [open, setOpen] = useState(false);
  const [number, setNumber] = useState("");
  const [email, setEmail] = useState("");
  const [proofs, setProofs] = useState<string[]>([]);
  const [hold, setHold] = useState<string[]>(free.map((b) => b.id));
  const [emailOnly, setEmailOnly] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (p.recover_asked)
    return (
      <p>
        Recovering it waits for a second person in <Link to="/ops/requests">Requests</Link>.
      </p>
    );
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          They lost every way in: recover it
        </button>
      </p>
    );
  const flip = (list: string[], x: string, on: boolean) => (on ? [...list, x] : list.filter((y) => y !== x));
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("person.recover", p.id, reason.trim(), { number: number.trim(), keep_email: !!p.email && email === "keep", email_only: emailOnly, proofs, businesses: hold });
      toast(askedWords(out, "Started. Their contacts are told, and the new number has a link to say yes.", "Asked. It starts once an Owner approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Recover the account" style={{ color: "var(--text)" }}>
      <h3>Recover the account</h3>
      <p className="hint">
        {alone ? "It starts at once" : "Once an Owner agrees"}: everyone the account can reach is told, and any of them can stop it for 72 hours. Then every old phone, passkey, password, PIN and chat app is removed, and a code to
        the new number signs them in. Payments out stay on hold for 72 hours more.
      </p>
      <Field label="The number they have now" hint="The same number only when they have its SIM back. It is texted a link to say yes.">
        <input type="tel" value={number} onChange={(e) => setNumber(e.target.value)} placeholder="0803 123 4567" autoComplete="off" />
      </Field>
      {p.email && (
        <Field label={`Their email, ${p.email}`}>
          <select value={email} onChange={(e) => setEmail(e.target.value)}>
            <option value="">Choose</option>
            <option value="keep">They still open it: keep it</option>
            <option value="drop">They lost it, or someone else opens it: remove it</option>
          </select>
        </Field>
      )}
      <fieldset style={{ border: 0, padding: 0, margin: "0 0 14px" }}>
        <legend>How they proved who they are (two at least)</legend>
        {Object.entries(PROOFS).map(([k, words]) => (
          <label key={k} className="check" style={{ display: "block", margin: "6px 0" }}>
            <input type="checkbox" checked={proofs.includes(k)} onChange={(e) => setProofs(flip(proofs, k, e.target.checked))} /> {words}
          </label>
        ))}
        <p className="hint">Look, and keep no copy. Never ask for a code, a password or a PIN.</p>
      </fieldset>
      {free.length > 0 && (
        <fieldset style={{ border: 0, padding: 0, margin: "0 0 14px" }}>
          <legend>Also stop payments out of, until 72 hours after</legend>
          {free.map((b) => (
            <label key={b.id} className="check" style={{ display: "block", margin: "6px 0" }}>
              <input type="checkbox" checked={hold.includes(b.id)} onChange={(e) => setHold(flip(hold, b.id, e.target.checked))} /> {b.name}
            </label>
          ))}
          <p className="hint">Leave one out only when others there must go on paying.</p>
        </fieldset>
      )}
      {stopped && p.email_confirmed && (
        <label className="check" style={{ display: "block", margin: "6px 0" }}>
          <input type="checkbox" checked={emailOnly} onChange={(e) => setEmailOnly(e.target.checked)} /> Whoever has the stolen phone stopped the last one: only their email can stop this one
        </label>
      )}
      <Field label="What you saw and heard" hint="The person who approves reads it. No ID numbers.">
        <textarea value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} rows={3} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim() || !number.trim() || proofs.length < 2 || (!!p.email && !email)}>
          {alone ? "Start it with passkey" : "Ask an Owner"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

/** Under Help them in: a number someone else has now, and a lost chat app. */
export function LostContacts({ p, onDone }: { p: PersonAccount; onDone: () => void }) {
  const can = useCan();
  const alone = useAlone();
  const [what, setWhat] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  const apps = [p.whatsapp && ["whatsapp", "WhatsApp"], p.telegram && ["telegram", "Telegram"]].filter(Boolean) as [string, string][];
  if (!can("person.help") || (!p.phone && !apps.length)) return null;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = what === "number" ? await ask("number.release", p.id, reason.trim()) : await ask("chat.unlink", `${p.id}/${what}`, reason.trim());
      toast(askedWords(out, "Done. They are told.", "Asked. It is done once an Owner approves it in Requests."));
      setWhat("");
      setReason("");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="A contact that is not theirs any more" data-testid="ops-lost">
      <Field label="What">
        <select value={what} onChange={(e) => setWhat(e.target.value)}>
          <option value="">Choose</option>
          {p.phone && <option value="number">Someone else has their phone number now</option>}
          {apps.map(([k, name]) => (
            <option key={k} value={k}>
              They lost their {name}
            </option>
          ))}
        </select>
      </Field>
      {what && (
        <>
          <p className="hint">
            {what === "number"
              ? p.businesses.length
                ? "The number comes off the account, so whoever has it now can use it. Everyone signed in with only a code to it, or with a link in a chat, is signed out. Its owner signs in with their email or passkey and adds the number they have."
                : "The number comes off the account, so whoever has it now can use it. Everyone signed in with only a code to it, or with a link in a chat, is signed out. An owner signed in with a passkey, password or email adds the number they have. Otherwise the account waits 90 days for its owner, who is sent a link to their confirmed email, and is then deleted: with no email or passkey, recover it for them before that."
              : "Taskiem stops writing there, and nothing written there reaches their account. They can connect one again in the app."}
          </p>
          <Field label="How you made sure of it" hint="Kept with your name. Nothing private.">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          <ErrorBox error={act.error} />
          <button type="submit" disabled={act.busy || !reason.trim()}>
            {alone ? "Do it with passkey" : "Ask an Owner"}
          </button>
        </>
      )}
    </form>
  );
}
