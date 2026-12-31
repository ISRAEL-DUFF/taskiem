import { useState } from "react";
import { ErrorBox, Field, Modal, useAction } from "./ui";
import { VoiceTextarea } from "./voiceType";

/** Rejecting what waits for a second person (a version, a policy, a Git
 * connection), with why: who asked is told, with the reason. */
export function RejectReason({ what, onReject, onClose }: { what: string; onReject: (comment: string) => Promise<void>; onClose: () => void }) {
  const [comment, setComment] = useState("");
  const act = useAction();
  return (
    <Modal title="Reject" onClose={onClose}>
      <p>
        Reject <strong>{what}</strong>? Nothing changes, and the person who asked is told.
      </p>
      <Field label="Why (optional)" hint="The person who asked reads it.">
        <VoiceTextarea rows={2} maxLength={500} value={comment} onChange={(e) => setComment(e.target.value)} />
      </Field>
      <ErrorBox error={act.error} />
      <div className="decide-actions" onMouseDown={keepFocus}>
        <button className="danger" disabled={act.busy || comment.length > 500} onClick={() => void act.run(() => onReject(comment.trim()), "Rejected")}>
          Reject
        </button>
        <button className="quiet" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** For a dialog's buttons under a text box: the box keeps its focus, and so
 * its hint, while one is pressed. Else the hint goes on the press, the
 * dialog moves under the finger, and the press does nothing. */
export const keepFocus = (e: { preventDefault: () => void }) => e.preventDefault();
