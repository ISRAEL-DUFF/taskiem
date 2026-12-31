// Looking inside one part of a business, once its owner says yes, for 24
// hours (docs/operator-console.md#look-inside). Read only. Each page here is
// checked against the owner's yes, and written down where the owner sees it.

import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError } from "../api";
import { accessStands, looksWords, PARTS, type Access, type AccessPart } from "../lib/access";
import { naira } from "../lib/invoices";
import { Badge, ErrorBox, fmtTime, Item, Items, Json, useAction, useLoad } from "../ui";
import { opsGet, opsPost } from "./client";
import { BusinessLink } from "./Orders";
import { Ask } from "./Remind";
import { when } from "./work";

type Tenant = { id: string; name: string };
type Row = { id: string; title: string; sub: string; state: string; at: string; kobo?: number };
type Opened = {
  title: string;
  state: string;
  at: string;
  facts: { label: string; value: string }[];
  lines: { text: string; kobo: number }[];
  said: { at: string; who: string; text: string; data?: unknown }[];
  older?: string;
};
type Inside<T> = { tenant: Tenant; part: AccessPart; ends_at: string; inside: T };

const ICON: Record<AccessPart, string> = { orders: "bag", messages: "chat", money: "money", workflows: "runs" };
const partOf = (p: string | undefined): AccessPart | undefined => (Object.keys(PARTS) as AccessPart[]).find((x) => x === p);

