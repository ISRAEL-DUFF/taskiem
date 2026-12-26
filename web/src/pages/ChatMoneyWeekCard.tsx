import { useState } from "react";
import { naira } from "../lib/invoices";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { weekRows, weekStatementName, weekStatementPath, weekWords, type MoneyWeekCard } from "../lib/moneyweek";
import { AccountantSheet } from "./MoneyAccountant";

// The weekly money card (api/chat_money_week.go): on Monday, last week's
// money in and out, invoices paid, fees, money not explained and leaks
// found, with the week's statement and Send to my accountant. Drawn as
// the chat's other money cards are (ChatExpenseCard.tsx, kit.css .tk-chart).

export function ChatMoneyWeekCard({
  card,
  may,
  onSaid,
}: {
  card: MoneyWeekCard;
  /** The person may read Money (invoice.read): the buttons are theirs. */
  may: boolean;
  /** What the chat said once the files were emailed (its diary line). */
  onSaid: (messages: TaskiemMessage[]) => void;
}) {
  const [sending, setSending] = useState(false);
  const week = weekWords(card.from, card.to);
  return (
    <article className="tk-chart tk-week" aria-label={`Money, ${week}: in ${naira(card.in_kobo)}, out ${naira(card.out_kobo)}`} data-testid="money-week-card">
      <span className="tk-kicker">Money · {week}</span>
      <div className="tk-week-tiles">
        <div>
          <span>In</span>
          <b className="in" data-testid="week-in">
            {naira(card.in_kobo)}
          </b>
        </div>
        <div>
          <span>Out</span>
          <b data-testid="week-out">{naira(card.out_kobo)}</b>
        </div>
      </div>
      <dl className="tk-expense-rows">
        {weekRows(card).map((r) => (
          <div key={r.label}>
            <dt>{r.label}</dt>
            <dd>{r.value}</dd>
          </div>
        ))}
      </dl>
      {may && (
        <div className="tk-alert-acts">
          <a className="tk-alert-soft" href={weekStatementPath(card)} download={weekStatementName(card)} data-testid="week-statement">
            Get the statement (PDF)
          </a>
          <button type="button" className="tk-alert-go" onClick={() => setSending(true)} data-testid="week-accountant">
            Send to my accountant
          </button>
        </div>
      )}
      {sending && (
        <AccountantSheet
          from={card.from}
          to={card.to}
          onClose={() => setSending(false)}
          onSent={(said) => {
            setSending(false);
            onSaid(said);
          }}
        />
      )}
    </article>
  );
}
