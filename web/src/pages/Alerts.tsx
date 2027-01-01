import { useState } from "react";
import { del, get, post, put } from "../api";
import { useEnvironments } from "../environments";
import { EmptyState, ErrorBox, Field, PageHeader, Skeleton, fmtTime, useAction, useLoad, Row } from "../ui";

interface Channel {
  id: string;
  kind: "email" | "slack" | "webhook" | "whatsapp" | "telegram";
  name: string;
  config: { to?: string[]; url?: string; emails?: string[] };
  created_at: string;
}
interface Rule {
  id: string;
  name: string;
  kind: string;
  config: { workflow_id?: string; environment?: string; threshold?: string };
  channel_ids: string[];
  enabled: boolean;
}
interface AlertInfo {
  id: string;
  kind: string;
  rule: string | null;
  title: string;
  body: string;
  link: string | null;
  created_at: string;
  deliveries: { channel: string; kind: string; status: string; attempts: number; last_error: string | null; sent_at: string | null }[];
}

const KIND_LABELS: Record<string, string> = {
  run_failed: "A run fails",
  slow_run: "A run takes longer than",
  stuck_approval: "An approval waits longer than",
  needs_reconciliation: "It is not known whether a step went through",
  connector_drift: "A provider changes its responses",
  credential_expiry: "A credential or API key expires within",
  audit_anchor: "The audit log is anchored (email the signed anchor)",
  limit: "A plan limit is reached (run quota, backlog, ingest rate)",
  repair_proposed: "A fix is proposed for a failed run (AI repair)",
  key_health: "Your own encryption key (BYOK) is unavailable, or works again",
};
const THRESHOLDS: Record<string, string> = { slow_run: "1h", stuck_approval: "24h", credential_expiry: "7d" };

