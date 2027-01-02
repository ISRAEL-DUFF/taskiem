import { useEffect, useRef, useState, type ReactNode } from "react";
import type { Answer, AnswerButton, AnswerPart, AnswerShare, Output } from "@sdk/wd";
import { uploadFile } from "../api";
import { Icon } from "../icons";
import { ANSWER_PARTS, KIND_WORDS, buttonDoes, buttonWords, firstAnswer, partTitle, pickOf, pickValue, scalarOutputs, type Does } from "../lib/toolbuild";
import { Field, errorText } from "../ui";
import { Add, Lines, OutputSelect, PickField, Remove, outName } from "./AnswerBits";

// What any screen may have beside its facts (rich screens for workflow
// apps §3): a photo on top, up to four buttons, and a longer page it opens
// to. One thing at a time is open to change; the rest say in a line what
// they are.

/** A tool its buttons may open, with the fields of its form. */
export interface ToolOf {
  command: string;
  name: string;
  fields?: { name: string; title: string }[];
}

interface MoreProps {
  workflow: string;
  a: Answer;
  outputs: Output[];
  name: string;
  tools: ToolOf[];
  /** The websites the business proved. */
  sites: string[];
  /** For the business’s own people: nothing to share with a friend. */
  staff?: boolean;
  /** Said of the longer page before there is one. */
  noFull?: string;
  onChange: (a: Answer) => void;
  /** The fields of one part of the longer page. */
  part: (a: AnswerPart, onChange: (a: AnswerPart) => void) => ReactNode;
}

type Thing = "photo" | "buttons" | "full";

export function AnswerMore({ workflow, a, outputs, name, tools, sites, staff, noFull, onChange, part }: MoreProps) {
  const scalars = scalarOutputs(outputs);
  // One open at a time; the rest say in a line what they are.
  const [open, setOpen] = useState<Thing>();
  const fold = (k: Thing) => ({ open: open === k, onOpen: () => setOpen(open === k ? undefined : k) });
  const adds = (k: Thing, next: Answer) => () => {
    setOpen(k);
    onChange(next);
  };
  const said = (v?: string) => {
    const p = pickOf(v);
    return p ? ("output" in p ? outputs.find((o) => o.name === p.output)?.title : p.text) : undefined;
  };
  const without = (k: Thing) => onChange(Object.fromEntries(Object.entries(a).filter(([x]) => x !== k)) as unknown as Answer);
  const buttons = a.buttons ?? [];
  const setButtons = (next: AnswerButton[]) => (next.length ? onChange({ ...a, buttons: next }) : without("buttons"));
  // A picture takes a while to send: it goes on the answer as it is by then,
  // and not where the photo was taken off or changed meanwhile.
  const now = useRef<{ a: Answer; onChange: MoreProps["onChange"] } | undefined>(undefined);
  useEffect(() => {
    now.current = { a, onChange };
  });
  useEffect(() => () => void (now.current = undefined), []);
  const sent = (was: string, url: string) => {
    const n = now.current;
    if (n?.a.photo && n.a.photo.value === was) n.onChange({ ...n.a, photo: { ...n.a.photo, value: url } });
  };
  return (
    <div className="ae-more">
      <h3>More on it</h3>
      <More
        icon="image"
        title="A photo"
        hint="One picture on top"
        says={a.photo && (said(a.photo.words) || "Say what it shows")}
        {...fold("photo")}
        onAdd={adds("photo", { ...a, photo: { value: "", words: "" } })}
        onRemove={() => without("photo")}
      >
        {a.photo && <PhotoFields workflow={workflow} photo={a.photo} outputs={scalars} sites={sites} onSent={sent} onChange={(photo) => onChange({ ...a, photo })} />}
      </More>
      <More
        icon="tap"
        title="Buttons"
        hint={staff ? "Up to four: call a number, open your website, or open another tool" : "Up to four: call you, open your website, share it, or open another tool"}
        says={buttons.length > 0 && (buttons.map((b) => b.label).filter(Boolean).join(", ") || "A new button")}
        {...fold("buttons")}
        onAdd={adds("buttons", { ...a, buttons: [{ label: "", call: "" }] })}
      >
        <ButtonRows staff={staff} all={buttons} most={4} outputs={scalars} tools={tools} sites={sites} title={"title" in a && a.title ? a.title : name} onChange={setButtons} />
      </More>
      <More
        icon="eye"
        title="A longer page"
        hint={noFull ?? "Open shows more, one part under another"}
        says={a.full && (a.full.sections.map((x) => partTitle(x, outputs)).join(", ") || "Nothing in it yet")}
        {...fold("full")}
        onAdd={adds("full", { ...a, full: { title: "title" in a && a.title ? a.title : name, sections: [] } })}
        onRemove={() => without("full")}
      >
        {a.full && <FullFields full={a.full} outputs={outputs} name={name} onChange={(full) => onChange({ ...a, full })} part={part} />}
      </More>
    </div>
  );
}

