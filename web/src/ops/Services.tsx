// How the services that businesses connect answer, and the keys the server
// itself runs on (docs/operator-console.md#connected-services).

import { Link } from "react-router-dom";
import { ErrorBox, fmtTime, useLoad } from "../ui";
import { opsGet, type OpsPlatformKey, type OpsService } from "./client";
import { keyBadge, keyWords, serviceBadge, servicesSummary, serviceWords } from "./stuck";

const RUNBOOK = "https://github.com/israel-duff/taskiem/blob/main/docs/runbooks/stuck-work.md#connected-services";
const count = (n: number) => n.toLocaleString("en-NG");

export function Services() {
  const { data, error } = useLoad(() => opsGet<{ services: OpsService[]; keys: OpsPlatformKey[] }>("/health/services"), []);
  const trouble = data?.services.filter((s) => s.state === "failing" || s.state === "look") ?? [];
  return (
    <>
      <h1>Connected services</h1>
      <p className="hint">
        The services businesses connect to Taskiem, such as Paystack or Gmail, and whether they answer. Counts across every business, never whose. <a href={RUNBOOK}>What to do</a>. One that does harm can be <Link to="/ops/switches">switched off for everyone</Link>.
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <p role="status" data-testid="ops-services-summary">
            <strong>{servicesSummary(data.services, data.keys)}</strong>
          </p>
          {trouble.length > 0 && (
            <section aria-labelledby="ops-services-trouble">
              <h2 id="ops-services-trouble">To look at</h2>
              {trouble.map((s) => (
                <article key={s.connector} className="card" data-testid="ops-service-trouble">
                  <h3>
                    {s.name} <Badge {...serviceBadge(s)} />
                  </h3>
                  <p>{serviceWords(s)}</p>
                  <p className="hint">Last answered: {s.last_ok_at ? fmtTime(s.last_ok_at) : "not in the last week"}</p>
                </article>
              ))}
            </section>
          )}
          <section aria-labelledby="ops-services-keys">
            <h2 id="ops-services-keys">What the server runs on</h2>
            <p className="hint">Our own keys and models. Their values are never shown.</p>
            {data.keys.length === 0 && <div className="empty">None has been checked yet.</div>}
            {data.keys.map((k) => (
              <article key={k.key} className="card" data-testid="ops-server-key">
                <h3>
                  {k.label} <Badge {...keyBadge(k)} />
                </h3>
                <p>{keyWords(k)}</p>
                {k.note && <p className="hint">In use: {k.note}</p>}
                {k.error && (
                  <p className="hint" style={{ overflowWrap: "anywhere" }}>
                    What it answered: {k.error}
                  </p>
                )}
              </article>
            ))}
          </section>
          <section aria-labelledby="ops-services-all">
            <h2 id="ops-services-all">Every service, in the last day</h2>
            <p className="hint">Refused: it answered no, to what was asked or to the business’s key. No answer: it did not answer, or answered that it could not.</p>
            {data.services.length === 0 && <div className="empty">None was called in the last week.</div>}
            {data.services.length > 0 && (
              <table className="cards" aria-label="Every service">
                <thead>
                  <tr>
                    <th>Service</th>
                    <th>Now</th>
                    <th>Answered</th>
                    <th>Refused</th>
                    <th>No answer</th>
                    <th>Last answered</th>
                  </tr>
                </thead>
                <tbody>
                  {data.services.map((s) => (
                    <tr key={s.connector}>
                      <td className="primary">{s.name}</td>
                      <td data-label="Now">
                        <Badge {...serviceBadge(s)} />
                      </td>
                      <td data-label="Answered">{count(s.day_ok)}</td>
                      <td data-label="Refused">{count(s.day_refused)}</td>
                      <td data-label="No answer">{count(s.day_failed)}</td>
                      <td data-label="Last answered">{s.last_ok_at ? fmtTime(s.last_ok_at) : "Not in the last week"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </section>
        </>
      )}
    </>
  );
}

const Badge = ({ text, tone }: { text: string; tone: string }) => <span className={`badge sf-status ${tone}`}>{text}</span>;
