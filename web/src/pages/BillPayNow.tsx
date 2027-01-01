// Pay from wallet on a linked supplier's bill, on the web (the phone's
// chat/bill_pay_now.dart; docs/spec/invoices-and-money-log.md §6.7): the
// bill page, the chat's bill sheet and the link chat's bill card offer
// "Pay from wallet" (wallet_now: at once) or "Ask to pay from wallet"
// (wallet_approval: staff, sent for approval) as the server's ways say.
// Pay from wallet reads the bill's quote (`?quote=true`: wallet to wallet
// at once and free, or by bank with its fee) and shows what is paid, how
// it goes, the wallet now and after, and that paying closes a transfer
// number that is open; it is confirmed with the PIN (where it may pay this
// one) or a passkey for bill:<id>, then POST /v1/bills/{id}/pay-now with
// its Idempotency-Key. The answer is said as the phone says it (paid,
// paying followed until it lands, "Sent to Tunde to approve"); a route
// that changed since the sheet showed it shows the sheet again.

import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { ApiError, get, postOnce } from "../api";
import { KitField, Sheet, useSheetHold } from "../kit";
import { billPath, type Bill } from "../lib/bills";
import {
  afterPayNow,
  payingNow,
  payNowFee,
  payNowKey,
  payNowSaid,
  pendingLine,
  proofWay,
  ROUTE_CHANGED_TITLE,
  ROUTE_CHANGED_WORDS,
  routeWords,
  TRANSFER_OPEN_TITLE,
  TRANSFER_OPEN_WORDS,
  underWay,
  walletWay,
  WALLET_WAY_WORDS,
  WALLET_SHORT_TITLE,
  walletShortWords,
  type PayNowOut,
} from "../lib/billPayNow";
import { naira } from "../lib/invoices";
import type { PayBalance } from "../lib/payments";
import { PIN_DIGITS } from "../lib/pin";
import { passkeysSupported, stepUpAssert } from "../passkeys";
import { toast } from "../toast";
import { ErrorBox } from "../ui";
import { NoVoice } from "../voice";

/** A bill read live (GET /v1/bills/{id}: its ways, the payment under way),
 * read again every few seconds while a payment of it is on its way, until
 * it lands. Answers what it was given until the read comes (and when the
 * read fails: an older server). */
export function useLiveBill(id: string, initial?: Bill) {
  const [bill, setBill] = useState<Bill | undefined>(initial);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (initial) setBill(initial);
  }, [initial]);
  const reread = useCallback(
    () =>
      get<Bill>(billPath(id)).then(
        (b) => (setBill(b), setFailed(false)),
        () => setFailed(true),
      ),
    [id],
  );
  useEffect(() => {
    if (id) void reread();
  }, [id, reread]);
  const paying = !!bill && payingNow(bill);
  const rounds = useRef(0);
  useEffect(() => {
    if (!paying) {
      rounds.current = 0;
      return;
    }
    if (rounds.current++ > 60) return;
    const t = window.setTimeout(() => void reread(), 3000);
    return () => window.clearTimeout(t);
  }, [paying, bill, reread]);
  return { bill, setBill, reread, failed };
}

/** Says pay-now's answer, as the phone does. */
export function sayPayNow(out: PayNowOut, b: Bill) {
  const s = payNowSaid(out, b);
  if (s.words) toast(s.words, s.error ? "error" : "success");
}

/** Holds the sheet it is in open while a confirm is on its way. */
function HoldWhile({ busy }: { busy: boolean }) {
  useSheetHold(busy);
  return null;
}

/** Pay from wallet on [bill]: the button's words, Pay pressed (start), and,
 * once the quote is read, the confirm (view and foot) for the caller to
 * show in its sheet or page. [onAnswer] gets what the server said. */
