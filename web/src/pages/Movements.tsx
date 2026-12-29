// The latest movements of the money log, on the wallets (Wallet.tsx) and
// beside the form that adds to it (Money.tsx, Cash and expenses).

import { Link } from "react-router-dom";
import { get } from "../api";
import { ErrorBox, Item, Items, Skeleton, fmtTime, useLoad } from "../ui";
import { txAmount, txPath, txStatus, txSub, txTitle, type Movement, type MovementPage, type TxFilter } from "../lib/transactions";

export const ALL_MOVEMENTS: TxFilter = { period: "all", from: "", to: "", direction: "", status: "", channel: "", matched: "", q: "" };

/** The latest movements, with See all (Transactions). */
export function RecentMovements({ seeAll, count = 8 }: { seeAll: string; count?: number }) {
  const list = useLoad(() => get<MovementPage>(txPath(ALL_MOVEMENTS)), []);
  const rows = list.data?.entries.slice(0, count);
  return (
    <section className="card" aria-labelledby="recent-h" data-testid="wallet-recent">
      <div className="card-head">
        <h2 id="recent-h">Latest movements</h2>
        <Link to={seeAll} data-testid="wallet-see-all">
          See all
        </Link>
      </div>
      <ErrorBox error={list.error} />
      {!list.data && !list.error && <Skeleton rows={3} label="Loading the movements…" />}
      {rows && rows.length === 0 && <p className="hint">No money has moved yet. Add money, and it shows here.</p>}
      {rows && rows.length > 0 && (
        <Items label="Latest movements">
          {rows.map((m: Movement) => {
            const s = txStatus(m);
            return (
              <Item
                key={m.movement}
                testid="wallet-move"
                to={`${seeAll}/${encodeURIComponent(m.id)}`}
                icon={m.direction === "in" ? "money" : "send"}
                tone={s.tone === "ok" ? undefined : s.tone}
                title={txTitle(m)}
                side={<span className={m.direction === "in" ? "tx-in" : undefined}>{txAmount(m)}</span>}
                sub={[txSub(m), fmtTime(m.when)].filter(Boolean).join(" · ")}
                sideSub={<span className={`badge sf-status ${s.tone}`}>{s.label}</span>}
              />
            );
          })}
        </Items>
      )}
    </section>
  );
}
