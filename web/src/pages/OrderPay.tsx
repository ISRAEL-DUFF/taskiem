// Paying for an order as soon as the seller accepts it, on the web (the
// phone's chat/order_pay.dart; docs/spec/business-links.md, "Paying for an
// order now"): the choice on the order's review, and the pay sheet the
// chat opens when the order is accepted, whose ways are its bill's own
// (BillPayNow.tsx, PayByTransfer.tsx), so it is paid once, and counted, as
// any bill is.

import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { get } from "../api";
import { Icon } from "../icons";
import { KitLoading, Sheet } from "../kit";
import { afterPayNow, approversWords, pendingLine, underWay, walletWay, WALLET_WAY_WORDS } from "../lib/billPayNow";
import type { Bill } from "../lib/bills";
import { naira } from "../lib/invoices";
import { laterIn, PAY_CONFIRM_HINT, PAY_NOW_HINT, PAY_NOW_RULE, orderToBePaid, payByLine, payChoice, payLaterHint, payWords, type PayHow, type PayLater, type PayWays } from "../lib/orderpay";
import type { PayBalance } from "../lib/payments";
import type { Purchase } from "../lib/purchases";
import { sayPayNow, useBillWallet, useLiveBill } from "./BillPayNow";
import { TransferCard, useBillTransfer } from "./PayByTransfer";

/** How will you pay? on an order's review: Pay now, or Pay later where the
 * seller gives it; with Pay now alone nothing is asked, only told. */
export function PayHowPick({
  later,
  how,
  onHow,
  total,
  seller,
  delivery,
  confirming = false,
}: {
  later?: PayLater;
  how: PayHow;
  onHow: (h: PayHow) => void;
  total: number;
  seller: string;
  /** Delivery is agreed in the chat (the seller offers no way of its own). */
  delivery: boolean;
  /** One a seller wrote for us, paid as it is confirmed. */
  confirming?: boolean;
}) {
  const row = (h: PayHow, name: string, hint: string) => (
    <label className="sf-radio">
      <input type="radio" name="order-pay" checked={how === h} onChange={() => onHow(h)} />
      <span>
        {name}
        <span className="block hint">{hint}</span>
      </span>
    </label>
  );
  return (
    <>
      {later && (
        <fieldset className="treat" data-testid="pay-how">
          <legend>
            <span className="treat-ask">How will you pay?</span>
          </legend>
          <div role="radiogroup" aria-label="How will you pay?">
            {row("now", "Pay now", confirming ? PAY_CONFIRM_HINT : PAY_NOW_HINT)}
            {row("later", "Pay later", payLaterHint(later, total, seller))}
          </div>
        </fieldset>
      )}
      <p className="tk-form-now" data-testid="pay-words">
        {payWords(later ? how : "now", !!later, delivery)}
      </p>
    </>
  );
}

/** How an order a seller wrote for us is paid, as it is confirmed: the
 * choice where the seller lets us pay later, else told (pays: the person
 * may pay for it). */
export function ConfirmPays({ ways, how, onHow, total, seller, pays }: { ways: PayWays | undefined; how: PayHow; onHow: (h: PayHow) => void; total: number; seller: string; pays: boolean }) {
  if (!ways || (!ways.now && !ways.later)) return null;
  if (payChoice(ways)) return <PayHowPick later={ways.later} how={how} onHow={onHow} total={total} seller={seller} delivery={false} confirming />;
  return (
    <p className="tk-form-now" data-testid="pay-words">
      {!ways.now
        ? `You pay ${laterIn(ways.later?.terms_days)}. ${payLaterHint(ways.later ?? {}, total, seller)}.`
        : `${pays ? "You pay as you confirm, by wallet or transfer." : "It is paid as you confirm: someone who can pay is asked to."} ${PAY_NOW_RULE}`}
    </p>
  );
}

/** Whether an order a seller wrote for us is paid, by this person, as it is
 * confirmed. */
export const paysOnConfirm = (ways: PayWays | undefined, how: PayHow, may: boolean): boolean => !!ways?.now && !(ways.later && how === "later") && may;

/** Said once a seller's order is confirmed, where nothing is paid here. */
export const confirmedWords = (p: Purchase, may: boolean): string =>
  orderToBePaid(p) && !may ? "Confirmed. Someone who can pay is asked to" : `Confirmed, and ${p.supplier} is told`;