export function useBillWallet(bill: Bill, onAnswer: (out: PayNowOut, b: Bill) => void) {
  const way = walletWay(bill);
  const [quote, setQuote] = useState<Bill>();
  const [balance, setBalance] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [changed, setChanged] = useState(false);
  const [pin, setPin] = useState("");
  // One key per payment: sent again only when it may not have reached
  // Taskiem; a new one once the server answered.
  const key = useRef(payNowKey());
  const answer = useRef(onAnswer);
  answer.current = onAnswer;

  const close = () => {
    setQuote(undefined);
    setError(undefined);
    setPin("");
    setChanged(false);
  };
  const refused = (e: unknown, b: Bill) => {
    const retry = e instanceof ApiError && (e.status === 0 || e.status === 429 || e.status >= 500);
    if (!retry) key.current = payNowKey();
    setPin("");
    if (e instanceof ApiError && e.body.code === "route_changed" && e.body.pay_now) {
      // Shown again with the new way and its fee, before anything goes.
      setQuote({ ...b, pay_now: e.body.pay_now as Bill["pay_now"] });
      setChanged(true);
      setError(undefined);
      return;
    }
    setError(e);
  };
  const send = async (b: Bill, proof: Record<string, unknown>) => {
    const out = await postOnce<PayNowOut>(`${billPath(b.id)}/pay-now`, key.current, { ...proof, route: b.pay_now?.route });
    key.current = payNowKey();
    close();
    answer.current(out, b);
  };
  const start = async () => {
    if (busy) return;
    setBusy(true);
    setError(undefined);
    let b = bill;
    try {
      // The bank's fee asked for now, as the sheet opens.
      b = await get<Bill>(`${billPath(bill.id)}?quote=true`);
      const w = walletWay(b);
      if (!b.pay_now || b.due_kobo <= 0 || !w) {
        setError(new Error(b.due_kobo <= 0 ? `Nothing is left to pay on ${b.reference}.` : "This bill can’t be paid from your wallet now."));
        return;
      }
      // Staff: sent for approval at once, nothing to confirm.
      if (w === "approval" || b.pay_now.step_up.length === 0) {
        await send(b, {});
        return;
      }
      setBalance(null);
      void get<PayBalance>("/v1/payments/balance").then(
        (x) => setBalance(typeof x.available_kobo === "number" ? x.available_kobo : null),
        () => undefined,
      );
      setChanged(false);
      setPin("");
      setQuote(b);
    } catch (e) {
      refused(e, b);
    } finally {
      setBusy(false);
    }
  };
  const confirm = async (how: "pin" | "passkey") => {
    const b = quote;
    if (!b || busy) return;
    setBusy(true);
    setError(undefined);
    try {
      if (how === "pin") await send(b, { pin });
      else await send(b, { passkey: await stepUpAssert("money.pay", `bill:${b.id}`) });
    } catch (e) {
      refused(e, b);
    } finally {
      setBusy(false);
    }
  };

  const r = quote?.pay_now;
  const proof = proofWay(r?.step_up ?? [], passkeysSupported());
  const amount = quote?.due_kobo ?? 0;
  const fee = r ? payNowFee(r) : 0;
  // Read, and less than it takes: it would only be refused.
  const short = balance !== null && balance < amount + fee;
  const transferOpen = quote?.transfer?.state === "open" || quote?.transfer?.state === "asking";
  const view =
    quote && r ? (
      <section className="bill-pay-now" aria-label="Pay from wallet" data-testid="bill-pay-now">
        <HoldWhile busy={busy} />
        {changed && (
          <div className="pay-warn warn" role="alert" data-testid="bill-pay-changed">
            <b>{ROUTE_CHANGED_TITLE}.</b> {ROUTE_CHANGED_WORDS}
          </div>
        )}
        <div className="pay-check" data-testid="pay-check">
          <span className="pay-check-label">Paying</span>
          <strong className="pay-check-name">{quote.supplier_name}</strong>
          <span className="pay-check-sub">For bill {quote.reference} · From your Taskiem wallet</span>
          <dl className="pay-check-facts">
            <div>
              <dt>Amount</dt>
              <dd data-testid="pay-amount">{naira(amount)}</dd>
            </div>
            <div>
              <dt>How</dt>
              <dd data-testid="bill-pay-route">{routeWords(r)}</dd>
            </div>
            {r.route === "bank" && (
              <div>
                <dt>Fee</dt>
                <dd data-testid="pay-fee">{r.fee_kobo !== undefined ? naira(r.fee_kobo) : "A small bank fee"}</dd>
              </div>
            )}
            {balance !== null && (
              <>
                <div>
                  <dt>Wallet now</dt>
                  <dd data-testid="bill-pay-balance">{naira(balance)}</dd>
                </div>
                {!short && (
                  <div>
                    <dt>After paying</dt>
                    <dd data-testid="pay-balance-after">{naira(balance - amount - fee)}</dd>
                  </div>
                )}
              </>
            )}
          </dl>
        </div>
        {transferOpen && (
          <div className="pay-warn warn" role="note" data-testid="bill-pay-transfer-open">
            <b>{TRANSFER_OPEN_TITLE}.</b> {TRANSFER_OPEN_WORDS}
          </div>
        )}
        {short && (
          <div className="pay-warn warn" role="alert" data-testid="bill-pay-short">
            <b>{WALLET_SHORT_TITLE}.</b> {walletShortWords(amount + fee - balance)}
          </div>
        )}
        {short ? null : proof.pin ? (
          <form
            className="pay-code"
            onSubmit={(e) => {
              e.preventDefault();
              if (pin.length === PIN_DIGITS) void confirm("pin");
            }}
          >
            {/* No microphone while the PIN is asked. */}
            <NoVoice />
            <KitField label="Your PIN" hint="Taskiem never asks for your PIN in a message.">
              <input
                type="password"
                inputMode="numeric"
                autoComplete="off"
                maxLength={PIN_DIGITS}
                value={pin}
                onChange={(e) => setPin(e.target.value.replace(/\D/g, ""))}
                data-testid="pay-pin"
              />
            </KitField>
            {proof.passkey && (
              <button type="button" className="link" disabled={busy} onClick={() => void confirm("passkey")} data-testid="bill-pay-passkey">
                Use passkey
              </button>
            )}
          </form>
        ) : (
          !proof.passkey && (
            <div className="pay-warn warn" role="alert" data-testid="pay-needs-passkey">
              Paying this needs a passkey on this browser: add one under Account first.
            </div>
          )
        )}
        <ErrorBox error={error} />
      </section>
    ) : null;
  const foot = quote ? (
    <>
      <button type="button" className="tk-btn soft" onClick={close} disabled={busy}>
        Cancel
      </button>
      {short ? null : proof.pin ? (
        <button
          type="button"
          className="tk-cta"
          disabled={busy || pin.length !== PIN_DIGITS}
          onClick={() => void confirm("pin")}
          data-testid="pay-confirm"
        >
          {busy ? "Paying…" : `Pay ${naira(amount)}`}
        </button>
      ) : proof.passkey ? (
        <button type="button" className="tk-cta" disabled={busy} onClick={() => void confirm("passkey")} data-testid="pay-confirm">
          {busy ? "Paying…" : "Pay with passkey"}
        </button>
      ) : null}
    </>
  ) : null;
  /** The button: Pay from wallet, or Ask to pay from wallet. */
  const button = (className: string, what?: string) =>
    way ? (
      <button type="button" className={className} disabled={busy} onClick={() => void start()} data-testid="bill-wallet-pay">
        {busy && !quote ? "One moment…" : WALLET_WAY_WORDS[way]}
        {what && <span className="sr-only"> {what}</span>}
      </button>
    ) : null;
  return {
    way,
    start,
    button,
    open: !!quote,
    close,
    view,
    foot,
    /** What refused it before the confirm opened. */
    said: quote ? null : <ErrorBox error={error} />,
  };
}

