import { useState } from "react";
import { ApiError, post } from "../api";
import { stepUpAssert } from "../passkeys";
import { ErrorBox, Field, useAction } from "../ui";

/** What the server erases by: the phone or the email the business knows
 * the person by (POST /v1/pii/erase). */
type By = "phone" | "email";

/** Settings > Erase a person's details: a customer who asked. For good,
 * so it is read back, then confirmed with a passkey or an authenticator
 * code (docs/privacy.md, Erasure). */
export function ErasePerson() {
  const [by, setBy] = useState<By>("phone");
  const [value, setValue] = useState("");
  const [sure, setSure] = useState(false);
  // Workflows still working on the person's details, to stop first.
  const [running, setRunning] = useState(0);
  const [stop, setStop] = useState(false);
  // Asked for an authenticator code.
  const [code, setCode] = useState<string | null>(null);
  const [done, setDone] = useState("");
  const act = useAction();
  const reset = () => {
    setSure(false);
    setRunning(0);
    setStop(false);
    setCode(null);
  };
  const erase = () =>
    act.run(async () => {
      const ask = { category: by, value: value.trim(), cancel_runs: stop };
      const finish = () => {
        setDone(`${value.trim()} is erased. A chat they had with you in Taskiem is closed: neither of you can write in it. If they write to you on WhatsApp or buy from your shop page, they start as somebody new.`);
        setValue("");
        reset();
      };
      try {
        await post("/v1/pii/erase", code ? { ...ask, totp: code } : ask);
        return finish();
      } catch (e) {
        if (!(e instanceof ApiError)) throw e;
        if (e.body.code === "runs_in_flight") {
          setRunning((e.body.runs as unknown[] | undefined)?.length ?? 1);
          return;
        }
        if (e.status === 404) throw new Error(`Taskiem holds nothing sealed under that ${by === "phone" ? "number" : "email"}. Check it, or try the other one you know them by.`, { cause: e });
        const methods = (e.body.methods as string[] | undefined) ?? [];
        if (e.body.step_up !== "required" || code) throw e;
        if (methods.includes("passkey")) {
          await post("/v1/pii/erase", { ...ask, passkey: await stepUpAssert("pii.erase", String(e.body.target)) });
          return finish();
        }
        if (!methods.includes("totp")) throw e;
        setCode("");
      }
    }, false);
  return (
    <section className="card" data-testid="erase-person">
      <h2 style={{ marginTop: 0 }}>Erase a person's details</h2>
      <p className="hint">
        For a customer, or anyone else, who asks you to forget them. Their name, numbers, address, messages and files in your business can no longer be read by
        anyone. Your orders, invoices and money log keep their amounts and dates. A chat they have with you in Taskiem closes for good. It cannot be undone.
      </p>
      {done && (
        <p className="notice ok" role="status">
          {done}
        </p>
      )}
      <ErrorBox error={act.error} />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void erase();
        }}
      >
        <div className="row" style={{ alignItems: "flex-end" }}>
          <Field label="You know them by">
            <select value={by} onChange={(e) => (setBy(e.target.value as By), reset())}>
              <option value="phone">Phone number</option>
              <option value="email">Email</option>
            </select>
          </Field>
          <Field label={by === "phone" ? "Their number" : "Their email"}>
            <input
              type={by === "phone" ? "tel" : "email"}
              value={value}
              autoComplete="off"
              required
              onChange={(e) => {
                setValue(e.target.value);
                setDone("");
                reset();
              }}
            />
          </Field>
        </div>
        <label className="row">
          <input type="checkbox" checked={sure} onChange={(e) => setSure(e.target.checked)} /> I have checked it is the right person, and I know it cannot be
          undone
        </label>
        {running > 0 && (
          <div className="warning" role="alert">
            <p>
              {running === 1 ? "A workflow is" : `${running} workflows are`} still working with this person's details. Wait for {running === 1 ? "it" : "them"} to
              finish, or stop {running === 1 ? "it" : "them"} now and erase.
            </p>
            <label className="row">
              <input type="checkbox" checked={stop} onChange={(e) => setStop(e.target.checked)} /> Stop {running === 1 ? "it" : "them"} and erase
            </label>
          </div>
        )}
        {code !== null && (
          <Field label="Authenticator code, to erase them">
            <input inputMode="numeric" autoComplete="one-time-code" maxLength={6} value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))} />
          </Field>
        )}
        <button className="danger" type="submit" disabled={act.busy || !sure || (code !== null && code.length !== 6)}>
          {act.busy ? "Erasing…" : "Erase for good"}
        </button>
      </form>
    </section>
  );
}
