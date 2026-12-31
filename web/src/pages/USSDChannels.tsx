import { useState } from "react";
import { del, get, put } from "../api";
import { useEnvironments } from "../environments";
import { ErrorBox, Field, Item, Items, fmtTime, useAction, useLoad } from "../ui";

interface Channel {
  provider: string;
  environment: string;
  allowed_cidrs: string[];
  status: "active" | "disabled";
  callback_path: string;
  created_at: string;
  token?: string;
  callback_url?: string;
}
interface Route {
  service_code: string;
  environment: string;
  workflow_id: string;
  workflow: string;
  version: number;
}
interface USSDView {
  channels: Channel[];
  routes: Route[];
}

/** The aggregators known to this build (api.Server.USSD.Adapters). */
const providers = [{ id: "africastalking", label: "Africa's Talking" }];

/** Splits an allow-list typed one per line or comma-separated. */
export function parseCIDRs(text: string): string[] {
  return text
    .split(/[\s,]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

/** USSD channels (docs/ussd.md): an aggregator's callbacks reach the
 * tenant through a channel holding a token, shown once, and optionally an
 * address allow-list. Which workflow answers a service code is decided by
 * publishing a workflow with a ussd trigger. */
export function USSDChannels({ hidden }: { hidden?: boolean }) {
  const view = useLoad(() => get<USSDView>("/v1/ussd"), []);
  const [issued, setIssued] = useState<Channel>();
  const act = useAction();
  const v = view.data;
  if (!v) return view.error ? <ErrorBox error={view.error} /> : null;
  // With the technical parts off, only a business that has one sees it.
  if (hidden && v.channels.length === 0) return null;
  const connected = new Set(v.channels.map((c) => c.provider));
  const free = providers.filter((p) => !connected.has(p.id));
  const saved = (c: Channel) => {
    if (c.token) setIssued(c);
    view.reload();
  };
  return (
    <section className="card" data-testid="ussd-channels">
      <h2 style={{ marginTop: 0 }}>USSD channels</h2>
      <p className="hint">
        Let customers dial your short code, like *384#, and get your menu on any phone. Connect the company that runs the code for you; the workflow published for
        that code answers.
      </p>
      <ErrorBox error={act.error} />
      {issued && (
        <div className="notice" data-testid="ussd-issued">
          Give this address to {providerLabel(issued.provider)}, as the callback URL of your code. It holds a secret and is shown once: copy it now, and give it to
          nobody else.
          <br />
          <code data-testid="ussd-callback-url" style={{ wordBreak: "break-all" }}>
            {issued.callback_url}
          </code>
          <br />
          <button onClick={() => setIssued(undefined)}>I have copied it</button>
        </div>
      )}
      {v.channels.map((c) => (
        <ChannelRow key={c.provider} channel={c} onSaved={saved} onRemoved={() => (setIssued(undefined), view.reload())} act={act} />
      ))}
      {free.length > 0 && <NewChannel providers={free} onSaved={saved} act={act} />}
      <h3>Service codes</h3>
      {v.routes.length === 0 ? (
        <p className="hint">No workflow answers a code yet.</p>
      ) : (
        <Items label="Service codes">
          {v.routes.map((r) => (
            <Item
              key={r.environment + r.service_code}
              to={`/workflows/${r.workflow_id}`}
              icon="workflows"
              title={<span className="mono">{r.service_code}</span>}
              side={r.environment}
              sub={`${r.workflow} · version ${r.version}`}
              testid="ussd-route"
            />
          ))}
        </Items>
      )}
    </section>
  );
}

function providerLabel(id: string) {
  return providers.find((p) => p.id === id)?.label ?? id;
}

type Act = ReturnType<typeof useAction>;

function NewChannel({ providers: options, onSaved, act }: { providers: { id: string; label: string }[]; onSaved: (c: Channel) => void; act: Act }) {
  const envs = useEnvironments();
  const [provider, setProvider] = useState(options[0]?.id ?? "");
  const [environment, setEnvironment] = useState("prod");
  const [cidrs, setCIDRs] = useState("");
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const c = await put<Channel>(`/v1/ussd/channels/${provider}`, { environment, allowed_cidrs: parseCIDRs(cidrs) });
          setCIDRs("");
          onSaved(c);
        }, "Connected");
      }}
    >
      <div className="row">
        <Field label="Who runs your code">
          <select value={provider} onChange={(e) => setProvider(e.target.value)}>
            {options.map((p) => (
              <option key={p.id} value={p.id}>
                {p.label}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Environment for the code" hint="People who dial get the workflow live in this environment">
          <select value={environment} onChange={(e) => setEnvironment(e.target.value)}>
            {(envs.data?.environments.map((x) => x.name) ?? ["prod", "dev"]).map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </Field>
      </div>
      <Field label="Allowed addresses" hint="Optional. Only take messages from these internet addresses, one on a line. Ask the company for theirs; empty takes any that carries the secret.">
        <textarea className="mono" rows={2} value={cidrs} onChange={(e) => setCIDRs(e.target.value)} placeholder="192.0.2.0/24" />
      </Field>
      <button className="primary" type="submit" disabled={act.busy}>
        Connect
      </button>
    </form>
  );
}

function ChannelRow({ channel: c, onSaved, onRemoved, act }: { channel: Channel; onSaved: (c: Channel) => void; onRemoved: () => void; act: Act }) {
  const envs = useEnvironments();
  const [environment, setEnvironment] = useState(c.environment);
  const [cidrs, setCIDRs] = useState(c.allowed_cidrs.join("\n"));
  const [disabled, setDisabled] = useState(c.status === "disabled");
  const save = (rotate: boolean) =>
    act.run(async () => onSaved(await put<Channel>(`/v1/ussd/channels/${c.provider}`, { environment, allowed_cidrs: parseCIDRs(cidrs), disabled, rotate_token: rotate })), "Saved");
  return (
    <div className="card" data-testid={`ussd-channel-${c.provider}`} style={{ marginBottom: 10 }}>
      <p>
        <strong>{providerLabel(c.provider)}</strong> <span className={`badge ${c.status === "active" ? "completed" : "cancelled"}`}>{c.status}</span>{" "}
        <span className="hint">since {fmtTime(c.created_at)}</span>
        <br />
        <span className="hint">
          Its address: <code>{c.callback_path}?token=…</code>
        </span>
      </p>
      <div className="row">
        <Field label={`Environment for ${c.provider}`}>
          <select value={environment} onChange={(e) => setEnvironment(e.target.value)}>
            {(envs.data?.environments.map((x) => x.name) ?? [c.environment]).map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </Field>
        <Field label={`Allowed addresses for ${c.provider}`} hint="Empty: any that carries the secret">
          <textarea className="mono" rows={2} value={cidrs} onChange={(e) => setCIDRs(e.target.value)} />
        </Field>
      </div>
      <label className="row">
        <input type="checkbox" checked={disabled} onChange={(e) => setDisabled(e.target.checked)} /> Turned off: people who dial get no answer
      </label>
      <div className="toolbar">
        <button className="primary" disabled={act.busy} onClick={() => void save(false)}>
          Save
        </button>
        <button disabled={act.busy} onClick={() => confirm("Make a new address? The one in use stops working at once, and people who dial get no answer until you give them the new one.") && void save(true)}>
          Make a new address
        </button>
        <button
          className="danger"
          disabled={act.busy}
          onClick={() => confirm(`Disconnect ${providerLabel(c.provider)}? People who dial your code get no answer.`) && void act.run(async () => (await del(`/v1/ussd/channels/${c.provider}`), onRemoved()), "Disconnected")}
        >
          Disconnect
        </button>
      </div>
    </div>
  );
}
