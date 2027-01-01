import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { Face, RowTable, Split, useSplit } from "../frame";
import { useMediaQuery } from "../kit";
import { useAuth } from "../auth";
import { areaOn } from "../lib/areas";
import { COLUMNS_FROM } from "../lib/frame";
import { StaffPerson } from "./StaffPerson";
import { del, get, post, put } from "../api";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { toast } from "../toast";
import { SavedFill } from "./SavedFill";
import {
  STAFF_ROLES,
  emptyStaff,
  fromBox,
  inviteSub,
  mayGiveRole,
  personSub,
  removeWords,
  roleWords,
  shiftWords,
  staffProblem,
  toBox,
  todayWords,
  whoWords,
  type StaffDay,
  type StaffForm,
  type StaffPerson as Person,
  type StaffShift,
  type StaffView,
} from "../lib/team";

/** The people of the business (phase 3): add them by phone, see who has
 * joined and who is still to tap Join, and remove someone who has left. */
export function Staff() {
  const { user } = useParams();
  const split = useSplit();
  if (user && !split) return <StaffPerson />;
  return <StaffList openId={split ? user : undefined} />;
}

function StaffList({ openId }: { openId?: string }) {
  const { me, can } = useAuth();
  const split = useSplit();
  const table = useMediaQuery(COLUMNS_FROM);
  const view = useLoad(() => get<StaffView>("/v1/staff"), []);
  const [date, setDate] = useState("");
  const day = useLoad(() => get<StaffDay>(`/v1/staff/clock${date ? `?day=${date}` : ""}`), [date]);
  const [fixing, setFixing] = useState<StaffShift | null>(null);
  const roles = useLoad(() => get<{ roles: { name: string; permissions: string[] }[] }>("/v1/roles").catch(() => ({ roles: [] })), []);
  const [adding, setAdding] = useState(false);
  const act = useAction();
  const v = view.data;
  // The business's own roles, after the ones staff usually have: those this
  // person may give, and the gate only where there is a school.
  const all = roles.data?.roles ?? [];
  const own = all
    .map((r) => r.name)
    .filter((n) => n !== "owner" && !STAFF_ROLES.some((s) => s.value === n) && mayGiveRole(n, all, can) && (n !== "gate" || areaOn(me?.areas, "schools")));
  const head = (
    <>
      <PageHeader
        title="Staff"
        description="The people who work with you. Add someone by their phone number: they get a WhatsApp message from Taskiem and join with one tap, no email needed."
        actions={
          <button type="button" className="primary" onClick={() => setAdding(true)}>
            Add staff
          </button>
        }
      />
    </>
  );
  const today = day.data && (
    <section className="card" aria-labelledby="staff-today">
      <h2 id="staff-today" style={{ marginTop: 0 }}>
        {date ? "Who worked" : "Today"}
      </h2>
      <p className="hint">Staff say in and out to Taskiem on WhatsApp, Telegram or the Taskiem chat when they start and finish. Forgot, or got it wrong? Correct it here.</p>
      <Field label="Day">
        <input type="date" value={date || day.data.day} max={toBox(new Date().toISOString()).slice(0, 10)} onChange={(e) => setDate(e.target.value)} />
      </Field>
      {day.data.shifts.length === 0 && <p>No one clocked in.</p>}
      <Items label={date ? "Who worked" : "Today"}>
        {(date ? [] : day.data.late).map((l) => (
          <Row key={`late-${l.user_id}`} letter={l.name} title={l.name} side={<span className="badge sf-status warn">Not in yet</span>} sub={<span className="sub">Due at {l.due}</span>} testid="staff-late" />
        ))}
        {day.data.shifts.map((x) => (
          <Row
            key={x.id}
            letter={x.name || "?"}
            title={x.name || "Someone"}
            side={!x.out_at && <span className="badge sf-status ok">In now</span>}
            sub={
              <span className="sub">
                {shiftWords(x)}
                {x.in_where && (
                  <>
                    {" · "}
                    <a href={x.in_where} target="_blank" rel="noopener noreferrer">
                      where<span className="sr-only"> {x.name} clocked in (opens a map)</span>
                    </a>
                  </>
                )}
              </span>
            }
            testid="staff-shift"
          >
            <button type="button" className="small" onClick={() => setFixing(x)}>
              Correct<span className="sr-only"> the hours of {x.name}</span>
            </button>
          </Row>
        ))}
      </Items>
    </section>
  );
  const waiting = v && v.invites.length > 0 && (
    <section className="card" aria-labelledby="staff-waiting">
      <h2 id="staff-waiting" style={{ marginTop: 0 }}>
        Waiting to join
      </h2>
      <p className="hint">They tap Join in the WhatsApp message Taskiem sent them, open the Telegram link you passed on, or answer the message in Slack. An invitation lasts seven days; you are told when someone says no.</p>
      <Items label="Waiting to join">
        {v.invites.map((x) => (
          <Row key={x.id} letter={x.name || "?"} title={x.name || x.phone} sub={<span className="sub">{inviteSub(x)}</span>} testid="staff-invite">
            {x.channel !== "telegram" && x.channel !== "slack" && <button
              type="button"
              className="small"
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  const r = await post<{ sent: boolean }>(`/v1/staff/invites/${x.id}/send`);
                  view.reload();
                  toast(r.sent ? `Sent again to ${x.name || x.phone}` : "The WhatsApp message did not go. Try again in a little while.", r.sent ? "success" : "error");
                }, false)
              }
            >
              Send again<span className="sr-only"> to {x.name || x.phone}</span>
            </button>}
            <button
              type="button"
              className="small danger"
              disabled={act.busy}
              onClick={() =>
                confirm(`Cancel the invitation to ${x.name || x.phone}? Join will no longer work.`) &&
                void act.run(async () => (await del(`/v1/staff/invites/${x.id}`), view.reload()), "Invitation cancelled")
              }
            >
              Cancel<span className="sr-only"> the invitation to {x.name || x.phone}</span>
            </button>
          </Row>
        ))}
      </Items>
    </section>
  );
  const people = v && (
    <section className="card" aria-labelledby="staff-list">
      <h2 id="staff-list" style={{ marginTop: 0 }}>
        Your staff
      </h2>
      {v.people.length === 0 ? (
        <EmptyState icon="members">No one yet. Add the people who work with you.</EmptyState>
      ) : table ? (
        <StaffTable people={v.people} day={day.data} openId={openId} />
      ) : (
        <Items label="Your staff">
          {v.people.map((p) => (
            <Row
              key={p.user_id}
              letter={p.name || p.email || "?"}
              title={
                <>
                  <Link to={`/staff/${p.user_id}`}>{p.name || p.email || "No name yet"}</Link>
                  {p.you ? " (you)" : ""}
                </>
              }
              side={<span className={`badge sf-status ${p.chat ? "ok" : "muted"}`}>{p.telegram ? "On Telegram" : p.chat ? "On chat" : "Web only"}</span>}
              sub={<span className="sub">{personSub(p)}</span>}
              testid="staff-person"
            >
              {!p.you && (
                <button
                  type="button"
                  className="small danger"
                  disabled={act.busy}
                  onClick={() =>
                    confirm(removeWords(whoWords(p), p.roles)) && void act.run(async () => (await post(`/v1/staff/${p.user_id}/remove`), view.reload()), `${whoWords(p)} removed`)
                  }
                >
                  Remove<span className="sr-only"> {whoWords(p)}</span>
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
    </section>
  );
  const errors = <ErrorBox error={view.error ?? act.error} />;
  const loading = !v && !view.error && <Skeleton rows={4} label="Loading your staff…" />;
  return (
    <>
      {split ? (
        <Split
          head={head}
          list={
            <>
              {errors}
              {loading}
              {people}
            </>
          }
          open={openId && <StaffPerson key={openId} onChanged={view.reload} />}
          rest={
            (today || waiting) && (
              <>
                {today}
                {waiting}
              </>
            )
          }
          label="The open person"
          closed="/staff"
        />
      ) : (
        <>
          {head}
          {errors}
          {loading}
          {today}
          {waiting}
          {people}
        </>
      )}
      {fixing && <CorrectShift shift={fixing} onClose={() => setFixing(null)} onDone={() => (setFixing(null), day.reload())} />}
      {adding && (
        <AddStaff
          usual={STAFF_ROLES.filter((s) => mayGiveRole(s.value, all, can))}
          own={own}
          onClose={() => setAdding(false)}
          onDone={(sent, name) => {
            setAdding(false);
            view.reload();
            toast(
              sent ? `Invitation sent to ${name}` : `${name} is added, but the WhatsApp message did not go. Try Send again in a little while.`,
              sent ? "success" : "error",
            );
          }}
        />
      )}
    </>
  );
}

/** Everyone, with whether they are in today: a row opens the person. */
function StaffTable({ people, day, openId }: { people: Person[]; day?: StaffDay; openId?: string }) {
  return (
    <RowTable
      caption="Your staff"
      first="Name"
      cols={[{ label: "What they do" }, { label: "Today" }, { label: "Taskiem", under: 560 }]}
      rows={people.map((p) => {
        const t = todayWords(p.user_id, day);
        const name = p.name || p.email || "Someone";
        return {
          id: p.user_id,
          to: `/staff/${p.user_id}`,
          title: p.you ? `${name} (you)` : name,
          sub: p.phone ?? p.email,
          lead: <Face name={name} />,
          current: p.user_id === openId,
          testid: "staff-person",
          cells: [
            p.roles.map(roleWords).join(", "),
            t ? <span className={`badge sf-status ${t.tone}`}>{t.words}</span> : "–",
            <span className={`badge sf-status ${p.chat ? "ok" : "muted"}`}>{p.telegram ? "On Telegram" : p.chat ? "On chat" : "Web only"}</span>,
          ],
        };
      })}
    />
  );
}

/** Puts a shift right: someone forgot to say in or out. */
function CorrectShift({ shift, onClose, onDone }: { shift: StaffShift; onClose: () => void; onDone: () => void }) {
  const [from, setFrom] = useState(toBox(shift.in_at));
  const [to, setTo] = useState(shift.out_at ? toBox(shift.out_at) : "");
  const act = useAction();
  return (
    <Modal title={`Correct the hours of ${shift.name || "this person"}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => (await put(`/v1/staff/clock/${shift.id}`, { in_at: fromBox(from), out_at: fromBox(to) }), onDone()), "Hours corrected");
        }}
      >
        <Field label="Started">
          <input type="datetime-local" value={from} onChange={(e) => setFrom(e.target.value)} required />
        </Field>
        <Field label="Finished">
          <input type="datetime-local" value={to} onChange={(e) => setTo(e.target.value)} required />
        </Field>
        <p className="hint">They are told their hours were corrected, and the audit log keeps what they were before.</p>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !from || !to}>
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

function AddStaff({ usual, own, onClose, onDone }: { usual: typeof STAFF_ROLES; own: string[]; onClose: () => void; onDone: (sent: boolean, name: string) => void }) {
  const [f, setF] = useState<StaffForm>(emptyStaff);
  const [tried, setTried] = useState(false);
  const act = useAction();
  const problem = staffProblem(f);
  const help = STAFF_ROLES.find((r) => r.value === f.role)?.help;
  return (
    <Modal title="Add staff" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act.run(async () => {
            const r = await post<{ id: string; sent: boolean }>("/v1/staff/invites", { name: f.name.trim(), phone: f.phone.trim(), roles: [f.role] });
            onDone(r.sent, f.name.trim());
          }, false);
        }}
      >
        <Field label="Their name">
          <input value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} autoComplete="off" maxLength={80} />
        </Field>
        <div className="saved-fill-line">
          <SavedFill kind="phone" label="their mobile number" onPick={(_, p) => setF((x) => ({ ...x, phone: p }))} />
        </div>
        <Field label="Their mobile number" hint="Taskiem sends them a WhatsApp message to join.">
          <input type="tel" value={f.phone} onChange={(e) => setF({ ...f, phone: e.target.value })} placeholder="0803 123 4567" />
        </Field>
        <Field label="What they do" hint={help}>
          <select value={f.role} onChange={(e) => setF({ ...f, role: e.target.value })}>
            {usual.map((r) => (
              <option key={r.value} value={r.value}>
                {r.label}
              </option>
            ))}
            {own.map((r) => (
              <option key={r} value={r}>
                {roleWords(r)}
              </option>
            ))}
          </select>
        </Field>
        {tried && problem && (
          <p className="error-text" role="alert">
            {problem}
          </p>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            Send the invitation
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}
