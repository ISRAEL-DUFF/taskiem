import { useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { reorderTotal, reorderWords, type ChatAlert } from "../lib/alerts";
import {
  bySupplier,
  fillOf,
  lowLine,
  lowTitle,
  onOrder,
  reorderBag,
  reorderFromWords,
  type LowItem,
  type SupplierGroup,
} from "../lib/lowstock";
import type { ToolKey } from "../lib/tools";
import { OrderSheet } from "./ChatBuyer";

// Low stock grouped, and Reorder under a stock answer (lib/lowstock.ts):
// the card for two or more low-stock alerts and for the answer to "stock"
// (a Taskiem message of kind low_stock), and the answer pills under "how
// many X" for a low item a linked supplier sells (kind reorder).

type Open = (k: ToolKey, from?: DOMRect, start?: { rowId?: string }) => void;

const nameOf = (a: LowItem) =>
  a.name ?? a.title.replace(/ is running low$/, "");

/** The low items as one card: each a row with how many are left and how
 * full it is, an item already ordered marked On order; one Reorder per
 * supplier, opening their order sheet with all of that supplier's items in
 * the bag; an item no supplier sells, Record stock in (Open stock without
 * the right to record) in small words on its row. Later, when given, puts
 * every item off. */
export function LowStockCard({
  items,
  openTool,
  onLater,
  busy = false,
  onPlaced,
}: {
  items: LowItem[];
  openTool: Open;
  /** The alerts' Later: every item put off. */
  onLater?: () => void;
  busy?: boolean;
  /** A supplier's order sent. */
  onPlaced?: (g: SupplierGroup) => void;
}) {
  const { can } = useAuth();
  const card = useRef<HTMLElement>(null);
  const [sheet, setSheet] = useState<{ g: SupplierGroup; from: DOMRect }>();
  // Ordered from here: their items say On order at once.
  const [ordered, setOrdered] = useState<Set<string>>(new Set());
  const shown = items.map((a) =>
    a.reorder && ordered.has(a.reorder.link) && !onOrder(a)
      ? { ...a, on_order: "", reorder: undefined }
      : a,
  );
  const groups = bySupplier(shown);
  const title = lowTitle(shown);
  const line = lowLine(shown);
  const from = () => card.current?.getBoundingClientRect() ?? new DOMRect();
  const named = <span className="sr-only">: {title}</span>;
  const bag = sheet && reorderBag(sheet.g.items);
  return (
    <article
      ref={card}
      className="tk-alert tk-low"
      aria-label={title}
      data-testid="low-stock-card"
    >
      <span className="tk-alert-top">
        <span className="tk-alert-tile warn" aria-hidden="true">
          <Icon name="warn" />
        </span>
        <span className="tk-alert-words">
          <span className="tk-alert-title">{title}</span>
          {line && <span className="tk-alert-line">{line}</span>}
        </span>
      </span>
      <ul className="tk-low-rows" role="list">
        {shown.map((a) => {
          const fill = fillOf(a);
          const step =
            !a.reorder && !onOrder(a) && a.id
              ? can("table.edit")
                ? "Record stock in"
                : "Open stock"
              : undefined;
          return (
            <li key={a.key} data-testid="low-stock-row">
              <span className="tk-low-head">
                <b>{nameOf(a)}</b>
                {onOrder(a) && <span className="tk-pill">On order</span>}
              </span>
              <span className="tk-low-line">{a.line}</span>
              {fill !== undefined && (
                <span className="tk-low-meter" aria-hidden="true">
                  <span style={{ width: `${Math.round(fill * 100)}%` }} />
                </span>
              )}
              {step && (
                <button
                  type="button"
                  className="tk-low-act"
                  onClick={() => openTool("stock", from(), { rowId: a.id })}
                >
                  {step}
                  <span className="sr-only">: {nameOf(a)}</span>
                </button>
              )}
            </li>
          );
        })}
      </ul>
      {(groups.length > 0 || onLater) && (
        <span className="tk-alert-acts">
          {groups.map((g) => (
            <button
              key={g.link}
              type="button"
              className="tk-alert-go"
              disabled={busy}
              onClick={() => setSheet({ g, from: from() })}
            >
              {reorderFromWords(g)}
              {named}
            </button>
          ))}
          {onLater && (
            <button
              type="button"
              className="tk-alert-soft"
              disabled={busy}
              onClick={onLater}
            >
              Later{named}
            </button>
          )}
        </span>
      )}
      {sheet &&
        bag &&
        createPortal(
          <OrderSheet
            link={sheet.g.link}
            business={sheet.g.supplier}
            from={sheet.from}
            start={bag}
            onClose={() => {
              // Told once the sheet has said "Order sent" and closed: the
              // alerts' card leaves then, and the sheet with it.
              const g = sheet.g;
              setSheet(undefined);
              if (ordered.has(g.link)) onPlaced?.(g);
            }}
            onPlaced={() => {
              const g = sheet.g;
              setOrdered((s) => new Set([...s, g.link]));
            }}
          />,
          document.body,
        )}
    </article>
  );
}

/** Reorder under the answer to how many of a low item are left: two
 * answer pills, Reorder (opening the supplier's order sheet with the
 * item) and Not now (the pills go), and what it comes to under them. */
export function ReorderAnswer({
  name,
  reorder,
}: {
  name: string;
  reorder: NonNullable<ChatAlert["reorder"]>;
}) {
  const [gone, setGone] = useState(false);
  const [from, setFrom] = useState<DOMRect>();
  if (gone && !from) return null;
  return (
    <div className="tk-reorder-answer" data-testid="reorder-answer">
      {!gone && (
        <>
          <span
            className="tk-answers"
            role="group"
            aria-label={`Reorder ${name}`}
          >
            <button
              type="button"
              className="tk-answer-pill"
              onClick={(e) => setFrom(e.currentTarget.getBoundingClientRect())}
            >
              {reorderWords(reorder)}
            </button>
            <button
              type="button"
              className="tk-answer-pill"
              onClick={() => setGone(true)}
            >
              Not now
            </button>
          </span>
          <span className="tk-reorder-total">{reorderTotal(reorder)}</span>
        </>
      )}
      {from &&
        createPortal(
          <OrderSheet
            link={reorder.link}
            business={reorder.supplier}
            from={from}
            start={reorderBag([
              {
                key: "reorder",
                kind: "low_stock",
                at: "",
                title: name,
                line: "",
                reorder,
              },
            ])}
            onClose={() => setFrom(undefined)}
            onPlaced={() => setGone(true)}
          />,
          document.body,
        )}
    </div>
  );
}
