import { useState } from "react";
import type { Answer, Output, Tool, WorkflowDefinition } from "@sdk/wd";
import type { Problem } from "../api";
import { ValuePicker } from "../canvas/PlainPickers";
import type { Source } from "../lib/plaincanvas";
import { careWords } from "../lib/toolanswer";
import { commandProblem, firstAnswer, newTool, outputName, shownToCustomers, suggestCommand, toolProblem } from "../lib/toolbuild";
import { Field } from "../ui";
import { AnswerEditor } from "./AnswerEditor";

// "Use it from chat" (made tools §13), in the builder's Settings beside
// Who can start it: a workflow started by hand becomes one of the
// business's tools. Its name, the word that calls it (/expense), what it
// is for, and What should it say back?: a sentence, a card or a list,
// filled by picking from what the workflow gives back. It writes the
// definition's tool block, and takes it away when switched off.

/** Adds an output from a step's value: what the tool can then show. */
function AddOutput({ sources, taken, onAdd }: { sources: Source[]; taken: string[]; onAdd: (o: Output) => void }) {
  const [title, setTitle] = useState("");
  const [value, setValue] = useState("");
  const src = sources.find((s) => s.expr === value);
  return (
    <div className="row" data-testid="tool-add-output">
      <Field label="What it is called">
        <input value={title} placeholder="Total spent" onChange={(e) => setTitle(e.target.value)} />
      </Field>
      <Field label="Where it comes from">
        <ValuePicker label="Where it comes from" sources={sources} value={value} onChange={setValue} />
      </Field>
      <button
        type="button"
        disabled={!title.trim() || !value}
        onClick={() => {
          onAdd({
            name: outputName(title, taken),
            type: src?.number ? "number" : "string",
            title: title.trim(),
            description: title.trim(),
            value: value as `=${string}`,
          });
          setTitle("");
          setValue("");
        }}
      >
        Add it
      </button>
    </div>
  );
}