export function Alerts() {
  const channels = useLoad(() => get<{ channels: Channel[]; email_configured: boolean }>("/v1/alerts/channels"), []);
  const rules = useLoad(() => get<{ rules: Rule[]; kinds: string[] }>("/v1/alerts/rules"), []);
  const recent = useLoad(() => get<{ alerts: AlertInfo[] }>("/v1/alerts"), [], true);
  const act = useAction();
  const [notice, setNotice] = useState("");
  const chans = channels.data?.channels ?? [];
  const name = (id: string) => chans.find((c) => c.id === id)?.name ?? "deleted";
  const [changing, setChanging] = useState("");
  // Not theirs to see: the refusal alone, not a page that cannot be used.
  if (channels.error && !channels.data)
    return (
      <>
        <PageHeader title="Alerts" />
        <ErrorBox error={channels.error} />
      </>
    );
  return (
    <>
      <PageHeader title="Alerts" description="Tell your team when a run fails, an approval waits too long, or a credential is about to expire." />
      <ErrorBox error={channels.error ?? rules.error ?? recent.error ?? act.error} />
      {!channels.data && !channels.error && <Skeleton rows={3} />}
      {channels.data && chans.length === 0 && (
        <EmptyState icon="alerts" action={<button className="primary" onClick={() => document.getElementById("new-channel-kind")?.focus()}>Add a channel</button>}>
          Alerts go to channels: an email list, Slack, a webhook or members' WhatsApp. Add a channel, then the rules that send to it.
        </EmptyState>
      )}
      {notice && (
        <div className="notice" role="status">
          {notice}
        </div>
      )}
      <div className="run-desk late-cols rows-end">
        <div>
      <section className="card">
        <h2 style={{ marginTop: 0 }}>Channels</h2>
        {channels.data && !channels.data.email_configured && <p className="hint">Taskiem cannot send email here yet, so messages to email channels will show as failed.</p>}
        {chans.length > 0 && (
          <p className="hint">Every channel gets what the rules send to it. It also gets the notices the owners get about the business itself, such as a web address that stopped working or a connector that was withdrawn. So choose channels only people you trust with those can read.</p>
        )}
        {chans.length > 0 && (
          <ul className="items" aria-label="Channels">
            {chans.map((c) => (
              <Row
                key={c.id}
                testid="channel"
                icon={c.kind === "email" ? "inbox" : c.kind === "webhook" ? "connections" : "bell"}
                title={c.name}
                side={<span className="badge muted">{c.kind}</span>}
                sub={
                  <span className="sub">
                    {c.kind === "email"
                      ? c.config.to?.join(", ")
                      : c.kind === "webhook"
                        ? c.config.url
                        : c.kind === "whatsapp"
                          ? `WhatsApp: ${c.config.emails?.join(", ") ?? ""}`
                          : c.kind === "telegram"
                            ? `Telegram: ${c.config.emails?.join(", ") ?? ""}`
                            : "Slack incoming webhook"}
                  </span>
                }
              >
                <button onClick={() => void act.run(async () => (await post(`/v1/alerts/channels/${c.id}/test`), setNotice(`A test message reached ${c.name}.`)), false)}>Send test</button>
                <button className="danger" onClick={() => confirm(deleteWords(c, rules.data?.rules ?? [])) && void act.run(async () => (await del(`/v1/alerts/channels/${c.id}`), channels.reload(), rules.reload()), "Channel deleted")}>
                  Delete
                </button>
              </Row>
            ))}
          </ul>
        )}
        <AddChannel onAdded={(key) => (channels.reload(), key && setNotice(`Signing key (shown once; verify the Taskiem-Signature header with it): ${key}`))} />
      </section>
      <section className="card">
        <h2 style={{ marginTop: 0 }}>Rules</h2>
        {(rules.data?.rules ?? []).length === 0 && <p className="hint">No rules yet. A rule says what to watch for and which channels hear about it. The people a channel names see it in their bell too.</p>}
        {(rules.data?.rules ?? []).length > 0 && (
          <ul className="items" aria-label="Rules">
            {(rules.data?.rules ?? []).map((r) => (
              <Row
                key={r.id}
                testid="rule"
                icon="alerts"
                tone={r.enabled ? (r.channel_ids.length ? undefined : "warn") : "muted"}
                title={r.name}
                side={
                  <label className="inline switch-label">
                    <input
                      type="checkbox"
                      aria-label={`Rule ${r.name} on`}
                      checked={r.enabled}
                      disabled={r.channel_ids.length === 0}
                      onChange={(e) => void act.run(async () => (await put(`/v1/alerts/rules/${r.id}`, { name: r.name, kind: r.kind, config: r.config, channel_ids: r.channel_ids, enabled: e.target.checked }), rules.reload()), "Saved")}
                    />
                    On
                  </label>
                }
                sub={
                  <span className="sub">
                    {KIND_LABELS[r.kind] ?? r.kind}
                    {r.config.threshold && ` ${r.config.threshold}`}
                    {r.config.environment && ` · ${r.config.environment}`} · {r.channel_ids.length ? `to ${r.channel_ids.map(name).join(", ")}` : "it tells nobody: press Change and tick a channel"}
                  </span>
                }
              >
                {chans.length > 0 && (
                  <button onClick={() => setChanging(r.id)}>
                    Change<span className="sr-only"> {r.name}</span>
                  </button>
                )}
                <button className="danger" onClick={() => void act.run(async () => (await del(`/v1/alerts/rules/${r.id}`), rules.reload()), "Rule deleted")}>
                  Delete
                </button>
              </Row>
            ))}
          </ul>
        )}
        {chans.length > 0 ? <AddRule key={changing} rule={rules.data?.rules.find((r) => r.id === changing)} channels={chans} onAdded={() => (setChanging(""), rules.reload())} onCancel={() => setChanging("")} /> : <p className="hint">Add a channel first.</p>}
      </section>
        </div>
        <div>
      <section className="card">
        <h2 style={{ marginTop: 0 }}>Recent alerts</h2>
        {(recent.data?.alerts ?? []).length === 0 && <p className="hint">Nothing yet. Alerts your rules send show here with where each one went.</p>}
        {(recent.data?.alerts ?? []).map((a) => (
          <div key={a.id} className="alert-row">
            <div>
              <strong>{a.title}</strong> <span className="hint">{fmtTime(a.created_at)}</span> {a.link && <a href={a.link}>open</a>}
            </div>
            <div className="hint">
              {a.deliveries.length === 0 && "No message of its own: it was told together with others, or no channel was set."}
              {a.deliveries.map((d) => (
                <span key={d.channel} title={d.last_error ?? ""}>
                  {d.channel}: {d.status}
                  {d.status !== "sent" && d.last_error && ` (${d.last_error})`}{" "}
                </span>
              ))}
            </div>
          </div>
        ))}
      </section>
        </div>
      </div>
    </>
  );
}

/** What deleting a channel does, by the names of the rules that use it. */
function deleteWords(c: Channel, rules: Rule[]): string {
  const uses = rules.filter((r) => r.channel_ids.includes(c.id));
  if (uses.length === 0) return `Delete ${c.name}? No rule sends to it.`;
  const alone = uses.filter((r) => r.channel_ids.length === 1);
  const names = (rs: Rule[]) => rs.map((r) => r.name).join(", ");
  return `Delete ${c.name}? These rules send to it: ${names(uses)}.${alone.length > 0 ? ` These then reach no channel: ${names(alone)}.` : ""}`;
}

