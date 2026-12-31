// The platform's record: everything Taskiem's staff did, searched by who,
// what, and which business (docs/operator-console.md#the-record).

import { useEffect, useRef, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { actorLabel } from "../lib/ops";
import { Badge, ErrorBox, Field, fmtTime, Json, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet, type AuditEntry } from "./client";

/** What can be asked for, and how those entries begin. */
export const KINDS: { label: string; action: string; money?: boolean }[] = [
  { label: "Everything", action: "", money: true },
  { label: "Businesses suspended or closed, owners replaced", action: "ops.tenant." },
  { label: "Plans and trials changed", action: "ops.plan.", money: true },
  { label: "Payments to Taskiem: sent back, counted", action: "ops.refund.", money: true },
  { label: "Credit and credit notes given to businesses", action: "ops.credit.", money: true },
  { label: "Months closed", action: "ops.month.", money: true },
  { label: "Taskiem’s invoices: sent again, cancelled, reminded of, who they are from", action: "ops.invoice.", money: true },
  { label: "Limits raised", action: "ops.limit." },
  { label: "Requests between two people", action: "ops.request." },
  { label: "Staff: invited, roles, turned off", action: "operator.add,operator.roles,operator.disable,operator.enrol.,operator.passkey,operator.recovery." },
  { label: "Signing in and out", action: "operator.sign_" },
  { label: "Money and payments", action: "money.,payment.", money: true },
  { label: "Wallets: numbers asked for, payments read back", action: "ops.wallet.", money: true },
  { label: "Payments out stopped or back on, accounts frozen", action: "ops.payouts.", money: true },
  { label: "Switched off for everyone, or back on", action: "ops.switch." },
  { label: "Announcements posted or taken down", action: "ops.announcement." },
  { label: "Translations loaded or taken back", action: "ops.translation." },
  { label: "Ready workflows taken down or put back", action: "ops.workflow_template." },
  { label: "Terms and privacy notice", action: "ops.legal." },
  { label: "Public holidays added or taken off", action: "ops.holiday." },
  { label: "Lowest app version", action: "ops.app.lower,ops.app.minimum" },
  { label: "Business apps: approved, refused, stopped, and in Discover", action: "ops.app.approve,ops.app.refuse,ops.app.stop,ops.app.resume,ops.app_listing." },
  { label: "Partners and their apps", action: "ops.partner.,ops.embed_app." },
  { label: "Waiting list and messages followed up", action: "ops.website." },
  { label: "What AI and messages cost", action: "ops.price.", money: true },
  { label: "Airtime and bills: asked again, tokens sent again", action: "ops.purchase.", money: true },
  { label: "Pages, reports, forms and badges", action: "ops.storefront.,ops.report.,ops.form.,ops.verification.,ops.discover.,ops.explore." },
  { label: "Photos taken down, allowed or looked at", action: "ops.photo." },
  { label: "Who took what to review, and notes on it", action: "ops.review." },
  { label: "People's safety", action: "ops.people.,ops.customer,people." },
  { label: "Lawful requests", action: "ops.lawful." },
  { label: "Looking inside a business: asked, finished", action: "ops.inside." },
  { label: "Orders looked at", action: "order.view" },
  { label: "Runs looked at", action: "run.view" },
  { label: "Reminders to businesses", action: "ops.refunds.remind,ops.approval.remind,ops.connection.remind,ops.rider_pay.remind" },
  { label: "Messages sent again, domains, addresses and guards", action: "ops.message.,ops.domain.,ops.address.,ops.form.lift_guard" },
  { label: "Phone numbers released, chat apps disconnected", action: "person.number_release,person.chat_unlink" },
  { label: "Codes, links and test notifications for a person", action: "person.unlock_codes,person.email_link,person.test_push" },
  { label: "Support cases and notes", action: "ops.case.,ops.note." },
  { label: "Accounts and data requests", action: "data_request.,account.,person." },
  { label: "Bank accounts, wallets and limits people set themselves", action: "you." },
  { label: "Field agents", action: "ops.agent." },
  { label: "Offers and requests to connect, stopped or allowed", action: "ops.contact." },
  { label: "Sign-ups blocked or allowed", action: "ops.signup." },
  { label: "Jobs marked as switched off", action: "ops.job." },
  { label: "Message channels, templates and businesses’ WhatsApp numbers", action: "ops.channel.,ops.template.,ops.whatsapp." },
  { label: "Stuck work tried again", action: "ops.stuck." },
  { label: "Leaked API keys", action: "ops.key." },
  { label: "Connectors", action: "catalogue." },
  { label: "Status page", action: "status." },
  { label: "What staff looked at", action: "ops.view,tenant.view,audit.export" },
  { label: "What was refused", action: "ops.refused,operator.sign_in.refused" },
];

/** The business an entry is about, where the entry says so. */
export function entryBusiness(e: AuditEntry): string | null {
  const d = e.detail ?? {};
  for (const k of ["tenant", "business", "publisher_tenant"]) if (typeof d[k] === "string" && d[k]) return d[k] as string;
  const isTarget = /^(ops\.tenant\.|tenant\.view$|payment\.settle$|ops\.storefront\.(suspend|restore)$|ops\.verification\.|ops\.plan\.|ops\.(refunds|approval|connection|rider_pay|invoice)\.remind$|ops\.(message|domain|address)\.|ops\.form\.lift_guard$|ops\.inside\.|ops\.limit\.|ops\.wallet\.|ops\.whatsapp\.|ops\.discover\.|ops\.explore\.)/.test(e.action);
  const asked = e.action.startsWith("ops.request.") && typeof d.kind === "string" && (d.kind.startsWith("business.") || d.kind === "whatsapp.start");
  return isTarget || asked ? e.target : null;
}

/** The words someone gave for it. */
function said(e: AuditEntry): string {
  for (const k of ["reason", "why", "note"]) if (typeof e.detail?.[k] === "string" && e.detail[k]) return e.detail[k] as string;
  return "";
}

type Found = { entries: AuditEntry[]; has_more: boolean; businesses: { id: string; name: string }[]; money_only: boolean };

export function Audit() {
  const can = useCan();
  const whole = can("audit");
  // The search is in the address, so a page can link to one.
  const [params, setParams] = useSearchParams();
  const q = { by: params.get("by") ?? "", action: params.get("action") ?? "", about: params.get("about") ?? "" };
  const query = new URLSearchParams({ ...q, limit: "100" }).toString();
  const [f, setF] = useState(q);
  const set = (field: Partial<typeof q>) => setF((now) => ({ ...now, ...field }));
  const { data, error } = useLoad(async () => ({ ...(await opsGet<Found>(`/audit?${query}`)), query }), [query]);
  // Until a new search answers, the list is still the last one's.
  const settled = data?.query === query;
  // Older pages, of the search they were asked for.
  const [paged, setPaged] = useState<{ query: string; entries: AuditEntry[]; more: boolean } | null>(null);
  const older = paged?.query === query ? paged : null;
  const [failed, setFailed] = useState<unknown>();
  const [busy, setBusy] = useState(false);
  const address = JSON.stringify(q);
  // The form follows the address when a link or Back changes it, and never
  // when this page did: by then more may have been typed.
  const own = useRef(address);
  useEffect(() => {
    setFailed(undefined);
    if (own.current !== address) setF(JSON.parse(address) as typeof q);
    own.current = address;
  }, [address]);
  const search = (to: typeof q) => {
    const next = { by: to.by.trim(), action: to.action, about: to.about.trim() };
    own.current = JSON.stringify(next);
    setF(next);
    setParams(Object.fromEntries(Object.entries(next).filter(([, v]) => v)));
  };
  const entries = [...(data?.entries ?? []), ...(older?.entries ?? [])];
  const more = older ? older.more : !!data?.has_more;
  const next = async () => {
    setBusy(true);
    setFailed(undefined);
    try {
      const page = await opsGet<Found>(`/audit?${query}&before=${entries[entries.length - 1]?.seq ?? 0}`);
      setPaged({ query, entries: [...(older?.entries ?? []), ...page.entries], more: page.has_more });
    } catch (e) {
      setFailed(e);
    } finally {
      setBusy(false);
    }
  };
  const searched = !!(q.by || q.action || q.about);
  const kinds = KINDS.filter((k) => whole || k.money);
  return (
    <>
      <h1>Platform audit</h1>
      <p className="hint">
        {whole
          ? "Everything Taskiem's staff did or looked at, and what people changed in their own accounts. Each entry is chained to the one before, and signed outside the database, so a change to one would show."
          : "Your role includes money changes only."}
      </p>
      {whole && <Chain />}
      <form
        className="card"
        role="search"
        onSubmit={(e) => {
          e.preventDefault();
          search(f);
        }}
      >
        <Field label="Who did it" hint="Any part of their email.">
          <input value={f.by} onChange={(e) => set({ by: e.target.value })} maxLength={254} autoComplete="off" />
        </Field>
        <Field label="What was done">
          <select value={f.action} onChange={(e) => set({ action: e.target.value })}>
            {kinds.map((k) => (
              <option key={k.action} value={k.action}>
                {k.label}
              </option>
            ))}
            {!kinds.some((k) => k.action === f.action) && <option value={f.action}>{f.action}</option>}
          </select>
        </Field>
        <Field label="Which business or staff member" hint="A business's name or id, or a staff member's whole email.">
          <input value={f.about} onChange={(e) => set({ about: e.target.value })} maxLength={254} autoComplete="off" />
        </Field>
        <div className="row">
          <button className="primary">Search</button>
          {searched && (
            <button type="button" onClick={() => search({ by: "", action: "", about: "" })}>
              Clear
            </button>
          )}
        </div>
      </form>
      <ErrorBox error={error ?? failed} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && !error && data.businesses.length > 1 && <p className="hint">Found in: {data.businesses.map((b) => b.name).join(", ")}</p>}
      {data && !error && entries.length === 0 && (
        <div className="empty">{q.about && !q.about.includes("@") && !data.businesses.length ? "No business has that name or id." : "Nothing on record matches."}</div>
      )}
      {data && !error && entries.length > 0 && (
        <table aria-label="Entries">
          <thead>
            <tr>
              <th>When</th>
              <th>Who</th>
              <th>What</th>
              <th>Why</th>
              <th>About</th>
            </tr>
          </thead>
          <tbody>
            {entries.map((e) => (
              <Entry key={e.seq} e={e} names={data.businesses} link={can("business.view")} />
            ))}
          </tbody>
        </table>
      )}
      {more && settled && !error && (
        <button style={{ marginTop: 16 }} disabled={busy} onClick={() => void next()}>
          Show older
        </button>
      )}
    </>
  );
}

