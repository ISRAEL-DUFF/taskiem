// Businesses stopped from contacting people who do not want it
// (docs/operator-console.md#stop-unwanted-contact): offers to customers,
// and requests to connect with other businesses.

import { Link } from "react-router-dom";
import { actorLabel } from "../lib/ops";
import { ErrorBox, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, type OpsContact, type OpsContactStop } from "./client";
import { Ask } from "./Remind";
import { when } from "./work";

const WHAT: Record<OpsContactStop["what"], { name: string; stop: string; allow: string; stopHint: string; allowHint: string }> = {
  offers: {
    name: "Offers to customers",
    stop: "Stop its offers",
    allow: "Let it send offers again",
    stopHint: "It can send no offer to anyone. Messages about orders and bookings still go.",
    allowHint: "It can send offers to customers who agreed to them. Only blocks from now on count again.",
  },
  links: {
    name: "Asking businesses to connect",
    stop: "Stop its requests to connect",
    allow: "Let it ask businesses again",
    stopHint: "It can ask no new business to connect. Those it is connected to stay.",
    allowHint: "It can ask other businesses to connect. Only answers from now on count again.",
  },
};

const stopWords = (s: OpsContactStop) => `Stopped ${s.stopped_by === "system" ? "by itself" : `by ${actorLabel(s.stopped_by)}`} ${when(s.stopped_at)}: ${s.reason}`;

function Act({ tenant, what, stopped, onDone }: { tenant: string; what: OpsContactStop["what"]; stopped: boolean; onDone: () => void }) {
  const w = WHAT[what];
  const action = stopped ? "allow" : "stop";
  return (
    <Ask
      key={action}
      op={`ops.contact.${action}`}
      target={`${tenant}/${what}`}
      path={`/tenants/${tenant}/contact/${what}/${action}`}
      button={stopped ? w.allow : w.stop}
      hint={stopped ? w.allowHint : w.stopHint}
      label={stopped ? "Why (kept in its audit log)" : "Why (the owners are told, in these words)"}
      done={stopped ? "Allowed again. The owners are told." : "Stopped. The owners are told."}
      needs="trust"
      onDone={onDone}
    />
  );
}

/** Every business that is stopped now. */
export function ContactStops() {
  const { data, error, reload } = useLoad(() => opsGet<{ stops: OpsContactStop[] }>("/contact-stops"), []);
  const can = useCan();
  return (
    <>
      <h1>Unwanted contact</h1>
      <p className="hint">
        A business is stopped from sending offers when 5 people or more, and at least 1 in 20 of those who got one, blocked it within a week. It is stopped from
        asking businesses to connect when 5 or more, and at least half of those it asked in 30 days, said no. Staff can stop one on its page.
      </p>
      <ErrorBox error={error} />
      {data && data.stops.length === 0 && <div className="empty">No business is stopped.</div>}
      {data?.stops.map((s) => (
        <section key={s.tenant_id + s.what} className="card" aria-label={`${s.business}: ${WHAT[s.what].name}`} data-testid="ops-contact-stop">
          <h2>{can("business.view") ? <Link to={`/ops/tenants/${s.tenant_id}`}>{s.business}</Link> : s.business}</h2>
          <p>
            <strong>{WHAT[s.what].name}.</strong> {stopWords(s)}
          </p>
          <Act tenant={s.tenant_id} what={s.what} stopped onDone={reload} />
        </section>
      ))}
    </>
  );
}

/** On a business's page: how its chats and links go, in counts. */
export function ContactCard({ tenant }: { tenant: string }) {
  const { data, error, reload } = useLoad(() => opsGet<OpsContact>(`/tenants/${tenant}/contact`), [tenant]);
  if (!data) return error ? <ErrorBox error={error} /> : null;
  const { chats: c, links: l } = data;
  const stop = (what: OpsContactStop["what"]) => data.stops.find((s) => s.what === what);
  const [offers, asks] = [stop("offers"), stop("links")];
  return (
    <section className="card" aria-label="Customer chats and links" data-testid="ops-contact">
      <h2>Customer chats and links</h2>
      <p className="hint">Counts only: nobody at Taskiem reads the chats.</p>
      <dl className="kv">
        <dt>Customers who chat in the app</dt>
        <dd>
          {c.customers}
          {c.blocked > 0 && `, ${c.blocked} blocked it`}
          {c.blocked_by_it > 0 && `, ${c.blocked_by_it} blocked by it`}
        </dd>
        <dt>Offers, 30 days</dt>
        <dd>
          {c.offers === 0 ? "None" : `${c.offers} to ${many(c.offered_to, "person", "people")}`}
          {c.blocked_after > 0 && `, ${c.blocked_after} blocked it within a week of one`}. {many(c.offers_yes, "customer agrees", "customers agree")} to offers now.
        </dd>
        <dt>Connected businesses</dt>
        <dd>
          {l.active}. Asked {l.asked} in 30 days{l.refused > 0 && `, ${l.refused} said no`}.
        </dd>
      </dl>
      {offers && <p className="notice">Offers to customers. {stopWords(offers)}</p>}
      {asks && <p className="notice">Asking businesses to connect. {stopWords(asks)}</p>}
      <Act tenant={tenant} what="offers" stopped={!!offers} onDone={reload} />
      <Act tenant={tenant} what="links" stopped={!!asks} onDone={reload} />
    </section>
  );
}
