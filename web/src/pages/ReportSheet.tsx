import { useState } from "react";
import { post } from "../api";
import { KitField, Sheet } from "../kit";
import { REPORT_REASONS } from "../lib/personchat";
import { ErrorBox, useAction } from "../ui";
import { VoiceTextarea } from "../voiceType";

/** A business reported to Taskiem, by a customer or by a business linked to
 * it: why, a note, and consent to send the last 20 messages. next is what
 * can be done after (block it, end the link). */
export function ReportSheet({ path, business, onClose, next }: { path: string; business: string; onClose: () => void; next?: { words: string; go: () => void } }) {
  const [reason, setReason] = useState<(typeof REPORT_REASONS)[number]["key"]>();
  const [note, setNote] = useState("");
  const [consent, setConsent] = useState(false);
  const [said, setSaid] = useState<string>();
  const act = useAction();
  return (
    <Sheet
      title={said ? "Reported" : `Report ${business}`}
      onClose={onClose}
      testid="report-sheet"
      footer={
        said ? undefined : (
          <button
            type="button"
            className="tk-cta"
            disabled={!reason || !consent || act.busy}
            data-testid="report-send"
            onClick={() =>
              void act.run(async () => {
                const r = await post<{ said: string }>(path, { reason, note: note.trim(), consent });
                setSaid(r.said);
              }, false)
            }
          >
            {act.busy ? "Sending…" : "Send report"}
          </button>
        )
      }
    >
      {said ? (
        <div className="pc-done">
          <p role="status">{said}</p>
          {next && (
            <button type="button" className="tk-btn soft" onClick={next.go}>
              {next.words}
            </button>
          )}
        </div>
      ) : (
        <div className="pc-check">
          <fieldset className="pc-choice">
            <legend>What is wrong?</legend>
            {REPORT_REASONS.map((r) => (
              <label key={r.key} className="switch-line">
                <input type="radio" name="report-reason" checked={reason === r.key} onChange={() => setReason(r.key)} /> <span>{r.words}</span>
              </label>
            ))}
          </fieldset>
          <KitField label="Tell us more" hint="Optional">
            <VoiceTextarea rows={3} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
          </KitField>
          <label className="switch-line pc-consent">
            <input type="checkbox" checked={consent} onChange={(e) => setConsent(e.target.checked)} />{" "}
            <span>Send the last 20 messages of this chat to Taskiem's moderators, so they can see what happened.</span>
          </label>
          <ErrorBox error={act.error} />
        </div>
      )}
    </Sheet>
  );
}
