import { useRef, useState } from "react";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import { Face, RowTable, SectionIndex, useSplit } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { AgentVisits } from "./AgentVisits";
import { EmptyState, ErrorBox, Field, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad, Row, PasswordInput } from "../ui";
import { Icon } from "../icons";
import { rolesMissing } from "../lib/pages";
import { mayGiveRole, roleWords } from "../lib/team";
import { toast } from "../toast";
import { roleLabel, roleName, type ApproverRole } from "../forms/RolePicker";

interface Permission {
  name: string;
  description: string;
}
interface Role {
  name: string;
  description: string;
  permissions: string[];
  built_in: boolean;
  members: number;
}

const usePermissions = () => useLoad(() => get<{ permissions: Permission[] }>("/v1/permissions"), []);
const useRoles = () => useLoad(() => get<{ roles: Role[]; own_roles?: boolean }>("/v1/roles"), []);

interface Member {
  user_id: string;
  email: string;
  name: string;
  roles: string[];
}
interface Key {
  id: string;
  name: string;
  prefix: string;
  permissions: string[];
  expires_at: string;
  last_used_at: string | null;
  revoked_at: string | null;
  /** Who made it: it stops when they leave the business. */
  owner: string;
  owner_left: boolean;
  /** The one environment it is limited to; "" for all. */
  environment?: string;
}

/** A member's email, or how they joined when they have none: an account
 * made with a phone or in a chat has only a stand-in for one. */
export const memberMail = (m: { email: string }): string => (m.email.endsWith(".taskiem.invalid") ? "Joined by phone or chat, no email yet" : m.email);
/** Whom a button is about: the email, which no two share, else the name. */
const memberTitle = (m: { name: string; email: string }): string => (m.email.endsWith(".taskiem.invalid") ? m.name || "this member" : m.email);
/** A member's name, else what stands for it. */
export const memberName = (m: { name: string; email: string }): string => m.name || memberMail(m);

/** Whose a key is, and why it does not work any more when they left. */
const keyOwner = (k: Key): string =>
  k.owner_left ? "Whoever made it has left, so it has stopped" : k.owner ? `Made by ${k.owner}` : "";

/** Where a key works: one environment, or all of them. */
const keyEnv = (k: Key): string => (k.environment === undefined ? "" : k.environment ? `For ${k.environment} only` : "For every environment");

interface PendingInvitation {
  user_id: string;
  email: string;
  name: string;
  roles: string[];
  source: "manual" | "scim" | "partner";
  invited_by: string;
  invited_at: string;
}

/** Whether the email about joining went (POST /v1/members and an
 * invitation's Send). */
type Delivery = "email" | "failed" | "none";

const delivered = (d: Delivery | undefined, email: string): string =>
  d === "email"
    ? `Email sent to ${email}`
    : d === "failed"
      ? `Saved, but the email to ${email} did not go. Check the address, then send it again under Pending invitations.`
      : d === "none"
        ? `Saved, but this Taskiem cannot send email yet, so tell ${email} yourself.`
        : "Role given";

/** People invited who have not joined yet: they join when they accept; an
 * admin may email the invitation again, or withdraw it. */
function PendingInvitations({ refresh }: { refresh: unknown }) {
  const list = useLoad(() => get<{ invitations: PendingInvitation[] }>("/v1/invitations"), [refresh]);
  const act = useAction();
  if (!list.data?.invitations.length) return list.error ? <ErrorBox error={list.error} /> : null;
  return (
    <section data-testid="pending-invitations">
      <h2 id="invitations">Pending invitations</h2>
      <p className="hint">They join, with the roles offered, when they open the link in their email, or sign in to Taskiem, and accept.</p>
      <ErrorBox error={act.error} />
      <ul className="items" aria-label="Pending invitations">
        {list.data.invitations.map((i) => (
          <Row
            key={i.user_id}
            testid="invitation"
            icon="inbox"
            tone="warn"
            title={i.email}
            sub={
              <span className="sub">
                Offered {i.roles.map(roleWords).join(", ")} · invited {fmtTime(i.invited_at)}
                {i.source === "scim" ? " by SCIM" : i.source === "partner" ? " by your platform partner" : ""}
              </span>
            }
          >
            <button
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  const { delivery } = await post<{ delivery: Delivery }>(`/v1/invitations/${i.user_id}/send`, {});
                  if (delivery === "failed") throw new Error(`The email to ${i.email} did not go. Check the address, or try again in a few minutes.`);
                  if (delivery === "none") throw new Error("This Taskiem cannot send email yet: whoever runs it sets up its mail server.");
                }, `Email sent to ${i.email}`)
              }
            >
              Send the email again<span className="sr-only"> to {i.email}</span>
            </button>
            <button
              className="danger"
              disabled={act.busy}
              onClick={() => confirm(`Withdraw the invitation to ${i.email}?`) && void act.run(async () => (await del(`/v1/invitations/${i.user_id}`), list.reload()), "Invitation cancelled")}
            >
              Withdraw
            </button>
          </Row>
        ))}
      </ul>
    </section>
  );
}

