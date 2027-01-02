import { useEffect, useId, useState, type ReactNode } from "react";
import type { Answer, AnswerLine, Output } from "@sdk/wd";
import { post } from "../api";
import { ago } from "../lib/alerts";
import type { AppAnswer } from "../lib/bizapps";
import { Icon } from "../icons";
import {
  amountOutputs,
  answerMissing,
  firstAnswer,
  itemField,
  itemValue,
  listOutputs,
  pickOf,
  pickValue,
  scalarOutputs,
  sentenceParts,
  sentenceText,
  type Part,
  type Pick,
} from "../lib/toolbuild";
import { Field } from "../ui";
import { AppButtons, AppFacts } from "./BizAppCard";

// "What should it say back?" (made tools §13, rich screens for workflow
// apps §4): which of the screens a workflow answers with, and which of its
// results fills each part, picked and never typed as a formula. Beside it
// the screen itself, drawn by Taskiem from the last run or, before there
// is one, from made-up values, which it says.

type Kind = Answer["type"];

const KINDS: { value: Kind; label: string; hint: string; needs?: "list" | "number" | "one" }[] = [
  { value: "text", label: "A sentence", hint: "Words with values in them", needs: "one" },
  { value: "card", label: "A card", hint: "A title, lines, an amount" },
  { value: "list", label: "A list", hint: "A row for each one", needs: "list" },
  { value: "steps", label: "Steps", hint: "Where an order has reached", needs: "one" },
  { value: "people", label: "People", hint: "Who has paid, whose turn", needs: "list" },
  { value: "progress", label: "Progress", hint: "₦60,000 of ₦100,000 paid", needs: "number" },
  { value: "home", label: "Home", hint: "Up to four figures to open on", needs: "one" },
];

/** A small sketch of each screen, so that a word is not all there is to go by. */
function Sketch({ kind }: { kind: Kind | "done" }) {
  const line = (x: number, y: number, w: number, strong = false) => <rect key={`${x}-${y}`} x={x} y={y} width={w} height={strong ? 3.4 : 2.4} rx={1.2} opacity={strong ? 0.95 : 0.42} />;
  const dot = (x: number, y: number, r: number, full: boolean) => (full ? <circle key={`${x}-${y}`} cx={x} cy={y} r={r} /> : <circle key={`${x}-${y}`} cx={x} cy={y} r={r - 0.6} fill="none" stroke="currentColor" strokeWidth={1.4} opacity={0.5} />);
  const draw: Record<Kind | "done", ReactNode[]> = {
    text: [line(6, 9, 28, true), line(6, 15, 26), line(6, 20, 16)],
    card: [line(6, 6, 17, true), line(6, 13, 8), line(26, 13, 8, true), line(6, 18, 10), line(24, 18, 10, true), line(6, 23, 7), line(27, 23, 7, true)],
    list: [7, 14, 21].flatMap((y) => [line(6, y, 15, true), line(28, y, 6)]),
    steps: [dot(9, 7, 3, true), dot(9, 15, 3, true), dot(9, 23, 3, false), line(16, 5.5, 15, true), line(16, 13.5, 18, true), line(16, 21.5, 12)],
    people: [dot(10, 14, 4.6, true), dot(20, 14, 4.6, true), dot(30, 14, 4.6, false), line(7, 22, 6), line(17, 22, 6), line(27, 22, 6)],
    progress: [line(6, 8, 18, true), <rect key="bar" x={6} y={16} width={28} height={5} rx={2.5} opacity={0.28} />, <rect key="full" x={6} y={16} width={17} height={5} rx={2.5} />],
    home: [line(6, 6, 10, true), line(23, 6, 11, true), line(6, 11, 8), line(23, 11, 8), line(6, 18, 12, true), line(23, 18, 9, true), line(6, 23, 7), line(23, 23, 8)],
    done: [<path key="t" d="M13 15l5 5 9-11" fill="none" stroke="currentColor" strokeWidth={2.4} strokeLinecap="round" strokeLinejoin="round" />],
  };
  return (
    <svg className="ae-sketch" viewBox="0 0 40 30" fill="currentColor" aria-hidden="true">
      {draw[kind]}
    </svg>
  );
}

/** A select of outputs: one to show, or none. */
export function OutputSelect({ label, outputs, value, onChange, none = "Nothing" }: { label: string; outputs: Output[]; value: string; onChange: (name: string) => void; none?: string }) {
  return (
    <select aria-label={label} value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">{none}</option>
      {outputs.map((o) => (
        <option key={o.name} value={o.name}>
          {o.title}
        </option>
      ))}
    </select>
  );
}

