// Support cases and staff's notes (docs/operator-console.md#support-cases):
// who asked for help, what was said, answering, who looks after it, and what
// staff write for each other about a business or a person.

import { useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { ApiError } from "../api";
import { actorLabel } from "../lib/ops";
import { sendIds } from "../lib/outbox";
import { ErrorBox, Field, Item, Items, fmtTime, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { ABOUT, caseFrom, caseStands, sentWords, SOURCE, TABS } from "./cases";
import { opsGet, withStepUp, type OpsCase, type OpsCaseFull, type OpsNote } from "./client";

type Listed = { cases: OpsCase[]; has_more: boolean };

function Rows({ cases, label }: { cases: OpsCase[]; label: string }) {
  return (
    <Items label={label}>
      {cases.map((c) => (
        <Item
          key={c.id}
          to={`/ops/cases/${c.id}`}
          icon="chat"
          tone={c.late ? "danger" : c.state === "open" ? "warn" : "muted"}
          testid="ops-case-row"
          title={c.subject}
          sub={[caseFrom(c), c.tenant_name, caseStands(c), c.assignee_email ? `with ${c.assignee_email.split("@")[0]}` : c.state !== "closed" && "nobody’s yet"].filter(Boolean).join(" · ")}
        />
      ))}
    </Items>
  );
}

export function Cases() {
  const can = useCan();
  const [params, setParams] = useSearchParams();
  const tab = TABS.find((t) => t.key === params.get("state")) ?? TABS[0];
  return (
    <>
      <div className="toolbar">
        <h1 className="grow" style={{ margin: 0 }}>
          Support cases
        </h1>
        {can("case.manage") && (
          <Link className="button primary" to="/ops/cases/new">
            Write one down
          </Link>
        )}
      </div>
      <p className="hint">People who asked Taskiem for help. The first answer is due within 4 hours of support time: Monday to Saturday, 8am to 6pm in Lagos.</p>
      <div className="tabs" role="group" aria-label="Which cases">
        {TABS.filter((t) => t.key !== "mine" || can("case.manage")).map((t) => (
          <button key={t.key} className={tab === t ? "active" : ""} aria-pressed={tab === t} onClick={() => setParams(t === TABS[0] ? {} : { state: t.key }, { replace: true })}>
            {t.name}
          </button>
        ))}
      </div>
      <CaseList key={tab.key} tab={tab} />
    </>
  );
}

function CaseList({ tab }: { tab: (typeof TABS)[number] }) {
  const { data, error } = useLoad(() => opsGet<Listed>(`/cases?state=${tab.key}`), [tab.key]);
  const [more, setMore] = useState<Listed | null>(null);
  const act = useAction();
  // One that moved between two pages is shown once.
  const all = data ? [...new Map([...data.cases, ...(more?.cases ?? [])].map((c) => [c.id, c])).values()] : [];
  return (
    <>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && all.length === 0 && <div className="empty">{tab.none}</div>}
      {all.length > 0 && <Rows cases={all} label="Support cases" />}
      <ErrorBox error={act.error} />
      {(more ?? data)?.has_more && (
        <button
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              const page = await opsGet<Listed>(`/cases?state=${tab.key}&offset=${all.length}`);
              setMore({ cases: [...(more?.cases ?? []), ...page.cases], has_more: page.has_more });
            }, false)
          }
        >
          Load more
        </button>
      )}
    </>
  );
}