export function Members() {
  const { me, can } = useAuth();
  const members = useLoad(() => get<{ members: Member[] }>("/v1/members"), []);
  const keys = useLoad(() => get<{ api_keys: Key[] }>("/v1/api-keys"), []);
  const roles = useRoles();
  const perms = usePermissions();
  // What a permission lets a person do, in words; its code name is in its
  // tooltip, for who writes to the API.
  const mayDo = (p: string) => (
    <span key={p} className="perm" title={p}>
      {perms.data?.permissions.find((x) => x.name === p)?.description || p}
    </span>
  );
  const [adding, setAdding] = useState(false);
  const [giving, setGiving] = useState<Member | null>(null);
  const [editing, setEditing] = useState<Role | "new" | null>(null);
  const [minting, setMinting] = useState(false);
  const act = useAction();
  const wide = useMediaQuery(COLUMNS_FROM);
  const split = useSplit();
  const parts = useRef<HTMLDivElement>(null);
  const chip = (m: Member, r: string) => (
    <span key={r} className="chip">
      {roleWords(r)}
      {/* Not on a role this person may not take: the server refuses it. */}
      {mayGiveRole(r, roles.data?.roles ?? [], can) && <button
        className="chip-x"
        aria-label={`Take ${roleWords(r)} from ${memberTitle(m)}`}
        title={`Take ${roleWords(r)} from ${memberTitle(m)}`}
        onClick={() =>
          confirm(
            m.roles.length === 1
              ? `${roleWords(r)} is the only role of ${memberName(m)}. Taking it removes them from the business: they can no longer open it, and their open tasks go back to whoever gave them. Remove them?`
              : `Take ${roleWords(r)} from ${memberName(m)}?`,
          ) && void act.run(async () => (await del(`/v1/members/${m.user_id}/roles/${encodeURIComponent(r)}`), members.reload(), roles.reload()), "Role removed")}
      >
        ×
      </button>}
    </span>
  );
  // Someone who lost the only passkey they may sign in with cannot get in
  // to change it. Not for oneself: Account removes one's own.
  const mayReset = (m: Member) => can("member.manage") && m.user_id !== me?.user?.id;
  const resetPasskeys = (m: Member) => (
    <button
      className="small"
      disabled={act.busy}
      onClick={() =>
        confirm(
          `Remove every passkey of ${memberName(m)}? Do this when they lost the phone or computer their passkey is on. They are signed out everywhere, and sign in again with their password or a code. Check with them first, by voice or face to face, that they asked for it.`,
        ) && void act.run(async () => (await del(`/v1/members/${m.user_id}/passkeys`), members.reload()), "Passkeys removed")
      }
    >
      Remove passkeys
    </button>
  );
  // Someone with no email has none to type under Invite someone, which is
  // how a person who is in already gets one more role.
  const giveRole = (m: Member) =>
    can("member.manage") && m.email.endsWith(".taskiem.invalid") ? (
      <button className="small" onClick={() => setGiving(m)}>
        Give a role
      </button>
    ) : null;
  // The column of buttons, only when some role can be changed.
  const custom = can("role.manage") && !!roles.data?.roles.some((r) => !r.built_in);
  const roleActs = (r: Role) =>
    !r.built_in && can("role.manage") ? (
      <>
        <button onClick={() => setEditing(r)}>Edit</button>
        <button className="danger" disabled={r.members > 0} onClick={() => confirm(`Delete ${r.name}?`) && void act.run(async () => (await del(`/v1/roles/${r.name}`), roles.reload()), "Role deleted")}>
          Delete
        </button>
      </>
    ) : null;
  const keyActs = (k: Key) =>
    k.revoked_at ? (
      <span className="hint">revoked</span>
    ) : (
      <button className="danger" onClick={() => confirm(`Revoke ${k.name}?`) && void act.run(async () => (await del(`/v1/api-keys/${k.id}`), keys.reload()), "Key deleted")}>
        Revoke
      </button>
    );
  // Nobody else yet: before the list on a phone, after it on a computer.
  const alone = members.data && members.data.members.length <= 1 && (
    <EmptyState icon="members" action={<button onClick={() => setAdding(true)}>Invite a colleague</button>}>
      {members.data.members.length === 0 ? "No one is a member yet." : "You are the only member so far."} Add colleagues to build, approve and watch runs with you.
    </EmptyState>
  );
  return (
    <>
      <PageHeader
        title="Members"
        description="The people in your business and what their roles let them do, plus the API keys other systems use."
        actions={
          can("member.manage") && (
            <button className="primary" onClick={() => setAdding(true)}>
              <Icon name="plus" />
              Invite someone
            </button>
          )
        }
      />
      <div className={split ? "index-desk" : undefined}>
        {split && <SectionIndex of={parts} />}
        <div ref={parts}>
          <section>
            {wide && <h2 id="people">People</h2>}
            <ErrorBox error={members.error ?? act.error} />
            {!members.data && !members.error && <Skeleton rows={3} />}
            {!wide && alone}
            {wide && members.data && members.data.members.length > 0 && (
              <RowTable
                caption="Members"
                first="Name"
                cols={[{ label: "Roles" }, { label: "If they lost their passkey" }]}
                rows={members.data.members.map((m) => ({
                  id: m.user_id,
                  title: memberName(m),
                  sub: m.name ? memberMail(m) : undefined,
                  lead: <Face name={memberName(m)} />,
                  testid: "member",
                  cells: [<span className="chips">{m.roles.map((r) => chip(m, r))}{giveRole(m)}</span>, mayReset(m) ? resetPasskeys(m) : null],
                }))}
              />
            )}
            {wide && alone}
            {!wide && members.data && members.data.members.length > 0 && (
              <ul className="items" aria-label="Members">
                {members.data.members.map((m) => (
                  <Row key={m.user_id} testid="member" letter={memberName(m)} title={memberName(m)} sub={m.name ? <span className="sub">{memberMail(m)}</span> : undefined}>
                    {m.roles.map((r) => chip(m, r))}
                    {giveRole(m)}
                    {mayReset(m) && resetPasskeys(m)}
                  </Row>
                ))}
              </ul>
            )}
          </section>
          <PendingInvitations refresh={members.data} />
          <section>
            <AgentVisits />
          </section>
          <section>
            <div className="toolbar" style={{ marginTop: 24 }}>
              <h2 id="roles" className="grow" style={{ margin: 0 }}>
                Roles
              </h2>
              {can("role.manage") && roles.data?.own_roles !== false && <button onClick={() => setEditing("new")}>New role</button>}
            </div>
            <p className="hint">Beside the built-in roles you can make your own, and choose what each may do. Nobody can make, give or take away a role that may do what they may not.</p>
            {can("role.manage") && roles.data?.own_roles === false && (
              <p className="hint" data-testid="own-roles-off">Your plan does not include roles of your own. An owner can move to one that does, under Billing.</p>
            )}
            <ErrorBox error={roles.error} />
            {wide && roles.data && (
              <RowTable
                caption="Roles"
                first="Role"
                cols={[{ label: "What it may do" }, { label: "Members", num: true }, ...(custom ? [{ label: "Change" }] : [])]}
                rows={roles.data.roles.map((r) => ({
                  id: r.name,
                  title: roleWords(r.name),
                  sub: r.built_in ? "Built in" : r.description || undefined,
                  testid: "role",
                  cells: [
                    <details className="perm-list">
                      <summary>{r.permissions.length === 1 ? "1 permission" : `${r.permissions.length} permissions`}</summary>
                      <span className="perms">{r.permissions.map(mayDo)}</span>
                    </details>,
                    r.members,
                    ...(custom ? [roleActs(r)] : []),
                  ],
                }))}
              />
            )}
            {!wide && roles.data && (
              <ul className="items" aria-label="Roles">
                {roles.data.roles.map((r) => (
                  <Row
                    key={r.name}
                    testid="role"
                    icon="members"
                    tone={r.built_in ? "muted" : undefined}
                    title={
                      <>
                        {roleWords(r.name)} {r.built_in && <span className="hint">built-in</span>}
                      </>
                    }
                    side={<span className="item-figure">{r.members === 1 ? "1 member" : `${r.members} members`}</span>}
                    sub={
                      <>
                        {r.description && <span className="sub">{r.description}</span>}
                        <span className="perms">{r.permissions.map(mayDo)}</span>
                      </>
                    }
                  >
                    {roleActs(r)}
                  </Row>
                ))}
              </ul>
            )}
          </section>
          <section>
            <div className="toolbar" style={{ marginTop: 24 }}>
              <h2 id="api-keys" className="grow" style={{ margin: 0 }}>
                API keys
              </h2>
              {can("member.manage") && <button onClick={() => setMinting(true)}>New API key</button>}
            </div>
            {/* The same refusal is not said twice on one page. */}
            <ErrorBox error={(members.error && keys.error ? null : keys.error) ?? act.error} />
            {keys.data && keys.data.api_keys.length === 0 && (
              <EmptyState icon="keys" action={<button onClick={() => setMinting(true)}>Make an API key</button>}>
                API keys let your other systems start runs and read results. Each key holds only the permissions you give it.
              </EmptyState>
            )}
            {wide && keys.data && keys.data.api_keys.length > 0 && (
              <RowTable
                caption="API keys"
                first="Name"
                cols={[{ label: "What it may do" }, { label: "Last used" }, { label: "Expires" }, { label: "Change" }]}
                rows={keys.data.api_keys.map((k) => ({
                  id: k.id,
                  title: k.name,
                  sub: (
                    <>
                      <code>{k.prefix}…</code>
                      {keyOwner(k) && <> {keyOwner(k)}</>}
                      {keyEnv(k) && <> · {keyEnv(k)}</>}
                    </>
                  ),
                  testid: "api-key",
                  cells: [
                    <span className="perms">
                      {k.permissions.map((p) => (
                        <code key={p}>{p}</code>
                      ))}
                    </span>,
                    fmtTime(k.last_used_at),
                    fmtTime(k.expires_at),
                    keyActs(k),
                  ],
                }))}
              />
            )}
            {!wide && keys.data && keys.data.api_keys.length > 0 && (
              <ul className="items" aria-label="API keys">
                {keys.data.api_keys.map((k) => (
                  <Row
                    key={k.id}
                    testid="api-key"
                    icon="keys"
                    tone={k.revoked_at ? "muted" : undefined}
                    title={k.name}
                    side={<code>{k.prefix}…</code>}
                    sub={
                      <>
                        <span className="sub">
                          Expires {fmtTime(k.expires_at)} · last used {fmtTime(k.last_used_at)}
                          {keyOwner(k) && ` · ${keyOwner(k)}`}
                          {keyEnv(k) && ` · ${keyEnv(k)}`}
                        </span>
                        <span className="perms">
                          {k.permissions.map((p) => (
                            <code key={p}>{p}</code>
                          ))}
                        </span>
                      </>
                    }
                  >
                    {keyActs(k)}
                  </Row>
                ))}
              </ul>
            )}
          </section>
          {can("member.manage") && (
            <section>
              <SingleSignOn />
            </section>
          )}
          {can("member.manage") && can("scim.provision") && (
            <section>
              <Provisioning />
            </section>
          )}
        </div>
      </div>
      {giving && <AddMember who={giving} roles={roles.data?.roles ?? []} onClose={() => setGiving(null)} onDone={() => (setGiving(null), members.reload(), roles.reload())} />}
      {adding && <AddMember roles={roles.data?.roles ?? []} onClose={() => setAdding(false)} onDone={() => (setAdding(false), members.reload(), roles.reload())} />}
      {editing && <EditRole role={editing === "new" ? null : editing} onClose={() => setEditing(null)} onDone={() => (setEditing(null), roles.reload())} />}
      {minting && <NewKey onClose={() => (setMinting(false), keys.reload())} />}
    </>
  );
}

