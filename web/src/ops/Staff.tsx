// Taskiem's own staff, for Owners (docs/operator-console.md#staff): who
// they are and what they may do. Inviting and changing roles ask a second
// Owner (Requests), or are done at once by one who is alone; turning someone
// off is one Owner's, at once.

import { useState } from "react";
import { Link } from "react-router-dom";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { opsGet, withStepUp, type OpsAsked, type OpsMe, type OpsRequest, type OpsRole, type OpsStaff } from "./client";
import { ask, askedWords, linkNote } from "./Requests";
import { ROLES, roleNames } from "./roles";

/** Whether an Owner is left to approve a change to p: neither who asks nor p. */
export function canApprove(owners: Pick<OpsStaff, "email">[], p: Pick<OpsStaff, "email">, me: string): boolean {
  return owners.some((o) => o.email !== p.email && o.email !== me);
}

export function Staff({ me }: { me: OpsMe }) {
  const { data, error, reload } = useLoad(() => opsGet<{ staff: OpsStaff[]; can_mail: boolean; alone: boolean }>("/staff"), []);
  const waiting = useLoad(() => opsGet<{ requests: OpsRequest[] }>("/requests?state=waiting"), []);
  const [inviting, setInviting] = useState(false);
  const [asked, setAsked] = useState("");
  const done = (msg: string) => {
    setInviting(false);
    setAsked(msg);
    reload();
    waiting.reload();
  };
  const active = data?.staff.filter((p) => p.status === "active") ?? [];
  const off = data?.staff.filter((p) => p.status !== "active") ?? [];
  const owners = active.filter((p) => p.roles.includes("owner"));
  const alone = !!data?.alone;
  // Nobody to approve, and not alone yet: the other Owner was turned off today.
  const stuck = !!data && !alone && owners.length < 2;
  const asks = (waiting.data?.requests ?? []).filter((q) => q.kind.startsWith("staff."));
  return (
    <>
      <div className="toolbar">
        <h1 className="grow" style={{ margin: 0 }}>
          Staff
        </h1>
        {data && !stuck && !inviting && (
          <button className="primary" onClick={() => (setInviting(true), setAsked(""))}>
            Invite someone
          </button>
        )}
      </div>
      <p className="hint">
        Who works at Taskiem and what each may do here.{" "}
        {alone
          ? "You are the only Owner, so what you do here happens at once. Once there is a second Owner, inviting someone and changing roles will need them to approve. New staff approve nothing in their first 24 hours."
          : "Inviting someone and changing roles need a second Owner to approve. Turning someone off takes one, and signs them out at once."}
      </p>
      {stuck && (
        <div className="notice" role="status">
          The other Owner was turned off less than a day ago. You can invite people and change roles by yourself once 24 hours have passed.
        </div>
      )}
      {asked && (
        <div className="notice" role="status" style={{ overflowWrap: "anywhere" }}>
          {asked}
        </div>
      )}
      {asks.length > 0 && (
        <div className="notice">
          {asks.length === 1 ? "One change to the staff is" : `${asks.length} changes to the staff are`} waiting for a second Owner:{" "}
          <Link to="/ops/requests">open Requests</Link>
        </div>
      )}
      {inviting && data && <Invite alone={alone} canMail={data.can_mail} onClose={() => setInviting(false)} onDone={done} />}
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {active.map((p) => (
        <Person key={p.id} p={p} mine={p.email === me.operator.email} alone={alone} approvable={alone || canApprove(owners, p, me.operator.email)} canMail={!!data?.can_mail} onDone={done} />
      ))}
      {off.length > 0 && (
        <>
          <h2>Turned off</h2>
          <ul>
            {off.map((p) => (
              <li key={p.id}>
                {p.name ? `${p.name}, ${p.email}` : p.email}
              </li>
            ))}
          </ul>
          <p className="hint">Invite them again with the same email if they come back: they make a new passkey.</p>
        </>
      )}
    </>
  );
}

