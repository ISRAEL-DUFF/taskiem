import { useCallback, useEffect, useRef, useState } from "react";
import { post, type JSONSchema } from "../api";
import { SchemaForm } from "../forms/SchemaForm";
import { Sheet } from "../kit";
import { appPath, liveFields, type AppCard, type AppChoice } from "../lib/bizapps";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { ErrorBox, Skeleton, useAction } from "../ui";
import { AppMark } from "./BizAppCard";

// An app's form (docs/spec/business-apps.md §8.2), as the company wrote it
// and Taskiem draws it. A field may be chosen from a list only the company
// knows: read from its system as the form opens, and again when what it
// depends on changes. The phone's AppFormSheet is the same.

type Values = Record<string, unknown>;
const blank = (v: unknown) => v === undefined || v === "" || v === null;

export function AppFormSheet({ card: c, onClose, onSaid }: { card: AppCard; onClose: () => void; onSaid: (m: TaskiemMessage[]) => void }) {
  const [input, setInput] = useState<Values | undefined>(c.values);
  const [labels, setLabels] = useState<Record<string, string>>({});
  const act = useAction();
  const live = liveFields(c.form);
  const missing = (c.form?.required ?? []).some((k) => blank(input?.[k]));
  // A list that depends on what changed is chosen from again.
  const change = (next: Values | undefined) => {
    const gone = Object.entries(live).filter(([, after]) => after.some((k) => next?.[k] !== input?.[k])).map(([f]) => f);
    const out = Object.fromEntries(Object.entries(next ?? {}).filter(([k, v]) => !gone.includes(k) && v !== undefined));
    setInput(Object.keys(out).length ? out : undefined);
  };
  const go = () =>
    void act.run(async () => {
      const said = Object.fromEntries(Object.entries(labels).filter(([k]) => !blank(input?.[k])));
      const r = await post<{ messages: TaskiemMessage[] }>(appPath(c.handle, "commands", c.command ?? ""), { input: input ?? {}, form: true, ...(Object.keys(said).length ? { labels: said } : {}) });
      onSaid(r.messages);
      onClose();
    }, false);
  const required = new Set(c.form?.required ?? []);
  return (
    <Sheet
      title={c.title ?? c.name}
      sub={c.name}
      lead={<AppMark name={c.name} colour={c.colour} size={46} />}
      onClose={onClose}
      testid="app-form"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy || missing} onClick={go}>
          {act.busy ? `Asking ${c.name}…` : "Go on"}
        </button>
      }
    >
      <div className="ba-sheet tk-form-body">
        {c.note && <p className="ba-sub">{c.note}</p>}
        {Object.keys(live).length === 0 ? (
          <SchemaForm schema={c.form} value={input} expressions={false} person onChange={change} />
        ) : (
          Object.entries(c.form?.properties ?? {}).map(([k, s]) =>
            live[k] ? (
              <LiveChoices
                key={k}
                card={c}
                field={k}
                schema={s}
                required={required.has(k)}
                after={live[k].map((f) => ({ field: f, title: c.form?.properties?.[f]?.title ?? f, value: input?.[f] }))}
                input={input}
                onPick={(x) => {
                  setLabels((l) => ({ ...l, [k]: x?.label ?? "" }));
                  change({ ...(input ?? {}), [k]: x?.value });
                }}
              />
            ) : (
              <SchemaForm key={k} schema={{ ...c.form, properties: { [k]: s }, required: required.has(k) ? [k] : [] }} value={input} expressions={false} person onChange={change} />
            ),
          )
        )}
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}

/** One field, chosen from what the company's system answers now. */
function LiveChoices({ card: c, field, schema, required, after, input, onPick }: { card: AppCard; field: string; schema: JSONSchema; required: boolean; after: { field: string; title: string; value: unknown }[]; input?: Values; onPick: (x?: AppChoice) => void }) {
  const [got, setGot] = useState<{ choices: AppChoice[]; empty?: string }>();
  const [error, setError] = useState<unknown>();
  const first = after.find((x) => blank(x.value));
  const asks = JSON.stringify(after.map((x) => x.value));
  const now = useRef(input);
  now.current = input;
  const turn = useRef(0);
  const read = useCallback(() => {
    const mine = ++turn.current;
    setGot(undefined);
    setError(undefined);
    post<{ choices: AppChoice[]; empty?: string }>(appPath(c.handle, "commands", c.command ?? "", "choices", field), { input: now.current ?? {} }).then(
      (r) => mine === turn.current && setGot(r),
      (e: unknown) => mine === turn.current && setError(e),
    );
  }, [c.handle, c.command, field]);
  useEffect(() => {
    if (first) {
      turn.current++;
      setGot(undefined);
      setError(undefined);
      return;
    }
    // What they type is let settle first.
    const t = window.setTimeout(read, asks === "[]" ? 0 : 400);
    return () => window.clearTimeout(t);
  }, [read, asks, first]);
  const chosen = input?.[field];
  return (
    <fieldset className="ba-live" data-testid="app-choices">
      <legend>
        {schema.title ?? field}
        {required && " *"}
      </legend>
      {first ? (
        <p className="ba-sub">Fill in “{first.title}” first.</p>
      ) : error ? (
        <>
          <ErrorBox error={error} />
          <button type="button" className="link" onClick={read}>
            Try again
          </button>
        </>
      ) : !got ? (
        <Skeleton rows={2} label={`Asking ${c.name}…`} />
      ) : got.choices.length === 0 ? (
        <p className="ba-sub" role="status">
          {got.empty}
        </p>
      ) : (
        <>
          {got.choices.map((x) => (
            <label key={x.value}>
              <input type="radio" name={`app-${field}`} checked={chosen === x.value} onChange={() => onPick(x)} />
              <span className="ba-row-words">
                <span className="ba-row-title">{x.label}</span>
                {x.sub && <span className="ba-row-sub">{x.sub}</span>}
              </span>
              {x.note && <span className="ba-row-side ba-row-sub">{x.note}</span>}
            </label>
          ))}
          {!required && !blank(chosen) && (
            <button type="button" className="link" onClick={() => onPick()}>
              Choose none
            </button>
          )}
        </>
      )}
    </fieldset>
  );
}