function EditRole({ role, onClose, onDone }: { role: Role | null; onClose: () => void; onDone: () => void }) {
  const { can } = useAuth();
  const perms = usePermissions();
  const [name, setName] = useState(role?.name ?? "");
  const [description, setDescription] = useState(role?.description ?? "");
  const [chosen, setChosen] = useState<string[]>(role?.permissions ?? []);
  const act = useAction();
  return (
    <Modal title={role ? `Edit ${role.name}` : "New role"} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => (await put(`/v1/roles/${name}`, { description, permissions: chosen, ...(!role && { create: true }) }), onDone()), "Role saved");
        }}
      >
        {!role && (
          <Field label="Name" hint="Lowercase letters, digits and underscores, e.g. treasury_ops">
            <input value={name} onChange={(e) => setName(e.target.value)} pattern="[a-z][a-z0-9_]{1,47}" required />
          </Field>
        )}
        <Field label="Description">
          <input value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <Field label="Permissions" hint="Only permissions you hold can be given">
          <div>
            {perms.data?.permissions.map((p) => (
              <label key={p.name} className="inline" title={p.description}>
                <input
                  type="checkbox"
                  disabled={!can(p.name)}
                  checked={chosen.includes(p.name)}
                  onChange={(e) => setChosen(e.target.checked ? [...chosen, p.name] : chosen.filter((x) => x !== p.name))}
                />
                {/* What it lets them do first; its code name is for who writes to the API. */}
                {p.description || p.name} {p.description && <span className="hint">{p.name}</span>}
              </label>
            ))}
          </div>
        </Field>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || chosen.length === 0 || !name}>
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