/** A value of a card: words typed, or a value picked. */
function PickField({ label, outputs, value, onChange }: { label: string; outputs: Output[]; value: Pick | undefined; onChange: (p: Pick | undefined) => void }) {
  // The words as typed: none yet reads as nothing, and where there must be
  // some, the answer has others until they are written.
  const [typed, setTyped] = useState<string>();
  const picked = value && "output" in value ? value.output : value || typed !== undefined ? "__words" : "";
  return (
    <span className="toolbar ae-pick">
      <select
        aria-label={label}
        value={picked}
        onChange={(e) => {
          setTyped(e.target.value === "__words" ? "" : undefined);
          onChange(e.target.value === "" ? undefined : e.target.value === "__words" ? { text: "" } : { output: e.target.value });
        }}
      >
        <option value="">Nothing</option>
        <option value="__words">Words I type</option>
        {outputs.map((o) => (
          <option key={o.name} value={o.name}>
            {o.title}
          </option>
        ))}
      </select>
      {picked === "__words" && (
        <input
          aria-label={`${label}: the words`}
          value={typed ?? (value && "text" in value ? value.text : "")}
          onChange={(e) => {
            setTyped(e.target.value);
            onChange({ text: e.target.value });
          }}
        />
      )}
    </span>
  );
}

/** A sentence made of words and values, in order. */
function SentenceEditor({ parts, outputs, onChange }: { parts: Part[]; outputs: Output[]; onChange: (parts: Part[]) => void }) {
  const set = (i: number, p: Part) => onChange(parts.map((x, j) => (j === i ? p : x)));
  return (
    <div className="tool-sentence" data-testid="tool-sentence">
      {parts.map((p, i) => (
        <span className="ae-line" key={i}>
          {"text" in p ? (
            <input aria-label={`Words, part ${i + 1}`} value={p.text} onChange={(e) => set(i, { text: e.target.value })} />
          ) : (
            <OutputSelect label={`Value, part ${i + 1}`} outputs={outputs} value={p.output} none="Choose…" onChange={(name) => set(i, { output: name })} />
          )}
          <Remove what={`part ${i + 1}`} onClick={() => onChange(parts.filter((_, j) => j !== i))} />
        </span>
      ))}
      <p className="toolbar">
        <Add onClick={() => onChange([...parts, { text: " " }])} disabled={parts.length > 0 && "text" in (parts[parts.length - 1] ?? {})}>
          Add words
        </Add>
        <Add onClick={() => onChange([...parts, { output: outputs[0]?.name ?? "" }])} disabled={outputs.length === 0}>
          Add a value
        </Add>
      </p>
    </div>
  );
}

function Remove({ what, onClick }: { what: string; onClick: () => void }) {
  return (
    <button type="button" className="ae-x" title="Remove" aria-label={`Remove ${what}`} onClick={onClick}>
      <Icon name="close" />
    </button>
  );
}

function Add({ children, onClick, disabled }: { children: ReactNode; onClick: () => void; disabled?: boolean }) {
  return (
    <button type="button" className="link ae-add" onClick={onClick} disabled={disabled}>
      <Icon name="plus" />
      {children}
    </button>
  );
}

const outName = (v?: string) => {
  const p = pickOf(v);
  return p && "output" in p ? p.output : "";
};

/** A card's lines: a word and a result each. */
function Lines({ lines, most, outputs, onChange }: { lines: AnswerLine[]; most: number; outputs: Output[]; onChange: (l: AnswerLine[] | undefined) => void }) {
  return (
    <fieldset className="sf-choices">
      <legend>Lines under it</legend>
      {lines.map((l, i) => (
        <span className="ae-line two" key={i}>
          <input aria-label={`Line ${i + 1}: its label`} value={l.label} onChange={(e) => onChange(lines.map((x, j) => (j === i ? { ...x, label: e.target.value } : x)))} />
          <OutputSelect label={`Line ${i + 1}: its value`} outputs={outputs} value={outName(l.value)} none="Choose…" onChange={(n) => onChange(lines.map((x, j) => (j === i ? { ...x, value: pickValue({ output: n }) } : x)))} />
          <Remove what={`line ${i + 1}`} onClick={() => onChange(lines.length > 1 ? lines.filter((_, j) => j !== i) : undefined)} />
        </span>
      ))}
      {lines.length < most && outputs.length > 0 && <Add onClick={() => onChange([...lines, { label: outputs[0]?.title ?? "", value: pickValue({ output: outputs[0]?.name ?? "" }) }])}>Add a line</Add>}
    </fieldset>
  );
}

