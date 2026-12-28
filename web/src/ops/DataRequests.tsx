// What people asked about their own data (docs/operator-console.md#data-requests,
// docs/runbooks/data-requests.md): writing it down, finding the account it
// is about, writing to that account's owner, deleting the account for them,
// and closing the request.

import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ErrorBox, Field, Item, Items, fmtTime, useAction, useLoad } from "../ui";
import { actorLabel } from "../lib/ops";
import { useAlone, useCan } from "./can";
import { opsGet, opsPost, withStepUp, type DataAccount, type OpsDataRequest } from "./client";
import { ask, askedWords } from "./Requests";

export const ASKS: Record<OpsDataRequest["kind"], string> = {
  delete: "Delete the account",
  copy: "See what we keep, or have a copy",
  correct: "Correct something",
  object: "Object to a use, or limit it",
  other: "Something else",
};

/** "4 January 2027" for a day as the server has it. */
export const day = (d: string) => new Date(`${d}T12:00:00Z`).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });

/** Where an open request stands, in a few words. */
export function stands(q: OpsDataRequest, now = Date.now()): string {
  if (q.outcome) return q.outcome === "done" ? "Done" : "Refused";
  if (q.deleting) return "Deleting it waits in Requests";
  if (q.delete_from) return Date.parse(q.delete_from) > now ? "Its owner was written to" : "Its owner was written to: it can be deleted";
  return q.late ? "Late" : "To answer";
}

const RUNBOOK = "https://github.com/israel-duff/taskiem/blob/main/docs/runbooks/data-requests.md";

type Listed = { requests: OpsDataRequest[]; today: string };

export function DataRequests() {
  const [state, setState] = useState<"open" | "closed">("open");
  const [adding, setAdding] = useState(false);
  const { data, error, reload } = useLoad(() => opsGet<Listed>(`/data-requests?state=${state}`), [state]);
  return (
    <>
      <div className="toolbar">
        <h1 className="grow" style={{ margin: 0 }}>
          Data requests
        </h1>
        {!adding && (
          <button className="primary" onClick={() => setAdding(true)}>
            Write one down
          </button>
        )}
      </div>
      <p className="hint">
        What people wrote to ask about their own data. Each is answered within 30 days. A request from the police or a court is not one of these. <a href={RUNBOOK}>How to answer one</a>
      </p>
      {adding && <Add today={data?.today} onClose={() => setAdding(false)} onDone={() => (setAdding(false), setState("open"), reload())} />}
      <div className="tabs" role="group" aria-label="Which data requests">
        {(["open", "closed"] as const).map((s) => (
          <button key={s} className={state === s ? "active" : ""} aria-pressed={state === s} onClick={() => setState(s)}>
            {s === "open" ? "Open" : "Closed"}
          </button>
        ))}
      </div>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.requests.length === 0 && <div className="empty">{state === "open" ? "Nobody is waiting for an answer." : "None closed yet."}</div>}
      {data && data.requests.length > 0 && (
        <Items label="Data requests">
          {data.requests.map((q) => (
            <Item
              key={q.id}
              to={`/ops/data-requests/${q.id}`}
              icon={q.kind === "delete" ? "trash" : "file"}
              tone={q.closed_at ? "muted" : q.late ? "danger" : "warn"}
              testid="ops-data-request"
              title={ASKS[q.kind]}
              sub={`${q.contact} · ${stands(q)} · ${q.closed_at ? fmtTime(q.closed_at) : `by ${day(q.due_on)}`}`}
            />
          ))}
        </Items>
      )}
    </>
  );
}

function Add({ today, onClose, onDone }: { today?: string; onClose: () => void; onDone: () => void }) {
  const [f, setF] = useState({ kind: "delete", from: "", note: "", received: "" });
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  const act = useAction();
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          await withStepUp("ops.data.add", f.kind, "/data-requests", { ...f, from: f.from.trim(), note: f.note.trim() });
          onDone();
        }, "Written down.");
      }}
    >
      <h2 style={{ marginTop: 0 }}>Write a request down</h2>
      <Field label="What they ask for">
        <select value={f.kind} onChange={set("kind")}>
          {Object.entries(ASKS).map(([k, name]) => (
            <option key={k} value={k}>
              {name}
            </option>
          ))}
        </select>
      </Field>
      <Field label="Where they wrote from" hint="Their email or phone number, to answer them. It is hidden once the request is closed.">
        <input value={f.from} onChange={set("from")} maxLength={200} required autoComplete="off" />
      </Field>
      <Field label="What they wrote, in short" hint="It is kept, so leave out anything private.">
        <textarea value={f.note} onChange={set("note")} maxLength={1000} rows={3} required />
      </Field>
      <Field label="The day it came" hint="The 30 days count from it. Today, unless you say.">
        <input type="date" value={f.received} max={today} onChange={set("received")} />
      </Field>
      <ErrorBox error={act.error} />
      <div className="row">
        <button className="primary" disabled={act.busy || !f.from.trim() || !f.note.trim()}>
          Write it down with passkey
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </form>
  );
}

