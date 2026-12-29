import { useEffect, useState } from "react";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import {
  ACCOUNTANT_FILES,
  ACCOUNTANT_PATH,
  ACCOUNTANT_SEND_PATH,
  accountantChanged,
  accountantProblem,
  emailedWords,
  toggleFile,
  type Accountant,
  type AccountantSent,
} from "../lib/moneyweek";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { toast } from "../toast";
import { useConfirm } from "./ConfirmSheet";
import { ErrorBox, Field, Modal, Skeleton, useAction, useLoad } from "../ui";

// Your accountant (api/money_accountant.go): a name, an email and the
// files to send them, saved once in Money's settings; the weekly card's
// Send to my accountant emails them the week's files. Everyone who reads
// Money sees it and may send; those who manage money (invoice.manage)
// change it.

/** The name, the email and the files, as a form. */
function AccountantFields({
  value,
  onChange,
  locked,
}: {
  value: Pick<Accountant, "name" | "email" | "files">;
  onChange: (v: Pick<Accountant, "name" | "email" | "files">) => void;
  locked: boolean;
}) {
  return (
    <>
      <Field label="Name">
        <input value={value.name} disabled={locked} maxLength={100} autoComplete="off" onChange={(e) => onChange({ ...value, name: e.target.value })} data-testid="accountant-name" />
      </Field>
      <Field label="Email">
        <input
          type="email"
          value={value.email}
          disabled={locked}
          maxLength={254}
          autoComplete="off"
          onChange={(e) => onChange({ ...value, email: e.target.value })}
          data-testid="accountant-email"
        />
      </Field>
      <fieldset className="tk-expense-pick tk-accountant-files">
        <legend>Files</legend>
        {ACCOUNTANT_FILES.map((f) => (
          <label key={f.key} className="switch-line">
            <input
              type="checkbox"
              checked={value.files.includes(f.key)}
              disabled={locked}
              onChange={(e) => onChange({ ...value, files: toggleFile(value.files, f.key, e.target.checked) })}
              data-testid={`accountant-file-${f.key}`}
            />
            <span>{f.label}</span>
          </label>
        ))}
      </fieldset>
    </>
  );
}

/** "Send to your accountant": the name, the email and the files, from
 * Money's settings; changed here, they are saved there first. */
export function AccountantSheet({
  from,
  to,
  onClose,
  onSent,
}: {
  /** The week, as 2026-12-01 and 2026-12-07. */
  from: string;
  to: string;
  onClose: () => void;
  onSent: (messages: TaskiemMessage[]) => void;
}) {
  const { can } = useAuth();
  const manage = can("invoice.manage");
  const saved = useLoad(() => get<Accountant>(ACCOUNTANT_PATH), []);
  const [f, setF] = useState<Pick<Accountant, "name" | "email" | "files">>();
  useEffect(() => {
    if (saved.data && !f) setF({ name: saved.data.name, email: saved.data.email, files: saved.data.files });
  }, [saved.data, f]);
  const act = useAction();
  const problem = f ? accountantProblem(f) : "";
  const locked = !manage;
  return (
    <Modal title="Send to your accountant" onClose={onClose}>
      <ErrorBox error={saved.error} />
      {!f && !saved.error && <Skeleton rows={3} label="Loading your accountant…" />}
      {f && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (problem) return;
            void act.run(async () => {
              if (manage && accountantChanged(saved.data, f)) await put<Accountant>(ACCOUNTANT_PATH, f);
              const out = await post<AccountantSent>(ACCOUNTANT_SEND_PATH, { from, to });
              toast(emailedWords(out.name));
              onSent(out.messages);
            }, false);
          }}
        >
          <AccountantFields value={f} onChange={setF} locked={locked} />
          <p className="hint" data-testid="accountant-saved-line">
            {locked && !saved.data?.saved
              ? "Someone who manages money adds your accountant in Money's settings."
              : "Saved in Money's settings. Next week's files go to this email."}
          </p>
          {problem && f.name + f.email !== "" && (
            <p className="hint" role="status">
              {problem}
            </p>
          )}
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button type="button" onClick={onClose}>
              Cancel
            </button>
            <button type="submit" className="primary" disabled={act.busy || !!problem || (locked && !saved.data?.saved)} data-testid="accountant-send">
              {act.busy ? "Emailing…" : "Email the files"}
            </button>
          </div>
        </form>
      )}
    </Modal>
  );
}

/** Money › Settings: Your accountant. */
export function AccountantSettings() {
  const { can } = useAuth();
  const manage = can("invoice.manage");
  const r = useLoad(() => get<Accountant>(ACCOUNTANT_PATH), []);
  const [f, setF] = useState<Pick<Accountant, "name" | "email" | "files">>();
  useEffect(() => {
    if (r.data && !f) setF({ name: r.data.name, email: r.data.email, files: r.data.files });
  }, [r.data, f]);
  const act = useAction();
  const problem = f ? accountantProblem(f) : "";
  const { confirm, node } = useConfirm();
  const remove = async () =>
    (await confirm({ title: "Remove your accountant?", body: `Nothing more can be sent to ${r.data?.name ?? "them"} from here. What was sent stays with them.`, ok: "Remove", cancel: "Keep" })) &&
    act.run(async () => {
      await del(ACCOUNTANT_PATH);
      setF(undefined);
      r.reload();
    }, "Your accountant is removed.");
  return (
    <section className="card" aria-labelledby="accountant-h" data-testid="accountant">
      <h2 id="accountant-h">Your accountant</h2>
      <p className="hint">Send to my accountant on Monday's money card emails them these files.</p>
      <ErrorBox error={r.error} />
      {!f && !r.error && <Skeleton rows={2} label="Loading your accountant…" />}
      {f && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (problem) return;
            void act.run(async () => {
              const got = await put<Accountant>(ACCOUNTANT_PATH, f);
              setF({ name: got.name, email: got.email, files: got.files });
              r.reload();
            }, "Your accountant is saved.");
          }}
        >
          <AccountantFields value={f} onChange={setF} locked={!manage} />
          <ErrorBox error={act.error} />
          {manage ? (
            <div className="toolbar">
              <button type="submit" className="primary" disabled={act.busy || !!problem || !accountantChanged(r.data, f)} data-testid="accountant-save">
                {act.busy ? "Saving…" : "Save"}
              </button>
              {r.data?.saved && (
                <button type="button" disabled={act.busy} onClick={() => void remove()} data-testid="accountant-remove">
                  Remove
                </button>
              )}
              {node}
            </div>
          ) : (
            <p className="hint">Only someone who manages money can change your accountant.</p>
          )}
        </form>
      )}
    </section>
  );
}