type Screen = Exclude<Answer, { type: "text" }>;

/** A part of each row of a list, by the name the list has for it. */
function RowPart({ label, hint, value, parts, onChange, none = "Nothing" }: { label: string; hint?: string; value?: string; parts: string; onChange: (v: string | undefined) => void; none?: string }) {
  return (
    <Field label={label} hint={hint}>
      <input list={parts} value={itemField(value) ?? ""} placeholder={none} onChange={(e) => onChange(itemValue(e.target.value) || undefined)} />
    </Field>
  );
}

const MEANS = [
  { value: "done", label: "Done" },
  { value: "waiting", label: "Waiting" },
  { value: "late", label: "Late" },
  { value: "no", label: "No" },
] as const;

type Means = (typeof MEANS)[number]["value"];

/** What the business's own words for a person's state mean. Its rows are
 * kept here as typed, since a word half typed may be another one. */
function Means({ states, words, onChange }: { states?: Record<string, Means>; words: string[]; onChange: (s: Record<string, Means> | undefined) => void }) {
  const [rows, setRows] = useState<[string, Means][]>(Object.entries(states ?? {}));
  const kept = JSON.stringify(Object.fromEntries(rows));
  const given = JSON.stringify(states ?? {});
  const [was, setWas] = useState(given);
  if (given !== was) {
    // Changed from outside (undone, or by hand under Advanced).
    setWas(given);
    if (given !== kept) setRows(Object.entries(states ?? {}));
  }
  const set = (next: [string, Means][]) => {
    setRows(next);
    onChange(next.length ? Object.fromEntries(next) : undefined);
  };
  const said = rows.map(([w]) => w.trim().toLowerCase());
  const left = words.filter((w) => !said.includes(w.toLowerCase()));
  return (
    <fieldset className="sf-choices">
      <legend>What your words mean</legend>
      {rows.map(([word, means], i) => (
        <span className="ae-line two" key={i}>
          <input aria-label={`Word ${i + 1}`} value={word} onChange={(e) => set(rows.map((x, j) => (j === i ? [e.target.value, x[1]] : x)))} />
          <select aria-label={`What ${word || `word ${i + 1}`} means`} value={means} onChange={(e) => set(rows.map((x, j) => (j === i ? [x[0], e.target.value as Means] : x)))}>
            {MEANS.map((m) => (
              <option key={m.value} value={m.value}>
                {m.label}
              </option>
            ))}
          </select>
          <Remove what={word || `word ${i + 1}`} onClick={() => set(rows.filter((_, j) => j !== i))} />
        </span>
      ))}
      {new Set(said).size < said.length && <p className="hint warn">Two of these are the same word. Change one.</p>}
      {left.length > 0 && <p className="hint warn">Your last run also said {left.map((w) => `“${w}”`).join(", ")}.</p>}
      {rows.length < 12 && <Add onClick={() => set([...rows, [left[0] ?? "", "waiting"]])}>Add a word</Add>}
    </fieldset>
  );
}