/** The business roles already in use, to tick instead of typing. */
function BusinessRoles({ chosen, onChoose }: { chosen: string[]; onChoose: (roles: string[]) => void }) {
  const roles = useLoad(() => get<{ roles: ApproverRole[] }>("/v1/approver-roles"), []);
  const business = roles.data?.roles.filter((r) => !r.builtin) ?? [];
  if (business.length === 0) return null;
  return (
    <Field label="Business roles">
      <div>
        {business.map((r) => (
          <label key={r.name} className="inline">
            <input type="checkbox" checked={chosen.includes(r.name)} onChange={(e) => onChoose(e.target.checked ? [...chosen, r.name] : chosen.filter((x) => x !== r.name))} />
            {roleLabel(r)}
          </label>
        ))}
      </div>
    </Field>
  );
}

function AddMember({ who, roles: available, onClose, onDone }: { who?: Member; roles: Role[]; onClose: () => void; onDone: () => void }) {
  const { me, can } = useAuth();
  const [email, setEmail] = useState(who?.email ?? "");
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [roles, setRoles] = useState<string[]>(who ? [] : ["viewer"]);
  const [custom, setCustom] = useState("");
  const act = useAction();
  return (
    <Modal title={who ? `Give ${memberName(who)} a role` : "Invite someone"} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const all = [...roles, ...custom.split(",").map(roleName).filter(Boolean)];
          void act.run(async () => {
            const { delivery } = await post<{ delivery?: Delivery }>("/v1/members", { email, name, password, roles: all });
            if (who) toast("Role given", "success");
            else toast(delivered(delivery, email), delivery === "failed" || delivery === "none" ? "error" : "success");
            onDone();
          }, false);
        }}
      >
        {!who && (
          <>
            <Field label="Email">
              <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
            </Field>
            <Field label="Name">
              <input value={name} onChange={(e) => setName(e.target.value)} />
            </Field>
            <Field
              label="Password, if you want to choose it"
              hint="Leave it empty and we email them a link to join. With one (12 characters or more), someone new joins at once: give it to them yourself, since the email does not hold it. Someone who already has a Taskiem account keeps their own."
            >
              <PasswordInput autoComplete="new-password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </Field>
          </>
        )}
        <Field label="Roles">
          <div>
            {available.filter((r) => (r.name !== "owner" || me?.roles.includes("owner")) && r.permissions.every(can)).map(({ name: r }) => (
              <label key={r} className="inline">
                <input type="checkbox" checked={roles.includes(r)} onChange={(e) => setRoles(e.target.checked ? [...roles, r] : roles.filter((x) => x !== r))} />
                {roleWords(r)}
              </label>
            ))}
          </div>
        </Field>
        {/* A business role decides approvals: given only by who decides them. */}
        {can("approval.decide") && (
          <>
            <BusinessRoles chosen={roles} onChoose={setRoles} />
            <Field label="A new business role" hint="In words, e.g. Payroll approver. Approval steps can name it, and its holders decide those approvals.">
              <input value={custom} onChange={(e) => setCustom(e.target.value)} />
            </Field>
          </>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || (!!who && !roles.length && !custom.trim())}>
            {who ? "Give the role" : password ? "Add them" : "Send the invitation"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

function NewKey({ onClose }: { onClose: () => void }) {
  const { can } = useAuth();
  const all = usePermissions();
  const [name, setName] = useState("");
  const [perms, setPerms] = useState<string[]>(["run.start", "run.read"]);
  const [env, setEnv] = useState("");
  const [shown, setShown] = useState("");
  const act = useAction();
  if (shown) {
    return (
      <Modal title="API key created" onClose={onClose}>
        <p>Copy it now; it is not shown again.</p>
        <pre className="secret-once">{shown}</pre>
        <button className="primary" onClick={onClose}>
          Done
        </button>
      </Modal>
    );
  }
  return (
    <Modal title="New API key" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => setShown((await post<{ key: string }>("/v1/api-keys", { name, permissions: perms, ...(env && { environment: env }) })).key), false);
        }}
      >
        <p className="hint">It works for 90 days from today. Make a new one before then, and revoke the old one.</p>
        <Field label="Name">
          <input value={name} onChange={(e) => setName(e.target.value)} required />
        </Field>
        <Field label="Environment">
          <select value={env} onChange={(e) => setEnv(e.target.value)}>
            <option value="">All</option>
            <option value="prod">prod only</option>
            <option value="dev">dev only</option>
          </select>
        </Field>
        <Field label="Permissions" hint="A key cannot have permissions you lack">
          <div>
            {(all.data?.permissions ?? []).filter((x) => can(x.name)).map(({ name: p, description }) => (
              <label key={p} className="inline" title={description}>
                <input type="checkbox" checked={perms.includes(p)} onChange={(e) => setPerms(e.target.checked ? [...perms, p] : perms.filter((x) => x !== p))} />
                {p} {description && <span className="hint">{description}</span>}
              </label>
            ))}
          </div>
        </Field>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || perms.length === 0}>
            Create
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

