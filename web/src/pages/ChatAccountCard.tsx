import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { KitField, Sheet } from "../kit";
import {
  ACCOUNT_KICKER,
  accountLine,
  accountPath,
  accountSavePath,
  savedLine,
  savedName,
  type AccountCard,
  type CardAccount,
} from "../lib/chataccount";
import { messageFill } from "../lib/paymessage";
import { cleanName, nameProblem } from "../lib/saved";
import { toast } from "../toast";
import { PaySheet } from "./PaySheet";

// The account card of the Taskiem chat (api/chat_account_card.go): account
// details sent alone, the name checked with the bank, drawn as the alert
// cards are (ChatAlerts.tsx). Pay reads the account from the server and
// opens the Pay sheet filled with it, as "Pay this account" under a message
// does (PayChip.tsx); "Save as @francis" opens a sheet with the name, and
// saved, the card says so with how to pay it by name. A failed save is a
// notice with the server's words.

const words = (e: unknown) => (e instanceof Error && e.message ? e.message : "That did not go. Try again.");

export function ChatAccountCard({ id, card }: { id: string; card: AccountCard }) {
  const { can } = useAuth();
  const [now, setNow] = useState(card);
  const [busy, setBusy] = useState(false);
  const [saving, setSaving] = useState<DOMRect>();
  const [paying, setPaying] = useState<{ a: CardAccount; from: DOMRect }>();
  const ref = useRef<HTMLElement>(null);
  // The chat read again: saved here or on another device.
  useEffect(() => {
    if (card.state === "saved") setNow(card);
  }, [card]);
  const saved = savedName(now);
  const mayPay = can("money.pay");
  const maySave = can("saved.manage") && !!now.save_as;
  const from = () => ref.current?.getBoundingClientRect() ?? new DOMRect();

  const pay = async () => {
    if (busy) return;
    setBusy(true);
    try {
      const a = await get<CardAccount>(accountPath(id));
      setPaying({ a, from: from() });
    } catch (e) {
      toast(words(e), "error");
    } finally {
      setBusy(false);
    }
  };
  const fill = paying && messageFill(paying.a);

  return (
    <article ref={ref} className="tk-alert tk-account" aria-label={`Account of ${now.name}, ${saved ? "saved" : "read from your message"}`} data-testid="account-card" data-state={now.state}>
      <span className="tk-leak-head">
        <span className="tk-kicker">{ACCOUNT_KICKER}</span>
        {saved && (
          <span className="tk-pill lime" data-testid="account-saved">
            Saved
          </span>
        )}
      </span>
      <span className="tk-alert-words">
        <b className="tk-account-name" data-testid="account-name">
          {now.name}
        </b>
        <span className="tk-alert-line">{accountLine(now)}</span>
      </span>
      {saved ? (
        <p className="tk-account-saved" data-testid="account-saved-line">
          {savedLine(saved)}
        </p>
      ) : (
        (mayPay || maySave) && (
          <span className="tk-alert-acts tk-account-acts">
            {mayPay && (
              <button type="button" className="tk-alert-soft" disabled={busy} onClick={() => void pay()} data-testid="account-pay">
                Pay<span className="sr-only"> {now.name}</span>
              </button>
            )}
            {maySave && (
              <button type="button" className="tk-alert-go" disabled={busy} onClick={() => setSaving(from())} data-testid="account-save">
                Save as @{now.save_as}
              </button>
            )}
          </span>
        )
      )}
      {saving &&
        createPortal(
          <SaveAsSheet
            id={id}
            suggested={now.save_as}
            from={saving}
            onClose={() => setSaving(undefined)}
            onSaved={(c) => {
              setNow(c);
              setSaving(undefined);
            }}
          />,
          document.body,
        )}
      {paying &&
        fill &&
        createPortal(
          <PaySheet
            title="Pay this account"
            actionId={fill.way === "person" ? "pay.person" : "pay.account"}
            fields={fill.fields}
            initial={fill.initial}
            expectName={fill.expectName}
            from="chat"
            rect={paying.from}
            onClose={() => setPaying(undefined)}
          />,
          document.body,
        )}
    </article>
  );
}

/** "Save as": the name to call the account by, the card's suggestion
 * first; Cancel or Save. */
function SaveAsSheet({
  id,
  suggested,
  from,
  onClose,
  onSaved,
}: {
  id: string;
  suggested: string;
  from: DOMRect;
  onClose: () => void;
  onSaved: (c: AccountCard) => void;
}) {
  const [name, setName] = useState(`@${suggested}`);
  const [busy, setBusy] = useState(false);
  const save = async () => {
    const problem = nameProblem(name);
    if (problem) {
      toast(problem, "error");
      return;
    }
    setBusy(true);
    try {
      const out = await post<{ card: AccountCard; saved: { name: string } }>(accountSavePath(id), { name: cleanName(name) });
      toast(`Saved as @${out.saved?.name ?? cleanName(name)}`, "success");
      onSaved(out.card);
    } catch (e) {
      toast(words(e), "error");
      setBusy(false);
    }
  };
  return (
    <Sheet title="Save as" from={from} onClose={onClose} testid="account-save-sheet">
      <form
        className="tk-form"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        <div className="tk-form-body">
          <KitField label="Name to call it by" hint="Small letters, numbers and -">
            <input
              value={name}
              maxLength={33}
              autoCapitalize="none"
              autoComplete="off"
              spellCheck={false}
              onChange={(e) => setName(e.target.value)}
              data-testid="account-save-name"
            />
          </KitField>
        </div>
        <div className="tk-sheet-foot tk-foot-two">
          <button type="button" className="tk-btn ghost" disabled={busy} onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="tk-cta" disabled={busy} data-testid="account-save-go">
            {busy ? "Saving…" : "Save"}
          </button>
        </div>
      </form>
    </Sheet>
  );
}
