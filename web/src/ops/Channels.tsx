// The services that carry messages (docs/operator-console.md#message-channels):
// whether each answers and takes what Taskiem sends, and businesses' own
// WhatsApp numbers, one of which can be switched off.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { actorLabel } from "../lib/ops";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { channelBadge, channelsToLookAt, channelSummary, channelWords, money, numberState, qualityWords } from "./channels";
import { opsGet, type OpsChannel, type OpsWANumber } from "./client";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

const RUNBOOK = "https://github.com/israel-duff/taskiem/blob/main/docs/runbooks/message-channels.md";

export function Channels() {
  const { data, error, reload } = useLoad(() => opsGet<{ channels: OpsChannel[] }>("/health/channels"), []);
  const trouble = data ? channelsToLookAt(data.channels) : [];
  return (
    <>
      <h1>Message channels</h1>
      <p className="hint">
        The services that carry Taskiem’s messages and sign-in codes. Each is checked every two minutes, and real messages say whether they go through. <a href={RUNBOOK}>What to do</a>
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <p role="status" data-testid="ops-channels-summary">
            <strong>{channelSummary(data.channels)}</strong>
          </p>
          {trouble.length > 0 && (
            <section aria-labelledby="ops-channels-trouble">
              <h2 id="ops-channels-trouble">To look at</h2>
              {trouble.map((c) => (
                <Trouble key={c.channel} c={c} onDone={reload} />
              ))}
            </section>
          )}
          {data.channels.length > 0 && <All list={data.channels} />}
        </>
      )}
      <Numbers />
    </>
  );
}

function Badge({ b }: { b: { text: string; tone: string } }) {
  return <span className={`badge sf-status ${b.tone}`}>{b.text}</span>;
}

function Trouble({ c, onDone }: { c: OpsChannel; onDone: () => void }) {
  return (
    <article className="card" data-testid="ops-channel-trouble">
      <h3>
        {c.label} <Badge b={channelBadge(c)} />
      </h3>
      <p>{channelWords(c)}</p>
      {c.error && (
        <p className="hint" style={{ overflowWrap: "anywhere" }}>
          What it answered: {c.error}
        </p>
      )}
      {c.channel === "whatsapp" && c.note?.includes("template") && (
        <p>
          <Link to="/ops/templates">Open Message templates</Link>
        </p>
      )}
      {c.state === "gone" && (
        <Ask
          op="ops.channel.off"
          target={c.channel}
          path={`/health/channels/${c.channel}/off`}
          button="It was taken off on purpose"
          hint="It raises no alarm until it is set up on the server again, and is then watched again by itself. This does not change the server."
          label="Why"
          done="Marked as taken off."
          needs="health.manage"
          onDone={onDone}
        />
      )}
    </article>
  );
}

