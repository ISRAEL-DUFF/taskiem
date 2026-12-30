// The waiting list, and what people wrote from Taskiem's website
// (docs/operator-console.md#waiting-list-and-messages): read, answer, and say
// that it was followed up.

import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { ErrorBox } from "../ui";
import { opsGet, type OpsWebsiteRow } from "./client";
import { reachLink } from "./partners";
import { Ask } from "./Remind";
import { when } from "./work";

type Answer = { missing: "" | "site" | "table"; rows: OpsWebsiteRow[]; next: string };
type List = "waiting-list" | "messages";

const STATES = [
  { value: "open", label: "To follow up" },
  { value: "done", label: "Followed up" },
  { value: "all", label: "All" },
];

const LISTS: Record<List, { title: string; about: string; none: string; table: string }> = {
  "waiting-list": { title: "Waiting list", about: "Who joined the waiting list on Taskiem’s website, the newest first.", none: "Nobody waits to be followed up.", table: "waiting_list" },
  messages: { title: "Website messages", about: "What people wrote to Taskiem from its website, the newest first.", none: "No message waits to be followed up.", table: "website_messages" },
};

export function WebsiteList({ list }: { list: List }) {
  const l = LISTS[list];
  const [params, setParams] = useSearchParams();
  const state = STATES.find((s) => s.value === params.get("state"))?.value ?? "open";
  const [got, setGot] = useState<Answer | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const turn = useRef(0);
  const load = useCallback(
    async (cursor: string) => {
      const mine = ++turn.current;
      setBusy(true);
      setError("");
      try {
        const a = await opsGet<Answer>(`/website/${list}?state=${state}${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`);
        if (mine === turn.current) setGot((was) => (cursor && was ? { ...a, rows: [...was.rows, ...a.rows] } : a));
      } catch (e) {
        if (mine === turn.current) setError(e instanceof Error ? e.message : String(e));
      } finally {
        if (mine === turn.current) setBusy(false);
      }
    },
    [list, state],
  );
  useEffect(() => {
    setGot(null);
    void load("");
  }, [load]);
  return (
    <>
      <h1>{l.title}</h1>
      <p className="hint">{l.about}</p>
      {!got?.missing && (
        <div className="ops-chips" role="group" aria-label="Show">
          {STATES.map((s) => (
            <button key={s.value} type="button" aria-pressed={state === s.value} className={state === s.value ? "primary" : ""} onClick={() => setParams(s.value === "open" ? {} : { state: s.value }, { replace: true })}>
              {s.label}
            </button>
          ))}
        </div>
      )}
      <ErrorBox error={error} />
      {!got && !error && <div className="empty">Loading…</div>}
      {got?.missing && <NotYet missing={got.missing} table={l.table} />}
      {got && !got.missing && got.rows.length === 0 && <div className="empty">{got.next ? "None among the newest 500." : state === "open" ? l.none : "None."}</div>}
      {got?.rows.map((r) => <Row key={r.id} list={list} r={r} onDone={() => void load("")} />)}
      {got?.next && (
        <p>
          <button type="button" disabled={busy} onClick={() => void load(got.next)}>
            Show older ones
          </button>
        </p>
      )}
    </>
  );
}

function NotYet({ missing, table }: { missing: "site" | "table"; table: string }) {
  return (
    <div className="card">
      <h2>Not set up yet</h2>
      {missing === "site" ? (
        <p>
          The website’s forms belong to Taskiem’s own business. Taskiem knows which business that is once it has proved the website: on that business’s Storefront page, under “On your website”, add Taskiem’s website and check it.
        </p>
      ) : (
        <p>
          Taskiem’s own business has no table called <code>{table}</code>. The website’s form fills it: make the table in that business’s Tables page, with the form that writes to it.
        </p>
      )}
    </div>
  );
}

function Row({ list, r, onDone }: { list: List; r: OpsWebsiteRow; onDone: () => void }) {
  const name = r.said.find((s) => s.column === "name")?.value || r.said[0]?.value || `Number ${r.id}`;
  return (
    <section className="card" aria-label={`${name}, number ${r.id}`} data-testid="ops-website-row">
      <h2>{name}</h2>
      {r.at && <p className="hint">{when(r.at)}</p>}
      <dl className="kv" style={{ marginBottom: 14 }}>
        {r.said
          .filter((s) => s.column !== "name")
          .map((s) => {
            const link = reachLink(s.column, s.value);
            return (
              <div key={s.column}>
                <dt>{s.title}</dt>
                <dd style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
                  {s.value}
                  {link && (
                    <>
                      {" "}
                      <a href={link.href} target="_blank" rel="noreferrer">
                        {link.text}
                      </a>
                    </>
                  )}
                </dd>
              </div>
            );
          })}
      </dl>
      {r.done ? (
        <>
          <p>
            <span className="badge sf-status ok">Followed up</span> {when(r.done.at)}, by {r.done.by.replace(/^operator:/, "")}: {r.done.note}
          </p>
          <Ask op="ops.website.undo" target={`${list}/${r.id}`} path={`/website/${list}/${r.id}/undo`} needs="website" button="Not followed up" label="Why" hint="It goes back to those to follow up." done="It is to follow up again." onDone={onDone} />
        </>
      ) : (
        <Ask
          op="ops.website.done"
          target={`${list}/${r.id}`}
          path={`/website/${list}/${r.id}/done`}
          needs="website"
          button="Followed up"
          label="What you did"
          hint="Say how they were answered, for whoever looks next. No phone number or address: this is kept in the record for good."
          done="Marked as followed up."
          onDone={onDone}
        />
      )}
    </section>
  );
}