export function DataRequest() {
  const { id = "" } = useParams();
  const [told, setTold] = useState("");
  const { data, error, reload } = useLoad(async () => {
    for (const state of ["open", "closed"]) {
      const q = (await opsGet<Listed>(`/data-requests?state=${state}`)).requests.find((x) => String(x.id) === id);
      if (q) return { q };
    }
    return { q: null };
  }, [id]);
  const done = (msg: string) => (setTold(msg), reload());
  const q = data?.q;
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/data-requests">Data requests</Link>
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && !q && <div className="empty">No data request has this number.</div>}
      {q && (
        <>
          <h1>{ASKS[q.kind]}</h1>
          {told && (
            <div className="notice" role="status" style={{ overflowWrap: "anywhere" }}>
              {told}
            </div>
          )}
          <section className="card" aria-label="The request">
            <dl className="kv">
              {(
                [
                  ["Number", q.id],
                  ["Now", stands(q)],
                  ["Wrote from", q.contact],
                  ["What they wrote", q.note],
                  ["Came", day(q.received_on)],
                  [q.closed_at ? "Was due by" : "Answer by", `${day(q.due_on)}${q.late ? ": late" : ""}`],
                  ["Owner written to", q.warned_at && fmtTime(q.warned_at)],
                  ["Closed", q.closed_at && `${fmtTime(q.closed_at)}, by ${actorLabel(q.closed_by ?? "")}`],
                  ["How it was answered", q.closing_note],
                ] as const
              )
                .filter(([, v]) => v)
                .map(([k, v]) => (
                  <div key={k}>
                    <dt>{k}</dt>
                    <dd style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>{v}</dd>
                  </div>
                ))}
            </dl>
          </section>
          {!q.closed_at && (
            <>
              {(q.kind === "copy" || q.kind === "correct") && <Answer q={q} onDone={done} />}
              <TheAccount key={`${q.id}`} q={q} onDone={done} />
              <Close q={q} onDone={done} />
            </>
          )}
        </>
      )}
    </>
  );
}

function TheAccount({ q, onDone }: { q: OpsDataRequest; onDone: (msg: string) => void }) {
  const can = useCan();
  const [who, setWho] = useState(q.contact);
  const [a, setA] = useState<DataAccount | null>(null);
  const act = useAction();
  return (
    <section className="card" aria-label="Their account" data-testid="ops-data-account">
      <h2 style={{ marginTop: 0 }}>Their account</h2>
      <p className="hint">
        First make sure who they are: anyone can write “delete my account”, and an email’s sender is easily faked. Answer to the email or phone on the account, and ask what only its owner
        would know. Never say what is right. If they can still sign in, tell them where it is in Settings: they do it themselves.
      </p>
      <form
        className="toolbar"
        role="search"
        onSubmit={(e) => {
          e.preventDefault();
          setA(null);
          void act.run(async () => setA((await opsPost<{ account: DataAccount }>(`/data-requests/${q.id}/look`, { who: who.trim() })).account), false);
        }}
      >
        <input aria-label="The account’s phone number, email or id" type="search" autoComplete="off" value={who} onChange={(e) => setWho(e.target.value)} />
        <button type="submit" disabled={act.busy || !who.trim()}>
          Find the account
        </button>
      </form>
      <ErrorBox error={act.error} />
      {a && (
        <>
          <p style={{ overflowWrap: "anywhere" }}>
            <strong>{can("person.view") ? <Link to={`/ops/accounts/${a.id}`}>{a.name}</Link> : a.name}</strong>
            {a.phone && a.email && ` · ${a.email}`}
            {a.email && ` (${a.email_confirmed ? "confirmed" : "not confirmed"})`}
          </p>
          <p className="hint">
            Joined {fmtTime(a.created_at)}, last used {fmtTime(a.last_used_at)}
          </p>
          {q.kind === "delete" && <Delete key={a.id} q={q} a={a} onDone={onDone} />}
        </>
      )}
    </section>
  );
}