function Editor({ a, outputs, name, parts, words, onChange }: { a: Screen; outputs: Output[]; name: string; parts: string; words: string[]; onChange: (a: Answer) => void }) {
  const scalars = scalarOutputs(outputs);
  const numbers = amountOutputs(outputs);
  const lists = listOutputs(outputs);
  const title = (x: Exclude<Screen, { type: "list" | "home" }>) => (
    <Field label="Its title">
      <PickField label="Its title" outputs={scalars} value={pickOf(x.title)} onChange={(p) => onChange({ ...x, title: pickValue(p) || name })} />
    </Field>
  );
  const under = (x: Extract<Screen, { type: "people" | "progress" | "home" }>, label = "Words under it") => (
    <Field label={label}>
      <PickField label={label} outputs={scalars} value={pickOf(x.text)} onChange={(p) => onChange({ ...x, text: pickValue(p) || undefined })} />
    </Field>
  );
  const from = (x: Extract<Screen, { type: "list" | "people" }>) => (
    <Field label="The list">
      <OutputSelect label="The list" outputs={lists} value={x.from} none="Choose…" onChange={(n) => onChange({ ...x, from: n } as Answer)} />
    </Field>
  );
  switch (a.type) {
    case "card":
      return (
        <div data-testid="tool-card">
          {title(a)}
          <div className="ae-two">
            <Field label="Its reference">
              <OutputSelect label="Its reference" outputs={scalars} value={outName(a.ref)} onChange={(n) => onChange({ ...a, ref: n ? pickValue({ output: n }) : undefined })} />
            </Field>
            <Field label="Its status">
              <OutputSelect label="Its status" outputs={scalars} value={outName(a.state?.text)} onChange={(n) => onChange({ ...a, state: n ? { text: pickValue({ output: n }), tone: "plain" } : undefined })} />
            </Field>
          </div>
          <Field label="An amount" hint="In naira, from a whole amount the workflow gives back.">
            <OutputSelect label="An amount" outputs={numbers} value={outName(a.amount)} onChange={(n) => onChange({ ...a, amount: n ? pickValue({ output: n }) : undefined })} />
          </Field>
          <Lines lines={a.lines ?? []} most={a.amount ? 7 : 8} outputs={scalars} onChange={(lines) => onChange({ ...a, lines })} />
        </div>
      );
    case "list":
      return (
        <div data-testid="tool-list">
          {from(a)}
          <Field label="Its heading">
            <input value={a.title ?? ""} onChange={(e) => onChange({ ...a, title: e.target.value || undefined })} />
          </Field>
          <div className="ae-two">
            <RowPart label="Each row shows" value={a.item.title} parts={parts} none="name" onChange={(v) => onChange({ ...a, item: { ...a.item, title: v ?? "" } })} />
            <RowPart label="Under it" value={a.item.sub} parts={parts} onChange={(v) => onChange({ ...a, item: { ...a.item, sub: v } })} />
          </div>
          <RowPart label="A figure at its right" value={a.item.amount ?? a.item.value} parts={parts} onChange={(v) => onChange({ ...a, item: { ...a.item, amount: a.item.amount !== undefined ? v : undefined, value: a.item.amount !== undefined ? undefined : v } })} />
          <label className="row">
            <input type="checkbox" checked={a.item.amount !== undefined} onChange={(e) => onChange({ ...a, item: { ...a.item, amount: e.target.checked ? (a.item.value ?? "") : undefined, value: e.target.checked ? undefined : a.item.amount || undefined } })} />
            <span>It is money</span>
          </label>
          <Field label="When there are none">
            <input value={a.empty ?? ""} placeholder="Nothing to show." onChange={(e) => onChange({ ...a, empty: e.target.value || undefined })} />
          </Field>
        </div>
      );
    case "steps": {
      const stages = a.stages ?? [];
      return (
        <div data-testid="tool-steps">
          {title(a)}
          <fieldset className="sf-choices">
            <legend>Every step, in order</legend>
            {stages.map((x, i) => (
              <span className="ae-line num" key={i}>
                <i aria-hidden="true">{i + 1}</i>
                <input aria-label={`Step ${i + 1}`} value={x} onChange={(e) => onChange({ ...a, stages: stages.map((y, j) => (j === i ? e.target.value : y)) })} />
                <Remove what={`step ${i + 1}`} onClick={() => onChange({ ...a, stages: stages.filter((_, j) => j !== i) })} />
              </span>
            ))}
            {stages.length < 10 && <Add onClick={() => onChange({ ...a, stages: [...stages, ""] })}>Add a step</Add>}
          </fieldset>
          <Field label="Which one is it at now?" hint="The result that says so, in the same words. Taskiem ticks the ones before it.">
            <OutputSelect label="Which one is it at now?" outputs={scalars} value={outName(a.now)} none="Choose…" onChange={(n) => onChange({ ...a, now: n ? pickValue({ output: n }) : undefined })} />
          </Field>
        </div>
      );
    }
    case "people":
      return (
        <div data-testid="tool-people">
          {title(a)}
          {under(a)}
          {from(a)}
          <div className="ae-two">
            <RowPart label="Each person’s name" value={a.item.name} parts={parts} none="name" onChange={(v) => onChange({ ...a, item: { ...a.item, name: v ?? "" } })} />
            <RowPart label="Under it" value={a.item.sub} parts={parts} onChange={(v) => onChange({ ...a, item: { ...a.item, sub: v } })} />
            <RowPart label="What they have done" value={a.item.state} parts={parts} onChange={(v) => onChange({ ...a, item: { ...a.item, state: v } })} />
            <RowPart label="Whose turn it is" value={a.item.turn} parts={parts} onChange={(v) => onChange({ ...a, item: { ...a.item, turn: v } })} />
          </div>
          {a.item.state && <Means states={a.states} words={words} onChange={(states) => onChange({ ...a, states })} />}
          <Lines lines={a.lines ?? []} most={8} outputs={scalars} onChange={(lines) => onChange({ ...a, lines })} />
        </div>
      );
    case "progress":
      return (
        <div data-testid="tool-progress">
          {title(a)}
          {under(a)}
          <div className="ae-two">
            <Field label="So far">
              <OutputSelect label="So far" outputs={numbers} value={outName(a.value)} none="Choose…" onChange={(n) => onChange({ ...a, value: pickValue({ output: n }) })} />
            </Field>
            <Field label="Out of">
              <OutputSelect label="Out of" outputs={numbers} value={outName(a.target)} none="Choose…" onChange={(n) => onChange({ ...a, target: pickValue({ output: n }) })} />
            </Field>
          </div>
          <label className="row">
            <input type="checkbox" checked={!!a.money} onChange={(e) => onChange({ ...a, money: e.target.checked || undefined })} />
            <span>
              They are money <span className="hint">Shown in naira</span>
            </span>
          </label>
          <Lines lines={a.lines ?? []} most={8} outputs={scalars} onChange={(lines) => onChange({ ...a, lines })} />
        </div>
      );
    case "home": {
      const tiles = a.tiles ?? [];
      const set = (next: typeof tiles) => onChange({ ...a, tiles: next.length ? next : undefined });
      return (
        <div data-testid="tool-home">
          {under(a, "Its words")}
          <fieldset className="sf-choices">
            <legend>Its figures</legend>
            {tiles.map((t, i) => (
              <span className="ae-line two" key={i}>
                <input aria-label={`Figure ${i + 1}: its label`} maxLength={24} value={t.label} onChange={(e) => set(tiles.map((x, j) => (j === i ? { ...x, label: e.target.value } : x)))} />
                <OutputSelect
                  label={`Figure ${i + 1}: its value`}
                  outputs={scalars}
                  value={outName(t.amount ?? t.value)}
                  none="Choose…"
                  onChange={(n) => set(tiles.map((x, j) => (j === i ? { ...x, value: /_kobo$/.test(n) ? undefined : pickValue({ output: n }), amount: /_kobo$/.test(n) ? pickValue({ output: n }) : undefined } : x)))}
                />
                <Remove what={`figure ${i + 1}`} onClick={() => set(tiles.filter((_, j) => j !== i))} />
              </span>
            ))}
            {tiles.length < 4 && <Add onClick={() => set([...tiles, { label: scalars[0]?.title ?? "", value: pickValue({ output: scalars[0]?.name ?? "" }) }])}>Add a figure</Add>}
          </fieldset>
        </div>
      );
    }
  }
}

