import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { get, post } from "../api";
import { FEE_RATES_PATH, knownChannels, type FeeRate } from "../lib/money";
import { UNMATCHED_PATH, naira, type UnmatchedMoney } from "../lib/invoices";
import type { LabelsView } from "../lib/treat";
import type { TaskiemMessage } from "../lib/taskiemchat";
import {
  accountChoices,
  accountName,
  expenseSavePath,
  expenseWhen,
  labelChoices,
  lagosDay,
  onDay,
  saveBody,
  spendingBars,
  spendingLink,
  spendingSplit,
  type ExpenseCard,
  type SpendingChart,
} from "../lib/chatexpense";
import { ErrorBox, Field, Modal, useAction } from "../ui";

// The expense card (a spend said in the chat, checked before it is saved)
// and the spending card ("what did I spend this month?"), drawn as the
// chat's chart card is (ChatStaff.tsx ChartCard, kit.css .tk-chart).

/** A spend said in words: Change (label, paid from, when) comes before
 * Save; saved, the card has no buttons (a later fix is made on Money). */
export function ChatExpenseCard({
  id,
  card,
  may,
  onSaid,
}: {
  id: string;
  card: ExpenseCard;
  /** The person may record money (invoice.manage, as Money's add-entry form). */
  may: boolean;
  /** What the chat said once it was saved. */
  onSaid: (messages: TaskiemMessage[]) => void;
}) {
  const [now, setNow] = useState(card);
  const [changing, setChanging] = useState(false);
  const save = useAction();
  // The history read again (or a save on another device): the card as kept.
  useEffect(() => {
    if (card.state === "saved") setNow(card);
  }, [card]);
  const saved = now.state === "saved";
  return (
    <article className="tk-chart tk-expense" aria-label={`Expense ${naira(now.amount_kobo)}, ${saved ? "saved" : "not saved"}`} data-testid="expense-card">
      <span className="tk-expense-head">
        <span className="tk-kicker">Expense · check it</span>
        <span className={`tk-pill ${saved ? "lime" : "warn"}`} data-testid="expense-state">
          {saved ? "Saved" : "Not saved"}
        </span>
      </span>
      <b className="tk-chart-total">{naira(now.amount_kobo)}</b>
      <dl className="tk-expense-rows">
        <div>
          <dt>For</dt>
          <dd data-testid="expense-label">{now.label}</dd>
        </div>
        {now.vendor && (
          <div>
            <dt>At</dt>
            <dd>{now.vendor}</dd>
          </div>
        )}
        <div>
          <dt>Paid from</dt>
          <dd data-testid="expense-account">{accountName(now.channel)}</dd>
        </div>
        <div>
          <dt>When</dt>
          <dd>{expenseWhen(now.occurred_at)}</dd>
        </div>
      </dl>
      {!saved && may && (
        <>
          <ErrorBox error={save.error} />
          <div className="tk-alert-acts">
            <button type="button" className="tk-alert-soft" disabled={save.busy} onClick={() => setChanging(true)} data-testid="expense-change">
              Change
            </button>
            <button
              type="button"
              className="tk-alert-go"
              disabled={save.busy}
              data-testid="expense-save"
              onClick={() =>
                void save.run(async () => {
                  const out = await post<{ card: ExpenseCard; messages: TaskiemMessage[] }>(expenseSavePath(id), saveBody(card, now));
                  setNow(out.card);
                  onSaid(out.messages);
                }, false)
              }
            >
              {save.busy ? "Saving…" : "Save"}
            </button>
          </div>
        </>
      )}
      {changing && (
        <ChangeSheet
          card={now}
          onClose={() => setChanging(false)}
          onDone={(c) => {
            setNow(c);
            setChanging(false);
          }}
        />
      )}
    </article>
  );
}

/** Change the expense: its label (the business's, or the new one from the
 * words), the account it was paid from, and the day. */
