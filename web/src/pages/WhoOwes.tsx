import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { Link, useSearchParams } from "react-router-dom";
import { get } from "../api";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { Icon } from "../icons";
import { useMediaQuery } from "../kit";
import { DESK_FROM } from "../lib/frame";
import { naira } from "../lib/invoices";
import { OWING_CHANGED, isLate, owedFilter, owedSub, type Debtor, type DebtorsList, type OwedChip } from "../lib/owing";
import { EmptyState, ErrorBox, PageHeader, Skeleton } from "../ui";
import { CustomerOwingSheet, DebtorRow, MergedLine, SomeonePaidSheet, remindAllDebtors, undoDebtPayment, type DebtPaid, type Merged } from "./ChatOwing";
import { useConfirm } from "./ConfirmSheet";
import { MoneyTabs } from "./Money";

// Debtors, all of it (the founder's drawing of 19 December 2026; the
// chat's card shows four and opens this): the total on pine, a search by
// name or number, chips for Late, Due soon and Biggest first, 20 rows then
// Show more. A row opens the customer, as on the card; on a wide window
// beside the list, at an address of its own (?customer=).

/** Rows shown at first, and added by Show more. */
const PAGE = 20;

export function WhoOwesPage() {
  const { can } = useAuth();
  const may = can("invoice.manage");
  const [list, setList] = useState<DebtorsList>();
  const [error, setError] = useState<unknown>();
  const [search, setSearch] = useState("");
  const [chip, setChip] = useState<OwedChip>("all");
  const [rows, setRows] = useState(PAGE);
  const [open, setOpen] = useState<Debtor>();
  const [paying, setPaying] = useState(false);
  // Done here just now: each can be undone here.
  const [merged, setMerged] = useState<Merged>();
  const [paid, setPaid] = useState<DebtPaid>();
  const { confirm, node } = useConfirm();
  const desk = useMediaQuery(DESK_FROM);
  const split = useSplit();
  const [params] = useSearchParams();
  const openId = split ? (params.get("customer") ?? "") : "";
  useEffect(() => {
    const load = () => get<DebtorsList>("/v1/debtors").then((l) => (setList(l), setError(undefined)), setError);
    load();
    window.addEventListener(OWING_CHANGED, load);
    return () => window.removeEventListener(OWING_CHANGED, load);
  }, []);
  const debtors = list?.debtors ?? [];
  const late = debtors.filter(isLate).length;
  const soon = debtors.filter((d) => d.due_soon).length;
  const found = owedFilter(debtors, search, chip);
  const shown = found.slice(0, rows);
  const pick = (c: OwedChip) => (setChip(c), setRows(PAGE));
  const chips: [OwedChip, string][] = [
    ["all", `All ${debtors.length}`],
    ["late", `Late ${late}`],
    ["soon", `Due soon ${soon}`],
    ["big", "Biggest first"],
  ];
  const head = (
    <>
      <PageHeader title="Debtors" />
      {desk && <MoneyTabs />}
    </>
  );
  const page = (
    <>
      {!desk && (
        <p className="crumbs">
          <Link to="/money" aria-label="Back to Money">
            Money
          </Link>
        </p>
      )}
      {!split && head}
      {!list && !error && <Skeleton rows={4} label="Loading your debtors…" />}
      <ErrorBox error={error} />
      {list && (
        <>
          <section className="hero" aria-label="Owed to you" data-testid="owed-hero">
            <div className="hero-top">
              <span className="hero-label">Owed to you</span>
            </div>
            <div className="hero-amount">{naira(list.total_kobo)}</div>
            <p className="hero-sub">{debtors.length === 0 ? "Nobody owes you anything now." : owedSub(debtors.length, late)}</p>
          </section>
          {may && (
            <div className="page-actions owed-actions">
              <button type="button" disabled={debtors.length === 0} onClick={() => void remindAllDebtors(debtors.length, confirm, setError)}>
                Remind all
              </button>
              <button type="button" className="primary" onClick={() => setPaying(true)}>
                Record payment
              </button>
            </div>
          )}
          {merged && <MergedLine merged={merged} onUndone={() => setMerged(undefined)} onError={setError} />}
          {paid && (
            <span className="tk-owing-merge" data-testid="paid-here">
              <span>
                Recorded {naira(paid.amount_kobo)} from {paid.name}.
              </span>
              <button type="button" className="link" onClick={() => void undoDebtPayment(paid.entry_id, paid.name, confirm).then((ok) => ok && setPaid(undefined), setError)}>
                Undo
              </button>
            </span>
          )}
          {debtors.length === 0 ? (
            <EmptyState icon="money">Nobody owes you anything now. A debt you record shows here until it is paid.</EmptyState>
          ) : (
            <section className="card owed-card" aria-label="Customers who owe">
              <label className="tk-search owed-search">
                <Icon name="search" />
                <span className="sr-only">Search a name or number</span>
                <input type="search" placeholder="Search a name or number" value={search} onChange={(e) => (setSearch(e.target.value), setRows(PAGE))} />
              </label>
              <div className="tk-chips owed-chips" role="group" aria-label="Show">
                {chips.map(([c, words]) => (
                  <button key={c} type="button" aria-pressed={chip === c} onClick={() => pick(c)}>
                    {words}
                  </button>
                ))}
              </div>
              {found.length === 0 ? (
                <p className="sub owed-none">{search.trim() ? `No one who owes matches “${search.trim()}”.` : "No one here now."}</p>
              ) : (
                <ul className="tk-owing-rows" aria-label="Debtors" data-testid="owed-rows">
                  {shown.map((d) => (
                    <DebtorRow key={d.customer_id} d={d} amount onPick={() => setOpen(d)} to={split ? `/money/owed?customer=${encodeURIComponent(d.customer_id)}` : undefined} current={d.customer_id === openId} />
                  ))}
                </ul>
              )}
              {found.length > shown.length && (
                <button type="button" className="owed-more" onClick={() => setRows(rows + PAGE)}>
                  Show more<span className="sr-only"> of {found.length - shown.length} left</span>
                </button>
              )}
            </section>
          )}
        </>
      )}
      {node}
      {open && !split && createPortal(<CustomerOwingSheet d={open} inChat={false} may={may} owner={!!list?.can_merge} others={debtors} onMerged={setMerged} onPaid={setPaid} onClose={() => setOpen(undefined)} />, document.body)}
      {paying && createPortal(<SomeonePaidSheet onPaid={setPaid} onClose={() => setPaying(false)} />, document.body)}
    </>
  );
  if (!split) return page;
  // Paid in full, or merged into another: no longer in the list, and closed.
  const beside = debtors.find((d) => d.customer_id === openId);
  return (
    <Split
      head={head}
      list={page}
      open={beside && <CustomerOwingSheet key={beside.customer_id} d={beside} inChat={false} may={may} owner={!!list?.can_merge} others={debtors} onMerged={setMerged} onPaid={setPaid} onClose={() => undefined} beside />}
      label="The open customer"
      closed="/money/owed"
      at={openId}
    />
  );
}
