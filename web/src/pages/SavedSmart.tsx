import { useState } from "react";
import { get, post, put } from "../api";
import { toast } from "../toast";
import { ErrorBox, Field, Items, Modal, Row, useAction } from "../ui";
import { useConfirm, type Ask } from "./ConfirmSheet";
import { AccountSheet, ThingSheet } from "./Saved";
import { AddToSmartoSheet } from "./SmartoCard";
import {
  cleanName,
  groupOfferWords,
  KIND_WORDS,
  labelProblem,
  nameBackQuestion,
  nameProblem,
  partsByKind,
  partsIn,
  partsLabelled,
  partsMain,
  partsWithout,
  savedBase,
  savedSub,
  type GroupOffer,
  type NameBack,
  type SavedKind,
  type SavedList,
  type SavedPart,
  type SavedPartIn,
  type SavedThing,
} from "../lib/saved";

// Smartos (docs/spec/saved-smart-objects.md, phase 1 on the web): one
// name for several of the owner's saved things. Its sheet lists the parts
// (each with its label, Main on the main one of its kind), and changes
// them; the group offer comes when something is saved under a taken name.

const partIcon = (kind: string) => KIND_WORDS[kind as SavedKind]?.icon ?? "box";

/** One part left in a Smarto: ask whether it takes the Smarto's name
 * back; on Yes, the Smarto goes and the part is called by its name. */
export async function offerNameBack(confirm: (a: Ask) => Promise<boolean>, mine: boolean, nb: NameBack, smart: string, part: string): Promise<boolean> {
  const yes = await confirm({ title: nameBackQuestion(part, nb.name), body: `@${part} is then called @${nb.name} again, as before they were grouped.`, ok: "Yes" });
  if (!yes) return false;
  await post(`${savedBase(mine)}/${encodeURIComponent(smart)}/ungroup`, { name_to: nb.part });
  toast(`@${part} is @${nb.name} again`);
  return true;
}

/** The kinds whose details are changed from a Smarto's sheet, on the Saved
 * page's own forms. */
const CHANGES: string[] = ["bank_account", "person", "place", "text", "provider_account"];

/** A Smarto's sheet: its parts, and (to those who change it) Make main,
 * Change, Rename label, Remove from, Add something new, Add a part,
 * Change the name and Ungroup. */