/** The tool block of a definition, as the builder edits it. */
export function UseFromChat({
  workflow,
  def,
  onChange,
  problems,
  sources,
  care,
}: {
  workflow: string;
  def: WorkflowDefinition;
  onChange: (d: WorkflowDefinition) => void;
  /** The validator's and the last publish's problems. */
  problems: Problem[];
  /** Values of the workflow's steps, to give back. */
  sources: Source[];
  /** How careful the published version is (tool_care). */
  care?: string;
}) {
  const tool = def.tool;
  const manual = def.trigger.type === "manual";
  const outputs = def.outputs ?? [];
  const set = (t: Tool | undefined) => {
    const next = { ...def } as WorkflowDefinition;
    if (t) next.tool = t;
    else delete next.tool;
    onChange(next);
  };
  const patch = (p: Partial<Tool>) => tool && set({ ...tool, ...p });
  const mine = problems.filter((p) => p.path.startsWith("/tool") || (tool && (p.path.startsWith("/outputs") || p.path === "/inputs")));
  const bad = tool ? commandProblem(tool.command) : undefined;
  const addOutput = (o: Output) => {
    const next = { ...def, outputs: [...outputs, o] } as WorkflowDefinition;
    // What gives back is called with inputs, even none.
    if (!next.inputs?.schema) next.inputs = { schema: { type: "object", properties: {} } };
    if (next.tool && !next.tool.answer) {
      const answer = firstAnswer("text", next.tool.for === "customers" ? [o] : (next.outputs ?? []), next.tool.name);
      next.tool = { ...next.tool, answer };
      if (next.tool.for === "customers") next.outputs = shownToCustomers(next.outputs ?? [], answer) as WorkflowDefinition["outputs"];
    }
    onChange(next);
  };
  /** The results customers see only because they are picked here. */
  const [marked, setMarked] = useState<string[]>([]);
  const setAnswer = (answer: Answer | undefined) => {
    if (!tool) return;
    const next = { ...def, tool: { ...tool, answer } } as WorkflowDefinition;
    if (answer && tool.for === "customers") {
      // One marked only by being picked here is the business's own again
      // once it is not shown.
      const mine = outputs.map((o) => {
        if (!marked.includes(o.name)) return o;
        return { ...o, public: undefined };
      });
      const now = shownToCustomers(mine, answer);
      setMarked(now.filter((o, i) => o.public && !mine[i]?.public).map((o) => o.name));
      next.outputs = now as WorkflowDefinition["outputs"];
    }
    onChange(next);
  };
  return (
    <section className="use-from-chat" aria-labelledby="use-from-chat-h" data-testid="use-from-chat">
      <h2 id="use-from-chat-h">Use it from chat</h2>
      {!manual && !tool ? (
        <p className="hint">Only a workflow you start by hand can be used from chat.</p>
      ) : (
        <label className="switch-line">
          <input type="checkbox" role="switch" checked={!!tool} onChange={(e) => set(e.target.checked ? newTool(def.name, outputs, def.description) : undefined)} />
          <span>Use it from chat</span>
        </label>
      )}
      <p className="hint">{tool?.for === "customers" ? "Your customers ask for it in your app, and it answers there." : "Your people call it from the chat by a word, like /my-expense, and it answers there."}</p>
      {tool && !manual && <p className="error" role="alert">Only a workflow you start by hand can be used from chat. Change when it runs, or switch this off.</p>}
      {tool && (
        <>
          <Field label="Its name" hint="What its tile is called.">
            <input
              value={tool.name}
              maxLength={40}
              onChange={(e) => {
                const name = e.target.value;
                // The command follows the name until it is changed by hand.
                patch(tool.command === suggestCommand(tool.name) ? { name, command: suggestCommand(name) } : { name });
              }}
            />
          </Field>
          <Field label="The word to call it by" hint={bad ?? `Typed as /${tool.command}. Small letters, numbers and dashes.`}>
            <input value={tool.command} maxLength={24} aria-invalid={!!bad} onChange={(e) => patch({ command: e.target.value.toLowerCase().replace(/\s+/g, "-") })} />
          </Field>
          <Field label="What it is for" hint="One line under its tile.">
            <input value={tool.about} maxLength={120} placeholder="Record money spent, with what it was for" onChange={(e) => patch({ about: e.target.value })} />
          </Field>
          {outputs.length === 0 ? (
            <div className="notice" role="note" data-testid="tool-no-outputs">
              <p>
                <strong>Say what it gives back first.</strong> Until then it answers with how its run ended. Add a value from its steps here
                {sources.length === 0 ? " once it has steps that give one" : ""}; all it gives back is under Advanced too.
              </p>
              {sources.length > 0 && <AddOutput sources={sources} taken={[]} onAdd={addOutput} />}
            </div>
          ) : (
            <>
              <AnswerEditor workflow={workflow} answer={tool.answer} outputs={outputs} name={tool.name} audience={tool.for} noFull={care && care !== "answers" ? "Only for a tool that just looks things up" : undefined} onChange={setAnswer} theirs={tool.for !== "customers" ? outputs : outputs.filter((o) => o.public && !marked.includes(o.name))} />
              {sources.length > 0 && (
                <details>
                  <summary>Give back another value</summary>
                  <AddOutput sources={sources} taken={outputs.map((o) => o.name)} onAdd={addOutput} />
                </details>
              )}
            </>
          )}
          {mine.length > 0 && (
            <ul className="error" role="alert" data-testid="tool-problems">
              {mine.map((p, i) => (
                <li key={i}>{toolProblem(p)}</li>
              ))}
            </ul>
          )}
          {care && (
            <p className="hint" data-testid="tool-care">
              As published: <strong>{careWords(care)}</strong>.{" "}
              {care === "answers"
                ? "Its steps only read, so it answers without asking. An owner can make it always ask on its page."
                : care === "step_up"
                  ? "It moves money, so it asks yes and a passkey."
                  : "Its steps change things, so it shows what will run and asks yes."}
            </p>
          )}
        </>
      )}
    </section>
  );
}
