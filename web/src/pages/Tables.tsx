import { useEffect, useState, type ReactNode } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { currentAgentSession, del, get, patch, post, put, upload } from "../api";
import { useAuth } from "../auth";
import { Help } from "../onboarding";
import { RowTable, Split, useSplit } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { Badge, EmptyState, ErrorBox, Field, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad, Item, Items } from "../ui";
import { Icon } from "../icons";
import { ShowAsPage } from "./Pages";
import {
  COLUMN_TYPES,
  TYPE_HELP,
  cellText,
  cellValue,
  columnErrors,
  exampleStep,
  importError,
  isKept,
  keptNotice,
  tableActions,
  tableControls,
  matchHeaders,
  tableFromCSV,
  nameError,
  newColumn,
  parseCSV,
  personalByDefault,
  type Column,
  type Row,
  type Table,
  type TablesStatus,
} from "../lib/tables";

interface Conn {
  id: string;
  environment: string;
  connector: string;
  name: string;
  provisioned_by: string | null;
}

/** Data tables: the organisation's records, kept in its Xenibase project
 * and reached by workflows through the data_tables connection. */
export function Tables() {
  const { can } = useAuth();
  const list = useLoad(() => get<{ tables: Table[] }>("/v1/tables"), []);
  const status = useLoad(() => get<TablesStatus>("/v1/tables/status"), []);
  const [adding, setAdding] = useState(false);
  const edit = can("table.edit");
  const unavailable = status.data && !status.data.available;
  const columns = useMediaQuery(COLUMNS_FROM);
  const count = (t: Table) => (t.row_count === undefined ? undefined : t.row_count === 1 ? "1 row" : `${t.row_count.toLocaleString()} rows`);
  return (
    <>
      <PageHeader
        title="Tables"
        description="Records your business keeps (customers, debtors, staff, stock) that workflows read and write. No spreadsheet needed."
        actions={
          edit && (
            <>
              <button className="primary" disabled={!!unavailable} onClick={() => setAdding(true)}>
                <Icon name="plus" />
                New table
              </button>
              <TableFromFile disabled={!!unavailable} onDone={list.reload} />
            </>
          )
        }
      />
      <Help topic="tables" />
      {unavailable && (
        <div className="notice">
          Data tables are not available on this Taskiem: no Xenibase is configured. An owner can bring the organisation's own Xenibase project below.
        </div>
      )}
      <ErrorBox error={list.error} />
      {!list.data && !list.error && <Skeleton />}
      {list.data && list.data.tables.length === 0 && (
        <EmptyState
          icon="tables"
          action={
            edit &&
            !unavailable && (
              <button className="primary" onClick={() => setAdding(true)}>
                Create your first table
              </button>
            )
          }
        >
          A table holds rows of records, such as your debtors with their phone numbers and balances. Workflows read and write it like any Xenibase table.
        </EmptyState>
      )}
      {list.data && list.data.tables.length > 0 && columns && (
        <RowTable
          caption="Tables"
          first="Table"
          cols={[{ label: "Name", under: 700 }, { label: "Rows", num: true }, { label: "Changed" }]}
          rows={list.data.tables.map((t) => ({
            id: t.id,
            testid: "data-table",
            to: `/tables/${t.id}`,
            lead: (
              <span className={isKept(t) ? "run-look" : "run-look ok"}>
                <Icon name="tables" />
              </span>
            ),
            title: t.title || t.name,
            sub: (
              <>
                <span className="one-line">{t.columns.map((c) => c.name).join(", ")}</span>
                {isKept(t) && <span className="block">kept by Taskiem</span>}
              </>
            ),
            cells: [<code>{t.name}</code>, count(t) ?? "–", <span className="nowrap">{fmtTime(t.updated_at)}</span>],
          }))}
        />
      )}
      {list.data && list.data.tables.length > 0 && !columns && (
        <Items label="Tables">
          {list.data.tables.map((t) => (
            <Item
              key={t.id}
              testid="data-table"
              to={`/tables/${t.id}`}
              icon="tables"
              tone={isKept(t) ? "muted" : undefined}
              title={t.title || t.name}
              side={count(t)}
              sub={t.columns.map((c) => c.name).join(", ")}
              sideSub={
                <>
                  <code>{t.name}</code>
                  {isKept(t) && <span>kept by Taskiem</span>}
                  <span>changed {fmtTime(t.updated_at)}</span>
                </>
              }
            />
          ))}
        </Items>
      )}
      {adding && <NewTable onClose={() => setAdding(false)} onDone={() => (setAdding(false), list.reload(), status.reload())} />}
      {can("connection.manage") && status.data && <ProjectSettings status={status.data} tables={list.data?.tables.length ?? 0} onChange={() => (status.reload(), list.reload())} />}
    </>
  );
}