/** Which roles, each with what it is for. */
function RolePicker({ value, onChange }: { value: OpsRole[]; onChange: (v: OpsRole[]) => void }) {
  return (
    <fieldset style={{ border: 0, padding: 0, margin: "0 0 14px" }}>
      <legend>Roles</legend>
      {ROLES.map((r) => (
        <label key={r.role} className="inline" style={{ display: "flex", marginTop: 8 }}>
          <input
            type="checkbox"
            checked={value.includes(r.role)}
            onChange={(e) => onChange(ROLES.map((x) => x.role).filter((x) => (x === r.role ? e.target.checked : value.includes(x))))}
          />
          <span>
            <strong>{r.name}</strong>: {r.what}
          </span>
        </label>
      ))}
    </fieldset>
  );
}

/** What happened to a new link (api/ops_staff.go giveEnrolLink). */
type NewLink = Pick<OpsAsked, "link" | "link_url">;

const WAITS = "Asked. Another Owner approves it in Requests.";

function Invite({ alone, canMail, onClose, onDone }: { alone: boolean; canMail: boolean; onClose: () => void; onDone: (msg: string) => void }) {
  const [f, setF] = useState({ name: "", email: "", reason: "" });
  const [roles, setRoles] = useState<OpsRole[]>([]);
  const act = useAction();
  const email = f.email.trim().toLowerCase();
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const out = await ask("staff.invite", email, f.reason.trim(), { name: f.name.trim(), roles });
          onDone(askedWords(out, linkNote(email, out.link, out.link_url), WAITS));
        }, false);
      }}
    >
      <h2 style={{ marginTop: 0 }}>Invite someone</h2>
      <p className="hint">
        {canMail
          ? `${alone ? "They" : "Once another Owner approves, they"} get an email with a link to make their passkey. It works once, for 24 hours.`
          : alone
            ? "Taskiem cannot send email yet, so you get their sign-in link to hand over yourself."
            : "Taskiem cannot send email yet, so nobody would get their sign-in link. Send it from here once it can."}
      </p>
      <Field label="Name">
        <input value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} maxLength={100} required autoComplete="off" />
      </Field>
      <Field label="Work email">
        <input type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} maxLength={254} required autoComplete="off" />
      </Field>
      <RolePicker value={roles} onChange={setRoles} />
      <Field label={alone ? "Why (kept in the platform audit)" : "Why (the Owner who approves reads it)"}>
        <input value={f.reason} onChange={(e) => setF({ ...f, reason: e.target.value })} maxLength={500} required />
      </Field>
      <ErrorBox error={act.error} />
      <div className="row">
        <button className="primary" disabled={act.busy || !f.name.trim() || !email || !roles.length || !f.reason.trim()}>
          {alone ? "Invite with passkey" : "Ask with passkey"}
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </form>
  );
}

