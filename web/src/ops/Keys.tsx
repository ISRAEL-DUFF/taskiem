// A leaked API key (docs/operator-console.md#a-leaked-api-key): whose it
// is, and turning it off at once. What is pasted goes to the server only,
// is kept nowhere, and leaves the page when the search is done.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { Badge, ErrorBox, Field, useAction } from "../ui";
import { useCan } from "./can";
import { opsPost, type OpsKey } from "./client";
import { Ask } from "./Remind";
import { when } from "./work";

export function Keys() {
  const [text, setText] = useState("");
  const [found, setFound] = useState<OpsKey[] | null>(null);
  const act = useAction();
  const can = useCan();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const key = text.trim();
    setFound(null);
    void act.run(async () => {
      setFound((await opsPost<{ keys: OpsKey[] }>("/keys/find", { key })).keys);
      setText("");
    }, false);
  };
  const off = (id: string) => setFound((list) => list?.map((k) => (k.id === id ? { ...k, revoked_at: new Date().toISOString() } : k)) ?? null);
  return (
    <>
      <h1>A leaked API key</h1>
      <p className="hint">
        A business’s key was seen where it should not be: in code online, in a chat, in an email. Paste it to see whose it is, then turn it off. The key is not
        kept, shown or written down anywhere.
      </p>
      <form className="card" onSubmit={submit}>
        <Field label="The key, or its first 14 characters">
          <input type="password" autoComplete="off" value={text} onChange={(e) => setText(e.target.value)} maxLength={200} />
        </Field>
        <button className="primary" disabled={act.busy || !text.trim()}>
          Find it
        </button>
        <ErrorBox error={act.error} />
      </form>
      {found?.length === 0 && <div className="empty">No business has this key. It may be mistyped, or from another service.</div>}
      {found?.map((k) => (
        <section key={k.id} className="card" aria-label={`Key ${k.name}`} data-testid="ops-key">
          <h2>
            {k.name} <Badge value={k.revoked_at ? "off" : k.expires_at && new Date(k.expires_at) < new Date() ? "expired" : "on"} />
          </h2>
          <p>
            {can("business.view") ? <Link to={`/ops/tenants/${k.tenant_id}`}>{k.business}</Link> : k.business}. Starts with <code>{k.prefix}</code>
          </p>
          <p className="hint">
            Made {when(k.created_at)}. {k.last_used_at ? `Last used ${when(k.last_used_at)}.` : "Never used."}
            {k.revoked_at && ` Turned off ${when(k.revoked_at)}.`}
          </p>
          <p className="hint">May: {k.permissions.join(", ")}</p>
          {!k.revoked_at && (
            <Ask
              op="ops.key.revoke"
              target={k.id}
              path={`/keys/${k.id}/revoke`}
              button="Turn it off now"
              hint="Programs of the business that use it stop working at once, until it makes a new one."
              label="Why (the owners are told, in these words)"
              done="Turned off. The owners are told."
              needs="keys"
              onDone={() => off(k.id)}
            />
          )}
        </section>
      ))}
    </>
  );
}