/** The columns builder, shared by the new-table form and the add-column form. */
function ColumnsEditor({ columns, onChange, errors }: { columns: Column[]; onChange: (c: Column[]) => void; errors: Map<number, string> }) {
  const set = (i: number, patchValue: Partial<Column>) => onChange(columns.map((c, j) => (j === i ? { ...c, ...patchValue } : c)));
  return (
    <div>
      {columns.map((c, i) => (
        <div key={i} className="card" style={{ marginBottom: 8, padding: 12 }}>
          <div className="row" style={{ alignItems: "flex-end", flexWrap: "wrap", gap: 8 }}>
            <Field label="Name" hint={errors.get(i)}>
              <input value={c.name} placeholder="balance_kobo" onChange={(e) => set(i, { name: e.target.value.trim() })} required />
            </Field>
            <Field label="Title">
              <input value={c.title} placeholder="Balance (kobo)" onChange={(e) => set(i, { title: e.target.value })} />
            </Field>
            <Field label="Type" hint={TYPE_HELP[c.type]}>
              <select value={c.type} onChange={(e) => set(i, { type: e.target.value as Column["type"], personal: personalByDefault(e.target.value as Column["type"]) })}>
                {COLUMN_TYPES.map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </select>
            </Field>
            <label className="hint" style={{ display: "flex", gap: 4, alignItems: "center" }}>
              <input type="checkbox" checked={c.required} onChange={(e) => set(i, { required: e.target.checked })} /> required
            </label>
            <label className="hint" style={{ display: "flex", gap: 4, alignItems: "center" }}>
              <input type="checkbox" checked={c.personal} onChange={(e) => set(i, { personal: e.target.checked })} /> personal data
            </label>
            {columns.length > 1 && (
              <button type="button" className="icon-button" aria-label={`Remove column ${c.name || i + 1}`} onClick={() => onChange(columns.filter((_, j) => j !== i))}>
                <Icon name="close" />
              </button>
            )}
          </div>
        </div>
      ))}
      <button type="button" onClick={() => onChange([...columns, newColumn()])}>
        <Icon name="plus" />
        Add a column
      </button>
    </div>
  );
}

function NewTable({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const [name, setName] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [columns, setColumns] = useState<Column[]>([{ ...newColumn(), name: "name", title: "Name", required: true }]);
  const act = useAction();
  const problems = columnErrors(columns);
  const errors = new Map(problems.filter((p) => p.index >= 0).map((p) => [p.index, p.message]));
  const nameBad = name ? nameError(name) : null;
  const ok = !nameBad && name !== "" && problems.length === 0;
  return (
    <Modal title="New table" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (!ok) return;
          void act.run(async () => (await post("/v1/tables", { name, title, description, columns }), onDone()), "Table made");
        }}
      >
        <p className="hint">The first table makes your organisation's data project, which takes a minute or two. Every table gets an id, created_at and updated_at.</p>
        <div className="row">
          <Field label="Name" hint={nameBad ?? "Lower-case letters, digits and underscores, e.g. debtors"}>
            <input value={name} onChange={(e) => setName(e.target.value.trim())} required autoFocus />
          </Field>
          <Field label="Title">
            <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Debtors" />
          </Field>
        </div>
        <Field label="Description">
          <input value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <h3>Columns</h3>
        <ColumnsEditor columns={columns} onChange={setColumns} errors={errors} />
        {problems.filter((p) => p.index < 0).map((p) => (
          <div key={p.message} className="error-text">
            {p.message}
          </div>
        ))}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !ok}>
            {act.busy ? "Creating…" : "Create table"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Settings > Data tables: the project's state and "use my own Xenibase project". */
function ProjectSettings({ status, tables, onChange }: { status: TablesStatus; tables: number; onChange: () => void }) {
  const conns = useLoad(() => get<{ connections: Conn[] }>("/v1/connections"), []);
  const [chosen, setChosen] = useState("");
  const act = useAction();
  const own = conns.data?.connections.filter((c) => c.connector === "xenibase" && c.environment === "prod" && !c.provisioned_by) ?? [];
  return (
    <section className="card" style={{ marginTop: 24 }}>
      <h2>Data project</h2>
      <p className="hint">
        Tables live in a Xenibase project, one per organisation. Taskiem makes it on the first table in the platform's Xenibase and keeps its connection, named <code>data_tables</code>, up to date. You may bring your own project instead, before any table exists.
      </p>
      <dl className="kv">
        <dt>State</dt>
        <dd>
          <Badge value={status.status === "ready" ? "ok" : status.status} /> {status.own ? "your own project" : status.status === "none" ? "made on the first table" : "provisioned by Taskiem"}
        </dd>
        {status.project_ref && (
          <>
            <dt>Project</dt>
            <dd>
              <code>{status.project_ref}</code> {status.api_url && <span className="hint">{status.api_url}</span>}
            </dd>
          </>
        )}
        {status.token_expires_at && (
          <>
            <dt>Token expires</dt>
            <dd>
              {fmtTime(status.token_expires_at)} {!status.own && <span className="hint">(renewed by Taskiem two weeks before)</span>}
            </dd>
          </>
        )}
        {status.error && (
          <>
            <dt>Last error</dt>
            <dd className="error-text">{status.error}</dd>
          </>
        )}
      </dl>
      {tables === 0 && (
        <form
          className="row"
          style={{ alignItems: "flex-end", marginTop: 12 }}
          onSubmit={(e) => {
            e.preventDefault();
            if (!chosen) return;
            void act.run(async () => (await put("/v1/tables/project", { connection_id: chosen }), onChange()), "Saved");
          }}
        >
          <Field label="Use my own Xenibase project" hint="A xenibase connection in prod with the project's secret key and data API URL; it is tested first.">
            <select value={chosen} onChange={(e) => setChosen(e.target.value)}>
              <option value="">Choose a connection…</option>
              {own.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </Field>
          <button className="primary" disabled={act.busy || !chosen}>
            Use this project
          </button>
        </form>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

// --- one table ---

export function TablePage() {
  const { id = "" } = useParams();
  const { can } = useAuth();
  const navigate = useNavigate();
  const table = useLoad(() => get<Table>(`/v1/tables/${id}`), [id]);
  const status = useLoad(() => get<TablesStatus>("/v1/tables/status"), []);
  const [adding, setAdding] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const split = useSplit();
  if (table.error) return <ErrorBox error={table.error} />;
  if (!table.data) return <Skeleton />;
  const t = table.data;
  // A kept table is read-only here, whoever looks (docs/data-tables.md#kept-tables).
  const controls = tableControls(t, can("table.edit"));
  const edit = controls.columns;
  const notice = keptNotice(t, status.data);
  // Beside the rows, on a wide window, until one is opened there.
  const columnsCard = (
      <section className="card" style={split ? undefined : { marginTop: 24 }}>
        <h2>Columns</h2>
        <table>
          <thead>
            <tr>
              <th>Column</th>
              <th>Type</th>
              <th>Required</th>
              <th>Personal</th>
              {edit && <th><span className="sr-only">Actions</span></th>}
            </tr>
          </thead>
          <tbody>
            {t.columns.map((c) => (
              <ColumnRow key={c.name} table={t} column={c} edit={edit} onChanged={table.reload} />
            ))}
          </tbody>
        </table>
      </section>
  );
  return (
    <>
      <PageHeader
        title={t.title || t.name}
        description={
          <>
            <code>{t.name}</code>
            {t.description ? ` · ${t.description}` : ""}
            {t.row_count !== undefined ? ` · about ${t.row_count.toLocaleString()} rows` : ""}
          </>
        }
        actions={
          <>
            <Link to="/tables">All tables</Link>
            {can("page.edit") && !isKept(t) && <ShowAsPage table={t} />}
            {controls.columns && (
              <button onClick={() => setAdding(true)}>
                <Icon name="plus" />
                Add a column
              </button>
            )}
            {controls.deleteTable && (
              <button onClick={() => setDeleting(true)} className="danger">
                Delete table
              </button>
            )}
          </>
        }
      />
      {notice && (
        <div className="notice" role="note">
          {notice.map((line) => (
            <p key={line}>{line}</p>
          ))}
        </div>
      )}
      <Rows table={t} edit={controls.editRows} onChanged={table.reload} aside={split ? columnsCard : undefined} />
      {!split && columnsCard}
      <UseInWorkflow table={t} />
      {adding && <AddColumn table={t} onClose={() => setAdding(false)} onDone={() => (setAdding(false), table.reload())} />}
      {deleting && (
        <ConfirmDelete
          what={`the table ${t.name} and every row`}
          name={t.name}
          onClose={() => setDeleting(false)}
          run={async () => (await del(`/v1/tables/${t.id}`, { confirm: t.name }), navigate("/tables"))}
        />
      )}
    </>
  );
}

function ColumnRow({ table, column, edit, onChanged }: { table: Table; column: Column; edit: boolean; onChanged: () => void }) {
  const [dropping, setDropping] = useState(false);
  return (
    <tr>
      <td>
        <code>{column.name}</code>
        {column.title && <div className="hint">{column.title}</div>}
      </td>
      <td>{column.type}</td>
      <td>{column.required ? "yes" : ""}</td>
      <td>{column.personal ? "yes" : ""}</td>
      {edit && (
        <td>
          <button onClick={() => setDropping(true)}>Drop</button>
          {dropping && (
            <ConfirmDelete
              what={`the column ${column.name} and its data`}
              name={column.name}
              onClose={() => setDropping(false)}
              run={async () => (await del(`/v1/tables/${table.id}/columns/${column.name}`, { confirm: column.name }), setDropping(false), onChanged())}
            />
          )}
        </td>
      )}
    </tr>
  );
}

function AddColumn({ table, onClose, onDone }: { table: Table; onClose: () => void; onDone: () => void }) {
  const [column, setColumn] = useState<Column>(newColumn());
  const act = useAction();
  const bad = column.name ? (nameError(column.name) ?? (table.columns.some((c) => c.name === column.name) ? "the table already has this column" : null)) : null;
  return (
    <Modal title="Add a column" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (bad || !column.name) return;
          void act.run(async () => (await post(`/v1/tables/${table.id}/columns`, column), onDone()), "Column added");
        }}
      >
        <p className="hint">A required column cannot be added once the table has rows.</p>
        <ColumnsEditor columns={[column]} onChange={(cs) => setColumn(cs[0] ?? newColumn())} errors={new Map(bad ? [[0, bad]] : [])} />
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !!bad || !column.name}>
            Add
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** A typed confirmation, as Xenibase's own editor asks for drops. */
function ConfirmDelete({ what, name, onClose, run }: { what: string; name: string; onClose: () => void; run: () => Promise<unknown> }) {
  const [typed, setTyped] = useState("");
  const act = useAction();
  return (
    <Modal title="Delete" onClose={onClose}>
      <p>
        This deletes {what}. There is no undo. Type <code>{name}</code> to confirm.
      </p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (typed !== name) return;
          void act.run(run, "Deleted");
        }}
      >
        <Field label="Name">
          <input value={typed} onChange={(e) => setTyped(e.target.value)} autoFocus />
        </Field>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary danger" disabled={act.busy || typed !== name}>
            Delete
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** The rows grid: pages, search, inline add, edit and delete, CSV import and export. */
function Rows({ table, edit, onChanged, aside }: { table: Table; edit: boolean; onChanged: () => void; /** Set on a wide window: a row opens beside the others, and this stands there until one does. */ aside?: ReactNode }) {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const openId = aside ? (params.get("row") ?? "") : "";
  const [q, setQ] = useState("");
  const [search, setSearch] = useState("");
  const [cursors, setCursors] = useState<string[]>([]); // the cursors of the pages before this one
  const cursor = cursors[cursors.length - 1] ?? "";
  const page = useLoad(
    () => get<{ rows: Row[]; next_cursor: string | null }>(`/v1/tables/${table.id}/rows?limit=50${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}${search ? `&q=${encodeURIComponent(search)}` : ""}`),
    [table.id, cursor, search, table.updated_at],
  );
  const [editing, setEditing] = useState<Row | null>(null);
  const [adding, setAdding] = useState(false);
  const [file, setFile] = useState<File | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  // The file's headers that match no column, matched by the person (N5).
  const [csvHeader, setCsvHeader] = useState<string[]>([]);
  const [mapping, setMapping] = useState<Record<string, string>>({});
  const act = useAction();
  const reload = () => (page.reload(), onChanged());
  const textColumns = table.columns.filter((c) => c.type === "text" || c.type === "phone" || c.type === "email");
  const header = ["id", ...table.columns.map((c) => c.name)];
  useEffect(() => {
    setFileError(null);
    setCsvHeader([]);
    setMapping({});
    if (!file) return;
    void file.text().then((text) => setCsvHeader(parseCSV(text).header));
  }, [file]);
  useEffect(() => {
    setFileError(file ? importError(csvHeader, table.columns, mapping) : null);
  }, [file, csvHeader, mapping, table.columns]);
  // An opened row takes the import form's place: its file goes with it.
  useEffect(() => {
    if (openId) setFile(null);
  }, [openId]);
  const unmatched = matchHeaders(csvHeader, table.columns).unmatched;
  const remove = (r: Row) => {
    if (!window.confirm(`Delete row ${String(r.id)}?`)) return;
    void act.run(async () => {
      await del(`/v1/tables/${table.id}/rows/${String(r.id)}`);
      if (String(r.id) === openId) {
        navigate(`/tables/${table.id}`, { replace: true });
        // Its button and its row are both gone.
        document.querySelector<HTMLInputElement>('input[aria-label="Search rows"]')?.focus();
      }
      reload();
    }, "Row deleted");
  };
  const finder = (
        <form
          className="row"
          onSubmit={(e) => {
            e.preventDefault();
            setCursors([]);
            setSearch(q);
          }}
        >
          <input type="search" value={q} placeholder={textColumns.length > 0 ? `Search ${textColumns[0]?.name} (or column:text)` : "Search column:text"} onChange={(e) => setQ(e.target.value)} aria-label="Search rows" />
          <button>Search</button>
        </form>
  );
  const importing = edit && (
          <form
            className="row"
            onSubmit={(e) => {
              e.preventDefault();
              if (!file || fileError) return;
              const form = new FormData();
              form.append("file", file);
              if (Object.keys(mapping).length > 0) form.append("mapping", JSON.stringify(mapping));
              void act.run(async () => {
                const out = await upload<{ imported: number; rows: number }>(`/v1/tables/${table.id}/import`, form);
                setFile(null);
                (e.target as HTMLFormElement).reset();
                reload();
                return out;
              }, "Imported");
            }}
          >
            <Field label="Import CSV" hint={fileError ?? "A header row naming the columns, in any case; up to 5,000 rows"}>
              <input type="file" accept=".csv,text/csv" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
            </Field>
            {unmatched.map((h) => (
              <Field key={h} label={`“${h}” goes in`}>
                <select value={mapping[h] ?? "__ask"} onChange={(e) => setMapping({ ...mapping, [h]: e.target.value })}>
                  <option value="__ask" disabled>
                    Choose a column…
                  </option>
                  <option value="">Leave it out</option>
                  {table.columns.map((c) => (
                    <option key={c.name} value={c.name}>
                      {c.title || c.name}
                    </option>
                  ))}
                </select>
              </Field>
            ))}
            <button disabled={act.busy || !file || !!fileError}>Import</button>
          </form>
  );
  const tools = (
    <>
        {edit && (
          <button className="primary" onClick={() => setAdding(true)}>
            <Icon name="plus" />
            Add a row
          </button>
        )}
        {/* Agents may not export a business's table (docs/agents.md). */}
        {!currentAgentSession() && (
          <a className="button" href={`/v1/tables/${table.id}/export`} download={`${table.name}.csv`}>
            Export CSV
          </a>
        )}
    </>
  );
  const pager = (
    <>
      {page.data && (cursors.length > 0 || page.data.next_cursor) && (
        <div className="toolbar">
          <button disabled={cursors.length === 0} onClick={() => setCursors(cursors.slice(0, -1))}>
            Previous
          </button>
          <button disabled={!page.data.next_cursor} onClick={() => page.data?.next_cursor && setCursors([...cursors, page.data.next_cursor])}>
            Next
          </button>
        </div>
      )}
    </>
  );
  const sheet = (
    <>
      {(adding || editing) && (
        <RowForm
          table={table}
          row={editing}
          onClose={() => (setAdding(false), setEditing(null))}
          onDone={() => (setAdding(false), setEditing(null), reload())}
        />
      )}
    </>
  );
  const open = page.data?.rows.find((r) => String(r.id) === params.get("row"));
  // The form stays where it is as the window grows or narrows: what is typed is kept.
  return (
    <>
      {aside ? (
        <Split
          at={openId}
          label="The open row"
          closed={`/tables/${table.id}`}
          list={
            <>
              <div className="toolbar rows-bar">
                {finder}
                {tools}
              </div>
      <ErrorBox error={page.error ?? act.error} />
      {!page.data && !page.error && <Skeleton />}
      {page.data && page.data.rows.length === 0 && <div className="empty">{search ? "No rows match." : "No rows yet."}</div>}
              {page.data && page.data.rows.length > 0 && (
                <table className="rows-open">
                  <thead>
                    <tr>
                      {header.map((h) => (
                        <th key={h}>{h}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {page.data.rows.map((r) => (
                      <tr key={String(r.id)} className={r === open ? "is-open" : undefined}>
                        {header.map((h, i) => (
                          <td key={h}>
                            {i === 0 ? (
                              <Link className="split-row" to={`/tables/${table.id}?row=${encodeURIComponent(String(r.id))}`} aria-label={`Open row ${String(r.id)}`} aria-current={r === open ? "true" : undefined}>
                                {cellText(r[h])}
                              </Link>
                            ) : (
                              cellText(r[h])
                            )}
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
              {pager}
            </>
          }
          open={
            openId &&
            page.data && (
              <div className="open-one" data-testid="table-row-open">
                <h2>Row {openId}</h2>
                {open ? (
                  <>
                    {edit && (
                      <div className="row-actions">
                        <button type="button" onClick={() => setEditing(open)}>
                          Edit
                        </button>
                        <button type="button" className="danger" disabled={act.busy} onClick={() => remove(open)}>
                          Delete
                        </button>
                      </div>
                    )}
                    <dl className="kv">
                      {table.columns.map((c) => (
                        <div key={c.name} style={{ display: "contents" }}>
                          <dt>{c.title || c.name}</dt>
                          <dd>{cellText(open[c.name]) || "–"}</dd>
                        </div>
                      ))}
                    </dl>
                  </>
                ) : (
                  <p className="hint">This row is not on this page of the table.</p>
                )}
              </div>
            )
          }
          rest={
            <>
              {importing && (
                <section className="card">
                  <h2>Add many rows</h2>
                  {importing}
                </section>
              )}
              {aside}
            </>
          }
        />
      ) : (
    <section className="card">
      <div className="toolbar rows-bar">
        {finder}
        {tools}
        {importing}
      </div>
      <ErrorBox error={page.error ?? act.error} />
      {!page.data && !page.error && <Skeleton />}
      {page.data && page.data.rows.length === 0 && <div className="empty">{search ? "No rows match." : "No rows yet."}</div>}
      {page.data && page.data.rows.length > 0 && (
        <table>
          <thead>
            <tr>
              {header.map((h) => (
                <th key={h}>{h}</th>
              ))}
              {edit && <th><span className="sr-only">Actions</span></th>}
            </tr>
          </thead>
          <tbody>
            {page.data.rows.map((r) => (
              <tr key={String(r.id)} className={r === open ? "is-lit" : undefined}>
                {header.map((h) => (
                  <td key={h}>{cellText(r[h])}</td>
                ))}
                {edit && (
                  <td style={{ whiteSpace: "nowrap" }}>
                    <button onClick={() => setEditing(r)}>Edit</button>{" "}
                    <button
                      disabled={act.busy}
                      onClick={() => remove(r)}
                    >
                      Delete
                    </button>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {pager}
    </section>
      )}
      {sheet}
    </>
  );
}

/** Add or edit one row; values typed as text and turned into the column's type. */
function RowForm({ table, row, onClose, onDone }: { table: Table; row: Row | null; onClose: () => void; onDone: () => void }) {
  const [values, setValues] = useState<Record<string, string>>(Object.fromEntries(table.columns.map((c) => [c.name, row ? cellText(row[c.name]) : ""])));
  const act = useAction();
  return (
    <Modal title={row ? `Edit row ${String(row.id)}` : "Add a row"} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const body = Object.fromEntries(table.columns.map((c) => [c.name, cellValue(c.type, values[c.name] ?? "")]));
          void act.run(async () => {
            if (row) await patch(`/v1/tables/${table.id}/rows/${String(row.id)}`, { set: body });
            else await post(`/v1/tables/${table.id}/rows`, { row: body });
            onDone();
          }, "Saved");
        }}
      >
        {table.columns.map((c) => (
          <Field key={c.name} label={(c.title || c.name) + (c.required ? " *" : "")} hint={TYPE_HELP[c.type]}>
            {c.type === "boolean" ? (
              <select value={values[c.name] ?? ""} onChange={(e) => setValues({ ...values, [c.name]: e.target.value })}>
                <option value="">—</option>
                <option value="true">yes</option>
                <option value="false">no</option>
              </select>
            ) : (
              <input
                type={c.type === "date" ? "date" : c.type === "email" ? "email" : c.type === "phone" ? "tel" : "text"}
                value={values[c.name] ?? ""}
                required={c.required}
                onChange={(e) => setValues({ ...values, [c.name]: e.target.value })}
              />
            )}
          </Field>
        ))}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            Save
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** How a workflow reaches the table. */
function UseInWorkflow({ table }: { table: Table }) {
  return (
    <section className="card" style={{ marginTop: 24 }}>
      <h2>Use in a workflow</h2>
      <p className="hint">
        Workflows reach this table like any Xenibase table: connector <code>xenibase@1</code>, connection <code>{table.connection}</code>, table <code>{table.name}</code>. The AI builder knows its columns.
        {isKept(table) && " Taskiem keeps it, so workflows only read it: a step that adds, changes or deletes its rows fails."}
      </p>
      <dl className="kv">
        {tableActions(table).map((a) => (
          <div key={a.action}>
            <dt>
              <code>{a.action}</code>
            </dt>
            <dd>{a.what}</dd>
          </div>
        ))}
      </dl>
      <pre>{exampleStep(table)}</pre>
    </section>
  );
}

/** Make a table from this file (N5): a column per header, typed from its values, then the rows imported. */
function TableFromFile({ disabled, onDone }: { disabled: boolean; onDone: () => void }) {
  const nav = useNavigate();
  const act = useAction();
  return (
    <label className={`button${disabled || act.busy ? " disabled" : ""}`}>
      {act.busy ? "Making the table…" : "Make a table from a file"}
      <input
        type="file"
        accept=".csv,text/csv"
        hidden
        disabled={disabled || act.busy}
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          if (!file) return;
          void act.run(async () => {
            const { header, rows } = parseCSV(await file.text());
            const spec = tableFromCSV(file.name.replace(/\.csv$/i, ""), header, rows);
            const made = await post<{ id: string }>("/v1/tables", { ...spec, columns: spec.columns.map((c) => ({ ...c, required: false })) });
            const form = new FormData();
            form.append("file", file);
            const mapping = Object.fromEntries(header.map((h) => [h, spec.columns.find((c) => c.title === h.trim())?.name ?? ""]));
            form.append("mapping", JSON.stringify(mapping));
            await upload(`/v1/tables/${made.id}/import`, form);
            onDone();
            void nav(`/tables/${made.id}`);
          }, "Table made");
        }}
      />
      {act.error ? <ErrorBox error={act.error} /> : null}
    </label>
  );
}