interface ThingProps {
  icon: string;
  title: string;
  hint: string;
  /** What it is, once it has it. */
  says?: string | false;
  open: boolean;
  onAdd: () => void;
  onOpen: () => void;
  onRemove?: () => void;
  children: ReactNode;
}

/** One of the things it may have: a line to add it, then what it is, and
 * what fills it when that is open. */
function More({ icon, title, hint, says, open, onAdd, onOpen, onRemove, children }: ThingProps) {
  const words = (
    <>
      <Icon name={icon} />
      <span>
        <b>{title}</b>
        {!open && <span className="hint">{says || hint}</span>}
      </span>
    </>
  );
  return (
    <section className={says ? "ae-thing on" : "ae-thing"} aria-label={title}>
      <div className="ae-thing-head">
        {says ? (
          <button type="button" className="ae-row-open" aria-expanded={open} onClick={onOpen}>
            {words}
          </button>
        ) : (
          <div className="ae-row-open">{words}</div>
        )}
        {says ? (
          onRemove && <Remove what={title.toLowerCase()} onClick={onRemove} />
        ) : (
          <button type="button" className="link" onClick={onAdd} aria-label={`Add ${title.toLowerCase()}`}>
            Add
          </button>
        )}
      </div>
      {says && open && <div className="ae-thing-in">{children}</div>}
    </section>
  );
}

type Photo = NonNullable<Answer["photo"]>;

