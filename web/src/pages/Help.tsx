// Help from a person at Taskiem (docs/operator-console.md#support-cases):
// what someone asked, the answers, and asking. The same pages on You and in
// a business: a question is the person's own.

import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { get, post } from "../api";
import { sendIds } from "../lib/outbox";
import { ErrorBox, Field, fmtTime, Item, Items, PageHeader, Skeleton, useAction, useLoad } from "../ui";

export interface SupportCase {
  id: number;
  subject: string;
  state: "open" | "waiting" | "closed";
  opened_at: string;
  at: string;
  /** When the first answer is due, while there is none. */
  reply_due_at: string | null;
  last: { mine: boolean; text: string };
  messages?: { id: string; at: string; mine: boolean; text: string }[];
}

export const TOPICS: [string, string][] = [
  ["orders", "An order or a delivery"],
  ["money", "Money or a payment"],
  ["account", "Signing in, or my account"],
  ["messages", "Messages or WhatsApp"],
  ["workflows", "A workflow"],
  ["billing", "My Taskiem plan"],
  ["other", "Something else"],
];

/** Where a question stands, as its person reads it. */
export function helpStands(c: Pick<SupportCase, "state" | "reply_due_at">, now = Date.now(), time: (s: string) => string = fmtTime): string {
  if (c.state === "closed") return "Closed";
  if (c.state === "waiting") return "Answered";
  if (c.reply_due_at && Date.parse(c.reply_due_at) > now) return `We answer by ${time(c.reply_due_at)}`;
  return "We have it, and will answer";
}

const HOURS = "Someone at Taskiem answers, Monday to Saturday, 8am to 6pm (Lagos time).";

export function HelpPage() {
  const nav = useNavigate();
  const { data, error } = useLoad(() => get<{ cases: SupportCase[]; email: string }>("/v1/me/support"), []);
  const [text, setText] = useState("");
  const [about, setAbout] = useState("orders");
  const [ids] = useState(sendIds);
  const act = useAction();
  return (
    <>
      <PageHeader title="Help" description={`Ask a person at Taskiem. ${HOURS}`} />
      <form
        className="card"
        aria-labelledby="help-ask"
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const out = await post<{ id: number }>("/v1/me/support", { text: text.trim(), about, from: "web", client_id: ids.of(text.trim()) });
            nav(`/you/help/${out.id}`);
          }, false);
        }}
      >
        <h2 id="help-ask">Ask for help</h2>
        <Field label="What it is about">
          <select value={about} onChange={(e) => setAbout(e.target.value)}>
            {TOPICS.map(([k, name]) => (
              <option key={k} value={k}>
                {name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="What happened" hint="Say what you did and what you saw. Add the order number or reference if there is one. Never write a password, a PIN or a code: we never ask for one.">
          <textarea value={text} onChange={(e) => setText(e.target.value)} rows={5} maxLength={3000} data-testid="help-text" />
        </Field>
        <ErrorBox error={act.error} />
        <button className="primary" disabled={act.busy || !text.trim()} data-testid="help-send">
          Send
        </button>
      </form>
      <h2>What you asked</h2>
      <ErrorBox error={error} />
      {!data && !error && <Skeleton rows={2} label="Loading what you asked…" />}
      {data?.cases.length === 0 && <p className="hint">Nothing yet.</p>}
      {data && data.cases.length > 0 && (
        <Items label="What you asked">
          {data.cases.map((c) => (
            <Item
              key={c.id}
              to={`/you/help/${c.id}`}
              icon="chat"
              title={c.subject}
              sub={`${c.last.mine ? "You" : "Taskiem"}: ${c.last.text}`}
              side={helpStands(c)}
              sideSub={fmtTime(c.at)}
              testid="help-case"
            />
          ))}
        </Items>
      )}
      {data?.email && (
        <p className="hint">
          You can also write to <a href={`mailto:${data.email}`}>{data.email}</a>.
        </p>
      )}
    </>
  );
}

export function HelpCase() {
  const { id = "" } = useParams();
  return <OneHelp key={id} id={id} />;
}

function OneHelp({ id }: { id: string }) {
  const path = `/v1/me/support/${encodeURIComponent(id)}`;
  const { data: c, error, reload } = useLoad(() => get<SupportCase>(path), [path], true);
  const [text, setText] = useState("");
  const [ids] = useState(sendIds);
  const act = useAction();
  return (
    <>
      <p className="crumbs">
        <Link to="/you/help">Help</Link>
      </p>
      <ErrorBox error={error} />
      {!c && !error && <Skeleton rows={3} label="Loading…" />}
      {c && (
        <>
          <PageHeader title={c.subject} />
          <p className="hint" data-testid="help-stands">
            Number {c.id}. {helpStands(c)}
            {c.state === "closed" ? ". Write below to open it again." : c.state === "waiting" ? "." : `. ${HOURS}`}
          </p>
          <ol className="ops-thread" aria-label="What was said">
            {(c.messages ?? []).map((m) => (
              <li key={m.id} className={m.mine ? "ours" : ""} data-testid={m.mine ? "help-mine" : "help-answer"}>
                <p className="hint">
                  <strong>{m.mine ? "You" : "Taskiem support"}</strong>, {fmtTime(m.at)}
                </p>
                <p className="said">{m.text}</p>
              </li>
            ))}
          </ol>
          <form
            className="card"
            onSubmit={(e) => {
              e.preventDefault();
              void act.run(async () => {
                await post<SupportCase>(path, { text: text.trim(), client_id: ids.of(text.trim()) });
                ids.sent();
                setText("");
                reload();
              }, false);
            }}
          >
            <Field label="Write again" hint="Never write a password, a PIN or a code: we never ask for one.">
              <textarea value={text} onChange={(e) => setText(e.target.value)} rows={3} maxLength={3000} data-testid="help-text" />
            </Field>
            <ErrorBox error={act.error} />
            <button className="primary" disabled={act.busy || !text.trim()} data-testid="help-send">
              Send
            </button>
          </form>
        </>
      )}
    </>
  );
}

/** The way to Help, on Settings and Account. */
export function HelpCard() {
  return (
    <section className="card" aria-labelledby="help-card">
      <h2 id="help-card">Help</h2>
      <div className="setting-line">
        <div className="grow">
          <strong>Ask a person at Taskiem</strong>
          <div className="sub">Something is wrong, or you cannot find your way.</div>
        </div>
        <Link className="button" to="/you/help" data-testid="help-open">
          Get help
        </Link>
      </div>
    </section>
  );
}
