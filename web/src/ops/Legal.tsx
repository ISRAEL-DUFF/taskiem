// The terms and the privacy notice (docs/operator-console.md#terms-and-privacy):
// a text and the day it starts go together, and take two people.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { dayOf } from "./announcements";
import { many } from "./business";
import { useAlone } from "./can";
import { opsGet, type OpsLegalText } from "./client";
import { firstDay, legalStanding, legalTitle } from "./content";
import { LegalPreview } from "./LegalAsked";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

const by = (actor: string) => actor.replace(/^operator:/, "");
const day = (d: string) => dayOf(`${d}T00:00:00+01:00`);

type Answer = { texts: OpsLegalText[]; asked: string[]; now: { on: boolean; terms: string; privacy: string; url: string }; today: string };

export function Legal() {
  const { data, error, reload } = useLoad(() => opsGet<Answer>("/legal"), []);
  const has = (d: string) => data?.texts.some((t) => legalStanding(t, data.texts, data.today) === "now" && t.document === d);
  return (
    <>
      <h1>Terms and privacy</h1>
      <p className="hint">What people agree to when they join. When a new one starts, everyone who joins, and everyone already here, is asked to agree to it.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && has("terms") !== has("privacy") && (
        <p className="card">
          Only the {has("terms") ? "terms are" : "privacy notice is"} published here. People are asked to agree to {data.now.on ? "what the server was set up with" : "nothing"} until both are.
        </p>
      )}
      {data &&
        (["terms", "privacy"] as const).map((d) => <Document key={d} document={d} data={data} onDone={reload} />)}
    </>
  );
}

function Document({ document, data, onDone }: { document: "terms" | "privacy"; data: Answer; onDone: () => void }) {
  const list = data.texts.filter((t) => t.document === document);
  const live = list.filter((t) => ["now", "later"].includes(legalStanding(t, data.texts, data.today)));
  const past = list.filter((t) => !live.includes(t));
  return (
    <section aria-label={legalTitle(document)}>
      <h2>{legalTitle(document)}</h2>
      {live.length === 0 && <div className="empty" style={{ marginBottom: 16 }}>{document === "privacy" ? "None is published here yet. People read the one that comes with the app." : "None is published here yet."}</div>}
      {live.map((t) => (
        <Version key={t.id} t={t} data={data} onDone={onDone} />
      ))}
      {data.asked.includes(document) ? (
        <p className="card">
          A new one waits in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : (
        <Write document={document} data={data} onDone={onDone} />
      )}
      {past.length > 0 && (
        <details>
          <summary>Before ({past.length})</summary>
          {past.map((t) => (
            <Version key={t.id} t={t} data={data} onDone={onDone} />
          ))}
        </details>
      )}
    </section>
  );
}

function Version({ t, data, onDone }: { t: OpsLegalText; data: Answer; onDone: () => void }) {
  const s = legalStanding(t, data.texts, data.today);
  return (
    <div className="card" data-testid="legal-text">
      <h3>
        From {day(t.starts_on)} <span className={`badge sf-status ${s === "now" ? "ok" : s === "withdrawn" ? "danger" : ""}`}>{{ now: "In force", later: "Not yet", before: "Replaced", withdrawn: "Taken back" }[s]}</span>
      </h3>
      <p className="hint">{t.asked_by === t.approved_by ? `Published by ${by(t.asked_by)}.` : `Written by ${by(t.asked_by)}, approved by ${by(t.approved_by)}.`}</p>
      {(s === "now" || s === "before") && (
        <p>
          {many(t.people, "person", "people")} agreed to it.{" "}
          <a href={`/${t.document}?version=${t.starts_on}`} target="_blank" rel="noreferrer">
            Read it
          </a>
        </p>
      )}
      {t.withdrawn_at && (
        <p>
          Taken back {when(t.withdrawn_at)} by {by(t.withdrawn_by ?? "")}: {t.withdrawn_why}
        </p>
      )}
      {s === "later" && (
        <>
          <Read t={t} />
          <Ask
            op="ops.legal.withdraw"
            target={t.id}
            path={`/legal/${t.id}/withdraw`}
            button="Take it back"
            hint="It will not start, and the one before it goes on."
            label="Why"
            send="Take it back with passkey"
            done="Taken back."
            needs="legal"
            onDone={onDone}
          />
        </>
      )}
    </div>
  );
}

function Read({ t }: { t: OpsLegalText }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <p>
        <button type="button" onClick={() => setOpen(!open)} aria-expanded={open}>
          {open ? "Close it" : "Read it"}
        </button>
      </p>
      {open && <LegalPreview document={t.document} starts={t.starts_on} words={t.words} />}
    </>
  );
}

function Write({ document, data, onDone }: { document: "terms" | "privacy"; data: Answer; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [f, setF] = useState({ words: "", starts_on: "", reason: "" });
  const [shown, setShown] = useState<{ words: string; starts_on: string } | null>(null);
  const act = useAction();
  const title = legalTitle(document).toLowerCase();
  const last = data.texts.find((t) => t.document === document && !t.withdrawn_at);
  if (!open)
    return (
      <p>
        <button
          type="button"
          onClick={() => {
            setF({ words: last?.words ?? "", starts_on: "", reason: "" });
            setShown(null);
            setOpen(true);
          }}
        >
          Write new {title}
        </button>
      </p>
    );
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("legal.publish", document, f.reason.trim(), { starts_on: f.starts_on, words: f.words.trim() });
      toast(askedWords(out, "Published.", "Asked. It is published once a second Owner approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  const same = last?.words.trim() === f.words.trim();
  return (
    <form className="card" onSubmit={submit} aria-label={`Write new ${title}`}>
      <h3>Write new {title}</h3>
      <Field
        label="The whole text"
        hint="Paste what the lawyer agreed. A line that starts with ## is a heading, with - is a list, and **two stars** make words bold. The title and the day are put above it for you."
      >
        <textarea rows={14} value={f.words} onChange={set("words")} maxLength={200000} autoFocus />
      </Field>
      <Field label="The day it starts" hint={alone ? "Two days from now or later: publishing it waits 24 hours, so that you can cancel." : "Two days from now or later: a second person reads it first."}>
        <input type="date" value={f.starts_on} min={firstDay(data.today)} onChange={set("starts_on")} required />
      </Field>
      <p>
        <button type="button" onClick={() => setShown({ words: f.words, starts_on: f.starts_on })} disabled={!f.words.trim()}>
          See how it will look
        </button>
      </p>
      {shown && <LegalPreview document={document} starts={shown.starts_on} words={shown.words} />}
      <Field label="Why" hint={alone ? "Kept in the record." : "The person who approves it reads this."}>
        <input value={f.reason} onChange={set("reason")} maxLength={500} />
      </Field>
      {same && last && <p className="hint">It says the same as the one from {day(last.starts_on)}.</p>}
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || same || !f.words.trim() || !f.starts_on || !f.reason.trim()}>
          {alone ? "Publish it with passkey" : "Ask a second person"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
