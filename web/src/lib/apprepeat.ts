import { appDay, appsAt } from "./bizapps";
import { lagosDay } from "./bookings";
import { naira } from "./invoices";

// Repeated payments (docs/spec/business-apps.md §14.5; the server's
// api/person_apps_repeat.go): what a person agreed to pay a business app
// again and again from their wallet, in words; and the terms a company
// offers, with their dates (engine/bizapps/repeat.go counts them the same).
// The phone app's biz_app_repeat.dart says the same.

/** One payment of it. */
export interface AppRepeat {
  id?: string;
  on: string;
  amount_kobo: number;
  for?: string;
  /** planned, told, paying, unpaid (tried again until try_until), skipped, paid, missed or cancelled. */
  state?: string;
  /** The last day it pays for. */
  covers?: string;
  try_until?: string;
  /** Why it was not paid: no_money, limit, no_wallet, not_receiving or not_possible. */
  why?: string;
  /** The person's own payment, for its receipt. */
  payment?: string;
  can_skip?: boolean;
  can_undo?: boolean;
}

/** A new price the company asks for. */
export interface AppPrice {
  amount_kobo: number;
  from: string;
  why?: string;
  agreed?: boolean;
  /** The last day of the price they have. */
  before: string;
  /** It is what they pay now (on the card that asked for it). */
  started?: boolean;
  /** The company took a higher price back: this is what they pay, as before. */
  kept?: boolean;
  /** It is not asked for any more. */
  over?: boolean;
}

export interface AppAgreement {
  id: string;
  handle: string;
  app: string;
  colour?: string;
  for: string;
  /** The company's registered name. */
  to: string;
  /** date: Taskiem starts each one. ask: the company does, and amount_kobo is the most of one. */
  by: string;
  amount_kobo: number;
  every: string;
  /** "Every month", "on the 15th". */
  often: string;
  on?: string;
  /** asked, held (the app is not open now), agreed, ended, declined, cancelled or expired. */
  state: string;
  /** The payment made as they agree; the one being dealt with; the one after. */
  first?: AppRepeat;
  now?: AppRepeat;
  next?: AppRepeat;
  last: string;
  waiting?: boolean;
  /** Asked, and its system confirms no payment now: they may agree, and the first payment may take longer. */
  slow?: boolean;
  agreed_at?: string;
  agreed_with?: string;
  paid_kobo?: number;
  paid_times?: number;
  /** The day of the last one that was paid. */
  last_paid?: string;
  ended_at?: string;
  ended_why?: string;
  price?: AppPrice;
  /** A business's: its owners alone agree, skip and stop (may_agree). */
  shop?: boolean;
  may_agree?: boolean;
  /** The latest first; on its own page only. */
  payments?: AppRepeat[];
}

/** What a card was sent for, and about which payment. */
export interface AppRepeatMoment {
  /** notice, unpaid, paid, missed, price or ended. */
  moment: string;
  payment?: AppRepeat;
  /** What was in their wallet when it was sent. */
  wallet_kobo?: number;
}

type Pair = { label: string; value: string };

export const low = (s: string) => s.slice(0, 1).toLowerCase() + s.slice(1);
const cap = (s: string) => s.slice(0, 1).toUpperCase() + s.slice(1);

export const asksEach = (g: Pick<AppAgreement, "by">) => g.by === "ask";
export const upTo = (g: Pick<AppAgreement, "by" | "amount_kobo">) => (asksEach(g) ? `Up to ${naira(g.amount_kobo)}` : naira(g.amount_kobo));
/** "Every month, on the 15th". */
export const howOften = (g: Pick<AppAgreement, "often" | "on">) => (g.on ? `${g.often}, ${g.on}` : g.often);
/** "15 December 2027". */
export const lastDay = (g: Pick<AppAgreement, "last">) => `${appDay(g.last)} ${g.last.slice(0, 4)}`;
/** The first payment is only for the days left before the day for all. */
const partFirst = (g: AppAgreement) => !asksEach(g) && !!g.first && g.first.amount_kobo !== g.amount_kobo;

