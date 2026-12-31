// Taskiem's staff asking to look inside the business
// (docs/operator-console.md#look-inside): the owner says yes or no, sees what
// was opened, and ends it. Owners only.

import { Link } from "react-router-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { accessStands, looksWords, PARTS, type Access } from "../lib/access";
import { customerKey } from "../lib/customerchat";
import { ErrorBox, fmtTime, PageHeader, Skeleton, useAction, useLoad } from "../ui";

/** Where an item that was opened is, in the owner's own pages. */
export function lookLink(part: Access["part"], item: string): string | null {
  if (!item) return null;
  const at = encodeURIComponent(item);
  return { orders: `/storefront/orders/${at}`, messages: `/chat?with=${customerKey(item)}`, money: `/invoices/${at}`, workflows: `/runs/${at}` }[part];
}

export function SupportAccess() {
  const { me } = useAuth();
  const owner = !me?.personal && !!me?.roles?.includes("owner");
  const { data, error, reload } = useLoad(async () => (owner ? await get<{ access: Access[] }>("/v1/support-access") : { access: [] }), [owner]);
  const act = useAction();
  const list = data?.access ?? [];
  const answer = (a: Access, what: "allow" | "refuse" | "end", done: string) => void act.run(async () => (await post(`/v1/support-access/${a.id}/${what}`), reload()), done);
  const asked = list.filter((a) => a.state === "asked");
  const open = list.filter((a) => a.state === "open");
  const past = list.filter((a) => a.state !== "asked" && a.state !== "open");
  return (
    <>
      <PageHeader
        title="Taskiem support"
        description="People at Taskiem cannot see your orders, messages, invoices or workflows. If they need to, to help you, they ask here. Only you can say yes."
      />
      {!owner && <p className="card">Only an owner of the business sees and answers these.</p>}
      <ErrorBox error={error ?? act.error} />
      {!data && !error && <Skeleton rows={2} />}
      {owner && data && list.length === 0 && (
        <p className="card">
          Nobody at Taskiem has asked to look inside {me?.tenant_name ?? "your business"}. If you were asked about another business of yours, switch to it first. <Link to="/you/help">Ask us for help</Link>
        </p>
      )}
      {asked.map((a) => (
        <section key={a.id} className="card" aria-labelledby={`access-${a.id}`} data-testid="access-asked">
          <h2 id={`access-${a.id}`}>
            {a.by} at Taskiem asks to look at your {PARTS[a.part].name.toLowerCase()}
          </h2>
          <p>
            Why: <span className="said">{a.reason}</span>
          </p>
          <ul>
            <li>They would see {PARTS[a.part].holds}. Nothing else.</li>
            <li>For 24 hours, and nobody else at Taskiem. You can end it sooner.</li>
            <li>They can only look. They change nothing.</li>
            <li>Passwords, PINs and full account numbers stay hidden.</li>
            <li>You see here each thing they open.</li>
          </ul>
          <p className="row">
            <button type="button" className="primary" disabled={act.busy} onClick={() => answer(a, "allow", "They can look for 24 hours")}>
              Allow for 24 hours
            </button>
            <button type="button" disabled={act.busy} onClick={() => answer(a, "refuse", "You said no")}>
              No
            </button>
          </p>
          <p className="hint">
            Asked {fmtTime(a.asked_at).replace(/^(To|Yester)day/, (d) => d.toLowerCase())}. If you do nothing, it stays shut. Not sure? <Link to="/you/help">Ask us for help</Link> first.
          </p>
        </section>
      ))}
      {open.map((a) => (
        <section key={a.id} className="card" aria-labelledby={`access-${a.id}`} data-testid="access-open">
          <h2 id={`access-${a.id}`}>
            {a.by} at Taskiem can look at your {PARTS[a.part].name.toLowerCase()}
          </h2>
          <p>
            {accessStands(a)} Why: <span className="said">{a.reason}</span>
          </p>
          <Looks a={a} />
          <p>
            <button type="button" className="danger" disabled={act.busy} onClick={() => answer(a, "end", "They can no longer look")}>
              End it now
            </button>
          </p>
        </section>
      ))}
      {past.length > 0 && (
        <section aria-labelledby="access-past">
          <h2 id="access-past">Before</h2>
          <ul className="plain-list">
            {past.map((a) => (
              <li key={a.id} data-testid="access-past">
                <strong>{PARTS[a.part].name}</strong>, {a.by}: <span className="said">{a.reason}</span>
                <div className="hint">{accessStands(a, fmtTime, "An owner")}</div>
                {a.decided_at && a.state === "ended" && <Looks a={a} />}
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}

/** What they opened, each with its own page. */
function Looks({ a }: { a: Access }) {
  if (a.looks_count === 0) return <p className="hint">{looksWords(0)}</p>;
  return (
    <details>
      <summary>{looksWords(a.looks_count)}</summary>
      <ul className="plain-list">
        {a.looks.map((l, i) => {
          const to = lookLink(a.part, l.item);
          return (
            <li key={i}>
              {to ? <Link to={to}>{a.part === "messages" ? "A conversation" : a.part === "workflows" ? "A run" : l.item}</Link> : `The list of ${PARTS[a.part].name.toLowerCase()}`}{" "}
              <span className="hint">{fmtTime(l.at)}</span>
            </li>
          );
        })}
      </ul>
      {a.looks_count > a.looks.length && <p className="hint">These are the latest {a.looks.length}. The audit log has them all.</p>}
    </details>
  );
}
