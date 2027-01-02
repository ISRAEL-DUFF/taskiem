// Pay from my wallet (docs/spec/personal-money.md §10.1, phase 5): beside
// an order's pay link, an invoice's transfer and a friend's share card,
// where the server says the person's own wallet can pay it
// (pay_from_wallet). Pressed, the payment is prepared for what the person
// sees (POST /v1/me/payments {order | invoice | share, amount_kobo}, one
// key per payment, the same key on Try again), then checked and confirmed
// as every payment on You (PayCheck, usePayConfirm: the PIN or a passkey
// for payment:<id>), Cancel, and Sent with its receipt. Once it is paid,
// on Done, the page reads what it paid again (onPaid).
//
// The check-and-pay sheet is held by You's frame (WalletPayHost), not by
// the button: a chat or a list read again while it is open (the card now
// paid, so no longer offered) never takes it away. Inside another sheet (a
// chat's orders) it opens in place, so one sheet never opens over another.

import { createContext, useContext, useState, type ReactNode } from "react";
import { ApiError, get, post, postOnce } from "../api";
import { Icon } from "../icons";
import { naira } from "../lib/invoices";
import { Sheet, useSheetHold } from "../kit";
import type { Payment } from "../lib/payments";
import { WALLET_PAY_WORDS, walletPayBody, walletPayDuePath, walletPayKey, walletPayKeyAfter, walletPayLookAgain, walletPayNewAmount, walletPayRetry, type WalletPays } from "../lib/walletPay";
import { OWN_BANK_NOTE, ownBankPayee, type CardBankAccount } from "../lib/invoicebank";
import { PayCheck, PayRefusal, payWords, Sent, usePayConfirm } from "./PaySheet";

/** A payment prepared from the wallet, and what to read again after it. */
interface Held {
  payment: Payment;
  /** The business's own bank account as its invoice card shows it, for
   * the full number (the payment's is masked). */
  ownBank?: CardBankAccount | null;
  /** The registered name of who is paid, as Taskiem checked it. */
  to?: string;
  /** What to know first, and where the money is kept (a shared bill). */
  careful?: string[];
  note?: string;
  onPaid?: () => void;
  onChanged?: () => void;
}

const HostCtx = createContext<((h: Held) => void) | null>(null);

/** You's frame: holds the payment being checked and confirmed. */
export function WalletPayHost({ children }: { children: ReactNode }) {
  const [held, setHeld] = useState<Held>();
  return (
    <HostCtx.Provider value={setHeld}>
      {children}
      {held && <WalletPayFlow key={held.payment.id} held={held} onClose={() => setHeld(undefined)} />}
    </HostCtx.Provider>
  );
}

/** Look again: what it paid changed (another amount, paid or closed
 * meanwhile), so it is read again before anything else. */
function LookAgain({ onClick }: { onClick: () => void }) {
  return (
    <button type="button" className="tk-btn soft" onClick={onClick} data-testid="wallet-pay-look">
      Look again
    </button>
  );
}

/** Holds the sheet it is in open while [busy]: a confirm on its way is
 * never cut off by closing the sheet (its own, or the one it sits in), so
 * its answer is shown. */
function HoldWhile({ busy }: { busy: boolean }) {
  useSheetHold(busy);
  return null;
}

