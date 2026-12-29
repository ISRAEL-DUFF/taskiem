import { useState } from "react";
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
import { naira } from "../lib/invoices";
import { amountKobo, isApprovalNeeded } from "../lib/schoolPayments";
import { toast } from "../toast";
import { ErrorBox, Skeleton, fmtTime, useLoad } from "../ui";
import { FormFrame } from "./FormFrame";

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
