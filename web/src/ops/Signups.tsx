// Sign-ups, and why one did not work (docs/operator-console.md#sign-ups);
// and a school, for the staff who help it (#a-school). What was typed never
// goes in the address.

import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { ErrorBox, useAction, useLoad } from "../ui";
import { viaName } from "./account";
import { many } from "./business";
import { opsGet, opsPost, type OpsSchool, type OpsSignupCode, type OpsSignupCount, type OpsSignupTry } from "./client";
import { SignupStops } from "./SignupStops";
import { accountFault, closeWords, schoolSteps, signupCodeWords, signupOutcome, signupWay, signupWays } from "./signups";
import { when } from "./work";

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

export function Signups() {
  const { data, error } = useLoad(() => opsGet<{ signups: OpsSignupCount[] }>("/signups"), []);
  const [who, setWho] = useState("");
  const [found, setFound] = useState<{ tries: OpsSignupTry[]; codes: OpsSignupCode[] } | null>(null);
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setFound(null);
    void act.run(async () => setFound(await opsPost("/signups/find", { who: who.trim() })), false);
  };
  const ways = data && signupWays(data.signups);
  return (
    <>
      <h1>Sign-ups</h1>
      <p className="hint">Why could someone not sign up? Type the whole number or email they used. Every search is recorded with your name.</p>
      <form className="toolbar" role="search" onSubmit={submit}>
        <input aria-label="Phone number or email" type="search" autoComplete="off" placeholder="0803 123 4567" value={who} onChange={(e) => setWho(e.target.value)} />
        <button type="submit" disabled={act.busy || !who.trim()}>
          Search
        </button>
      </form>
      <ErrorBox error={act.error} />
      <div className="sr-only" role="status">
        {found && (found.tries.length || found.codes.length ? "Found" : "Nothing found")}
      </div>
      {found && (
        <Section title="What came of it">
          {found.tries.length === 0 && found.codes.length === 0 ? (
            <p>
              Nothing in 30 days with that number or email. They may have typed it wrongly, so look for how they may have. If they have an account, <Link to="/ops/accounts">find the person</Link>.
            </p>
          ) : (
            <ul className="ops-bills" data-testid="ops-signup">
              {found.tries.map((t) => (
                <li key={t.way + t.outcome + t.last_at}>
                  <span>
                    {signupWay(t.way)}: {signupOutcome(t.outcome).replace(/^[A-Z]/, (c) => c.toLowerCase())}
                  </span>
                  <span className="hint">
                    {when(t.last_at)}
                    {t.tries > 1 && `, ${t.tries} times that day`}
                  </span>
                </li>
              ))}
              {found.codes.map((c) => (
                <li key={c.at}>
                  <span>
                    A code by {viaName(c.via)}: {signupCodeWords(c)}
                  </span>
                  <span className="hint">{when(c.at)}</span>
                </li>
              ))}
            </ul>
          )}
        </Section>
      )}
      <h2>By each way in</h2>
      <ErrorBox error={error} />
      {ways?.length === 0 && <div className="empty">Nobody in 30 days.</div>}
      {ways && ways.length > 0 && (
        <table className="cards" aria-label="Sign-ups by each way in">
          <thead>
            <tr>
              <th>Way in</th>
              <th>Signed up, 7 days</th>
              <th>Signed up, 30 days</th>
              <th>Did not, 30 days</th>
            </tr>
          </thead>
          <tbody>
            {ways.map((w) => (
              <tr key={w.way}>
                <td className="primary">{signupWay(w.way)}</td>
                <td data-label="Signed up, 7 days">{w.week}</td>
                <td data-label="Signed up, 30 days">
                  {w.month}
                  {w.begun > 0 && ` of ${w.begun} begun`}
                </td>
                <td data-label="Did not, 30 days">
                  {w.not.length === 0 ? (
                    "None"
                  ) : (
                    <ul className="plain-list">
                      {w.not.map((x) => (
                        <li key={x.outcome}>
                          {signupOutcome(x.outcome)}: {x.month}
                        </li>
                      ))}
                    </ul>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <p className="hint">Tries, not people: one person who tries twice counts twice.</p>
      <SignupStops />
    </>
  );
}

const ACCOUNT: Record<string, string> = { issued: "have one", issuing: "being made", failed: "failed", unknown: "may or may not have been made" };

export function School() {
  const { id = "" } = useParams();
  const { data, error } = useLoad(() => opsGet<{ tenant: { id: string; name: string }; school: OpsSchool }>(`/tenants/${id}/school`), [id]);
  if (!data) return <>{error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}</>;
  const { tenant, school: x } = data;
  const steps = schoolSteps(x.setup);
  const missing = steps.filter((s) => !s.done && !s.extra).length;
  return (
    <>
      <p className="crumbs">
        <Link to={`/ops/tenants/${tenant.id}`}>{tenant.name}</Link>
      </p>
      <h1>School</h1>
      <p className="hint">No pupil, parent, score or amount is shown.</p>
      <div className="ops-cards">
        <Section title="Set-up">
          <p>{missing ? `${many(missing, "thing")} missing before the term runs.` : "Nothing is missing for the term."}</p>
          <ul className="ops-bills" data-testid="ops-school-setup">
            {steps.map((s) => (
              <li key={s.words}>
                <span>
                  <strong>{s.done ? "Done" : s.extra ? "If wanted" : "Missing"}</strong>: {s.words}
                </span>
              </li>
            ))}
          </ul>
          <p className="hint">The school does these itself, in Schools.</p>
        </Section>
        <Section title="Pupils’ account numbers">
          {x.accounts.length === 0 ? (
            <p className="hint">None asked for.</p>
          ) : (
            <ul className="ops-bills">
              {x.accounts.map((a, i) => (
                <li key={i}>
                  <span>
                    {a.count} {ACCOUNT[a.status] ?? a.status}
                    {a.retry && ", and is tried again by itself"}
                  </span>
                  <span className="hint">
                    {(a.status === "failed" || a.status === "unknown") && `${accountFault(a.fault)} `}
                    Last {when(a.last_at)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </Section>
        <Section title="School payments">
          <dl className="kv">
            <dt>Last close</dt>
            <dd>{closeWords(x.close)}</dd>
            <dt>Not placed</dt>
            <dd>{x.close ? (x.close.unmatched ? `${many(x.close.unmatched, "payment")} on no invoice at that close` : "None at that close") : "Not known yet"}</dd>
            <dt>Parents who say they paid</dt>
            <dd>{x.claims.count ? `${x.claims.count} not found yet, the oldest ${when(x.claims.oldest ?? "")}` : "None waiting"}</dd>
            <dt>Waiting for a second person</dt>
            <dd>{x.pending.count ? `${x.pending.count}, the oldest ${when(x.pending.oldest ?? "")}` : "None"}</dd>
          </dl>
        </Section>
      </div>
    </>
  );
}