/** What is big on the card, and under it. */
export function agreeFigure(g: AppAgreement): [string, string] {
  if (asksEach(g)) return [upTo(g), `${g.often}, until ${lastDay(g)}`];
  if (partFirst(g) && g.first) return [`${naira(g.first.amount_kobo)} today`, `Then ${naira(g.amount_kobo)} ${g.on ? `${g.on} of ${low(g.often)}` : low(g.often)}`];
  return [naira(g.amount_kobo), howOften(g)];
}

/** Said before the yes. */
export function agreeFacts(g: AppAgreement, today: string): Pair[] {
  const out: Pair[] = [];
  const f = g.first;
  if (f && partFirst(g)) {
    const to = f.covers ?? today;
    out.push({ label: "Today pays for", value: to === today ? appDay(today) : `${today.slice(0, 7) === to.slice(0, 7) ? Number(today.slice(8)) : appDay(today)} to ${appDay(to)}` });
  } else if (f) out.push({ label: "First payment", value: asksEach(g) ? `${naira(f.amount_kobo)} today` : "Today" });
  if (asksEach(g)) out.push({ label: "After that", value: `What ${g.app} asks for` });
  if (g.next) out.push({ label: "Next", value: partFirst(g) || g.next.amount_kobo !== g.amount_kobo ? `${naira(g.next.amount_kobo)} on ${appDay(g.next.on)}` : appDay(g.next.on) });
  if (!asksEach(g)) out.push({ label: "Last", value: lastDay(g) });
  out.push({ label: "From", value: g.shop ? "Business wallet" : "Taskiem wallet" });
  return out;
}

export const agreePromise = (g: AppAgreement) =>
  asksEach(g) ? `${g.app} asks for each payment. We refuse more than ${naira(g.amount_kobo)}, or a second one in a ${g.every}.` : `We tell ${g.shop ? "the owners" : "you"} a day before each one. ${g.shop ? "An owner" : "You"} can skip one, or stop at any time.`;

/** What the PIN's sheet says: how much, and until when. */
export function agreeSheet(g: AppAgreement): { title: string; pairs: Pair[] } {
  const p = g.price;
  const until = { label: "Until", value: lastDay(g) };
  if (p) {
    const n = naira(p.amount_kobo);
    return { title: `Agree to ${n} a ${g.every}`, pairs: [{ label: "Now", value: naira(g.amount_kobo) }, { label: `From ${appDay(p.from)}`, value: `${n} a ${g.every}` }, until] };
  }
  return {
    title: asksEach(g) ? `Agree to pay ${g.app} when it asks` : `Agree to pay ${g.app} every ${g.every}`,
    pairs: [
      ...(g.first ? [{ label: "Today", value: naira(g.first.amount_kobo) }] : []),
      asksEach(g) ? { label: "Then", value: `${upTo(g)}, ${low(g.often)}` } : { label: `Then, ${g.on || low(g.often)}`, value: `${naira(g.amount_kobo)} a ${g.every}` },
      until,
    ],
  };
}

/** Why it ended. */
export const endedWords = (g: Pick<AppAgreement, "app" | "ended_why" | "shop">) =>
  ({ stopped: g.shop ? "An owner stopped it" : "You stopped it", removed: g.shop ? `${g.app} was removed` : `You removed ${g.app}`, new_price: g.shop ? "No owner agreed to the new price" : "You did not agree to the new price", company: `${g.app} ended it`, closed: `${g.app} closed its app` })[g.ended_why ?? ""] ?? "It came to its end";