function PhotoFields({ workflow, photo, outputs, sites, onSent, onChange }: { workflow: string; photo: Photo; outputs: Output[]; sites: string[]; /** One is kept: where the photo was when it was chosen, and its address. */ onSent: (was: string, url: string) => void; onChange: (p: Photo) => void }) {
  const given = pickOf(photo.value);
  const [own, setOwn] = useState(!!given && "text" in given);
  const [typed, setTyped] = useState<boolean>();
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string>();
  const file = useRef<HTMLInputElement>(null);
  const keep = (f: File | undefined) => {
    if (!f) return;
    setBusy(true);
    setProblem(undefined);
    uploadFile<{ url: string }>(`/v1/workflows/${encodeURIComponent(workflow)}/answer-photo`, f)
      .then((r) => {
        setTyped(false);
        onSent(photo.value, r.url);
      })
      .catch((e: unknown) => setProblem(errorText(e)))
      .finally(() => setBusy(false));
  };
  const link = given && "text" in given ? given.text : "";
  // An address being typed is not a picture kept yet, whatever it says so far.
  const kept = !!link && !(typed ?? sites.some((s) => link.startsWith(`https://${s}/`)));
  return (
    <>
      <Field label="Which picture?" hint={own ? "The same one every time. Kept in Taskiem, or on your own website." : "A result with a photo in it, such as a table’s photo column."}>
        <select
          aria-label="Which picture?"
          value={own ? "__own" : outName(photo.value)}
          onChange={(e) => {
            const mine = e.target.value === "__own";
            setOwn(mine);
            onChange({ ...photo, value: mine || !e.target.value ? "" : pickValue({ output: e.target.value }) });
          }}
        >
          <option value="">Choose…</option>
          <option value="__own">One I choose now</option>
          {outputs.map((o) => (
            <option key={o.name} value={o.name}>
              {o.title}
            </option>
          ))}
        </select>
      </Field>
      {own && (
        <div className="ae-own">
          {kept && <img src={photoPath(workflow, link)} alt="" />}
          <button type="button" className="small" disabled={busy} onClick={() => file.current?.click()}>
            {busy ? "Sending…" : kept ? "Change it" : "Choose a picture"}
          </button>
          <input ref={file} type="file" accept="image/jpeg,image/png,image/webp" hidden aria-label="A picture" onChange={(e) => keep(e.target.files?.[0])} />
          {sites.length > 0 && !kept && <input aria-label="Or its address on your website" placeholder={`or https://${sites[0]}/…`} value={link} onChange={(e) => {
            setTyped(true);
            onChange({ ...photo, value: pickValue({ text: e.target.value }) });
          }} />}
        </div>
      )}
      {problem && (
        <p className="error" role="alert">
          {problem}
        </p>
      )}
      <Field label="What it shows" hint="Read out to people who can’t see it.">
        <PickField label="What it shows" outputs={outputs} value={pickOf(photo.words)} placeholder="A navy blue agbada" onChange={(p) => onChange({ ...photo, words: pickValue(p) })} />
      </Field>
    </>
  );
}

/** Where the picture of the answer being made is read from. */
export const photoPath = (workflow: string, link: string) => `/v1/workflows/${encodeURIComponent(workflow)}/answer-photo?src=${encodeURIComponent(link)}`;

const DOES: { value: Does; label: string }[] = [
  { value: "call", label: "Calls a number" },
  { value: "link", label: "Opens a page on my website" },
  { value: "share", label: "Shares a card with a friend" },
  { value: "tool", label: "Opens another tool" },
];

interface ButtonsProps {
  all: AnswerButton[];
  most: number;
  outputs: Output[];
  tools: ToolOf[];
  sites: string[];
  title: string;
  /** The ones of a card that is shared: a friend's own, so a tool or a page. */
  shared?: boolean;
  staff?: boolean;
  onChange: (all: AnswerButton[]) => void;
}

function ButtonRows(p: ButtonsProps) {
  const [open, setOpen] = useState(() => p.all.findIndex((b) => !b.label));
  return (
    <>
      <ul className="ae-rows">
        {p.all.map((b, i) => (
          <li key={i} className={open === i ? "open" : undefined}>
            <div className="ae-row">
              <button type="button" className="ae-row-open" aria-expanded={open === i} onClick={() => setOpen(open === i ? -1 : i)}>
                <b>{b.label || "A new button"}</b>
                <span className="hint">{buttonWords(b, p.tools)}</span>
              </button>
              <Remove
                what={b.label || `button ${i + 1}`}
                onClick={() => {
                  setOpen(-1);
                  p.onChange(p.all.filter((_, j) => j !== i));
                }}
              />
            </div>
            {open === i && <ButtonFields {...p} b={b} onButton={(x) => p.onChange(p.all.map((y, j) => (j === i ? x : y)))} />}
          </li>
        ))}
      </ul>
      {p.all.length < p.most && (
        <Add
          onClick={() => {
            setOpen(p.all.length);
            p.onChange([...p.all, p.shared ? { label: "", tool: p.tools[0]?.command ?? "" } : { label: "", call: "" }]);
          }}
        >
          Add a button
        </Add>
      )}
    </>
  );
}

