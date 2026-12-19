import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { Link } from "react-router-dom";
import { get } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { naira } from "../lib/invoices";
import { OWING_CHANGED, owedFilter, owedSub, type Debtor, type DebtorsList, type OwedChip } from "../lib/owing";
import { EmptyState, ErrorBox, PageHeader, Skeleton } from "../ui";
import { CustomerOwingSheet, DebtorRow, SomeonePaidSheet, remindAllDebtors } from "./ChatOwing";
import { useConfirm } from "./ConfirmSheet";

// Who owes you, all of it (the founder's drawing of 19 December 2026; the
// chat's card shows four and opens this): the total on pine, a search by
// name or number, chips for Late, Due soon and Biggest first, 20 rows then
// Show more. A row opens the customer, as on the card.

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
  const { confirm, node } = useConfirm();
  useEffect(() => {
    const load = () => get<DebtorsList>("/v1/debtors").then((l) => (setList(l), setError(undefined)), setError);
    load();
    window.addEventListener(OWING_CHANGED, load);
    return () => window.removeEventListener(OWING_CHANGED, load);
  }, []);
  const debtors = list?.debtors ?? [];
  const late = debtors.filter((d) => d.days_late > 0).length;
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
  return (
    <>
      <p className="crumbs">
        <Link to="/money" aria-label="Back to Money">
          Money
        </Link>
      </p>
      <PageHeader title="Who owes you" />
      {!list && !error && <Skeleton rows={4} label="Loading who owes you…" />}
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
                <ul className="tk-owing-rows" aria-label="Who owes you" data-testid="owed-rows">
                  {shown.map((d) => (
                    <DebtorRow key={d.customer_id} d={d} amount onPick={() => setOpen(d)} />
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
      {open && createPortal(<CustomerOwingSheet d={open} inChat={false} may={may} owner={!!list?.can_merge} others={debtors} onClose={() => setOpen(undefined)} />, document.body)}
      {paying && createPortal(<SomeonePaidSheet onClose={() => setPaying(false)} />, document.body)}
    </>
  );
}
