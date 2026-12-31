import { useState } from "react";
import { del, get, patch, post, put } from "../api";
import { ErrorBox, Field, Modal, useAction } from "../ui";
import {
  MAX_GUARDIANS,
  childrenWords,
  familyName,
  guardianChangeProblem,
  guardianChanges,
  guardianLine,
  guardianProblem,
  guardianStart,
  isMasked,
  newPhoneWords,
  removeGuardianWords,
  stoppedLine,
  type GuardianInput,
  type SchoolFamily,
  type SchoolGuardian,
  type SchoolStudent,
} from "../lib/schools";
import { toast } from "../toast";
import { plainly } from "./SchoolAccountParts";
import { useConfirm } from "./ConfirmSheet";

// A family's guardians, changed by hand (docs/schools.md "Families"): add,
// change and remove a guardian, stop the links to the family's page, and
// put a student in a family already here.

const EMPTY: GuardianInput = { name: "", phone: "", email: "", relationship: "" };

/** The fields of a guardian; `was` shows a hidden detail as what an empty field keeps. */
export function GuardianFields({ value, onChange, optional, was }: { value: GuardianInput; onChange: (g: GuardianInput) => void; optional?: boolean; was?: SchoolGuardian }) {
  const opt = optional ? " (optional)" : "";
  const keep = (v: string | undefined, or?: string) => (v && isMasked(v) ? `Leave empty to keep ${v}` : or);
  return (
    <>
      <Field label={`Guardian's name${opt}`}>
        <input value={value.name} autoComplete="off" placeholder={keep(was?.name)} onChange={(e) => onChange({ ...value, name: e.target.value })} />
      </Field>
      <Field label={`Guardian's phone${opt}`} hint="Families are known by their guardians' phones: a phone is in one family.">
        <input value={value.phone} type="tel" autoComplete="off" onChange={(e) => onChange({ ...value, phone: e.target.value })} placeholder={keep(was?.phone, "08031234567")} />
      </Field>
      <Field label="Guardian's email (optional)">
        <input value={value.email} type="email" autoComplete="off" placeholder={keep(was?.email)} onChange={(e) => onChange({ ...value, email: e.target.value })} />
      </Field>
      <Field label="Relationship (optional)">
        <input value={value.relationship} autoComplete="off" onChange={(e) => onChange({ ...value, relationship: e.target.value })} placeholder="Mother, Father, Uncle" />
      </Field>
    </>
  );
}