/** The prepared payment checked and confirmed, then where it went. */
function WalletPayFlow({ held, inline = false, onClose }: { held: Held; inline?: boolean; onClose: () => void }) {
  const [prepared, setPrepared] = useState<Payment | undefined>(held.payment);
  const [sent, setSent] = useState<Payment>();
  // Confirmed: where it went, with its receipt; what it paid is read
  // again on Done (read now, the order or card would take this away).
  const pay = usePayConfirm(prepared, (x) => {
    setSent(x);
    setPrepared(undefined);
  });
  // Cancel: the prepared payment is cancelled, so it never waits to be
  // confirmed by mistake.
  const cancel = () => {
    const x = prepared;
    onClose();
    if (x) void post(`/v1/me/payments/${encodeURIComponent(x.id)}/cancel`).catch(() => undefined);
  };
  const done = () => {
    onClose();
    held.onPaid?.();
  };
  const changed = !!prepared && walletPayLookAgain(pay.error);
  const x = prepared ?? sent;
  if (!x) return null;
  const title = prepared ? "Check and pay" : "Paid from your wallet";
  const body = (
    <>
      <HoldWhile busy={pay.busy} />
      {x.pays && (
        <p className="wallet-pay-what" data-testid="wallet-pay-what">
          <span className="tk-kicker">From your wallet</span>
          <strong>{x.pays.title}</strong>
        </p>
      )}
      {held.to && ![x.payee, x.account_name].some((n) => n?.toLowerCase() === held.to?.toLowerCase()) && (
        <p className="wallet-pay-what" data-testid="wallet-pay-to">
          <span className="tk-kicker">To</span>
          <span className="ba-name">
            {held.to} <Icon name="approvals" />
            <span className="sr-only">, checked by Taskiem</span>
          </span>
        </p>
      )}
      {x.pays?.own_bank && (
        <div className="wallet-pay-own-bank" data-testid="wallet-pay-own-bank">
          <p className="wallet-pay-what">
            <span className="tk-kicker">To</span>
            <span data-testid="wallet-pay-payee">{ownBankPayee(x, held.ownBank)}</span>
          </p>
          <p className="notice" data-testid="wallet-pay-own-bank-note">
            {OWN_BANK_NOTE}
          </p>
        </div>
      )}
      {prepared &&
        held.careful?.map((c) => (
          <div key={c} className="pay-warn warn" role="note" data-testid="wallet-pay-careful">
            {c}
          </div>
        ))}
      <PayCheck x={x} />
      {prepared && held.note && (
        <p className="hint" data-testid="wallet-pay-note">
          {held.note}
        </p>
      )}
      {sent ? <Sent x={sent} /> : pay.view}
      {changed && held.onChanged && (
        <LookAgain
          onClick={() => {
            onClose();
            held.onChanged?.();
          }}
        />
      )}
    </>
  );
  const foot = prepared ? (
    <>
      <div className="tk-form-foot-two">
        <button type="button" className="tk-btn soft" onClick={cancel} disabled={pay.busy} data-testid="wallet-pay-cancel">
          Cancel
        </button>
        <button type="button" className="tk-cta" onClick={() => void pay.confirm(pay.again)} disabled={pay.busy || changed} data-testid="pay-confirm">
          {pay.busy ? "Confirming…" : payWords(prepared, pay.again)}
        </button>
      </div>
      <p className="pay-foot-hint">You confirm with your PIN or your passkey. Nothing is paid before.</p>
    </>
  ) : (
    <button type="button" className="tk-cta" onClick={done} data-testid="wallet-pay-done">
      Done
    </button>
  );
  if (inline)
    return (
      <section className="wallet-pay-inline" aria-label={title} data-testid="wallet-pay-sheet">
        <h3 className="wallet-pay-head">{title}</h3>
        {body}
        <div className="wallet-pay-foot">{foot}</div>
      </section>
    );
  return (
    <Sheet title={title} onClose={prepared ? cancel : done} testid="wallet-pay-sheet">
      <div className="tk-form-body">{body}</div>
      <div className="tk-sheet-foot">{foot}</div>
    </Sheet>
  );
}

/** The button, and what refused it in plain words (Try again on the same
 * key; Look again when what it pays changed). */
