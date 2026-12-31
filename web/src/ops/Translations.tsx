// What Taskiem says in each language (docs/operator-console.md#translations):
// a sheet goes out, a native speaker checks it, and it comes back in.

import { useState, type FormEvent } from "react";
import { base64Of } from "../lib/schoolresults";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { many } from "./business";
import { opsGet, opsPost, withStepUp, type OpsLanguage, type OpsSheetLine, type OpsSheetRead, type OpsTranslationLoad } from "./client";
import { reviewedShare, sheetWords } from "./content";
import { Ask } from "./Remind";
import { when } from "./work";

const by = (actor: string) => actor.replace(/^operator:/, "");
const n = (x: number) => x.toLocaleString("en-NG");

export function Translations() {
  const { data, error, reload } = useLoad(() => opsGet<{ languages: OpsLanguage[]; loads: OpsTranslationLoad[] }>("/translations"), []);
  const nameOf = (tag: string) => data?.languages.find((l) => l.tag === tag)?.name ?? tag;
  return (
    <>
      <h1>Translations</h1>
      <p className="hint">
        What Taskiem says to people in WhatsApp, Telegram, texts and emails. Every one was written as a draft: a native speaker says it is right, or writes it better. What they load here is used within a
        minute.
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.languages.map((l) => (
        <Language key={l.tag} l={l} onDone={reload} />
      ))}
      {data && data.loads.length > 0 && (
        <>
          <h2>Sheets loaded</h2>
          {data.loads.map((x) => (
            <section className="card" key={x.id} aria-label={`${nameOf(x.language)}, ${x.reviewer}`} data-testid="translation-load">
              <p>
                <strong>{nameOf(x.language)}</strong>, checked by {x.reviewer}: {sheetWords({ ...x, empty: 0 })} {x.undone_at && <span className="badge sf-status danger">Taken back</span>}
              </p>
              <p className="hint">
                {x.file}, loaded {when(x.at)} by {by(x.by)}
              </p>
              {x.undone_at ? (
                <p>
                  Taken back {when(x.undone_at)} by {by(x.undone_by ?? "")}: {x.undone_why}
                </p>
              ) : (
                <Ask
                  op="ops.translation.undo"
                  target={x.id}
                  path={`/translations/loads/${x.id}/undo`}
                  button="Take it back"
                  hint="Everything in this sheet goes back to what was said before it."
                  label="Why"
                  send="Take it back with passkey"
                  done="Taken back."
                  needs="translate"
                  onDone={reload}
                />
              )}
            </section>
          ))}
        </>
      )}
    </>
  );
}

function Language({ l, onDone }: { l: OpsLanguage; onDone: () => void }) {
  const share = reviewedShare(l);
  const left = l.texts + l.lists - l.reviewed - l.lists_reviewed;
  return (
    <section className="card" aria-label={l.name} data-testid={`language-${l.tag}`}>
      <h2>
        {l.name} <span className={`badge sf-status ${l.on ? "ok" : ""}`}>{l.on ? "On for everyone" : "On only where a business turned it on"}</span>
      </h2>
      <div className="share" aria-hidden="true">
        <span style={{ width: `${share}%` }} />
      </div>
      <p>
        <strong>{left === 0 ? "All of it is reviewed." : `${share}% reviewed.`}</strong> {n(l.reviewed)} of {n(l.texts)} messages, and {n(l.lists_reviewed)} of {n(l.lists)} lists of the words people type.
        {l.changed > 0 && ` ${many(l.changed, "was", "were")} reviewed before, and the English changed since.`}
      </p>
      <p className="row">
        {left > 0 && (
          <a className="button" href={`/v1/ops/translations/${l.tag}/sheet.xlsx`} download>
            Download what is left ({n(left)})
          </a>
        )}
        <a className="button" href={`/v1/ops/translations/${l.tag}/sheet.xlsx?all=true`} download>
          Download everything
        </a>
      </p>
      <Load l={l} onDone={onDone} />
    </section>
  );
}

async function bytesOf(file: File): Promise<string> {
  const url = await new Promise<string>((ok, no) => {
    const r = new FileReader();
    r.onload = () => ok(String(r.result));
    r.onerror = () => no(new Error("This file could not be read. Choose it again."));
    r.readAsDataURL(file);
  });
  return base64Of(url);
}

function Load({ l, onDone }: { l: OpsLanguage; onDone: () => void }) {
  const [open, setOpen] = useState(false);
  const [sheet, setSheet] = useState<{ name: string; file: string; read: OpsSheetRead } | null>(null);
  const [reviewer, setReviewer] = useState("");
  const act = useAction();
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Load a filled sheet
        </button>
      </p>
    );
  const close = () => {
    setOpen(false);
    setSheet(null);
    setReviewer("");
  };
  const choose = (file: File | undefined) => {
    setSheet(null);
    if (!file) return;
    void act.run(async () => {
      if (file.size > 3 << 20) throw new Error("The file is larger than 3 MB: load it in parts.");
      const sent = { name: file.name, file: await bytesOf(file) };
      setSheet({ ...sent, read: await opsPost<OpsSheetRead>(`/translations/${l.tag}/check`, sent) });
    }, false);
  };
  const use = sheet ? sheet.read.agreed + sheet.read.better : 0;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (!sheet) return;
    void act.run(async () => {
      await withStepUp("ops.translation.load", l.tag, `/translations/${l.tag}/load`, { name: sheet.name, file: sheet.file, reviewer: reviewer.trim() });
      toast(`${n(use)} loaded into ${l.name}.`);
      close();
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={`Load a sheet of ${l.name}`}>
      <Field label="The filled sheet" hint="Excel (.xlsx), or CSV. Nothing changes until you load it.">
        <input type="file" accept=".xlsx,.csv" onChange={(e) => choose(e.target.files?.[0])} />
      </Field>
      {act.busy && !sheet && <p className="hint">Reading it…</p>}
      {sheet && (
        <div data-testid="sheet-read">
          <p>
            <strong>{sheetWords(sheet.read)}</strong>
          </p>
          <Lines title={`Cannot be used (${n(sheet.read.faults.length)})`} hint="The rest can still be loaded. Put these right in the sheet, and load it again." list={sheet.read.faults} open />
          <Lines title={`Not right, with no better words (${n(sheet.read.not_right.length)})`} hint="They stay as they are until somebody writes them better." list={sheet.read.not_right} />
          {use > 0 && (
            <Field label="Who checked it" hint="The native speaker’s name.">
              <input value={reviewer} onChange={(e) => setReviewer(e.target.value)} maxLength={100} />
            </Field>
          )}
        </div>
      )}
      <ErrorBox error={act.error} />
      <p className="row">
        {use > 0 && (
          <button type="submit" className="primary" disabled={act.busy || reviewer.trim().length < 2}>
            Load {n(use)} with passkey
          </button>
        )}
        <button type="button" onClick={close}>
          Cancel
        </button>
      </p>
    </form>
  );
}

const SHOWN = 100;

function Lines({ title, hint, list, open }: { title: string; hint: string; list: OpsSheetLine[]; open?: boolean }) {
  if (list.length === 0) return null;
  return (
    <details open={open} style={{ marginBottom: 12 }}>
      <summary>{title}</summary>
      <p className="hint">{hint}</p>
      <ul>
        {list.slice(0, SHOWN).map((x) => (
          <li key={`${x.line} ${x.id}`} style={{ overflowWrap: "anywhere" }}>
            Row {x.line} ({x.id}): {x.what}
          </li>
        ))}
      </ul>
      {list.length > SHOWN && <p>And {n(list.length - SHOWN)} more.</p>}
    </details>
  );
}