/** Why one was not made, in a sentence. */
export function repeatReason(d: Pick<AppRepeat, "why">, app: string, wallet?: number, shop = false): string {
  switch (d.why) {
    case "no_money":
      return wallet === undefined ? `There was too little in ${shop ? "the business" : "your"} wallet.` : `${shop ? "The business" : "Your"} wallet has ${naira(wallet)}.`;
    case "limit":
      return shop ? "It is over a daily limit." : "It is over a daily limit of yours.";
    case "no_wallet":
      return `${shop ? "The business" : "Your"} wallet cannot pay now.`;
    case "not_receiving":
      return `${app} can’t confirm payments right now.`;
  }
  return "It could not be made.";
}

/** "today", "tomorrow" or "on 15 February". */
export function soon(day: string, today: string): string {
  const d = (Date.parse(day) - Date.parse(today)) / 86_400_000;
  return d === 0 ? "today" : d === 1 ? "tomorrow" : `on ${appDay(day)}`;
}

/** How a payment stands, in the list of them. */
export function repeatStands(d: AppRepeat, app: string, shop = false): string {
  switch (d.state) {
    case "paid":
      return "Paid";
    case "paying":
      return "On its way";
    case "skipped":
      return shop ? "Skipped" : "You skipped it";
    case "missed":
      return `Not paid: ${low(repeatReason(d, app, undefined, shop))}`;
    case "unpaid":
      return `Not paid yet: ${low(repeatReason(d, app, undefined, shop))}${d.try_until ? ` We try until ${appDay(d.try_until)}.` : ""}`;
    case "cancelled":
      return "Not taken";
  }
  return "To come";
}

/** The new price is higher, and waits for their yes. */
export const priceWaits = (g: AppAgreement) => g.state === "agreed" && !!g.price && !g.price.over && g.price.agreed === undefined && g.price.amount_kobo > g.amount_kobo;

/** The next one that will be paid: one skipped is not. */
const comingOf = (g: AppAgreement) => (g.now && g.now.state !== "skipped" ? g.now : g.next);

/** Under an agreement in the list: what it needs, or how it goes. */
export const agreementNeeds = (g: AppAgreement) =>
  g.state === "ended" ? "" : g.waiting ? "Waiting: slow to confirm" : g.now?.state === "unpaid" ? "Not paid yet: we are trying again" : priceWaits(g) ? "New price: needs your answer" : "";
export function agreementLine(g: AppAgreement, today: string): string {
  if (g.state === "ended") return `${endedWords(g)}${g.ended_at ? ` on ${appDay(lagosDay(g.ended_at))}` : ""}`;
  const on = comingOf(g)?.on;
  return [g.often, on && soon(on, today).replace(/^on /, "")].filter(Boolean).join(" · ");
}

/** What stands at the top of its page. */
export function agreementFacts(g: AppAgreement, today: string): Pair[] {
  const next = comingOf(g);
  const s = next && soon(next.on, today);
  return [
    ...(g.state === "agreed" && next && s ? [{ label: "Next", value: s.startsWith("on ") ? appDay(next.on) : `${cap(s)}, ${appDay(next.on)}` }] : []),
    { label: asksEach(g) ? "Until" : "Last", value: lastDay(g) },
    ...(g.agreed_at ? [{ label: "Agreed", value: `${appDay(lagosDay(g.agreed_at))}, with ${g.shop ? "a" : "your"} ${!g.agreed_with || g.agreed_with === "pin" ? "PIN" : g.agreed_with}` }] : []),
    { label: "Paid so far", value: naira(g.paid_kobo ?? 0) },
    ...(g.state === "ended" && g.ended_at ? [{ label: "Ended", value: appDay(lagosDay(g.ended_at)) }] : []),
  ];
}

export const agreementPath = (id: string, ...rest: string[]) => appsAt("app-agreements", id, ...rest);
export const agreementPayPath = (id: string, way: "skip" | "unskip") => appsAt("app-agreement-payments", id, way);

// --- the terms a company offers, and their dates ---

