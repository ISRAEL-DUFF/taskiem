// Money in a wallet nobody holds, and money left in a closed account's
// (docs/operator-console.md#money-to-send-back): look up whose it is, then
// record it for its owner, or ask for it to be sent back.

import { useState } from "react";
import { Link } from "react-router-dom";
import { naira } from "../lib/invoices";
import { ErrorBox, Field, fmtTime, useAction } from "../ui";
import { useAlone, useCan } from "./can";
import { opsPost, withStepUp, type MoneyAlarm, type MoneyFound, type MoneyReturn } from "./client";
import { ask, askedWords } from "./Requests";

/** What stopped or slows a return, in words. */
const TROUBLE: Record<string, string> = {
  ON_HOLD: "payments out are on hold",
  INSUFFICIENT_FUNDS: "the wallet does not hold enough for it and the bank’s fee",
  LIMIT_EXCEEDED: "it is over the wallet’s limit at iswallet",
  ACCOUNT_FROZEN: "the bank account is frozen",
  WALLET_TAKEN: "the wallet has its owner again, so the money is theirs",
  told: "iswallet told us so",
};

export function returnWords(r: MoneyReturn): string {
  const to = r.how === "wallet" ? "the Taskiem wallet it came from" : `${r.bank || "a bank"} ••${r.last4}${r.account_name ? `, ${r.account_name}` : ""}`;
  const what = `${naira(r.amount_kobo)} to ${to}`;
  const why = r.error ? (TROUBLE[r.error] ?? (r.error === "OTHER" ? "" : `iswallet says ${r.error}`)) : "";
  if (r.state === "failed") return `${what} did not go${why ? `: ${why}` : ": the bank sent it back"}. Look it up and ask again.`;
  if (r.state === "paid") return `${what} arrived. This closes by itself in a few minutes.`;
  if (r.state === "sent") return `${what} is with the bank. This closes by itself when it arrives.`;
  return `${what} is being sent${why ? `, but ${why}` : ""}. Taskiem keeps trying, and it can go only once.`;
}

export function SendBack({ a, onDone }: { a: MoneyAlarm; onDone: (told: string) => void }) {
  const can = useCan();
  const alone = useAlone();
  const [f, setF] = useState<MoneyFound | null>(null);
  const [banks, setBanks] = useState<{ code: string; name: string }[]>([]);
  const [bank, setBank] = useState("");
  const [number, setNumber] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  if (a.returning) {
    return (
      <p>
        {a.return ? "How it ended" : "Sending it back"} waits in <Link to="/ops/requests">Requests</Link>.
      </p>
    );
  }
  const going = a.return && a.return.state !== "failed";
  const look = () =>
    act.run(async () => {
      const out = await opsPost<{ found: MoneyFound; banks?: { code: string; name: string }[] }>(`/money/alarms/${a.id}/look`);
      setF(out.found);
      setBanks(out.banks ?? []);
    }, false);
  const person = f?.can === "pay_person";
  const record = f?.can === "record";
  return (
    <>
      {a.return && (
        <p role="status">
          {returnWords(a.return)} <span className="hint">{fmtTime(a.return.at)}</span>
        </p>
      )}
      {a.return?.told && <HowItEnded a={a} onDone={onDone} />}
      {!going && (
        <button type="button" disabled={act.busy} onClick={() => void look()}>
          {f ? "Look it up again" : "Look it up"}
        </button>
      )}
      {f && !going && (
        <p role="status" style={{ marginTop: 12 }}>
          <strong>{f.says}.</strong> {f.business && can("business.view") && <Link to={`/ops/tenants/${f.business}`}>Open the business</Link>}
          {f.holds_kobo !== null && ` The wallet holds ${naira(f.holds_kobo)} now.`}
        </p>
      )}
      {f && !going && f.can !== "nothing" && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              if (record) {
                await withStepUp("ops.money.record", a.id, `/money/alarms/${a.id}/record`, { reason: reason.trim() });
                onDone("Recorded for the wallet’s owner, and closed.");
                return;
              }
              const out = await ask("money.return", a.id, reason.trim(), person ? { bank_code: bank, account_number: number } : {});
              onDone(askedWords(out, "It is on its way.", "Asked. Someone else in Finance, or an Owner, approves it in Requests."));
            }, false);
          }}
        >
          {record && <p className="hint">Taskiem reads the wallet back from iswallet and writes the payment into its owner’s list. No money moves.</p>}
          {!record && (
            <p>
              {naira(f.amount_kobo)} {person ? "would go to the account below" : `would go back to ${f.to}`}
              {f.to.includes("••") || person ? ", after the bank’s fee." : "."}
            </p>
          )}
          {person && (
            <>
              <div className="notice">Moderators closed this account. Read why first: if it was for fraud, or a lawful request asks about it, nothing is paid until an Owner says so.</div>
              <Field label="The person’s bank">
                <select value={bank} onChange={(e) => setBank(e.target.value)}>
                  <option value="">Choose</option>
                  {banks.map((b) => (
                    <option key={b.code} value={b.code}>
                      {b.name}
                    </option>
                  ))}
                </select>
              </Field>
              <Field label="Account number" hint="Taskiem asks the bank whose it is, and takes only one in the name the wallet was in. It is forgotten once the money arrives.">
                <input value={number} onChange={(e) => setNumber(e.target.value.replace(/\D/g, "").slice(0, 10))} inputMode="numeric" autoComplete="off" />
              </Field>
            </>
          )}
          <Field label="Why" hint="No account number or phone number.">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} placeholder={record ? "Its connection is back" : "Case 12: asked by who paid"} />
          </Field>
          {!record && (
            <p className="hint">
              Money sent cannot be called back. {alone ? "You are alone, so it waits a day, and you can take it back until then." : "It takes two people: someone else approves it."}
            </p>
          )}
          <button className="primary" disabled={act.busy || !reason.trim() || (person && (!bank || number.length !== 10))}>
            {record ? "Record it with passkey" : alone ? "Send with passkey" : "Ask to send with passkey"}
          </button>
        </form>
      )}
      <ErrorBox error={act.error} />
    </>
  );
}

/** What iswallet told staff of a return its records never say the end of. */
function HowItEnded({ a, onDone }: { a: MoneyAlarm; onDone: (told: string) => void }) {
  const alone = useAlone();
  const [told, setTold] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  return (
    <form
      aria-label="How it ended"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const out = await ask("money.returned", a.id, reason.trim(), { told });
          onDone(askedWords(out, "Recorded.", "Asked. Someone else in Finance, or an Owner, approves it in Requests."));
        }, false);
      }}
    >
      <p>It has been more than a day, and iswallet’s records do not say how it ended. Ask them, then say what they told you.</p>
      <Field label="What iswallet told you" hint="If it did not arrive, it can be sent again.">
        <select value={told} onChange={(e) => setTold(e.target.value)}>
          <option value="">Choose</option>
          <option value="paid">It arrived</option>
          <option value="not_paid">It did not arrive, and is back in the wallet</option>
        </select>
      </Field>
      <Field label="Who told you, and when" hint="No account number or phone number.">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} placeholder="iswallet support, ticket 81, 3 January" />
      </Field>
      <p className="hint">{alone ? "You are alone, so it waits a day, and you can take it back until then." : "It takes two people: someone else approves it."}</p>
      <ErrorBox error={act.error} />
      <button className="primary" disabled={act.busy || !told || !reason.trim()}>
        {alone ? "Record with passkey" : "Ask to record with passkey"}
      </button>
    </form>
  );
}
