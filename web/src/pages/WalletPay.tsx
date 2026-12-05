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
// In a sheet of its own; inside another sheet (a chat's orders, the shop),
// in place, so one sheet never opens over another.

import { useState, type ReactNode } from "react";
import { post, postOnce } from "../api";
import { Sheet } from "../kit";
import type { Payment } from "../lib/payments";
import { WALLET_PAY_WORDS, walletPayBody, walletPayKey, walletPayKeyAfter, walletPayLookAgain, walletPayRetry, type WalletPays } from "../lib/walletPay";
import { PayCheck, PayRefusal, payWords, Sent, usePayConfirm } from "./PaySheet";

export function WalletPay({
  pays,
  amountKobo,
  what,
  inline = false,
  className = "tk-btn soft",
  onPaid,
  onChanged,
}: {
  pays: WalletPays;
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
  // One key per payment: Try again sends the same one, so it is made once;
  // once prepared or refused, the next press is a new payment.
  const [key, setKey] = useState(walletPayKey);
  const [preparing, setPreparing] = useState(false);
  const [error, setError] = useState<unknown>();
  const [prepared, setPrepared] = useState<Payment>();
  const [sent, setSent] = useState<Payment>();
  // Confirmed: where it went, with its receipt; what it paid is read
  // again on Done (read now, the order or card would take this away).
  const pay = usePayConfirm(prepared, (x) => {
    setSent(x);
    setPrepared(undefined);
  });

  const prepare = async () => {
    if (preparing) return;
    setPreparing(true);
    setError(undefined);
    try {
      const r = await postOnce<{ payment: Payment }>("/v1/me/payments", key, walletPayBody(pays, amountKobo));
      setKey(walletPayKeyAfter(key));
      setSent(undefined);
      setPrepared(r.payment);
    } catch (e) {
      setError(e);
      setKey(walletPayKeyAfter(key, e));
    } finally {
      setPreparing(false);
    }
  };
  // Cancel: the prepared payment is cancelled, so it never waits to be
  // confirmed by mistake.
  const cancel = () => {
    const x = prepared;
    setPrepared(undefined);
    if (x) void post(`/v1/me/payments/${encodeURIComponent(x.id)}/cancel`).catch(() => undefined);
  };
  const done = () => {
    setSent(undefined);
    onPaid?.();
  };
  const lookAgain = (e: unknown) =>
    walletPayLookAgain(e) && onChanged ? (
      <button
        type="button"
        className="tk-btn soft"
        onClick={() => {
          setError(undefined);
          setPrepared(undefined);
          onChanged();
        }}
        data-testid="wallet-pay-look"
      >
        Look again
      </button>
    ) : undefined;

  const button = (
    <button type="button" className={className} disabled={preparing} onClick={() => void prepare()} data-testid="wallet-pay">
      {preparing ? "One moment…" : WALLET_PAY_WORDS}
      {what && <span className="sr-only"> for {what}</span>}
    </button>
  );
  const refused = error ? (
    <div className="wallet-pay-said" data-testid="wallet-pay-refused">
      <PayRefusal
        error={error}
        action={
          walletPayRetry(error) ? (
            <button type="button" className="tk-btn soft" disabled={preparing} onClick={() => void prepare()} data-testid="wallet-pay-again">
              Try again
            </button>
          ) : (
            lookAgain(error)
          )
        }
      />
    </div>
  ) : null;

  // What a sheet holds: the payment to check and confirm, or where it went.
  const title = prepared ? "Check and pay" : "Paid from your wallet";
  const x = prepared ?? sent;
  const body: ReactNode = x ? (
    <>
      {x.pays && (
        <p className="wallet-pay-what" data-testid="wallet-pay-what">
          <span className="tk-kicker">From your wallet</span>
          <strong>{x.pays.title}</strong>
        </p>
      )}
      <PayCheck x={x} />
      {sent ? <Sent x={sent} /> : pay.view}
      {prepared && pay.error !== undefined && lookAgain(pay.error)}
    </>
  ) : null;
  const foot: ReactNode = prepared ? (
    <>
      <div className="tk-form-foot-two">
        <button type="button" className="tk-btn soft" onClick={cancel} disabled={pay.busy} data-testid="wallet-pay-cancel">
          Cancel
        </button>
        <button type="button" className="tk-cta" onClick={() => void pay.confirm(pay.again)} disabled={pay.busy || walletPayLookAgain(pay.error)} data-testid="pay-confirm">
          {pay.busy ? "Confirming…" : payWords(prepared, pay.again)}
        </button>
      </div>
      <p className="pay-foot-hint">You confirm with your PIN or your passkey. Nothing is paid before.</p>
    </>
  ) : sent ? (
    <button type="button" className="tk-cta" onClick={done} data-testid="wallet-pay-done">
      Done
    </button>
  ) : null;

  if (inline)
    return (
      <>
        {!x && button}
        {refused}
        {x && (
          <section className="wallet-pay-inline" aria-label={title} data-testid="wallet-pay-sheet">
            <h3 className="wallet-pay-head">{title}</h3>
            {body}
            <div className="wallet-pay-foot">{foot}</div>
          </section>
        )}
      </>
    );
  return (
    <>
      {button}
      {refused}
      {x && (
        <Sheet title={title} onClose={prepared ? cancel : done} testid="wallet-pay-sheet">
          <div className="tk-form-body">{body}</div>
          <div className="tk-sheet-foot">{foot}</div>
        </Sheet>
      )}
    </>
  );
}
