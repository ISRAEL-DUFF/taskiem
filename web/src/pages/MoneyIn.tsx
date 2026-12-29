// Money in that is not for an invoice (docs/spec/money-in-not-for-an-invoice.md
// §8, phase 2 on the web): the reasons picked on a sheet, What it was on a
// transaction's page with Undo, To send back with Sent back, and Money in
// by kind on Money's overview.

import { useId, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { del, get, post, postOnce } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { areaOn } from "../lib/areas";
import { channelWords, dateLabel, naira, otherMoney } from "../lib/invoices";
import { stockLine, type StockItem, type StockView } from "../lib/stock";
import {
  MAX_NOTE,
  MAX_WORDS,
  reasonsPath,
  canRecordSale,
  canUndo,
  explainPath,
  explainProblem,
  explainRequest,
  explanationState,
  explanationsShown,
  fixedReasons,
  incomeLine,
  keepSaleKey,
  kindLink,
  kindRows,
  length,
  moneySaleProblem,
  moneySaleRequest,
  newExplainForm,
  newMoneySale,
  newSaleKey,
  newSaleLine,
  newSentBack,
  otherReason,
  pickOther,
  pickReason,
  pickWords,
  quickChoices,
  refusedPlainly,
  saidBy,
  saleLine,
  saleLinesWords,
  salePath,
  sellable,
  sentBackPath,
  sentBackProblem,
  sentBackRequest,
  sentBackWords,
  share,
  undoExplanationPath,
  undoneBy,
  type ExplainForm,
  type InByKind,
  type MoneyExplanation,
  type MoneyReasons,
  type MoneySaleForm,
  type SentBackForm,
  REVIEW_SETTLEMENTS_PATH,
  countedTwiceHead,
  countedTwiceLine,
  type CountedTwice,
  type ToSendBack,
} from "../lib/moneyIn";
import { STOP_ASK, alwaysOffered, isOwner, stopRulePath } from "../lib/moneyRecognise";
import { shownReference } from "../lib/transactions";
import { ErrorBox, Field, Items, Modal, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";

/** Members by name, for those who may list them; others see "you" and "a member". */
export function useMemberNames(): { names: Map<string, string>; me?: string } {
  const { can, me } = useAuth();
  const members = useLoad(
    () => (can("member.manage") ? get<{ members: { user_id: string; name: string; email: string }[] }>("/v1/members").catch(() => ({ members: [] })) : Promise.resolve({ members: [] })),
    [],
  );
  const list = members.data?.members;
  const names = useMemo(() => new Map((list ?? []).map((m) => [m.user_id, m.name || m.email])), [list]);
  return { names, me: me?.user?.id };
}

/** The reasons and the business's own words (GET /v1/money/reasons). */
export function useReasons(entry?: string) {
  return useLoad(() => get<MoneyReasons>(reasonsPath(entry)), [entry]);
}

/** The reasons as one group of choices: the five, each with its line of
 * meaning; the business's own words, most used first; then Other… to type
 * new ones. `unknown` adds "I don't know yet" (a leak closed without a reason). */
export function ReasonPicker({
  reasons,
  form,
  onChange,
  legend = "What was this money?",
  unknown,
}: {
  reasons?: MoneyReasons;
  form: ExplainForm;
  onChange: (f: ExplainForm) => void;
  legend?: string;
  unknown?: { checked: boolean; onPick: () => void; label?: string; meaning?: string };
}) {
  const name = useId();
  const wordsId = useId();
  const five = fixedReasons(reasons?.reasons);
  const other = otherReason(reasons?.reasons);
  const quick = quickChoices(reasons?.words);
  const chosen = !unknown?.checked;
  return (
    <fieldset className="reason-pick" data-testid="reason-pick">
      <legend>{legend}</legend>
      {five.map((r) => (
        <label className="reason-choice" key={r.reason}>
          <input type="radio" name={name} checked={chosen && form.reason === r.reason} onChange={() => onChange(pickReason(form, r.reason))} />
          <span>
            <span className="reason-label">{r.label}</span>
            <span className="hint">{r.meaning}</span>
          </span>
        </label>
      ))}
      {quick.length > 0 && (
        <>
          <p className="reason-words-head" id={wordsId}>
            Your own words
          </p>
          <div className="reason-quick" role="group" aria-labelledby={wordsId} data-testid="quick-words">
            {quick.map((w) => (
              <label className="reason-chip" key={w}>
                <input type="radio" name={name} checked={chosen && form.reason === "other" && !form.typing && form.words === w} onChange={() => onChange(pickWords(form, w))} />
                <span>{w}</span>
              </label>
            ))}
          </div>
        </>
      )}
      <label className="reason-choice">
        <input type="radio" name={name} checked={chosen && form.reason === "other" && form.typing} onChange={() => onChange(pickOther(form))} />
        <span>
          <span className="reason-label">Other…</span>
          <span className="hint">{other.meaning}</span>
        </span>
      </label>
      {chosen && form.reason === "other" && form.typing && (
        <Field label="What it was, in your own words" hint={`${length(form.words)} of ${MAX_WORDS} characters, like Money back from a supplier`}>
          <input value={form.words} autoFocus onChange={(e) => onChange({ ...form, words: e.target.value })} />
        </Field>
      )}
      {unknown && (
        <label className="reason-choice">
          <input type="radio" name={name} checked={unknown.checked} onChange={unknown.onPick} />
          <span>
            <span className="reason-label">{unknown.label ?? "I don't know yet"}</span>
            <span className="hint">{unknown.meaning ?? "Close the leak; the money stays in To match"}</span>
          </span>
        </label>
      )}
    </fieldset>
  );
}

/** The payment a sheet is about. */
export interface ExplainTarget {
  entry_id: string;
  amount_kobo: number | null;
  left_kobo?: number | null;
  currency?: string;
  received_at?: string;
  /** The money's kind, and whether it names a payer, for Always. */
  kind?: string;
  hasPayer?: boolean;
}

/** The stock that can be sold from money in, where recording a sale is
 * offered (the Stock area on, table.edit): null while not offered. */
function useSaleStock(currency?: string) {
  const { can, me } = useAuth();
  const offered = areaOn(me?.areas, "stock") && can("table.edit") && !currency;
  const stock = useLoad(() => (offered ? get<StockView>("/v1/stock").catch(() => null) : Promise.resolve(null)), [offered]);
  const items = sellable(stock.data?.items);
  const ok = canRecordSale({ stockArea: offered, tableEdit: offered, keepsStock: !!stock.data?.keeps_stock, items: items.length, currency });
  return ok ? items : null;
}

/** Not for an invoice…: the sheet that says what money in was. Where
 * stock is kept, A sale with no invoice can record what was sold. */
export function ExplainSheet({ payment: p, onClose, onDone }: { payment: ExplainTarget; onClose: () => void; onDone: (x: MoneyExplanation) => void }) {
  const reasons = useReasons(p.entry_id);
  const left = p.left_kobo ?? p.amount_kobo ?? 0;
  // Money in another currency is explained whole: its amounts are not naira.
  const withAmount = !p.currency && left > 0;
  const [form, setForm] = useState<ExplainForm>(() => newExplainForm(left));
  const [tried, setTried] = useState(false);
  const stockItems = useSaleStock(p.currency);
  const [recording, setRecording] = useState(false);
  const [sale, setSale] = useState<MoneySaleForm>(newMoneySale);
  // The sale's Idempotency-Key: asked again with the same one only after no answer, a 429 or a 5xx.
  const [key, setKey] = useState(newSaleKey);
  const act = useAction();
  // A refusal is about what was asked then: another answer takes it away.
  const change = (f: ExplainForm) => (act.clear(), setForm(f));
  const { me, can } = useAuth();
  const [always, setAlways] = useState(false);
  const asSale = !!stockItems && form.reason === "sale" && recording && left > 0;
  const offerAlways = !asSale && alwaysOffered({ owner: isOwner(me?.roles), currency: p.currency, kind: p.kind, hasPayer: reasons.data?.payer ?? p.hasPayer });
  const problem = asSale ? (explainProblem(form, left, false) || moneySaleProblem(stockItems, sale, left, form.note)) : explainProblem(form, left, withAmount);
  const money = p.currency ? otherMoney(left, p.currency) : naira(left);
  return (
    <Modal title="Not for an invoice" onClose={onClose}>
      <form
        noValidate
        className="explain-sheet"
        data-testid="explain-sheet"
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act.run(async () => {
            if (asSale && stockItems) {
              try {
                const r = await refusedPlainly(postOnce<{ explanation?: MoneyExplanation }>(salePath(p.entry_id), key, moneySaleRequest(stockItems, sale, form.note)), "sale");
                if (r.explanation) onDone(r.explanation);
              } catch (err) {
                if (!keepSaleKey(err)) setKey(newSaleKey());
                throw err;
              }
              return;
            }
            const x = await refusedPlainly(post<MoneyExplanation>(explainPath(p.entry_id), explainRequest(form, left, withAmount, offerAlways && always)));
            onDone(x);
          }, false);
        }}
      >
        <p className="explain-what" data-testid="explain-what">
          <span className="sf-price">{money}</span>
          {p.received_at && <span className="hint"> · received {fmtTime(p.received_at)}</span>}
        </p>
        <p className="hint">Say what it was and it leaves To match. You can undo it on the transaction's page.</p>
        <ErrorBox error={reasons.error} />
        <ReasonPicker reasons={reasons.data} form={form} onChange={change} />
        {stockItems && form.reason === "sale" && left > 0 && (
          <label className="reason-choice record-sale" data-testid="record-sale">
            <input type="checkbox" checked={recording} onChange={(e) => setRecording(e.target.checked)} />
            <span>
              <span className="reason-label">Record what was sold</span>
              <span className="hint">Choose the items from your stock: the stock goes down. Undo brings it back.</span>
            </span>
          </label>
        )}
        {!can("table.edit") && areaOn(me?.areas, "stock") && form.reason === "sale" && !p.currency && (
          <p className="hint" data-testid="record-sale-why">
            Someone who may change your stock can also record what was sold, so the stock goes down.
          </p>
        )}
        {asSale && stockItems && <SaleLines items={stockItems} form={sale} onChange={setSale} left={left} />}
        <Field label="Note (optional)" hint={`Up to ${MAX_NOTE} characters, like Loan from Mama Bisi`}>
          <input value={form.note} onChange={(e) => change({ ...form, note: e.target.value })} />
        </Field>
        {withAmount && !asSale && (
          <Field label="Amount (₦)" hint={`All that is left is ${naira(left)}. Make it smaller to say what only part of it was.`}>
            <input inputMode="decimal" value={form.amount} onChange={(e) => change({ ...form, amount: e.target.value })} />
          </Field>
        )}
        {offerAlways && (
          <label className="reason-choice always-tick" data-testid="always-tick">
            <input type="checkbox" checked={always} onChange={(e) => setAlways(e.target.checked)} />
            <span>
              <span className="reason-label">Always treat money from this payer as this</span>
              <span className="hint">Taskiem marks their next money the same way on its own. Stop it any time in Money settings.</span>
            </span>
          </label>
        )}
        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            {asSale ? "Record the sale" : "Save"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Record what was sold: items from stock, how many, the price for one,
 * and how much of the money the sale was. */
function SaleLines({ items, form: f, onChange, left }: { items: StockItem[]; form: MoneySaleForm; onChange: (f: MoneySaleForm) => void; left: number }) {
  const setLine = (i: number, patch: Partial<MoneySaleForm["lines"][number]>) => onChange({ ...f, lines: f.lines.map((l, j) => (j === i ? { ...l, ...patch } : l)) });
  return (
    <div className="sale-lines" data-testid="sale-lines">
      {f.lines.map((l, i) => {
        const it = items.find((x) => x.id === l.item_id);
        return (
          <fieldset key={i} className="sale-line" data-testid="sale-line">
            <legend>{f.lines.length > 1 ? `Item ${i + 1}` : "What was sold"}</legend>
            <Field label="Item">
              <select value={l.item_id} onChange={(e) => setLine(i, { item_id: e.target.value })}>
                <option value="">Choose an item</option>
                {items.map((x) => (
                  <option key={x.id} value={x.id}>
                    {x.name} ({stockLine(x)})
                  </option>
                ))}
              </select>
            </Field>
            <div className="sale-line-nums">
              <Field label="How many">
                <input inputMode="numeric" value={l.quantity} onChange={(e) => setLine(i, { quantity: e.target.value })} />
              </Field>
              <Field label="Price for one (₦)" hint={it?.price_kobo !== undefined ? `Left empty: ${naira(it.price_kobo)}, its price` : it ? "No price kept" : undefined}>
                <input inputMode="decimal" value={l.price} placeholder={it?.price_kobo !== undefined ? String(it.price_kobo / 100) : ""} onChange={(e) => setLine(i, { price: e.target.value })} />
              </Field>
            </div>
            {f.lines.length > 1 && (
              <button type="button" className="small" onClick={() => onChange({ ...f, lines: f.lines.filter((_, j) => j !== i) })}>
                Take this item off<span className="sr-only"> {i + 1}</span>
              </button>
            )}
          </fieldset>
        );
      })}
      <p className="toolbar">
        <button type="button" className="small" onClick={() => onChange({ ...f, lines: [...f.lines, newSaleLine()] })}>
          Add another item
        </button>
      </p>
      <Field label="Amount of this money the sale was (₦)" hint={saleLinesWords(items, f, left)}>
        <input inputMode="decimal" value={f.amount} onChange={(e) => onChange({ ...f, amount: e.target.value })} />
      </Field>
    </div>
  );
}

/** What it was: each explanation of a transaction, who said it and when, with Undo. */
export function WhatItWas({ list, manage, onChange }: { list: MoneyExplanation[] | null | undefined; manage: boolean; onChange: (line: string) => void }) {
  const { names, me } = useMemberNames();
  const auth = useAuth();
  const act = useAction();
  // After Undo of a rule's mark, an owner is asked whether to stop the rule.
  const [asking, setAsking] = useState<MoneyExplanation | null>(null);
  const owner = isOwner(auth.me?.roles) && manage;
  const shown = explanationsShown(list);
  if (shown.length === 0) return null;
  return (
    <section className="card" aria-labelledby="tx-what-h" data-testid="tx-what">
      <h2 id="tx-what-h">What it was</h2>
      <Items label="What it was">
        {shown.map((x) => {
          const state = explanationState(x);
          return (
            <Row
              key={x.id}
              icon="tag"
              tone={state === "undone" ? "muted" : state === "to_send_back" ? "warn" : "ok"}
              title={state === "undone" ? <s>{x.what_it_was}</s> : x.what_it_was}
              side={<span className="item-figure">{naira(x.amount_kobo)}</span>}
              testid="tx-explanation"
              attrs={{ "data-state": state }}
              sub={
                <span className="sub">
                  {x.sale && (
                    <>
                      <span data-testid="tx-sale">{saleLine(x.sale)}</span>
                      <br />
                    </>
                  )}
                  {saidBy(x, names, me)} · {fmtTime(x.at)}
                  {x.how !== "person" && x.why && (
                    <>
                      <br />
                      <span data-testid="tx-why">{x.why}</span>
                    </>
                  )}
                  {x.paired_payout && (
                    <>
                      <br />
                      <span data-testid="tx-paired">
                        Paired with money sent to our own account: the two cancel out in your books.{" "}
                        <Link to={`/money/transactions/${encodeURIComponent(x.paired_payout)}`}>See the money sent</Link>
                      </span>
                    </>
                  )}
                  {state === "undone" && (
                    <>
                      <br />
                      {undoneBy(x, names, me)} · {fmtTime(x.undone_at)}
                    </>
                  )}
                  {manage && x.sale && canUndo(x) && (
                    <>
                      <br />
                      Undo undoes the sale too: the stock comes back.
                    </>
                  )}
                  {state === "to_send_back" && (
                    <>
                      <br />
                      To send back: listed on To match until it is sent back
                    </>
                  )}
                  {x.sent_back && (
                    <>
                      <br />
                      {sentBackWords(x.sent_back, names, me)} · {fmtTime(x.sent_back.at)}
                    </>
                  )}
                </span>
              }
            >
              {manage && canUndo(x) && (
                <button
                  type="button"
                  disabled={act.busy}
                  aria-label={`Undo: ${x.what_it_was}`}
                  onClick={() =>
                    void act.run(async () => {
                      await refusedPlainly(post(undoExplanationPath(x.id)), "undo");
                      if (owner && x.rule_id && x.rule_open) setAsking(x);
                      onChange(x.sale ? `Undone: ${naira(x.amount_kobo)} is back in To match, and the stock of sale ${x.sale.reference} comes back.` : `Undone: ${naira(x.amount_kobo)} is back in To match.`);
                    }, false)
                  }
                >
                  Undo
                </button>
              )}
            </Row>
          );
        })}
      </Items>
      {asking?.rule_id && (
        <div className="stop-rule" role="group" aria-labelledby="stop-rule-h" data-testid="stop-rule">
          <h3 id="stop-rule-h">{STOP_ASK}</h3>
          <p className="hint">
            Taskiem marked this as {asking.what_it_was} because you said to always treat money from this payer that way. Stop it, and their next money waits in To match for a person.
          </p>
          <div className="toolbar">
            <button
              type="button"
              className="primary"
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  await refusedPlainly(del(stopRulePath(asking.rule_id ?? "")));
                  setAsking(null);
                  onChange("Stopped. Taskiem no longer marks money from this payer on its own.");
                }, false)
              }
            >
              Stop it
            </button>
            <button type="button" disabled={act.busy} onClick={() => setAsking(null)}>
              Keep it
            </button>
          </div>
        </div>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

/** Sent back…: the payment out Taskiem found, or "sent from my bank" with a note. */
function SentBackSheet({ item: x, onClose, onDone }: { item: ToSendBack; onClose: () => void; onDone: () => void }) {
  const [form, setForm] = useState<SentBackForm>(() => newSentBack(x.offered_payout));
  const [tried, setTried] = useState(false);
  const act = useAction();
  const name = useId();
  const problem = sentBackProblem(form);
  return (
    <Modal title="Sent back" onClose={onClose}>
      <form
        noValidate
        data-testid="sent-back-sheet"
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act.run(async () => {
            await refusedPlainly(post(sentBackPath(x.id), sentBackRequest(form, x.offered_payout)), "send_back");
            onDone();
          }, false);
        }}
      >
        <p className="hint">
          {naira(x.amount_kobo)} came in {fmtTime(x.received_at)} by mistake. How was it sent back?
        </p>
        <fieldset className="reason-pick">
          <legend>How it was sent back</legend>
          {x.offered_payout && (
            <label className="reason-choice">
              <input type="radio" name={name} checked={form.how === "payout"} onChange={() => setForm({ ...form, how: "payout" })} />
              <span>
                <span className="reason-label">The money we sent out: {naira(x.amount_kobo)}</span>
                <span className="hint">
                  Taskiem found money of the same amount sent out after it came.{" "}
                  <Link to={`/money/transactions/${encodeURIComponent(x.offered_payout)}`}>See it</Link>
                </span>
              </span>
            </label>
          )}
          <label className="reason-choice">
            <input type="radio" name={name} checked={form.how === "bank"} onChange={() => setForm({ how: "bank", note: form.note || "Sent from my bank" })} />
            <span>
              <span className="reason-label">Sent from my bank</span>
              <span className="hint">Sent some other way; say how in the note</span>
            </span>
          </label>
        </fieldset>
        {form.how === "bank" && (
          <Field label="Note" hint={`Up to ${MAX_NOTE} characters`}>
            <input value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
          </Field>
        )}
        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            Save
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** To send back: money said not to be ours, until it is sent back. */
export function ToSendBackList({ list, manage, onDone }: { list: ToSendBack[] | null | undefined; manage: boolean; onDone: (line: string) => void }) {
  const { names, me } = useMemberNames();
  const [sending, setSending] = useState<ToSendBack | null>(null);
  const act = useAction();
  const items = list ?? [];
  if (items.length === 0) return null;
  return (
    <section className="card" aria-labelledby="to-send-back-h" id="to-send-back" data-testid="to-send-back">
      <h2 id="to-send-back-h">To send back</h2>
      <p className="hint">Money sent to the business by mistake. It is not a leak; press Sent back once it has gone back.</p>
      <Items label="To send back">
        {items.map((x) => {
          const ref = shownReference(x.reference);
          return (
            <Row
              key={x.id}
              icon="send"
              tone="warn"
              title={<Link to={`/money/transactions/${encodeURIComponent(x.entry_id)}`}>{naira(x.amount_kobo)}</Link>}
              side={<span className="item-figure">{dateLabel(x.received_at)}</span>}
              testid="send-back-row"
              sub={<span className="sub">{[channelWords(x.channel), ref, x.note, saidBy(x, names, me)].filter(Boolean).join(" · ")}</span>}
            >
              {manage && (
                <>
                  <button type="button" className="primary" onClick={() => setSending(x)} aria-label={`Sent back: ${naira(x.amount_kobo)}`}>
                    Sent back…
                  </button>
                  <button
                    type="button"
                    disabled={act.busy}
                    aria-label={`Undo: ${naira(x.amount_kobo)} not ours`}
                    onClick={() =>
                      void act.run(async () => {
                        await refusedPlainly(post(undoExplanationPath(x.id)), "undo");
                        onDone(`Undone: ${naira(x.amount_kobo)} is back in To match.`);
                      }, false)
                    }
                  >
                    Undo
                  </button>
                </>
              )}
            </Row>
          );
        })}
      </Items>
      <p className="hint">{naira(items.reduce((n, x) => n + x.amount_kobo, 0))} to send back in all.</p>
      <ErrorBox error={act.error} />
      {sending && (
        <SentBackSheet
          item={sending}
          onClose={() => setSending(null)}
          onDone={() => {
            onDone(`${naira(sending.amount_kobo)} marked as sent back.`);
            setSending(null);
          }}
        />
      )}
    </section>
  );
}

/** Money marked as other income that reads as payouts of sales already
 * counted: asked once, never changed on its own (docs/spec/
 * reconciliation-plan.md, R0). */
export function CountedTwiceCard({ twice, manage, onDone }: { twice: CountedTwice | undefined; manage: boolean; onDone: (line: string) => void }) {
  const act = useAction();
  if (!twice) return null;
  const answer = (payouts: boolean) =>
    void act.run(async () => {
      await refusedPlainly(post(REVIEW_SETTLEMENTS_PATH, { payouts }));
      onDone(payouts ? `${naira(twice.amount_kobo)} is no longer counted twice. Undo any of it on its transaction's page.` : `${naira(twice.amount_kobo)} stays as other income.`);
    }, false);
  return (
    <section className="card" aria-labelledby="counted-twice-h" data-testid="counted-twice">
      <h2 id="counted-twice-h">{countedTwiceHead(twice)}</h2>
      <p>{countedTwiceLine(twice)}</p>
      {manage && (
        <div className="actions">
          <button type="button" className="primary" disabled={act.busy} onClick={() => answer(true)}>
            Yes, count it once
          </button>
          <button type="button" disabled={act.busy} onClick={() => answer(false)}>
            No, it is other income
          </button>
        </div>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

/** Money in by kind (§8.3): the period's money in by what it was, each
 * opening Transactions filtered to it; Not explained yet opens To match. */
export function MoneyInByKind({ kinds, total, income, transactions, loading }: { kinds?: InByKind; total: number; income?: number; transactions: string; loading?: boolean }) {
  if (!kinds) return loading ? <Skeleton rows={2} label="Loading money in by kind…" /> : null;
  const rows = kindRows(kinds);
  return (
    <section className="money-panel by-kind" aria-labelledby="by-kind-h" data-testid="money-by-kind">
      <h2 id="by-kind-h">Money in by kind</h2>
      <dl className="by-kind-sum">
        <div>
          <dt>Money in</dt>
          <dd>{naira(total)}</dd>
        </div>
        {income !== undefined && (
          <div data-testid="by-kind-income">
            <dt>Income</dt>
            <dd>{naira(income)}</dd>
          </div>
        )}
      </dl>
      {income !== undefined && <p className="hint">{incomeLine(total, income)}</p>}
      {rows.map((r) => {
        const to = r.toMatch ? "/invoices/match" : r.filter ? kindLink(transactions, r.filter) : undefined;
        const body = (
          <>
            <span className="grow">
              <span className="item-top">
                <span className="title">{r.label}</span>
                <span className="item-figure">{naira(r.kobo)}</span>
              </span>
              <span className="sub">{r.sub}</span>
              <span className="kind-bar" aria-hidden="true">
                <span className={r.toMatch && r.kobo > 0 ? "warn" : undefined} style={{ width: `${share(r.kobo, total)}%` }} />
              </span>
            </span>
            {to && <Icon name="chevron" className="go" />}
          </>
        );
        return to ? (
          <Link key={r.key} className="list-row" to={to} data-testid="by-kind-row">
            {body}
          </Link>
        ) : (
          <div key={r.key} className="list-row" data-testid="by-kind-row">
            {body}
          </div>
        );
      })}
    </section>
  );
}