/** Whether every part of an answer can be shown as picked: else it was
 * written by hand, and is left as it is. */
function byPicking(a: Answer): boolean {
  const ok = (...v: (string | undefined)[]) => v.every((x) => !x || !!pickOf(x));
  const part = (...v: (string | undefined)[]) => v.every((x) => itemField(x) !== undefined);
  switch (a.type) {
    case "text":
      return !!sentenceParts(a.text);
    case "card":
      return ok(a.title, a.ref, a.state?.text, a.amount, ...(a.lines ?? []).map((l) => l.value));
    case "list":
      return ok(a.title) && part(a.item.title, a.item.sub, a.item.value, a.item.amount);
    case "steps":
      return !a.from && ok(a.title, a.now);
    case "people":
      return ok(a.title, a.text, ...(a.lines ?? []).map((l) => l.value)) && part(a.item.name, a.item.sub, a.item.state, a.item.turn);
    case "progress":
      return ok(a.title, a.text, a.value, a.target, ...(a.lines ?? []).map((l) => l.value));
    case "home":
      return ok(a.text, ...(a.tiles ?? []).flatMap((t) => [t.value, t.amount, t.sub]));
  }
}

/** What POST /v1/workflows/{id}/answer-preview draws. */
export interface Preview {
  answer?: AppAnswer;
  /** Why it is a plain card, in words. */
  note?: string;
  /** The run its values are from; none: made up. */
  run_at?: string;
  /** The parts of each row of a list, and the words of its states. */
  parts?: string[];
  words?: string[];
  /** It could not be drawn just now. */
  failed?: boolean;
}

