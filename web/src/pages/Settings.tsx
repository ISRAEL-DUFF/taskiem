import { plainValue, showValue } from "../lib/values";
import { useState } from "react";
import { Link } from "react-router-dom";
import { del, get, post, put, type GitConnection, type GitSync } from "../api";
import { useAdvanced, useAuth } from "../auth";
import { EnvSelect, useEnvironments } from "../environments";
import { ErrorBox, Field, JsonInput, PageHeader, fmtTime, useAction, useLoad, PasswordInput } from "../ui";
import { WhatsAppNumber } from "./WhatsAppNumber";
import { PeopleYouMessage } from "./PeopleYouMessage";
import { USSDChannels } from "./USSDChannels";
import { Help } from "../onboarding";
import { proof } from "../passkeys";
import { SchoolsSwitch } from "./Schools";
import { setChatTools } from "../lib/useChatTools";
import { AIPhotoReadingSwitch } from "./AIPhotoReading";

interface Secret {
  environment: string;
  name: string;
  created_by: string;
  updated_at: string;
  last_used_at: string | null;
}
interface Variable {
  environment: string;
  name: string;
  value: unknown;
  updated_at: string;
}

/** The Advanced switch: owners and admins show the technical parts. */
function AdvancedSwitch() {
  const { me, refresh } = useAuth();
  const act = useAction();
  return (
    <div className="card">
      <h2 style={{ marginTop: 0 }}>Advanced</h2>
      <label>
        <input
          type="checkbox"
          checked={!!me?.advanced}
          disabled={act.busy}
          onChange={(e) => void act.run(async () => (await put("/v1/settings/advanced", { advanced: e.target.checked }), await refresh()), "Saved")}
        />{" "}
        Show the technical parts
      </label>
      <p className="hint">For someone who builds workflows by hand: a blank canvas, formulas, the test environment and your own connectors. Everyone in the business sees the same.</p>
      <ErrorBox error={act.error} />
    </div>
  );
}

/** Chat tools (docs/spec/chat-tools.md): a message goes to the businesses
 * it names, and @Taskiem calls Taskiem. Owners and admins turn it on for
 * everyone. */
function ChatToolsSwitch() {
  const view = useLoad(() => get<{ chat_tools: boolean }>("/v1/settings/chat-tools"), []);
  const act = useAction();
  // What was just chosen shows at once; the saved value once it is back.
  const [chosen, setChosen] = useState<boolean | null>(null);
  const on = chosen ?? !!view.data?.chat_tools;
  return (
    <div className="card">
      <h2 style={{ marginTop: 0 }}>Chat tools</h2>
      <label>
        <input
          type="checkbox"
          checked={on}
          disabled={act.busy || !view.data}
          onChange={(e) => {
            const next = e.target.checked;
            setChosen(next);
            void act.run(async () => {
              try {
                await put("/v1/settings/chat-tools", { chat_tools: next });
                setChatTools(next);
              } catch (err) {
                setChosen(null);
                throw err;
              }
            }, "Saved");
          }}
        />{" "}
        Name a business to message it
      </label>
      <p className="hint">
        On WhatsApp, Telegram, Slack and in your Taskiem chat, a message naming linked businesses goes straight to them. Write @Taskiem to ask Taskiem instead. Everyone in the business gets the same.
      </p>
      <ErrorBox error={act.error ?? view.error} />
    </div>
  );
}

interface SecurityView {
  require_admin_passkeys: boolean;
  admins_without_passkey: number;
  you_have_passkey: boolean;
  deployment_requires: boolean;
  can_change: boolean;
  /** The owner's switch: who must have a second way to sign in. */
  require_second_way: SecondWayScope;
  second_way_grace_days: number;
  second_way_due_at?: string;
  members_without_second_way: number;
  you_have_second_way: boolean;
}

type SecondWayScope = "off" | "privileged" | "everyone";

const secondWayWords: Record<SecondWayScope, string> = {
  off: "Nobody has to (each person chooses)",
  privileged: "People who can pay, approve, publish or manage members",
  everyone: "Everyone",
};

/** "Require a second way to sign in" (the founder's decision of 11
 * December 2026): optional by default. An owner may ask it of the people
 * who can pay, approve, publish or manage members, or of everyone. After
 * the days of grace, someone with no passkey or authenticator app cannot
 * do those things until they add one. */