function ButtonFields({ b, outputs, tools, sites, title, shared, staff, onButton }: ButtonsProps & { b: AnswerButton; onButton: (b: AnswerButton) => void }) {
  const does = buttonDoes(b);
  const label = b.label;
  const turn = (d: Does) =>
    onButton(
      d === "call"
        ? { label: label || "Call us", call: "" }
        : d === "link"
          ? { label: label || "See our website", link: sites[0] ? `https://${sites[0]}/` : "" }
          : d === "share"
            ? { label: label || "Show a friend", share: { title, buttons: [{ label: "See it", tool: tools[0]?.command ?? "" }] } }
            : { label: label || (tools[0]?.name ?? "").slice(0, 24), tool: tools[0]?.command ?? "" },
    );
  const tool = "tool" in b ? tools.find((t) => t.command === b.tool) : undefined;
  return (
    <div className="ae-row-in">
      <div className="ae-two">
        <Field label="What it says">
          <input aria-label="What it says" maxLength={24} value={label} onChange={(e) => onButton({ ...b, label: e.target.value })} />
        </Field>
        <Field label="What it does">
          <select aria-label="What it does" value={does} onChange={(e) => turn(e.target.value as Does)}>
            {DOES.filter((d) => d.value === does || (shared ? d.value === "tool" || d.value === "link" : !staff || d.value !== "share")).map((d) => (
              <option key={d.value} value={d.value}>
                {d.label}
              </option>
            ))}
          </select>
        </Field>
      </div>
      {"call" in b && (
        <Field label="The number" hint="Your business’s own number.">
          <input aria-label="The number" type="tel" inputMode="tel" placeholder="0803 123 4567" value={b.call} onChange={(e) => onButton({ ...b, call: e.target.value })} />
        </Field>
      )}
      {"link" in b && (
        <Field label="The page" hint={sites.length ? `On ${sites.join(" or ")}.` : "You have not proved a website is yours yet. Do that under Website first."}>
          <PickField label="The page" words="An address I type" outputs={outputs} value={pickOf(b.link)} placeholder="https://" onChange={(v) => onButton({ ...b, link: pickValue(v) })} />
        </Field>
      )}
      {"tool" in b && (
        <>
          <Field label="Which one?" hint={tools.length ? undefined : staff ? "You have no other tool yet." : "No other tool is for customers yet."}>
            <select aria-label="Which one?" value={b.tool} onChange={(e) => onButton({ label, tool: e.target.value })}>
              <option value="">Choose…</option>
              {!tool && b.tool && <option value={b.tool}>/{b.tool}</option>}
              {tools.map((t) => (
                <option key={t.command} value={t.command}>
                  {t.name}
                </option>
              ))}
            </select>
          </Field>
          {!!tool?.fields?.length && (
            <fieldset className="sf-choices">
              <legend>Filled in for them</legend>
              {tool.fields.map((f) => (
                <span className="ae-line fill" key={f.name}>
                  <span>{f.title}</span>
                  <OutputSelect
                    label={f.title}
                    outputs={outputs}
                    none="They type it"
                    value={outName(typeof b.inputs?.[f.name] === "string" ? (b.inputs[f.name] as string) : undefined)}
                    onChange={(n) => {
                      const inputs = Object.fromEntries(Object.entries(b.inputs ?? {}).filter(([x]) => x !== f.name));
                      if (n) inputs[f.name] = pickValue({ output: n });
                      onButton({ label, tool: b.tool, ...(Object.keys(inputs).length ? { inputs } : {}) });
                    }}
                  />
                </span>
              ))}
            </fieldset>
          )}
        </>
      )}
      {"share" in b && <ShareFields share={b.share} outputs={outputs} tools={tools} sites={sites} onChange={(share) => onButton({ ...b, share })} />}
    </div>
  );
}

