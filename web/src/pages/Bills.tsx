import { atClock, duePast } from "../lib/due";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { get, post, put } from "../api";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { approverLine, billHero, billPath, billsDue, ordersDue, payByWords, billState, billStatus, namesWords, payFromLine, roleWords, sentLine, type Bill, type BillPayOn } from "../lib/bills";
import { atWords } from "../lib/orderpay";
import { dateLabel, naira, toKobo } from "../lib/invoices";
import { useCallback, useEffect, useRef, useState } from "react";
import { DocThread } from "./Conversation";
import { useBillPay } from "./PayByTransfer";
import { WAY_WORDS } from "../lib/paybytransfer";
import { sayPayNow, useBillWallet } from "./BillPayNow";
import { pendingLine, payingNow, underWay } from "../lib/billPayNow";
import { useBillMarks } from "./TreatLine";
import { EmptyState, ErrorBox, Field, fmtTime, Item, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { VoiceTextarea } from "../voiceType";

// Bills (business links L1; docs/spec/business-links.md §6): linked
// suppliers' invoices, in the buyer's business. The supplier's figures
// are its invoice's, kept up to date by Taskiem.

function StatusPill({ status }: { status: Bill["status"] | "sent" }) {
  const s = billStatus(status);
  return <span className={`badge sf-status ${s.tone}`}>{s.label}</span>;
}

/** Money off a bill, or back of it, for what did not come. */
function NotCome({ id, title, kobo, at, words }: { id: string; title: string; kobo: number; at?: string; words: string }) {
  return (
    <section className="card" aria-labelledby={id} data-testid={id}>
      <h2 id={id}>{title}</h2>
      <Items label={title}>
        <Row icon="refund" tone="ok" title="For what did not come" side={<strong>{naira(kobo)}</strong>} sub={<span className="sub">{[words, at ? atWords(at) : ""].filter(Boolean).join(" · ")}</span>} />
      </Items>
    </section>
  );
}

/** /bills and /bills/:id: the bills, and one of them; on a wide window the one
 * beside the list, and how bills are paid while none is open. */
export function BillsPage() {
  const { id } = useParams();
  const { can } = useAuth();
  const split = useSplit();
  // A press on the open one shows on its row at once.
  const [changed, setChanged] = useState(0);
  const onChanged = useCallback(() => setChanged((n) => n + 1), []);
  if (!split) return id ? <BillPage /> : <Bills />;
  return <Split list={<Bills openId={id} changed={changed} beside />} open={id && <BillPage key={id} onChanged={onChanged} />} rest={can("invoice.manage") && <PayingBills />} label="The open bill" closed="/bills" />;
}

/** The bills from linked suppliers: those still to pay, by due date. */
function Bills({ openId, changed = 0, beside }: { openId?: string; changed?: number; beside?: boolean }) {
  const open = useLoad(() => get<{ bills: Bill[] }>("/v1/bills"), []);
  const done = useLoad(() => get<{ bills: Bill[] }>("/v1/bills?status=paid"), []);
  const list = open.data?.bills;
  const { can } = useAuth();
  useEffect(() => {
    if (!changed) return;
    open.reload();
    done.reload();
  }, [changed, open.reload, done.reload]);
  return (
    <>
      <PageHeader title="Bills" description="Invoices from linked suppliers on Taskiem. What they say is the supplier's own, kept up to date." />
      <ErrorBox error={open.error ?? done.error} />
      {!list ? (
        <Skeleton rows={3} label="Loading the bills…" />
      ) : (
        <>
          <section className="hero" aria-label="Left to pay" data-testid="bills-hero">
            <div className="hero-top">
              <span className="hero-label">Left to pay</span>
              <span className="hero-tag">
                {list.length} {list.length === 1 ? "bill" : "bills"}
              </span>
            </div>
            <div className="hero-amount">{naira(billsDue(list))}</div>
            <p className="hero-sub">
              To linked suppliers on Taskiem{ordersDue(list) > 0 ? ` · ${naira(ordersDue(list))} more for orders to pay now` : ""}
            </p>
          </section>
          {can("invoice.manage") && !beside && <PayingBills />}
          {list.length === 0 ? (
            <EmptyState icon="invoices" action={<Link className="button" to="/chat">Linked businesses</Link>}>
              No bills to pay. An invoice a linked supplier sends you arrives here.
            </EmptyState>
          ) : (
            <Items label="Bills to pay">
              {list.map((b) => (
                <BillRow key={b.id} b={b} current={b.id === openId} />
              ))}
            </Items>
          )}
          {(done.data?.bills.length ?? 0) > 0 && (
            <section aria-label="Paid">
              <h2>Paid</h2>
              <Items label="Bills paid">
                {done.data?.bills.map((b) => <BillRow key={b.id} b={b} current={b.id === openId} />)}
              </Items>
            </section>
          )}
        </>
      )}
    </>
  );
}

/** Still owed past its due day, or the time of it. */
const wasDue = (b: Bill) => b.due_kobo > 0 && b.status !== "void" && duePast(b.due_on, b.due_time);

function BillRow({ b, current }: { b: Bill; current?: boolean }) {
  const due = payByWords(b) ? payByWords(b) : b.due_on ? `${wasDue(b) ? "was due" : "due"} ${dateLabel(b.due_on)}${atClock(b.due_time)}` : "no due date";
  return (
    <Item
      to={`/bills/${encodeURIComponent(b.id)}`}
      icon="invoices"
      tone={billStatus(billState(b)).tone}
      title={b.supplier_name}
      side={naira(b.status === "paid" || billState(b) === "sent" ? b.amount_kobo : b.due_kobo)}
      sub={`${b.reference} · ${due}`}
      sideSub={<StatusPill status={billState(b)} />}
      testid="bill"
      current={current}
    />
  );
}

/** One bill: what is left to pay first, then its lines. */
export function BillPage({ onChanged }: { /** Told when it is read again: the list beside it is too. */ onChanged?: () => void } = {}) {
  const { id = "" } = useParams();
  const { data: b, error, reload: again } = useLoad(() => get<Bill>(billPath(id)), [id]);
  const reload = useCallback(() => {
    again();
    onChanged?.();
  }, [again, onChanged]);
  const { can } = useAuth();
  // Each line's label, and where it went, from our order (the buyer's side).
  const mark = useBillMarks(b?.lines);
  const h = b ? billHero(b) : undefined;
  const pct = h ? Math.round(h.paid * 100) : 0;
  // A payment from the wallet on its way: read again until it lands.
  const paying = !!b && payingNow(b);
  const rounds = useRef(0);
  useEffect(() => {
    if (!paying) {
      rounds.current = 0;
      return;
    }
    if (rounds.current++ > 60) return;
    const t = window.setTimeout(reload, 3000);
    return () => window.clearTimeout(t);
  }, [paying, b, reload]);
  return (
    <>
      <p className="crumbs">
        <Link to="/bills" aria-label="Back to Bills">
          Bills
        </Link>
      </p>
      <PageHeader title={b ? `${b.reference} from ${b.supplier_name}` : "Bill"} />
      <ErrorBox error={error} />
      {!b || !h ? (
        !error && <Skeleton rows={3} label="Loading the bill…" />
      ) : (
        <>
          <section className="hero" aria-label="What is left to pay" data-testid="bill-hero">
            <div className="hero-top">
              <span className="hero-label">{h.label}</span>
              <span className="hero-tag">{billStatus(billState(b)).label}</span>
            </div>
            <div className="hero-amount">{naira(h.kobo)}</div>
            <p className="hero-sub">{h.sub}</p>
            {b.status !== "void" && (
              <div className="hero-bar" role="img" aria-label={`${pct}% paid`}>
                <span style={{ width: `${pct}%` }} />
              </div>
            )}
            <dl className="hero-foot">
              <div>
                <dt>Supplier</dt>
                <dd>{b.supplier_name}</dd>
              </div>
              <div>
                <dt>Due</dt>
                <dd>{payByWords(b) ? `${payByWords(b).replace(/^p/, "P")}, or the order cancels itself` : b.due_on ? `${wasDue(b) ? "Was due " : ""}${dateLabel(b.due_on)}${atClock(b.due_time)}` : "No date set"}</dd>
              </div>
            </dl>
          </section>
          {underWay(b) && (
            <div className="notice" role="status" data-testid="bill-paying">
              {pendingLine(b) || `A payment of ${naira(b.paying_kobo)} from Taskiem is under way: it waits for approval, then for the bank.`}
            </div>
          )}
          {sentLine(b) && <p className="hint">{sentLine(b)}</p>}
          {b.uncounted?.map((p) => <Uncounted key={p.payment_id} bill={b} payment={p} onDone={reload} />)}
          {can("invoice.manage") && <BillPay bill={b} onDone={reload} />}
          {b.disputed && (
            <div className="warning" role="note" data-testid="bill-queried">
              You queried this bill. It is not paid from Taskiem until {b.supplier_name} settles the query.
            </div>
          )}
          {b.due_kobo > 0 && (b.pay_account_number || (b.pay_link && !can("invoice.manage"))) && (
            <section className="card" aria-labelledby="bill-pay" data-testid="bill-pay">
              <h2 id="bill-pay">How to pay</h2>
              {b.pay_account_number && (
                <p>
                  Transfer to <strong className="mono">{b.pay_account_number}</strong>
                  {b.pay_bank_name ? ` (${b.pay_bank_name})` : ""}, the account {b.supplier_name} gave your business, with <strong>{b.reference}</strong> in the
                  transfer's note: it is counted towards this invoice by itself. Without it, it counts towards your oldest invoice from {b.supplier_name} first.
                </p>
              )}
              {b.pay_link && !can("invoice.manage") && (
                <p>
                  <a className="button" href={b.pay_link} target="_blank" rel="noreferrer">
                    Pay on the invoice's page
                  </a>
                </p>
              )}
            </section>
          )}
          {(b.off_kobo ?? 0) > 0 && (
            <NotCome id="bill-off" title="Taken off" kobo={b.off_kobo ?? 0} at={b.off_at} words={b.status === "paid" || b.status === "void" ? "Off what you owed" : "Off what you still owe"} />
          )}
          {(b.back_kobo ?? 0) > 0 && (
            <NotCome id="bill-back" title="Money back" kobo={b.back_kobo ?? 0} at={b.back_at} words={b.back_by_hand ? `Sent back to you by ${b.supplier_name}` : "Back in your wallet"} />
          )}
          <section className="card" aria-labelledby="bill-lines">
            <h2 id="bill-lines">What it is for</h2>
            <table>
              <thead>
                <tr>
                  <th scope="col">Description</th>
                  <th scope="col">Quantity</th>
                  <th scope="col">Price each</th>
                  <th scope="col">Amount</th>
                </tr>
              </thead>
              <tbody>
                {b.lines.map((l, i) => (
                  <tr key={i}>
                    <td>
                      {l.description}
                      {mark?.(l)}
                    </td>
                    <td>{l.quantity}</td>
                    <td className="sf-price">{naira(l.unit_kobo)}</td>
                    <td className="sf-price">{naira(l.quantity * l.unit_kobo)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
            <p className="lines-total">
              <span>Total</span>
              <strong className="sf-price">{naira(b.amount_kobo)}</strong>
            </p>
            <p className="hint">Brought up to date {fmtTime(b.mirrored_at)}. The supplier's invoice is the record: a change to it shows here.</p>
          </section>
          {can("invoice.manage") && b.status !== "void" && b.status !== "paid" && <BillActions bill={b} onDone={reload} />}
          <DocThread doc="bill" reference={b.reference} other={b.supplier_name} />
        </>
      )}
    </>
  );
}

/** Pay on a bill (the payments flow, part 1): the ways to pay in a sheet,
 * transfer first, or straight to the only one; the account number on the
 * page once one was given. */
function BillPay({ bill, onDone }: { bill: Bill; onDone: () => void }) {
  const act = useAction();
  const pay = useBillPay(
    bill,
    () => void act.run(async () => (await post(`${billPath(bill.id)}/pay`), onDone()), "Sent for approval"),
    onDone,
  );
  // "Pay the next one" opens a bill with ?pay=1: its Pay is pressed.
  const [params, setParams] = useSearchParams();
  const started = useRef(false);
  const { start, ways, checkoutOnly } = pay;
  useEffect(() => {
    if (started.current || params.get("pay") !== "1") return;
    started.current = true;
    setParams({}, { replace: true });
    if (bill.due_kobo > 0 && ways.length > 0 && !checkoutOnly) start();
  }, [params, setParams, bill.due_kobo, ways, checkoutOnly, start]);
  // Pay from wallet (or Ask to, for staff), as the server's ways say.
  const wallet = useBillWallet(bill, (out, q) => {
    sayPayNow(out, q);
    onDone();
  });
  // A number open, or a payment under way: that is shown, never Pay.
  const live = pay.transfer && (pay.transfer.state === "open" || pay.transfer.state === "asking");
  const due = bill.due_kobo > 0 && (ways.length > 0 || !!wallet.way) && !underWay(bill);
  // Done: the sheet closes and the bill is read again.
  const done = () => {
    pay.close();
    onDone();
  };
  return (
    <>
      <ErrorBox error={act.error} />
      {wallet.said}
      {due && !live && (
        <p className="row-actions" data-testid="bill-pay-button">
          {ways.length === 0 ? null : checkoutOnly ? (
            <a className={wallet.way ? "button" : "button primary"} href={checkoutOnly} target="_blank" rel="noreferrer">
              Pay {naira(bill.due_kobo)}
              <span className="sr-only"> on {bill.supplier_name}'s checkout (opens a new tab)</span>
            </a>
          ) : (
            <button type="button" className={wallet.way ? undefined : "primary"} disabled={act.busy} onClick={start}>
              {wallet.way ? (ways.length === 1 && ways[0] ? WAY_WORDS[ways[0]] : "Other ways to pay") : `Pay ${naira(bill.due_kobo)}`}
            </button>
          )}
          {wallet.button("primary")}
        </p>
      )}
      {bill.due_kobo > 0 && !due && !live && !underWay(bill) && bill.ways_to_pay?.length === 0 && (
        <p className="hint" data-testid="bill-no-way">
          There is no way to pay {bill.supplier_name} from Taskiem yet: they have given no account number or payment page. Pay them another way, then say so here.
        </p>
      )}
      {pay.card}
      {pay.step && (
        <Modal title={pay.step === "transfer" ? "Pay by transfer" : `Pay ${naira(bill.due_kobo)}`} onClose={pay.step === "transfer" ? done : pay.close}>
          {pay.content}
          <p className="row-actions">
            <button type="button" onClick={pay.step === "transfer" ? done : pay.close}>
              {pay.step === "transfer" ? "Done" : "Not now"}
            </button>
          </p>
        </Modal>
      )}
      {wallet.open && (
        <Modal title={`Pay ${naira(bill.due_kobo)} to ${bill.supplier_name}`} onClose={wallet.close}>
          {wallet.view}
          <div className="tk-form-foot-two">{wallet.foot}</div>
        </Modal>
      )}
    </>
  );
}

/** Paying bills (Money › Bills, at the top): on for everyone with a
 * Taskiem wallet, set up by the first Pay from wallet; turned off, bills
 * offer transfer only. The account they are paid from, and who approves. */
function PayingBills() {
  const { me, can } = useAuth();
  // The server's rule: only who may pay changes how bills are paid.
  const may = can("money.pay") || !!me?.roles.includes("owner");
  const settings = useLoad(() => get<BillPayOn>("/v1/bills/pay/settings"), []);
  const act = useAction();
  const s = settings.data;
  if (!s) return settings.error ? <ErrorBox error={settings.error} /> : null;
  const change = (body: Record<string, unknown>, done: string) =>
    void act.run(async () => (await put("/v1/bills/pay/settings", body), settings.reload()), done);
  return (
    <section className="card" aria-labelledby="paying-bills" data-testid="paying-bills">
      <h2 id="paying-bills">Paying bills</h2>
      <ErrorBox error={act.error} />
      {!may && <p className="hint">An owner, or someone who may pay, changes these.</p>}
      <label className="switch-line">
        <input type="checkbox" checked={s.on} disabled={act.busy || !may} onChange={(e) => change({ on: e.target.checked }, e.target.checked ? "Paying bills from your wallet is on" : "Paying bills from your wallet is off")} />{" "}
        Pay bills from Taskiem
      </label>
      <p className="hint">{s.on ? "Pay suppliers' bills from their chat, at once" : "Bills are not paid from your wallet. The other ways to pay stay."}</p>
      {s.waiting && <p className="hint">Waiting for {namesWords(s.waiting.approvers)} to approve paying bills from your wallet</p>}
      <Field label="Pay from" hint={payFromLine(s.account)}>
        <select value={s.account?.connection ?? ""} disabled={act.busy || !may || s.accounts.length === 0} onChange={(e) => change({ account: e.target.value }, "Saved")}>
          {s.accounts.map((a) => (
            <option key={a.connection} value={a.connection}>
              {a.name}
            </option>
          ))}
        </select>
      </Field>
      <Field label="Who approves" hint={approverLine(s.approver_role)}>
        <select value={s.approver_role} disabled={act.busy || !may} onChange={(e) => change({ approver_role: e.target.value }, "Saved")}>
          {s.roles.map((r) => (
            <option key={r} value={r}>
              {roleWords(r)}
            </option>
          ))}
        </select>
      </Field>
    </section>
  );
}

/** A payment that reached the supplier and is not counted towards their
 * invoice after three days: the business says it was for this bill, and the
 * supplier is told. */
function Uncounted({ bill, payment, onDone }: { bill: Bill; payment: { payment_id: string; amount_kobo: number }; onDone: () => void }) {
  const act = useAction();
  return (
    <div className="warning" role="note" data-testid="bill-uncounted">
      <p>
        Your {naira(payment.amount_kobo)} reached {bill.supplier_name}, but it is not counted towards {bill.reference} yet. They may have counted it on an older invoice.
      </p>
      <ErrorBox error={act.error} />
      <button
        type="button"
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => (await post(`${billPath(bill.id)}/payments/${encodeURIComponent(payment.payment_id)}/confirm-pair`), onDone()), `Noted, and ${bill.supplier_name} is told`)
        }
      >
        It was for this bill
      </button>
    </div>
  );
}

/** What the business says about a bill: paid outside Taskiem (its own
 * record, the supplier told), or a query (the supplier told why). */
function BillActions({ bill, onDone }: { bill: Bill; onDone: () => void }) {
  const [open, setOpen] = useState<"declare" | "query">();
  const [amount, setAmount] = useState("");
  const [how, setHow] = useState("transfer");
  const [reason, setReason] = useState("");
  const act = useAction();
  const close = () => (setOpen(undefined), act.clear());
  return (
    <section className="card" aria-labelledby="bill-more">
      <h2 id="bill-more">Something else</h2>
      {bill.declared_paid_kobo > 0 && <p className="hint">You said you paid {naira(bill.declared_paid_kobo)} outside Taskiem.</p>}
      <div className="row-actions">
        <button type="button" onClick={() => setOpen("declare")}>
          Paid outside Taskiem
        </button>
        {!bill.disputed && (
          <button type="button" onClick={() => setOpen("query")}>
            Query this bill
          </button>
        )}
      </div>
      {open === "declare" && (
        <Modal title="Paid outside Taskiem" onClose={close}>
          <p className="hint">Your own record, and {bill.supplier_name} is told. It counts as paid once they confirm they got it.</p>
          {bill.declared_paid_kobo > 0 && (
            <p className="hint" data-testid="declared-already">
              You already said you paid {naira(bill.declared_paid_kobo)}. This is added to it, and cannot be taken back.
            </p>
          )}
          <Field label="Amount (₦)">
            <input inputMode="decimal" value={amount} placeholder="25,000" onChange={(e) => setAmount(e.target.value)} />
          </Field>
          <Field label="How">
            <select value={how} onChange={(e) => setHow(e.target.value)}>
              <option value="transfer">By transfer</option>
              <option value="cash">In cash</option>
              <option value="other">Another way</option>
            </select>
          </Field>
          <ErrorBox error={act.error} />
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void act
                .run(async () => (await post(`${billPath(bill.id)}/declare`, { amount_kobo: toKobo(amount) ?? 0, how }), onDone()), "Recorded, and the supplier is told")
                .then((ok) => ok && close())
            }
          >
            Record it
          </button>
        </Modal>
      )}
      {open === "query" && (
        <Modal title="Query this bill" onClose={close}>
          <p className="hint">{bill.supplier_name} is told why. Until they settle it, the bill is not paid from Taskiem.</p>
          <Field label="What is wrong">
            <VoiceTextarea rows={3} maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />
          </Field>
          <ErrorBox error={act.error} />
          <button
            type="button"
            className="primary"
            disabled={act.busy || !reason.trim()}
            onClick={() => void act.run(async () => (await post(`${billPath(bill.id)}/query`, { reason: reason.trim() }), onDone()), "Query sent").then((ok) => ok && close())}
          >
            Send the query
          </button>
        </Modal>
      )}
    </section>
  );
}
