// A purchase of airtime, data, electricity or TV as it is shown to who
// confirms it (docs/spec/bills-airtime.md §6): what is bought, the name the
// biller found large, the number masked, a meter's address, the fee; and,
// once paid, a prepaid meter's token large, in groups, with Copy.

import { Icon } from "../icons";
import { naira } from "../lib/invoices";
import { balanceAfter, feeWords, type Payment } from "../lib/payments";
import { billWhat, customerWords, guessWords, nameLabel, tokenGroups, type PaymentBill } from "../lib/billbuy";
import { toast } from "../toast";

/** A purchase as the person confirming sees it: what is bought, the name
 * the biller found large (as a bank's name is), the number masked, a
 * meter's address, the amount and the fee. */
export function BillCheck({ x }: { x: Payment }) {
  const b = x.bill as PaymentBill;
  const guess = guessWords({ network_guess: b.network_guess, biller: x.bank_name || b.biller });
  const name = b.customer_name || (x.payee !== b.customer ? x.payee : "") || b.customer;
  return (
    <div className="pay-check" data-testid="pay-check">
      <span className="pay-check-label">{b.customer_name ? nameLabel(b.customer_field) : "Buying for"}</span>
      <strong className="pay-check-name" data-testid="pay-name">
        {name}
      </strong>
      <span className="pay-check-sub" data-testid="bill-customer">
        {x.payee && x.payee !== name && x.payee !== b.customer ? `${x.payee} · ` : ""}
        {customerWords(b.customer_field)} {b.customer}
      </span>
      {b.address && (
        <span className="pay-check-sub" data-testid="bill-address">
          {b.address}
        </span>
      )}
      <dl className="pay-check-facts">
        <div className="bill-what">
          <dt>Buying</dt>
          <dd data-testid="bill-what">{billWhat(x)}</dd>
        </div>
        <div>
          <dt>Amount</dt>
          <dd data-testid="pay-amount">{naira(x.amount_kobo)}</dd>
        </div>
        {x.status === "prepared" ? (
          <div>
            <dt>Fee</dt>
            <dd data-testid="pay-fee">{feeWords({ ...x, route: undefined })}</dd>
          </div>
        ) : (
          x.fee_kobo != null && (
            <div>
              <dt>Fee</dt>
              <dd data-testid="pay-fee">{naira(x.fee_kobo)}</dd>
            </div>
          )
        )}
        {x.status === "prepared" && balanceAfter(x) !== null && (
          <div>
            <dt>Balance after</dt>
            <dd data-testid="pay-balance-after">{naira(balanceAfter(x) ?? 0)}</dd>
          </div>
        )}
        {b.units && (
          <div>
            <dt>Units</dt>
            <dd data-testid="bill-units">{b.units}</dd>
          </div>
        )}
      </dl>
      {guess && (
        <ul className="pay-warns" aria-label="Before you pay">
          <li className="pay-warn warn" data-testid="bill-guess">
            {guess}
          </li>
        </ul>
      )}
    </div>
  );
}

/** A prepaid meter's token once paid ("token", as people and discos say
 * it: bills-airtime.md, Settled): large, in groups of four as it is typed
 * into the meter, with Copy and the units it buys. */
export function BillToken({ bill }: { bill: Pick<PaymentBill, "token" | "units"> }) {
  if (!bill.token) return null;
  const grouped = tokenGroups(bill.token);
  const copy = () => {
    void navigator.clipboard?.writeText(bill.token?.replace(/\D/g, "") ?? "").then(
      () => toast("Token copied.", "success"),
      () => toast("It could not be copied: type it from here.", "error"),
    );
  };
  return (
    <section className="bill-code" aria-label="Token" data-testid="bill-token">
      <span className="bill-code-label">Token: type it into the meter</span>
      <strong className="bill-code-digits" data-testid="bill-token-digits">
        {grouped}
      </strong>
      <span className="bill-code-foot">
        {bill.units && <span data-testid="bill-token-units">{bill.units}</span>}
        <button type="button" className="tk-btn soft" onClick={copy} data-testid="bill-token-copy">
          <Icon name="copy" /> Copy
        </button>
      </span>
    </section>
  );
}