export function SmartSheet({ mine, smart, others: given, onClose, onChanged }: { mine: boolean; smart: SavedThing; others: SavedThing[]; onClose: () => void; onChanged: () => void }) {
  const base = savedBase(mine);
  const [cur, setCur] = useState(smart);
  const [labelling, setLabelling] = useState<SavedPart>();
  const [adding, setAdding] = useState(false);
  const [naming, setNaming] = useState(false);
  const [addingNew, setAddingNew] = useState(false);
  const [changing, setChanging] = useState<{ thing: SavedThing; checks: boolean }>();
  const [others, setOthers] = useState(given);
  const act = useAction();
  const sure = useConfirm();
  const parts = cur.parts ?? [];
  const at = `@${cur.name}`;
  const manage = cur.to_change;

  /** Sets the parts; what the server answers after. */
  const setParts = (next: SavedPartIn[], done: string) =>
    act.run(async () => {
      const r = await put<{ saved?: SavedThing; removed?: boolean; name_back?: NameBack }>(`${base}/${encodeURIComponent(cur.id)}/parts`, { parts: next });
      onChanged();
      if (r.removed) {
        toast(`${at} held nothing more, so it was removed`);
        onClose();
        return;
      }
      if (r.saved) setCur(r.saved);
      if (r.name_back) {
        const part = r.saved?.parts?.find((p) => p.id === r.name_back?.part)?.name ?? "";
        if (await offerNameBack(sure.confirm, mine, r.name_back, cur.id, part)) {
          onChanged();
          onClose();
        }
      }
    }, done);

  /** The Smarto and the owner's saved things as they are now. */
  const read = async () => {
    onChanged();
    const got = await get<SavedList>(base);
    setCur((was) => got.saved.find((x) => x.id === was.id) ?? was);
    setOthers(got.saved.filter((x) => x.id !== cur.id));
  };
  /** A part's own details (a new number, another bank), on the form the
   * Saved page changes it with. */
  const change = (p: SavedPart) =>
    act.run(async () => {
      const got = await get<SavedList>(base);
      const thing = got.saved.find((x) => x.id === p.id);
      if (thing) setChanging({ thing, checks: got.can_check === true });
    }, false);
  const changed = () => {
    setChanging(undefined);
    void act.run(read, false);
  };

  const ungroup = async () => {
    const yes = await sure.confirm({ title: `Ungroup ${at}?`, body: `Its things stay saved under their own names. The name ${at} is free again.`, ok: "Ungroup", danger: true });
    if (!yes) return;
    const ok = await act.run(() => post(`${base}/${encodeURIComponent(cur.id)}/ungroup`, {}), `${at} ungrouped`);
    if (ok) {
      onChanged();
      onClose();
    }
  };

  const held = new Set(parts.map((p) => p.id));
  const free = others.filter((x) => x.kind !== "smart" && !held.has(x.id));
  // In place of the Smarto's sheet, and back to it.
  if (addingNew)
    return <AddToSmartoSheet mine={mine} name={cur.name} title={cur.title} onClose={() => setAddingNew(false)} onAdded={() => (setAddingNew(false), void act.run(read, false))} />;
  return (
    <Modal title={at} onClose={onClose}>
      <div data-testid="smart-sheet">
        <p className="hint">
          {cur.title}: one name for {parts.length === 1 ? "1 saved thing" : `${parts.length} saved things`}. Each request takes the one it needs. When two fit, you are asked which; automations take the one marked Main.
        </p>
        <Items label={`What ${at} holds`}>
          {partsByKind(parts).map((p) => (
            <Row
              key={p.id}
              icon={partIcon(p.kind)}
              title={p.label}
              side={p.main ? <span className="badge sf-status ok">Main</span> : undefined}
              sub={<span className="sub">{savedSub(p)}</span>}
              testid="smart-part"
              attrs={{ "data-name": p.name }}
            >
              {manage && (
                <>
                  {!p.main && (
                    <button type="button" className="small" disabled={act.busy} onClick={() => void setParts(partsMain(parts, p.id), `${p.label} is the main one now`)}>
                      Make main<span className="sr-only"> {p.label}</span>
                    </button>
                  )}
                  {CHANGES.includes(p.kind) && (
                    <button type="button" className="small" disabled={act.busy} onClick={() => void change(p)}>
                      Change<span className="sr-only"> {p.label}</span>
                    </button>
                  )}
                  <button type="button" className="small" disabled={act.busy} onClick={() => setLabelling(p)}>
                    Rename label<span className="sr-only"> {p.label}</span>
                  </button>
                  <button type="button" className="small danger" disabled={act.busy} onClick={() => void setParts(partsWithout(parts, p.id), `${p.label} taken out of ${at}`)}>
                    Remove from {at}
                    <span className="sr-only"> {p.label}</span>
                  </button>
                </>
              )}
            </Row>
          ))}
        </Items>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          {manage && (
            <>
              <button type="button" className="primary" disabled={act.busy} onClick={() => setAddingNew(true)} data-testid="smart-add-new">
                Add something new
              </button>
              <button type="button" disabled={act.busy || free.length === 0} onClick={() => setAdding(true)} data-testid="smart-add-part">
                Add a part
              </button>
              <button type="button" disabled={act.busy} onClick={() => setNaming(true)} data-testid="smart-rename">
                Change the name
              </button>
              <button type="button" className="danger" disabled={act.busy} onClick={() => void ungroup()} data-testid="smart-ungroup">
                Ungroup
              </button>
            </>
          )}
          <button type="button" onClick={onClose}>
            Close
          </button>
        </div>
      </div>
      {changing &&
        (changing.thing.kind === "bank_account" ? (
          <AccountSheet mine={mine} checks={changing.checks} thing={changing.thing} onClose={() => setChanging(undefined)} onSaved={changed} />
        ) : (
          <ThingSheet mine={mine} kind={changing.thing.kind as Exclude<SavedKind, "bank_account">} thing={changing.thing} onClose={() => setChanging(undefined)} onSaved={changed} />
        ))}
      {labelling && (
        <LabelSheet
          part={labelling}
          onClose={() => setLabelling(undefined)}
          onSave={(label) => {
            setLabelling(undefined);
            void setParts(partsLabelled(parts, labelling.id, label), `Label changed to ${label.trim()}`);
          }}
        />
      )}
      {naming && (
        <NameSheet
          smart={cur}
          onClose={() => setNaming(false)}
          save={async (body) => {
            const r = await put<{ saved: SavedThing }>(`${base}/${encodeURIComponent(cur.id)}`, body);
            setCur(r.saved);
            setNaming(false);
            onChanged();
          }}
        />
      )}
      {adding && (
        <Modal title={`Add to ${at}`} onClose={() => setAdding(false)}>
          <Items label={`What to add to ${at}`}>
            {free.map((x) => (
              <Row key={x.id} icon={partIcon(x.kind)} title={x.title} sub={<span className="sub">{savedSub(x)}</span>} testid="smart-pick">
                <button
                  type="button"
                  className="small"
                  disabled={act.busy}
                  onClick={() => {
                    setAdding(false);
                    void setParts([...partsIn(parts), { id: x.id }], `@${x.name} added to ${at}`);
                  }}
                >
                  Add<span className="sr-only"> @{x.name}</span>
                </button>
              </Row>
            ))}
          </Items>
          <div className="row-actions">
            <button type="button" onClick={() => setAdding(false)}>
              Cancel
            </button>
          </div>
        </Modal>
      )}
      {sure.node}
    </Modal>
  );
}

