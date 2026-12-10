// A sale's receipt at its own link (docs/spec/counter.md §7), for the
// buyer it was sent to, signed in or not. It shows the receipt and nothing
// else of the business's.

import { useParams } from "react-router-dom";
import { ApiError, get } from "../api";
import { naira } from "../lib/invoices";
import { lineEach, receiptFacts, receiptWhen, type SaleReceipt } from "../lib/receipt";
import { ErrorBox, Skeleton, useLoad } from "../ui";

export function SaleReceiptPage() {
  const { code = "" } = useParams();
  const { data, error } = useLoad(
    () => get<{ receipt: SaleReceipt; pdf: string }>(`/v1/sale-receipts/${encodeURIComponent(code)}`),
    [code],
  );
  if (error) {
    const gone = error instanceof ApiError && error.status === 404;
    return (
      <div className="login card receipt-page" data-testid="receipt-gone">
        <h1>{gone ? "This receipt is not here" : "The receipt could not be opened"}</h1>
        {gone ? (
          <p>The link may be cut short, the sale may have been cancelled, or it is more than 90 days old. Ask the shop for it again.</p>
        ) : (
          <ErrorBox error={error} />
        )}
      </div>
    );
  }
  if (!data) return <Skeleton rows={4} label="Opening the receipt…" />;
  const rc = data.receipt;
  return (
    <div className="login card receipt-page" data-testid="receipt-page">
      <h1>{rc.business}</h1>
      <p className="sub">
        Receipt {rc.reference} · {receiptWhen(rc.sold_at)}
      </p>
      <table className="receipt-lines">
        <caption className="sr-only">What was bought</caption>
        <thead className="sr-only">
          <tr>
            <th scope="col">Item</th>
            <th scope="col">Amount</th>
          </tr>
        </thead>
        <tbody>
          {rc.lines.map((l, i) => (
            <tr key={i}>
              <th scope="row">
                {l.item}
                <span className="sub">{lineEach(l)}</span>
              </th>
              <td>{naira(l.line_kobo)}</td>
            </tr>
          ))}
        </tbody>
        <tfoot>
          <tr>
            <th scope="row">Total</th>
            <td data-testid="receipt-total">{naira(rc.amount_kobo)}</td>
          </tr>
        </tfoot>
      </table>
      <dl className="receipt-facts">
        {receiptFacts(rc).map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      <p>
        <a href={data.pdf} target="_blank" rel="noreferrer">
          Open it as a PDF
        </a>
      </p>
      <p className="hint">This receipt was recorded by {rc.business} on Taskiem when the sale was made.</p>
    </div>
  );
}
