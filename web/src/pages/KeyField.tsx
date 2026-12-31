import { useState } from "react";
import type { AuthField } from "../api";
import { generateRsaKeyPair } from "../lib/connections";
import { Field, PasswordInput, useAction } from "../ui";

/**
 * One value a service is connected with: where to find it, what is wrong
 * with it as it is pasted, and, for a private key Taskiem can make, the
 * button that makes the pair. Shared by a new connection, a connect link's
 * page and changing a saved connection's key.
 */
export function KeyField({
  field: f,
  value,
  problem,
  optional,
  onChange,
}: {
  field: AuthField;
  value: string;
  problem?: string;
  /** Said to be optional, and not required by the browser. */
  optional: boolean;
  onChange: (v: string) => void;
}) {
  // The public key of the pair made here, shown once.
  const [publicKey, setPublicKey] = useState("");
  const [copied, setCopied] = useState(false);
  const act = useAction();
  const required = f.required !== false && !optional;
  const change = (v: string) => (setPublicKey(""), onChange(v));
  const shared = { autoComplete: "off", required, "aria-invalid": !!problem };
  const made = publicKey !== "" && value !== "";
  return (
    <Field
      label={f.label + (optional ? " (optional)" : "")}
      hint={
        <>
          {f.help}
          {f.where && f.generate !== "rsa_key_pair" && (
            <>
              {f.help ? " " : ""}Find it in <strong>{f.where}</strong>
              {f.link && (
                <>
                  {" "}
                  (
                  <a href={f.link} target="_blank" rel="noreferrer">
                    open it
                  </a>
                  )
                </>
              )}
              .
            </>
          )}
          {problem && (
            <span className="error-text" role="alert">
              {" "}
              {problem.charAt(0).toUpperCase()}
              {problem.slice(1)}.
            </span>
          )}
        </>
      }
    >
      {f.multiline ? (
        <textarea
          {...shared}
          spellCheck={false}
          rows={made ? 2 : 5}
          value={made ? "(made for you and kept private)" : value}
          readOnly={made}
          onChange={(e) => change(e.target.value.trim())}
        />
      ) : f.secret ? (
        <PasswordInput {...shared} what={/password/i.test(f.label) ? "password" : "key"} value={value} onChange={(e) => change(e.target.value.trim())} />
      ) : (
        <input {...shared} type="text" spellCheck={false} value={value} onChange={(e) => change(e.target.value.trim())} />
      )}
      {f.generate === "rsa_key_pair" && !made && (
        <p className="hint">
          <button
            type="button"
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                const pair = await generateRsaKeyPair();
                onChange(pair.privatePem);
                setPublicKey(pair.publicPem);
              }, false)
            }
          >
            Make a key pair for me
          </button>{" "}
          Taskiem keeps the private key; you give the public key to the service.
        </p>
      )}
      {made && (
        <div className="notice">
          <p style={{ marginTop: 0 }}>
            <strong>Copy this public key now</strong> and give it to the service{f.where ? <>: {f.where}</> : null}. It is shown only once; to get another, make a new pair.
          </p>
          <textarea readOnly rows={6} value={publicKey} onFocus={(e) => e.target.select()} aria-label={`${f.label}: the public key to give the service`} />
          <p style={{ marginBottom: 0 }}>
            <button type="button" onClick={() => void navigator.clipboard?.writeText(publicKey).then(() => setCopied(true))}>
              {copied ? "Copied" : "Copy the public key"}
            </button>
          </p>
        </div>
      )}
    </Field>
  );
}
