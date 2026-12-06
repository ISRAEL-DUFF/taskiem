// A payment in the chat it was paid from (docs/spec/chat-pay-people.md,
// "After"; build-plan-gaps H7): its diary line, "Paid Chidi Okeke ₦45,000
// (delivery) · GTBank ••6789", shown as the payment stands now ("Received
// by the bank", or "Failed: refunded to your balance" with Try again); a
// batch's one line with how its rows stand; a receipt sent into the chat;
// and the card a staff member sees when the business paid them.

import { apiHref, pageLink } from "../lib/youMoney";
import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { get, post } from "../api";
import { naira } from "../lib/invoices";
import { progressWords, type PaymentBatch } from "../lib/batches";
import { diaryState, type Payment } from "../lib/payments";
import { toast } from "../toast";
import { SmartPart } from "./SmartPay";
import { AddToSavedInline } from "./SavedSuggest";
import { BillToken } from "./BillCard";
import { billDiaryWords, billWhat, customerWords, isBill, nameLabel } from "../lib/billbuy";

/** How a payment (or a batch) a diary line names stands now, after its
 * words; Try again on one that did not reach them. */
export function PayDiaryState({
  payment,
  batch,
}: {
  payment?: string;
  batch?: string;
}) {
  const [x, setX] = useState<Payment | null>();
  const [b, setB] = useState<PaymentBatch | null>();
  const [busy, setBusy] = useState(false);
  const navigate = useNavigate();
  useEffect(() => {
    let live = true;
    let timer = 0;
    const load = () => {
      if (payment)
        get<{ payment: Payment }>(
          `/v1/payments/${encodeURIComponent(payment)}`,
        ).then(
          (r) => {
            if (!live) return;
            setX(r.payment);
            // Still on its way: asked again in a while.
            if (["sending", "unknown", "waiting_ok"].includes(r.payment.status))
              timer = window.setTimeout(load, 15_000);
          },
          () => live && setX(null),
        );
      else if (batch)
        get<{ batch: PaymentBatch }>(
          `/v1/payment-batches/${encodeURIComponent(batch)}`,
        ).then(
          (r) => live && setB(r.batch),
          () => live && setB(null),
        );
    };
    load();
    return () => {
      live = false;
      window.clearTimeout(timer);
    };
  }, [payment, batch]);
  if (b)
    return (
      <span className="pay-diary-state info" data-testid="pay-diary-state">
        {" "}
        · {progressWords(b)}
      </span>
    );
  if (!x) return null;
  const st = diaryState(x);
  // A purchase: bought, not received by a bank.
  const bw = isBill(x) ? billDiaryWords(x.status) : null;
  if (bw) st.words = bw;
  const again = async () => {
    setBusy(true);
    try {
      const r = await post<{ payment: Payment }>(
        `/v1/payments/${encodeURIComponent(x.id)}/again`,
      );
      navigate(pageLink(`/payments/${encodeURIComponent(r.payment.id)}`));
    } catch (e) {
      toast(
        e instanceof Error
          ? e.message
          : "It could not be prepared again just now.",
        "error",
      );
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <span
        className={`pay-diary-state ${st.tone}`}
        data-testid="pay-diary-state"
      >
        {" "}
        · {st.words}
      </span>
      {/* Paid to a new account whose bank's name is a saved person's. */}
      {!isBill(x) && <AddToSavedInline payment={x.id} wanted={x.status === "paid" || x.status === "sending"} />}
      {st.again && (
        <button
          type="button"
          className="tk-btn soft pay-diary-again"
          onClick={() => void again()}
          disabled={busy}
          data-testid="pay-try-again"
        >
          Try again
        </button>
      )}
    </>
  );
}

/** A receipt sent into the chat, or a payment to this person ("paid
 * you"): a small card with its words, and the receipt's PDF. */
export function PayChatCard({
  kind,
  text,
  payment,
  status,
}: {
  kind: "receipt" | "paid_you";
  text: string;
  payment?: string;
  /** How a "paid you" card's payment stands now: reversed when the bank
   * sent it back (Settled 6: the card follows it). */
  status?: string;
}) {
  const back =
    kind === "paid_you" && (status === "reversed" || status === "failed");
  return (
    <div
      className="pay-chat-card"
      data-testid={kind === "receipt" ? "pay-receipt-card" : "pay-paid-you"}
    >
      <span className="pay-chat-card-label">
        {kind === "receipt" ? "Receipt" : back ? "Came back" : "Paid to you"}
      </span>
      <strong>{text}</strong>
      {back && (
        <span
          className="pay-diary-state danger"
          data-testid="pay-paid-you-back"
        >
          It did not reach your account: the bank sent it back.
        </span>
      )}
      {kind === "receipt" && payment && (
        <a
          href={apiHref(`/v1/payments/${encodeURIComponent(payment)}/receipt/pdf`)}
          target="_blank"
          rel="noreferrer"
        >
          Open the receipt (PDF)
        </a>
      )}
    </div>
  );
}

/** How a prepared payment's card says it stands, once it is not to pay. */
const readyWords: Record<string, string> = {
  sending: "Sent: waiting for the bank",
  paid: "Paid",
  failed: "Did not go through",
  cancelled: "Cancelled",
  reversed: "Came back",
};

/** A payment Taskiem prepared from the chat's words: its words, and Check
 * and pay, which opens its own page here to confirm it (never a link in
 * the words); once confirmed or cancelled, how it stands. One taken from
 * a Smarto says which account, with Change while it is not sent: the
 * card then follows the payment prepared in its place, in the words the
 * server wrote again for it (else the words it came with). */
export function PayReadyCard({
  text,
  payment,
  status,
}: {
  text: string;
  payment?: string;
  status?: string;
}) {
  const [x, setX] = useState<Payment>();
  // Changed to another account: the words the server wrote again for it,
  // in the person's own language (the chat's history keeps them).
  const [changed, setChanged] = useState<string>();
  // Read while it is to pay, and once paid (a purchase's token).
  const wanted = !!payment && (!status || status === "prepared" || status === "paid");
  useEffect(() => {
    if (!wanted || !payment) return;
    let live = true;
    get<{ payment: Payment }>(`/v1/payments/${encodeURIComponent(payment)}`).then(
      (r) => live && setX(r.payment),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [payment, wanted]);
  const id = x?.id ?? payment;
  const st = x?.status ?? status;
  const open = !st || st === "prepared";
  const words = changed ?? text;
  // A purchase: what is bought, the name its biller found large, the
  // number masked and a meter's address; once paid, the meter's token.
  const bill = isBill(x) ? x?.bill : undefined;
  return (
    <div className="pay-chat-card" data-testid="pay-ready-card">
      <span className="pay-chat-card-label">{bill ? (open ? "Ready to buy" : "Bought") : "Ready to pay"}</span>
      {bill && x ? (
        <>
          <strong data-testid="pay-ready-what">{billWhat(x)}</strong>
          <span className="pay-chat-card-label">{bill.customer_name ? nameLabel(bill.customer_field) : "For"}</span>
          <strong className="pay-chat-card-name" data-testid="pay-ready-name">
            {bill.customer_name || x.payee}
          </strong>
          <span className="pay-chat-card-sub">
            {customerWords(bill.customer_field)} {bill.customer}
            {bill.address ? ` · ${bill.address}` : ""}
          </span>
          {x.fee_quote_kobo != null && open && <span className="pay-chat-card-sub">Fee {naira(x.fee_quote_kobo)}</span>}
          {st === "paid" && <BillToken bill={bill} />}
        </>
      ) : (
        <strong>{words}</strong>
      )}
      {x?.smart && !bill && <SmartPart
          x={x}
          onChanged={(p, cardText) => {
            setX(p);
            if (cardText) setChanged(cardText);
          }}
        />}
      {open && id ? (
        <Link
          className="button small primary"
          to={pageLink(`/payments/${encodeURIComponent(id)}`)}
          data-testid="pay-ready-go"
        >
          Check and pay
        </Link>
      ) : (
        <span className="pay-diary-state" data-testid="pay-ready-state">
          {(bill && billDiaryWords(st ?? "")) || readyWords[st ?? ""] || st}
        </span>
      )}
    </div>
  );
}

/** A receipt's words: "Paid Chidi Okeke ₦45,000 for a delivery". */
export const receiptLine = (
  x: Pick<Payment, "payee" | "account_name" | "amount_kobo">,
) => `Paid ${x.account_name || x.payee} ${naira(x.amount_kobo)}`;