/** What the tool says back: its kind, what fills it, and a picture of it. */
export function AnswerEditor({ workflow, answer, outputs, theirs, name, audience, onChange }: { workflow: string; answer: Answer | undefined; outputs: Output[]; /** The ones a first answer starts from: what customers may see already. */ theirs?: Output[]; name: string; audience?: "members" | "customers" | "linked"; onChange: (a: Answer | undefined) => void }) {
  const customers = audience === "customers";
  const radio = useId();
  const parts = useId();
  const [seen, setSeen] = useState<Preview>();
  const missing = answer ? answerMissing(answer) : [];
  // An answer not finished is asked too, for the names its rows have.
  const asked = JSON.stringify({ answer, outputs, name, for: audience });
  useEffect(() => {
    let live = true;
    const t = setTimeout(() => {
      post<Preview>(`/v1/workflows/${encodeURIComponent(workflow)}/answer-preview`, JSON.parse(asked)).then(
        (p) => live && setSeen(p),
        () => live && setSeen({ failed: true }),
      );
    }, 250);
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [asked, workflow]);
  const has = { one: scalarOutputs(outputs).length > 0, number: amountOutputs(outputs).length > 0, list: listOutputs(outputs).length > 0 };
  const a = seen?.answer;
  return (
    <div className="ae">
      <fieldset className="ae-kinds" data-testid="tool-says-back">
        <legend>What should it say back?</legend>
        {KINDS.map((s) => {
          const off = !!s.needs && !has[s.needs];
          return (
            <label key={s.value}>
              <Sketch kind={s.value} />
              <span>
                {s.label} <span className="hint">{off ? `It gives back no ${s.needs === "one" ? "value" : s.needs}` : s.hint}</span>
              </span>
              <input type="radio" name={radio} checked={answer?.type === s.value} disabled={off} onChange={() => onChange(firstAnswer(s.value, theirs ?? outputs, name))} />
            </label>
          );
        })}
        <label>
          <Sketch kind="done" />
          <span>
            Just that it is done <span className="hint">How the run ended</span>
          </span>
          <input type="radio" name={radio} checked={!answer} onChange={() => onChange(undefined)} />
        </label>
      </fieldset>
      <div className="ae-fields">
        <datalist id={parts}>
          {(seen?.parts ?? []).map((p) => (
            <option key={p} value={p} />
          ))}
        </datalist>
        {answer &&
          (!byPicking(answer) ? (
            <p className="hint">This one was set up by hand. Choose a kind again to pick it here.</p>
          ) : answer.type === "text" ? (
            <SentenceEditor parts={sentenceParts(answer.text) ?? []} outputs={scalarOutputs(outputs)} onChange={(p) => onChange({ type: "text", text: sentenceText(p) })} />
          ) : (
            <Editor key={answer.type} a={answer} outputs={outputs} name={name} parts={parts} words={seen?.words ?? []} onChange={onChange} />
          ))}
      </div>
      {answer && (
        <aside className="am-try ae-see" aria-label="What they see">
          <h3>What {customers ? "customers" : "your people"} see</h3>
          {missing.length > 0 ? (
            <ul className="am-problems" role="status">
              {missing.map((m) => (
                <li key={m}>{m}</li>
              ))}
            </ul>
          ) : (
            <>
              {a && (
                <div className="am-wall">
                  <article className="tk-approval tk-slip ba-card" aria-label="The answer">
                    {a.type === "home" && a.title && <div className="ba-title">{a.title}</div>}
                    <AppFacts a={a} />
                    <AppButtons home={a.type === "home"} all={a.buttons ?? []} onButton={() => undefined} />
                  </article>
                </div>
              )}
              {seen?.note && <p className="am-problems one">{seen.note}</p>}
              {seen?.failed ? (
                <p className="hint">It can’t be drawn just now. What you pick is still kept.</p>
              ) : (
                seen && <p className="hint">{seen.run_at ? `From its last run, ${ago(seen.run_at).replace(/^(Just|Yest)/, (w) => w.toLowerCase())}.` : "With made-up values. Run it once to see your own."}</p>
              )}
            </>
          )}
        </aside>
      )}
    </div>
  );
}