function SecondWay({ v, reload }: { v: SecurityView; reload: () => void }) {
  const { me } = useAuth();
  const [scope, setScope] = useState<SecondWayScope>(v.require_second_way);
  const [typed, setTyped] = useState("");
  const act = useAction();
  const f = me?.factors;
  const changed = scope !== v.require_second_way;
  return (
    <>
      <h3>Require a second way to sign in</h3>
      <p className="hint">
        A second way is a passkey or an authenticator app. With it, a code to someone's phone number is not enough to act as them. Once you turn this on, people have{" "}
        {v.second_way_grace_days} days to add one. After that, anyone it covers who has none cannot pay, approve, publish or manage members here until they add one.{" "}
        {v.members_without_second_way > 0 &&
          `${v.members_without_second_way} ${v.members_without_second_way === 1 ? "person has" : "people have"} none yet${v.require_second_way === "off" ? " among those who can pay, approve, publish or manage members." : "."}`}
        {v.second_way_due_at && ` The days of grace end ${fmtTime(v.second_way_due_at)}.`}
      </p>
      {!v.can_change ? (
        <p>
          <strong>Now:</strong> {secondWayWords[v.require_second_way]}
        </p>
      ) : (
        <form
          className="row"
          style={{ alignItems: "flex-end", flexWrap: "wrap" }}
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await put("/v1/settings/security", { require_second_way: scope, ...(await proof(f, typed, "business.require_second_way")) });
              setTyped("");
              reload();
            }, "Saved");
          }}
        >
          <Field label="Who must have one">
            <select value={scope} onChange={(e) => setScope(e.target.value as SecondWayScope)} data-testid="second-way-scope">
              {(Object.keys(secondWayWords) as SecondWayScope[]).map((k) => (
                <option key={k} value={k}>
                  {secondWayWords[k]}
                </option>
              ))}
            </select>
          </Field>
          {changed && !f?.passkey && f?.totp && (
            <Field label="Authenticator code">
              <input type="text" inputMode="numeric" value={typed} onChange={(e) => setTyped(e.target.value)} required />
            </Field>
          )}
          {changed && !f?.passkey && !f?.totp && f?.password && (
            <Field label="Your password">
              <PasswordInput autoComplete="current-password" value={typed} onChange={(e) => setTyped(e.target.value)} required />
            </Field>
          )}
          <button className="primary" type="submit" disabled={act.busy || !changed || (scope !== "off" && !v.you_have_second_way)}>
            Save
          </button>
        </form>
      )}
      {v.can_change && scope !== "off" && !v.you_have_second_way && (
        <p className="hint">Add a passkey or an authenticator app of your own first, on your Account page.</p>
      )}
      <ErrorBox error={act.error} />
    </>
  );
}

/** Security: whether the business requires passkeys for its
 * administrators (docs/spec/optional-passkeys.md §5). Owners change it,
 * confirming as for a factor change; turning it on needs a passkey of
 * their own. */