function All({ list }: { list: OpsChannel[] }) {
  return (
    <section aria-labelledby="ops-channels-all">
      <h2 id="ops-channels-all">Every channel</h2>
      <table className="cards" aria-label="Every channel">
        <thead>
          <tr>
            <th>Channel</th>
            <th>Now</th>
            <th>Last answered</th>
            <th>Last message sent</th>
            <th>Last message in</th>
            <th>Money left</th>
          </tr>
        </thead>
        <tbody>
          {list.map((c) => (
            <tr key={c.channel}>
              <td className="primary">
                {c.label}
                {c.state === "off" && c.off_why && (
                  <div className="hint">
                    {c.off_why} ({actorLabel(c.off_by ?? "")}, {fmtTime(c.off_at)})
                  </div>
                )}
              </td>
              <td data-label="Now">
                <Badge b={channelBadge(c)} />
              </td>
              <td data-label="Last answered">{c.ok_at ? fmtTime(c.ok_at) : "None seen"}</td>
              <td data-label="Last message sent">{c.sent_at ? fmtTime(c.sent_at) : "None seen"}</td>
              <td data-label="Last message in">{c.came_at ? fmtTime(c.came_at) : "None seen"}</td>
              <td data-label="Money left">{money(c) || (c.channel.startsWith("sms_") ? "Does not say" : "Not prepaid")}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function Numbers() {
  const { data, error, reload } = useLoad(() => opsGet<{ numbers: OpsWANumber[] }>("/health/numbers"), []);
  const [told, setTold] = useState("");
  return (
    <section aria-labelledby="ops-wa-numbers">
      <h2 id="ops-wa-numbers">Businesses’ own WhatsApp numbers</h2>
      <p className="hint">Numbers that businesses connected themselves, asked about every hour. One switched off sends nothing, and its business’s messages go from Taskiem’s number.</p>
      <ErrorBox error={error} />
      {told && (
        <div className="notice" role="status">
          {told}
        </div>
      )}
      {!data && !error && <div className="empty">Loading…</div>}
      {data && data.numbers.length === 0 && <div className="empty">No business has connected a number of its own.</div>}
      {data?.numbers.map((n) => (
        <OwnNumber
          key={n.tenant_id}
          n={n}
          onDone={(said) => {
            setTold(said ?? "");
            reload();
          }}
        />
      ))}
    </section>
  );
}

function OwnNumber({ n, onDone }: { n: OpsWANumber; onDone: (said?: string) => void }) {
  const can = useCan();
  const name = can("business.view") ? <Link to={`/ops/tenants/${n.tenant_id}`}>{n.business}</Link> : n.business;
  return (
    <article className="card" data-testid="ops-wa-number">
      <h3>
        {name} <Badge b={numberState(n)} />
      </h3>
      <dl className="kv">
        <dt>Number</dt>
        <dd>
          {n.number}
          {!n.connected_at && <div className="hint">The business has disconnected it.</div>}
        </dd>
        {n.connected_at && (
          <>
            <dt>Quality at Meta</dt>
            <dd>{qualityWords(n.quality)}</dd>
            <dt>Templates approved</dt>
            <dd>{n.templates > 0 ? `${n.approved} of ${n.templates}` : "None submitted"}</dd>
            <dt>Templates sent this month</dt>
            <dd>{n.sent.toLocaleString("en-NG")}</dd>
            <dt>Last answered</dt>
            <dd>{n.ok_at ? fmtTime(n.ok_at) : "None seen"}</dd>
          </>
        )}
      </dl>
      {n.error && !n.stopped_at && (
        <p className="hint" style={{ overflowWrap: "anywhere" }}>
          What Meta answered: {n.error}
        </p>
      )}
      {n.error != null && !n.stopped_at && <p>The business connects it again in its Channels page, or puts it right in WhatsApp Manager.</p>}
      {n.stopped_at ? (
        <>
          <p>
            Switched off {when(n.stopped_at)}
            {n.stop_reason && `, by ${actorLabel(n.stopped_by ?? "")}: ${n.stop_reason}`}
          </p>
          <Start n={n} onDone={onDone} />
        </>
      ) : (
        <Ask
          op="ops.whatsapp.stop"
          target={n.tenant_id}
          path={`/health/numbers/${n.tenant_id}/stop`}
          button="Switch this number off"
          hint="For a number that is abused. It stops at once: messages go from Taskiem’s number, and the business can connect no number of its own. Its owner is told. Switching it on again takes a second person."
          done="Switched off."
          needs="health.manage"
          onDone={() => onDone()}
        />
      )}
    </article>
  );
}

/** Asks for the number to work again, which a second person approves. */
function Start({ n, onDone }: { n: OpsWANumber; onDone: (said: string) => void }) {
  const can = useCan();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (n.asked)
    return (
      <p>
        Switching it on again waits for a second person in <Link to="/ops/requests">Requests</Link>.
      </p>
    );
  if (!can("health.manage")) return null;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Switch it on again
        </button>
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const said = askedWords(await ask("whatsapp.start", n.tenant_id, reason.trim()), "The number is on again.", "Asked. The number is on again once a second person approves it in Requests.");
      toast(said);
      setOpen(false);
      setReason("");
      onDone(said);
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label="Switch it on again">
      <Field label="Why (the business can read it in its audit log)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
          Ask with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