/** Writing a case down: someone called, emailed or came by. */
export function NewCase() {
  const nav = useNavigate();
  const [params] = useSearchParams();
  const names = (useLocation().state ?? {}) as { person?: string; tenant?: string };
  const person = params.get("person") ?? "";
  const tenant = params.get("tenant") ?? "";
  const [f, setF] = useState({ contact: "", about: "orders", subject: "", said: "" });
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  const [ids] = useState(sendIds);
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const { contact, ...rest } = f;
      const out = await withStepUp<{ id: number }>("ops.case.open", "new", "/cases", { ...rest, ...(person ? { person } : { contact: contact.trim() }), ...(tenant ? { tenant } : {}), client_id: ids.of(JSON.stringify(f)) });
      nav(`/ops/cases/${out.id}`, { replace: true });
    }, "Written down.");
  };
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/cases">Support cases</Link>
      </p>
      <h1>Write a case down</h1>
      <form className="card" onSubmit={submit}>
        {person ? (
          <p>
            For <Link to={`/ops/accounts/${person}`}>{names.person || "the person you opened"}</Link>. Your answers reach them in Taskiem, on the chats they linked and by email.
          </p>
        ) : (
          <Field label="Where they wrote from" hint="Their email or whole phone number. Answers go to an email; to a phone number, you call or write yourself. If they have an account, find the person first and write the case down from their page.">
            <input value={f.contact} onChange={set("contact")} maxLength={200} autoComplete="off" required />
          </Field>
        )}
        {tenant && (
          <p>
            About the business <Link to={`/ops/tenants/${tenant}`}>{names.tenant || "you opened"}</Link>.
          </p>
        )}
        <Field label="What it is about">
          <select value={f.about} onChange={set("about")}>
            {Object.entries(ABOUT).map(([k, name]) => (
              <option key={k} value={k}>
                {name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="In a few words" hint={person ? "They see this too. Left empty, it is how their question begins." : "It is the subject of our email. Left empty, it is how their question begins."}>
          <input value={f.subject} onChange={set("subject")} maxLength={150} />
        </Field>
        <Field label="What they asked" hint={person ? "They see this in Help, as theirs. Never write down a password, a PIN or a code." : "Never write down a password, a PIN or a code."}>
          <textarea value={f.said} onChange={set("said")} maxLength={4000} rows={5} required />
        </Field>
        <ErrorBox error={act.error} />
        <button className="primary" disabled={act.busy || !f.said.trim() || (!person && !f.contact.trim())}>
          Write it down with passkey
        </button>
      </form>
    </>
  );
}

export function Case() {
  const { id = "" } = useParams();
  return <OneCase key={id} id={id} />;
}

function OneCase({ id }: { id: string }) {
  const can = useCan();
  const [told, setTold] = useState("");
  const { data, error, reload } = useLoad(() => opsGet<{ case: OpsCaseFull; staff?: { id: string; name: string; email: string }[] }>(`/cases/${encodeURIComponent(id)}`), [id]);
  const done = (msg = "") => (setTold(msg), reload());
  const c = data?.case;
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/cases">Support cases</Link>
      </p>
      <ErrorBox error={error} />
      {!c && !error && <div className="empty">Loading…</div>}
      {c && (
        <>
          <h1 style={{ overflowWrap: "anywhere" }}>{c.subject}</h1>
          <section className="card" aria-label="The case">
            <dl className="kv">
              {(
                [
                  ["Number", c.id],
                  ["Now", <span data-testid="ops-case-stands">{caseStands(c)}</span>],
                  ["From", c.person_id && can("person.view") ? <Link to={`/ops/accounts/${c.person_id}`}>{caseFrom(c)}</Link> : caseFrom(c)],
                  ["Business", c.tenant_id && <Link to={`/ops/tenants/${c.tenant_id}`}>{c.tenant_name ?? "Deleted"}</Link>],
                  ["About", ABOUT[c.about]],
                  ["Came", `${fmtTime(c.opened_at)}. ${SOURCE[c.source]}`],
                  ["First answer", c.replied_at && `${fmtTime(c.replied_at)}${Date.parse(c.replied_at) > Date.parse(c.reply_due_at) ? ", late" : ""}`],
                  ["Looked after by", c.assignee_email ?? "Nobody yet"],
                ] as const
              )
                .filter(([, v]) => v)
                .map(([k, v]) => (
                  <div key={k}>
                    <dt>{k}</dt>
                    <dd style={{ overflowWrap: "anywhere" }}>{v}</dd>
                  </div>
                ))}
            </dl>
          </section>
          <ol className="ops-thread" aria-label="What was said">
            {c.entries.map((e) =>
              e.kind === "event" ? (
                <li key={e.id} className="event hint">
                  {e.text}
                  {e.by === "taskiem" ? "" : `, by ${e.by === "person" ? "them" : actorLabel(e.by)}`}, {fmtTime(e.at)}
                </li>
              ) : (
                <li key={e.id} className={e.kind === "reply" ? "ours" : e.kind === "note" ? "kept" : ""} data-testid={`ops-case-${e.kind}`}>
                  <p className="hint">
                    <strong>{e.kind === "message" ? caseFrom(c) : actorLabel(e.by)}</strong>
                    {e.kind === "note" && ", note for staff only"}
                    {e.kind === "message" && e.by !== "person" && `, written down by ${actorLabel(e.by)}`}, {fmtTime(e.at)}
                  </p>
                  <p className="said">{e.text}</p>
                  {e.kind === "reply" && <p className="hint">{sentWords(e.sent_to, !!c.person_id)}</p>}
                </li>
              ),
            )}
          </ol>
          {told && (
            <div className="notice" role="status">
              {told}
            </div>
          )}
          {can("case.manage") && (
            <>
              {c.state === "closed" ? (
                <Step c={c} what="reopen" label="Open it again with passkey" hint="They can open it again too, by writing in it." onDone={() => done()} />
              ) : (
                <>
                  <Write c={c} kind="reply" onDone={done} onStale={reload} />
                  <Assign key={c.assignee ?? ""} c={c} staff={data.staff ?? []} onDone={() => done()} />
                </>
              )}
              <Write c={c} kind="note" onDone={done} />
              {c.state !== "closed" && <Step c={c} what="close" label="Close with passkey" hint="Close it when there is nothing more to say. They are not told, and it opens again if they write." onDone={() => done()} onStale={reload} />}
            </>
          )}
        </>
      )}
    </>
  );
}

/** The last thing said or done in the case as it is shown: the server refuses an answer to less than all of it. */
const lastSeen = (c: OpsCaseFull) => c.entries[c.entries.length - 1]?.id;

/**
 * Runs it; when the case moved on meanwhile (409), shows it as it is now,
 * with what staff typed still there.
 */
async function orStale<T>(fn: () => Promise<T>, onStale?: () => void): Promise<T> {
  try {
    return await fn();
  } catch (e) {
    if (e instanceof ApiError && e.status === 409) onStale?.();
    throw e;
  }
}

function Write({ c, kind, onDone, onStale }: { c: OpsCaseFull; kind: "reply" | "note"; onDone: (msg?: string) => void; onStale?: () => void }) {
  const [text, setText] = useState("");
  const [close, setClose] = useState(false);
  const [ids] = useState(sendIds);
  const act = useAction();
  const reply = kind === "reply";
  return (
    <form
      className="card"
      data-testid={`ops-case-write-${kind}`}
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const said = text.trim();
          const more = reply ? { ...(close ? { close } : {}), client_id: ids.of(said), seen: lastSeen(c) } : {};
          const out = await orStale(() => withStepUp<{ sent_to: string[] | null } | undefined>(`ops.case.${kind}`, String(c.id), `/cases/${c.id}/${kind}`, { text: said, ...more }), onStale);
          ids.sent();
          setText("");
          setClose(false);
          onDone(reply ? sentWords(out?.sent_to ?? null, !!c.person_id) : "");
        }, false);
      }}
    >
      <h2 style={{ marginTop: 0 }}>{reply ? "Answer" : "A note for staff"}</h2>
      <Field
        label={reply ? "Your answer" : "Your note"}
        hint={reply ? "They see Taskiem support, not your name. Never ask for a password, a PIN or a code." : "They never see it. Leave out anything private that staff do not need."}
      >
        <textarea value={text} onChange={(e) => setText(e.target.value)} maxLength={reply ? 3000 : 1000} rows={reply ? 5 : 3} />
      </Field>
      {reply && (
        <label className="inline" style={{ display: "flex", marginBottom: 14 }}>
          <input type="checkbox" checked={close} onChange={(e) => setClose(e.target.checked)} />
          <span>Nothing more is needed: close it</span>
        </label>
      )}
      <ErrorBox error={act.error} />
      <button className={reply ? "primary" : ""} disabled={act.busy || !text.trim()}>
        {reply ? "Send with passkey" : "Keep the note with passkey"}
      </button>
    </form>
  );
}