function Security() {
  const { me } = useAuth();
  const view = useLoad(() => get<SecurityView>("/v1/settings/security"), []);
  const [typed, setTyped] = useState("");
  const act = useAction();
  const v = view.data;
  if (!v) return <ErrorBox error={view.error} />;
  const f = me?.factors;
  const needsTyped = !f?.passkey && (f?.totp || f?.password);
  const on = v.require_admin_passkeys;
  return (
    <div className="card">
      <h2 style={{ marginTop: 0 }}>Security</h2>
      <p>
        <strong>Require passkeys for administrators:</strong> {on ? "on" : "off"}
      </p>
      <p className="hint">
        {on
          ? "Owners and administrators of this business sign in with a passkey: your device's fingerprint, face or PIN."
          : "Owners and administrators may sign in with a password or their chat. Turn this on so they must use a passkey."}{" "}
        {v.admins_without_passkey > 0 &&
          `${v.admins_without_passkey} ${v.admins_without_passkey === 1 ? "administrator has" : "administrators have"} no passkey yet${on ? "; they are asked to add one when they next sign in." : "."}`}
      </p>
      {v.deployment_requires && <p className="hint">This Taskiem requires passkeys for every administrator, whatever this setting.</p>}
      <ErrorBox error={act.error} />
      {v.can_change && !on && !v.you_have_passkey ? (
        <p className="hint">Add a passkey of your own first, on your Account page.</p>
      ) : (
        v.can_change && (
          <form
            className="row"
            style={{ alignItems: "flex-end", flexWrap: "wrap" }}
            onSubmit={(e) => {
              e.preventDefault();
              void act.run(async () => {
                await put("/v1/settings/security", { require_admin_passkeys: !on, ...(await proof(f, typed, "business.require_passkeys")) });
                setTyped("");
                view.reload();
              }, "Saved");
            }}
          >
            {needsTyped && (
              <Field label={f?.totp ? "Authenticator code" : "Your password"}>
                {f?.totp ? (
                  <input type="text" inputMode="numeric" value={typed} onChange={(e) => setTyped(e.target.value)} required />
                ) : (
                  <PasswordInput autoComplete="current-password" value={typed} onChange={(e) => setTyped(e.target.value)} required />
                )}
              </Field>
            )}
            <button className={on ? "" : "primary"} type="submit" disabled={act.busy}>
              {on ? "Turn off" : "Turn on"}
            </button>
          </form>
        )
      )}
      <SecondWay v={v} reload={view.reload} />
    </div>
  );
}

export function Settings() {
  const { can, me } = useAuth();
  const advanced = useAdvanced();
  const [env, setEnv] = useState("prod");
  return (
    <>
      <PageHeader
        title="Secrets &amp; settings"
        description="Your environments and the secrets and variables workflows read in each of them."
        actions={<EnvSelect value={env} onChange={setEnv} />}
      />
      <div className="card" data-testid="settings-saved">
        <h2 style={{ marginTop: 0 }}>Saved</h2>
        <p className="hint">Accounts your business pays or shares, saved once and called up by name, like @bayo.</p>
        <Link className="button" to="/settings/saved">
          Open saved accounts
        </Link>
      </div>
      <div className="card" data-testid="settings-voice">
        <h2 style={{ marginTop: 0 }}>Voice</h2>
        <p className="hint">Talking to Taskiem: whether the microphone is on, what is recorded at once, and how long recordings are kept.</p>
        <Link className="button" to="/settings/voice">
          Open voice
        </Link>
      </div>
      {can("member.manage") && <AdvancedSwitch />}
      {can("member.manage") && <ChatToolsSwitch />}
      <AIPhotoReadingSwitch />
      {(can("order.handle") || can("storefront.manage")) && (
        <div className="card" data-testid="settings-customer-chats">
          <h2 style={{ marginTop: 0 }}>Customer chats</h2>
          <p className="hint">Your chat link and its QR code, whether you take chats, and what happens when nobody answers.</p>
          <Link className="button" to="/settings/customers">
            Open customer chats
          </Link>
        </div>
      )}
      {can("storefront.manage") && (
        <div className="card" data-testid="settings-discover">
          <h2 style={{ marginTop: 0 }}>Discover</h2>
          <p className="hint">Whether customers find you in the Taskiem app, and what your listing shows them.</p>
          <Link className="button" to="/settings/discover">
            Open Discover
          </Link>
        </div>
      )}
      {can("member.manage") && <Security />}
      {me?.roles.includes("owner") && <SchoolsSwitch />}
      {advanced && <Environments editable={can("secret.manage")} />}
      {can("secret.manage") && <Secrets env={env} />}
      <Variables env={env} editable={can("secret.manage")} />
      {advanced && can("secret.manage") && <Egress env={env} />}
      {advanced && can("git.manage") && <Git env={env} />}
      {can("workflow.read") && <PeopleYouMessage />}
      {can("secret.manage") && <WhatsAppNumber />}
      {can("secret.manage") && <USSDChannels />}
      <Governance />
      <PlanLimits />
    </>
  );
}

interface LimitsView {
  limits: Record<string, number>;
  overrides: Record<string, number>;
  usage: {
    runs_today: number;
    runs_this_month: number;
    running_runs: number;
    queued_runs: number;
    workflows: number;
    secrets: number;
    connections: number;
    whatsapp_templates_this_month?: { sent: number; by_category: Record<string, number>; overage: number; blocked: number };
    container_seconds_this_month?: number;
  };
  recent_hits: { limit: string; day: string; hits: number }[];
  help: Record<string, string>;
}

