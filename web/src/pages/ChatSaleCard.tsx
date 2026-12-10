import { useState } from "react";
import { createPortal } from "react-dom";
import { get, post } from "../api";
import { KitLoading, Sheet } from "../kit";
import {
  lowWords,
  paidHowWords,
  receiptSharedLine,
  receiptShareWords,
  soldWords,
  type OneSale,
  type SaleCard,
} from "../lib/salecard";
import { formatPrice } from "../lib/storefront";
import { toast } from "../toast";
import { ErrorBox, fmtTime, useLoad } from "../ui";

// The Sale card in the Taskiem chat (lib/salecard.ts): what a sale from the
// chat's Sell sheet was, with See the sale (a sheet of the sale as it is
// now) and Send receipt (its signed link, shared from the device's own
// share menu, or copied).

export function SaleChatCard({
  card,
  when,
  onDiary,
}: {
  card: SaleCard;
  /** The stamp: "You, 10:14". */
  when: React.ReactNode;
  /** The receipt was shared: its line is in the chat. */
  onDiary?: () => void;
}) {
  const [open, setOpen] = useState<DOMRect | null>();
  const [busy, setBusy] = useState(false);
  const how = paidHowWords(card.paid_how);
  const low = lowWords(card.left);
  const sendReceipt = async () => {
    setBusy(true);
    try {
      const r = await get<OneSale>(
        `/v1/stock/sales/${encodeURIComponent(card.sale_id)}`,
      );
      if (!r.receipt_url) {
        toast("This sale has no receipt to send.", "error");
        return;
      }
      const words = receiptShareWords(r.business, r.receipt_url);
      const nav = navigator as Navigator & {
        share?: (d: ShareData) => Promise<void>;
      };
      if (nav.share) {
        await nav.share({ title: `Receipt ${card.reference}`, text: words });
        // Shared: a line in the chat says so.
        await post("/v1/chat-diary", {
          where: "taskiem",
          text: receiptSharedLine(card.reference),
        }).then(onDiary, () => undefined);
      } else {
        await navigator.clipboard.writeText(words);
        toast("Receipt link copied", "success");
      }
    } catch (e) {
      if (!(e instanceof DOMException && e.name === "AbortError"))
        toast(e instanceof Error ? e.message : "Could not send it", "error");
    } finally {
      setBusy(false);
    }
  };
  return (
    <article
      className="tk-approve tk-sale"
      aria-label={`Sale ${card.reference}: ${formatPrice(card.amount_kobo)}, ${how}`}
      data-testid="sale-card"
    >
      <span className="tk-approve-head">
        <span className="tk-kicker">{`Sale · ${card.reference}`}</span>
        <span className="tk-pill plain">{how}</span>
      </span>
      <span className="tk-sale-words">
        <b className="tk-sale-total">{formatPrice(card.amount_kobo)}</b>
        <span className="tk-sale-line">{soldWords(card.lines)}</span>
        {low.map((l) => (
          <span key={l} className="tk-sale-low" data-testid="sale-low">
            {l}
          </span>
        ))}
      </span>
      <span className="tk-approve-acts">
        <button
          type="button"
          className="tk-alert-soft"
          onClick={(e) => setOpen(e.currentTarget.getBoundingClientRect())}
        >
          See the sale
        </button>
        <button
          type="button"
          className="tk-alert-go"
          disabled={busy}
          onClick={() => void sendReceipt()}
        >
          Send receipt
        </button>
      </span>
      <span className="tk-sale-when">{when}</span>
      {/* Out of the conversation's log, as the alerts' sheets. */}
      {open !== undefined &&
        createPortal(
          <SaleSheet
            id={card.sale_id}
            from={open}
            onClose={() => setOpen(undefined)}
          />,
          document.body,
        )}
    </article>
  );
}

/** One sale, as it is now: the total, when, how it was paid, its
 * reference and its lines. */
export function SaleSheet({
  id,
  from,
  onClose,
}: {
  id: string;
  from?: DOMRect | null;
  onClose: () => void;
}) {
  const one = useLoad(
    () => get<OneSale>(`/v1/stock/sales/${encodeURIComponent(id)}`),
    [id],
  );
  const x = one.data?.sale;
  return (
    <Sheet
      title={x ? `Sale ${x.reference}` : "Sale"}
      from={from}
      onClose={onClose}
      testid="sale-sheet"
    >
      {!x ? (
        one.error ? (
          <ErrorBox error={one.error} />
        ) : (
          <KitLoading label="Loading the sale…" />
        )
      ) : (
        <div className="tk-sheet-list tk-form-body">
          <div className="tk-review-total">
            <span>Total</span>
            <b>{formatPrice(x.amount_kobo)}</b>
          </div>
          <ul className="tk-lines">
            <li>
              <span>When</span>
              <b>{fmtTime(x.sold_at)}</b>
            </li>
            <li>
              <span>Paid</span>
              <b>{paidHowWords(x.paid_how)}</b>
            </li>
            <li>
              <span>Reference</span>
              <b>{x.reference}</b>
            </li>
            {x.undone_at && (
              <li>
                <span>Undone</span>
                <b>{fmtTime(x.undone_at)}</b>
              </li>
            )}
          </ul>
          <ul className="tk-lines" aria-label="What was sold">
            {x.lines.map((l, i) => (
              <li key={i}>
                <span>
                  {l.quantity} {l.item} at {formatPrice(l.price_kobo)}
                </span>
                <b>{formatPrice(l.line_kobo)}</b>
              </li>
            ))}
          </ul>
        </div>
      )}
    </Sheet>
  );
}
