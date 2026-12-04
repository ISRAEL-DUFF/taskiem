import { useState } from "react";
import { get, post } from "../api";
import { Icon } from "../icons";
import { ErrorBox, Items, Modal } from "../ui";
import { smartPartLine, whichTitle, type PayChoice, type PayChoices } from "../lib/smartPay";
import type { Payment } from "../lib/payments";
import type { SavedPart } from "../lib/saved";

// A payment to a Smarto (docs/spec/saved-smart-objects.md §6.2, §6.3):
// which of its accounts, as a short sheet; and on a payment's card or
// page, the part taken with Change.

/** The accounts to pick from: each by its label, masked, the main one
 * marked, the one taken now ticked. */
export function WhichAccountList({
  choices,
  busy,
  error,
  onPick,
}: {
  choices: PayChoice[];
  busy?: boolean;
  error?: unknown;
  onPick: (p: SavedPart) => void;
}) {
  return (
    <div data-testid="which-account">
      <Items label="Accounts">
        {choices.map(({ part, taken }) => (
          <li key={part.id} data-testid="which-account-row" data-name={part.name}>
            <button
              type="button"
              className="item which-row"
              disabled={busy}
              aria-current={taken || undefined}
              onClick={() => onPick(part)}
            >
              <span className="list-icon" aria-hidden="true">
                <Icon name="money" />
              </span>
              <span className="grow">
                <span className="item-top">
                  <span className="title">{part.label || part.title}</span>
                  {part.main && <span className="badge sf-status ok">Main</span>}
                </span>
                <span className="sub">{part.hint}</span>
              </span>
              {taken ? (
                <span className="which-taken">
                  <Icon name="check" />
                  <span className="sr-only">Taken now</span>
                </span>
              ) : (
                <Icon name="chevron" className="go" />
              )}
            </button>
          </li>
        ))}
      </Items>
      <ErrorBox error={error} />
    </div>
  );
}

/** "Which account for @adeyemi?" as a sheet of its own. */
export function WhichAccountSheet({
  name,
  onClose,
  ...list
}: {
  name: string;
  choices: PayChoice[];
  busy?: boolean;
  error?: unknown;
  onPick: (p: SavedPart) => void;
  onClose: () => void;
}) {
  return (
    <Modal title={whichTitle(name)} onClose={onClose}>
      <WhichAccountList {...list} />
      <div className="row-actions">
        <button type="button" onClick={onClose}>
          Close
        </button>
      </div>
    </Modal>
  );
}

/** Change on a payment taken from a Smarto: its accounts read, and the one
 * picked prepared again (a new payment, handed to onChanged with the chat
 * card's words the server wrote again for it, when it sent them). */
export function useSmartChange(x: Payment | undefined, onChanged: (p: Payment, cardText?: string) => void) {
  const [choices, setChoices] = useState<PayChoice[]>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const open = async () => {
    if (!x) return;
    setBusy(true);
    setError(undefined);
    try {
      const r = await get<PayChoices>(`/v1/payments/${encodeURIComponent(x.id)}/choices`);
      setChoices(r.choices);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  const close = () => {
    setChoices(undefined);
    setError(undefined);
  };
  const pick = async (p: SavedPart) => {
    if (!x) return;
    // The one it goes to already: nothing to change.
    if (choices?.find((c) => c.part.id === p.id)?.taken) return close();
    setBusy(true);
    setError(undefined);
    try {
      const r = await post<{ payment: Payment; card_text?: string }>(`/v1/payments/${encodeURIComponent(x.id)}/change`, { saved_id: p.id });
      setChoices(undefined);
      onChanged(r.payment, r.card_text || undefined);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  return { choices, busy, error, open, close, pick };
}

/** The part a payment took from its Smarto, "@adeyemi · GTB ••6789", with
 * Change while it is not sent. */
export function SmartPartLine({ x, busy, onChange }: { x: Payment; busy?: boolean; onChange: () => void }) {
  if (!x.smart) return null;
  return (
    <span className="smart-part" data-testid="pay-smart-part">
      <span className="smart-part-words">{smartPartLine(x)}</span>
      {x.status === "prepared" && (
        <button type="button" className="link" onClick={onChange} disabled={busy} data-testid="pay-smart-change">
          Change<span className="sr-only"> the account for @{x.smart.name}</span>
        </button>
      )}
    </span>
  );
}

/** The part taken with Change, its accounts in a sheet of their own (a
 * card in the chat, a payment's page). */
export function SmartPart({ x, onChanged }: { x: Payment; onChanged: (p: Payment, cardText?: string) => void }) {
  const ch = useSmartChange(x, onChanged);
  if (!x.smart) return null;
  return (
    <>
      <SmartPartLine x={x} busy={ch.busy} onChange={() => void ch.open()} />
      {!ch.choices && <ErrorBox error={ch.error} />}
      {ch.choices && (
        <WhichAccountSheet
          name={x.smart.name}
          choices={ch.choices}
          busy={ch.busy}
          error={ch.error}
          onPick={(p) => void ch.pick(p)}
          onClose={ch.close}
        />
      )}
    </>
  );
}