/** The plan's limits and what the tenant uses of them (read-only: operators set them). */
function PlanLimits() {
  const { data, error } = useLoad(() => get<LimitsView>("/v1/limits"), []);
  if (!data) return error ? <ErrorBox error={error} /> : null;
  const used: Record<string, number> = {
    runs_per_day: data.usage.runs_today,
    runs_per_month: data.usage.runs_this_month,
    max_running_runs: data.usage.running_runs,
    max_queued_runs: data.usage.queued_runs,
    max_workflows: data.usage.workflows,
    max_secrets: data.usage.secrets,
    max_connections: data.usage.connections,
    whatsapp_templates_monthly: data.usage.whatsapp_templates_this_month?.sent ?? 0,
    container_minutes_monthly: Math.ceil((data.usage.container_seconds_this_month ?? 0) / 60),
  };
  const wt = data.usage.whatsapp_templates_this_month;
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Plan limits</h2>
      <p className="hint">Set by your operator; 0 means no limit. Above the ingest rate deliveries are still accepted and their runs queued.</p>
      <table className="cards">
        <thead>
          <tr>
            <th>Limit</th>
            <th>Value</th>
            <th>In use</th>
            <th>What it does</th>
          </tr>
        </thead>
        <tbody>
          {Object.keys(data.help).sort().map((k) => (
            <tr key={k}>
              <td className="mono primary">{k}</td>
              <td data-label="Value">
                {data.limits[k]}
                {k in data.overrides ? "" : " (default)"}
              </td>
              <td data-label="In use">{used[k] ?? ""}</td>
              <td className="hint wide">{data.help[k]}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {wt && wt.sent + wt.blocked > 0 && (
        <p className="hint" data-testid="whatsapp-templates">
          WhatsApp templates this month: {wt.sent} sent ({Object.entries(wt.by_category).map(([c, n]) => `${n} ${c}`).join(", ")}); {wt.overage} beyond the allowance, billed
          through; {wt.blocked} marketing held back.
        </p>
      )}
      {data.recent_hits.length > 0 && (
        <>
          <h2>Reached lately</h2>
          <ul>
            {data.recent_hits.map((h) => (
              <li key={h.limit + h.day}>
                {h.day}: <span className="mono">{h.limit}</span> ({h.hits}×)
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}

function Environments({ editable }: { editable: boolean }) {
  const envs = useEnvironments();
  const [name, setName] = useState("");
  const [gate, setGate] = useState("");
  const act = useAction();
  const list = envs.data?.environments ?? [];
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Environments</h2>
      <p className="hint">
        Each environment has its own secrets, connections, variables and triggers, and runs its own version of each workflow. Publishing deploys to every environment not gated on another; a gated environment runs only what was promoted from the one it names.
      </p>
      <ErrorBox error={envs.error ?? act.error} />
      <table>
        <thead>
          <tr>
            <th>Environment</th>
            <th>Takes versions</th>
            <th>Workflows</th>
          </tr>
        </thead>
        <tbody>
          {list.map((e) => (
            <tr key={e.name}>
              <td>{e.name}</td>
              <td>
                {editable && !e.git ? (
                  <select
                    aria-label={`Gate for ${e.name}`}
                    value={e.promotion_from ?? ""}
                    onChange={(ev) => void act.run(async () => (await put(`/v1/environments/${e.name}`, { promotion_from: ev.target.value }), envs.reload()), "Saved")}
                  >
                    <option value="">when published</option>
                    {list
                      .filter((o) => o.name !== e.name)
                      .map((o) => (
                        <option key={o.name} value={o.name}>
                          by promotion from {o.name}
                        </option>
                      ))}
                  </select>
                ) : e.git ? (
                  "from Git"
                ) : e.promotion_from ? (
                  `by promotion from ${e.promotion_from}`
                ) : (
                  "when published"
                )}
              </td>
              <td>{e.workflows}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {editable && (
        <form
          className="row"
          style={{ alignItems: "flex-end" }}
          onSubmit={(ev) => {
            ev.preventDefault();
            void act.run(async () => {
              await post("/v1/environments", { name, promotion_from: gate });
              setName("");
              setGate("");
              envs.reload();
            }, "Environment added");
          }}
        >
          <Field label="New environment">
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="staging" required />
          </Field>
          <Field label="Takes versions">
            <select value={gate} onChange={(e) => setGate(e.target.value)}>
              <option value="">when published</option>
              {list.map((o) => (
                <option key={o.name} value={o.name}>
                  by promotion from {o.name}
                </option>
              ))}
            </select>
          </Field>
          <button type="submit" disabled={act.busy}>
            Add
          </button>
        </form>
      )}
    </section>
  );
}

function Secrets({ env }: { env: string }) {
  const { data, error, reload } = useLoad(() => get<{ secrets: Secret[] }>("/v1/secrets"), []);
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const act = useAction();
  const rows = data?.secrets.filter((s) => s.environment === env) ?? [];
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Secrets</h2>
      <p className="hint">Values are write-only. Steps read them as secrets.&lt;name&gt;; webhook triggers use webhook_&lt;workflow id&gt;.</p>
      <ErrorBox error={error ?? act.error} />
      {rows.length > 0 && (
        <table style={{ marginBottom: 10 }}>
          <tbody>
            {rows.map((s) => (
              <tr key={s.name}>
                <td>
                  <code>{s.name}</code>
                </td>
                <td className="hint">
                  updated {fmtTime(s.updated_at)} by {s.created_by}
                </td>
                <td className="hint">{s.last_used_at ? `last used ${fmtTime(s.last_used_at)}` : "never used"}</td>
                <td style={{ textAlign: "right" }}>
                  <button className="danger" onClick={() => confirm(`Delete ${s.name}?`) && void act.run(async () => (await del(`/v1/secrets/${env}/${s.name}`), reload()), "Secret deleted")}>
                    Delete
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <form
        className="row"
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await put(`/v1/secrets/${env}/${name}`, { value });
            setName("");
            setValue("");
            reload();
          }, "Secret saved");
        }}
      >
        <input className="mono" placeholder="name" value={name} onChange={(e) => setName(e.target.value)} required />
        <PasswordInput what="secret" aria-label="value" placeholder="value" autoComplete="off" value={value} onChange={(e) => setValue(e.target.value)} required />
        <button type="submit" style={{ flex: "0 0 auto" }} disabled={act.busy}>
          Set secret
        </button>
      </form>
    </section>
  );
}

function Variables({ env, editable }: { env: string; editable: boolean }) {
  const { data, error, reload } = useLoad(() => get<{ variables: Variable[] }>("/v1/variables"), []);
  // What each setting is for: the templates that read it say (N5).
  const tpls = useLoad(() => get<{ templates: { variables: { name: string; why: string }[] }[] }>("/v1/templates"), []);
  const why = new Map((tpls.data?.templates ?? []).flatMap((t) => t.variables.map((v) => [v.name, v.why] as const)));
  const [name, setName] = useState("");
  const [text, setText] = useState("");
  const [advanced, setAdvanced] = useState(false);
  const [value, setValue] = useState<unknown>("");
  const act = useAction();
  const rows = data?.variables.filter((v) => v.environment === env) ?? [];
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Settings your workflows read</h2>
      <p className="hint">Such as the owner's phone number or a business name. Each run keeps the values it started with.</p>
      <Help topic="variables" />
      <ErrorBox error={error ?? act.error} />
      {rows.length > 0 && (
        <table style={{ marginBottom: 10 }}>
          <tbody>
            {rows.map((v) => (
              <tr key={v.name}>
                <td>
                  <strong>{v.name.replace(/_/g, " ")}</strong>
                  {why.get(v.name) && <div className="hint">{why.get(v.name)}</div>}
                </td>
                <td>{showValue(v.value)}</td>
                <td className="hint">{fmtTime(v.updated_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {editable && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await put(`/v1/variables/${env}/${name}`, { value: advanced ? value : plainValue(text) });
              setName("");
              setText("");
              setValue("");
              reload();
            }, "Saved");
          }}
        >
          <div className="row">
            <Field label="Name">
              <input className="mono" value={name} onChange={(e) => setName(e.target.value)} required />
            </Field>
            {advanced ? (
              <Field label="Value (JSON)">
                <JsonInput value={value} onChange={setValue} rows={1} />
              </Field>
            ) : (
              <Field label="Value" hint="Text or a number, as you would write it. A phone number in any form is kept as +234….">
                <input value={text} onChange={(e) => setText(e.target.value)} required />
              </Field>
            )}
          </div>
          <label className="inline hint" data-technical>
            <input type="checkbox" checked={advanced} onChange={(e) => setAdvanced(e.target.checked)} /> Advanced: enter JSON
          </label>
          <button type="submit" disabled={act.busy || !name}>
            Set variable
          </button>
        </form>
      )}
    </section>
  );
}

function Egress({ env }: { env: string }) {
  const { data, error, reload } = useLoad(() => get<{ hosts: string[] }>(`/v1/egress?environment=${env}`), [env]);
  const [host, setHost] = useState("");
  const act = useAction();
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Allowed hosts</h2>
      <p className="hint">HTTP steps and code may reach only these hosts (connectors use their own declared hosts). Private and metadata addresses are always refused.</p>
      <ErrorBox error={error ?? act.error} />
      <p>{data?.hosts.length ? data.hosts.map((h) => <code key={h} style={{ marginRight: 10 }}>{h}</code>) : <span className="hint">None yet.</span>}</p>
      <form
        className="row"
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => (await post("/v1/egress", { environment: env, host }), setHost(""), reload()), "Host allowed");
        }}
      >
        <input className="mono" placeholder="api.example.com or *.example.com" value={host} onChange={(e) => setHost(e.target.value)} required />
        <button type="submit" style={{ flex: "0 0 auto" }} disabled={act.busy}>
          Allow host
        </button>
      </form>
    </section>
  );
}

/**
 * The environment's Git repository (spec 10.3). Platform-led: publishing
 * here opens a pull request. Git-led: pushes to the branch deploy once every
 * workflow test passes, and the workflows the repository holds are
 * read-only here.
 */
function Git({ env }: { env: string }) {
  const { data, error, reload } = useLoad(() => get<{ connections: GitConnection[] }>("/v1/git"), []);
  const conn = data?.connections.find((c) => c.environment === env);
  const syncs = useLoad(() => (conn?.mode === "git_led" ? get<{ syncs: GitSync[] }>(`/v1/git/${env}/syncs`) : Promise.resolve({ syncs: [] })), [env, conn?.mode]);
  const [form, setForm] = useState<Record<string, string>>({});
  const [issued, setIssued] = useState<{ secret: string; url: string }>();
  const act = useAction();
  // The token and Bitbucket username are credentials: never shown again.
  const v = (k: keyof GitConnection | "token" | "username", d = "") =>
    form[k] ?? (conn && k !== "token" && k !== "username" ? String(conn[k] ?? "") : d);
  const set = (k: string) => (e: { target: { value: string } }) => setForm({ ...form, [k]: e.target.value });
  const bitbucket = v("provider", "github") === "bitbucket";
  const save = () =>
    act.run(async () => {
      const body: Record<string, unknown> = {
        provider: v("provider", "github"), api_url: v("api_url"), repo: v("repo"), branch: v("branch", "main"),
        path: v("path", "flows"), tests_path: v("tests_path", "tests"), mode: v("mode", "platform_led"),
      };
      if (form.token) body.auth = { type: "token", token: form.token, ...(bitbucket && form.username ? { username: form.username } : {}) };
      const r = await put<{ webhook_secret?: string; webhook_url: string }>(`/v1/git/${env}`, body);
      if (r.webhook_secret) setIssued({ secret: r.webhook_secret, url: location.origin + r.webhook_url });
      setForm({});
      reload();
    }, "Connected");
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Git</h2>
      <p className="hint">
        Platform-led: publishing here opens a pull request with the workflow's definition and code. Git-led: pushes to the branch deploy, after every
        workflow test in the repository passes, and those workflows are read-only here.
      </p>
      <ErrorBox error={error ?? act.error ?? syncs.error} />
      {issued && (
        <div className="notice">
          Add this webhook to the repository (push events). The secret is shown once.
          <br />
          URL <code>{issued.url}</code>
          <br />
          Secret <code>{issued.secret}</code>
        </div>
      )}
      <div className="row">
        <Field label="Host">
          <select value={v("provider", "github")} onChange={set("provider")}>
            <option value="github">GitHub</option>
            <option value="gitlab">GitLab</option>
            <option value="bitbucket">Bitbucket Cloud</option>
          </select>
        </Field>
        <Field label="API URL" hint="Empty for github.com, gitlab.com or bitbucket.org">
          <input value={v("api_url")} onChange={set("api_url")} placeholder="https://github.example.com/api/v3" />
        </Field>
        <Field label="Mode">
          <select value={v("mode", "platform_led")} onChange={set("mode")}>
            <option value="platform_led">Platform-led</option>
            <option value="git_led">Git-led</option>
          </select>
        </Field>
      </div>
      <div className="row">
        <Field label="Repository">
          <input value={v("repo")} onChange={set("repo")} placeholder={bitbucket ? "workspace/repo_slug" : "owner/name"} />
        </Field>
        <Field label="Branch">
          <input value={v("branch", "main")} onChange={set("branch")} />
        </Field>
        <Field label="Workflows directory">
          <input value={v("path", "flows")} onChange={set("path")} />
        </Field>
        <Field label="Tests directory">
          <input value={v("tests_path", "tests")} onChange={set("tests_path")} />
        </Field>
      </div>
      <Field label={conn ? "Access token (leave empty to keep the current one)" : "Access token"} hint="Needs read access to contents, and write access to contents and pull requests for platform-led mode">
        <PasswordInput what="key" autoComplete="off" value={form.token ?? ""} onChange={set("token")} />
      </Field>
      {bitbucket && (
        <Field label="Atlassian account email" hint="Only for an API token; leave empty for a repository, project or workspace access token">
          <input type="email" autoComplete="off" value={form.username ?? ""} onChange={set("username")} />
        </Field>
      )}
      <div className="row">
        <button className="primary" disabled={act.busy} onClick={() => void save()}>
          {conn ? "Save" : "Connect"}
        </button>
        {conn && (
          <button className="danger" disabled={act.busy} onClick={() => confirm(`Disconnect ${conn.repo}?`) && void act.run(async () => (await del(`/v1/git/${env}`), reload()), "Disconnected")}>
            Disconnect
          </button>
        )}
        {conn?.mode === "git_led" && (
          <button disabled={act.busy} onClick={() => void act.run(async () => (await post(`/v1/git/${env}/sync`), syncs.reload()), "Sync started")}>
            Deploy from {conn.branch} now
          </button>
        )}
      </div>
      {conn?.mode === "git_led" && (syncs.data?.syncs.length ?? 0) > 0 && (
        <table style={{ marginTop: 10 }}>
          <thead>
            <tr>
              <th>Requested</th>
              <th>Commit</th>
              <th>Status</th>
              <th>Result</th>
            </tr>
          </thead>
          <tbody>
            {syncs.data?.syncs.map((s) => (
              <tr key={s.id}>
                <td>{fmtTime(s.requested_at)}</td>
                <td>
                  <code>{s.commit.slice(0, 10) || "head"}</code>
                </td>
                <td>{s.status}</td>
                <td className="hint">
                  {s.report?.error ??
                    [
                      s.report?.tests && `${s.report.tests.passed} tests passed, ${s.report.tests.failed} failed`,
                      ...(s.report?.problems ?? []),
                      ...(s.report?.tests?.failures ?? []),
                      ...(s.report?.workflows ?? []).filter((w) => w.action !== "unchanged").map((w) => `${w.key} ${w.action} v${w.version}`),
                    ]
                      .filter(Boolean)
                      .join("; ")}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

/** Four-eyes on change (spec 9.1); owners change it, everyone can see it. */
function Governance() {
  const { me } = useAuth();
  const { data, error, reload } = useLoad(
    () => get<{ four_eyes_publish: boolean; four_eyes_publish_environments?: string[]; four_eyes_policies: boolean; default_retention: string; ai_steps?: boolean }>("/v1/governance"),
    [],
  );
  const envs = useEnvironments();
  const ai = useLoad(() => get<{ enabled: boolean; provider?: string; model?: string; step_models?: string[]; retention?: string; steps_plan: boolean }>("/v1/ai/status"), []);
  const [retention, setRetention] = useState<string>();
  const act = useAction();
  const owner = me?.roles.includes("owner") ?? false;
  if (!data) return error ? <ErrorBox error={error} /> : null;
  const set = (k: "four_eyes_publish" | "four_eyes_publish_environments" | "four_eyes_policies" | "default_retention" | "ai_steps", v: boolean | string | string[]) =>
    act.run(async () => (await put("/v1/governance", { ...data, [k]: v }), reload()), "Saved");
  const gated = data.four_eyes_publish_environments ?? [];
  const toggleEnv = (env: string, on: boolean) => void set("four_eyes_publish_environments", on ? [...gated, env] : gated.filter((e) => e !== env));
  return (
    <section className="card">
      <h2 style={{ marginTop: 0 }}>Four-eyes</h2>
      <p className="hint">Changes that need a second person. Only owners change these, and every change is audited.</p>
      <ErrorBox error={act.error} />
      <label>
        <input type="checkbox" checked={data.four_eyes_publish} disabled={!owner || act.busy} onChange={(e) => void set("four_eyes_publish", e.target.checked)} /> Publishing a
        workflow needs a second publisher, in every environment
      </label>
      {!data.four_eyes_publish && (envs.data?.environments.length ?? 0) > 0 && (
        <fieldset style={{ border: 0, padding: "4px 0 4px 24px", margin: 0 }} data-testid="four-eyes-environments">
          <legend className="hint" style={{ padding: 0 }}>
            Or only in these environments:
          </legend>
          {envs.data?.environments.map((e) => (
            <label key={e.name} style={{ marginRight: 16 }}>
              <input type="checkbox" checked={gated.includes(e.name)} disabled={!owner || act.busy} onChange={(ev) => toggleEnv(e.name, ev.target.checked)} /> {e.name}
            </label>
          ))}
          <p className="hint" style={{ margin: "4px 0 0" }}>
            A publish that reaches a ticked environment waits for a second person, and so does promoting into one. Let production take versions only by promotion from staging, and publishing to
            the others is never held up.
          </p>
        </fieldset>
      )}
      <br />
      <label>
        <input type="checkbox" checked={data.four_eyes_policies} disabled={!owner || act.busy} onChange={(e) => void set("four_eyes_policies", e.target.checked)} /> A new
        approval policy version needs a second person
      </label>
      <h2>AI steps</h2>
      <p className="hint">
        Workflows can ask the AI model at run time: to sort a message, pull details out of text, or draft a reply. Personal data is hidden from the model behind placeholders unless a step lets a field
        through, and every such step is recorded in the audit log when it is published.
      </p>
      <label>
        <input type="checkbox" checked={data.ai_steps !== false} disabled={!owner || act.busy} onChange={(e) => void set("ai_steps", e.target.checked)} /> Let workflows ask the AI model
      </label>
      {ai.data && (
        <p className="hint" data-testid="ai-provider">
          {ai.data.enabled
            ? `Model: ${ai.data.model} (${ai.data.provider})${(ai.data.step_models?.length ?? 0) > 1 ? `; steps may also use ${ai.data.step_models?.slice(1).join(", ")}` : ""}. ${
                ai.data.retention ? `What the provider keeps: ${ai.data.retention}.` : "This deployment has not stated what the provider keeps; ask its operator."
              }`
            : "This deployment has no AI model, so AI steps cannot run."}
          {ai.data.enabled && !ai.data.steps_plan && " Your plan does not include AI."}
        </p>
      )}
      <h2>Retention</h2>
      <p className="hint">How long run data is kept after a run ends, when its workflow sets no retention (default 90d). The audit log is kept regardless.</p>
      <div className="row">
        <input value={retention ?? data.default_retention} placeholder="90d" disabled={!owner} onChange={(e) => setRetention(e.target.value)} style={{ maxWidth: 160 }} />
        {owner && (
          <button disabled={act.busy || retention === undefined} onClick={() => void set("default_retention", retention ?? "").then(() => setRetention(undefined))}>
            Save retention
          </button>
        )}
      </div>
    </section>
  );
}
