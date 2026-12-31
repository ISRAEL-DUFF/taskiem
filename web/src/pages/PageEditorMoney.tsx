import { get } from "../api";
import { Field, useLoad } from "../ui";
import {
  columnOf,
  columnsFor,
  firstNumber,
  isRecords,
  linesMoney,
  moneyExample,
  moneyIn,
  moneyPatch,
  moneyUnit,
  type MoneyMark,
  type MoneyUnit,
  type Part,
} from "../lib/pages";
import type { Table } from "../lib/tables";

/** "It is money (shown in naira)", and beside it whether the numbers are in
 * naira or in kobo: chosen by itself from the column's name, said with how
 * the first row's number will read. Taskiem's own records are always in
 * kobo, so nothing is asked of them. */
export function MoneyChoice({ label, mark, column, table, onChange }: { label: string; mark: MoneyMark; column: string; table?: Table; onChange: (m: MoneyMark) => void }) {
  const unit = moneyIn(mark);
  const own = unit && table && !isRecords(table.name) ? table : undefined;
  const rows = useLoad(
    () => (own ? get<{ rows: Record<string, unknown>[] }>(`/v1/tables/${own.id}/rows?limit=20`).catch(() => ({ rows: [] })) : Promise.resolve({ rows: [] as Record<string, unknown>[] })),
    [own?.id],
  );
  return (
    <>
      <label className="switch-line">
        <input type="checkbox" checked={!!unit} onChange={(e) => onChange(moneyPatch(e.target.checked ? moneyUnit(column, table) : null))} /> <span>{label}</span>
      </label>
      {unit && !isRecords(table?.name) && (
        <Field label="Its numbers are in" hint={moneyExample(firstNumber(rows.data?.rows ?? [], column), unit)}>
          <select value={unit} onChange={(e) => onChange(moneyPatch(e.target.value as MoneyUnit))}>
            <option value="naira">Naira</option>
            <option value="kobo">Kobo (100 kobo is ₦1)</option>
          </select>
        </Field>
      )}
    </>
  );
}

/** The number columns a row's card shows, each asked whether it is money. */
export function LinesMoney({ part, table, onChange }: { part: Part; table: Table | undefined; onChange: (p: Part) => void }) {
  const numbers = columnsFor(table, "number");
  return (
    <>
      {(part.detail?.lines ?? []).flatMap((l) => {
        const c = numbers.find((n) => n.name === columnOf(l.value));
        if (!c) return [];
        return [
          <MoneyChoice key={c.name} label={`${c.words} is money when opened`} mark={l} column={c.name} table={table} onChange={(m) => onChange({ ...part, ...linesMoney(part, c.name, m) })} />,
        ];
      })}
    </>
  );
}
