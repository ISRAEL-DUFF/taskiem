// Waiting for the customer, above the Orders page's list: orders sent to
// customers to confirm and not yet answered, from the app, the web or
// anywhere, as the app's Orders tab shows them (docs/spec/
// mobile-app-look.md, "New order"). A row opens the customer's chat at the
// order's card; one changed since it was sent says so in amber and has
// Send again, which asks first. An order leaves when the customer confirms
// it or it goes back to staff.
import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { toneOf } from "../lib/tone";
import {
  sendAgainAsk,
  sendAgainRequest,
  waitingRow,
  WAITING_PATH,
  type WaitingDraft,
} from "../lib/waitingorders";
import { ErrorBox, Items, useAction, useLiveRefresh, useLoad } from "../ui";
import { initialsOf } from "./ChatAvatar";
import { useConfirm } from "./ConfirmSheet";

/** Who may see it: those who handle orders (the list's own permission). */
const ORDERS = "storefront.manage|order.handle";

export function WaitingOrders({ reloadKey = 0 }: { reloadKey?: number }) {
  const { can } = useAuth();
  const allowed = can(ORDERS);
  const list = useLoad(
    () =>
      allowed
        ? get<{ orders: WaitingDraft[] }>(WAITING_PATH).then((r) => r.orders)
        : Promise.resolve([] as WaitingDraft[]),
    [allowed, reloadKey],
  );
  useLiveRefresh(list.reload);
  // "sent today, 18:03" stays right past midnight.
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 60_000);
    return () => clearInterval(t);
  }, []);
  const act = useAction();
  const { confirm, node } = useConfirm();
  if (!allowed) return null;
  if (list.error && !list.data)
    return (
      <p className="hint waiting-error" role="status" data-testid="waiting-error">
        The orders waiting for customers could not be loaded.{" "}
        <button type="button" className="link" onClick={list.reload}>
          Try again
        </button>
      </p>
    );
  const orders = list.data ?? [];
  if (orders.length === 0) return null;
  const again = async (d: WaitingDraft) => {
    if (!(await confirm(sendAgainAsk(d)))) return;
    const req = sendAgainRequest(d);
    await act.run(
      () => post(req.path, req.body),
      `Sent again to ${d.customer_name || "the customer"}`,
    );
    list.reload();
  };
  return (
    <section
      className="panel day-group waiting"
      aria-labelledby="waiting-head"
      data-testid="waiting"
    >
      <h2 className="day-head" id="waiting-head">
        Waiting for the customer
      </h2>
      <Items label="Waiting for the customer">
        {orders.map((d) => {
          const r = waitingRow(d, now);
          return (
            <li
              key={r.id}
              className="waiting-row"
              data-testid="waiting-order"
              data-state={r.state}
            >
              <Link className="item" to={r.to}>
                <span
                  className="list-icon waiting-face"
                  data-tone={toneOf(r.name)}
                  aria-hidden="true"
                >
                  {initialsOf(r.name)}
                </span>
                <span className="grow">
                  <span className="item-top">
                    <span className="title">{r.name}</span>
                    <span className="item-figure">{r.total}</span>
                  </span>
                  <span className="sub">{r.sub}</span>
                  <span
                    className={`waiting-state ${r.state}`}
                    data-testid="waiting-state"
                  >
                    {r.stateWords}
                  </span>
                </span>
                <Icon name="chevron" className="go" />
              </Link>
              {r.state === "changed" && (
                <div className="row-actions waiting-again">
                  <button
                    type="button"
                    className="small"
                    disabled={act.busy}
                    onClick={() => void again(d)}
                  >
                    Send again
                    <span className="sr-only"> to {r.name}</span>
                  </button>
                </div>
              )}
            </li>
          );
        })}
      </Items>
      <ErrorBox error={act.error} />
      {node}
    </section>
  );
}