/** The ways to pay on a bill's card in the link chat, read live: its old
 * Pay (the bill, opened) and Pay from wallet where the server offers it;
 * while a payment of it is under way, that in words, no Pay; paid,
 * nothing. Where the bill cannot be read, the old Pay alone. */
export function BillCardPay({ id, reference, pay }: { id: string; reference: string; pay: (primary: boolean) => ReactNode }) {
  const live = useLiveBill(id);
  const b = live.bill;
  if (!b) return <>{pay(true)}</>;
  return <BillCardPayOf bill={b} reference={reference} pay={pay} setBill={live.setBill} reread={live.reread} />;
}

function BillCardPayOf({
  bill: b,
  reference,
  pay,
  setBill,
  reread,
}: {
  bill: Bill;
  reference: string;
  pay: (primary: boolean) => ReactNode;
  setBill: (b: Bill) => void;
  reread: () => Promise<unknown>;
}) {
  const w = useBillWallet(b, (out, q) => {
    sayPayNow(out, q);
    setBill(afterPayNow(b, out));
    void reread();
  });
  if (b.status === "paid" || b.status === "void" || b.due_kobo <= 0) return null;
  const line = pendingLine(b);
  if (underWay(b))
    return (
      <span className="tk-row-sub" role="status" data-testid="bill-pending">
        {line}
      </span>
    );
  return (
    <>
      {pay(!w.way)}
      {w.button("small primary", reference)}
      {w.said}
      {w.open && (
        <Sheet title={`Pay ${b.supplier_name}`} onClose={w.close} testid="bill-pay-sheet">
          <div className="tk-form-body">{w.view}</div>
          <div className="tk-sheet-foot tk-foot-two">{w.foot}</div>
        </Sheet>
      )}
    </>
  );
}
