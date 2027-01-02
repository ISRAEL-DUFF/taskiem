// What is wrong with money (docs/operator-console.md#money-alarms): alarms
// someone puts right and closes, and payments whose end nobody knows.

import { useState } from "react";
import { Link } from "react-router-dom";
import { naira } from "../lib/invoices";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, opsPost, withStepUp, type MoneyAlarm, type StuckCheck, type StuckPayment } from "./client";
import { ask, askedWords } from "./Requests";
import { SendBack } from "./SendBack";

const RUNBOOKS = "https://github.com/israel-duff/taskiem/blob/main/docs/runbooks";

/** What each alarm is, and what is done about it. */
export const ALARMS: Record<MoneyAlarm["kind"], { title: string; todo: string; at: string }> = {
  charged_twice: {
    title: "A business is owed a payment back",
    todo: "Open the payment, and send it back. This closes by itself once all of it is on its way.",
    at: "a-business-is-owed-a-payment-back",
  },
  no_owner: {
    title: "Money came in for a wallet with no owner",
    todo: "Look up whose wallet it is: record it for them, or send it back to who paid it.",
    at: "money-with-no-owner",
  },
  closed_wallet: {
    title: "A closed account may still hold money",
    todo: "Look up what the wallet holds now. What is left is the person’s: ask them for a bank account in their own name, and send it there.",
    at: "a-closed-account-holding-money",
  },
  records_differ: {
    title: "A day of records does not agree",
    todo: "See which payments differ in Records check, and put each right there. Then close this.",
    at: "a-day-of-records-that-does-not-agree",
  },
  app_untold: {
    title: "A company took a payment in its app and never answered",
    todo: "The money is in the company’s wallet and the person was sent to them. Reach the company: its system must answer for the payment, or send it back. If it keeps doing this, pause its app.",
    at: "a-company-that-does-not-answer-for-a-payment",
  },
  group_back: {
    title: "Money a group owes back has not gone",
    todo: "A group was paying a bill together, and this must go back to the person who paid. It is still in the group’s wallet. See why it has not gone; never send it a second time before the bank says the first did not go.",
    at: "money-a-group-owes-back",
  },
  group_out: {
    title: "A payment a group agreed to has not gone",
    todo: "A group paid a bill together and agreed to send it. Ask the bank what became of it; never send it a second time before the bank says the first did not go. When it took a larger fee than the bill held, put the difference back into the group’s wallet.",
    at: "a-payment-a-group-agreed-to",
  },
};

export function MoneyAlarms() {
  return (
    <>
      <h1>Money alarms</h1>
      <Alarms />
      <Stuck />
      <p className="hint">
        A job that moves or counts money and has stopped is in <Link to="/ops/jobs">Background jobs</Link>.
      </p>
    </>
  );
}

function Alarms() {
  const [told, setTold] = useState("");
  const { data, error, reload } = useLoad(() => opsGet<{ alarms: MoneyAlarm[] }>("/money/alarms"), []);
  return (
    <section aria-labelledby="ops-alarms">
      <h2 id="ops-alarms">To put right</h2>
      <p className="hint">Each stays here until someone deals with it and says how. Closing one moves no money: do what is owed first.</p>
      {told && (
        <div className="notice" role="status">
          {told}
        </div>
      )}
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.alarms.length === 0 && <div className="empty">No money alarm is open.</div>}
      {data?.alarms.map((a) => <Alarm key={a.id} a={a} onDone={(msg) => (setTold(msg), reload())} />)}
    </section>
  );
}

const DETAIL: Record<string, string> = { why: "Why", paid_reference: "The payment that counted", invoice: "Invoice", wallet: "Wallet at iswallet", from_tenant: "Sent from the wallet of", differ: "Do not agree", not_checked: "Could not be looked at" };

function Alarm({ a, onDone }: { a: MoneyAlarm; onDone: (told: string) => void }) {
  const can = useCan();
  const [note, setNote] = useState("");
  const act = useAction();
  const k = ALARMS[a.kind];
  const going = a.returning || (a.return && ["sending", "sent"].includes(a.return.state));
  return (
    <article className="card" style={{ marginTop: 16 }} data-testid="ops-money-alarm">
      <h3 style={{ marginTop: 0 }}>{k.title}</h3>
      <dl className="kv">
        <div>
          <dt>Amount</dt>
          <dd>{a.amount_kobo === null ? "Not known" : naira(a.amount_kobo)}</dd>
        </div>
        <div>
          <dt>When</dt>
          <dd>{fmtTime(a.at)}</dd>
        </div>
        {a.business && (
          <div>
            <dt>Business</dt>
            <dd>{can("business.view") ? <Link to={`/ops/tenants/${a.business}`}>{a.business_name}</Link> : a.business_name}</dd>
          </div>
        )}
        <div>
          <dt>Reference</dt>
          <dd style={{ overflowWrap: "anywhere" }}>{a.ref}</dd>
        </div>
        {Object.entries(a.detail).map(([key, v]) => (
          <div key={key}>
            <dt>{DETAIL[key] ?? (key.charAt(0).toUpperCase() + key.slice(1)).replaceAll("_", " ")}</dt>
            <dd style={{ overflowWrap: "anywhere" }}>{key === "why" ? v.replaceAll("_", " ") : v}</dd>
          </div>
        ))}
      </dl>
      {a.kind === "charged_twice" && a.ref.startsWith("tkm-") && (
        <p>
          <Link to={`/ops/payments?reference=${encodeURIComponent(a.detail.payment ?? a.ref)}`}>Open the payment</Link>
        </p>
      )}
      <p>
        {k.todo} <a href={`${RUNBOOKS}/money-alarms.md#${k.at}`}>Step by step</a>
        {a.kind === "records_differ" && (
          <>
            {" "}
            <Link to="/ops/records">Open Records check</Link>
          </>
        )}
      </p>
      {(a.kind === "no_owner" || a.kind === "closed_wallet") && <SendBack a={a} onDone={onDone} />}
      {!going && (
        <form
          style={{ marginTop: 16 }}
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await withStepUp("ops.money.alarm.close", a.id, `/money/alarms/${a.id}/close`, { note: note.trim() });
              onDone("Closed.");
            }, false);
          }}
        >
          <Field label="How it was dealt with" hint="What someone else could check later, without anyone’s name or number.">
            <input value={note} onChange={(e) => setNote(e.target.value)} maxLength={1000} placeholder="Refunded on Paystack, 3 January" />
          </Field>
          <ErrorBox error={act.error} />
          <button disabled={act.busy || !note.trim()}>Close with passkey</button>
        </form>
      )}
    </article>
  );
}

