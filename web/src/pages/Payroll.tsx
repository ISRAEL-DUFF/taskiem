// Payroll in Taskiem, on Payrolla (P4a): Payrolla works out, approves and
// pays the payroll; Taskiem shows it here, read from Payrolla. The runs,
// one run's people and whether their pay arrived, and who each staff
// member is in Payrolla. Nothing here pays anyone or approves a payroll.

import { useState } from "react";
import { ThisMonthPanel } from "./PayrollRun";
import { Link } from "react-router-dom";
import { ApiError, get, put } from "../api";
import { useAuth } from "../auth";
import { RowTable } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import {
  EmptyState,
  ErrorBox,
  Item,
  Items,
  Modal,
  PageHeader,
  Row,
  Skeleton,
  fmtTime,
  useAction,
  useLoad,
} from "../ui";
import { dateLabel, naira } from "../lib/invoices";
import {
  choosable,
  employeeSub,
  frequencyWords,
  linkedCounts,
  payrollaLinkBody,
  peopleCount,
  periodLabel,
  runStatus,
  suggestionWords,
  type PayrollList,
  type PayrollRun,
  type PayrollStaffMember,
  type PayrollStaffView,
  type PayrollTone,
  type StaffPayrolla,
} from "../lib/payroll";

function Pill({
  label,
  tone,
  testid,
}: {
  label: string;
  tone: PayrollTone;
  testid?: string;
}) {
  return (
    <span className={`badge sf-status ${tone}`} data-testid={testid}>
      {label}
    </span>
  );
}

/** Not connected: payroll is worked out and paid in Payrolla. One that
 * ended says so, with Reconnect Payrolla for the owner. */
function NotConnected({ ended, owner }: { ended?: boolean; owner?: boolean }) {
  if (ended)
    return (
      <div className="warning" role="note" data-testid="payroll-ended">
        {owner ? (
          <>
            <p style={{ marginTop: 0 }}>Payrolla is no longer connected.</p>
            <Link className="button" to="/payroll/settings" data-testid="payroll-reconnect-link">
              Reconnect Payrolla
            </Link>
          </>
        ) : (
          <p style={{ margin: 0 }}>Payroll isn't connected right now. The owner has been told.</p>
        )}
      </div>
    );
  return (
    <div className="warning" role="note" data-testid="payroll-not-connected">
      <p style={{ marginTop: 0 }}>
        Your payroll is worked out, approved and paid in Payrolla. Connect your
        business's Payrolla here to see each payroll, who was paid and who was
        not, without leaving Taskiem.
      </p>
      {owner === false ? (
        <p style={{ marginBottom: 0 }} data-testid="payroll-ask-owner">
          Ask the owner to connect Payrolla.
        </p>
      ) : (
        <Link className="button" to="/payroll/settings" data-testid="payroll-connect">
          Connect Payrolla
        </Link>
      )}
    </div>
  );
}

/** The latest run on pine: the money page's figure. */
function RunHero({
  run,
  label,
  testid,
}: {
  run: PayrollRun;
  label: string;
  testid: string;
}) {
  const st = runStatus(run.status);
  return (
    <section className="hero" aria-label={label} data-testid={testid}>
      <div className="hero-top">
        <span className="hero-label">{label}</span>
        <span className="hero-tag" data-testid="payroll-hero-status">
          {st.label}
        </span>
      </div>
      <div className="hero-amount">{naira(run.total_net_kobo)}</div>
      <p className="hero-sub">
        {periodLabel(run)} · {peopleCount(run.employee_count)}
      </p>
      <dl className="hero-foot">
        <div>
          <dt>Pay day</dt>
          <dd className="hero-foot-words">
            {dateLabel(run.pay_date) || "Not set"}
          </dd>
        </div>
        <div>
          <dt>Before deductions</dt>
          <dd className="hero-foot-words">{naira(run.total_gross_kobo)}</dd>
        </div>
      </dl>
    </section>
  );
}