/** What a company's repeated payment is (the document's plans). */
export interface AppPlan {
  name: string;
  for?: string;
  by?: string;
  amount_kobo?: number;
  every?: string;
  months?: number;
  /** The day for everyone: of the month, or of the week, 1 a Monday. None is the day each joined. */
  day?: number;
  /** full or days_left. */
  first?: string;
  first_kobo?: number;
}

const DAY = 86_400_000;
const day0 = (s: string) => new Date(`${s}T00:00:00Z`);
const iso = (d: Date) => d.toISOString().slice(0, 10);
const plus = (d: Date, n: number) => new Date(d.getTime() + n * DAY);
/** A day of the month n months after m's, the last one of a month with no such day. */
function monthDay(m: Date, n: number, day: number): Date {
  const y = m.getUTCFullYear(), at = m.getUTCMonth() + n;
  return new Date(Date.UTC(y, at, Math.min(day, new Date(Date.UTC(y, at + 1, 0)).getUTCDate())));
}
const weekday = (d: Date) => ((d.getUTCDay() + 6) % 7) + 1;
export const WEEKDAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];

/** The day of the nth payment of who joined on a day. */
function planAt(p: AppPlan, joined: Date, n: number): Date {
  if (n <= 0) return joined;
  if (p.every === "week") return plus(p.day ? plus(joined, -((weekday(joined) - p.day + 7) % 7)) : joined, 7 * n);
  const step = p.every === "term" ? 3 : 1;
  if (!p.day) return monthDay(joined, step * n, joined.getUTCDate());
  return monthDay(joined, (monthDay(joined, 0, p.day) > joined ? -1 : 0) + step * n, p.day);
}

/** Every day it is paid on, for who joins on a day. */
export function planDates(p: AppPlan, joined: string): string[] {
  const from = day0(joined), months = p.months ?? 12;
  let n = p.every === "term" ? Math.floor((months + 2) / 3) : months;
  if (p.every === "week") {
    const end = monthDay(from, months, from.getUTCDate());
    for (n = 1; planAt(p, from, n) < end; ) n++;
  }
  return Array.from({ length: Math.max(n, 1) }, (_, i) => iso(planAt(p, from, i)));
}

/** The last day the nth payment pays for. */
export const planCovers = (p: AppPlan, joined: string, n: number) => iso(plus(planAt(p, day0(joined), n + 1), -1));

/** What is paid as they agree, 0 when nothing is. */
export function planFirst(p: AppPlan, joined: string): number {
  const amount = p.amount_kobo ?? 0;
  if (p.first_kobo) return p.first_kobo;
  if (p.by === "ask") return 0;
  if (p.first !== "days_left" || !p.day) return amount;
  const from = day0(joined), next = planAt(p, from, 1);
  const before = p.every === "week" ? plus(next, -7) : monthDay(next, p.every === "term" ? -3 : -1, p.day);
  const left = Math.floor((next.getTime() - from.getTime()) / DAY), all = Math.floor((next.getTime() - before.getTime()) / DAY);
  if (left >= all) return amount;
  const part = Math.floor((amount * left) / all);
  return part >= 100_000 ? Math.floor(part / 10_000) * 10_000 : Math.max(Math.floor(part / 100) * 100, 100);
}

export function ordinal(n: number): string {
  const teen = n % 100 >= 11 && n % 100 <= 13;
  return `${n}${(!teen && { 1: "st", 2: "nd", 3: "rd" }[n % 10]) || "th"}`;
}

/** How often, and on which day, in words. */
export function planWords(p: AppPlan, joined: string): { often: string; on?: string } {
  const d = day0(joined);
  if (p.by === "ask") return { often: `Once a ${p.every}` };
  if (p.every === "week") return { often: `Every ${WEEKDAYS[(p.day || weekday(d)) - 1]}` };
  return { often: `Every ${p.every}`, on: `on the ${ordinal(p.day || d.getUTCDate())}` };
}