function Person({ p, mine, alone, approvable, canMail, onDone }: { p: OpsStaff; mine: boolean; alone: boolean; approvable: boolean; canMail: boolean; onDone: (msg: string) => void }) {
  const [open, setOpen] = useState<"" | "roles" | "off" | "reset" | "link">("");
  const [roles, setRoles] = useState<OpsRole[]>(p.roles);
  const [reason, setReason] = useState("");
  const act = useAction();
  const name = p.name || p.email;
  const never = p.passkeys === 0;
  const linked = canMail || alone;
  const show = (what: "roles" | "off" | "reset" | "link") => {
    setOpen(what);
    setRoles(p.roles);
    setReason("");
    act.clear();
  };
  const finish = (msg: string) => {
    setOpen("");
    onDone(msg);
  };
  const newLink = (out: NewLink) =>
    out.link === "sent" ? `A new link is on its way to ${p.email}.` : out.link_url ? linkNote(p.email, out.link, out.link_url) : `The email to ${p.email} was not sent. Try again with a new link.`;
  const same = roles.length === p.roles.length && roles.every((r) => p.roles.includes(r));
  return (
    <article className="card" style={{ marginTop: 16 }} data-testid="ops-staff" aria-label={name}>
      <h2 style={{ marginTop: 0 }}>
        {name}
        {mine && " (you)"}
      </h2>
      <p style={{ overflowWrap: "anywhere" }}>
        {p.name && <>{p.email} · </>}
        <strong>{roleNames(p.roles) || "No role"}</strong>
      </p>
      <p className="hint">{never && !p.sso ? "Has no passkey yet" : p.last_sign_in ? `Last sign-in: ${fmtTime(p.last_sign_in)}` : "Has not signed in yet"}</p>
      {!mine && !approvable && p.roles.includes("owner") && (
        <p className="hint">Changing their roles needs a third Owner to approve it. You can turn them off instead.</p>
      )}
      {!mine && !open && (
        <div className="row">
          {approvable && <button onClick={() => show("roles")}>Change roles</button>}
          {!never && linked && <button onClick={() => show("reset")}>Replace a lost passkey</button>}
          {never && linked && (
            <button onClick={() => show("link")}>{canMail ? "Email a new link" : "Make a new link"}</button>
          )}
          <button className="danger" onClick={() => show("off")}>
            Turn off
          </button>
        </div>
      )}
      {open === "roles" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              const out = await ask("staff.roles", p.email, reason.trim(), { roles });
              finish(askedWords(out, `${name} is now: ${roleNames(roles)}.`, WAITS));
            }, false);
          }}
        >
          <RolePicker value={roles} onChange={setRoles} />
          <Field label={alone ? "Why (kept in the platform audit)" : "Why (the Owner who approves reads it)"}>
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          <div className="row">
            <button className="primary" disabled={act.busy || same || !roles.length || !reason.trim()}>
              {alone ? "Change with passkey" : "Ask with passkey"}
            </button>
            <button type="button" onClick={() => setOpen("")}>
              Cancel
            </button>
          </div>
        </form>
      )}
      {open === "link" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              finish(newLink(await withStepUp<NewLink>("ops.staff.link", p.id, `/staff/${p.id}/link`, { reason: reason.trim() })));
            }, false);
          }}
        >
          <p>The link sent before stops working.</p>
          <Field label="Why (kept in the platform audit)">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          <div className="row">
            <button className="primary" disabled={act.busy || !reason.trim()}>
              {canMail ? "Email it with passkey" : "Make it with passkey"}
            </button>
            <button type="button" onClick={() => setOpen("")}>
              Cancel
            </button>
          </div>
        </form>
      )}
      {open === "reset" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              finish(newLink(await withStepUp<NewLink>("ops.staff.reset", p.id, `/staff/${p.id}/reset`, { reason: reason.trim() })));
            }, false);
          }}
        >
          <p>
            Be sure it is {name} who asked: speak to them. Every passkey they have stops working and they are signed out at once. They get a link to make a new one.
          </p>
          <Field label="Why (kept in the platform audit)">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          <div className="row">
            <button className="primary" disabled={act.busy || !reason.trim()}>
              Replace with passkey
            </button>
            <button type="button" onClick={() => setOpen("")}>
              Cancel
            </button>
          </div>
        </form>
      )}
      {open === "off" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await withStepUp("ops.staff.off", p.id, `/staff/${p.id}/off`, { reason: reason.trim() });
              finish(`${name} is turned off and signed out.`);
            }, false);
          }}
        >
          <p>{name} is signed out at once and cannot sign in again until invited back.</p>
          <Field label="Why (kept in the platform audit)">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          <div className="row">
            <button className="danger" disabled={act.busy || !reason.trim()}>
              Turn off with passkey
            </button>
            <button type="button" onClick={() => setOpen("")}>
              Cancel
            </button>
          </div>
        </form>
      )}
      <ErrorBox error={act.error} />
    </article>
  );
}