/** /payroll: the company in Payrolla and its payrolls, newest first. */
export function PayrollPage() {
  const { can } = useAuth();
  const list = useLoad(() => get<PayrollList>("/v1/payroll"), []);
  const [more, setMore] = useState<{ runs: PayrollRun[]; next?: string }>();
  const load = useAction();
  const d = list.data;
  const runs = [...(d?.runs ?? []), ...(more?.runs ?? [])];
  const next = more ? more.next : d?.next_cursor;
  const showMore = () =>
    void load.run(async () => {
      if (!next) return;
      const r = await get<PayrollList>(
        `/v1/payroll?cursor=${encodeURIComponent(next)}`,
      );
      setMore({
        runs: [...(more?.runs ?? []), ...r.runs],
        next: r.next_cursor,
      });
    }, false);
  // The latest one that was not cancelled.
  const latest = runs.find((r) => r.status !== "CANCELLED");
  const freq = frequencyWords(d?.company?.pay_frequency);
  const wide = useMediaQuery(COLUMNS_FROM);
  const month = d?.this_month && <ThisMonthPanel month={d.this_month} mayPrepare={!!d.may_prepare} />;
  const latestRun = (
    <>
      {latest && (
        <RunHero
          run={latest}
          label={
            latest.status === "COMPLETED" ? "Last paid" : "Latest payroll"
          }
          testid="payroll-hero"
        />
      )}
      {latest && (
        <div className="toolbar">
          <Link
            className="button primary"
            to={`/payroll/runs/${encodeURIComponent(latest.run_id)}`}
            data-testid="payroll-latest"
          >
            See who is paid
            <span className="sr-only"> in {periodLabel(latest)}</span>
          </Link>
        </div>
      )}
    </>
  );
  const eachRun = (
    <>
      {runs.length === 0 && (
        <EmptyState icon="money">
          No payroll in Payrolla yet. When one is worked out there, it shows
          here.
        </EmptyState>
      )}
      {runs.length > 0 && (
        <section className="card" aria-labelledby="payroll-runs-h">
          <h2 id="payroll-runs-h">Each payroll</h2>
          {wide ? (
            <RunsTable runs={runs} />
          ) : (
            <Items label="Payrolls">
              {runs.map((r) => {
                const st = runStatus(r.status);
                return (
                  <Item
                    key={r.run_id}
                    to={`/payroll/runs/${encodeURIComponent(r.run_id)}`}
                    icon="money"
                    tone={st.tone === "ok" ? undefined : st.tone}
                    title={periodLabel(r) || "Payroll"}
                    side={naira(r.total_net_kobo)}
                    sub={`${peopleCount(r.employee_count)}${r.pay_date ? ` · pay day ${dateLabel(r.pay_date)}` : ""}`}
                    sideSub={<Pill label={st.label} tone={st.tone} />}
                    testid="payroll-run"
                  />
                );
              })}
            </Items>
          )}
          {next && (
            <div className="more-rows">
              <button
                type="button"
                className="small"
                disabled={load.busy}
                onClick={showMore}
                data-testid="payroll-more"
              >
                {load.busy ? "Loading…" : "Show more"}
              </button>
            </div>
          )}
          <ErrorBox error={load.error} />
        </section>
      )}
    </>
  );
  const links = (
    <Items label="Staff in Payrolla">
      {(can("payroll.read") || can("payroll.prepare")) && (
        <Item to="/payroll/team" icon="members" title="Team" sub="Everyone in Payrolla, their pay and their account" testid="payroll-team-link" />
      )}
      <Item to="/payroll/account-changes" icon="billing" title="Account changes" sub="New salary accounts waiting for an approver" testid="payroll-changes-link" />
      <Item to="/payroll/me" icon="billing" title="My pay" sub="Your own salary account" testid="payroll-me-link" />
      {can("payroll.read") && (
        <Item
          to="/payroll/staff"
          icon="members"
          title="Staff in Payrolla"
          sub="Who each of your staff is in Payrolla"
          testid="payroll-staff-link"
        />
      )}
      <Item
        to="/payroll/schedules"
        icon="reports"
        title="Tax and pension"
        sub="PAYE, pension, NHF and NHIS to pay for each payroll"
        testid="payroll-schedules-link"
      />
      <Item
        to="/payroll/settings"
        icon="settings"
        title="Payroll settings"
        sub="How your payroll is set up, and who can approve"
        testid="payroll-settings-link"
      />
    </Items>
  );
  return (
    <>
      <p className="crumbs">
        <Link to="/money" aria-label="Back to Money">
          Money
        </Link>
      </p>
      <PageHeader
        title="Payroll"
        description="Your payroll as Payrolla has it. Payrolla works out, approves and pays it; Taskiem shows you each one and who was paid."
      />
      <ErrorBox error={list.error} />
      {!d && !list.error && <Skeleton rows={4} label="Loading the payroll…" />}
      {d && !d.connected && <NotConnected ended={d.ended} owner={d.is_owner} />}
      {d && d.connected && (
        <>
          {d.auth === "key" && d.is_owner && (
            <div className="notice" data-testid="payroll-key-reconnect">
              <p style={{ marginTop: 0 }}>Connect again in one step so you can run payroll here.</p>
              <Link className="button" to="/payroll/settings">
                Reconnect Payrolla
              </Link>
            </div>
          )}
          <p className="payroll-company" data-testid="payroll-company">
            <strong>{d.company?.name || "Your company"}</strong>
            {freq && <span className="sub"> · {freq}</span>}
            {d.test && (
              <>
                {" "}
                <Pill label="Test" tone="info" testid="payroll-test" />
              </>
            )}
          </p>
          {wide ? (
            <div className="money-desk">
              <div>
                {latestRun}
                {eachRun}
              </div>
              <div className="money-side">
                {month}
                {links}
              </div>
            </div>
          ) : (
            <>
              {month}
              {latestRun}
              {eachRun}
              {links}
            </>
          )}
        </>
      )}
    </>
  );
}