function AddChannel({ onAdded }: { onAdded: (signingKey?: string) => void }) {
  const [kind, setKind] = useState<"email" | "slack" | "webhook" | "whatsapp" | "telegram">("email");
  const members = kind === "whatsapp" || kind === "telegram";
  const [name, setName] = useState("");
  const [dest, setDest] = useState("");
  const act = useAction();
  return (
    <form
      className="row"
      style={{ alignItems: "flex-end" }}
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const body = kind === "email" || members ? { kind, name, to: dest.split(/[,\s]+/).filter(Boolean) } : { kind, name, url: dest };
          const r = await post<{ signing_key?: string }>("/v1/alerts/channels", body);
          setName("");
          setDest("");
          onAdded(r.signing_key);
        }, "Channel added");
      }}
    >
      <Field label="Kind">
        <select id="new-channel-kind" value={kind} onChange={(e) => setKind(e.target.value as typeof kind)}>
          <option value="email">Email</option>
          <option value="slack">Slack</option>
          <option value="webhook">Webhook</option>
          <option value="whatsapp">WhatsApp (members' linked numbers)</option>
          <option value="telegram">Telegram (members' linked accounts)</option>
        </select>
      </Field>
      <Field label="Channel name">
        <input value={name} onChange={(e) => setName(e.target.value)} required />
      </Field>
      <Field label={kind === "email" ? "Recipients" : members ? "Members' emails" : kind === "slack" ? "Incoming webhook URL" : "HTTPS URL"}>
        <input
          value={dest}
          onChange={(e) => setDest(e.target.value)}
          placeholder={kind === "email" || members ? "ops@bank.com, oncall@bank.com" : kind === "slack" ? "https://hooks.slack.com/services/…" : "https://"}
          required
        />
      </Field>
      <button type="submit" disabled={act.busy}>
        Add channel
      </button>
      <ErrorBox error={act.error} />
    </form>
  );
}

/** A new rule, or with rule, the one being changed. */
function AddRule({ channels, rule, onAdded, onCancel }: { channels: Channel[]; rule?: Rule; onAdded: () => void; onCancel: () => void }) {
  const envs = useEnvironments();
  const [name, setName] = useState(rule?.name ?? "");
  const [kind, setKind] = useState(rule?.kind ?? "run_failed");
  const [env, setEnv] = useState(rule?.config.environment ?? "");
  const [threshold, setThreshold] = useState(rule?.config.threshold ?? "");
  const [picked, setPicked] = useState<string[]>((rule?.channel_ids ?? []).filter((id) => channels.some((c) => c.id === id)));
  const act = useAction();
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const config = { workflow_id: rule?.config.workflow_id, environment: env || undefined, threshold: threshold || undefined };
          if (rule) await put(`/v1/alerts/rules/${rule.id}`, { name, kind, config, channel_ids: picked, enabled: rule.enabled });
          else await post("/v1/alerts/rules", { name, kind, config, channel_ids: picked });
          setName("");
          setPicked([]);
          onAdded();
        }, rule ? "Saved" : "Rule added");
      }}
    >
      {rule && <h3>Change {rule.name}</h3>}
      <div className="row" style={{ alignItems: "flex-end" }}>
        <Field label="Rule name">
          <input value={name} onChange={(e) => setName(e.target.value)} required autoFocus={!!rule} />
        </Field>
        <Field label="When">
          <select value={kind} onChange={(e) => (setKind(e.target.value), setThreshold(""))}>
            {Object.entries(KIND_LABELS).map(([k, l]) => (
              <option key={k} value={k}>
                {l}
              </option>
            ))}
          </select>
        </Field>
        {THRESHOLDS[kind] && (
          <Field label="How long" hint="Like 30m, 4h or 7d. Empty: what is shown.">
            <input value={threshold} onChange={(e) => setThreshold(e.target.value)} placeholder={THRESHOLDS[kind]} />
          </Field>
        )}
        {["run_failed", "slow_run", "stuck_approval", "needs_reconciliation", "repair_proposed"].includes(kind) && (
          <Field label="Environment">
            <select value={env} onChange={(e) => setEnv(e.target.value)}>
              <option value="">any</option>
              {(envs.data?.environments ?? []).map((x) => (
                <option key={x.name} value={x.name}>
                  {x.name}
                </option>
              ))}
            </select>
          </Field>
        )}
      </div>
      <div className="row">
        {channels.map((c) => (
          <label key={c.id} className="inline">
            <input type="checkbox" checked={picked.includes(c.id)} onChange={(e) => setPicked(e.target.checked ? [...picked, c.id] : picked.filter((x) => x !== c.id))} /> {c.name}
          </label>
        ))}
        <button type="submit" disabled={act.busy || picked.length === 0}>
          {rule ? "Save rule" : "Add rule"}
        </button>
        {rule && (
          <button type="button" onClick={onCancel}>
            Cancel
          </button>
        )}
      </div>
      <ErrorBox error={act.error} />
    </form>
  );
}
