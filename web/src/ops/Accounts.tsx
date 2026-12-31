// Finding a person who wrote to Taskiem, and their account
// (docs/operator-console.md#find-a-person). What was typed never goes in
// the address, and nothing but a masked number shows until the staff member
// says why.

import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { Badge, ErrorBox, Field, fmtTime, useAction } from "../ui";
import { codeName, codeState, codesStuck, foundPersonBy, maskedName, sessionWords, signInStops, signsInWith, viaName } from "./account";
import { Purchases } from "./Bills";
import { Frozen } from "./Frozen";
import { Holds } from "./Holds";
import { AccountSafety, LockedAccounts } from "./Locks";
import { LostContacts } from "./Recovery";
import { useCan } from "./can";
import { CasesAbout, Notes } from "./Cases";
import { opsPost, withStepUp, type PersonAccount, type PersonFound } from "./client";
import { deviceWords } from "./reach";
import { Ask } from "./Remind";
import { termsWords } from "./signups";
import { numberWords } from "./wallet";

export function FindPerson() {
  const can = useCan();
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
          No account has this. They may be a business’s customer who never made one, or have written it differently: ask for the number or email they sign in with. <Link to="/ops/signups">Did signing up fail?</Link>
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
      {can("account.lock") && <LockedAccounts />}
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
        <Opened p={seen.person} onDone={open} />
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

function Opened({ p, onDone }: { p: PersonAccount; onDone: () => void }) {
  const can = useCan();
  const help = { target: p.id, needs: "person.help" as const, label: "How you made sure it is them", onDone };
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
      <AccountSafety p={p} onDone={onDone} />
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
        {p.status === "active" && !p.locks.some((l) => !l.ended_at) && can("person.help") && (
          <Card title="Help them in">
            <p className="hint">Each at most 3 times a day. First make sure it is them: ask what only they would know, never for a code or a password.</p>
            {codesStuck(p.codes) && (
              <Ask {...help} op="ops.person.unlock_codes" path={`/accounts/${p.id}/unlock-codes`} button="Unlock their sign-in codes" hint="They can ask for a new code at once. A code already sent stops working. They are told that support did this." done="Unlocked: ask them to get a new code." />
            )}
            {p.email && p.password_works && (
              <Ask {...help} op="ops.person.email_link" path={`/accounts/${p.id}/email-link`} body={{ kind: "password" }} button="Email a link for a new password" hint="It goes to the email on their account, and works once, for 30 minutes." done="The link is on its way to their email." />
            )}
            {p.email && !p.email_confirmed && (
              <Ask {...help} op="ops.person.email_link" path={`/accounts/${p.id}/email-link`} body={{ kind: "confirm" }} button="Email a link to confirm their email" hint="It goes to the email on their account, and works once, for 24 hours, while they are signed in." done="The link is on its way to their email." />
            )}
            {p.devices.some((d) => d.signed_in) ? (
              <Ask {...help} op="ops.person.test_push" path={`/accounts/${p.id}/test-push`} button="Send a test notification" hint="Each phone and browser below gets one. It says only that it is a test from Taskiem support." done="Sent. Ask them which devices showed it." />
            ) : (
              <p>No phone or browser of theirs takes notifications: they turn them on in the app’s settings.</p>
            )}
            {p.devices.length > 0 && (
              <ul data-testid="ops-devices">
                {p.devices.map((d, i) => (
                  <li key={i}>{deviceWords(d)}</li>
                ))}
              </ul>
            )}
          </Card>
        )}
        {p.status === "active" && !p.locks.some((l) => !l.ended_at) && can("person.help") && (!!p.phone || !!p.whatsapp || !!p.telegram) && (
          <Card title="A contact that is not theirs any more">
            <LostContacts p={p} onDone={onDone} />
          </Card>
        )}
        {p.wallet !== undefined && (
          <Card title="Their own wallet">
            {!p.wallet ? (
              <p className="hint">None.</p>
            ) : (
              <>
                <Rows
                  rows={[
                    ["State", p.wallet.status === "active" ? "Open" : p.wallet.status === "suspended" ? "Held: nothing goes out, and nothing is told of" : "Closed"],
                    ["Opened", fmtTime(p.wallet.opened_at)],
                    ["For", p.wallet.mode === "test" && "Test money only"],
                    ["Tier", p.wallet.tier],
                    ["Account number", p.wallet.has_number ? "Yes" : `None. ${numberWords(p.wallet.problem)}`],
                    ["Withdrawals on the way", p.wallet.withdrawals_waiting.count > 0 && `${p.wallet.withdrawals_waiting.count}${p.wallet.withdrawals_waiting.oldest ? `, the oldest since ${fmtTime(p.wallet.withdrawals_waiting.oldest)}` : ""}`],
                    ["Not paid in 30 days", p.wallet.withdrawals_failed > 0 && p.wallet.withdrawals_failed],
                    ["Reading payments back", (p.wallet.read_back?.failures ?? 0) >= 3 && "Fails: a payment iswallet does not tell of is not recorded"],
                  ]}
                />
                <p className="hint">What it holds and what went in or out is theirs, and is not shown.</p>
                <Holds tenant={p.wallet.space} person />
              </>
            )}
            <Frozen of={{ person: p.id }} />
          </Card>
        )}
        {p.purchases && p.purchases.length > 0 && (
          <Card title="Airtime and bills">
            <p className="hint">The latest 10 of the last 30 days, from their own wallet.</p>
            <Purchases list={p.purchases} />
          </Card>
        )}
        <Card title="Terms agreed to">
          {p.terms.length === 0 ? (
            <p className="hint">None on record.</p>
          ) : (
            <ul className="ops-bills">
              {p.terms.map((t) => (
                <li key={t.document + t.version}>
                  <span>
                    {t.document === "privacy" ? "Privacy notice" : "Terms"} {t.version}
                    {t.current && ", the ones in force"}
                  </span>
                  <span className="hint">{termsWords(t)}</span>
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
