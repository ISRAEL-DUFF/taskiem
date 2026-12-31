// Work that waits and should not (docs/operator-console.md#stuck-work):
// orders and forms on their way in, copies between businesses, files to
// delete, webhooks, data tables and businesses' own keys.

import { Link } from "react-router-dom";
import { ErrorBox, fmtTime, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, type OpsStuckBusiness, type OpsStuckKind } from "./client";
import { sentence } from "./jobs";
import { Ask } from "./Remind";
import { stuckAbout, stuckSummary, waitingKinds, whatWaits } from "./stuck";
import { faultWords, service } from "./work";

const RUNBOOK = "https://github.com/israel-duff/taskiem/blob/main/docs/runbooks/stuck-work.md";

export function Stuck() {
  const { data, error, reload } = useLoad(() => opsGet<{ kinds: OpsStuckKind[] }>("/health/stuck"), []);
  const kinds = data?.kinds ?? [];
  const clear = kinds.filter((k) => k.count === 0);
  return (
    <>
      <h1>Stuck work</h1>
      <p className="hint">
        What Taskiem should have done by now for a business, and has not. It is tried again by itself. <a href={RUNBOOK}>What to do</a>
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <p role="status" data-testid="ops-stuck-summary">
            <strong>{stuckSummary(kinds)}</strong>
          </p>
          {waitingKinds(kinds).map((k) => (
            <Kind key={k.kind} k={k} onDone={reload} />
          ))}
          {clear.length > 0 && (
            <section aria-labelledby="ops-stuck-clear">
              <h2 id="ops-stuck-clear">Nothing waits</h2>
              <ul>
                {clear.map((k) => (
                  <li key={k.kind}>{sentence(k.more)}</li>
                ))}
              </ul>
            </section>
          )}
        </>
      )}
    </>
  );
}

function Kind({ k, onDone }: { k: OpsStuckKind; onDone: () => void }) {
  return (
    <section aria-labelledby={`ops-stuck-${k.kind}`} data-testid={`ops-stuck-${k.kind}`}>
      <h2 id={`ops-stuck-${k.kind}`}>
        {many(k.count, k.one, k.more)} <span className={`badge sf-status ${k.alarm === "none" ? "warn" : "danger"}`}>{k.alarm === "none" ? "To look at" : "Alarm"}</span>
      </h2>
      <p className="hint">{stuckAbout(k.kind)}</p>
      {k.list.map((b) => (
        <Business key={b.tenant_id} k={k} b={b} onDone={onDone} />
      ))}
      {k.businesses > k.list.length && <p className="hint">And {many(k.businesses - k.list.length, "more business", "more businesses")}. Those that have waited longest are shown.</p>}
    </section>
  );
}

function Business({ k, b, onDone }: { k: OpsStuckKind; b: OpsStuckBusiness; onDone: () => void }) {
  const can = useCan();
  const own = b.business === null;
  const what = b.services.map((s) => whatWaits(k.kind, s) ?? service(s));
  return (
    <article className="card" data-testid="ops-stuck-business">
      <h3>{own ? "Someone’s own space" : can("business.view") ? <Link to={`/ops/tenants/${b.tenant_id}`}>{b.business}</Link> : b.business}</h3>
      <dl className="kv" style={{ marginBottom: 12 }}>
        <dt>How many</dt>
        <dd>{b.count.toLocaleString("en-NG")}</dd>
        <dt>{k.kind === "unread" ? "First sent" : "Since"}</dt>
        <dd>{b.oldest_at ? fmtTime(b.oldest_at) : "Not known"}</dd>
        {what.length > 0 && (
          <>
            <dt>What</dt>
            <dd>{sentence(what.join(", "))}</dd>
          </>
        )}
        {b.fault && (
          <>
            <dt>Why</dt>
            <dd>{sentence(faultWords(b.fault))}</dd>
          </>
        )}
      </dl>
      {k.again && (
        <Ask
          op="ops.stuck.again"
          target={`${k.kind}/${b.tenant_id}`}
          path={`/health/stuck/${k.kind}/${b.tenant_id}/again`}
          button="Try again now"
          hint="It is done as it would be by itself later. Nothing in it is changed. Look here again in a few minutes."
          done="Tried again. Look again in a few minutes."
          needs="health.manage"
          onDone={onDone}
        />
      )}
    </article>
  );
}
