// Who can pay later, on the web (the phone's chat/pay_later_page.dart;
// docs/spec/business-links.md §16.11, the third step): the list on Orders
// settings, letting another business, and one business's own terms, on its
// page here and on any of its orders.

import { useEffect, useId, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { get, put } from "../api";
import { useAuth } from "../auth";
import { naira, toKobo } from "../lib/invoices";
import { PAY_LATER_PATH, laterEnd, laterTerms, limitHint, nowOrders, ownOffAsk, stopAsk, termsPage, tradePath, untilDay, type LinkTrade, type PayLaterView } from "../lib/paylater";
import { daysValue } from "../lib/statements";
import { useConfirm } from "./ConfirmSheet";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";

/** The section on Orders settings. */
export function PayLaterList() {
  const r = useLoad(() => get<PayLaterView>(PAY_LATER_PATH), []);
  const [picking, setPicking] = useState(false);
  const later = r.data?.later ?? [];
  const now = r.data?.now ?? [];
  return (
    <section className="card" aria-labelledby="os-later" data-testid="os-later">
      <h2 id="os-later">Who can pay later</h2>
      <p className="hint">
        {r.data && later.length === 0
          ? "Everyone pays now: each business pays as soon as you accept its order. Let one you trust pay later, up to a limit you choose."
          : "They get the goods first, then pay. Every other business pays as soon as you accept."}
      </p>
      <ErrorBox error={r.error} />
      {!r.data && !r.error && <Skeleton rows={2} label="Loading who can pay later…" />}
      {later.length > 0 && (
        <Items label="Who can pay later">
          {later.map((g) => {
            const end = laterEnd(g);
            return (
              <Row
                key={g.link}
                letter={g.name}
                tone={end.warn ? "warn" : undefined}
                title={<Link to={termsPage(g.link)}>{g.name}</Link>}
                side={end.words && <strong style={end.warn ? { color: "var(--tint-warn-text)" } : undefined}>{end.words}</strong>}
                sub={<span className="sub">{laterTerms(g)}</span>}
                testid="os-later-row"
              />
            );
          })}
        </Items>
      )}
      {r.data && (
        <div className="row-actions" style={{ marginTop: 12 }}>
          <button type="button" className="small" onClick={() => setPicking(true)}>
            {later.length > 0 ? "Let another business pay later" : "Let a business pay later"}
          </button>
        </div>
      )}
      {picking && (
        <Modal title="Which business?" onClose={() => setPicking(false)}>
          {now.length === 0 ? (
            <EmptyState icon="links" action={<Link className="button small" to="/settings/links">Linked businesses</Link>}>
              {later.length > 0 ? "Every business linked to you can pay later already." : "No business that buys from you is linked yet."}
            </EmptyState>
          ) : (
            <>
              <p className="hint">These pay now today.</p>
              <Items label="Businesses that pay now">
                {now.map((g) => (
                  <Row key={g.link} letter={g.name} title={<Link to={termsPage(g.link, true)}>{g.name}</Link>} sub={<span className="sub">{nowOrders(g)}</span>} />
                ))}
              </Items>
            </>
          )}
          <div className="row-actions">
            <button type="button" className="small" onClick={() => setPicking(false)}>
              Cancel
            </button>
          </div>
        </Modal>
      )}
    </section>
  );
}

/** One business's terms, from Orders settings. */
export function PayLaterPage() {
  const { link = "" } = useParams();
  const [q] = useSearchParams();
  const { can } = useAuth();
  const nav = useNavigate();
  const may = can("link.manage");
  const list = useLoad(() => (may ? get<PayLaterView>(PAY_LATER_PATH) : Promise.resolve(undefined)), [link]);
  const start = q.get("let") === "1";
  const name = [...(list.data?.later ?? []), ...(list.data?.now ?? [])].find((g) => g.link === link)?.name;
  return (
    <>
      <p className="crumbs">
        <Link to="/orders/settings">Orders settings</Link>
      </p>
      <PageHeader title={name ? `${name}'s orders` : "Paying later"} />
      {!may ? (
        <p className="hint">Only an owner or a manager can choose who pays later.</p>
      ) : list.error ? (
        <ErrorBox error={list.error} />
      ) : !list.data ? (
        <Skeleton rows={4} label="Loading their terms…" />
      ) : !name ? (
        <EmptyState icon="unlink">This business is not linked to you any more.</EmptyState>
      ) : (
        <BuyerTerms key={link} link={link} name={name} title="Paying later" start={start} onDone={(given) => start && given && nav("/orders/settings")} />
      )}
    </>
  );
}

type UpTo = "limit" | "none" | "";

/** How one linked business's orders are paid for: later, up to a limit or
 * with none, or as soon as they are accepted; when its invoices are raised.
 * start: opened to let it pay later, on already, to choose the limit. */
export function BuyerTerms({ link, name, title, start = false, onDone }: { link: string; name: string; title?: string; start?: boolean; /** Saved; given: what was saved is its paying later. */ onDone: (given: boolean) => void }) {
  const path = tradePath(link);
  const read = useLoad(() => get<LinkTrade>(path), [path]);
  const [t, setT] = useState<LinkTrade>();
  const [on, setOn] = useState(false);
  const [upTo, setUpTo] = useState<UpTo>("");
  const [limit, setLimit] = useState("");
  const [days, setDays] = useState("");
  const act = useAction();
  const ask = useConfirm();
  const base = useId();

  const fill = (x: LinkTrade) => {
    setOn(x.pay_later || start);
    setUpTo(x.credit_limit_kobo != null ? "limit" : x.no_limit ? "none" : "");
    setLimit(x.credit_limit_kobo != null ? naira(x.credit_limit_kobo).replace("₦", "") : "");
    setDays(x.terms_days != null ? String(x.terms_days) : "");
  };
  // Filled once: what is typed and not saved stays through a second read.
  useEffect(() => {
    if (!read.data) return;
    if (!t) fill(read.data);
    setT(read.data);
  }, [read.data]);

  if (!t)
    return (
      <section className="card" aria-labelledby={`${base}-h`}>
        <h2 id={`${base}-h`}>{title ?? `${name}'s orders`}</h2>
        {read.error ? <ErrorBox error={read.error} /> : <Skeleton rows={3} label="Loading their terms…" />}
      </section>
    );

  const save = (body: object, said: string, after?: (x: LinkTrade) => void) =>
    act.run(async () => {
      const x = await put<LinkTrade>(path, body);
      setT(x);
      after?.(x);
      onDone("terms_days" in body);
    }, said);
  const limitKobo = limit.trim() === "" ? undefined : (toKobo(limit) ?? Number.NaN);
  const badLimit = limitKobo !== undefined && !(limitKobo > 0);
  const daysNum = daysValue(days);
  const badDays = Number.isNaN(daysNum);
  const chosen = upTo === "none" || (upTo === "limit" && limitKobo !== undefined && !badLimit);
  const flip = async (to: boolean) => {
    // Turned on, there is a limit to choose and save; turned off where it is
    // saved, it is asked, and done at once.
    if (to || !t.pay_later) return setOn(to);
    if (await ask.confirm(stopAsk(name, t.owed_kobo))) void save({ pay_later: false }, "They pay as soon as you accept", () => setOn(false));
  };
  return (
    <section className="card" aria-labelledby={`${base}-h`} data-testid="buyer-terms">
      <h2 id={`${base}-h`}>{title ?? `${name}'s orders`}</h2>
      <p className="hint">Each order's invoice is raised by itself and becomes their bill on Taskiem.</p>
      <ErrorBox error={act.error} />
      <div className="os" style={{ maxWidth: "none" }}>
        <Items label="Paying later">
          <Row
            icon="clock"
            tone={on ? "ok" : undefined}
            title={<span id={`${base}-t`}>Can pay later</span>}
            side={
              <input
                type="checkbox"
                role="switch"
                className="tk-switch"
                aria-labelledby={`${base}-t`}
                aria-describedby={`${base}-s`}
                checked={on}
                disabled={act.busy}
                onChange={(e) => void flip(e.target.checked)}
              />
            }
            sub={
              <span className="sub" id={`${base}-s`}>
                {on ? "They get the goods first, then pay" : "They pay as soon as you accept"}
              </span>
            }
          />
          {t.auto_accept && t.auto_accept_until && (
            <Row
              icon="bolt"
              tone="ok"
              title={<span id={`${base}-a`}>Accept their orders by themselves</span>}
              side={
                <input
                  type="checkbox"
                  role="switch"
                  className="tk-switch"
                  aria-labelledby={`${base}-a`}
                  aria-describedby={`${base}-as`}
                  checked
                  disabled={act.busy}
                  onChange={() => void ask.confirm(ownOffAsk(name)).then((yes) => yes && save({ auto_accept: false }, "Saved"))}
                />
              }
              sub={
                <span className="sub" id={`${base}-as`}>
                  Until {untilDay(t.auto_accept_until)}. Then the switch in <Link to="/orders/settings">Orders settings</Link> does it for everyone.
                </span>
              }
            />
          )}
        </Items>
      </div>
      {on && (
        <>
          <fieldset className="treat" style={{ marginTop: 14 }}>
            <legend>
              <span className="treat-ask">Up to how much</span>
            </legend>
            <div role="radiogroup" aria-label="Up to how much">
              <label className="sf-radio">
                <input type="radio" name={`${base}-to`} checked={upTo === "limit"} disabled={act.busy} onChange={() => setUpTo("limit")} />
                <span>
                  A limit<span className="block hint">Past it, an order waits for you, or they pay now</span>
                </span>
              </label>
              {upTo === "limit" && (
                <div style={{ marginLeft: 26, maxWidth: 320 }}>
                  <Field label="Limit (₦)" hint={badLimit ? "A limit in naira, like 500,000." : limitHint(limitKobo ?? 0, t.owed_kobo)}>
                    <input inputMode="decimal" value={limit} aria-invalid={badLimit || undefined} onChange={(e) => setLimit(e.target.value)} />
                  </Field>
                </div>
              )}
              <label className="sf-radio">
                <input type="radio" name={`${base}-to`} checked={upTo === "none"} disabled={act.busy} onChange={() => setUpTo("none")} />
                <span>
                  No limit<span className="block hint">They can owe you any amount</span>
                </span>
              </label>
            </div>
          </fieldset>
          <div className="price-fields" style={{ marginTop: 12 }}>
            <Field label="Days to pay" hint={badDays ? "From 0 to 365 days." : "Counted from the day of each invoice. Empty: your usual."}>
              <input inputMode="numeric" value={days} aria-invalid={badDays || undefined} onChange={(e) => setDays(e.target.value)} />
            </Field>
            <Field label="Raise the invoice" hint="Saved at once.">
              <select value={t.invoice_at} disabled={act.busy} onChange={(e) => void save({ invoice_at: e.target.value }, "Saved")}>
                <option value="delivered">Once the delivery is received</option>
                <option value="accepted">When I accept an order</option>
              </select>
            </Field>
          </div>
        </>
      )}
      <div className="row-actions">
        {on && (
          <button
            type="button"
            className="small"
            disabled={act.busy || !chosen || badDays}
            onClick={() =>
              void save(
                { pay_later: true, no_limit: upTo === "none", credit_limit_kobo: upTo === "none" ? null : limitKobo, terms_days: daysNum },
                t.pay_later ? "Saved" : `${name} can pay later`,
                fill,
              )
            }
          >
            Save
          </button>
        )}
        <Link className="button small" to={`/links/${link}/statement`}>
          Their statement
        </Link>
        {on && upTo === "" && <span className="hint">Choose a limit or No limit to save.</span>}
      </div>
      {ask.node}
    </section>
  );
}