const KINDS: Record<StuckPayment["kind"], string> = {
  withdrawal: "Withdrawal",
  payment: "Payment",
  purchase: "Purchase",
  bill: "Supplier’s bill",
  payout: "Payment by a workflow",
  many: "Payments to several people",
  other: "Something that is not a payment",
};

function Stuck() {
  const [told, setTold] = useState("");
  const { data, error, reload } = useLoad(() => opsGet<{ payments: StuckPayment[] }>("/money/stuck"), []);
  return (
    <section aria-labelledby="ops-stuck">
      <h2 id="ops-stuck">Stuck payments</h2>
      <p className="hint">
        Money that left a person or a business, or may have, and nobody knows how it ended. The payment company’s records decide. Nothing here sends money again.{" "}
        <a href={`${RUNBOOKS}/stuck-withdrawals.md`}>Step by step</a>
      </p>
      {told && (
        <div className="notice" role="status">
          {told}
        </div>
      )}
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.payments.length === 0 && <div className="empty">None is stuck.</div>}
      {data?.payments.map((p) => <StuckOne key={p.run} p={p} onDone={(msg) => (setTold(msg), reload())} />)}
    </section>
  );
}

function StuckOne({ p, onDone }: { p: StuckPayment; onDone: (msg: string) => void }) {
  const can = useCan();
  const alone = useAlone();
  const [c, setC] = useState<StuckCheck | null>(null);
  const [said, setSaid] = useState<"" | "paid" | "not_paid">("");
  const [reason, setReason] = useState("");
  const act = useAction();
  const company = c?.provider || (p.business ? "the payment company" : "iswallet");
  return (
    <article className="card" style={{ marginTop: 16 }} data-testid="ops-stuck">
      <h3 style={{ marginTop: 0 }}>
        {KINDS[p.kind]}
        {p.amount_kobo > 0 && ` of ${naira(p.amount_kobo)}`}
        {p.to && ` to ${p.to}`}
      </h3>
      <p>
        {!p.business ? "From a person’s own wallet" : can("business.view") ? <Link to={`/ops/tenants/${p.business}`}>{p.business_name}</Link> : p.business_name}
      </p>
      <p className="hint">
        {fmtTime(p.at)}. {p.state === "parked" ? "It may or may not have left: the answer never reached Taskiem." : "It left, and the bank never said how it ended."}
        {p.business && p.state === "parked" && " The business can settle it too, on its run’s page."}
      </p>
      {p.settling ? (
        <p>
          Settling it waits in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : p.kind === "other" ? (
        <p>It cannot be settled here: ask an Engineer to look at its run, {p.run}.</p>
      ) : (
        <button type="button" disabled={act.busy} onClick={() => void act.run(async () => setC(await opsPost<StuckCheck>(`/money/stuck/${p.run}/check`)), false)}>
          {c ? `Ask ${company} again` : `Ask ${company}`}
        </button>
      )}
      {c && !p.settling && (
        <p role="status" style={{ marginTop: 12 }}>
          <strong>{c.says}.</strong>
          {!c.settles && !c.needs_told && " Nothing can be settled yet"}
          {!c.settles && !c.needs_told && (c.verdict === "on_its_way" ? ": it is the business’s own account there, so the business asks them." : ": try later.")}
          {c.verdict === "on_its_way" && c.settles && " Settling it sets Taskiem waiting for the bank’s word again."}
        </p>
      )}
      {c && !p.settling && (c.settles || c.needs_told) && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              const out = await ask("payment.settle", p.run, reason.trim(), said ? { told: said } : {});
              onDone(askedWords(out, "Settled.", "Asked. Someone else in Finance, or an Owner, approves it in Requests."));
            }, false);
          }}
        >
          {c.needs_told && (
            <Field label="What someone at iswallet told you" hint="Write to them with the payout’s id above, and say below who answered and when.">
              <select value={said} onChange={(e) => setSaid(e.target.value as typeof said)}>
                <option value="">Not asked yet</option>
                <option value="paid">It was paid</option>
                <option value="not_paid">It was not paid, or came back</option>
              </select>
            </Field>
          )}
          <Field label="Why" hint="Kept with the payment. No account number or phone number.">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} placeholder="Ticket 12: they asked" />
          </Field>
          <p className="hint">
            {company} is asked again when it is settled, and {p.business ? "the business’s owners are" : "the person is"} told how it ended.{" "}
            {alone ? "You are alone, so it waits a day, and you can take it back until then." : "It takes two people: someone else approves it."}
          </p>
          <button className="primary" disabled={act.busy || !reason.trim() || (c.needs_told && !said)}>
            {alone ? "Settle with passkey" : "Ask to settle with passkey"}
          </button>
        </form>
      )}
      <ErrorBox error={act.error} />
    </article>
  );
}
