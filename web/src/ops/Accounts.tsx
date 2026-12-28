// Finding a person who wrote to Taskiem, and their account
// (docs/operator-console.md#find-a-person). What was typed never goes in
// the address, and nothing but a masked number shows until the staff member
// says why.

import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { Badge, ErrorBox, Field, fmtTime, useAction } from "../ui";
import { codeName, codeState, foundPersonBy, maskedName, sessionWords, signInStops, signsInWith, viaName } from "./account";
import { useCan } from "./can";
import { CasesAbout, Notes } from "./Cases";
import { opsPost, withStepUp, type PersonAccount, type PersonFound } from "./client";

export function FindPerson() {
  const [who, setWho] = useState("");
  const [found, setFound] = useState<PersonFound[] | null>(null);
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setFound(null);
    void act.run(async () => setFound((await opsPost<{ people: PersonFound[] }>("/accounts/find", { who: who.trim() })).people), false);
  };
  return (
    <>
      <h1>Find a person</h1>
      <p className="hint">The whole of their phone number, their email or their id. Every search is recorded with your name.</p>
      <form className="toolbar" role="search" onSubmit={submit}>
        <input aria-label="Phone number, email or id" type="search" autoComplete="off" placeholder="0803 123 4567" value={who} onChange={(e) => setWho(e.target.value)} />
        <button type="submit" disabled={act.busy || !who.trim()}>
          Search
        </button>
      </form>
      <ErrorBox error={act.error} />
      <div className="sr-only" role="status">
        {found && (found.length ? `${found.length} found` : "Nobody found")}
      </div>
      {found?.length === 0 && (
        <div className="empty">
          No account has this. They may be a business’s customer who never made one, or have written it differently: ask for the number or email they sign in with.
        </div>
      )}
      {found && found.length > 0 && (
        <table className="cards" aria-label="People found">
          <thead>
            <tr>
              <th>Person</th>
              <th>Status</th>
              <th>Businesses</th>
              <th>Joined</th>
            </tr>
          </thead>
          <tbody>
            {found.map((p) => (
              <tr key={p.id}>
                <td className="primary">
                  <Link to={`/ops/accounts/${p.id}`}>{maskedName(p)}</Link>
                  <div className="hint">Found by: {foundPersonBy(p.found).toLowerCase()}</div>
                </td>
                <td data-label="Status">
                  <Badge value={p.status} />
                </td>
                <td data-label="Businesses">{p.businesses ? `${p.businesses}, owns ${p.owns}` : "None"}</td>
                <td data-label="Joined">{fmtTime(p.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

export function Account() {
  const { id = "" } = useParams();
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/accounts">Find a person</Link>
      </p>
      <OneAccount key={id} id={id} />
    </>
  );
}

function OneAccount({ id }: { id: string }) {
  const [draft, setDraft] = useState("");
  const [seen, setSeen] = useState<{ person: PersonAccount; at: string } | null>(null);
  const act = useAction();
  const open = () => void act.run(async () => setSeen(await opsPost(`/accounts/${id}`, { why: draft.trim() })), false);
  if (seen)
    return (
      <>
        <Opened p={seen.person} />
        {seen.person.number_asked && <KeepNumber id={id} onDone={open} />}
        <ErrorBox error={act.error} />
        <p className="row">
          <button type="button" onClick={open} disabled={act.busy}>
            Look again
          </button>
          <span className="hint" role="status">
            As it was at {new Date(seen.at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" })}. Looking again is recorded too.
          </span>
        </p>
      </>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    open();
  };
  return (
    <>
      <h1>A person’s account</h1>
      <form className="card" onSubmit={submit} data-testid="ops-why">
        <h2>Why are you opening this account?</h2>
        <p className="hint">It shows their name, phone, email, how they sign in and which businesses they are in. Your name, your reason and the time are written to the platform audit.</p>
        <Field label="Your reason">
          <input value={draft} onChange={(e) => setDraft(e.target.value)} maxLength={500} placeholder="They wrote that no sign-in code comes" />
        </Field>
        <ErrorBox error={act.error} />
        <button className="primary" type="submit" disabled={act.busy || draft.trim().length < 3}>
          Open account
        </button>
      </form>
    </>
  );
}

/** Staff's word that a number unused for long is still theirs. */
function KeepNumber({ id, onDone }: { id: string; onDone: () => void }) {
  const can = useCan();
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!can("data.requests")) return null;
  return (
    <form
      className="card"
      data-testid="ops-keep-number"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          await withStepUp("ops.person.keep_number", id, `/accounts/${id}/keep-number`, { reason: reason.trim() });
          onDone();
        }, "Done. A code to their number signs them in now: ask them to add an email or a passkey.");
      }}
    >
      <h2>Is the number still theirs?</h2>
      <p className="hint">
        This account was not used for 180 days, so a code to its phone asks “Is this a new number for you?”. Say it is still theirs only when they told you what only its owner
        would know, such as a business they ordered from. Having the number now proves nothing: a new holder has it too. If you are not sure, leave it.
      </p>
      <Field label="How you made sure it is them" hint="Kept with your name. Nothing private.">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button type="submit" disabled={act.busy || !reason.trim()}>
        It is still theirs, with passkey
      </button>
    </form>
  );
}

function Card({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

function Rows({ rows }: { rows: [string, ReactNode][] }) {
  return (
    <dl className="kv">
      {rows
        .filter(([, v]) => v !== null && v !== undefined && v !== false && v !== "")
        .map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
    </dl>
  );
}

function Opened({ p }: { p: PersonAccount }) {
  const can = useCan();
  const title = useRef<HTMLHeadingElement>(null);
  // The form that had the focus is gone.
  useEffect(() => title.current?.focus(), []);
  const here = p.sessions.filter((s) => s.how !== "phone_held");
  const held = p.sessions.filter((s) => s.how === "phone_held");
  const chat = (c: { last_at: string | null; since: string; dormant: boolean }) => `Connected ${fmtTime(c.since)}${c.last_at ? `, last wrote ${fmtTime(c.last_at)}` : ""}${c.dormant ? " (asleep: not used for long)" : ""}`;
  return (
    <>
      <h1 ref={title} tabIndex={-1}>
        {p.name || "No name"}
      </h1>
      <p>
        <Badge value={p.status} /> Joined {fmtTime(p.created_at)}
        {p.status !== "deleted" && <>, last here {fmtTime(p.last_used_at)}</>}
        {p.deleted_at && <>, deleted {fmtTime(p.deleted_at)}</>}
      </p>
      {(p.chats_suspended || p.delete_asked || p.set_aside_at) && (
        <section className="card" aria-label="To look at">
          <h2>To look at</h2>
          {p.chats_suspended && (
            <p>
              A moderator suspended them from chats with people.{" "}
              {can("trust") && <Link to={`/ops/people/persons/${p.id}`}>What was decided</Link>}
            </p>
          )}
          {p.set_aside_at && (
            <p>
              Someone who has their number now said this account is not theirs, {fmtTime(p.set_aside_at)}, so it has no phone or chat.
              {p.set_aside_until && ` It is deleted on ${fmtTime(p.set_aside_until)} unless its owner takes it back from the link in their email.`}
            </p>
          )}
          {p.delete_asked && (
            <p>
              Someone asked Taskiem to delete this account, and that is not done yet. Its owner was told. {can("data.requests") && <Link to="/ops/data-requests">Data requests</Link>}
            </p>
          )}
        </section>
      )}
      <div className="ops-cards">
        <Card title="Contact">
          <Rows
            rows={[
              ["Phone", p.phone ? `+${p.phone.number.replace(/^\+/, "")}` : "None"],
              ["Confirmed", p.phone && fmtTime(p.phone.confirmed_at)],
              ["Email", p.email ? `${p.email} (${p.email_confirmed ? "confirmed" : "not confirmed"})` : "None"],
              ["WhatsApp", p.whatsapp ? `+${p.whatsapp.number.replace(/^\+/, "")}. ${chat(p.whatsapp)}` : "Not connected"],
              ["Telegram", p.telegram ? chat(p.telegram) : "Not connected"],
            ]}
          />
        </Card>
        <Card title="Signing in">
          <Rows
            rows={[
              ["Signs in with", signsInWith(p)],
              ["But", signInStops(p).length > 0 && signInStops(p).join(" ")],
              ["Last phone sign-in", p.phone?.last_signin_at && fmtTime(p.phone.last_signin_at)],
              ["Last passkey use", p.passkeys.last_used_at && fmtTime(p.passkeys.last_used_at)],
              ["Authenticator app", p.authenticator.on ? (p.authenticator.locked_until ? `On, locked until ${fmtTime(p.authenticator.locked_until)}` : "On") : "Off"],
              ["Chat PIN", p.pin ? (p.pin.locked_until ? `Set, locked until ${fmtTime(p.pin.locked_until)}` : `Set ${fmtTime(p.pin.set_at)}`) : "Not set"],
            ]}
          />
        </Card>
        <Card title="Signed in now">
          {here.length === 0 ? (
            <p className="hint">Nowhere.</p>
          ) : (
            <ul className="ops-bills">
              {here.map((s, i) => (
                <li key={i}>
                  <span>{sessionWords(s)}</span>
                  <span className="hint">
                    Since {fmtTime(s.since)}
                    {s.last_at ? `, last used ${fmtTime(s.last_at)}` : ""}
                  </span>
                </li>
              ))}
            </ul>
          )}
          {held.length > 0 && <p>Started to sign in {held.length === 1 ? "once" : `${held.length} times`} and has not proved it is them yet, last {fmtTime(held[0]?.since ?? "")}.</p>}
        </Card>
        <Card title="Codes and links asked for">
          <p className="hint">The last of each kind, never the code itself. “Handed on” means WhatsApp or the SMS company took it, not that it arrived.</p>
          {p.codes.length === 0 ? (
            <p className="hint">None lately.</p>
          ) : (
            <ul className="ops-bills">
              {p.codes.map((c, i) => (
                <li key={i}>
                  <span>
                    {codeName(c.what)}, by {viaName(c.via)}: {codeState(c)}
                  </span>
                  <span className="hint">
                    {fmtTime(c.at)}
                    {c.went ? ", handed on" : ""}
                    {c.sends > 1 ? `, asked for ${c.sends} times` : ""}
                    {c.failures ? `, ${c.failures} wrong ${c.failures === 1 ? "try" : "tries"}` : ""}
                    {c.locked_until && Date.parse(c.locked_until) > Date.now() ? `, until ${fmtTime(c.locked_until)}` : ""}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </Card>
        <Card title="Businesses">
          {p.businesses.length === 0 ? (
            <p className="hint">None.</p>
          ) : (
            <ul className="ops-bills">
              {p.businesses.map((b) => (
                <li key={b.id}>
                  <span>
                    {can("business.view") ? <Link to={`/ops/tenants/${b.id}`}>{b.name}</Link> : b.name} {b.status !== "active" && <Badge value={b.status} />}
                  </span>
                  <span className="hint">{b.roles.map((r) => (r ? r.charAt(0).toUpperCase() + r.slice(1).replaceAll("_", " ") : "A role of its own")).join(", ")}</span>
                </li>
              ))}
            </ul>
          )}
        </Card>
        <Card title="Their own money">
          <p>{p.money_space ? (p.money_space === "active" ? "They have their own money space." : `Their own money space is ${p.money_space}.`) : "No money space of their own."}</p>
          <p className="hint">What is in it is theirs alone, and never shown here.</p>
        </Card>
        {can("case.view") && p.status !== "deleted" && (
          <>
            <CasesAbout kind="person" id={p.id} name={p.name} />
            <Notes kind="person" id={p.id} />
          </>
        )}
      </div>
      <p className="hint">
        Id <code>{p.id}</code>
      </p>
    </>
  );
}