/** What a Smarto is called: its title, and the @name it is called up by. */
function NameSheet({ smart, onClose, save }: { smart: SavedThing; onClose: () => void; save: (body: { title: string; name: string }) => Promise<void> }) {
  const [title, setTitle] = useState(smart.title);
  const [name, setName] = useState(smart.name);
  const act = useAction();
  const [problem, setProblem] = useState<string>();
  return (
    <Modal title={`Change the name of @${smart.name}`} onClose={onClose}>
      <form
        data-testid="smart-name"
        onSubmit={(e) => {
          e.preventDefault();
          const p = (title.trim() ? null : "Give it a title, like Mum or Bola Stores.") ?? nameProblem(name);
          setProblem(p ?? undefined);
          if (!p) void act.run(() => save({ title: title.trim(), name: cleanName(name) }), `It is @${cleanName(name)} now`);
        }}
      >
        <Field label="Title" hint="How it is shown, such as Adeyemi.">
          <input value={title} maxLength={80} onChange={(e) => setTitle(e.target.value)} required />
        </Field>
        <Field label="Name to call it up by" hint="Such as @adeyemi. What it holds keeps its own names.">
          <input value={name} maxLength={33} autoCapitalize="none" autoComplete="off" onChange={(e) => setName(e.target.value)} required />
        </Field>
        {problem && (
          <p className="error" role="alert">
            {problem}
          </p>
        )}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="submit" className="primary" disabled={act.busy}>
            Save
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** A part's new label: 1 to 20 letters. */
function LabelSheet({ part, onClose, onSave }: { part: SavedPart; onClose: () => void; onSave: (label: string) => void }) {
  const [label, setLabel] = useState(part.label);
  const [problem, setProblem] = useState<string>();
  return (
    <Modal title={`Rename ${part.label}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const p = labelProblem(label);
          setProblem(p ?? undefined);
          if (!p) onSave(label);
        }}
      >
        <Field label="Label" hint="What it is called in here, like GTB, Opay or home.">
          <input value={label} maxLength={20} onChange={(e) => setLabel(e.target.value)} required />
        </Field>
        {problem && (
          <p className="error" role="alert">
            {problem}
          </p>
        )}
        <div className="row-actions">
          <button type="submit" className="primary">
            Save label
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** The group offer: what was being saved has a name already taken. Group
 * saves it under its own name and groups both under the name; Choose
 * another name goes back to the form. */
export function GroupOfferSheet({
  mine,
  offer,
  body,
  title,
  onBack,
  onGrouped,
}: {
  mine: boolean;
  offer: GroupOffer;
  /** What was being saved, as POST /v1/saved took it. */
  body: Record<string, unknown>;
  title: string;
  onBack: () => void;
  onGrouped: (out: { saved: SavedThing; added: SavedThing; check_problem?: string }) => void;
}) {
  const act = useAction();
  const w = groupOfferWords(offer, title, String(body.kind ?? ""));
  const group = () =>
    void act.run(async () => {
      const out = await post<{ saved: SavedThing; added: SavedThing; check_problem?: string }>(`${savedBase(mine)}/group`, { name: offer.name, saved: body });
      onGrouped(out);
    }, `@${offer.name} now holds ${offer.holder.kind === "smart" ? "this too" : "both"}`);
  return (
    <Modal title={w.title} onClose={onBack}>
      <div data-testid="group-offer">
        <p>{w.body}</p>
        <Items label="The names each keeps">
          {w.names.map((n) => (
            <Row key={n.name} icon={partIcon(n.kind)} title={n.name} sub={<span className="sub">{n.what}</span>} />
          ))}
        </Items>
        <p className="hint">@{offer.name} then gives each request the one it needs.</p>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" className="primary" disabled={act.busy} onClick={group} data-testid="group-yes">
            {act.busy ? "Grouping…" : "Group"}
          </button>
          <button type="button" onClick={onBack}>
            Choose another name
          </button>
        </div>
      </div>
    </Modal>
  );
}

/** Make a Smarto from things already saved: a name, a title, and two or
 * more of the owner's things. */
export function MakeSmartSheet({ mine, things, onClose, onSaved }: { mine: boolean; things: SavedThing[]; onClose: () => void; onSaved: () => void }) {
  const [name, setName] = useState("");
  const [title, setTitle] = useState("");
  const [picked, setPicked] = useState<string[]>([]);
  const [problem, setProblem] = useState<string>();
  const act = useAction();
  const choices = things.filter((x) => x.kind !== "smart");
  const save = () => {
    const p = nameProblem(name) ?? (title.trim() ? null : "Give it a title, like Adeyemi.") ?? (picked.length < 2 ? "Choose two or more saved things." : null);
    setProblem(p ?? undefined);
    if (p) return;
    void act
      .run(async () => {
        await post(savedBase(mine), { kind: "smart", name: cleanName(name), title: title.trim(), parts: picked.map((id) => ({ id })) });
        onSaved();
      }, `Saved as @${cleanName(name)}`)
      .then(() => undefined);
  };
  return (
    <Modal title="Make a Smarto" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          save();
        }}
        data-testid="smart-form"
      >
        <p className="hint">One name for several saved things, like @adeyemi for his account, his phone and his home.</p>
        <Field label="Name to call it up by" hint="Such as @adeyemi.">
          <input value={name} maxLength={33} autoCapitalize="none" autoComplete="off" onChange={(e) => setName(e.target.value)} required />
        </Field>
        <Field label="Title" hint="How it is shown, such as Adeyemi.">
          <input value={title} maxLength={80} onChange={(e) => setTitle(e.target.value)} required />
        </Field>
        <fieldset className="sf-choices">
          <legend>What it holds</legend>
          {choices.map((x) => (
            <label key={x.id} className="row">
              <input type="checkbox" checked={picked.includes(x.id)} onChange={(e) => setPicked((cur) => (e.target.checked ? [...cur, x.id] : cur.filter((id) => id !== x.id)))} />
              <span>
                {x.title} <span className="hint">{savedSub(x)}</span>
              </span>
            </label>
          ))}
        </fieldset>
        {problem && (
          <p className="error" role="alert">
            {problem}
          </p>
        )}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="submit" className="primary" disabled={act.busy}>
            {act.busy ? "Saving…" : "Save"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}
