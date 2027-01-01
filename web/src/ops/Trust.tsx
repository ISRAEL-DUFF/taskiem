// Storefront trust and safety for operators (docs/moderation.md): the
// review queue (first publishes, flagged changes, reports, appeals and
// business checks), visitors' reports, and suspending or restoring a page.
// Every decision asks for the operator's passkey; the owner is told.

import { Fragment, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { formatPrice, type Card } from "../lib/storefront";
import {
  DECISION_HELP,
  REPORT_STATUS,
  appealMessage,
  businessDetail,
  categoryLabel,
  fieldLabel,
  findingsSummary,
  pageStatus,
  reportReason,
  reviewKind,
  reviewStatus,
  smallest,
  type ReviewKind,
} from "../lib/trust";
import { actorLabel } from "../lib/ops";
import { many } from "./business";
import { Hand, Pager, QueueEmpty, QueueWho, WorkCard, useQueue } from "./Queue";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import {
  opsGet,
  withStepUp,
  type OpsForm,
  type OpsReport,
  type OpsStanding,
  type OpsStorefrontReview,
  type OpsStorefrontReviewDetail,
  type OpsVerification,
  type OpsVerified,
} from "./client";
import { AppAction } from "./Apps";

function Tone({ label, tone }: { label: string; tone: string }) {
  return <span className={`badge sf-status ${tone}`}>{label}</span>;
}

function PageBadge({ status }: { status: string }) {
  const s = pageStatus(status);
  return <Tone label={s.label} tone={s.tone} />;
}

/** Tabs filtering a list by status. */
function StatusTabs<T extends string>({ value, options, onChange, label }: { value: T; options: [T, string][]; onChange: (v: T) => void; label: string }) {
  return (
    <div className="tabs" role="group" aria-label={label}>
      {options.map(([v, l]) => (
        <button key={v} className={value === v ? "active" : ""} aria-pressed={value === v} onClick={() => onChange(v)}>
          {l}
        </button>
      ))}
    </div>
  );
}

type ReviewFilter = "pending" | "approved" | "rejected" | "all";

export function StorefrontReviews() {
  const [status, setStatus] = useState<ReviewFilter>("pending");
  const q = useQueue(status);
  const { data, error } = useLoad(() => opsGet<{ reviews: OpsStorefrontReview[]; more: boolean }>(`/storefront-reviews?status=${status}${q.query}`), [status, q.query]);
  return (
    <>
      <h1>Storefront reviews</h1>
      <p className="hint">
        Pages waiting for a person, oldest first: first publishes, flagged changes and catalogue items, pages reported by several people, appeals and business
        checks. Aim to decide within 4 working hours.
      </p>
      <StatusTabs
        label="Show reviews"
        value={status}
        onChange={setStatus}
        options={[
          ["pending", "Waiting"],
          ["approved", "Approved"],
          ["rejected", "Rejected"],
          ["all", "All"],
        ]}
      />
      <QueueWho q={q} />
      <ErrorBox error={error} />
      {data && data.reviews.length === 0 && <QueueEmpty q={q}>{status === "pending" ? "Nothing waits for review." : "No reviews."}</QueueEmpty>}
      {data && data.reviews.length > 0 && (
        <table className="cards" aria-label="Pages to review">
          <thead>
            <tr>
              <th>Kind</th>
              <th>Business</th>
              <th>Page</th>
              <th>Verified</th>
              <th>Agent</th>
              <th>Open reports</th>
              <th>Findings</th>
              <th>Asked</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {data.reviews.map((r) => {
              const s = reviewStatus(r.status);
              return (
                <tr key={r.id}>
                  <td className="primary">
                    <Link to={`/ops/storefront-reviews/${r.id}`}>{reviewKind(r.kind)}</Link>
                  </td>
                  <td data-label="Business">
                    {r.business}
                    <div className="hint">{r.tenant_id}</div>
                  </td>
                  <td data-label="Page">
                    <code>{r.slug}</code> <PageBadge status={r.page_status} />
                  </td>
                  <td data-label="Verified">{r.verified ? "Yes" : "No"}</td>
                  <td data-label="Agent">{r.agent_code ? <code>{r.agent_code}</code> : "—"}</td>
                  <td data-label="Open reports">{r.open_reports}</td>
                  <td data-label="Findings">{findingsSummary(r.findings)}</td>
                  <td data-label="Asked">{fmtTime(r.created_at)}</td>
                  <td data-label="Status">
                    <Tone label={s.label} tone={s.tone} /> <Hand h={r} waits={r.status === "pending"} />
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
      {data && <Pager page={q.page} more={data.more} onPage={q.setPage} />}
    </>
  );
}

const CARD_FIELDS: [keyof Card, string][] = [
  ["name", "Name"],
  ["tagline", "Tagline"],
  ["about", "About"],
  ["area", "Area"],
  ["address", "Address"],
  ["map_query", "Map search"],
  ["phone", "Phone"],
  ["whatsapp", "WhatsApp"],
];

export function StorefrontReview() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => opsGet<OpsStorefrontReviewDetail>(`/storefront-reviews/${id}`), [id]);
  const [note, setNote] = useState("");
  const [rejectPhotos, setRejectPhotos] = useState<Record<string, boolean>>({});
  const [drop, setDrop] = useState<Record<string, boolean>>({});
  const [done, setDone] = useState("");
  const act = useAction();
  if (error) return <ErrorBox error={error} />;
  if (!data) return <div className="empty">Loading…</div>;
  const r = data.review;
  const kind = r.kind as ReviewKind;
  const help = DECISION_HELP[kind];
  const photos = Object.entries(rejectPhotos)
    .filter(([, v]) => v)
    .map(([k]) => k);
  const removed = (data.ratings ?? []).filter((x) => x.review === "pending" && drop[x.id]).map((x) => x.id);
  const decide = (decision: "approve" | "reject") =>
    act.run(async () => {
      const out = await withStepUp<{ status: string }>("ops.storefront.review", `${r.id}/${decision}`, `/storefront-reviews/${r.id}/${decision}`, {
        note: note.trim(),
        reject_photos: photos,
        ...(decision === "approve" && removed.length ? { remove: removed } : {}),
      });
      setDone(out.status === "approved" ? "Approved. The owner is told." : "Rejected. The owner is told, with your note.");
      setNote("");
      setRejectPhotos({});
      setDrop({});
      reload();
    }, "Decision recorded");
  const card: Partial<Card> = data.published?.card ?? data.storefront.draft;
  const business = businessDetail(r.detail);
  const appeal = kind === "appeal" ? appealMessage(r.detail) : null;
  const findings = r.findings ?? [];
  const s = reviewStatus(r.status);
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/storefront-reviews">Storefront reviews</Link>
      </p>
      <h1>
        {reviewKind(r.kind)}: {r.business}
      </h1>
      <div className="toolbar">
        <Tone label={s.label} tone={s.tone} />
        <span className="hint">
          Page <code>{r.slug}</code> <PageBadge status={r.page_status} /> · asked {fmtTime(r.created_at)} by <code>{actorLabel(r.created_by)}</code> · tenant{" "}
          <code>{r.tenant_id}</code>
        </span>
      </div>
      {done && (
        <div className="notice" role="status">
          {done}
        </div>
      )}

      <WorkCard kind="storefront" id={r.id} />

      {business && (
        <div className="card">
          <h2>Business to verify</h2>
          <dl className="kv">
            <dt>Legal name</dt>
            <dd>{business.legal_name}</dd>
            <dt>Address</dt>
            <dd>{business.address}</dd>
            <dt>CAC number</dt>
            <dd>{business.cac_number || "None given"}</dd>
            <dt>Note</dt>
            <dd>{business.note || "—"}</dd>
          </dl>
        </div>
      )}
      {appeal !== null && (
        <div className="card">
          <h2>The owner's appeal</h2>
          <p style={{ whiteSpace: "pre-wrap" }}>{appeal}</p>
          {data.storefront.suspended_reason && <p className="hint">Suspended because: {data.storefront.suspended_reason}</p>}
          {data.storefront.review_note && <p className="hint">Turned down because: {data.storefront.review_note}</p>}
        </div>
      )}

      {r.status === "pending" ? (
        <div className="card">
          <h2>Decision</h2>
          {help && (
            <p className="hint">
              Approve: {help[0]} Reject: {help[1]}
            </p>
          )}
          <Field label="Note to the owner" hint="Needed to reject: the owner is told it on WhatsApp or Telegram.">
            <textarea rows={3} value={note} onChange={(e) => setNote(e.target.value)} maxLength={1000} />
          </Field>
          {photos.length > 0 && <p className="hint">{photos.length === 1 ? "1 photo" : `${photos.length} photos`} will be rejected, whatever you decide.</p>}
          {removed.length > 0 && <p className="hint">Approve removes the {many(removed.length, "rating", "ratings")} you ticked and keeps the others.</p>}
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button className="primary" disabled={act.busy} onClick={() => void decide("approve")}>
              Approve with passkey
            </button>
            <button className="danger" disabled={act.busy || !note.trim()} title={note.trim() ? undefined : "Write a note first"} onClick={() => void decide("reject")}>
              Reject with passkey
            </button>
          </div>
        </div>
      ) : (
        <div className="card">
          <h2>Decision</h2>
          <p>
            {s.label} by <strong>{r.decided_by ? actorLabel(r.decided_by) : "—"}</strong> {fmtTime(r.decided_at)}
            {r.decision_note ? `: ${r.decision_note}` : "."}
          </p>
        </div>
      )}

      <div className="card">
        <h2>What the checks found</h2>
        {r.kind === "first_publish" && r.detail && (
          <p className="hint">
            {r.detail.verified ? "The business is verified." : "The business is not verified, so a first publish waits for a person."}
            {r.detail.model_skipped ? " The model could not be asked: only the word list and prices were checked." : ""}
          </p>
        )}
        {findings.length === 0 ? (
          <p className="hint">Nothing was flagged.</p>
        ) : (
          <table aria-label="Findings">
            <thead>
              <tr>
                <th>Where</th>
                <th>Text</th>
                <th>Verdict</th>
                <th>Category</th>
                <th>Why</th>
                <th>Checker</th>
              </tr>
            </thead>
            <tbody>
              {findings.map((f, i) => (
                <tr key={i}>
                  <td>{fieldLabel(f.field)}</td>
                  <td>{f.text}</td>
                  <td>
                    <Tone label={f.verdict} tone={f.verdict === "blocked" ? "danger" : f.verdict === "flagged" ? "warn" : "ok"} />
                  </td>
                  <td>{categoryLabel(f.category)}</td>
                  <td>{f.reason}</td>
                  <td>{f.checker}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>{data.published ? `The page as published (version ${data.published.version})` : "The page's draft"}</h2>
        <dl className="kv">
          {CARD_FIELDS.map(([k, label]) => {
            const v = card[k];
            return typeof v === "string" && v ? (
              <Fragment key={k}>
                <dt>{label}</dt>
                <dd style={{ whiteSpace: "pre-wrap" }}>{v}</dd>
              </Fragment>
            ) : null;
          })}
          {card.hours?.note && (
            <>
              <dt>Note on the hours</dt>
              <dd>{card.hours.note}</dd>
            </>
          )}
        </dl>
      </div>

      <div className="card">
        <h2>Catalogue</h2>
        {data.items.length === 0 ? (
          <p className="hint">No items.</p>
        ) : (
          <table aria-label="Catalogue items">
            <thead>
              <tr>
                <th>Item</th>
                <th>Category</th>
                <th>Price</th>
                <th>Description</th>
              </tr>
            </thead>
            <tbody>
              {data.items.map((it) => (
                <tr key={it.id}>
                  <td>
                    {it.name}
                    <div className="hint">{it.id}</div>
                  </td>
                  <td>{it.category ?? ""}</td>
                  <td>{it.price_kobo !== undefined && it.price_kobo !== null ? formatPrice(it.price_kobo) : "—"}</td>
                  <td>{it.description ?? ""}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>Photos</h2>
        <p className="hint">The model does not judge photos: look at each. Approving a page approves its photos; tick any to reject.</p>
        {data.photos.length === 0 ? (
          <p className="hint">No photos.</p>
        ) : (
          <ul className="ops-photos">
            {data.photos.map((p, i) => (
              <li key={p.id}>
                <Photo url={smallest(p.urls)} review={r.id} n={i + 1} />
                <Tone label={p.moderation} tone={p.moderation === "approved" ? "ok" : p.moderation === "rejected" ? "danger" : "warn"} />
                {r.status === "pending" && p.moderation !== "rejected" && (
                  <label className="inline">
                    <input type="checkbox" checked={!!rejectPhotos[p.id]} onChange={(e) => setRejectPhotos({ ...rejectPhotos, [p.id]: e.target.checked })} />
                    Reject<span className="sr-only"> photo {i + 1}</span>
                  </label>
                )}
              </li>
            ))}
          </ul>
        )}
      </div>

      {data.ratings && (
        <div className="card">
          <h2>Ratings reported</h2>
          <p className="hint">Hidden while you look. Tick those that break the rules: approve removes them, and shows the others again. Reject removes them all.</p>
          <table aria-label="Ratings reported">
            <thead>
              <tr>
                <th>Reported</th>
                <th>Why</th>
                <th>Stars</th>
                <th>Words</th>
                <th>State</th>
                {r.status === "pending" && <th>Remove</th>}
              </tr>
            </thead>
            <tbody>
              {data.ratings.map((x) => (
                <tr key={x.id}>
                  <td>{fmtTime(x.reported_at)}</td>
                  <td>{x.reason}</td>
                  <td>{x.business_stars ?? "—"}</td>
                  <td>{x.words || "—"}</td>
                  <td>{x.review}</td>
                  {r.status === "pending" && (
                    <td>
                      {x.review === "pending" && (
                        <label className="inline">
                          <input type="checkbox" checked={!!drop[x.id]} onChange={(e) => setDrop({ ...drop, [x.id]: e.target.checked })} />
                          Remove<span className="sr-only"> the rating: {x.words || `${x.business_stars ?? "no"} stars`}</span>
                        </label>
                      )}
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <div className="card">
        <h2>Reports</h2>
        {data.reports.length === 0 ? (
          <p className="hint">No one has reported this page.</p>
        ) : (
          <table aria-label="Reports on this page">
            <thead>
              <tr>
                <th>When</th>
                <th>Reason</th>
                <th>Message</th>
                <th>Contact left</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              {data.reports.map((rep) => (
                <tr key={rep.id}>
                  <td>{fmtTime(rep.created_at)}</td>
                  <td>{reportReason(rep.reason)}</td>
                  <td>{rep.message || "—"}</td>
                  <td>{rep.has_contact ? "Yes" : "No"}</td>
                  <td>{REPORT_STATUS[rep.status] ?? rep.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <p className="hint">
          Act on single reports, or reveal a reporter's contact, under <Link className="inline-link" to="/ops/reports">Reports</Link>.
        </p>
      </div>

      <div className="card">
        <h2>Verification</h2>
        <dl className="kv">
          <dt>Phone</dt>
          <dd>{data.verification.phone ? "Verified" : "Not verified"}</dd>
          <dt>Business</dt>
          <dd>{data.verification.business ? "Verified" : "Not verified"}</dd>
          <dt>Field agent</dt>
          <dd>{data.verification.agent_onboarded ? `Onboarded${r.agent_code ? ` by ${r.agent_code}` : ""}` : "No"}</dd>
        </dl>
        {data.verification.business && <RemoveVerification tenant={r.tenant_id} business={r.business} onDone={reload} />}
      </div>

      <PageAction tenant={r.tenant_id} business={r.business} status={data.storefront.status} onDone={reload} />
    </>
  );
}

/** A photo's thumbnail, through the review's image proxy (the console's
 * Content-Security-Policy allows images from its own origin only); a link
 * opens the original too. */
function Photo({ url, review, n }: { url?: string; review: string; n: number }) {
  const [failed, setFailed] = useState(false);
  if (!url) return <span className="hint">No URL</span>;
  const src = `/v1/ops/storefront-reviews/${encodeURIComponent(review)}/image?src=${encodeURIComponent(url)}`;
  return (
    <a href={url} target="_blank" rel="noreferrer">
      {failed ? `Open photo ${n}` : <img src={src} alt={`Photo ${n}`} width={120} height={120} loading="lazy" onError={() => setFailed(true)} />}
    </a>
  );
}

/** Suspends a live page, or restores a suspended one, by hand. */
export function PageAction({ tenant, business, status, onDone }: { tenant: string; business: string; status?: string; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const [done, setDone] = useState("");
  const act = useAction();
  const suspended = status === "suspended";
  const action = suspended ? "restore" : "suspend";
  const run = () => {
    // Asked first: a "no" does nothing, and says nothing was done.
    if (!suspended && !confirm(`Suspend ${business}'s page? Customers see "This page is unavailable" until it is restored.`)) return;
    return act.run(async () => {
      await withStepUp(`ops.storefront.${action}`, tenant, `/storefronts/${tenant}/${action}`, { reason: reason.trim() });
      setReason("");
      setDone(suspended ? "Restored. The owner is told." : "Suspended. The owner is told, with your reason.");
      onDone();
    }, "Page updated");
  };
  return (
    <div className="card">
      <h2>{suspended ? "Restore the page" : "Suspend the page"}</h2>
      <p className="hint">
        {suspended
          ? "Puts the page back on the web and dismisses its open reports. A review waiting on the suspension is approved with it."
          : "Hides the page on every address and stops its forms. Only a live page can be suspended."}
      </p>
      {done && (
        <div className="notice" role="status">
          {done}
        </div>
      )}
      <Field label={suspended ? "Reason (optional, for the audit)" : "Reason (the owner is told)"}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button className={suspended ? "" : "danger"} disabled={act.busy || (!suspended && !reason.trim())} onClick={() => void run()}>
        {suspended ? "Restore with passkey" : "Suspend with passkey"}
      </button>
    </div>
  );
}

type ReportFilter = "open" | "dismissed" | "actioned" | "all";

export function Reports() {
  const [status, setStatus] = useState<ReportFilter>("open");
  const q = useQueue(status);
  const { data, error, reload } = useLoad(() => opsGet<{ reports: OpsReport[]; more: boolean }>(`/reports?status=${status}${q.query}`), [status, q.query]);
  const [work, setWork] = useState<string | null>(null);
  const [contacts, setContacts] = useState<Record<string, string>>({});
  // What a Discover decision did: said above the list, which is read again (its reports leave the open ones).
  const [decided, setDecided] = useState("");
  const [open, setOpen] = useState<string | null>(null);
  const act = useAction();
  const run = (rep: OpsReport, action: "dismiss" | "action" | "contact") =>
    act.run(async () => {
      const out = await withStepUp<{ contact?: string }>(`ops.report.${action}`, rep.id, `/reports/${rep.id}/${action}`, {});
      if (action === "contact") setContacts({ ...contacts, [rep.id]: out.contact ?? "" });
      else reload();
    }, "Report updated");
  return (
    <>
      <h1>Reports</h1>
      <p className="hint">
        Visitors' reports from every page's and hosted form's footer. Three different people's open reports in 30 days suspend a page pending review. Reveal a
        reporter's contact only to ask them more: it is audited, and shown once. A report on a Discover listing is decided with Remove or Restore; a form is
        never stopped by itself. What people report from a chat with a business is under{" "}
        <Link className="inline-link" to="/ops/people/reports?kind=business">
          Reports from chats
        </Link>
        .
      </p>
      <FindForm />
      <StatusTabs
        label="Show reports"
        value={status}
        onChange={setStatus}
        options={[
          ["open", "Open"],
          ["dismissed", "Dismissed"],
          ["actioned", "Acted on"],
          ["all", "All"],
        ]}
      />
      <QueueWho q={q} />
      {decided && (
        <div className="notice" role="status" data-testid="ops-reports-decided">
          {decided}
        </div>
      )}
      <ErrorBox error={error ?? act.error} />
      {data && data.reports.length === 0 && <QueueEmpty q={q}>{status === "open" ? "No open reports." : "No reports."}</QueueEmpty>}
      {data && data.reports.length > 0 && (
        <table className="cards" aria-label="Reports">
          <thead>
            <tr>
              <th>Business</th>
              <th>Reason</th>
              <th>Message</th>
              <th>Reporters on site</th>
              <th>When</th>
              <th>Status</th>
              <th>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {data.reports.map((rep) => (
              <Fragment key={rep.id}>
                <tr data-testid="ops-report">
                  <td className="primary">
                    {rep.business}
                    <div className="hint">
                      {rep.kind === "form" ? "Hosted form" : rep.kind === "discover" ? "Discover listing" : rep.kind === "app" ? "App" : "Page"}
                      {rep.slug && (
                        <>
                          {" "}
                          <code>{rep.slug}</code>
                        </>
                      )}
                      {rep.form_title && ` “${rep.form_title}”`}
                      {rep.site_status === "suspended" && ", stopped now"}
                      {rep.agent_code && (
                        <>
                          , agent <code>{rep.agent_code}</code>
                        </>
                      )}
                    </div>
                    {rep.chat_reports > 0 && (
                      <div className="hint">
                        <Link className="inline-link" to="/ops/people/reports?kind=business">
                          {many(rep.chat_reports, "open report", "open reports")} from chats too
                        </Link>
                      </div>
                    )}
                  </td>
                  <td data-label="Reason">{reportReason(rep.reason)}</td>
                  <td data-label="Message" style={{ whiteSpace: "pre-wrap" }}>{rep.message || "—"}</td>
                  <td data-label="Reporters on site">{rep.reporters_on_site}</td>
                  <td data-label="When">{fmtTime(rep.created_at)}</td>
                  <td data-label="Status">
                    {REPORT_STATUS[rep.status] ?? rep.status}
                    {rep.handled_by && <div className="hint">by {actorLabel(rep.handled_by)}</div>} <Hand h={rep} waits={rep.status === "open"} />
                  </td>
                  <td className="wide ops-stack">
                    {/* A Discover report is decided with Remove or Restore (its own buttons answer 409). */}
                    {rep.status === "open" && rep.kind !== "discover" && (
                      <>
                        <button disabled={act.busy} onClick={() => void run(rep, "dismiss")}>
                          Dismiss
                        </button>{" "}
                        <button disabled={act.busy} onClick={() => void run(rep, "action")}>
                          Mark acted on
                        </button>{" "}
                      </>
                    )}
                    {rep.has_contact &&
                      (contacts[rep.id] !== undefined ? (
                        <span>
                          Contact: <strong>{contacts[rep.id]}</strong>
                        </span>
                      ) : (
                        <button disabled={act.busy} onClick={() => void run(rep, "contact")}>
                          Reveal contact
                        </button>
                      ))}{" "}
                    <button aria-expanded={open === rep.id} onClick={() => setOpen(open === rep.id ? null : rep.id)}>
                      {rep.kind === "discover" ? (
                        <>
                          Remove or restore<span className="sr-only"> {rep.business}'s listing in Discover</span>
                        </>
                      ) : rep.kind === "app" ? (
                        <>
                          Stop or start<span className="sr-only"> {rep.business}'s app</span>
                        </>
                      ) : rep.kind === "form" ? (
                        <>
                          Stop or restore<span className="sr-only"> {rep.business}'s form</span>
                        </>
                      ) : (
                        <>
                          Suspend or restore<span className="sr-only"> {rep.business}'s page</span>
                        </>
                      )}
                    </button>{" "}
                    <button aria-expanded={work === rep.id} onClick={() => setWork(work === rep.id ? null : rep.id)}>
                      Who has it, and notes
                    </button>
                  </td>
                </tr>
                {work === rep.id && (
                  <tr>
                    <td className="wide" colSpan={7}>
                      <WorkCard kind="page" id={rep.id} onChange={reload} />
                    </td>
                  </tr>
                )}
                {open === rep.id && (
                  <tr>
                    <td className="wide" colSpan={7}>
                      {rep.kind === "discover" ? (
                        <DiscoverAction tenant={rep.tenant_id} business={rep.business} onDone={(words) => (setDecided(words), setOpen(null), reload())} />
                      ) : rep.kind === "app" ? (
                        <AppAction tenant={rep.tenant_id} business={rep.business} />
                      ) : rep.kind === "form" ? (
                        <FormsFound q={rep.site_id} onDone={reload} />
                      ) : (
                        <SuspendRestore tenant={rep.tenant_id} business={rep.business} status={rep.site_status} onDone={reload} />
                      )}
                    </td>
                  </tr>
                )}
              </Fragment>
            ))}
          </tbody>
        </table>
      )}
      {data && <Pager page={q.page} more={data.more} onPage={q.setPage} />}
    </>
  );
}

/** Suspend or restore a reported page, from its report's row. */
function SuspendRestore({ tenant, business, status, onDone }: { tenant: string; business: string; status: string | null; onDone: () => void }) {
  return <PageAction tenant={tenant} business={business} status={status ?? undefined} onDone={onDone} />;
}

/** A hosted form's state, in staff's words. */
function formState(status: string): [string, string] {
  switch (status) {
    case "live":
      return ["Open", "ok"];
    case "suspended":
      return ["Stopped by Taskiem", "danger"];
    case "paused":
      return ["Paused by the business", "warn"];
    default:
      return ["Closed", ""];
  }
}

/** Stops a hosted form, or puts a stopped one back. */
function FormAction({ form, onDone }: { form: OpsForm; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const [done, setDone] = useState("");
  const act = useAction();
  const stopped = form.status === "suspended";
  const name = form.title || form.public_id;
  const [state, tone] = formState(form.status);
  const run = () => {
    if (!stopped && !confirm(`Stop “${name}”? Its address says the page is not found and it takes no answers until it is restored.`)) return;
    return act.run(
      async () => {
        const action = stopped ? "restore" : "suspend";
        const out = await withStepUp<{ status: string }>(`ops.form.${action}`, form.id, `/forms/${form.id}/${action}`, { reason: reason.trim() });
        setReason("");
        setDone(
          stopped
            ? `“${name}” is back (${formState(out.status)[0].toLowerCase()}), and its open reports are dismissed. The owner is told.`
            : `“${name}” is stopped, and its open reports are acted on. The owner is told, with your reason.`,
        );
        onDone();
      },
      stopped ? "Form restored" : "Form stopped",
    );
  };
  return (
    <div className="card" data-testid="ops-form">
      <h3>
        {name} <Tone label={state} tone={tone} />
      </h3>
      <p className="hint">
        {form.business} · <code>{form.url || form.public_id}</code>
        {form.environment !== "prod" && ` · ${form.environment}`}
        {form.reporters > 0 && ` · reported by ${form.reporters === 1 ? "1 person" : `${form.reporters} people`}`}
      </p>
      {stopped && (
        <p>
          Stopped {fmtTime(form.suspended_at)}: {form.suspended_reason}
        </p>
      )}
      {done && (
        <div className="notice" role="status">
          {done}
        </div>
      )}
      <Field label={stopped ? "Reason (optional, for the audit)" : "Reason (the owner is told)"}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button className={stopped ? "" : "danger"} disabled={act.busy || (!stopped && !reason.trim())} onClick={() => void run()}>
        {stopped ? "Restore form with passkey" : "Stop form with passkey"}
      </button>
    </div>
  );
}

/** The forms q finds: a business's (its id), or one (its address or id). */
export function FormsFound({ q, onDone }: { q: string; onDone?: () => void }) {
  const { data, error, reload } = useLoad(() => opsGet<{ forms: OpsForm[] }>(`/forms?q=${encodeURIComponent(q)}`), [q]);
  if (error) return <ErrorBox error={error} />;
  if (!data) return <div className="empty">Loading…</div>;
  if (data.forms.length === 0) return <p className="hint">No public form.</p>;
  return (
    <>
      {data.forms.map((f) => (
        <FormAction key={f.id} form={f} onDone={() => (reload(), onDone?.())} />
      ))}
    </>
  );
}

/** Finds a form someone wrote to Taskiem about, by its address. */
function FindForm() {
  const [text, setText] = useState("");
  const [q, setQ] = useState("");
  return (
    <div className="card">
      <h2>Find a form</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          setQ(text.trim());
        }}
      >
        <Field label="The form's web address" hint="For a form someone told you about without reporting it on the page.">
          <input value={text} onChange={(e) => setText(e.target.value)} placeholder="https://…/f/abc123def456" maxLength={300} />
        </Field>
        <button disabled={!text.trim()}>Find form</button>
      </form>
      {q && (
        <div style={{ marginTop: 16 }}>
          <FormsFound q={q} />
        </div>
      )}
    </div>
  );
}

/** Takes a business's Verified badge away. */
export function RemoveVerification({ tenant, business, onDone }: { tenant: string; business: string; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const act = useAction();
  const run = () => {
    if (!confirm(`Take the Verified badge away from ${business}?`)) return;
    return act.run(async () => {
      await withStepUp("ops.verification.remove", tenant, `/tenants/${tenant}/verification/remove`, { reason: reason.trim() });
      setReason("");
      onDone();
    }, "Badge removed. The owner is told, with your reason.");
  };
  return (
    <div data-testid="ops-unverify">
      <h3>Take the badge away</h3>
      <p className="hint">
        The page stays up without the badge. Customers no longer pay when they order, ticket and class forms are turned off, and the page takes up to 50 orders
        a day. The business can ask to be checked again.
      </p>
      <Field label="Reason (the owner is told)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button className="danger" disabled={act.busy || !reason.trim()} onClick={() => void run()}>
        Take the badge away with passkey
      </button>
    </div>
  );
}

const LEVELS: Record<string, string> = { phone: "Phone", business: "Business checked by Taskiem", agent_onboarded: "Visited by a field agent" };

/** A business's verification on its page: what it has, what was taken
 * away and why, and taking the badge away. */
export function VerificationCard({ tenant, business, v, onDone }: { tenant: string; business: string; v: OpsVerification; onDone: () => void }) {
  const line = (x: OpsVerified) => `${LEVELS[x.level] ?? x.level}, ${fmtTime(x.at)}, by ${actorLabel(x.by)}`;
  return (
    <div className="card" style={{ marginTop: 20 }}>
      <h2>
        Verification <Tone label={v.business ? "Verified badge" : "No badge"} tone={v.business ? "ok" : ""} />
      </h2>
      {v.given.length + v.removed.length === 0 && <p className="hint">Nothing on record{v.phone ? " but a linked chat account, which proves a phone" : ""}.</p>}
      <ul>
        {v.given.map((x, i) => (
          <li key={`g${i}`}>{line(x)}</li>
        ))}
        {v.removed.map((x, i) => (
          <li key={`r${i}`}>
            <s>{line(x)}</s>
            <div>
              Taken away {fmtTime(x.removed_at)} by {actorLabel(x.removed_by ?? "")}: {x.reason}
            </div>
          </li>
        ))}
      </ul>
      {v.business && <RemoveVerification tenant={tenant} business={business} onDone={onDone} />}
    </div>
  );
}
/** Take a business's listing out of Discover, or put it back
 * (taskiem-for-everyone §10): a passkey step-up; removing needs a reason,
 * which the owners are told. Its open reports are acted on, or dismissed. */
/** Why customers do not find a business in Discover, in staff's words. */
export function standingWords(s: OpsStanding): string {
  switch (s.why) {
    case undefined:
      return s.reporters ? `Customers find it. ${many(s.reporters, "person has", "people have")} reported it.` : "Customers find it.";
    case "removed":
      return `Taken out by ${actorLabel(s.removed_by ?? "")}${s.removed_at ? ` ${fmtTime(s.removed_at)}` : ""}: ${s.removed_note ?? ""}`;
    case "reported":
      return `Hidden by itself: ${many(s.reporters, "person", "people")} reported it, one as a scam. Restore it, or remove it.`;
    case "suspended":
      return "Hidden while its page is suspended. Restore the page to bring it back.";
    case "off":
      return "The business turned its listing off.";
    case "default":
      return "Not listed yet: the business has no published page and is not findable in Explore.";
    case "workspace":
      return "Never listed: it is a workspace, not a business.";
    case "inactive":
      return "Not listed while the business is suspended or closed.";
    default:
      return "It is being listed: customers find it within a few minutes.";
  }
}

/** A business's Discover listing on its page: shown or why not, and taking it out or putting it back. */
export function DiscoverListing({ tenant, business }: { tenant: string; business: string }) {
  const { data, error, reload } = useLoad(() => opsGet<OpsStanding>(`/discover/${tenant}`), [tenant]);
  const [open, setOpen] = useState(false);
  if (!data) return error ? <ErrorBox error={error} /> : null;
  return (
    <section className="card" aria-label="Discover" data-testid="ops-discover">
      <h2>Discover</h2>
      <p>{standingWords(data)}</p>
      {data.why !== "workspace" && (
        <p>
          <button aria-expanded={open} onClick={() => setOpen(!open)}>
            Remove or restore
          </button>
        </p>
      )}
      {open && <DiscoverAction tenant={tenant} business={business} onDone={reload} />}
    </section>
  );
}

export function DiscoverAction({ tenant, business, onDone }: { tenant: string; business: string; onDone: (words: string) => void }) {
  const [reason, setReason] = useState("");
  const [done, setDone] = useState("");
  const act = useAction();
  const run = (action: "remove" | "restore") => {
    // Asked first: a "no" does nothing, and says nothing was done.
    if (action === "remove" && !confirm(`Take ${business} out of Discover? Customers no longer find it there until it is put back.`)) return;
    return act.run(
      async () => {
        await withStepUp(`ops.discover.${action}`, tenant, `/discover/${tenant}/${action}`, { reason: reason.trim() });
        setReason("");
        const words =
          action === "remove"
            ? `${business} is taken out of Discover, and its open reports are acted on. The owners are told, with your reason.`
            : `${business}: its open reports are dismissed. If it had been taken out, it is back in Discover and the owners are told.`;
        setDone(words);
        onDone(words);
      },
      action === "remove" ? "Listing removed" : "Listing restored",
    );
  };
  return (
    <div className="card" data-testid="ops-discover-action">
      <h2>Discover listing</h2>
      <p className="hint">Removing hides the listing from Discover whatever the business chooses, until it is restored. Its chat link and page are not touched.</p>
      {done && (
        <div className="notice" role="status">
          {done}
        </div>
      )}
      <Field label="Reason (the owner is told when it is removed)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button className="danger" disabled={act.busy || !reason.trim()} onClick={() => void run("remove")}>
          Remove from Discover with passkey
        </button>
        <button disabled={act.busy} onClick={() => void run("restore")}>
          Restore with passkey
        </button>
      </div>
    </div>
  );
}
