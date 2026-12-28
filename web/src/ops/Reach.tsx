// A business's messages that were not sent, its own addresses and its forms
// (docs/operator-console.md#messages-and-addresses). Who a message was to
// and what it said are never shown.

import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError } from "../api";
import { ErrorBox, useAction, useLoad } from "../ui";
import { many } from "./business";
import { opsGet, type OpsOwnDomain, type OpsDomainCheck, type OpsFormState, type OpsReach, type OpsUnsentKind } from "./client";
import { BusinessLink } from "./Orders";
import { MESSAGE } from "./orders";
import { Ask } from "./Remind";
import { domainWords, formIn, formWords, messageWords, sendFault, way } from "./reach";
import { when } from "./work";

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

function Failures({ title, list }: { title: string; list: OpsUnsentKind[] }) {
  if (list.length === 0) return null;
  return (
    <>
      <h3>{title}</h3>
      <ul>
        {list.map((k, i) => (
          <li key={i}>
            {way(k.channel)}: {many(k.count, "message")}, last {when(k.last_at)}
            <div className="hint">{sendFault(k.fault, k.channel)}</div>
          </li>
        ))}
      </ul>
    </>
  );
}

/** One of the page's own domains: look its records up, serve it, release it. */
function OwnDomain({ d, tenant, onDone }: { d: OpsOwnDomain; tenant: string; onDone: () => void }) {
  const [seen, setSeen] = useState<OpsDomainCheck | null>(null);
  const act = useAction();
  const path = `/tenants/${tenant}/domains/${d.id}`;
  const done = () => {
    setSeen(null);
    onDone();
  };
  return (
    <li>
      {d.host}
      {d.primary && <span className="hint"> (the main one)</span>}
      <div className="hint">{domainWords(d)}</div>
      <p>
        <button type="button" disabled={act.busy} onClick={() => void act.run(async () => setSeen(await opsGet<OpsDomainCheck>(`${path}/check`)), false)}>
          {act.busy ? "Looking…" : `Check ${d.host} now`}
        </button>
      </p>
      <ErrorBox error={act.error} />
      {seen && (
        <div role="status">
          <ul>
            {seen.checks.map((c, i) => (
              <li key={i}>
                <strong>{c.ok ? "Fine" : "To fix"}</strong>: {c.says}
              </li>
            ))}
          </ul>
          {seen.proven && !d.verified_at && (
            <Ask
              op="ops.domain.verify"
              target={d.id}
              path={`${path}/verify`}
              button={`Show the page on ${d.host}`}
              hint="Their record is there, so the page can show on it, as if they pressed Check now themselves."
              done={`The page shows on ${d.host}, in a minute at most.`}
              onDone={done}
            />
          )}
          {!seen.proven && !seen.unsure && d.verified_at && (
            <Ask
              op="ops.domain.release"
              target={d.id}
              path={`${path}/release`}
              button={`Release ${d.host}`}
              hint="Their record is gone, so the domain may be someone else’s now. The page stops showing on it at once, the business is told, and whoever has the domain can use it. It keeps its Taskiem address."
              done={`${d.host} is released.`}
              onDone={done}
            />
          )}
        </div>
      )}
    </li>
  );
}

function FormRow({ f, tenant, onDone }: { f: OpsFormState; tenant: string; onDone: () => void }) {
  return (
    <li>
      <code>{f.public_id}</code> {formWords(f)}
      <span className="hint">
        , {many(f.answers, "answer")}
        {f.environment !== "prod" && `, ${f.environment}`}
      </span>
      {f.guarded_until && (
        <>
          <div className="hint">
            Under guard since {when(f.guarded_since ?? f.guarded_until)}, until {when(f.guarded_until)}: more than 500 answers came in an hour, so it asks everyone for a code sent to their phone.
          </div>
          <Ask
            op="ops.form.lift_guard"
            target={f.id}
            path={`/tenants/${tenant}/forms/${f.id}/lift-guard`}
            button="Lift the guard"
            hint="Only when the business says it is a busy day of real people. If too many answers come again, it goes back on by itself."
            done="The form no longer asks for a code."
            onDone={onDone}
          />
        </>
      )}
    </li>
  );
}