/** The last day the company may ask for: of its last payment's own month,
 * never past the months agreed to. */
function askEnds(p: AppPlan, joined: string, payments: number): string {
  const last = planCovers(p, joined, payments - 1);
  const end = iso(plus(monthDay(day0(joined), p.months ?? 12, day0(joined).getUTCDate()), -1));
  return end < last ? end : last;
}

/** What someone who joins on a day is asked to agree to. */
export function planAgreement(p: AppPlan, app: { handle: string; name: string; colour?: string }, joined: string): AppAgreement {
  const dates = planDates(p, joined);
  const first = planFirst(p, joined), amount = p.amount_kobo ?? 0;
  return {
    id: "",
    handle: app.handle,
    app: app.name,
    colour: app.colour,
    for: p.for ?? "",
    to: app.name,
    by: p.by ?? "date",
    amount_kobo: amount,
    every: p.every ?? "month",
    ...planWords(p, joined),
    state: "asked",
    first: first > 0 ? { on: joined, amount_kobo: first, covers: planCovers(p, joined, 0) } : undefined,
    next: p.by !== "ask" && dates[1] ? { on: dates[1], amount_kobo: amount } : undefined,
    last: p.by === "ask" ? askEnds(p, joined, dates.length) : (dates.at(-1) ?? joined),
  };
}

/** How often a plan is paid, for its row: "₦15,000 every month, on the 1st". */
export function planLine(p: AppPlan): string {
  const a = naira(p.amount_kobo ?? 0);
  if (p.by === "ask") return `Up to ${a} once a ${p.every}, when your system asks`;
  if (!p.day) return `${a} every ${p.every}, from the day they join`;
  return p.every === "week" ? `${a} every ${WEEKDAYS[p.day - 1]}` : `${a} every ${p.every}, on the ${ordinal(p.day)}`;
}

/** One payment, as the company reads it. */
export interface BizRepeat {
  ref: string;
  on: string;
  amount_kobo: number;
  status: string;
  why?: string;
  /** How many times it was tried, when more than once. */
  tries?: number;
}

/** An agreement, as the company reads it (GET /v1/app/agreements). */
export interface BizAgreement {
  agreement: string;
  ref: string;
  plan?: string;
  customer: string;
  /** Where they let the company see it. */
  name?: string;
  phone?: string;
  /** Who pays is a business, and the name is its own. */
  business?: boolean;
  for: string;
  by: string;
  amount_kobo: number;
  every: string;
  status: string;
  agreed_at: string;
  last: string;
  ended_at?: string;
  ended_why?: string;
  price?: AppPrice;
  /** When they were told of the new price. */
  price_asked_at?: string;
  paid_kobo: number;
  paid_times: number;
  next?: BizRepeat;
  /** The last payment that is over. */
  before?: BizRepeat;
  payments?: BizRepeat[];
  untold?: { what: string; why?: string };
}

/** A new price of a plan, and what people answered. */
export interface BizPlanPrice {
  amount_kobo: number;
  was_kobo: number;
  from: string;
  why?: string;
  lower?: boolean;
  agreed: number;
  waiting: number;
  no: number;
}

/** A plan that people pay now. */
export interface BizPlan {
  plan: string;
  for: string;
  paying: number;
  /** What each pays; none when they do not all pay the same. */
  amount_kobo?: number;
  every: string;
  by: string;
  price?: BizPlanPrice;
}

export interface BizRepeats {
  agreements: BizAgreement[];
  more: boolean;
  active: number;
  unpaid?: number;
  ended?: number;
  plans?: BizPlan[];
}

/** "46 people", "1 person". */
export const peopleCount = (n: number) => (n === 1 ? "1 person" : `${n.toLocaleString("en-NG")} people`);

/** The company's own number for it; none when Taskiem made one, for a company with no system. */
export const ownRef = (g: Pick<BizAgreement, "ref">) => (/^app-[0-9a-f]{12}$/.test(g.ref) ? "" : g.ref);

