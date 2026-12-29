// A new invoice as its customer will see it, beside the form and changing as
// it is typed (Invoices.tsx, InvoiceEditor). It says what the invoice's own
// page says (engine/publicweb/invoice.go), before how to pay, which that page
// shows once it is sent.

import { useAuth } from "../auth";
import { dateLabel, formTotal, itemTotal, naira, quantityOf, toKobo, type InvoiceForm } from "../lib/invoices";
import { atClock } from "../lib/due";

/** What each line says: its words, "20 × ₦3,500", and its amount. */
function lines(f: InvoiceForm): { what: string; each: string; kobo: number }[] {
  if (f.mode === "amount") {
    const kobo = formTotal(f);
    return kobo > 0 || f.description.trim() ? [{ what: f.description.trim() || "Amount due", each: `1 × ${naira(kobo)}`, kobo }] : [];
  }
  return f.items
    .filter((i) => i.description.trim() || itemTotal(i) > 0)
    .map((i) => {
      const q = quantityOf(i.quantity);
      const each = toKobo(i.price);
      return { what: i.description.trim() || "Item", each: each !== undefined && q > 0 ? `${q} × ${naira(each)}` : "", kobo: itemTotal(i) };
    });
}

export function InvoicePreview({ form: f, number }: { form: InvoiceForm; number: string }) {
  const { me } = useAuth();
  const business = me?.tenant_name || "Your business";
  const rows = lines(f);
  const total = formTotal(f);
  return (
    <aside className="inv-preview" aria-labelledby="inv-preview-h" data-testid="invoice-preview">
      <h2 id="inv-preview-h">{f.linked ? "What it says" : "What your customer sees"}</h2>
      <div className="inv-paper">
        <p className="inv-paper-from">{business}</p>
        <p className="inv-paper-title">Invoice {number}</p>
        <p className="inv-paper-facts">{f.dueOn ? `Awaiting payment · Due ${dateLabel(f.dueOn)}${atClock(f.dueTime)}` : "Awaiting payment"}</p>
        {rows.length > 0 ? (
          <ul>
            {rows.map((r, i) => (
              <li key={i}>
                <span>
                  {r.what}
                  {r.each && <span className="sub">{r.each}</span>}
                </span>
                <span>{naira(r.kobo)}</span>
              </li>
            ))}
          </ul>
        ) : (
          <p className="inv-paper-none">What it is for shows here as you type.</p>
        )}
        <dl>
          <dt>Total</dt>
          <dd>{naira(total)}</dd>
          <dt>Still due</dt>
          <dd className="due">{naira(total)}</dd>
        </dl>
        {f.note.trim() && <p className="inv-paper-note">{f.note.trim()}</p>}
      </div>
      <p className="hint">{f.linked ? "It reaches them as a bill, with how to pay it." : "Once it is sent, the page also says how to pay you."}</p>
    </aside>
  );
}
