import { useState, type ReactNode } from "react";
import type { AnswerLine, Output } from "@sdk/wd";
import { Icon } from "../icons";
import { pickOf, pickValue, type Pick } from "../lib/toolbuild";

// The small parts "What should it say back?" is picked with (AnswerEditor,
// AnswerMore).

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
export function PickField({ label, outputs, value, onChange, words = "Words I type", placeholder }: { label: string; outputs: Output[]; value: Pick | undefined; onChange: (p: Pick | undefined) => void; words?: string; placeholder?: string }) {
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
        <option value="__words">{words}</option>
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
          placeholder={placeholder}
          onChange={(e) => {
            setTyped(e.target.value);
            onChange({ text: e.target.value });
          }}
        />
      )}
    </span>
  );
}

export function Remove({ what, onClick }: { what: string; onClick: () => void }) {
  return (
    <button type="button" className="ae-x" title="Remove" aria-label={`Remove ${what}`} onClick={onClick}>
      <Icon name="close" />
    </button>
  );
}

export function Add({ children, onClick, disabled }: { children: ReactNode; onClick: () => void; disabled?: boolean }) {
  return (
    <button type="button" className="link ae-add" onClick={onClick} disabled={disabled}>
      <Icon name="plus" />
      {children}
    </button>
  );
}

export const outName = (v?: string) => {
  const p = pickOf(v);
  return p && "output" in p ? p.output : "";
};

/** A card's lines: a word and a result each. */
export function Lines({ lines, most, outputs, onChange }: { lines: AnswerLine[]; most: number; outputs: Output[]; onChange: (l: AnswerLine[] | undefined) => void }) {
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
