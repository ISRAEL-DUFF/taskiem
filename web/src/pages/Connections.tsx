import { useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { ApiError, del, get, post, put, upload, type AuthField, type ConnectorInfo, type DriftFinding, type TenantConnector } from "../api";
import { useAdvanced, useAuth } from "../auth";
import {
  connectorOf,
  eventsInWords,
  alreadyConnected,
  canCheck,
  completeLabel, fieldsToComplete,
  keyFields,
  keyProblem,
  linkResult,
  modesOf,
  needsConnection,
  pollNote,
  saysOptional,
  signsInOnly,
  splitFields,
  unchecked,
  withMoneyLogWebhooks,
  type ConnectionWebhook,
  type MoneyLogWebhook,
} from "../lib/connections";
import { Help } from "../onboarding";
import { Badge, EmptyState, ErrorBox, Field, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { Icon } from "../icons";
import { faceClass, faceLetters } from "../lib/face";
import type { ConnectionName } from "../forms/ConnectionPicker";
import { Copy } from "./Forms";
import { KeyField } from "./KeyField";
import { MadeWebhooks } from "./MadeWebhooks";
import { StopConnector } from "./StopConnector";

interface Conn {
  id: string;
  environment: string;
  connector: string;
  name: string;
  auth_type: string;
  status: string;
  /** When the credentials stop working (an OAuth token's expiry), if known. */
  expires_at: string | null;
  created_at: string;
  last_used_at: string | null;
  /** What made the connection when it was not a person: taskiem:data_tables for the data tables project's. */
  provisioned_by: string | null;
  /** live or test, when the connector has modes (a Paystack key's start, iswallet's host). */
  mode?: string | null;
  /** "taskiem" for the wallet Taskiem holds for the business (decision 0052): no key of its own. */
  platform?: string;
  /** Subscriptions Taskiem keeps at the provider through this connection (a Xenibase webhook per workflow). */
  remote?: {
    subscriptions: number;
    health: string;
    problems: { workflow_id: string | null; environment: string; health: string; status_reason: string | null; last_error: string | null }[];
  };
  /** Addresses to set in the rail's dashboard so the money log hears this prod connection, workflow or not. */
  money_log_webhooks?: MoneyLogWebhook[];
  /** What the connection still needs from its service, in plain words (Paystack's Pay with Transfer turned on by its support). */
  notes?: string[];
}

/** The worst state of a connection's remote subscriptions, with what is wrong. */
function Remote({ remote }: { remote: Conn["remote"] }) {
  if (!remote) return <span className="hint">—</span>;
  const why = remote.problems.map((p) => `${p.environment}: ${p.health}${p.status_reason ? ` (${p.status_reason})` : ""}${p.last_error ? ` (${p.last_error})` : ""}`).join("\n");
  // A connection's own subscriptions (Taskiem subscribes it, as for
  // iswallet) are repaired by checking the connection; a workflow's by
  // publishing it again.
  const own = remote.problems.some((p) => p.workflow_id === null);
  const first = remote.problems.find((p) => p.status_reason || p.last_error);
  return (
    <span title={why || undefined}>
      <Badge value={remote.health} /> <span className="hint">{remote.subscriptions === 1 ? "1 webhook" : `${remote.subscriptions} webhooks`}</span>
      {first && <div className="hint">{first.status_reason ?? first.last_error}</div>}
      {remote.health !== "ok" && remote.health !== "pending" && (
        <div className="hint">{own ? "Press Check to repair it." : "Publish the workflow again to repair it."}</div>
      )}
    </span>
  );
}

export function Connections() {
  const { can } = useAuth();
  const manage = can("connection.manage");
  const advanced = useAdvanced();
  const list = useLoad(() => get<{ connections: Conn[] }>("/v1/connections"), []);
  const connectors = useLoad(() => get<{ connectors: ConnectorInfo[] }>("/v1/connectors"), []);
  const [adding, setAdding] = useState(false);
  const [completing, setCompleting] = useState<Conn | null>(null);
  const [removing, setRemoving] = useState<Conn | null>(null);
  const [changing, setChanging] = useState<Conn | null>(null);
  // One more of a service already connected: its window says so first.
  const [another, setAnother] = useState<ConnectorInfo | null>(null);
  const location = useLocation();
  const navigate = useNavigate();
  const back = linkResult(location.search);
  const linkable = connectors.data?.connectors.filter((c) => c.oauth_linkable) ?? [];
  const connect = useAction();
  const linked = back.linked ? list.data?.connections.find((c) => c.id === back.linked) : undefined;
  const linkedConnector = linked ? connectorOf(connectors.data?.connectors, linked.connector) : undefined;
  const toComplete = fieldsToComplete(linkedConnector) ?? [];
  const dismiss = () => void navigate("/connections", { replace: true });
  // A link from chat or a readiness fix: ?connect=paystack opens that
  // service's guided screen (N6).
  const connectID = new URLSearchParams(location.search).get("connect") ?? "";
  const returnTo = back.linked || back.error ? readReturn() : "";
  return (
    <>
      <PageHeader
        title="Connections"
        description="The accounts your workflows use at other services, one per environment. Credentials are encrypted when saved and never shown again."
        actions={
          manage && (
            <>
              {linkable.map((c) => (
                <button
                  key={c.ref}
                  className="primary"
                  disabled={connect.busy || !list.data}
                  onClick={() => (alreadyConnected(list.data?.connections ?? [], c.id, "prod").length > 0 ? setAnother(c) : void connect.run(() => startLink(c), false))}
                >
                  <Icon name="plus" />
                  Connect {c.name}
                </button>
              ))}
              <button className={linkable.length ? "" : "primary"} onClick={() => setAdding(true)}>
                <Icon name="plus" />
                New connection
              </button>
            </>
          )
        }
      />
      <Help topic="connections" />
      <ErrorBox error={list.error ?? connect.error} />
      {back.error && (
        <div className="notice" role="alert">
          {back.error}{" "}
          <button className="link" onClick={dismiss}>
            Dismiss
          </button>
        </div>
      )}
      {back.linked && linked && (
        <div className="notice" role="status" aria-live="polite">
          <strong>{linkedConnector?.name ?? linked.connector}</strong> is connected as <code>{linked.name}</code> in {linked.environment}
          {linked.expires_at ? <> until {fmtTime(linked.expires_at)}</> : null}.
          {toComplete.length > 0 && (
            <>
              {" "}
              {linked.connector === "xenibase" ? "Writes, functions and read_rows also need the project's secret key and data API URL. " : "It may also take: " + toComplete.map((f) => f.label).join(", ") + ". "}
              <button className="link" onClick={() => setCompleting(linked)}>
                Add them now
              </button>{" "}
              or later from the row.
            </>
          )}{" "}
          {returnTo ? (
            <Link to={returnTo} onClick={() => forgetReturn()}>
              Go back to what you were doing
            </Link>
          ) : (
            <button className="link" onClick={dismiss}>
              Dismiss
            </button>
          )}
        </div>
      )}
      {!list.data && !list.error && <Skeleton />}
      {list.data && list.data.connections.length === 0 && (
        <EmptyState
          icon="connections"
          action={
            <button className="primary" onClick={() => setAdding(true)}>
              Connect a service
            </button>
          }
        >
          A connection holds the credentials a workflow's steps use to reach a service, such as a bank or a messaging provider.
        </EmptyState>
      )}
      {list.data && list.data.connections.length > 0 && (
        <ul className="items" aria-label="Connections">
          {list.data.connections.map((c) => {
            const info = connectorOf(connectors.data?.connectors, c.connector);
            const fields = c.status !== "expired" && !c.platform && (fieldsToComplete(info)?.length ?? 0) > 0;
            return (
              <li key={c.id} className={c.id === back.linked ? "conn highlight" : "conn"} data-testid="connection">
                <span className={`list-icon ${faceClass(info?.name ?? c.connector, true)}`} aria-hidden="true">
                  {faceLetters(info?.name ?? c.connector)}
                </span>
                <div className="grow">
                  <div className="item-top">
                    <span className="title">{info?.name ?? c.connector}</span>
                    <Badge value={c.status !== "active" ? c.status : unchecked(info, c.auth_type) ? "not_checked" : "ok"} />
                    {c.mode === "test" && <span className="chip">Test: no real money</span>}
                  </div>
                  <span className="sub">
                    {c.provisioned_by === "taskiem:data_tables" ? (
                      <>
                        <Link to="/tables">Data tables</Link> ({c.name}, kept by Taskiem)
                      </>
                    ) : c.platform === "taskiem" ? (
                      <>
                        <Link to="/settings/payments">Your wallet with Taskiem</Link> ({c.name}, kept by Taskiem)
                      </>
                    ) : (
                      c.name
                    )}{" "}
                    · {c.environment} · {c.last_used_at ? `last used ${fmtTime(c.last_used_at)}` : "never used"} · added {fmtTime(c.created_at)}
                  </span>
                  {c.remote && (
                    <div className="sub">
                      <Remote remote={c.remote} />
                    </div>
                  )}
                  {(c.notes ?? []).map((n) => (
                    <div key={n} className="sub" data-testid="connection-note">
                      {n}
                    </div>
                  ))}
                  {!c.provisioned_by && (
                    <span className="conn-actions">
                      {!c.platform && info && c.auth_type === "oauth2" && info.oauth_linkable && (
                        <button className={c.status === "active" ? "" : "primary"} disabled={connect.busy} onClick={() => void connect.run(() => startAgain(c.id), false)}>
                          Connect again
                        </button>
                      )}
                      {!c.platform && info && c.auth_type !== "oauth2" && keyFields(info).length > 0 && <button onClick={() => setChanging(c)}>Change the key</button>}
                      {fields && <button onClick={() => setCompleting(c)}>{completeLabel(info)}</button>}
                      {c.status === "active" && <CheckConnection id={c.id} />}
                      <button onClick={() => setRemoving(c)}>Disconnect</button>
                    </span>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {list.data && <MoneyLogWebhooks conns={withMoneyLogWebhooks(list.data.connections)} connectors={connectors.data?.connectors} />}
      {adding && connectors.data && (
        <NewConnection connectors={connectors.data.connectors} onClose={() => setAdding(false)} onDone={() => (setAdding(false), list.reload())} onLink={startLink} />
      )}
      {another && (
        <NewConnection connectors={[another]} preset={{ connector: another.id, environment: "prod", name: "" }} onClose={() => setAnother(null)} onDone={() => (setAnother(null), list.reload())} onLink={startLink} />
      )}
      {changing && (
        <ChangeKey
          conn={changing}
          connector={connectorOf(connectors.data?.connectors, changing.connector)}
          onClose={() => setChanging(null)}
          onDone={() => (setChanging(null), list.reload())}
        />
      )}
      {!adding && connectID && connectors.data?.connectors.some((c) => c.id === connectID) && (
        <NewConnection
          connectors={connectors.data.connectors}
          preset={{ connector: connectID, environment: "prod", name: "" }}
          onClose={dismiss}
          onDone={() => (dismiss(), list.reload())}
          onLink={startLink}
        />
      )}
      {completing && (
        <CompleteConnection
          conn={completing}
          fields={fieldsToComplete(connectorOf(connectors.data?.connectors, completing.connector)) ?? []}
          onClose={() => setCompleting(null)}
          onDone={() => (setCompleting(null), dismiss(), list.reload())}
        />
      )}
      {removing && <Disconnect conn={removing} connector={connectorOf(connectors.data?.connectors, removing.connector)} onClose={() => setRemoving(null)} onDone={() => (setRemoving(null), list.reload())} />}
      <Drift />
      {advanced && <OwnConnectors onChange={connectors.reload} />}
    </>
  );
}

/** Starts connecting a connector by OAuth: the API records the request
 * and the browser goes to the provider's consent page, which sends it
 * back to this page with ?linked= or ?error=. */
const RETURN_KEY = "taskiem.connect.return";

/** Where to go back after connecting by OAuth (the provider sends the
 * browser to the Connections page): the page that asked, kept for the tab. */
function readReturn(): string {
  try {
    const v = sessionStorage.getItem(RETURN_KEY) ?? "";
    return v.startsWith("/") && !v.startsWith("//") ? v : "";
  } catch {
    return "";
  }
}

function forgetReturn() {
  try {
    sessionStorage.removeItem(RETURN_KEY);
  } catch {
    // storage refused: nothing to forget
  }
}

/** Signs in again for a saved connection: the same one, with its name,
 * moves onto the new access when the browser comes back. */
async function startAgain(connection: string) {
  forgetReturn();
  const out = await post<{ url: string }>("/v1/connections/oauth/start", { connection });
  window.location.assign(out.url);
}

export async function startLink(c: ConnectorInfo, environment = "prod", name = "", mode = "") {
  try {
    if (!window.location.pathname.startsWith("/connections")) sessionStorage.setItem(RETURN_KEY, window.location.pathname + window.location.search);
    else sessionStorage.removeItem(RETURN_KEY);
  } catch {
    // storage refused: the person comes back to Connections
  }
  // A connector with modes is linked in the one chosen, else the first this
  // Taskiem can link (QuickBooks: live, or only the sandbox on a test server).
  const m = mode || c.oauth_modes?.[0] || undefined;
  const out = await post<{ url: string }>("/v1/connections/oauth/start", { connector: c.ref, environment, name, mode: m });
  window.location.assign(out.url);
}

/** Adds the fields a saved connection still wants (Xenibase: the secret
 * key and data API URL; Moniepoint POS: the webhook secret), keeping the rest. */
function CompleteConnection({ conn, fields, onClose, onDone }: { conn: Conn; fields: NonNullable<ConnectorInfo["auth"]["fields"]>; onClose: () => void; onDone: () => void }) {
  const [creds, setCreds] = useState<Record<string, string>>({});
  const act = useAction();
  const given = Object.fromEntries(Object.entries(creds).filter(([, v]) => v !== ""));
  return (
    <Modal title={`Add to ${conn.name}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => (await put(`/v1/connections/${conn.id}/credentials`, { credentials: given }), onDone()), "Credentials saved");
        }}
      >
        <p className="hint">The fields you leave empty are not changed.</p>
        {fields.map((f) => (
          <KeyField key={f.key} field={{ ...f, required: false }} optional={false} value={creds[f.key] ?? ""} onChange={(v) => setCreds({ ...creds, [f.key]: v })} />
        ))}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || Object.keys(given).length === 0}>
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

/** Changes the key of a saved connection, or adds what was left out, in
 * place: its name and what uses it stay. The service is asked about the
 * new details first; the old ones go only when it accepts them. */
function ChangeKey({ conn, connector, onClose, onDone }: { conn: Conn; connector: ConnectorInfo | undefined; onClose: () => void; onDone: () => void }) {
  const [creds, setCreds] = useState<Record<string, string>>({});
  const act = useAction();
  const service = connector?.name ?? conn.connector;
  const fields = keyFields(connector);
  const problems = Object.fromEntries(fields.map((f) => [f.key, keyProblem(f, creds[f.key] ?? "", conn.mode ?? "")]));
  const given = Object.fromEntries(Object.entries(creds).filter(([, v]) => v !== ""));
  return (
    <Modal title={`Change the key of ${service} (${conn.name})`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => (await put(`/v1/connections/${conn.id}/credentials`, { credentials: given, check: true }), onDone()), "Key changed");
        }}
      >
        <p>
          Fill in only what changes: a box you leave empty keeps what is saved. The connection keeps its name, so everything that uses it carries on.{" "}
          {canCheck(connector) ? `Taskiem asks ${service} about the new details first, and keeps the old ones if it does not accept them.` : `Taskiem cannot ask ${service} if the details are right, so copy them with care.`}
        </p>
        {fields.map((f) => (
          <KeyField key={f.key} field={{ ...f, required: false }} optional={false} value={creds[f.key] ?? ""} problem={problems[f.key]} onChange={(v) => setCreds((old) => ({ ...old, [f.key]: v }))} />
        ))}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || Object.keys(given).length === 0 || Object.values(problems).some(Boolean)}>
            {act.busy ? "Checking…" : canCheck(connector) ? "Check and save" : "Save"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Asks the service whether this connection's saved details still work,
 * and, for a rail that issues account numbers through partners, which can. */
function CheckConnection({ id }: { id: string }) {
  const act = useAction();
  const [said, setSaid] = useState<{ ok: boolean; message?: string; partners?: string[] }>();
  return (
    <>
      <button onClick={() => void act.run(async () => setSaid(await post(`/v1/connections/${id}/check`)), false)} disabled={act.busy}>
        {act.busy ? "Checking…" : "Check"}
      </button>
      <ErrorBox error={act.error} />
      {said && (
        <span className={said.ok ? "sub" : "sub warn"} role="status" data-testid="connection-check">
          {said.message}
          {said.partners && (said.partners.length > 0 ? ` Can issue account numbers through ${said.partners.join(", ")}.` : " No partner can issue account numbers in naira yet.")}
        </span>
      )}
    </>
  );
}

/** Removes a connection. One a deployed workflow names is refused with
 * the workflows, and may be removed anyway. */
function Disconnect({ conn, connector, onClose, onDone }: { conn: Conn; connector: ConnectorInfo | undefined; onClose: () => void; onDone: () => void }) {
  const act = useAction();
  const [uses, setUses] = useState<{ id: string; name: string; environment: string }[] | null>(null);
  const [pays, setPays] = useState<string[]>([]);
  const remove = (force: boolean) =>
    void act.run(async () => {
      try {
        await del(`/v1/connections/${conn.id}${force ? "?force=true" : ""}`);
        onDone();
      } catch (e) {
        if (e instanceof ApiError && e.status === 409 && e.body.code === "in_use") {
          setUses((e.body.workflows as { id: string; name: string; environment: string }[]) ?? []);
          setPays((e.body.payments as string[] | null) ?? []);
          return;
        }
        throw e;
      }
    }, "Connection deleted");
  return (
    <Modal title={`Disconnect ${conn.name}`} onClose={onClose}>
      <p>
        Removes the {connector?.name ?? conn.connector} connection <code>{conn.name}</code> in {conn.environment} and its key. If anything still uses it, Taskiem names it here before removing it.
        {conn.auth_type === "oauth2" && <> The token is also revoked at {connector?.name ?? "the provider"}.</>}
      </p>
      {uses && (
        <div className="notice" role="alert">
          {uses.length > 0 && (
            <>
              These live workflows use it. They will fail at that step:
              <ul>
                {uses.map((u) => (
                  <li key={u.id}>
                    <Link to={`/workflows/${u.id}`}>{u.name}</Link> <span className="hint">({u.environment})</span>
                  </li>
                ))}
              </ul>
            </>
          )}
          {pays.length > 0 && (
            <>
              Customers pay you through it:
              <ul>
                {pays.map((x) => (
                  <li key={x}>{x}</li>
                ))}
              </ul>
            </>
          )}
          To change its key or sign in again, press Cancel and use the connection&apos;s own button: nothing stops then.
        </div>
      )}
      <ErrorBox error={act.error} />
      <div className="toolbar">
        {uses ? (
          <button className="danger" disabled={act.busy} onClick={() => remove(true)}>
            Disconnect anyway
          </button>
        ) : (
          <button className="danger" disabled={act.busy} onClick={() => remove(false)}>
            Disconnect
          </button>
        )}
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** Where to paste each rail connection's address so the money log hears
 * every payment on it, even when no workflow uses it (decision 0045). */
function MoneyLogWebhooks({ conns, connectors }: { conns: Conn[]; connectors: ConnectorInfo[] | undefined }) {
  if (conns.length === 0) return null;
  return (
    <section className="card" style={{ marginTop: 24 }} aria-labelledby="money-log-webhooks">
      <h2 id="money-log-webhooks">Webhook for the money log</h2>
      <p className="hint">Paste each address into the service's dashboard, and Taskiem records every payment and transfer on the account in the money log, whether or not a workflow uses it.</p>
      {conns.map((c) => {
        const service = connectorOf(connectors, c.connector)?.name ?? c.connector;
        return (
          <div key={c.id} style={{ marginTop: 16 }}>
            <h3>
              {service} <span className="hint">({c.name})</span>
            </h3>
            {(c.money_log_webhooks ?? []).map((h) => (
              <div key={h.trigger} style={{ marginTop: 8 }}>
                <strong>{h.title}</strong>
                <div className="email-address" style={{ marginTop: 4 }}>
                  <code>{h.url}</code>
                  <Copy text={h.url} label={`Copy the ${h.title} address for ${service} (${c.name})`} />
                </div>
                <p className="hint">
                  Carries {eventsInWords(h.events)}. {h.verification} {pollNote(h.poll_minutes)}
                </p>
                <p>Where to paste it: {h.where}</p>
              </div>
            ))}
          </div>
        );
      })}
    </section>
  );
}

/** Contract drift: providers answering in shapes their manifests do not declare. */
function Drift() {
  const list = useLoad(() => get<{ drift: DriftFinding[] }>("/v1/connector-drift"), []);
  const act = useAction();
  if (!list.data || list.data.drift.length === 0) return null;
  const open = list.data.drift.filter((d) => !d.acknowledged_at).length;
  return (
    <section className="card" style={{ marginTop: 24 }}>
      <h2>Contract drift {open > 0 && <Badge value={`${open} new`} />}</h2>
      <p className="hint">A provider answered in a shape its connector does not declare. Runs carried on with what the provider said; check that the workflows using these fields still do the right thing.</p>
      <ErrorBox error={list.error ?? act.error} />
      <table>
        <thead>
          <tr>
            <th>Connector</th>
            <th>Action</th>
            <th>Field</th>
            <th>Expected</th>
            <th>Seen</th>
            <th>Times</th>
            <th>Last</th>
            <th><span className="sr-only">Actions</span></th>
          </tr>
        </thead>
        <tbody>
          {list.data.drift.map((d) => (
            <tr key={[d.connector, d.version, d.action, d.path, d.kind].join(" ")}>
              <td>
                {d.connector} <span className="hint">{d.version}</span>
              </td>
              <td>{d.action}</td>
              <td>
                <code>{d.path}</code>
              </td>
              <td>{d.kind === "missing" ? "present" : d.expected}</td>
              <td>{d.kind === "missing" ? "absent" : d.observed}</td>
              <td>{d.occurrences}</td>
              <td>{d.last_run_id ? <Link to={`/runs/${d.last_run_id}`}>{fmtTime(d.last_seen)}</Link> : fmtTime(d.last_seen)}</td>
              <td>
                {d.acknowledged_at ? (
                  <span className="hint">seen by {d.acknowledged_by_name || "a member"}</span>
                ) : (
                  <button
                    disabled={act.busy}
                    onClick={() =>
                      void act.run(async () => (await post("/v1/connector-drift/acknowledge", { connector: d.connector, version: d.version, action: d.action, path: d.path, kind: d.kind }), list.reload()), "Marked as seen")
                    }
                  >
                    Acknowledge
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

/** The tenant's own WebAssembly connectors (docs/connector-sdk.md). */
function OwnConnectors({ onChange }: { onChange: () => void }) {
  const { can } = useAuth();
  const list = useLoad(() => get<{ connectors: TenantConnector[] }>("/v1/tenant-connectors"), []);
  const [manifest, setManifest] = useState<File | null>(null);
  const [module, setModule] = useState<File | null>(null);
  const [stopping, setStopping] = useState<TenantConnector | null>(null);
  const act = useAction();
  const manage = can("connector.manage");
  // The version that takes over when the active one is disabled.
  const next = (c: TenantConnector) => c.active && list.data?.connectors.some((o) => o.ref === c.ref && o.version !== c.version && !o.disabled_at);
  const changed = () => (list.reload(), onChange());
  return (
    <section className="card" style={{ marginTop: 24 }}>
      <h2>Your connectors</h2>
      <p className="hint">
        Connectors your team writes, compiled to WebAssembly. Each call runs isolated, reaching only the hosts its manifest names. Ids start with <code>x_</code>; a version never changes once uploaded.
      </p>
      <ErrorBox error={list.error ?? act.error} />
      {list.data && list.data.connectors.length === 0 && <div className="empty">None uploaded.</div>}
      {list.data && list.data.connectors.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>Connector</th>
              <th>Version</th>
              <th>Module</th>
              <th>Uploaded</th>
              <th>State</th>
              {manage && <th><span className="sr-only">Actions</span></th>}
            </tr>
          </thead>
          <tbody>
            {list.data.connectors.map((c) => (
              <tr key={c.id + c.version}>
                <td>{c.ref}</td>
                <td>{c.version}</td>
                <td>
                  <code title={c.digest}>{c.digest.slice(0, 12)}</code>
                </td>
                <td>
                  {fmtTime(c.uploaded_at)} by {c.uploaded_by_name || "a member"}
                </td>
                <td>
                  <Badge value={c.disabled_at ? "disabled" : c.active ? "active" : "superseded"} />
                </td>
                {manage && (
                  <td>
                    {!c.disabled_at && (
                      <button disabled={act.busy} onClick={() => setStopping(c)}>
                        Disable
                      </button>
                    )}
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {stopping && (
        <StopConnector
          title={`Disable ${stopping.id} ${stopping.version}?`}
          says={`This is for good: a disabled version cannot be turned on again, or uploaded again.${next(stopping) ? " Your newest version before it takes its place." : ""}`}
          uses={!stopping.active ? [] : next(stopping) ? undefined : stopping.used_by}
          action="Disable"
          done="Connector disabled"
          run={async () => (await post(`/v1/tenant-connectors/${stopping.id}/${stopping.version}/disable`), changed())}
          onClose={() => setStopping(null)}
        />
      )}
      {manage && (
        <form
          className="row"
          style={{ marginTop: 12, alignItems: "flex-end" }}
          onSubmit={(e) => {
            e.preventDefault();
            if (!manifest || !module) return;
            const form = new FormData();
            form.append("manifest", manifest);
            form.append("module", module);
            void act.run(async () => {
              await upload("/v1/tenant-connectors", form);
              setManifest(null);
              setModule(null);
              (e.target as HTMLFormElement).reset();
              changed();
            }, "Connector uploaded");
          }}
        >
          <Field label="Manifest (.yaml)">
            <input type="file" accept=".yaml,.yml,.json" onChange={(e) => setManifest(e.target.files?.[0] ?? null)} />
          </Field>
          <Field label="Module (.wasm)">
            <input type="file" accept=".wasm" onChange={(e) => setModule(e.target.files?.[0] ?? null)} />
          </Field>
          <button className="primary" disabled={act.busy || !manifest || !module}>
            Upload
          </button>
        </form>
      )}
    </section>
  );
}

/**
 * A new connection, as a guided screen (no-technical-steps N2): one click
 * where the service allows it; otherwise each value with where to find it,
 * checked as it is pasted and by the service before anything is saved.
 * With preset (a workflow's need: its connector id, environment and name)
 * the service, environment and name are fixed, so nothing has to match.
 */
export function NewConnection({
  connectors: all,
  onClose,
  onDone,
  onLink,
  preset,
}: {
  connectors: ConnectorInfo[];
  onClose: () => void;
  onDone: () => void;
  onLink: (c: ConnectorInfo, environment: string, name: string, mode?: string) => Promise<void>;
  preset?: { connector: string; environment: string; name: string };
}) {
  // Taskiem's own parts (Bills, Stock...) have nothing to connect.
  const connectors = all.filter(needsConnection);
  const [ref, setRef] = useState((preset && connectors.find((x) => x.id === preset.connector)?.ref) ?? connectors[0]?.ref ?? "");
  const [env, setEnv] = useState(preset?.environment ?? "prod");
  const advanced = useAdvanced();
  const [name, setName] = useState(preset?.name ?? "");
  const [creds, setCreds] = useState<Record<string, string>>({});
  const c = connectors.find((x) => x.ref === ref);
  const modes = modesOf(c);
  const [mode, setMode] = useState("");
  const chosen = mode || modes.find((m) => m.available)?.mode || "";
  const [paste, setPaste] = useState(false);
  // Addresses carrying a token Taskiem made for the connection just saved.
  const [made, setMade] = useState<ConnectionWebhook[]>([]);
  const act = useAction();
  const { main, more } = splitFields(c);
  const linkable = !!c?.auth.oauth2 && !!c.oauth_linkable;
  // Linking in a mode needs this Taskiem's OAuth client for it.
  const linkModes = modes.filter((m) => c?.oauth_modes?.includes(m.mode));
  const linkMode = (linkModes.some((m) => m.mode === mode) ? mode : "") || linkModes[0]?.mode || "";
  const problems = Object.fromEntries((c?.auth.fields ?? []).map((f) => [f.key, keyProblem(f, creds[f.key] ?? "", chosen)]));
  const blocked = Object.values(problems).some(Boolean);
  const field = (f: AuthField) => (
    <KeyField key={`${ref}.${f.key}`} field={f} optional={saysOptional(c, f)} value={creds[f.key] ?? ""} problem={problems[f.key]} onChange={(v) => setCreds((old) => ({ ...old, [f.key]: v }))} />
  );
  // Another connection to the same service, or none yet.
  const names = useLoad(() => get<{ connections: ConnectionName[] }>("/v1/connection-names"), []);
  const there = c && !preset?.name ? alreadyConnected(names.data?.connections ?? [], c.id, env) : [];
  // Signing in only, and this Taskiem is not set up for it: no box would help.
  const closed = signsInOnly(c) && !linkable;
  if (made.length > 0)
    return (
      <Modal title={`${c?.name ?? "The service"} is connected`} onClose={onDone}>
        <MadeWebhooks service={c?.name ?? "the service"} hooks={made} />
        <div className="toolbar">
          <button type="button" className="primary" onClick={onDone}>
            Done
          </button>
        </div>
      </Modal>
    );
  return (
    <Modal title={c ? `Connect ${c.name}` : "Connect a service"} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const out = await post<{ webhooks?: ConnectionWebhook[] }>("/v1/connections", {
              connector: ref,
              environment: env,
              name: name || undefined,
              credentials: creds,
              mode: chosen || undefined,
              check: true,
            });
            if (out?.webhooks?.length) setMade(out.webhooks);
            else onDone();
          }, there.length > 0 ? `Connected: there are now ${there.length + 1} ${c?.name} connections` : "Connected");
        }}
      >
        {!preset && (
          <Field label="Service">
            <select value={ref} onChange={(e) => (setRef(e.target.value), setCreds({}), setMode(""), setPaste(false))}>
              {connectors.map((x) => (
                <option key={x.ref} value={x.ref}>
                  {x.name}
                </option>
              ))}
            </select>
          </Field>
        )}
        {c && there.length > 0 && (
          <div className="notice" data-testid="second-connection">
            <strong>
              {c.name} is already connected as {there.map((x) => x.name).join(", ")}.
            </strong>{" "}
            This makes one more, with its own name. If the key changed or the sign-in ended, close this and use that connection&apos;s own button on Connections instead. With two, a
            workflow that does not say which one it uses stops at that step until you choose.
          </div>
        )}
        {c && closed && (
          <div className="notice" data-testid="cannot-connect">
            {c.name} is connected by signing in, and that is not set up on this Taskiem yet. There is nothing to paste: ask Taskiem&apos;s support to turn it on.
          </div>
        )}
        {c?.auth.oauth2 && !closed && (
          <div className="notice">
            {linkable ? (
              <>
                <p style={{ marginTop: 0 }}>Connect {c.name} with one click: you sign in there and approve, and nothing is copied.</p>
                {!paste && modes.length > 1 && linkModes.length > 0 && (
                  <fieldset className="choice">
                    <legend>Which kind?</legend>
                    {modes.map((m) => (
                      <label key={m.mode} className="inline">
                        <input type="radio" name="link-mode" checked={linkMode === m.mode} disabled={!linkModes.includes(m)} onChange={() => setMode(m.mode)} />
                        {m.label}
                        {!linkModes.includes(m) && <span className="hint"> (not set up on this Taskiem yet)</span>}
                      </label>
                    ))}
                  </fieldset>
                )}
                <button type="button" className="primary" disabled={act.busy} onClick={() => void act.run(() => onLink(c, env, name, linkMode), false)}>
                  Connect {c.name}
                </button>{" "}
                {!paste && !signsInOnly(c) && main.length + more.length > 0 && (
                  <button type="button" className="link" onClick={() => setPaste(true)}>
                    Paste details instead
                  </button>
                )}
              </>
            ) : (
              <>One-click connecting to {c.name} is not set up on this Taskiem yet, so paste its details below.</>
            )}
          </div>
        )}
        {!closed && (!linkable || paste) && (
          <>
            {c && !canCheck(c) && <p className="hint">Taskiem cannot ask {c.name} if these are right, so copy them with care: the first step that uses them is the test.</p>}
            {modes.length > 1 && (
              <fieldset className="choice">
                <legend>Which kind?</legend>
                {modes.map((m) => (
                  <label key={m.mode} className="inline">
                    <input type="radio" name="mode" checked={chosen === m.mode} disabled={!m.available} onChange={() => setMode(m.mode)} />
                    {m.label}
                    {!m.available && <span className="hint"> (not set up on this Taskiem yet)</span>}
                  </label>
                ))}
              </fieldset>
            )}
            {main.map(field)}
          </>
        )}
        <details hidden={closed || (!!preset && (linkable && !paste || more.length === 0))}>
          <summary>More options</summary>
          {(!linkable || paste) && more.map(field)}
          {!preset && (
            <div className="row">
              <Field label="Name" hint="Leave it empty: it is called main, which templates and the AI use.">
                <input value={name} placeholder="main" onChange={(e) => setName(e.target.value)} />
              </Field>
              {advanced && (
                <Field label="Environment">
                  <select value={env} onChange={(e) => setEnv(e.target.value)}>
                    <option value="prod">prod (the real one)</option>
                    <option value="dev">dev (for trying things)</option>
                  </select>
                </Field>
              )}
            </div>
          )}
        </details>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          {!closed && (!linkable || paste) && (
            <button type="submit" className="primary" disabled={act.busy || blocked}>
              {act.busy ? "Checking…" : canCheck(c) ? "Check and save" : "Save"}
            </button>
          )}
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}