/** The order just confirmed, to pay. */
export const confirmedOrder = (p: Purchase): OrderToPay => ({
  id: p.id,
  reference: p.reference,
  seller: p.supplier,
  amount_kobo: p.total_kobo,
  by: p.pay?.by,
  bill: p.pay?.bill,
  sub: `You confirmed ${p.reference} with ${p.supplier}`,
});

/** How an order is paid, asked as it is sent, or, confirming, as one a
 * seller wrote for us is confirmed. */
export function AskHowSheet({
  title,
  ok,
  purchase: p,
  confirming = false,
  onClose,
  onPick,
}: {
  title: string;
  ok: string;
  purchase: Purchase;
  confirming?: boolean;
  onClose: () => void;
  onPick: (how: PayHow) => void;
}) {
  const [how, setHow] = useState<PayHow>(confirming ? (p.pay_ways?.default ?? "now") : "now");
  return (
    <Sheet title={title} sub={`${naira(p.total_kobo)} to ${p.supplier}`} onClose={onClose} testid="ask-how-sheet">
      <div className="tk-sheet-list tk-form-body">
        <PayHowPick later={p.pay_ways?.later} how={how} onHow={setHow} total={p.total_kobo} seller={p.supplier} delivery={false} confirming={confirming} />
      </div>
      <div className="tk-sheet-foot">
        <button type="button" className="tk-cta" onClick={() => onPick(how)}>
          {ok}
        </button>
      </div>
    </Sheet>
  );
}

function Way({ icon, name, sub, first = false, disabled, onPick, testid }: { icon: Parameters<typeof Icon>[0]["name"]; name: string; sub: ReactNode; first?: boolean; disabled?: boolean; onPick: () => void; testid?: string }) {
  return (
    <li>
      <button type="button" className={`xfer-way${first ? " first" : ""}`} disabled={disabled} onClick={onPick} data-testid={testid}>
        <span className="tk-row-tile" aria-hidden="true">
          <Icon name={icon} />
        </span>
        <span className="xfer-way-words">
          <span className="xfer-way-name">{name}</span>
          <span className="tk-row-sub">{sub}</span>
        </span>
        <Icon name="chevron" />
      </button>
    </li>
  );
}

/** Told when an order's pay sheet closes, with the order's id. */
const PAY_CLOSED = "taskiem:order-pay-closed";

/** What is being paid: our order, and its bill once it is with us. */
export interface OrderToPay {
  id: string;
  reference: string;
  seller: string;
  amount_kobo: number;
  by?: string;
  bill?: string;
  /** What became of it, under the sheet's title; else that it is accepted. */
  sub?: string;
}

/** The order's bill: as given, else read from the order, asked again for a
 * few seconds while the seller's side is still making it; over says why
 * it needs no paying any more. */
function useOrderBill(o: OrderToPay): { bill?: string; missing: boolean; over?: string } {
  const [bill, setBill] = useState(o.bill);
  const [tries, setTries] = useState(0);
  const [over, setOver] = useState<string>();
  useEffect(() => {
    if (bill || over || tries > 6) return;
    let live = true;
    const t = window.setTimeout(
      () =>
        void get<{ purchase: Purchase }>(`/v1/stock/purchases/${encodeURIComponent(o.id)}`).then(
          ({ purchase: p }) => {
            if (!live) return;
            if (p.pay?.bill) setBill(p.pay.bill);
            else if (!orderToBePaid(p)) setOver(p.pay?.paid_at ? `${o.reference} is paid.` : `${o.reference} was cancelled. Nobody owes anything.`);
            else setTries((n) => n + 1);
          },
          () => live && setTries((n) => n + 1),
        ),
      tries === 0 ? 0 : 1500,
    );
    return () => {
      live = false;
      window.clearTimeout(t);
    };
  }, [bill, over, tries, o.id, o.reference]);
  return { bill, missing: !bill && tries > 6, over };
}

/** Pay for an accepted order: from the wallet or by transfer. `start` goes
 * straight to the way pressed on the card. */