export function WalletPay({
  pays,
  amountKobo,
  what,
  inline = false,
  className = "tk-btn soft",
  onPaid,
  onChanged,
  ownBank,
  words = WALLET_PAY_WORDS,
  to,
  careful,
  note,
}: {
  pays: WalletPays;
  /** An invoice whose card offers the business's own bank account: that
   * account, to name in full on the check. */
  ownBank?: CardBankAccount | null;
  /** The button's words. */
  words?: string;
  /** The registered name of who is paid, to say on the check. */
  to?: string;
  /** What to know before paying it, and a line under the check. */
  careful?: string[];
  note?: string;
  /** What the person sees due: the server refuses when it is not so now. */
  amountKobo?: number;
  /** For a screen reader: which order, invoice or share. */
  what?: string;
  /** Shown in place (inside another sheet) rather than in a sheet. */
  inline?: boolean;
  className?: string;
  /** Paid (or sent): what it paid is read again. */
  onPaid?: () => void;
  /** It changed (another amount, paid or closed meanwhile): read again. */
  onChanged?: () => void;
}) {
  const host = useContext(HostCtx);
  // One key per payment: Try again sends the same one, so it is made once;
  // once prepared or refused, the next press is a new payment.
  const [key, setKey] = useState(walletPayKey);
  const [preparing, setPreparing] = useState(false);
  const [error, setError] = useState<unknown>();
  // Refused amount_changed: what is due now, offered as "Pay ₦X".
  const [newAmount, setNewAmount] = useState<number>();
  // The amount asked: the one shown, or the new one the person chose.
  const [asked, setAsked] = useState(amountKobo);
  // Held here only in place, or with no frame to hold it.
  const [held, setHeld] = useState<Held>();

  const prepare = async (amount = asked) => {
    if (preparing) return;
    setPreparing(true);
    setError(undefined);
    setNewAmount(undefined);
    setAsked(amount);
    try {
      const r = await postOnce<{ payment: Payment }>("/v1/me/payments", key, walletPayBody(pays, amount));
      setKey(walletPayKeyAfter(key));
      const h: Held = { payment: r.payment, onPaid, onChanged, ownBank, to, careful, note };
      if (host && !inline) host(h);
      else setHeld(h);
    } catch (e) {
      // Another amount now: read what is due, to offer paying that.
      let read: number | undefined;
      const path = walletPayDuePath(pays);
      if (e instanceof ApiError && e.body.code === "amount_changed" && path)
        read = await get<{ due_kobo?: number }>(path).then(
          (x) => x.due_kobo,
          () => undefined,
        );
      setNewAmount(walletPayNewAmount(e, read, amount));
      setError(e);
      setKey(walletPayKeyAfter(key, e));
    } finally {
      setPreparing(false);
    }
  };

  return (
    <>
      {!held && (
        <button type="button" className={className} disabled={preparing} onClick={() => void prepare(amountKobo)} data-testid="wallet-pay">
          {preparing ? "One moment…" : words}
          {what && <span className="sr-only"> for {what}</span>}
        </button>
      )}
      {error ? (
        <div className="wallet-pay-said" data-testid="wallet-pay-refused">
          <PayRefusal
            error={error}
            action={
              newAmount !== undefined ? (
                // Paid at the new amount only once the person says so: a
                // new request, so a new key.
                <button type="button" className="tk-btn soft" disabled={preparing} onClick={() => void prepare(newAmount)} data-testid="wallet-pay-new-amount">
                  Pay {naira(newAmount)}
                  {what && <span className="sr-only"> for {what}</span>}
                </button>
              ) : walletPayRetry(error) ? (
                <button type="button" className="tk-btn soft" disabled={preparing} onClick={() => void prepare(asked)} data-testid="wallet-pay-again">
                  Try again
                </button>
              ) : walletPayLookAgain(error) && onChanged ? (
                <LookAgain
                  onClick={() => {
                    setError(undefined);
                    onChanged();
                  }}
                />
              ) : undefined
            }
          />
        </div>
      ) : null}
      {held && <WalletPayFlow key={held.payment.id} held={held} inline={inline} onClose={() => setHeld(undefined)} />}
    </>
  );
}
