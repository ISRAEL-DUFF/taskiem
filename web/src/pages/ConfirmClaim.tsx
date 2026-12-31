import { useState } from "react";
import { createPortal } from "react-dom";
import { get, post } from "../api";
import { KitField, Sheet } from "../kit";
import {
  CLAIM_HOWS,
  afterLine,
  claimConfirmBody,
  claimWho,
  countedLine,
  firstWhich,
  waitingCovers,
  waitingLine,
  type ClaimHow,
  type PaymentClaim,
  type WhichMoney,
} from "../lib/claims";
import { lagosDay } from "../lib/bookings";
import { invoicePath, naira } from "../lib/invoices";
import { newKey } from "../lib/payroll";
import type { AppCard } from "../lib/personchat";
import { amountKobo, isApprovalNeeded } from "../lib/schoolPayments";
import { toast } from "../toast";
import { ErrorBox, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { FormFrame } from "./FormFrame";

/** The words sent for I didn't get it. */
const notReceivedWords = (kobo: number, number: string) => `We haven't received ${naira(kobo)} for ${number} yet. Please send the transfer receipt.`;

/** I didn't get it: they are told, and nothing is counted. Says so when the
 * message did not go. path is the claim's own. */
export async function declineClaim(path: string, kobo: number, number: string, from: string): Promise<void> {
  const r = await post<{ told?: boolean }>(`${path}/decline`, { words: notReceivedWords(kobo, number) });
  if (r?.told === false) toast(`Marked not received, but no message reached ${claimWho(from)}. Tell them yourself.`, "error");
  else toast(`Told ${claimWho(from)}`);
}

/** The seller's answers on a claim's card in the chat, as on its invoice. */
export function ClaimAnswers({ claim: c, who, onDone }: { claim: NonNullable<AppCard["claim"]>; who: string; onDone: () => void }) {
  const [confirming, setConfirming] = useState(false);
  const act = useAction();
  const path = invoicePath(c.invoice_id, `/claims/${encodeURIComponent(c.id)}`);
  const what = <span className="sr-only"> {naira(c.amount_kobo)} for {c.invoice_number}</span>;
  return (
    <>
      <button type="button" className="tk-btn primary" disabled={act.busy} onClick={() => setConfirming(true)}>
        {c.status === "open" ? "Confirm received" : "It came after all: confirm"}
        {what}
      </button>
      {c.status === "open" && (
        <button
          type="button"
          className="tk-btn soft"
          disabled={act.busy}
          onClick={() => void act.run(async () => (await declineClaim(path, c.amount_kobo, c.invoice_number, who), onDone()), false)}
        >
          I didn&apos;t get it
          {what}
        </button>
      )}
      <ErrorBox error={act.error} />
      {confirming && createPortal(<ConfirmClaimSheet path={path} onClose={() => setConfirming(false)} onDone={onDone} />, document.body)}
    </>
  );
}

/** I paid another way (a person, on their invoice's card): what they say
 * they paid. The business is told; nothing counts until it confirms it. */
export function PaidAnotherWaySheet({ chat, invoice, reference, dueKobo, business, onClose }: { chat: string; invoice: string; reference: string; dueKobo: number; business: string; onClose: () => void }) {
  const [typed, setTyped] = useState(String(dueKobo / 100));
  const [how, setHow] = useState<ClaimHow>("transfer");
  const [note, setNote] = useState("");
  const [client] = useState(newKey);
  const amount = amountKobo(typed);
  const kobo = Number.isNaN(amount) ? 0 : amount;
  return (
    <Sheet title="I paid another way" sub={`${reference} · ${naira(dueKobo)} to pay`} onClose={onClose} testid="paid-another-way">
      <FormFrame
        ready={kobo > 0}
        saveWords={`Tell ${business}`}
        onCancel={onClose}
        save={async () => {
          await post(`/v1/me/chats/${encodeURIComponent(chat)}/invoices/${encodeURIComponent(invoice)}/declare`, {
            amount_kobo: kobo,
            how,
            ...(note.trim() ? { note: note.trim() } : {}),
            client_id: client,
          });
          toast(`Told ${business}`);
          return null;
        }}
        onSaved={onClose}
      >
        <KitField label="How much you paid">
          <span className="tk-owing-money">
            <span aria-hidden="true">₦</span>
            <input value={typed} onChange={(e) => setTyped(e.target.value)} inputMode="decimal" autoComplete="off" />
          </span>
        </KitField>
        <KitField label="How">
          <span className="tk-chips tk-form-chips" role="group" aria-label="How">
            {CLAIM_HOWS.map((h) => (
              <button key={h.value} type="button" aria-pressed={how === h.value} onClick={() => setHow(h.value)}>
                {h.label}
              </button>
            ))}
          </span>
        </KitField>
        <KitField label="Note (optional)">
          <input value={note} maxLength={500} onChange={(e) => setNote(e.target.value)} placeholder="Paid at the shop" />
        </KitField>
        <p className="tk-owing-left">It counts once {business} confirms it.</p>
      </FormFrame>
    </Sheet>
  );
}

/** Confirm a payment they say they made outside Taskiem, from the invoice
 * and from the chat: how much came in, how and on which day, each
 * changeable; and, where money waiting in To match or a payment counted
 * already could be it, which it is, so nothing is counted twice. path is
 * the claim's own. */
export function ConfirmClaimSheet({ path, onClose, onDone }: { path: string; onClose: () => void; onDone: () => void }) {
  const claim = useLoad(() => get<PaymentClaim>(path), [path]);
  return (
    <Sheet title="Confirm payment" sub={claim.data ? `On ${claim.data.invoice_number} · ${naira(claim.data.left_kobo)} to pay` : undefined} onClose={onClose} testid="confirm-claim">
      {claim.data?.waits_approval ? (
        <p className="tk-owing-note" data-testid="claim-waits">
          You confirmed it. It is waiting for a second person to approve, and nothing is counted until they do.
        </p>
      ) : claim.data ? (
        <ConfirmClaimForm claim={claim.data} path={path} onClose={onClose} onDone={onDone} />
      ) : (
        <div className="tk-sheet-list">{claim.error ? <ErrorBox error={claim.error} /> : <Skeleton />}</div>
      )}
    </Sheet>
  );
}

function ConfirmClaimForm({ claim: c, path, onClose, onDone }: { claim: PaymentClaim; path: string; onClose: () => void; onDone: () => void }) {
  const today = lagosDay(Date.now());
  const [typed, setTyped] = useState(String(c.amount_kobo / 100));
  const [how, setHow] = useState<ClaimHow>(c.how);
  const [day, setDay] = useState(today);
  const [chosen, setChosen] = useState<WhichMoney | null>(() => firstWhich(c));
  const amount = amountKobo(typed);
  const kobo = Number.isNaN(amount) ? 0 : amount;
  const covers = waitingCovers(c, kobo);
  const which = chosen === "waiting" && !covers ? (c.counted ? null : "apart") : chosen;
  const same = which === "same";
  const who = claimWho(c.from);
  const ways: { value: WhichMoney; label: string; off?: boolean }[] = [];
  if (c.counted) ways.push({ value: "same", label: "It’s the same payment" });
  if (c.waiting) ways.push({ value: "waiting", label: "Use the money waiting", off: !covers });
  if (ways.length > 0) ways.push({ value: "apart", label: c.counted ? "It’s another payment" : "Record it apart" });
  return (
    <FormFrame
      ready={which !== null && (same || (kobo > 0 && day !== "" && day <= today))}
      saveWords={same ? "Close it" : kobo > 0 ? `Count ${naira(kobo)}` : "Count it"}
      onCancel={onClose}
      save={async () => {
        if (!which) return null;
        const r = await post<unknown>(`${path}/confirm`, claimConfirmBody(c, which, kobo, how, day));
        toast(
          isApprovalNeeded(r)
            ? "Sent for a second person to approve. Nothing is counted until they do"
            : same
              ? `Closed: it was counted on ${c.counted?.on_number} already`
              : `Counted ${naira(kobo)} on ${c.invoice_number}`,
        );
        return null;
      }}
      onSaved={() => (onDone(), onClose())}
    >
      <p className="tk-owing-note">
        {who.charAt(0).toUpperCase() + who.slice(1)} says they paid {naira(c.amount_kobo)}
        {c.note ? `: “${c.note}”` : "."}
      </p>
      {ways.length > 0 && (
        <section className="tk-owing-pays" aria-label="Which money is it?" data-testid="claim-which">
          <b>Which money is it?</b>
          {c.counted && <p className="tk-owing-note">{countedLine(c.counted, fmtTime(c.counted.received_at))}</p>}
          {c.waiting && <p className="tk-owing-note">{waitingLine(c.waiting, who, fmtTime(c.waiting.received_at))}</p>}
          <span className="tk-chips tk-form-chips" role="group" aria-label="Which money is it?">
            {ways.map((w) => (
              <button key={w.value} type="button" aria-pressed={which === w.value} disabled={w.off} onClick={() => setChosen(w.value)}>
                {w.label}
              </button>
            ))}
          </span>
        </section>
      )}
      {!same && (
        <>
          <KitField label="How much came in?">
            <span className="tk-owing-money">
              <span aria-hidden="true">₦</span>
              <input value={typed} onChange={(e) => setTyped(e.target.value)} inputMode="decimal" autoComplete="off" data-testid="claim-amount" />
            </span>
          </KitField>
          <KitField label="How did they pay?">
            <span className="tk-chips tk-form-chips" role="group" aria-label="How did they pay?">
              {CLAIM_HOWS.map((h) => (
                <button key={h.value} type="button" aria-pressed={how === h.value} onClick={() => setHow(h.value)}>
                  {h.label}
                </button>
              ))}
            </span>
          </KitField>
          <KitField label="Which day?">
            <input type="date" value={day} max={today} onChange={(e) => setDay(e.target.value)} />
          </KitField>
        </>
      )}
      {which && (
        <p className="tk-owing-left" data-testid="claim-after">
          {same ? "Nothing more is counted, and no new receipt goes out." : kobo > 0 ? afterLine(c.left_kobo, kobo, who) : ""}
        </p>
      )}
    </FormFrame>
  );
}
