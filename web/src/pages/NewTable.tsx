// A new table (docs/data-tables.md, Creating one): what it is called and
// its columns, one line each in the owner's words, with the table as it
// will look beside them. The names workflows use are worked out, and may be
// changed under "Names workflows use".
import { useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { useLeaveWarning } from "../lib/leave";
import { COLUMN_TYPES, TABLE_STARTS, TYPE_HELP, TYPE_WORDS, calledSame, draftColumns, draftErrors, nameError, nameFrom, personalByDefault, sampleCell, startColumns, type ColumnType, type DraftColumn, type Table, type TablesStatus } from "../lib/tables";
import { ErrorBox, Field, PageHeader, useAction, useLoad } from "../ui";

let nextKey = 1;
export const blankColumn = (): DraftColumn => ({ key: nextKey++, title: "", type: "text", required: false, personal: false });

export function NewTable() {
  const { can } = useAuth();
  const nav = useNavigate();
  const status = useLoad(() => get<TablesStatus>("/v1/tables/status"), []);
  const list = useLoad(() => get<{ tables: Table[] }>("/v1/tables?counts=no"), []);
  const [title, setTitle] = useState("");
  const [typedName, setTypedName] = useState("");
  const [description, setDescription] = useState("");
  const [columns, setColumns] = useState<DraftColumn[]>(() => [{ ...blankColumn(), title: "Name", required: true }]);
  const [start, setStart] = useState("");
  /** Typed in since the last start was chosen: choosing another would lose it. */
  const [touched, setTouched] = useState(false);
  const [tried, setTried] = useState(false);
  const [made, setMade] = useState(false);
  const act = useAction();
  const form = useRef<HTMLFormElement>(null);
  useLeaveWarning(!made && (touched || title !== ""), "Leave without making the table? What you typed will be lost.");

  const names = list.data?.tables.map((t) => t.name) ?? [];
  const name = typedName || nameFrom(title, names, "table");
  const nameBad = typedName ? (nameError(typedName) ?? (names.includes(typedName) ? "you already have a table with this name" : null)) : null;
  const same = calledSame(list.data?.tables ?? [], title);
  const titleBad = !title.trim() ? "Give the table a name." : same ? `You already have a table called ${title.trim()}. Give this one another name.` : null;
  const errors = draftErrors(columns);
  const unavailable = status.data && !status.data.available;
  const change = (cs: DraftColumn[]) => (setColumns(cs), setTouched(true));

  const begin = (key: string) => {
    if (touched && !confirm("Replace the columns you have typed?")) return;
    const from = TABLE_STARTS.find((s) => s.key === key);
    // A title typed by hand stays; one that came with a start goes with it.
    if (!title.trim() || TABLE_STARTS.some((s) => s.title === title)) setTitle(from?.title ?? "");
    if (from) {
      setColumns(startColumns(from.columns, nextKey));
      nextKey += from.columns.length;
    } else setColumns([{ ...blankColumn(), title: "Name", required: true }]);
    setStart(key);
    setTouched(false);
    setTried(false);
  };

  if (!can("table.edit"))
    return (
      <>
        <PageHeader title="New table" />
        <div className="notice">You can see tables, but making one needs someone who may edit them. <Link to="/tables">All tables</Link></div>
      </>
    );
  return (
    <>
      <p className="crumbs">
        <Link to="/tables">Tables</Link>
      </p>
      <PageHeader title="New table" description="Say what you want to keep. Each column is one thing you write down about every row." />
      {unavailable && <div className="notice">Tables are not available on this Taskiem yet, so this one cannot be made.</div>}
      <div className="form-desk new-table">
        <form
          ref={form}
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            setTried(true);
            if (titleBad || nameBad || errors.size > 0 || columns.length === 0) {
              // To what needs an answer, once it is marked.
              requestAnimationFrame(() => {
                const bad = form.current?.querySelector<HTMLElement>('[aria-invalid="true"]');
                const fold = bad?.closest("details");
                if (fold) fold.open = true;
                bad?.focus();
              });
              return;
            }
            void act.run(async () => {
              const t = await post<{ id: string }>("/v1/tables", { name, title: title.trim(), description: description.trim(), columns: draftColumns(columns) });
              setMade(true);
              void nav(`/tables/${t.id}`);
            }, "Table made");
          }}
        >
          <fieldset className="table-starts">
            <legend>Start from</legend>
            {[{ key: "", title: "Blank" }, ...TABLE_STARTS].map((s) => (
              <button key={s.key} type="button" aria-pressed={start === s.key} onClick={() => begin(s.key)}>
                {s.title}
              </button>
            ))}
          </fieldset>
          <Field label="What is it called?" hint={tried && titleBad ? <span className="error-text">{titleBad}</span> : undefined}>
            <input value={title} maxLength={100} autoFocus placeholder="e.g. Debtors" aria-invalid={(tried && !!titleBad) || undefined} onChange={(e) => setTitle(e.target.value)} />
          </Field>
          <h2 id="new-columns">Columns</h2>
          <ColumnLines columns={columns} onChange={change} errors={tried ? errors : new Map<number, string>()} />
          {columns.length === 0 && <p className={tried ? "error-text" : "hint"}>A table needs at least one column.</p>}
          <details className="table-more">
            <summary>Description, and the names workflows use</summary>
            <Field label="Description" hint="What it is for, for whoever opens it next.">
              <input value={description} maxLength={1000} onChange={(e) => setDescription(e.target.value)} />
            </Field>
            <Field label="Table name for workflows" hint={nameBad ? <span className="error-text">{nameBad}</span> : "Worked out from what it is called. Small letters, numbers and underscores."}>
              <input value={typedName} placeholder={name} aria-invalid={!!nameBad || undefined} onChange={(e) => setTypedName(e.target.value.trim())} />
            </Field>
            <p className="hint">
              Its columns:{" "}
              {draftColumns(columns).map((c, i) => (
                <span key={columns[i]?.key}>
                  {i > 0 && ", "}
                  <code>{c.name}</code>
                </span>
              ))}
            </p>
          </details>
          <ErrorBox error={act.error} />
          {status.data?.status === "none" && status.data.available && <p className="hint">Your first table sets up the place your tables are kept, which takes a minute or two.</p>}
          <div className="toolbar">
            <button type="submit" className="primary" disabled={act.busy || !!unavailable}>
              {act.busy ? "Making the table…" : "Make the table"}
            </button>
            <Link className="button" to="/tables">
              Cancel
            </Link>
          </div>
        </form>
        <TablePicture title={title} columns={columns} />
      </div>
    </>
  );
}