/** The four parts: ask for one, or open the one the owner said yes to. */
export function InsideAsk() {
  const { id = "" } = useParams();
  const at = `/tenants/${id}/access`;
  const { data, error, reload } = useLoad(() => opsGet<{ tenant: Tenant; school: boolean; access: Access[] }>(at), [id]);
  const act = useAction();
  if (!data) return error ? <ErrorBox error={error} /> : <p>Loading…</p>;
  const mine = (p: AccessPart) => data.access.find((a) => a.mine && a.part === p && (a.state === "asked" || a.state === "open"));
  const over = data.access.filter((a) => !(a.mine && (a.state === "asked" || a.state === "open")));
  const end = (a: Access, done: string) => void act.run(async () => (await opsPost(`${at}/${a.id}/end`), reload()), done);
  return (
    <>
      <p className="crumbs">
        <BusinessLink tenant={data.tenant} />
      </p>
      <h1>Look inside</h1>
      <p>
        The owner has to say yes, to one part at a time, for 24 hours, and only for you. You can look and change nothing. The owner sees each thing you open, and can end it at any time.
      </p>
      <ErrorBox error={error ?? act.error} />
      {data.school ? (
        <p className="card" data-testid="ops-inside-school">
          A school is never looked into: its children’s names are in its messages, its invoices and its workflows. Ask the owner on their support case.
        </p>
      ) : (
        <div className="ops-cards">
          {(Object.keys(PARTS) as AccessPart[]).map((p) => {
            const a = mine(p);
            return (
              <section key={p} className="card" aria-labelledby={`ops-inside-${p}`}>
                <h2 id={`ops-inside-${p}`}>{PARTS[p].name}</h2>
                <p className="hint">What it opens: {PARTS[p].holds}.</p>
                {a && <p>{accessStands(a, when)}</p>}
                {a?.state === "open" && (
                  <p className="row">
                    <Link className="button primary" to={`/ops/tenants/${id}/inside/${p}`}>
                      Look
                    </Link>
                    <button type="button" disabled={act.busy} onClick={() => end(a, "Finished")}>
                      I’m done
                    </button>
                  </p>
                )}
                {a?.state === "asked" && (
                  <p>
                    <button type="button" disabled={act.busy} onClick={() => end(a, "Taken back")}>
                      Take it back
                    </button>
                  </p>
                )}
                {!a && (
                  <Ask
                    op="ops.inside.ask"
                    target={`${id}/${p}`}
                    path={at}
                    body={{ part: p }}
                    needs="business.inside"
                    button="Ask the owner"
                    label="Why you need to look"
                    hint="The owner reads this as you write it, in the app and on WhatsApp. Say which question it is for."
                    send="Ask with passkey"
                    done="The owner was asked"
                    onDone={reload}
                  />
                )}
              </section>
            );
          })}
        </div>
      )}
      {over.length > 0 && (
        <section aria-labelledby="ops-inside-before">
          <h2 id="ops-inside-before">Before, and by others</h2>
          <ul className="plain-list" data-testid="ops-inside-before">
            {over.map((a) => (
              <li key={a.id}>
                <strong>{PARTS[a.part].name}</strong>, {a.by}: {a.reason}
                <div className="hint">
                  {accessStands(a, when)} {a.decided_at && a.state !== "refused" && looksWords(a.looks_count)}
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}

/** Shut: not asked, or its time is over. */
function Shut({ id, error }: { id: string; error: unknown }) {
  return (
    <>
      <ErrorBox error={error} />
      {error instanceof ApiError && error.status === 403 && (
        <p>
          <Link to={`/ops/tenants/${id}/inside`}>Ask the owner</Link>
        </p>
      )}
    </>
  );
}

function Top({ tenant, part, ends, list }: { tenant: Tenant; part: AccessPart; ends: string; list?: boolean }) {
  return (
    <>
      <p className="crumbs">
        {list ? <Link to={`/ops/tenants/${tenant.id}/inside`}>Look inside</Link> : <Link to={`/ops/tenants/${tenant.id}/inside/${part}`}>{PARTS[part].name}</Link>}
      </p>
      <p className="hint" data-testid="ops-inside-until">
        {tenant.name}. The owner said yes until {when(ends)}, and sees what you open.
      </p>
    </>
  );
}

const readable = (s: string) => s.replaceAll("_", " ");

/** The latest of one part. */
export function InsideList() {
  const { id = "", part } = useParams();
  const { data, error } = useLoad(() => opsGet<Inside<Row[]>>(`/tenants/${id}/inside/${encodeURIComponent(part ?? "")}`), [id, part]);
  // A page kept while the next one loads is not shown under its name.
  if (error || data?.part !== part || data?.tenant.id !== id) return error ? <Shut id={id} error={error} /> : <p>Loading…</p>;
  return (
    <>
      <Top tenant={data.tenant} part={data.part} ends={data.ends_at} list />
      <h1>{PARTS[data.part].name}</h1>
      {data.inside.length === 0 ? (
        <p className="hint">There is nothing here.</p>
      ) : (
        <Items label={PARTS[data.part].name}>
          {data.inside.map((x) => (
            <Item
              key={x.id}
              to={`/ops/tenants/${id}/inside/${data.part}/${encodeURIComponent(x.id)}`}
              icon={ICON[data.part]}
              title={x.title}
              side={x.state ? <Badge value={x.state} /> : undefined}
              sub={
                <span className="sub">
                  {[x.sub, x.kobo !== undefined && naira(x.kobo), fmtTime(x.at)].filter(Boolean).join(" · ")}
                </span>
              }
            />
          ))}
        </Items>
      )}
      {data.inside.length >= 50 && <p className="hint">These are the latest 50.</p>}
    </>
  );
}

/** One order, conversation, invoice or run. */
export function InsideItem() {
  const { id = "", part = "", item = "" } = useParams();
  const [before, setBefore] = useState<{ of: string; id: string }>();
  const from = before?.of === item ? before.id : "";
  const { data, error } = useLoad(
    async () => ({ of: `${part}/${item}`, ...(await opsGet<Inside<Opened>>(`/tenants/${id}/inside/${encodeURIComponent(part)}/${encodeURIComponent(item)}${from ? `?before=${from}` : ""}`)) }),
    [id, part, item, from],
  );
  if (error || data?.of !== `${part}/${item}`) return error ? <Shut id={id} error={error} /> : <p>Loading…</p>;
  const x = data.inside;
  const chat = partOf(part) === "messages";
  return (
    <>
      <Top tenant={data.tenant} part={data.part} ends={data.ends_at} />
      <h1>{x.title}</h1>
      <p>
        {x.state && <Badge value={x.state} />} <span className="hint">{chat ? `last message ${when(x.at)}` : when(x.at)}</span>
      </p>
      {x.facts.length > 0 && (
        <section className="card" aria-label="Details">
          <dl className="kv">
            {x.facts.map((f) => (
              <div key={f.label}>
                <dt>{f.label}</dt>
                <dd>{f.value}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
      {x.lines.length > 0 && (
        <section className="card" aria-label="What is in it">
          <ul className="ops-bills ops-lines">
            {x.lines.map((l, i) => (
              <li key={i}>
                <span>{l.text}</span>
                <span>{naira(l.kobo)}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
      {x.said.length > 0 && (
        <section aria-label={chat ? "Messages" : "What happened"}>
          {(x.older || from) && (
            <p className="row">
              {x.older && (
                <button type="button" onClick={() => setBefore({ of: item, id: x.older ?? "" })}>
                  Earlier messages
                </button>
              )}
              {from && (
                <button type="button" onClick={() => setBefore(undefined)}>
                  The latest messages
                </button>
              )}
            </p>
          )}
          <ul className="ops-thread" data-testid="ops-inside-said">
            {x.said.map((m, i) => (
              <li key={i}>
                <div className="hint">
                  {[m.who, fmtTime(m.at)].filter(Boolean).join(" · ")}
                </div>
                <div className="said">{chat ? m.text : readable(m.text)}</div>
                {m.data !== undefined && (
                  <details>
                    <summary>What was recorded</summary>
                    <Json value={m.data} />
                  </details>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}