interface SSODomain {
  domain: string;
  txt_record: string;
  txt_value: string;
  verified_at: string | null;
}
interface SSOConnection {
  id: string;
  protocol: "oidc" | "saml";
  name: string;
  default_roles: string[];
  group_roles: Record<string, string[]>;
  jit: boolean;
  enforce: boolean;
  disabled: boolean;
  /** An owner set it up or approved it; until then it signs in no owner. */
  owner_approved: boolean;
  domains: SSODomain[] | null;
  redirect_uri?: string;
  entity_id?: string;
  acs_url?: string;
  metadata_url?: string;
}

/** "group = role, role", one per line, as the mapping's box is typed. */
const mappingText = (m: Record<string, string[]>): string =>
  Object.entries(m)
    .map(([g, r]) => `${g} = ${r.join(", ")}`)
    .join("\n");

const rolesTyped = (text: string): string[] => text.split(",").map((r) => r.trim()).filter(Boolean);

function mappingTyped(text: string): Record<string, string[]> {
  const out: Record<string, string[]> = {};
  for (const line of text.split("\n")) {
    const [g, roles] = line.split("=").map((x) => x.trim());
    if (g && roles) out[g] = rolesTyped(roles);
  }
  return out;
}

/** Asks before saving a role this business does not have: a name typed wrong
 * gives nobody any rights. One an approval will name later may be meant. */