/** The columns being made, a line each: its name, what it holds, whether it
 * must be filled in and whether it is private. */
export function ColumnLines({ columns, onChange, errors, one }: { columns: DraftColumn[]; onChange: (c: DraftColumn[]) => void; errors: Map<number, string>; /** One column alone (Add a column): nothing to add or remove. */ one?: boolean }) {
  const box = useRef<HTMLDivElement>(null);
  const set = (key: number, v: Partial<DraftColumn>) => onChange(columns.map((c) => (c.key === key ? { ...c, ...v } : c)));
  const focus = (i: number) => requestAnimationFrame(() => (box.current?.querySelectorAll<HTMLInputElement>(".column-title input")[i] ?? box.current?.querySelector<HTMLElement>(".column-add"))?.focus());
  const add = (after: number) => {
    onChange([...columns.slice(0, after + 1), blankColumn(), ...columns.slice(after + 1)]);
    focus(after + 1);
  };
  return (
    <div className="column-lines" ref={box}>
      <div className="column-head" aria-hidden="true">
        <span>Name</span>
        <span>What it holds</span>
        <span>Must fill in</span>
        <span>Private</span>
      </div>
      {columns.map((c, i) => {
        const what = one ? "it" : c.title.trim() || `column ${i + 1}`;
        const bad = errors.get(c.key);
        return (
          <div className="column-line" role="group" aria-label={one ? "The column" : what} data-testid="new-column" key={c.key}>
            <label className="column-title">
              {one ? <span>Name</span> : <span className="sr-only">Name of {`column ${i + 1}`}</span>}
              <input
                value={c.title}
                maxLength={60}
                autoFocus={one}
                placeholder="e.g. Amount owed"
                aria-invalid={!!bad || undefined}
                aria-describedby={bad ? `column-bad-${c.key}` : undefined}
                onChange={(e) => set(c.key, { title: e.target.value })}
                onKeyDown={(e) => {
                  if (one || e.key !== "Enter" || e.nativeEvent.isComposing) return;
                  e.preventDefault();
                  add(i);
                }}
              />
            </label>
            <div className="column-type">
              {one && <span aria-hidden="true">What it holds</span>}
              <select aria-label={`What ${what} holds`} value={c.type} title={TYPE_HELP[c.type]} onChange={(e) => set(c.key, { type: e.target.value as ColumnType, personal: personalByDefault(e.target.value as ColumnType) })}>
                {COLUMN_TYPES.map((t) => (
                  <option key={t} value={t}>
                    {TYPE_WORDS[t]}
                  </option>
                ))}
              </select>
            </div>
            <label className="column-tick">
              <input type="checkbox" checked={c.required} onChange={(e) => set(c.key, { required: e.target.checked })} />
              <span>Must fill in</span>
            </label>
            <label className="column-tick" title="Personal details: hidden from people who may not see them">
              <input type="checkbox" checked={c.personal} onChange={(e) => set(c.key, { personal: e.target.checked })} />
              <span>Private</span>
            </label>
            {!one && (
              <button
                type="button"
                className="icon-button"
                aria-label={`Remove ${what}`}
                onClick={() => {
                  onChange(columns.filter((x) => x.key !== c.key));
                  focus(Math.max(0, i - 1));
                }}
              >
                <Icon name="close" />
              </button>
            )}
            {bad && (
              <p className="error-text" id={`column-bad-${c.key}`}>
                {bad}
              </p>
            )}
          </div>
        );
      })}
      {!one && (
        <button type="button" className="column-add" onClick={() => add(columns.length - 1)}>
          <Icon name="plus" />
          Add a column
        </button>
      )}
    </div>
  );
}

/** The table as it will look, with example rows, changing as it is typed. */
function TablePicture({ title, columns }: { title: string; columns: DraftColumn[] }) {
  return (
    <section className="table-picture" aria-labelledby="table-picture">
      <h2 id="table-picture">{title.trim() || "Your table"}</h2>
      <div className="picture-scroll" tabIndex={0} role="group" aria-label="Example rows">
        <table>
          <thead>
            <tr>
              {columns.map((c) => (
                <th key={c.key} scope="col">
                  {c.title.trim() || "…"}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {([0, 1] as const).map((r) => (
              <tr key={r}>
                {columns.map((c) => (
                  <td key={c.key}>{sampleCell(c, r)}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="hint">Only an example: your table starts empty. Add rows by hand or from a file, and every row keeps when it was added and changed.</p>
    </section>
  );
}
