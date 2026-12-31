// The daily check of Taskiem's records against iswallet and Paystack
// (docs/operator-console.md#records). It says what one has and the other
// does not; nothing here changes a record.

import { Link } from "react-router-dom";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { ErrorBox, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet, withStepUp, type OpsRecordsDay, type OpsRecordsWrong } from "./client";
import { company, dayName, dayState, dayWords, differenceWords, failWords, nextWords } from "./records";
import { when } from "./work";

type All = { days: OpsRecordsDay[]; wrong: OpsRecordsWrong[]; iswallet: boolean; paystack: boolean };

const BADGE = { agrees: ["completed", "Agrees"], differs: ["failed", "Differs"], failed: ["failed", "Not checked"], waiting: ["waiting", "Checking"] } as const;

export function Records() {
  const { data, error, reload } = useLoad(() => opsGet<All>("/records"), []);
  const on = !!data && (data.iswallet || data.paystack || data.days.length > 0);
  return (
    <>
      <h1>Records check</h1>
      <p className="hint">Each morning Taskiem compares the day before with what iswallet has for every wallet, and with what Paystack took for plans. A day that still differs two hours later raises a money alarm.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && !on && <div className="empty">This Taskiem uses neither iswallet nor Paystack, so there is nothing to compare.</div>}
      {data && on && (
        <>
          <Wrong list={data.wrong} onDone={reload} />
          <Days days={data.days} />
        </>
      )}
    </>
  );
}

function Wrong({ list, onDone }: { list: OpsRecordsWrong[]; onDone: () => void }) {
  if (list.length === 0) return <div className="empty">Nothing in the last 30 days differs.</div>;
  return (
    <section aria-label="To look into">
      <h2>To look into</h2>
      {list.map((x) => (
        <One key={`${x.day}/${x.source}/${x.tenant_id}`} x={x} onDone={onDone} />
      ))}
    </section>
  );
}

function One({ x, onDone }: { x: OpsRecordsWrong; onDone: () => void }) {
  const can = useCan();
  const act = useAction();
  const whose =
    x.source === "paystack" ? (
      "Plans paid through Paystack"
    ) : x.tenant_name ? (
      <Link to={`/ops/tenants/${x.tenant_id}/wallet`}>{x.tenant_name}</Link>
    ) : can("person.view") && x.person ? (
      <Link to={`/ops/accounts/${x.person}`}>A person’s own wallet</Link>
    ) : (
      "A person’s own wallet"
    );
  const again = () =>
    act.run(async () => {
      const target = [x.day, x.source, x.tenant_id].filter(Boolean).join("/");
      const out = await withStepUp<{ state: string }>("ops.records.check", target, "/records/check", { day: x.day, source: x.source, tenant_id: x.tenant_id });
      toast(out.state === "agrees" ? "It agrees now." : out.state === "failed" ? "It could not be looked at." : "It still differs.");
      onDone();
    }, false);
  return (
    <section className="card" aria-label={`${x.tenant_name ?? company(x.source)}, ${dayName(x.day)}`} data-testid="ops-records-wrong">
      <h3>
        {whose}, {dayName(x.day)}
      </h3>
      {x.state === "failed" ? (
        <p>{failWords(x)}</p>
      ) : (
        <ul style={{ listStyle: "none", padding: 0 }}>
          {x.found.map((d, i) => (
            <li key={i}>
              {differenceWords(d, x.source)}{" "}
              <span className="hint">
                {when(d.at)}
                {d.ref && `, reference ${d.ref}`}
              </span>
              {d.tenant && (
                <>
                  {" "}
                  <Link to={`/ops/tenants/${d.tenant}`}>Its business</Link>
                </>
              )}
            </li>
          ))}
        </ul>
      )}
      <p>{nextWords(x)}</p>
      <ErrorBox error={act.error} />
      <div className="row" style={{ alignItems: "center" }}>
        <button type="button" disabled={act.busy} onClick={() => void again()}>
          {act.busy ? "Looking…" : "Look again with passkey"}
        </button>
        {x.checked_at && <span className="hint">Looked at {when(x.checked_at)}.</span>}
      </div>
    </section>
  );
}

function Days({ days }: { days: OpsRecordsDay[] }) {
  return (
    <section aria-label="The last 14 days">
      <h2>The last 14 days</h2>
      {days.length === 0 ? (
        <div className="empty">No day was checked yet. Yesterday is looked at from 4 in the morning, Lagos time.</div>
      ) : (
        <table className="cards" aria-label="Days checked">
          <thead>
            <tr>
              <th>Day</th>
              <th>How it stands</th>
              <th>In</th>
              <th>Out</th>
            </tr>
          </thead>
          <tbody>
            {days.map((d) => {
              const [cls, word] = BADGE[dayState(d)];
              return (
                <tr key={d.day + d.source}>
                  <td className="primary">
                    {dayName(d.day)} <span className="hint">{company(d.source)}</span>
                  </td>
                  <td data-label="How it stands">
                    <span className={`badge ${cls}`}>{word}</span> {dayState(d) !== "waiting" && dayWords(d)}
                  </td>
                  <td data-label="In">
                    {d.looked === d.failed ? "–" : <Sides their={d.their_in_kobo} our={d.our_in_kobo} by={company(d.source)} />}
                  </td>
                  <td data-label="Out">{d.source === "paystack" || d.looked === d.failed ? "–" : <Sides their={d.their_out_kobo} our={d.our_out_kobo} by={company(d.source)} />}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
      <p className="hint">In and out are what each side has on the day itself. A payment one side has a minute before midnight and the other a minute after can make them differ a little while everything agrees.</p>
    </section>
  );
}

function Sides({ their, our, by }: { their: number; our: number; by: string }) {
  if (their === our) return <>{naira(our)}</>;
  return (
    <>
      {by} {naira(their)}
      <br />
      Taskiem {naira(our)}
    </>
  );
}