async function rolesMeant(defaults: string[], mapping: Record<string, string[]>): Promise<boolean> {
  const typed = [...defaults, ...Object.values(mapping).flat()];
  const [roles, approvers] = await Promise.all([get<{ roles: Role[] }>("/v1/roles"), get<{ roles: ApproverRole[] }>("/v1/approver-roles")]);
  const missing = rolesMissing(typed, [...roles.roles, ...approvers.roles].map((r) => r.name));
  return (
    missing.length === 0 ||
    confirm(`Your business has no role called ${missing.map((m) => `"${m}"`).join(" or ")}. People who come in with only that can do nothing. Check the spelling. Save it anyway?`)
  );
}

/** Single sign-on: the tenant's OIDC or SAML identity providers. */
function SingleSignOn() {
  // A provider and its domains decide who signs in as whom, owners
  // included: only an owner adds or verifies them (the API refuses others).
  const owner = !!useAuth().me?.roles.includes("owner");
  const list = useLoad(() => get<{ connections: SSOConnection[] }>("/v1/sso"), []);
  const [adding, setAdding] = useState(false);
  const [domain, setDomain] = useState<Record<string, string>>({});
  const [edit, setEdit] = useState<{ id: string; defaults: string; mapping: string } | null>(null);
  const act = useAction();
  const update = (c: SSOConnection, change: Partial<SSOConnection>) =>
    act.run(async () => {
      const n = { ...c, ...change };
      await put(`/v1/sso/${c.id}`, { default_roles: n.default_roles, group_roles: n.group_roles, jit: n.jit, enforce: n.enforce, disabled: n.disabled });
      list.reload();
    }, "Saved");
  const enforce = (c: SSOConnection, on: boolean) =>
    (!on ||
      confirm(
        `Everybody on ${(c.domains ?? []).filter((d) => d.verified_at).map((d) => d.domain).join(", ") || "its checked domains"}, except owners, will then sign in only through ${c.name}. Their passwords and passkeys stop working here, and they cannot open this business in the phone app. Go on?`,
      )) &&
    void update(c, { enforce: on });
  const saveRoles = (c: SSOConnection) =>
    act.run(async () => {
      if (!edit) return;
      const default_roles = rolesTyped(edit.defaults);
      const group_roles = mappingTyped(edit.mapping);
      if (!(await rolesMeant(default_roles, group_roles))) return;
      await put(`/v1/sso/${c.id}`, { default_roles, group_roles, jit: c.jit, enforce: c.enforce, disabled: c.disabled });
      setEdit(null);
      list.reload();
      toast("Saved");
    }, false);
  return (
    <>
      <div className="toolbar" style={{ marginTop: 24 }}>
        <h2 id="single-sign-on" className="grow" style={{ margin: 0 }}>
          Single sign-on
        </h2>
        {owner && <button onClick={() => setAdding(true)}>Add identity provider</button>}
      </div>
      <p className="hint">
        People sign in through your identity provider when their email is on a domain you have verified. Roles follow their groups; single sign-on only manages the roles it gave. Enforced, members on those domains cannot use passwords or passkeys (owners excepted, so a broken provider cannot lock you out).
        {!owner && " Only an owner adds identity providers and verifies their domains."}
      </p>
      <ErrorBox error={list.error ?? act.error} />
      {list.data?.connections.map((c) => (
        <section key={c.id} className="card">
          <div className="toolbar">
            <strong className="grow">
              {c.name} <span className="hint">{c.protocol.toUpperCase()}</span> {c.disabled && <span className="hint">disabled</span>}
            </strong>
            <label className="inline">
              <input type="checkbox" checked={c.enforce} onChange={(e) => enforce(c, e.target.checked)} /> Enforce
            </label>
            <label className="inline">
              <input type="checkbox" checked={c.jit} onChange={(e) => void update(c, { jit: e.target.checked })} /> Create members on first sign-in
            </label>
            <button onClick={() => void update(c, { disabled: !c.disabled })}>{c.disabled ? "Enable" : "Disable"}</button>
          </div>
          <p className="hint">
            {c.protocol === "oidc" ? (
              <>
                Redirect URI for the provider: <code>{c.redirect_uri}</code>
              </>
            ) : (
              <>
                Entity ID <code>{c.entity_id}</code> · ACS URL <code>{c.acs_url}</code> · <a href={c.metadata_url}>SP metadata</a>
              </>
            )}
          </p>
          {!c.owner_approved && (
            <p className="hint">
              No owner has set up or approved this provider, so it signs in no owner. Owners sign in with their password or passkey meanwhile.{" "}
              {owner && (
                <button
                  onClick={() =>
                    void act.run(async () => {
                      await put(`/v1/sso/${c.id}`, { default_roles: c.default_roles, group_roles: c.group_roles, jit: c.jit, enforce: c.enforce, disabled: c.disabled, owner_approved: true });
                      list.reload();
                    }, "Approved for owners")
                  }
                >
                  Approve for owners
                </button>
              )}
            </p>
          )}
          {edit?.id === c.id ? (
            <>
              <Field label="Default roles" hint="Comma-separated; everyone who signs in gets these">
                <input value={edit.defaults} onChange={(e) => setEdit({ ...edit, defaults: e.target.value })} />
              </Field>
              <Field label="Group mapping" hint="One per line: group = role, role">
                <textarea rows={4} value={edit.mapping} onChange={(e) => setEdit({ ...edit, mapping: e.target.value })} />
              </Field>
              <p className="hint">A role you take out here is taken from each person when they next sign in.</p>
              <div className="toolbar">
                <button className="primary" disabled={act.busy} onClick={() => void saveRoles(c)}>
                  Save
                </button>
                <button onClick={() => setEdit(null)}>Cancel</button>
              </div>
            </>
          ) : (
            <div className="toolbar">
              <span className="grow hint">
                Default roles: {c.default_roles.join(", ") || "none"} · Groups: {Object.entries(c.group_roles).map(([g, r]) => `${g} → ${r.join(", ")}`).join("; ") || "none"}
              </span>
              <button aria-label={`Edit roles of ${c.name}`} onClick={() => setEdit({ id: c.id, defaults: c.default_roles.join(", "), mapping: mappingText(c.group_roles) })}>
                Edit roles
              </button>
            </div>
          )}
          <table>
            <thead>
              <tr>
                <th>Domain</th>
                <th>Verification</th>
                <th><span className="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody>
              {(c.domains ?? []).map((d) => (
                <tr key={d.domain}>
                  <td>{d.domain}</td>
                  <td className="hint">
                    {d.verified_at ? (
                      `verified ${fmtTime(d.verified_at)}`
                    ) : (
                      <>
                        Add a TXT record <code>{d.txt_record}</code> with value <code>{d.txt_value}</code>
                      </>
                    )}
                  </td>
                  <td>{!d.verified_at && owner && <button onClick={() => void act.run(async () => (await post(`/v1/sso/domains/${d.domain}/verify`), list.reload()), "Checked")}>Verify</button>}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {owner && (
            <div className="row" style={{ alignItems: "flex-end" }}>
              <Field label="Add a domain">
                <input value={domain[c.id] ?? ""} placeholder="bank.com" onChange={(e) => setDomain({ ...domain, [c.id]: e.target.value })} />
              </Field>
              <button disabled={!domain[c.id]} onClick={() => void act.run(async () => (await post(`/v1/sso/${c.id}/domains`, { domain: domain[c.id] }), setDomain({ ...domain, [c.id]: "" }), list.reload()), "Domain added")}>
                Add
              </button>
            </div>
          )}
        </section>
      ))}
      {adding && <AddSSO onClose={() => setAdding(false)} onDone={() => (setAdding(false), list.reload())} />}
    </>
  );
}

type SCIMConfig = {
  endpoint: string;
  default_roles: string[];
  group_roles: Record<string, string[]>;
  groups: { id: string; display_name: string; members: number; roles: string[] }[];
  users: { active: number; inactive: number };
};

function Provisioning() {
  const cfg = useLoad(() => get<SCIMConfig>("/v1/scim"), []);
  const [edit, setEdit] = useState<{ defaults: string; mapping: string } | null>(null);
  const [token, setToken] = useState("");
  const act = useAction();
  const c = cfg.data;
  const save = () =>
    act.run(async () => {
      if (!edit) return;
      const default_roles = rolesTyped(edit.defaults);
      const group_roles = mappingTyped(edit.mapping);
      if (!(await rolesMeant(default_roles, group_roles))) return;
      await put("/v1/scim", { default_roles, group_roles });
      setEdit(null);
      cfg.reload();
      toast("Saved");
    }, false);
  const newToken = () =>
    confirm("Make a new SCIM token? Whoever holds it can add people to your business and take them out, for one year. It then stops by itself. One you made before goes on working until you revoke it under API keys.") &&
    act.run(async () => {
      const out = await post<{ key: string }>("/v1/api-keys", { name: "SCIM provisioning", permissions: ["scim.provision"], expires_days: 365 });
      setToken(out.key);
    }, false);
  return (
    <>
      <div className="toolbar" style={{ marginTop: 24 }}>
        <h2 id="provisioning" className="grow" style={{ margin: 0 }}>
          Provisioning (SCIM)
        </h2>
        <button onClick={() => void newToken()}>Create SCIM token</button>
      </div>
      <p className="hint">
        Your identity provider creates, updates and deactivates members, and moves them between groups. You decide which roles each group carries. Deactivating someone removes all their roles and signs them out; owners are never deprovisioned.
      </p>
      <ErrorBox error={cfg.error ?? act.error} />
      {token && (
        <p className="card">
          Token (shown once; give it to your identity provider): <code>{token}</code> It works for one year from today.
        </p>
      )}
      {c && (
        <section className="card">
          <p className="hint">
            SCIM base URL <code>{c.endpoint}</code> · {c.users.active} active, {c.users.inactive} deactivated
          </p>
          {edit ? (
            <>
              <Field label="Default roles" hint="Comma-separated; everyone provisioned gets these">
                <input value={edit.defaults} onChange={(e) => setEdit({ ...edit, defaults: e.target.value })} />
              </Field>
              <Field label="Group mapping" hint="One per line: group = role, role">
                <textarea rows={4} value={edit.mapping} onChange={(e) => setEdit({ ...edit, mapping: e.target.value })} />
              </Field>
              <div className="toolbar">
                <button className="primary" disabled={act.busy} onClick={() => void save()}>
                  Save
                </button>
                <button onClick={() => setEdit(null)}>Cancel</button>
              </div>
            </>
          ) : (
            <div className="toolbar">
              <span className="grow hint">Default roles: {c.default_roles.join(", ") || "none"}</span>
              <button
                onClick={() =>
                  setEdit({
                    defaults: c.default_roles.join(", "),
                    mapping: mappingText(c.group_roles),
                  })
                }
              >
                Edit roles
              </button>
            </div>
          )}
          <table>
            <thead>
              <tr>
                <th>Group</th>
                <th>Members</th>
                <th>Roles</th>
              </tr>
            </thead>
            <tbody>
              {c.groups.map((g) => (
                <tr key={g.id}>
                  <td>{g.display_name}</td>
                  <td>{g.members}</td>
                  <td>{g.roles.join(", ") || <span className="hint">none: map it above</span>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
    </>
  );
}

function AddSSO({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const [protocol, setProtocol] = useState<"oidc" | "saml">("oidc");
  const [name, setName] = useState("");
  const [issuer, setIssuer] = useState("");
  const [clientID, setClientID] = useState("");
  const [secret, setSecret] = useState("");
  const [groupsField, setGroupsField] = useState("groups");
  const [metadata, setMetadata] = useState("");
  const [defaults, setDefaults] = useState("viewer");
  const [mapping, setMapping] = useState("");
  const act = useAction();
  return (
    <Modal title="Add identity provider" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const roles = rolesTyped(defaults);
          const groups = mappingTyped(mapping);
          const body =
            protocol === "oidc"
              ? { protocol, name, oidc: { issuer, client_id: clientID, client_secret: secret, groups_claim: groupsField }, default_roles: roles, group_roles: groups }
              : { protocol, name, saml: { metadata_xml: metadata, name_attr: "name", groups_attr: groupsField }, default_roles: roles, group_roles: groups };
          void act.run(async () => {
            if (!(await rolesMeant(roles, groups))) return;
            await post("/v1/sso", body);
            toast("Single sign-on added");
            onDone();
          }, false);
        }}
      >
        <Field label="Protocol">
          <select value={protocol} onChange={(e) => setProtocol(e.target.value as "oidc" | "saml")}>
            <option value="oidc">OpenID Connect</option>
            <option value="saml">SAML 2.0</option>
          </select>
        </Field>
        <Field label="Name">
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="e.g. Okta" required />
        </Field>
        {protocol === "oidc" ? (
          <>
            <Field label="Issuer URL">
              <input value={issuer} onChange={(e) => setIssuer(e.target.value)} placeholder="https://login.example.com" required />
            </Field>
            <Field label="Client ID">
              <input value={clientID} onChange={(e) => setClientID(e.target.value)} required />
            </Field>
            <Field label="Client secret" hint="Encrypted when saved; never shown again">
              <PasswordInput what="key" value={secret} onChange={(e) => setSecret(e.target.value)} required />
            </Field>
          </>
        ) : (
          <Field label="Identity provider metadata (XML)">
            <textarea rows={6} value={metadata} onChange={(e) => setMetadata(e.target.value)} required />
          </Field>
        )}
        <Field label={protocol === "oidc" ? "Groups claim" : "Groups attribute"}>
          <input value={groupsField} onChange={(e) => setGroupsField(e.target.value)} />
        </Field>
        <Field label="Default roles" hint="Comma-separated; everyone who signs in gets these">
          <input value={defaults} onChange={(e) => setDefaults(e.target.value)} />
        </Field>
        <Field label="Group mapping" hint="One per line: group = role, role">
          <textarea rows={3} value={mapping} onChange={(e) => setMapping(e.target.value)} placeholder={"treasury = operator\npayroll-approvers = approver, payroll_approver"} />
        </Field>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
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
