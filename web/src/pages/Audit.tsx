import { useState } from "react";
import { get } from "../api";
import { EmptyState, ErrorBox, PageHeader, Skeleton, fmtTime, useAction, useLoad, Row } from "../ui";
import { Icon } from "../icons";
import { useAuth } from "../auth";
import { RowTable } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { detailWords, shortIds } from "../lib/audit";

interface Entry {
  seq: number;
  actor_type: string;
  actor_id: string;
  actor_name?: string;
  action: string;
  target: string;
  detail: unknown;
  at: string;
}

/** How many entries are read at a time. */
const PAGE = 200;

export function Audit() {
  const { can } = useAuth();
  const [action, setAction] = useState("");
  const page = (before?: number) => `/v1/audit?limit=${PAGE}${action ? `&action=${encodeURIComponent(action)}` : ""}${before ? `&before=${before}` : ""}`;
  const first = useLoad(() => get<{ entries: Entry[] }>(page()), [action]);
  const error = first.error;
  // Entries before those, added below as they are asked for.
  const [older, setOlder] = useState<{ of?: { entries: Entry[] }; entries: Entry[]; end: boolean }>({ entries: [], end: false });
  const mine = older.of === first.data;
  const data = first.data && { entries: mine ? [...first.data.entries, ...older.entries] : first.data.entries };
  const more = !!data && data.entries.length >= PAGE && !(mine && older.end);
  const showOlder = () =>
    void act.run(async () => {
      const got = await get<{ entries: Entry[] }>(page(data?.entries.at(-1)?.seq));
      setOlder({ of: first.data, entries: [...(mine ? older.entries : []), ...got.entries], end: got.entries.length < PAGE });
    }, false);
  const [verdict, setVerdict] = useState<{ intact: boolean; first_broken_seq: number | null } | null>(null);
  const act = useAction();
  // Who did it, by name, for whoever may list the members.
  const members = useLoad(() => (can("member.manage") ? get<{ members: { user_id: string; name: string; email: string }[] }>("/v1/members") : Promise.resolve({ members: [] })), []);
  const columns = useMediaQuery(COLUMNS_FROM);
  const names = new Map((members.data?.members ?? []).map((m) => [m.user_id, m.name || m.email]));
  const who = (e: Entry) =>
    names.get(e.actor_id) || e.actor_name || (
      <>
        {e.actor_type} <code>{shortIds(e.actor_id)}</code>
      </>
    );
  return (
    <>
      <PageHeader
        title="Audit log"
        description="Every change and decision in your business, in order. Each entry is tied to the one before, so a change made later shows."
        actions={
          <>
            <button onClick={() => void act.run(async () => setVerdict(await get("/v1/audit/verify")), false)} disabled={act.busy}>
              Verify chain
            </button>
            <a className="button" href="/v1/audit/export" download>
              Export
            </a>
            <a className="button" href="/v1/audit/anchors" download="taskiem-anchors.json">
              Anchors
            </a>
          </>
        }
      />
      <div className="filters" role="search" aria-label="Filter the audit log">
        <label className="search">
          <span className="sr-only">Filter by action</span>
          <Icon name="search" />
          <input type="search" placeholder="Filter by action, such as role or invoice" value={action} onChange={(e) => setAction(e.target.value)} />
        </label>
      </div>
      <ErrorBox error={error ?? act.error} />
      {verdict && (
        <div className={verdict.intact ? "notice" : "error"} data-testid="audit-verdict">
          <p>{verdict.intact ? "Nothing in the log has been changed or taken out." : `The log was changed at entry ${verdict.first_broken_seq}. Tell Taskiem.`}</p>
          <details>
            <summary>For your auditor or developer</summary>
            Verify an export offline with <code>taskiem audit verify FILE</code>, and against the daily signed anchors with <code>taskiem audit verify --anchors taskiem-anchors.json --key KEY FILE</code> (the key is in the anchors file).
          </details>
        </div>
      )}
      {!data && !error && <Skeleton rows={6} />}
      {data && data.entries.length === 0 && (
        <EmptyState icon="audit">
          {action ? `No entry has “${action}” in its action.` : "Each sign-in, change, publish and decision is recorded here as it happens."}
        </EmptyState>
      )}
      {data && data.entries.length > 0 && columns && (
        <div className="audit-table">
          <RowTable
            caption="Audit log"
            first="What was done"
            cols={[{ label: "By", under: 560 }, { label: "On", under: 700 }, { label: "When" }, { label: "Entry", num: true, under: 700 }]}
            rows={data.entries.map((e) => ({
              id: String(e.seq),
              testid: "audit-entry",
              lead: <Icon name={auditIcon(e.action)} />,
              title: <code>{e.action}</code>,
              sub: (
                <>
                  <span className="then-560">{who(e)}</span>
                  <span className="then-700">
                    {e.target && `On ${shortIds(e.target)} · `}#{e.seq}
                  </span>
                  {detailWords(e.detail) && <span title={JSON.stringify(e.detail)}>{detailWords(e.detail)}</span>}
                </>
              ),
              cells: [
                <span title={e.actor_id}>{who(e)}</span>,
                <span title={e.target}>{shortIds(e.target)}</span>,
                <span className="nowrap">{fmtTime(e.at)}</span>,
                `#${e.seq}`,
              ],
            }))}
          />
        </div>
      )}
      {data && data.entries.length > 0 && !columns && (
        <ul className="items audit-list" aria-label="Audit log">
          {data.entries.map((e) => (
            <Row
              key={e.seq}
              testid="audit-entry"
              icon={auditIcon(e.action)}
              title={<code>{e.action}</code>}
              side={<span className="item-sub">{fmtTime(e.at)}</span>}
              sub={
                <>
                  <span className="sub" title={e.actor_id}>
                    {who(e)} · <span title={e.target}>{shortIds(e.target)}</span> · #{e.seq}
                  </span>
                  {detailWords(e.detail) && (
                    <span className="sub audit-detail" title={JSON.stringify(e.detail)}>
                      {detailWords(e.detail)}
                    </span>
                  )}
                </>
              }
            />
          ))}
        </ul>
      )}
      {more && (
        <div className="toolbar">
          <button type="button" disabled={act.busy} onClick={showOlder}>
            Show older entries
          </button>
        </div>
      )}
    </>
  );
}

/** An audit entry's icon, by the kind of action. */
function auditIcon(action: string): string {
  const kind = action.split(".")[0] ?? "";
  if (kind === "auth" || kind === "session" || kind === "passkey" || kind === "user") return "lock";
  if (kind === "workflow" || kind === "run") return "workflows";
  if (kind === "approval" || kind === "policy") return "approvals";
  if (kind === "secret" || kind === "key" || kind === "api_key") return "keys";
  if (kind === "member" || kind === "role" || kind === "invitation") return "members";
  if (kind === "connection") return "connections";
  if (kind === "invoice" || kind === "money") return "money";
  return "audit";
}
