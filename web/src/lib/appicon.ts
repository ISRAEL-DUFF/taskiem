/** What a command, or a button of a home card, is drawn with: read from its
 * words, a speech bubble when none of them is known (as the phone's appIcon,
 * mobile/lib/chat/biz_apps.dart). */
const WORDS: [RegExp, string][] = [
  [/\b(balance|wallet|account)/, "bank"],
  [/\b(withdraw|take out|cash out)/, "money-out"],
  [/\b(repay|pay|top up)/, "card"],
  [/\b(save|saving|deposit|add money)/, "money-in"],
  [/\b(loan|borrow|credit)/, "money"],
  [/\b(ajo|esusu|cluster|group|team|member)/, "members"],
  [/\b(cancel)/, "close"],
  [/\b(where|near|branch)/, "pin"],
  [/\b(ride|bike|dispatch)/, "bike"],
  [/\b(parcel|waybill|track|deliver)/, "package"],
  [/\b(book|visit|appointment|class|time)/, "calendar"],
  [/\b(statement|receipt|history|bill)/, "invoices"],
  [/\b(result|school|lesson|fees?\b)/, "schools"],
  [/\b(cards?\b|plans?\b)/, "card"],
];

export const appIcon = (words: string): string => WORDS.find(([match]) => match.test(words.toLowerCase()))?.[1] ?? "chat";

/** How many things to do stand side by side under a home card: four, or as
 * many as the longest word has room for (four that do not fit are two and
 * two), and more than four go three to a row. */
export function actsAcross(labels: string[]): number {
  const most = labels.length > 4 ? 3 : labels.length;
  const words = labels.flatMap((l) => l.split(/\s+/));
  const longest = Math.max(0, ...words.map((w) => w.length));
  // Among four, a thin letter is half of one and a wide one half as much again.
  const widest = Math.max(0, ...words.map((w) => w.length - (w.match(/[iljtfr.]/g)?.length ?? 0) / 2 + (w.match(/[mwMW]/g)?.length ?? 0) / 2));
  if (longest > 20) return 1;
  return (most === 4 && widest > 9) || (most === 3 && longest > 12) ? 2 : most;
}