export function Reach() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => opsGet<{ tenant: { id: string; name: string }; reach: OpsReach }>(`/tenants/${id}/reach`), [id]);
  if (!data) return <>{error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}</>;
  const { tenant, reach: x } = data;
  const page = x.page_address;
  return (
    <>
      <p className="crumbs">
        <Link to={`/ops/tenants/${tenant.id}`}>{tenant.name}</Link>
      </p>
      <h1>Messages, addresses and forms</h1>
      <p className="hint">Who a message was to and what it said are not shown.</p>
      <div className="ops-cards">
        <Section title="Not sent in chat">
          {x.unsent.length === 0 ? (
            <p className="hint">Nothing in 7 days.</p>
          ) : (
            <ul data-testid="ops-unsent">
              {x.unsent.map((m) => (
                <li key={m.id}>
                  {messageWords(m)} <span className="hint">{m.to_customer ? "to someone outside the business" : "to someone in the business"}, given up {when(m.at)} after {many(m.attempts, "try", "tries")}</span>
                  <div className="hint">{sendFault(m.fault, m.channel)}</div>
                  <Ask
                    op="ops.message.retry"
                    target={m.id}
                    path={`/tenants/${tenant.id}/messages/${m.id}/retry`}
                    button="Send it again"
                    hint="It is written afresh when it goes. One that is no longer needed, such as an approval already given, is not sent."
                    done="It is on its way again."
                    onDone={reload}
                  />
                </li>
              ))}
            </ul>
          )}
          {x.unsent_total > x.unsent.length && <p className="hint">The newest {x.unsent.length} of {x.unsent_total}.</p>}
          <Failures title="Replies to customers, 30 days" list={x.replies} />
          {x.replies.length > 0 && <p className="hint">Whoever wrote one sends it again from the chat.</p>}
        </Section>
        <Section title="SMS and email to customers">
          {x.messages.length === 0 ? (
            <p className="hint">None in 30 days.</p>
          ) : (
            <ul>
              {x.messages.map((m) => (
                <li key={m.channel + m.status}>
                  {way(m.channel)}: {(MESSAGE[m.status] ?? m.status).replace(/^./, (c) => c.toLowerCase())}, {m.count}
                </li>
              ))}
            </ul>
          )}
          <Failures title="Why some were not sent" list={x.notes} />
          {x.notes.length > 0 && <p className="hint">Taskiem forgets the number and the words of one that is finished, so the business sends it again itself.</p>}
        </Section>
        <Section title="Its page’s addresses">
          {!page && x.domains.length === 0 && <p className="hint">It has no page.</p>}
          {page && (
            <p>
              <code>{page.slug}</code> <span className="hint">{page.status === "published" ? "its address on Taskiem" : page.status === "draft" ? `on Taskiem, for a page never published, last changed ${when(page.edited_at)}` : `on Taskiem, ${page.status}`}</span>
            </p>
          )}
          {page?.may_release && (
            <Ask
              op="ops.address.release"
              target={tenant.id}
              path={`/tenants/${tenant.id}/page-address/release`}
              button={`Release the address ${page.slug}`}
              hint="Nobody published this page, or changed it for 90 days. Someone else can take the address then. The draft is kept, at another address, and the business is told."
              done="The address is free."
              onDone={reload}
            />
          )}
          {x.domains.length > 0 && (
            <ul>
              {x.domains.map((d) => (
                <OwnDomain key={d.id} d={d} tenant={tenant.id} onDone={reload} />
              ))}
            </ul>
          )}
          {x.sites.length > 0 && (
            <>
              <h3>Websites its shop or forms show on</h3>
              <ul>
                {x.sites.map((d) => (
                  <li key={d.id}>
                    {d.host}
                    <div className="hint">{domainWords(d)}</div>
                  </li>
                ))}
              </ul>
            </>
          )}
        </Section>
        <Section title="Forms">
          {x.forms.length === 0 ? (
            <p className="hint">None.</p>
          ) : (
            <ul>
              {x.forms.map((f) => (
                <FormRow key={f.id} f={f} tenant={tenant.id} onDone={reload} />
              ))}
            </ul>
          )}
          {x.forms_total > x.forms.length && <p className="hint">{x.forms.length} of {x.forms_total}. Find any other by its address, in Find a form.</p>}
        </Section>
      </div>
    </>
  );
}

/** Whose form an address is. */
export function FindForm() {
  const [typed, setTyped] = useState("");
  const [found, setFound] = useState<{ tenant: { id: string; name: string }; form: OpsFormState } | null>(null);
  const act = useAction();
  const id = formIn(typed);
  const look = async () => {
    setFound(null);
    try {
      setFound(await opsGet(`/forms/${encodeURIComponent(id)}`));
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) throw new Error("No form has that address. Ask for the whole of it, as it is in their browser.", { cause: e });
      throw e;
    }
  };
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (id) void act.run(look, false);
  };
  return (
    <>
      <h1>Find a form</h1>
      <form className="card" role="search" onSubmit={submit}>
        <label className="field">
          <span>The form’s address</span>
          <input value={typed} onChange={(e) => setTyped(e.target.value)} maxLength={500} autoComplete="off" spellCheck={false} />
          <small className="hint">The link someone was sent, or the last part of it. Its questions and answers are not shown.</small>
        </label>
        <button className="primary" type="submit" disabled={act.busy || !id}>
          Find
        </button>
      </form>
      <ErrorBox error={act.error} />
      {found && (
        <section className="card" aria-label="The form" data-testid="ops-form">
          <h2>
            A form of <BusinessLink tenant={found.tenant} />
          </h2>
          <ul>
            <FormRow f={found.form} tenant={found.tenant.id} onDone={() => void act.run(look, false)} />
          </ul>
          <p>
            <Link to={`/ops/tenants/${found.tenant.id}/reach`}>Its messages, addresses and forms</Link>
          </p>
        </section>
      )}
    </>
  );
}
