// Giving some of a paid invoice back, and the emails about a plan
// (docs/operator-console.md#credit-notes).

import { useState, type FormEvent } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, withStepUp, type OpsBillingEmail, type OpsInvoiceView } from "./client";
import { creditWords, EMAIL_KINDS, emailKind, emailTo, noteTotal } from "./credits";
import { usePaged } from "./paged";
import { koboOf } from "./payments";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

/** What was given back of an invoice, and giving some more. */
export function GivenBack({ d, onDone }: { d: OpsInvoiceView; onDone: () => void }) {
  const { given: g, invoice: i } = d;
  const [told, setTold] = useState("");
  if (i.status !== "paid" && g.credits.length === 0) return null;
  return (
    <>
      <h2>Given back</h2>
      {g.credits.length === 0 && <p className="hint">Nothing.</p>}
      {g.credits.length > 0 && (
        <ul className="ops-bills">
          {g.credits.map((c) => (
            <li key={c.id} data-testid="ops-credit">
              <span>{creditWords(c)}</span>
              <span>{c.description}</span>
              <span className="hint">
                {when(c.at)} · {c.way === "note" ? `asked by ${c.asked_by.replace(/^operator:/, "")}, approved by ${c.approved_by.replace(/^operator:/, "")}` : `by ${c.approved_by.replace(/^operator:/, "")}`}. {c.reason}
              </span>
              {c.way === "note" && (
                <div>
                  <p>
                    <a className="button small" href={`/v1/ops/invoices/${i.id}/notes/${c.id}/pdf`} target="_blank" rel="noreferrer">
                      Open {c.number}
                    </a>
                  </p>
                  {!d.closed && (
                    <Ask
                      needs="billing.remind"
                      op="ops.credit.send"
                      target={c.id}
                      path={`/invoices/${i.id}/notes/${c.id}/send`}
                      button="Email the credit note again"
                      hint="It goes, as a PDF, to the business’s owners and the address it gave for its bills."
                      done="It is sent."
                      onDone={onDone}
                    />
                  )}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
      {told && (
        <div className="notice" role="status">
          {told}
        </div>
      )}
      {g.asked && (
        <p>
          Giving some of it back waits in <Link to="/ops/requests">Requests</Link>.
        </p>
      )}
      {!g.asked && g.left_kobo > 0 && <Give key={g.left_kobo} d={d} onDone={(t) => (setTold(t), onDone())} />}
    </>
  );
}

function Give({ d, onDone }: { d: OpsInvoiceView; onDone: (told: string) => void }) {
  const can = useCan();
  const alone = useAlone();
  const { invoice: i, given: g } = d;
  const credit = can("billing.manage") && !g.no_credit && !d.closed;
  const money = can("refund.ask") && !g.no_note;
  const [open, setOpen] = useState(false);
  const [way, setWay] = useState(credit ? "credit" : g.by_hand_only ? "hand" : "company");
  const [line, setLine] = useState("");
  const left = line === "" ? g.left_kobo : (g.lines[Number(line)] ?? 0);
  const [amount, setAmount] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!credit && !money) return null;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Give some of it back
        </button>
      </p>
    );
  const kobo = koboOf(amount);
  const total = noteTotal(d, kobo);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const what = { ...(line === "" ? {} : { line: Number(line) }), subtotal_kobo: kobo };
    void act.run(async () => {
      let told = "It has the credit.";
      if (way === "credit") await withStepUp("ops.credit.give", `${i.id}/${line === "" ? "all" : line}/${kobo}`, `/invoices/${i.id}/credit`, { ...what, reason: reason.trim() });
      else {
        const out = await ask("billing.note", i.id, reason.trim(), { ...what, by_hand: way === "hand" });
        told = askedWords(out, way === "hand" ? "Written down." : "It is on its way.", "Asked. Someone in Finance, or an Owner, approves it in Requests.");
      }
      toast(told);
      onDone(told);
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label="Give some of it back">
      <p className="hint">Its plan goes on as it is. The invoice does not change.</p>
      <Field label="For what">
        <select
          value={line}
          onChange={(e) => {
            setLine(e.target.value);
            const most = e.target.value === "" ? 0 : (g.lines[Number(e.target.value)] ?? 0);
            setAmount(most > 0 ? (most / 100).toFixed(2) : "");
          }}
        >
          <option value="">Any of the invoice</option>
          {i.lines.map((l, k) =>
            (g.lines[k] ?? 0) > 0 ? (
              <option key={k} value={k}>
                {l.description}
              </option>
            ) : null,
          )}
        </select>
      </Field>
      <Field label="Amount in naira, before VAT" hint={`At most ${naira(left)}.`}>
        <input inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} maxLength={20} />
      </Field>
      <Field label="How">
        <select value={way} onChange={(e) => setWay(e.target.value)}>
          {credit && <option value="credit">Credit, off its next invoice</option>}
          {money && !g.by_hand_only && <option value="company">Money, sent to where it came from</option>}
          {money && <option value="hand">Money, which someone sent already</option>}
        </select>
      </Field>
      {g.no_credit && <p className="hint">It cannot be credit: {g.no_credit}.</p>}
      {money && g.by_hand_only && <p className="hint">Taskiem cannot send money by itself: {g.by_hand_only}. Send it first, then write it down here.</p>}
      {way !== "credit" && kobo > 0 && kobo <= left && (
        <p>
          <strong>{naira(total)} goes back</strong>, with its VAT.
        </p>
      )}
      <Field label="Why (the business can read it in its audit log)" hint={way === "hand" ? "And how it was sent, with the bank’s reference. No account number." : undefined}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <p className="hint">
        {way === "credit"
          ? "No money moves. Its owners are emailed."
          : `The business gets a credit note by email. ${way === "hand" ? "" : "Money sent cannot be called back. "}${alone ? "You are alone, so it waits a day, and you can take it back until then." : "It takes two people: someone else approves it."}`}
      </p>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim() || kobo <= 0 || kobo > left}>
          {way === "credit" ? "Give it with passkey" : alone ? "Send with passkey" : "Ask with passkey"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

/** The emails businesses had about their plans; those of one, and reminding it. */
export function BillingEmails() {
  const [params, setParams] = useSearchParams();
  const about = params.get("about") ?? "";
  const tenant = params.get("tenant") ?? "";
  const q = new URLSearchParams({ about, tenant }).toString();
  const { first, rows, error, hasMore, more, busy, done } = usePaged<OpsBillingEmail, { emails: OpsBillingEmail[]; has_more: boolean }>("/billing-emails", q, "emails");
  const show = (to: string) => setParams(Object.fromEntries(Object.entries({ about: to, tenant }).filter(([, v]) => v)));
  return (
    <>
      <h1>Emails about plans</h1>
      <p className="hint">What Taskiem emailed businesses’ owners about paying for their plans. Taskiem reminds one that has not paid by itself, a few times before its plan is paused.</p>
      {tenant && <Reminder tenant={tenant} onDone={done} />}
      <div className="ops-chips" role="group" aria-label="Show">
        {EMAIL_KINDS.map((s) => (
          <button key={s.value} type="button" aria-pressed={about === s.value} className={about === s.value ? "primary" : ""} onClick={() => show(s.value)}>
            {s.label}
          </button>
        ))}
      </div>
      <ErrorBox error={error} />
      {!first && !error && <div className="empty">Loading…</div>}
      {first && rows.length === 0 && <div className="empty">None.</div>}
      {rows.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th>Business</th>
              <th>About</th>
              <th>Sent to</th>
              <th>When</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((e, k) => (
              <tr key={k} data-testid="ops-billing-email">
                <td className="primary">
                  <Link to={`/ops/tenants/${e.tenant_id}`}>{e.name}</Link>
                </td>
                <td data-label="About">
                  <span>
                    {emailKind(e.kind)}
                    {e.subject && <span className="hint"> · {e.subject}</span>}
                  </span>
                </td>
                <td data-label="Sent to">{emailTo(e) || "—"}</td>
                <td data-label="When">{when(e.at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {hasMore && (
        <p>
          <button type="button" onClick={() => void more()} disabled={busy}>
            {busy ? "Loading…" : "Load more"}
          </button>
        </p>
      )}
    </>
  );
}

function Reminder({ tenant, onDone }: { tenant: string; onDone: () => void }) {
  const { data, error } = useLoad(() => opsGet<{ name: string; reminder: { subject: string; body: string } | null }>(`/tenants/${tenant}/reminder`), [tenant]);
  if (!data) return <ErrorBox error={error} />;
  return (
    <section className="card" aria-labelledby="ops-reminder" data-testid="ops-reminder">
      <h2 id="ops-reminder">
        <Link to={`/ops/tenants/${tenant}`}>{data.name}</Link>
      </h2>
      {data.reminder ? (
        <>
          <p className="hint">A reminder now would say:</p>
          <p>
            <strong>{data.reminder.subject}</strong>
          </p>
          <p>{data.reminder.body}</p>
          <Ask
            needs="billing.remind"
            op="ops.invoice.remind"
            target={tenant}
            path={`/tenants/${tenant}/reminder`}
            button="Send this reminder"
            hint="It goes to the business’s owners and the address it gave for its bills, once a day at most, Taskiem’s own reminders counted."
            done="It is reminded."
            onDone={onDone}
          />
        </>
      ) : (
        <p>There is nothing to remind it of.</p>
      )}
      <p>
        <Link to="/ops/billing-emails">Every business’s emails</Link>
      </p>
    </section>
  );
}