function Entry({ e, names, link }: { e: AuditEntry; names: { id: string; name: string }[]; link: boolean }) {
  const business = entryBusiness(e);
  const name = names.find((b) => b.id === business)?.name ?? "The business";
  return (
    <tr>
      <td title={`Entry ${e.seq}`}>{fmtTime(e.at)}</td>
      <td>{actorLabel(e.actor_id)}</td>
      <td>{e.action}</td>
      <td style={{ maxWidth: 320, whiteSpace: "normal" }}>{said(e)}</td>
      <td>
        {business && link && (
          <div>
            <Link to={`/ops/tenants/${business}`} style={{ display: "inline-block", padding: "4px 0" }}>{name}</Link>
          </div>
        )}
        {business !== e.target && <code>{e.target}</code>}
        {Object.keys(e.detail ?? {}).length > 0 && (
          <details>
            <summary style={{ padding: "4px 0" }}>Details</summary>
            <Json value={e.detail} />
          </details>
        )}
      </td>
    </tr>
  );
}

/** Whether the record is whole, and a copy of it to check elsewhere. */
function Chain() {
  const { data, error } = useLoad(() => opsGet<{ intact: boolean; first_broken_seq: number | null }>("/audit/verify"), []);
  return (
    <>
      <div className="toolbar">
        {data && <Badge value={data.intact ? "ok" : "failed"} />}
        <span className="hint">{data ? (data.intact ? "Chain intact" : `Broken at entry ${data.first_broken_seq}`) : ""}</span>
        <span className="grow" />
        <a className="button" href="/v1/ops/audit/export">
          Download export
        </a>
      </div>
      <ErrorBox error={error} />
    </>
  );
}