/** Who pays: their name, or the company's number for them. */
export const whoPays = (g: Pick<BizAgreement, "ref" | "name">) => g.name || `Customer ${ownRef(g) || g.ref.slice(-4)}`;

/** How a button speaks of them: "Tolu", a business by its whole name, or nothing. */
export const shortWho = (g: Pick<BizAgreement, "name" | "business">) => (g.business ? (g.name ?? "") : (g.name?.trim().split(/\s+/)[0] ?? ""));

/** What one pays: "₦15,000 a month", "Up to ₦20,000". */
export const bizPays = (g: Pick<BizAgreement, "by" | "amount_kobo" | "every">) => (g.by === "ask" ? `Up to ${naira(g.amount_kobo)}` : `${naira(g.amount_kobo)} a ${g.every}`);

const notPaid = (why?: string) => `Not paid${why === "no_money" ? ": too little in the wallet" : ""}`;

/** How one stands, for the company; bad when its last payment was not made. */
export function bizStands(g: BizAgreement): { words: string; bad?: boolean } {
  if (g.status === "ended") {
    const why = { stopped: "They stopped it", removed: "They removed your app", new_price: "They did not agree to the new price", company: "You ended it", closed: "Your app closed" }[g.ended_why ?? ""] ?? "It came to its end";
    return { words: `${why}${g.ended_at ? ` on ${appDay(lagosDay(g.ended_at))}` : ""}` };
  }
  const n = g.next, b = g.before;
  if (n?.status === "unpaid") return { words: notPaid(n.why), bad: true };
  if (n?.status === "skipped") return { words: `Skipped ${appDay(n.on)}` };
  if (n?.status === "paying") return { words: "A payment is on its way" };
  if (b?.status === "missed" && n?.status !== "told") return { words: notPaid(b.why), bad: true };
  return { words: n ? `Next on ${appDay(n.on)}` : g.by === "ask" ? "Your system asks for the next" : `Until ${appDay(g.last)}` };
}

const TIMES = ["", "", "second", "third", "fourth", "fifth"];

/** One payment in the company's list of them: how it went, and what else to say. */
export function bizPaymentWords(d: BizRepeat, who: string): { word: string; tone?: "ok" | "warn"; rest?: string } {
  switch (d.status) {
    case "paid":
      return { word: "Paid", tone: "ok", rest: d.tries ? `on the ${TIMES[d.tries] ?? `${d.tries}th`} try` : undefined };
    case "skipped":
      return { word: `Skipped by ${who || "them"}` };
    case "unpaid":
      return { word: notPaid(d.why), tone: "warn", rest: "we try again" };
    case "missed":
      return { word: notPaid(d.why), tone: "warn" };
    case "paying":
      return { word: "On its way" };
    case "cancelled":
      return { word: "Not taken" };
  }
  return { word: "To come" };
}

/** The first day a new price may start: a week from today. */
export const PRICE_NOTICE = 7;
export const firstPriceDay = (today: string) => {
  const d = new Date(`${today}T12:00:00Z`);
  d.setUTCDate(d.getUTCDate() + PRICE_NOTICE);
  return d.toISOString().slice(0, 10);
};
export const dayBefore = (day: string) => {
  const d = new Date(`${day}T12:00:00Z`);
  d.setUTCDate(d.getUTCDate() - 1);
  return d.toISOString().slice(0, 10);
};

/** A Nigerian number as it is dialled at home: "0803 412 7788"; another country's as given. */
export const homePhone = (phone: string) => phone.replace(/^\+234(\d{3})(\d{3})(\d{4})$/, "0$1 $2 $3");

/** Where each of the company's screens is. */
export const repeatAt = (view?: "price" | "answers" | "pays", of = "") => `/app?tab=plans${view ? `&${view}=${encodeURIComponent(of)}` : ""}`;
