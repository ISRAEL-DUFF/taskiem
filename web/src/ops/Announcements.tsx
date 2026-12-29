// What everyone is told in the app (docs/operator-console.md#announcements):
// one of the staff writes it, another agrees; either takes it down.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { AnnouncementView } from "../pages/Announcement";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { AUDIENCES, audienceWords, dayOf, lagosDay, reachWords, standing } from "./announcements";
import { many } from "./business";
import { useAlone } from "./can";
import { opsGet, type OpsAnnouncement } from "./client";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

const by = (actor: string) => actor.replace(/^operator:/, "");

export function Announcements() {
  const { data, error, reload } = useLoad(() => opsGet<{ announcements: OpsAnnouncement[]; asked: boolean }>("/announcements"), []);
  const live = data?.announcements.filter((a) => ["now", "later"].includes(standing(a))) ?? [];
  const past = data?.announcements.filter((a) => !live.includes(a)) ?? [];
  return (
    <>
      <h1>Announcements</h1>
      <p className="hint">
        A few words at the top of the web app and in the phone app, until each person closes them. One shows at a time. Someone who only uses Taskiem in WhatsApp does not see it.
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          {live.length === 0 && <div className="empty" style={{ marginBottom: 16 }}>Nothing is showing.</div>}
          {live.map((a) => (
            <One key={a.id} a={a} onDone={reload} />
          ))}
          {data.asked ? (
            <p className="card">
              One waits for a second person in <Link to="/ops/requests">Requests</Link>.
            </p>
          ) : (
            <Write onDone={reload} />
          )}
          {past.length > 0 && (
            <details>
              <summary>Shown before ({past.length})</summary>
              {past.map((a) => (
                <One key={a.id} a={a} onDone={reload} />
              ))}
            </details>
          )}
        </>
      )}
    </>
  );
}

function One({ a, onDone }: { a: OpsAnnouncement; onDone: () => void }) {
  const s = standing(a);
  return (
    <section className="card" aria-label={a.title} data-testid="ops-announcement">
      <h2>
        {a.title} <span className={`badge sf-status ${s === "now" ? "ok" : s === "stopped" ? "danger" : ""}`}>{{ now: "Showing", later: "Not yet", over: "Over", stopped: "Taken down" }[s]}</span>
      </h2>
      <p>
        {a.words}{" "}
        {a.link && (
          <a href={a.link} target="_blank" rel="noreferrer">
            {a.link}
          </a>
        )}
      </p>
      {s !== "later" && (
        <p>
          <strong>{reachWords(a)}</strong> {a.people === 1 ? "1 person has" : `${many(a.people, "person", "people")} have`} seen it, and {a.closed.toLocaleString("en-NG")} closed it.
        </p>
      )}
      <p className="hint">
        {audienceWords(a.audience)}, {dayOf(a.from)} to {dayOf(a.until, true)}.{" "}
        {a.asked_by === a.approved_by ? `Posted by ${by(a.asked_by)}.` : `Written by ${by(a.asked_by)}, approved by ${by(a.approved_by)}.`}
      </p>
      {a.stopped_at && (
        <p>
          Taken down {when(a.stopped_at)} by {by(a.stopped_by ?? "")}: {a.stopped_why}
        </p>
      )}
      {(s === "now" || s === "later") && (
        <Ask
          op="ops.announcement.stop"
          target={a.id}
          path={`/announcements/${a.id}/stop`}
          button="Take it down"
          hint={s === "now" ? "At once, for everyone. To show it again, write it again." : "It will not show. To show it after all, write it again."}
          label="Why"
          send="Take it down with passkey"
          done="Taken down."
          needs="announce"
          onDone={onDone}
        />
      )}
    </section>
  );
}

/** An empty form; its last day is a week from now, whenever that is. */
const blank = () => ({ title: "", words: "", link: "", audience: "team", from: "", until: lagosDay(7), reason: "" });

function Write({ onDone }: { onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [f, setF] = useState(blank);
  const act = useAction();
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  if (!open)
    return (
      <p>
        <button
          type="button"
          className="primary"
          onClick={() => {
            setF((x) => (x.title || x.words ? x : blank()));
            setOpen(true);
          }}
        >
          Write an announcement
        </button>
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const { reason, ...d } = f;
      const out = await ask("announcement.post", "new", reason.trim(), { ...d, title: d.title.trim(), words: d.words.trim(), link: d.link.trim() });
      toast(askedWords(out, "Posted.", "Asked. It shows once a second person approves it in Requests."));
      setOpen(false);
      setF(blank());
      onDone();
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label="Write an announcement">
      <h2>Write an announcement</h2>
      <Field label="Title" hint={`${f.title.length} of 60`}>
        <input value={f.title} onChange={set("title")} maxLength={60} autoFocus />
      </Field>
      <Field label="What to say" hint={`${f.words.length} of 400`}>
        <textarea rows={3} value={f.words} onChange={set("words")} maxLength={400} />
      </Field>
      <Field label="Link (optional)" hint="A page to read more, starting with https://">
        <input type="url" value={f.link} onChange={set("link")} maxLength={500} placeholder="https://" />
      </Field>
      <Field label="Who sees it">
        <select value={f.audience} onChange={set("audience")}>
          {AUDIENCES.map((a) => (
            <option key={a.id} value={a.id}>
              {a.label}
            </option>
          ))}
        </select>
      </Field>
      <div className="row">
        <Field label="First day" hint="Empty: at once">
          <input type="date" value={f.from} min={lagosDay()} onChange={set("from")} />
        </Field>
        <Field label="Last day">
          <input type="date" value={f.until} min={f.from || lagosDay()} onChange={set("until")} required />
        </Field>
      </div>
      {(f.title.trim() || f.words.trim()) && (
        <>
          <p className="hint">How it will look:</p>
          <AnnouncementView a={{ title: f.title.trim() || "Title", words: f.words.trim(), link: f.link.trim().startsWith("https://") ? f.link.trim() : "" }} />
        </>
      )}
      <Field label="Why" hint={alone ? "Kept in the record." : "The person who approves it reads this."}>
        <input value={f.reason} onChange={set("reason")} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !f.title.trim() || !f.words.trim() || !f.until || !f.reason.trim()}>
          {alone ? "Post it with passkey" : "Ask a second person"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