/** The payrolls as a table on a computer: each opens its own page. */
function RunsTable({ runs }: { runs: PayrollRun[] }) {
  return (
    <RowTable
      caption="Payrolls"
      first="Payroll"
      cols={[{ label: "People", num: true, under: 560 }, { label: "Pay day", under: 560 }, { label: "Status" }, { label: "Net pay", num: true }]}
      rows={runs.map((r) => {
        const st = runStatus(r.status);
        return {
          id: r.run_id,
          to: `/payroll/runs/${encodeURIComponent(r.run_id)}`,
          title: periodLabel(r) || "Payroll",
          sub: (
            <span className="then-560">
              {r.employee_count} people · {r.pay_date ? `pay day ${dateLabel(r.pay_date)}` : "no pay day"}
            </span>
          ),
          testid: "payroll-run",
          cells: [r.employee_count, dateLabel(r.pay_date) || "Not set", <Pill label={st.label} tone={st.tone} />, naira(r.total_net_kobo)],
        };
      })}
    />
  );
}

/** /payroll/staff: who each staff member is in Payrolla; an owner
 * confirms a likely match, chooses one, or unlinks. */
export function PayrollStaffPage() {
  const view = useLoad(() => get<PayrollStaffView>("/v1/payroll/staff"), []);
  const { me } = useAuth();
  const owner = !!me?.roles.includes("owner");
  const act = useAction();
  const [choosing, setChoosing] = useState<PayrollStaffMember>();
  const d = view.data;
  const notConnected =
    view.error instanceof ApiError && view.error.body.code === "not_connected";
  const link = (m: PayrollStaffMember, employee: string | null, done: string) =>
    act.run(async () => {
      await put<{ payrolla: StaffPayrolla | null }>(
        `/v1/staff/${encodeURIComponent(m.user_id)}/payrolla`,
        payrollaLinkBody(employee),
      );
      setChoosing(undefined);
      view.reload();
    }, done);
  return (
    <>
      <p className="crumbs">
        <Link to="/payroll" aria-label="Back to Payroll">
          Payroll
        </Link>
      </p>
      <PageHeader
        title="Staff in Payrolla"
        description="Say who each of your staff is in Payrolla. Their payroll then shows their name here, and Payrolla's messages about their pay reach them on chat."
      />
      {notConnected ? <NotConnected owner={owner} /> : <ErrorBox error={view.error} />}
      {!d && !view.error && <Skeleton rows={4} label="Loading your staff…" />}
      {d && !owner && (
        <p className="hint">Only an owner says who someone is in Payrolla.</p>
      )}
      {d && (
        <p className="hint" data-testid="payroll-staff-counts">
          {linkedCounts(d)}
        </p>
      )}
      <ErrorBox error={act.error} />
      {d && d.staff.length === 0 && (
        <EmptyState icon="members">
          No staff yet. Add them under Staff, then link them here.
        </EmptyState>
      )}
      {d && d.staff.length > 0 && (
        <Items label="Staff" two>
          {d.staff.map((m) => (
            <Row
              key={m.user_id}
              letter={m.name || "?"}
              tone={m.payrolla ? undefined : m.suggested ? "warn" : "muted"}
              title={m.name || "Someone"}
              testid="payroll-staff"
              sub={
                <span className="sub">
                  {m.payrolla ? (
                    <>
                      <span
                        className="block"
                        data-testid="payroll-staff-linked"
                      >
                        In Payrolla: {m.payrolla.name || "linked"}
                      </span>
                      {m.payrolla.linked_at && (
                        <span className="block">
                          Linked {fmtTime(m.payrolla.linked_at)}
                          {m.payrolla.linked_by_name
                            ? ` by ${m.payrolla.linked_by_name}`
                            : ""}
                        </span>
                      )}
                    </>
                  ) : m.suggested ? (
                    <span
                      className="block"
                      data-testid="payroll-staff-suggested"
                    >
                      {suggestionWords(m.suggested)}
                    </span>
                  ) : (
                    <span className="block">
                      Not linked to anyone in Payrolla
                    </span>
                  )}
                </span>
              }
            >
              {owner &&
                !m.payrolla &&
                m.suggested &&
                ((s) => (
                  <button
                    type="button"
                    className="small primary"
                    disabled={act.busy}
                    onClick={() => void link(m, s.employee_id, "Linked")}
                    data-testid="payroll-staff-confirm"
                  >
                    Confirm
                    <span className="sr-only">
                      {" "}
                      {m.name} is {s.name}
                    </span>
                  </button>
                ))(m.suggested)}
              {owner && (
                <button
                  type="button"
                  className="small"
                  disabled={act.busy}
                  onClick={() => setChoosing(m)}
                  data-testid="payroll-staff-choose"
                >
                  {m.payrolla ? "Change" : "Choose"}
                  <span className="sr-only"> who {m.name} is in Payrolla</span>
                </button>
              )}
              {owner && m.payrolla && (
                <button
                  type="button"
                  className="small danger"
                  disabled={act.busy}
                  onClick={() =>
                    confirm(
                      `Unlink ${m.name} from ${m.payrolla?.name || "Payrolla"}?`,
                    ) && void link(m, null, "Unlinked")
                  }
                  data-testid="payroll-staff-unlink"
                >
                  Unlink<span className="sr-only"> {m.name}</span>
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
      {choosing && d && (
        <ChooseEmployee
          member={choosing}
          view={d}
          busy={act.busy}
          onClose={() => setChoosing(undefined)}
          onPick={(id) => void link(choosing, id, "Linked")}
        />
      )}
    </>
  );
}

function ChooseEmployee({
  member,
  view,
  busy,
  onClose,
  onPick,
}: {
  member: PayrollStaffMember;
  view: PayrollStaffView;
  busy: boolean;
  onClose: () => void;
  onPick: (id: string) => void;
}) {
  const options = choosable(view.employees, member.user_id);
  const current = member.payrolla?.employee_id ?? "";
  const [picked, setPicked] = useState(
    current || member.suggested?.employee_id || "",
  );
  return (
    <Modal title={`Who ${member.name} is in Payrolla`} onClose={onClose}>
      <p className="hint">
        Choose them from your Payrolla employees. Those already linked to
        someone else are not shown.
      </p>
      {options.length === 0 && (
        <EmptyState icon="members">
          Everyone in Payrolla is linked to someone already.
        </EmptyState>
      )}
      {options.length > 0 && (
        <fieldset className="field">
          <legend>Payrolla employees</legend>
          <ul className="batch-picks" aria-label="Payrolla employees">
            {options.map((e) => (
              <li key={e.id}>
                <label className="batch-pick">
                  <input
                    type="radio"
                    name="payrolla-employee"
                    value={e.id}
                    checked={picked === e.id}
                    onChange={() => setPicked(e.id)}
                    data-testid="pick-employee"
                  />{" "}
                  <span>
                    {e.name}
                    {employeeSub(e) && (
                      <span className="block sub">{employeeSub(e)}</span>
                    )}
                  </span>
                </label>
              </li>
            ))}
          </ul>
        </fieldset>
      )}
      <div className="toolbar">
        <button
          type="button"
          className="primary"
          disabled={busy || !picked || picked === current}
          onClick={() => onPick(picked)}
          data-testid="payroll-staff-save"
        >
          Link {member.name}
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** The In Payrolla card on a staff member's page. */
export function InPayrollaCard({
  payrolla,
}: {
  payrolla: StaffPayrolla | null | undefined;
}) {
  return (
    <section
      className="card"
      aria-labelledby="person-payrolla"
      data-testid="person-payrolla"
    >
      <h2 id="person-payrolla" style={{ marginTop: 0 }}>
        In Payrolla
      </h2>
      <p data-testid="person-payrolla-name">
        {payrolla
          ? payrolla.name || "Linked"
          : "Not linked to anyone in Payrolla yet"}
      </p>
      <p>
        <Link to="/payroll/staff">
          {payrolla ? "Staff in Payrolla" : "Link them in Staff in Payrolla"}
        </Link>
      </p>
    </section>
  );
}