function Assign({ c, staff, onDone }: { c: OpsCase; staff: { id: string; name: string; email: string }[]; onDone: () => void }) {
  const [to, setTo] = useState(c.assignee ?? "");
  const act = useAction();
  return (
    <form
      className="card"
      data-testid="ops-case-assign"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          await withStepUp("ops.case.assign", `${c.id}/${to || "nobody"}`, `/cases/${c.id}/assign`, { to: to || null });
          onDone();
        }, "Done.");
      }}
    >
      <h2 style={{ marginTop: 0 }}>Who looks after it</h2>
      <Field label="Person" hint="They are told by email, and each time the person writes again.">
        <select value={to} onChange={(e) => setTo(e.target.value)}>
          <option value="">Nobody</option>
          {staff.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name ? `${s.name} (${s.email})` : s.email}
            </option>
          ))}
        </select>
      </Field>
      <ErrorBox error={act.error} />
      <button disabled={act.busy || to === (c.assignee ?? "")}>Change with passkey</button>
    </form>
  );
}

function Step({ c, what, label, hint, onDone, onStale }: { c: OpsCaseFull; what: "close" | "reopen"; label: string; hint: string; onDone: () => void; onStale?: () => void }) {
  const act = useAction();
  return (
    <section className="card">
      <p className="hint" style={{ marginTop: 0 }}>
        {hint}
      </p>
      <ErrorBox error={act.error} />
      <button
        type="button"
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => {
            await orStale(() => withStepUp(`ops.case.${what}`, String(c.id), `/cases/${c.id}/${what}`, what === "close" ? { seen: lastSeen(c) } : {}), onStale);
            onDone();
          }, false)
        }
      >
        {label}
      </button>
    </section>
  );
}