/** Adds a guardian, or changes `was`; what the family gets after is said before the save. */
function GuardianSheet({ family, was, onClose, onSaved }: { family: SchoolFamily; was?: SchoolGuardian; onClose: () => void; onSaved: () => void }) {
  const [form, setForm] = useState<GuardianInput>(() => (was ? guardianStart(was) : EMPTY));
  const [tried, setTried] = useState(false);
  const act = useAction();
  const changes = was ? guardianChanges(was, form) : {};
  const problem = was ? guardianChangeProblem(changes) : guardianProblem(form);
  const base = `/v1/schools/families/${encodeURIComponent(family.id)}/guardians`;
  return (
    <Modal title={was ? `Change ${was.name}` : "Add a guardian"} onClose={onClose}>
      <form
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act
            .run(
              () =>
                was
                  ? plainly(put(`${base}/${encodeURIComponent(was.id)}`, changes))
                  : plainly(post(base, { name: form.name.trim(), phone: form.phone.trim(), email: form.email?.trim() ?? "", relationship: form.relationship?.trim() ?? "" })),
              was ? "Guardian changed" : "Guardian added",
            )
            .then((ok) => ok && onSaved());
        }}
      >
        <GuardianFields value={form} onChange={setForm} was={was} />
        <p className="hint" data-testid="guardian-after">
          {!was
            ? `From now on they get the school's messages about ${childrenWords(family)}, as the other guardians do.`
            : changes.phone !== undefined
              ? newPhoneWords(family)
              : "Nothing is sent when you save."}
        </p>
        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy}>
            {was ? "Save" : "Add guardian"}
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** A family's guardians with their Change and Remove, Add a guardian, and, for a family with no child, Remove this family. */
export function Guardians({ family, manage, onChanged }: { family: SchoolFamily; manage: boolean; onChanged: () => void }) {
  const [open, setOpen] = useState<{ was?: SchoolGuardian } | null>(null);
  const { confirm, node } = useConfirm();
  const act = useAction();
  const base = `/v1/schools/families/${encodeURIComponent(family.id)}`;
  const remove = async (g: SchoolGuardian) => {
    if (!(await confirm({ title: `Remove ${g.name}?`, body: removeGuardianWords(family), ok: "Remove", danger: true }))) return;
    if (await act.run(() => plainly(del(`${base}/guardians/${encodeURIComponent(g.id)}`)), "Guardian removed")) onChanged();
  };
  const removeFamily = async () => {
    if (!(await confirm({ title: `Remove ${familyName(family)}?`, body: "It has no child in the school. Its guardians' names and phones are removed too.", ok: "Remove", danger: true }))) return;
    if (await act.run(() => plainly(del(base)), "Family removed")) onChanged();
  };
  return (
    <>
      <ul className="plain-list">
        {family.guardians.map((g) => (
          <li key={g.id} data-testid="guardian">
            {guardianLine(g)}
            {manage && (
              <span className="row-actions">
                <button type="button" className="small" aria-label={`Change ${g.name}`} disabled={act.busy} onClick={() => setOpen({ was: g })}>
                  Change
                </button>
                <button type="button" className="small" aria-label={`Remove ${g.name}`} disabled={act.busy} onClick={() => void remove(g)}>
                  Remove
                </button>
              </span>
            )}
          </li>
        ))}
        {family.guardians.length === 0 && <li className="hint">No guardian yet, so nobody gets the school's messages about these children.</li>}
      </ul>
      {manage && (
        <div className="row-actions">
          {family.guardians.length < MAX_GUARDIANS && (
            <button type="button" className="small" onClick={() => setOpen({})}>
              Add a guardian
            </button>
          )}
          {family.students.length === 0 && (
            <button type="button" className="small" disabled={act.busy} onClick={() => void removeFamily()}>
              Remove this family
            </button>
          )}
        </div>
      )}
      <ErrorBox error={act.error} />
      {node}
      {open && (
        <GuardianSheet
          family={family}
          was={open.was}
          onClose={() => setOpen(null)}
          onSaved={() => {
            setOpen(null);
            onChanged();
          }}
        />
      )}
    </>
  );
}

/** Stops every link to a family's page that still works (POST /v1/schools/families/{id}/links/stop). */
export function StopFamilyLinks({ family }: { family: SchoolFamily }) {
  const { confirm, node } = useConfirm();
  const act = useAction();
  const stop = async () => {
    const yes = await confirm({
      title: "Stop the links sent?",
      body: `Every link to this family's page sent before stops working, for everyone who has it. Whoever opens one is told to ask the school for a new link. Nothing is sent to the family.`,
      ok: "Stop the links",
      danger: true,
    });
    if (!yes) return;
    await act.run(async () => {
      const r = await plainly(post<{ stopped: number }>(`/v1/schools/families/${encodeURIComponent(family.id)}/links/stop`, {}));
      toast(stoppedLine(r.stopped));
    }, false);
  };
  return (
    <div>
      <button type="button" className="secondary" disabled={act.busy} onClick={() => void stop()}>
        Stop the links sent
      </button>
      <ErrorBox error={act.error} />
      {node}
    </div>
  );
}

/** Finds the family of a brother or sister by admission number. */
export function SiblingFamily({ except, onFound }: { except?: string; onFound: (f: SchoolFamily | null) => void }) {
  const [number, setNumber] = useState("");
  const act = useAction();
  const find = () =>
    act.run(async () => {
      onFound(null);
      const asked = number.trim().toLowerCase();
      if (!asked) throw new Error("Write the brother's or sister's admission number.");
      const list = await get<{ students: SchoolStudent[] }>(`/v1/schools/students?q=${encodeURIComponent(number.trim())}&limit=1000`);
      const st = list.students.find((s) => s.admission_number.toLowerCase() === asked && s.id !== except);
      if (!st) throw new Error(`No other student has the admission number ${number.trim()}.`);
      if (!st.family_id) throw new Error(`${st.admission_number} is in no family yet. Open their page and add a guardian there first.`);
      onFound((await get<{ family: SchoolFamily }>(`/v1/schools/families/${encodeURIComponent(st.family_id)}`)).family);
    }, false);
  return (
    <>
      <Field label="A brother's or sister's admission number">
        <input
          value={number}
          autoComplete="off"
          spellCheck={false}
          onChange={(e) => {
            setNumber(e.target.value);
            onFound(null);
          }}
        />
      </Field>
      <button type="button" className="small" disabled={act.busy} onClick={() => void find()}>
        Find the family
      </button>
      <ErrorBox error={act.error} />
    </>
  );
}

/** A family as it is named before a student joins it: its guardians and its children. */
export function FamilyFound({ family }: { family: SchoolFamily }) {
  return (
    <div className="notice" data-testid="family-found">
      {family.guardians.map(guardianLine).join("; ") || "No guardian yet"}. Students: {family.students.map((s) => s.admission_number).join(", ") || "none yet"}.
    </div>
  );
}

/** A student with no family gets one, from a guardian or a brother or sister; one with a family is moved to another. */
export function StudentFamily({ student, onChanged }: { student: SchoolStudent & { family: SchoolFamily | null }; onChanged: () => void }) {
  const [open, setOpen] = useState<"guardian" | "family" | null>(null);
  const [form, setForm] = useState<GuardianInput>(EMPTY);
  const [found, setFound] = useState<SchoolFamily | null>(null);
  const [tried, setTried] = useState(false);
  const act = useAction();
  const problem = open === "guardian" ? guardianProblem(form) : null;
  const same = !!found && found.id === student.family_id;
  const close = () => {
    setOpen(null);
    setFound(null);
    setForm(EMPTY);
    setTried(false);
    act.clear();
  };
  const save = async (body: Record<string, unknown>, done: string) => {
    if (await act.run(() => plainly(patch(`/v1/schools/students/${encodeURIComponent(student.id)}`, body)), done)) {
      close();
      onChanged();
    }
  };
  return (
    <>
      <div className="row-actions">
        {!student.family && (
          <button type="button" className="primary small" onClick={() => setOpen("guardian")}>
            Add a guardian
          </button>
        )}
        <button type="button" className="small" onClick={() => setOpen("family")}>
          {student.family ? "Change family" : "Join a brother's or sister's family"}
        </button>
      </div>
      {open === "guardian" && (
        <Modal title="Add a guardian" onClose={close}>
          <form
            noValidate
            onSubmit={(e) => {
              e.preventDefault();
              setTried(true);
              if (!problem) void save({ guardians: [{ name: form.name.trim(), phone: form.phone.trim(), email: form.email?.trim() ?? "", relationship: form.relationship?.trim() ?? "" }] }, "Guardian added");
            }}
          >
            <GuardianFields value={form} onChange={setForm} />
            <p className="hint">This makes a new family. From now on the guardian gets the school's messages about {student.admission_number}.</p>
            {tried && problem && (
              <div className="error" role="alert">
                {problem}
              </div>
            )}
            <ErrorBox error={act.error} />
            <div className="row-actions">
              <button type="button" onClick={close}>
                Cancel
              </button>
              <button type="submit" className="primary" disabled={act.busy}>
                Add guardian
              </button>
            </div>
          </form>
        </Modal>
      )}
      {open === "family" && (
        <Modal title={student.family ? `Change ${student.admission_number}'s family` : `A family for ${student.admission_number}`} onClose={close}>
          <SiblingFamily except={student.id} onFound={setFound} />
          {found && <FamilyFound family={found} />}
          {same && <p className="hint">{student.admission_number} is in this family already.</p>}
          {found && !same && (
            <p className="hint">
              {student.family
                ? `${student.admission_number} leaves ${familyName(student.family)} and joins this one. The guardians above see the child's name, fees and results from now on, and get the messages. The guardians of the family left get nothing more about ${student.admission_number}.`
                : `The guardians above see the child's name, fees and results from now on, and get the messages.`}
            </p>
          )}
          <ErrorBox error={act.error} />
          <div className="row-actions">
            <button type="button" onClick={close}>
              Cancel
            </button>
            <button type="button" className="primary" disabled={act.busy || !found || same} onClick={() => found && void save({ family_id: found.id }, student.family ? "Family changed" : "Family added")}>
              {student.family ? "Move to this family" : "Join this family"}
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}