/** The card a person sends a friend. */
function ShareFields({ share, outputs, tools, sites, onChange }: { share: AnswerShare; outputs: Output[]; tools: ToolOf[]; sites: string[]; onChange: (s: AnswerShare) => void }) {
  return (
    <>
      <p className="hint">They send this card in one of their chats. Leave out anything a friend should not see.</p>
      <Field label="Its title">
        <PickField label="The card’s title" outputs={outputs} value={pickOf(share.title)} onChange={(p) => onChange({ ...share, title: pickValue(p) })} />
      </Field>
      <Field label="Words under it">
        <PickField label="The card’s words" outputs={outputs} value={pickOf(share.sub)} onChange={(p) => onChange({ ...share, sub: pickValue(p) || undefined })} />
      </Field>
      <Lines lines={share.lines ?? []} most={8} outputs={outputs} onChange={(lines) => onChange({ ...share, lines })} />
      <fieldset className="sf-choices">
        <legend>What a friend can press</legend>
        <ButtonRows all={share.buttons} most={2} shared outputs={outputs} tools={tools} sites={sites} title="" onChange={(x) => onChange({ ...share, buttons: x as AnswerShare["buttons"] })} />
      </fieldset>
    </>
  );
}

type Full = NonNullable<Answer["full"]>;

function FullFields({ full, outputs, name, onChange, part }: { full: Full; outputs: Output[]; name: string; onChange: (f: Full) => void; part: MoreProps["part"] }) {
  const [open, setOpen] = useState(-1);
  const scalars = scalarOutputs(outputs);
  const at = full.sections;
  const set = (sections: AnswerPart[]) => onChange({ ...full, sections });
  const swap = (i: number, j: number) => {
    const next = [...at];
    const [x] = next.splice(i, 1);
    if (x) next.splice(j, 0, x);
    setOpen(open === i ? j : open === j ? i : open);
    set(next);
  };
  const kinds = (Object.keys(KIND_WORDS) as AnswerPart["type"][]).filter((k) => k !== "home");
  return (
    <>
      <div className="ae-two">
        <Field label="Its title">
          <PickField label="The page’s title" outputs={scalars} value={pickOf(full.title)} onChange={(p) => onChange({ ...full, title: pickValue(p) || name })} />
        </Field>
        <Field label="Words under it">
          <PickField label="The page’s words" outputs={scalars} value={pickOf(full.sub)} onChange={(p) => onChange({ ...full, sub: pickValue(p) || undefined })} />
        </Field>
      </div>
      <fieldset className="sf-choices">
        <legend>Its parts, one under another</legend>
        <ol className="ae-rows">
          {at.map((x, i) => (
            <li key={i} className={open === i ? "open" : undefined}>
              <div className="ae-row">
                <button type="button" className="ae-row-open" aria-expanded={open === i} onClick={() => setOpen(open === i ? -1 : i)}>
                  <b>{partTitle(x, outputs)}</b>
                  <span className="hint">{KIND_WORDS[x.type]}</span>
                </button>
                {at.length > 1 && (
                  <button type="button" className="ae-x" disabled={i === 0} title="Move up" aria-label={`Move part ${i + 1} up`} onClick={() => swap(i, i - 1)}>
                    <Icon name="arrow-up" />
                  </button>
                )}
                <Remove
                  what={`part ${i + 1}`}
                  onClick={() => {
                    setOpen(-1);
                    set(at.filter((_, j) => j !== i));
                  }}
                />
              </div>
              {open === i && <div className="ae-row-in">{part(x, (y) => set(at.map((z, j) => (j === i ? y : z))))}</div>}
            </li>
          ))}
        </ol>
        {at.length < ANSWER_PARTS && (
          <select
            className="ae-add-part"
            aria-label="Add a part"
            value=""
            onChange={(e) => {
              if (!e.target.value) return;
              setOpen(at.length);
              set([...at, firstAnswer(e.target.value as AnswerPart["type"], outputs, name)]);
            }}
          >
            <option value="">Add a part…</option>
            {kinds.map((k) => (
              <option key={k} value={k}>
                {KIND_WORDS[k]}
              </option>
            ))}
          </select>
        )}
      </fieldset>
    </>
  );
}
