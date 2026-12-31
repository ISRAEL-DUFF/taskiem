import { useState } from "react";
import { get, put } from "../api";
import { useAuth } from "../auth";
import { daysLeftWords, lowDaysProblem, lowDaysWords, paceWords, withPace, type DaysLeftView } from "../lib/daysleft";
import { ErrorBox, Field, Items, Modal, Row, Skeleton, useAction, useLoad } from "../ui";

/** How long it lasts, on the Stock page (docs/spec/ecommerce.md §10.4):
 * each item's days left at the pace it went with orders delivered in the
 * last 14 days, the soonest out first, and under how many days you are
 * told. Your riders' stock counts as yours. quiet: nothing is shown until
 * something was delivered (E-commerce off: you are told all the same). */
export function DaysLeftCard({ quiet = false }: { quiet?: boolean }) {
  const { can } = useAuth();
  const view = useLoad(() => get<DaysLeftView>("/v1/stock/days-left"), []);
  const [changing, setChanging] = useState(false);
  const v = view.data;
  const { paced, none } = withPace(v?.items ?? []);
  if (quiet && paced.length === 0) return null;
  return (
    <section className="card" aria-labelledby="stock-days-left">
      <h2 id="stock-days-left" style={{ marginTop: 0 }}>
        How long it lasts
      </h2>
      <ErrorBox error={view.error} />
      {!v && !view.error && <Skeleton rows={2} label="Loading how long your stock lasts…" />}
      {v && (
        <>
          <p className="hint">
            At the pace each went with orders delivered in the last {v.window_days} days. What your riders hold counts as yours.
          </p>
          {paced.length === 0 ? (
            <p className="hint" data-testid="days-left-none">
              Nothing you count was delivered in the last {v.window_days} days, so there is no pace to tell by yet.
            </p>
          ) : (
            <Items label="How long it lasts">
              {paced.map((x) => (
                <Row
                  key={x.stock_item_id}
                  letter={x.item}
                  thing
                  title={x.item}
                  tone={x.low ? "warn" : undefined}
                  side={<span className={`badge sf-status ${x.low ? "warn" : "ok"}`}>{daysLeftWords(x)}</span>}
                  sub={<span className="sub">{paceWords(x, v.window_days)}</span>}
                  testid="days-left-item"
                />
              ))}
            </Items>
          )}
          {paced.length > 0 && none > 0 && (
            <p className="sub">
              {none === 1 ? "1 more was" : `${none} more were`} not delivered in the last {v.window_days} days.
            </p>
          )}
          <p className="sub" data-testid="stock-low-days">
            {lowDaysWords(v.low_days)}
          </p>
          {can("storefront.manage") && (
            <p>
              <button type="button" className="small" onClick={() => setChanging(true)}>
                Change when you are told
              </button>
            </p>
          )}
        </>
      )}
      {changing && v && (
        <LowDays
          days={v.low_days}
          onClose={() => setChanging(false)}
          onDone={() => {
            setChanging(false);
            view.reload();
          }}
        />
      )}
    </section>
  );
}

function LowDays({ days, onClose, onDone }: { days: number; onClose: () => void; onDone: () => void }) {
  const [raw, setRaw] = useState(String(days));
  const act = useAction();
  const problem = lowDaysProblem(raw);
  return (
    <Modal title="When to tell you stock is running out" onClose={onClose}>
      <p>When something you sell has fewer days left than this, at the pace it is delivered, you get a notice here and in your chat, once. The same for what each rider holds.</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await put("/v1/stock/days-left", { days: Number(raw) });
            onDone();
          }, "Saved.");
        }}
      >
        <Field label="Days of stock left" hint={problem || "From 1 to 60 days."}>
          <input type="text" inputMode="numeric" value={raw} onChange={(e) => setRaw(e.target.value)} required />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !!problem || raw.trim() === ""}>
            Save
          </button>
        </div>
      </form>
    </Modal>
  );
}