// --- on a business's or a person's page ---

/** The cases about one, the open first. */
export function CasesAbout({ kind, id, name }: { kind: "tenant" | "person"; id: string; name: string }) {
  const can = useCan();
  const { data, error } = useLoad(() => opsGet<Listed>(`/cases?state=all&${kind}=${id}`), [kind, id]);
  return (
    <section className="card" aria-label="Support cases">
      <h2>Support cases</h2>
      <ErrorBox error={error} />
      {data?.cases.length === 0 && <p className="hint">None.</p>}
      {data && data.cases.length > 0 && <Rows cases={data.cases.slice(0, 5)} label="Support cases" />}
      {data && (data.cases.length > 5 || data.has_more) && <p className="hint">Only five are shown, those to answer first.</p>}
      {can("case.manage") && (
        <p style={{ marginBottom: 0 }}>
          <Link className="button small" to={`/ops/cases/new?${kind}=${id}`} state={{ [kind]: name }}>
            Write one down
          </Link>
        </p>
      )}
    </section>
  );
}

/** What staff wrote for each other about one. */
export function Notes({ kind, id }: { kind: "business" | "person"; id: string }) {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ notes: OpsNote[] }>(`/notes/${kind}/${id}`), [kind, id]);
  const change = (fn: () => Promise<unknown>) => async () => {
    await fn();
    reload();
  };
  return (
    <section className="card" aria-label="Staff notes" data-testid="ops-notes">
      <h2>Staff notes</h2>
      <ErrorBox error={error} />
      {data && (
        <NoteList
          notes={data.notes}
          none="None. What you write here, only staff see."
          onAdd={can("case.manage") ? (text) => change(() => withStepUp("ops.note.add", id, `/notes/${kind}/${id}`, { text }))() : undefined}
          onRemove={can("case.manage") ? (n) => change(() => withStepUp("ops.note.remove", n, `/note/${n}/remove`, {}))() : undefined}
        />
      )}
    </section>
  );
}

/** Notes, with a form to write one and a way to take one's own away. */
export function NoteList({ notes, none, onAdd, onRemove }: { notes: OpsNote[]; none: string; onAdd?: (text: string) => Promise<void>; onRemove?: (id: string) => Promise<void> }) {
  const [text, setText] = useState("");
  const act = useAction();
  return (
    <>
      {notes.length === 0 && <p className="hint">{none}</p>}
      {notes.length > 0 && (
        <ul className="ops-bills">
          {notes.map((n) => (
            <li key={n.id}>
              <span style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>{n.text}</span>
              <span className="hint">
                {actorLabel(n.by)}, {fmtTime(n.at)}{" "}
                {n.mine && onRemove && (
                  <button
                    type="button"
                    className="link"
                    disabled={act.busy}
                    aria-label={`Take away the note: ${n.text.slice(0, 40)}`}
                    onClick={() => {
                      if (!confirm("Take this note away?")) return;
                      void act.run(() => onRemove(n.id), false);
                    }}
                  >
                    Take away
                  </button>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
      {onAdd && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await onAdd(text.trim());
              setText("");
            }, false);
          }}
        >
          <Field label="A new note">
            <textarea value={text} onChange={(e) => setText(e.target.value)} maxLength={1000} rows={2} />
          </Field>
          <button disabled={act.busy || !text.trim()}>Keep the note with passkey</button>
        </form>
      )}
      <ErrorBox error={act.error} />
    </>
  );
}
