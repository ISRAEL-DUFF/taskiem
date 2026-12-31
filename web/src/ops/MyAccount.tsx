// Your account (docs/operator-console.md#your-account): the ways someone on
// the staff signs in, the ways back when one is lost, and signing out
// everywhere else.

import { useState } from "react";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { opsAddPasskey, opsGet, withStepUp, type OpsMe } from "./client";
import { roleNames } from "./roles";
import { useAlone } from "./can";

interface Mine {
  passkeys: { id: string; name: string; created_at: string; last_used_at: string | null; synced: boolean }[];
  codes_left: number;
  codes_made_at: string | null;
}

export function MyAccount({ me }: { me: OpsMe }) {
  const { data, error, reload } = useLoad(() => opsGet<Mine>("/account"), []);
  const owner = me.operator.roles.includes("owner");
  return (
    <>
      <h1>Your account</h1>
      <p style={{ overflowWrap: "anywhere" }}>
        {me.operator.email} · <strong>{roleNames(me.operator.roles)}</strong>
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <Passkeys mine={data} owner={owner} onDone={reload} />
          {owner && <Codes mine={data} onDone={reload} />}
          <Elsewhere />
        </>
      )}
    </>
  );
}

function Passkeys({ mine, owner, onDone }: { mine: Mine; owner: boolean; onDone: () => void }) {
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState("");
  const [name, setName] = useState("");
  const act = useAction();
  const { passkeys } = mine;
  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="ops-passkeys">
      <h2 id="ops-passkeys" style={{ marginTop: 0 }}>
        Passkeys
      </h2>
      <p className="hint">
        They sign you in, and confirm every change.{" "}
        {passkeys.length < 2 && `Add one on a second phone, computer or security key, so that losing this one does not lock you out${owner ? "" : " until an Owner helps"}.`}
      </p>
      {passkeys.length === 0 && <p>You have none: you sign in another way. An Owner can send you a link to make one.</p>}
      <ul className="ops-passkeys">
        {passkeys.map((k) => (
          <li key={k.id}>
            <div>
              <strong>{k.name}</strong>
              <div className="hint">
                Added {fmtTime(k.created_at)}
                {k.last_used_at ? ` · last used ${fmtTime(k.last_used_at)}` : " · not used yet"}
              </div>
            </div>
            {passkeys.length > 1 &&
              (removing === k.id ? (
                <div className="row">
                  <button
                    className="danger"
                    disabled={act.busy}
                    onClick={() =>
                      void act.run(async () => {
                        await withStepUp("ops.account.passkey.remove", k.id, `/account/passkeys/${k.id}/remove`, {});
                        setRemoving("");
                        onDone();
                      }, `${k.name} no longer signs you in.`)
                    }
                  >
                    Remove with passkey
                  </button>
                  <button onClick={() => setRemoving("")}>Keep</button>
                </div>
              ) : (
                <button aria-label={`Remove ${k.name}`} onClick={() => (setRemoving(k.id), act.clear())}>
                  Remove
                </button>
              ))}
          </li>
        ))}
      </ul>
      {passkeys.length > 0 && !adding && (
        <button onClick={() => (setAdding(true), setName(""), act.clear())}>Add a passkey</button>
      )}
      {adding && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await opsAddPasskey(name.trim());
              setAdding(false);
              onDone();
            }, "Your new passkey is ready.");
          }}
        >
          <p>You confirm with a passkey you have, then choose where the new one goes.</p>
          <Field label="Name for the new passkey">
            <input value={name} onChange={(e) => setName(e.target.value)} maxLength={64} required placeholder="Office laptop" />
          </Field>
          <div className="row">
            <button className="primary" disabled={act.busy || !name.trim()}>
              Add with passkey
            </button>
            <button type="button" onClick={() => setAdding(false)}>
              Cancel
            </button>
          </div>
        </form>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

function Codes({ mine, onDone }: { mine: Mine; onDone: () => void }) {
  const alone = useAlone();
  const [codes, setCodes] = useState<string[] | null>(null);
  const act = useAction();
  const text = () => `Taskiem console recovery codes\nEach works once, at ${window.location.origin}/ops/recover\n\n${(codes ?? []).join("\n")}\n`;
  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="ops-codes">
      <h2 id="ops-codes" style={{ marginTop: 0 }}>
        Recovery codes
      </h2>
      <p className="hint">
        For the day you have lost every passkey. {alone && "You are the only Owner, so nobody else could let you back in. "}Each code works once, to make a new passkey. Keep them on paper or in a
        password manager, away from this device.
      </p>
      {codes ? (
        <>
          <p>
            <strong>Save these now.</strong> They are not shown again.
          </p>
          <ul className="ops-codes" data-testid="ops-codes">
            {codes.map((c) => (
              <li key={c}>{c}</li>
            ))}
          </ul>
          <div className="row">
            <button onClick={() => void act.run(() => navigator.clipboard.writeText(text()), "Copied")}>Copy</button>
            <button
              onClick={() => {
                const a = document.createElement("a");
                a.href = URL.createObjectURL(new Blob([text()], { type: "text/plain" }));
                a.download = "taskiem-console-recovery-codes.txt";
                a.click();
                URL.revokeObjectURL(a.href);
              }}
            >
              Download
            </button>
            <button className="primary" onClick={() => (setCodes(null), onDone())}>
              I have saved them
            </button>
          </div>
        </>
      ) : (
        <>
          <p>
            {mine.codes_left > 0
              ? `${mine.codes_left} ${mine.codes_left === 1 ? "code" : "codes"} left, made ${fmtTime(mine.codes_made_at ?? "")}.`
              : mine.codes_made_at
                ? "You have used them all."
                : "You have none yet."}
          </p>
          <button
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                setCodes((await withStepUp<{ codes: string[] }>("ops.account.codes", "self", "/account/codes", {})).codes);
              }, false)
            }
          >
            {mine.codes_left > 0 ? "Make new codes" : "Make recovery codes"}
          </button>
          {mine.codes_left > 0 && <p className="hint">New codes end the ones you have.</p>}
        </>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

function Elsewhere() {
  const act = useAction();
  const [ended, setEnded] = useState<number | null>(null);
  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="ops-elsewhere">
      <h2 id="ops-elsewhere" style={{ marginTop: 0 }}>
        Signed in elsewhere
      </h2>
      <p className="hint">Signs you out on every other phone and computer, and ends any link to a new passkey not used yet.</p>
      <button
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => {
            setEnded((await withStepUp<{ ended: number }>("ops.account.sessions.end", "self", "/account/sessions/end", {})).ended);
          }, false)
        }
      >
        Sign out everywhere else
      </button>
      {ended !== null && <p role="status">{ended === 0 ? "You were not signed in anywhere else." : `Signed out in ${ended === 1 ? "1 other place" : `${ended} other places`}.`}</p>}
      <ErrorBox error={act.error} />
    </section>
  );
}