function ChangeSheet({ card, onClose, onDone }: { card: ExpenseCard; onClose: () => void; onDone: (c: ExpenseCard) => void }) {
  const [f, setF] = useState(card);
  const [labels, setLabels] = useState<LabelsView>();
  const [known, setKnown] = useState<string[]>([]);
  useEffect(() => {
    let live = true;
    get<LabelsView>(`/v1/money/labels?${new URLSearchParams({ item: card.what })}`).then(
      (v) => live && setLabels(v),
      () => undefined,
    );
    // The accounts the Money page's add-entry form offers: those already used.
    Promise.all([
      get<{ fee_rates: FeeRate[] | null }>(FEE_RATES_PATH).catch(() => ({ fee_rates: [] })),
      get<{ payments: UnmatchedMoney[] | null }>(UNMATCHED_PATH).catch(() => ({ payments: [] })),
    ]).then(([r, w]) => {
      if (live)
        setKnown(
          knownChannels(
            (r.fee_rates ?? []).map((x) => x.channel),
            (w.payments ?? []).map((p) => p.channel),
          ),
        );
    }, () => undefined);
    return () => {
      live = false;
    };
  }, [card.what]);
  const choices = labelChoices(card, labels);
  const accounts = accountChoices(known, f.channel);
  const today = lagosDay(new Date());
  return (
    <Modal title="Change the expense" onClose={onClose}>
      <fieldset className="tk-expense-pick">
        <legend>Label</legend>
        <div className="tk-chips tk-expense-chips" role="group" aria-label="Label">
          {choices.map((l) => (
            <button
              key={l.name}
              type="button"
              aria-pressed={f.label.toLowerCase() === l.name.toLowerCase()}
              onClick={() => setF({ ...f, label: l.name, label_id: l.id })}
            >
              {l.isNew ? `${l.name} (new)` : l.name}
            </button>
          ))}
        </div>
      </fieldset>
      <fieldset className="tk-expense-pick">
        <legend>Paid from</legend>
        <div className="tk-chips tk-expense-chips" role="group" aria-label="Paid from">
          {accounts.map((a) => (
            <button key={a} type="button" aria-pressed={f.channel === a} onClick={() => setF({ ...f, channel: a })}>
              {accountName(a)}
            </button>
          ))}
        </div>
      </fieldset>
      <Field label="When">
        <input
          type="date"
          max={today}
          value={lagosDay(f.occurred_at)}
          onChange={(e) => e.target.value && setF({ ...f, occurred_at: onDay(card.occurred_at, e.target.value) })}
        />
      </Field>
      <div className="toolbar">
        <button type="button" className="primary" data-testid="expense-done" onClick={() => onDone(f)}>
          Done
        </button>
      </div>
    </Modal>
  );
}

/** "What did I spend this month?": the total, a bar for each of the
 * biggest labels (running costs lighter than what was bought), what it
 * bought, and Money's spending. */
export function ChatSpendingCard({ chart }: { chart: SpendingChart }) {
  const bars = spendingBars(chart.labels);
  return (
    <article className="tk-chart tk-spend" aria-label={`${chart.title}: ${naira(chart.total_kobo)}`} data-testid="spending-card">
      <span className="tk-kicker">{chart.title}</span>
      <b className="tk-chart-total">{naira(chart.total_kobo)}</b>
      {chart.labels.length > 0 && (
        <ul className="tk-spend-bars" aria-label={chart.labels.map((b) => `${b.name} ${naira(b.kobo)}`).join(", ")}>
          {chart.labels.map((b, i) => (
            <li key={b.name} className={b.other ? "other" : undefined}>
              <span className="tk-spend-name">{b.name}</span>
              <span className="tk-spend-track" aria-hidden="true">
                <span className="tk-spend-bar" style={{ width: `${Math.round((bars[i]?.width ?? 0) * 100)}%` }}>
                  <span className="bought" style={{ width: `${Math.round((bars[i]?.bought ?? 0) * 100)}%` }} />
                </span>
              </span>
              <b className="tk-spend-kobo">{naira(b.kobo)}</b>
            </li>
          ))}
        </ul>
      )}
      <span className="tk-spend-split">{spendingSplit(chart)}</span>
      <div className="tk-alert-acts">
        <Link className="tk-alert-soft" to={spendingLink(chart)} data-testid="spending-see">
          See it on Money
        </Link>
      </div>
    </article>
  );
}
