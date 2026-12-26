import { Link } from "react-router-dom";
import { post } from "../api";
import { batchKey, type BatchResult } from "../lib/orderQueue";
import { NEXT_WORDS, stepOf, type OrderNeeds } from "../lib/pageorder";
import { ErrorBox, useAction } from "../ui";

/** The one step an order's page asks the business itself to take now, as
 * its card in the Taskiem chat does (api/order_finish.go): It's ready,
 * They've collected it, I'll deliver it myself, I've delivered it. A rider
 * is given it under Delivery; nothing while one has it, but to mark it
 * delivered for them. */
export function OrderNext({ reference, needs, onChanged }: { reference: string; needs: OrderNeeds; onChanged: () => void }) {
  const act = useAction();
  const step = needs.next && needs.next !== "give_rider" ? needs.next : "";
  const others = needs.also.filter((x) => x === "deliver_self" || x === "delivered_for_rider");
  if (!step && others.length === 0) return null;
  const go = (what: string) => {
    const s = stepOf(what, reference);
    if (!s) return;
    void act.run(async () => {
      const r = await post<BatchResult>("/v1/orders/batch", { action: s.action, references: [reference], key: batchKey() });
      const no = r.not_moved[0];
      if (no) throw new Error(no.why);
      onChanged();
    }, s.said);
  };
  return (
    <section className="card" aria-label="What it needs now" data-testid="order-next">
      <ErrorBox error={act.error} />
      <div className="toolbar">
        {step && (
          <button type="button" className="primary" disabled={act.busy} onClick={() => go(step)}>
            {NEXT_WORDS[step]}
          </button>
        )}
        {others.map((x) => (
          <button
            key={x}
            type="button"
            disabled={act.busy}
            onClick={() => {
              if (x !== "delivered_for_rider" || confirm(`Mark ${reference} delivered for the rider? Only when it reached the customer. They are told, and the order is done.`)) go(x);
            }}
          >
            {x === "deliver_self" ? NEXT_WORDS.deliver_self : "Mark delivered for the rider"}
          </button>
        ))}
        {needs.also.includes("add_rider") && <Link to="/storefront/riders">Add a rider</Link>}
      </div>
    </section>
  );
}