export function OrderPaySheet({ order, start, onClose, onPaid }: { order: OrderToPay; start?: "wallet" | "transfer"; onClose: () => void; onPaid?: () => void }) {
  const { bill: id, missing, over } = useOrderBill(order);
  const live = useLiveBill(id ?? "");
  // The order's card, wherever it is, reads its bill again.
  const close = () => {
    window.dispatchEvent(new CustomEvent(PAY_CLOSED, { detail: order.id }));
    onClose();
  };
  const b = live.bill;
  return b ? (
    <PayOf order={order} bill={b} start={start} setBill={live.setBill} reread={live.reread} onClose={close} onPaid={onPaid} />
  ) : (
    <Sheet title={`Pay ${naira(order.amount_kobo)}`} sub={order.sub ?? `${order.seller} accepted your order`} onClose={close} testid="order-pay-sheet">
      <div className="tk-sheet-list tk-form-body">
        {over ? (
          <p className="tk-form-now" role="status">
            {over}
          </p>
        ) : missing || live.failed ? (
          <p className="tk-form-now" role="status">
            We can’t open this payment just now. Try again in a moment.
          </p>
        ) : (
          <KitLoading rows={2} label="Loading the ways to pay…" />
        )}
      </div>
    </Sheet>
  );
}

function PayOf({
  order,
  bill,
  start,
  setBill,
  reread,
  onClose,
  onPaid,
}: {
  order: OrderToPay;
  bill: Bill;
  start?: "wallet" | "transfer";
  setBill: (b: Bill) => void;
  reread: () => Promise<unknown>;
  onClose: () => void;
  onPaid?: () => void;
}) {
  const [step, setStep] = useState<"choose" | "transfer">("choose");
  const wallet = useBillWallet(bill, (out, q) => {
    sayPayNow(out, q);
    setBill(afterPayNow(bill, out));
    void reread();
    onPaid?.();
    if (out.state !== "failed") onClose();
  });
  const x = useBillTransfer(bill.id, bill, () => (void reread(), onPaid?.()));
  const [longer, setLonger] = useState(false);
  const [balance, setBalance] = useState<number>();
  const way = walletWay(bill);
  useEffect(() => {
    if (way !== "now") return;
    let live = true;
    get<PayBalance>("/v1/payments/balance").then(
      (r) => live && typeof r.available_kobo === "number" && setBalance(r.available_kobo),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [way]);
  const ways = bill.ways_to_pay ?? [];
  const byTransfer = ways.includes("transfer");
  const transfer = () => {
    setStep("transfer");
    if (x.t?.state !== "open" && x.t?.state !== "asking") void x.ask(false);
  };
  // The way pressed on the card, once.
  const begun = useRef(false);
  useEffect(() => {
    if (begun.current || !start) return;
    begun.current = true;
    if (start === "transfer" && byTransfer) transfer();
    else if (start === "wallet" && way) void wallet.start();
  });
  const fee = bill.pay_now?.route === "bank" ? "A small bank fee" : "Free";
  const walletLine =
    way === "approval"
      ? `${approversWords(bill.pay_now?.approvers, "The owner")} ${(bill.pay_now?.approvers?.length ?? 1) > 1 ? "approve" : "approves"} it`
      : balance === undefined
        ? fee
        : `${naira(balance)} in it${balance < bill.due_kobo ? " · not enough" : ` · ${fee}`}`;
  const done = bill.status === "paid" || bill.due_kobo <= 0;
  const gone = bill.status === "void";
  const pending = pendingLine(bill);
  const checkout = !byTransfer && ways.includes("checkout") ? bill.pay_link : undefined;
  return (
    <Sheet
      title={`Pay ${naira(bill.due_kobo > 0 ? bill.due_kobo : order.amount_kobo)}`}
      sub={order.sub ?? `${order.seller} accepted your order`}
      onClose={onClose}
      testid="order-pay-sheet"
    >
      <div className="tk-sheet-list tk-form-body">
        {wallet.open ? (
          wallet.view
        ) : step === "transfer" ? (
          <TransferCard
            t={x.t ?? { state: "asking" }}
            paidAt={x.t?.state === "paid" ? x.t.paid_at : undefined}
            busy={x.busy}
            onAgain={() => void x.ask(false)}
            onLonger={longer ? undefined : () => (setLonger(true), void x.ask(true))}
          />
        ) : gone || done || underWay(bill) ? (
          <p className="tk-form-now" role="status" data-testid="bill-pending">
            {gone ? `${order.reference} was cancelled. Nobody owes anything.` : done ? `${order.reference} is paid.` : pending}
          </p>
        ) : (
          <>
            {(way || byTransfer || checkout) && (
              <ul className="xfer-ways" aria-label="Ways to pay" data-testid="order-pay-ways">
                {way && <Way first icon="bolt" name={WALLET_WAY_WORDS[way]} sub={walletLine} onPick={() => void wallet.start()} testid="order-pay-wallet" />}
                {byTransfer && <Way first={!way} icon="money" name="Pay by transfer" sub="An account number for this order" onPick={transfer} testid="order-pay-transfer" />}
                {checkout && (
                  <li>
                    <a className={`xfer-way${way ? "" : " first"}`} href={checkout} target="_blank" rel="noreferrer">
                      <span className="tk-row-tile" aria-hidden="true">
                        <Icon name="card" />
                      </span>
                      <span className="xfer-way-words">
                        <span className="xfer-way-name">Pay on their checkout</span>
                        <span className="tk-row-sub">On {order.seller}&apos;s own page, by card or bank</span>
                      </span>
                      <Icon name="chevron" />
                      <span className="sr-only"> (opens a new tab)</span>
                    </a>
                  </li>
                )}
              </ul>
            )}
            {!way && !byTransfer && !checkout && (
              <p className="tk-form-now">
                There is no way to pay {order.seller} on Taskiem yet. Agree in the chat how to pay: they mark it paid.{" "}
                <Link to={`/bills/${encodeURIComponent(bill.id)}`}>See the bill</Link>
              </p>
            )}
            {wallet.said}
            <p className="tk-form-now">{payByLine(order.by ?? bill.pay_by)}</p>
          </>
        )}
      </div>
      {wallet.open ? (
        <div className="tk-sheet-foot tk-foot-two">{wallet.foot}</div>
      ) : (
        step === "transfer" && (
          <div className="tk-sheet-foot">
            <button type="button" className="tk-cta" onClick={onClose}>
              Done
            </button>
          </div>
        )
      )}
    </Sheet>
  );
}

/** The ways to pay on the accepted order's card: each opens the sheet at
 * its own step; while a payment is under way, that in words. */
export function OrderPayButtons({ order, onPaid }: { order: OrderToPay; onPaid?: () => void }) {
  const [open, setOpen] = useState<"choose" | "wallet" | "transfer">();
  // A change just accepted: its bill is read off the order once it has come.
  const { bill: id, missing, over } = useOrderBill(order);
  const live = useLiveBill(id ?? "");
  const b = live.bill;
  const { reread } = live;
  useEffect(() => {
    const again = (e: Event) => void ((e as CustomEvent<string>).detail === order.id && id && reread());
    window.addEventListener(PAY_CLOSED, again);
    return () => window.removeEventListener(PAY_CLOSED, again);
  }, [order.id, id, reread]);
  const sheet = open && (
    <OrderPaySheet order={{ ...order, bill: id }} start={open === "choose" ? undefined : open} onClose={() => setOpen(undefined)} onPaid={onPaid} />
  );
  if (b && underWay(b))
    return (
      <>
        <span className="tk-row-sub" role="status" data-testid="bill-pending">
          {pendingLine(b)}
        </span>
        {sheet}
      </>
    );
  if (over || (b && (b.status === "void" || b.due_kobo <= 0))) return <>{sheet}</>;
  // Read first, so that what is pressed is what can be done.
  if (!b && !missing && !live.failed) return <>{sheet}</>;
  const way = b && walletWay(b);
  const ways = b?.ways_to_pay ?? [];
  const what = <span className="sr-only"> {order.reference}</span>;
  return (
    <>
      {way && (
        <button type="button" className="small primary" onClick={() => setOpen("wallet")} data-testid="card-pay-wallet">
          {WALLET_WAY_WORDS[way]}
          {what}
        </button>
      )}
      {(ways.includes("transfer") || !way) && (
        <button type="button" className={way ? "small" : "small primary"} onClick={() => setOpen(ways.includes("transfer") ? "transfer" : "choose")} data-testid="card-pay-transfer">
          {ways.includes("transfer") ? "Pay by transfer" : "Pay"}
          {what}
        </button>
      )}
      {sheet}
    </>
  );
}