function Delete({ q, a, onDone }: { q: OpsDataRequest; a: DataAccount; onDone: (msg: string) => void }) {
  const alone = useAlone();
  const [reason, setReason] = useState("");
  const [though, setThough] = useState(false);
  const act = useAction();
  if (a.stops.length > 0)
    return (
      <div className="notice" data-testid="ops-data-stops">
        <strong>It cannot be deleted now.</strong>
        {a.stops.map((s) => (
          <p key={s} style={{ margin: "6px 0 0" }}>
            {s}
          </p>
        ))}
      </div>
    );
  if (q.deleting)
    return (
      <p>
        Deleting an account for this request waits in <Link to="/ops/requests">Requests</Link>.
      </p>
    );
  const warned = q.warned_at !== null && q.person === a.id;
  const waiting = warned && q.delete_from !== null && Date.parse(q.delete_from) > Date.now();
  const used = warned && q.warned_at !== null && Date.parse(a.last_used_at) > Date.parse(q.warned_at);
  const warn = () =>
    void act.run(async () => {
      const out = await withStepUp<{ sent_to: string[]; delete_from: string }>("ops.data.warn", `${q.id}/${a.id}`, `/data-requests/${q.id}/warn`, { person: a.id });
      onDone(`Written to ${out.sent_to.join(" and ")}. If the account is not used until then, it can be deleted from ${fmtTime(out.delete_from)}.`);
    }, false);
  return (
    <>
      {!warned && (
        <p>
          {q.warned_at && "The owner of another account was written to for this request. "}
          Taskiem writes to this account’s own phone and email that it will be deleted. Three days later, if nobody used it, it can be.
        </p>
      )}
      {waiting && (
        <p>
          Its owner was written to. If the account is not used until then, it can be deleted from <strong>{fmtTime(q.delete_from ?? "")}</strong>.
        </p>
      )}
      {used && <div className="notice">The account was used after its owner was written to, so its owner is there: they can delete it themselves, in Settings, or it was never them who asked.</div>}
      {warned && !waiting && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!confirm("Delete this account for good?")) return;
            void act.run(async () => {
              const out = await ask("person.delete", a.id, reason.trim(), { data_request: q.id, ...(used && though ? { though_used: true } : {}) });
              onDone(askedWords(out, "Deleted.", "Asked. Someone else in Support, or an Owner, approves it in Requests."));
            }, false);
          }}
        >
          <Field label="How you made sure it is them" hint="Kept with the request. Nothing private.">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          {used && (
            <label className="inline" style={{ display: "flex", marginBottom: 14 }}>
              <input type="checkbox" checked={though} onChange={(e) => setThough(e.target.checked)} />
              <span>They proved it is theirs, and someone else is using it: delete it all the same</span>
            </label>
          )}
          <p className="hint">
            It is deleted for good, as if they had done it in the app, and this request is closed. Taskiem tells them where they wrote from.{" "}
            {alone ? "You are alone, so it waits a day, and you can take it back until then." : "It takes two people: someone else approves it."}
          </p>
          <button className="danger" disabled={act.busy || !reason.trim() || (used && !though)}>
            {alone ? "Delete with passkey" : "Ask to delete with passkey"}
          </button>
        </form>
      )}
      <ErrorBox error={act.error} />
      {(!warned || used || waiting) && (
        <p>
          <button type="button" className={warned ? "" : "primary"} disabled={act.busy} onClick={warn}>
            {warned ? "Write to them again with passkey" : "Write to its owner with passkey"}
          </button>
          {warned && <span className="hint"> The three days begin again.</span>}
        </p>
      )}
    </>
  );
}

/** Where they do it themselves, sent to where they wrote from. It says
 * nothing of any account, so it needs no proof of who they are. */
function Answer({ q, onDone }: { q: OpsDataRequest; onDone: (msg: string) => void }) {
  const act = useAction();
  return (
    <section className="card" aria-label="Answer them">
      <h2 style={{ marginTop: 0 }}>Answer them</h2>
      <p>
        {q.kind === "copy"
          ? "They download it themselves, in Settings. Nobody at Taskiem sees it or can make it for them."
          : "They change their name, phone, email, photo and addresses themselves, in Settings. Nobody at Taskiem changes them."}
      </p>
      <p className="hint">Taskiem writes to {q.contact} how to do it, and closes this request. If they cannot sign in, get their account back first: find it below, and use Recover on its page.</p>
      <ErrorBox error={act.error} />
      <button
        type="button"
        className="primary"
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => {
            await withStepUp("ops.data.answer", `${q.id}`, `/data-requests/${q.id}/answer`, {});
            onDone("Sent, and closed.");
          }, false)
        }
      >
        Send it with passkey
      </button>
    </section>
  );
}

function Close({ q, onDone }: { q: OpsDataRequest; onDone: (msg: string) => void }) {
  const [outcome, setOutcome] = useState<"done" | "refused">("done");
  const [note, setNote] = useState("");
  const act = useAction();
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          await withStepUp("ops.data.close", `${q.id}/${outcome}`, `/data-requests/${q.id}/close`, { outcome, note: note.trim() });
          onDone("");
        }, "Closed.");
      }}
    >
      <h2 style={{ marginTop: 0 }}>Close it</h2>
      <p className="hint">
        Answer them first: where they wrote from is hidden once it is closed.
        {q.kind === "delete" && " Deleting the account closes it by itself."} If you refuse, say why, and that they may complain to the Nigeria Data Protection Commission.
      </p>
      <Field label="How it ended">
        <select value={outcome} onChange={(e) => setOutcome(e.target.value as typeof outcome)}>
          <option value="done">Done</option>
          <option value="refused">Refused</option>
        </select>
      </Field>
      <Field label="How it was answered">
        <input value={note} onChange={(e) => setNote(e.target.value)} maxLength={1000} />
      </Field>
      <ErrorBox error={act.error} />
      <button disabled={act.busy || !note.trim()}>Close with passkey</button>
    </form>
  );
}
