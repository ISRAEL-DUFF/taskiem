// Voice on the web (docs/spec/voice.md, §25 the listening buddy): what one
// is called, what became of it, notes and what they are about, and the
// words for Taskiem's questions. The phone has
// the same words (mobile/lib/voice/voice_list.dart, voice_command.dart).

import { naira } from "./invoices";
import type { CustomerVoiceSettings } from "./customervoice";
import type { VoiceDelivery } from "./ridervoice";

export interface VoiceCommand {
  id: string;
  said_at: string;
  state: string;
  words: string;
  line: string;
  reason: string;
  where: string;
  seconds: number;
  by: { id: string; name: string };
  can_undo?: boolean;
  /** This person may answer, send, keep, change or undo it (D11): their
   * own, or anyone's for who manages the business. */
  can_sort?: boolean;
  has_recording: boolean;
  twice: boolean;
  twice_seen: boolean;
  made_kind?: string;
  made_id?: string;
  action?: string;
  /** A note's day ("Friday"), YYYY-MM-DD. */
  about_on?: string;
  /** What a note is about. */
  links?: VoiceLink[];
  /** What Taskiem asks, when it waits (§25.3): what the question wants,
   * its sentence, and the likely answers as taps. */
  /** What was said went on in the person's chat with Taskiem (VC0). */
  continued?: "web" | "whatsapp" | "telegram";
  ask?: "amount" | "customer" | "confirm" | "again" | "words" | "delivery" | "cash" | "which" | "pick" | "chat" | "follow" | "name";
  question?: string;
  choices?: { label: string; value: string }[];
  /** A payment said: how much it is. */
  amount_kobo?: number;
  /** What a payment said still needs, while it is unsorted (§39). */
  pay_ask?: PayAsk;
  /** How the payment it made stands now (§38). */
  payment?: { status: string; amount_kobo: number; expires_at?: string; ran_out: boolean };
  /** The notes an answer came from ("what did Ada say about paying?"). */
  from_notes?: string[];
  /** The note this was made from (Make it into something). */
  from_note?: string;
  /** Several things said in one recording (§27): this is the part'th of
   * parts; a later part names the recording's own command. */
  part?: number;
  parts?: number;
  part_of?: string;
  /** On each thing of a recording with several (parts > 1): the whole
   * recording's words as heard (A5). */
  all_words?: string;
  /** A question's answer (§27): its figure, its lines and its page. */
  answer?: VoiceAnswer;
  /** A school reminder held for Send (§29). */
  reminder?: VoiceReminder;
  /** A rider's step said by voice (V6, §33): which delivery, the step and
   * who was told. There is no Undo: Wrong one? tells the business. */
  delivery?: VoiceDelivery;
  /** Wrong one? may still be sent (POST …/wrong). */
  wrong?: boolean;
  /** Delivered waits for the photo (state needs_photo): the delivery. */
  delivery_ref?: string;
}

/** The one thing a payment or a purchase said still needs; everything else
 * said is kept (§39). */
export interface PayAsk {
  need: "amount" | "bank" | "number";
  /** Why the number is asked: not 10 digits, its check digit does not fit
   * the bank, or the bank has no such account. */
  why?: "digits" | "bank" | "none";
  category?: string;
  amount_kobo?: number;
  number?: string;
  bank?: string;
  network?: string;
  /** Why the last answer could not be prepared, in words. */
  problem?: string;
}

export interface VoiceAnswer {
  figure?: string;
  lines?: string[];
  see?:
    | "money"
    | "stock"
    | "orders"
    | "owing"
    | "bookings"
    | "riders"
    | "bills"
    | "invoices"
    | "school_students"
    | "school_debtors"
    | "school_student"
    | "school_clearance"
    | "school_payments"
    | "school_results"
    | "delivery"
    | "page";
  /** What the page opens on (V4, §29): "class=<id>", "id=<student>",
   * "tab=to_check", "class=<id>&term=<id>". */
  see_query?: string;
}

/** A school reminder held for Send (§29, drawing 4): to whom, the
 * children and what they owe, and the message as it will go. */
export interface VoiceReminder {
  /** "the Okafors", "Tolu Adeyemi", "JSS 2A". */
  to: string;
  /** Who it goes to, and how ("WhatsApp"). */
  guardian?: { name: string; via?: string };
  /** The children it is about. */
  students?: { name: string; class?: string }[];
  owed_kobo?: number;
  /** How many families it goes to; the guardian and message are the
   * first's when several. */
  families?: number;
  message?: string;
}

/** Where a page says it is, for what is said on it: a rider's delivery is
 * "delivery TK-Q7R8" (V6), which its path does not carry. */
let place: { path: string; where: string } | null = null;

/** Set by a page while it shows (null when it goes). */
export function setVoicePlace(p: { path: string; where: string } | null) {
  place = p;
}

/** Where a recording was said, as the server reads it: "school" on the
 * school's pages (§29), the page otherwise. */
export const voiceWhere = (path: string) =>
  place && place.path === path
    ? place.where
    : path === "/schools" || path.startsWith("/schools/")
      ? "school"
      : path === "/trade-orders"
        ? "deliveries"
        : `web ${path}`;


/** A held reminder of a school's, said by voice. */
export const isSchoolReminder = (c: Pick<VoiceCommand, "action" | "reminder">) =>
  !!c.reminder || /^schools?[._]remind/.test(c.action ?? "");

/** The names sent with each recording (D16, §27). */
export interface VoiceNames {
  products: string[];
  products_count: number;
  people: string[];
  people_count: number;
  /** A school's words (§29, drawing 11): assessments, classes, subjects
   * and fee names, at most 60; students' and families' names never. */
  school_words?: string[];
  students_never_sent?: boolean;
  /** A rider business's words (V6, drawing 9): the businesses it
   * delivers for, the references and areas it holds, the step words;
   * customers' names never. */
  rider_words?: string[];
  customers_never_sent?: boolean;
}

/** The command a recording is kept on: the first of its things. */
export const voiceFirstOf = (c: Pick<VoiceCommand, "id" | "part_of">) =>
  c.part_of ?? c.id;

/** "2 of 3", for one of several things said at once; "" for one. */
export const voicePartWords = (c: Pick<VoiceCommand, "part" | "parts">) =>
  (c.parts ?? 1) > 1 ? `${c.part ?? 1} of ${c.parts}` : "";

/** The page an answer is from, opened on what it is about. A class's
 * results opened by the head's words carry them (said=), so the page
 * says "You said “…”" (V4, drawing 10). */
export function voiceSeePath(see: VoiceAnswer["see"], query = "", said = ""): string {
  const q = new URLSearchParams(query);
  switch (see) {
    case "school_debtors": {
      // class= is a class arm's id; level= a level's name, every arm of it.
      const cls = q.get("class");
      if (cls) return `/schools/debtors?class=${encodeURIComponent(cls)}`;
      const level = q.get("level");
      return level ? `/schools/debtors?level=${encodeURIComponent(level)}` : "/schools/debtors";
    }
    case "school_students":
    case "school_clearance": {
      const page = see === "school_students" ? "/schools" : "/schools/clearance";
      const cls = q.get("class");
      return cls ? `${page}?class=${encodeURIComponent(cls)}` : page;
    }
    case "school_student": {
      const id = q.get("id");
      return id ? `/schools/students/${encodeURIComponent(id)}` : "/schools";
    }
    case "school_payments":
      return "/schools/payments";
    case "school_results": {
      const cls = q.get("class");
      const term = q.get("term");
      if (cls && term) return `/schools/results/${encodeURIComponent(term)}/${encodeURIComponent(cls)}${said.trim() ? `?said=${encodeURIComponent(said.trim())}` : ""}`;
      const tab = q.get("tab");
      return tab ? `/schools/results?tab=${encodeURIComponent(tab)}` : "/schools/results";
    }
    case "delivery": {
      const ref = q.get("ref");
      return ref ? `/trade-orders?ref=${encodeURIComponent(ref)}` : "/trade-orders";
    }
    case "page": {
      // A page asked for by name (VT7): one of this app's, nowhere else.
      const path = q.get("path") ?? "";
      return /^\/(?![/\\])/.test(path) ? path : "/home";
    }
    case "money":
      return "/money";
    case "invoices":
    case "owing":
      return "/invoices";
    case "stock":
      return "/storefront/stock";
    case "orders":
      return "/storefront/orders";
    case "bookings":
      return "/storefront/bookings";
    case "riders":
      return "/storefront/riders";
    case "bills":
      return "/bills";
  }
  return "/home";
}

/** The button to that page, in words. */
export function voiceSeeWords(see: VoiceAnswer["see"], query = ""): string {
  switch (see) {
    case "school_debtors":
      return "See them in Debtors";
    case "school_students":
      return "See the students";
    case "school_clearance":
      return "See Clearance";
    case "school_student":
      return "See the student";
    case "school_payments":
      return "See the payments";
    case "school_results":
      return new URLSearchParams(query).get("class") ? "Check the class" : "Check the results";
    case "delivery":
      return new URLSearchParams(query).get("ref") ? "See the delivery" : "See your deliveries";
    case "page": {
      const name = new URLSearchParams(query).get("name");
      return name ? `Open ${name}` : "Open it";
    }
    case "money":
      return "See your money";
    case "invoices":
      return "See your invoices";
    case "owing":
      return "See your debtors";
    case "stock":
      return "See your stock";
    case "orders":
      return "See your orders";
    case "bookings":
      return "See your bookings";
    case "riders":
      return "See your riders";
    case "bills":
      return "See your bills";
  }
  return "See it";
}

export interface VoiceLink {
  kind: "customer" | "product" | "supplier" | "staff";
  id: string;
  name: string;
}

export interface VoiceList {
  commands: VoiceCommand[];
  to_sort: number;
  to_sort_by?: Partial<
    Record<"held" | "to_run" | "ready_to_pay" | "unsorted" | "waiting" | "twice", number>
  >;
  sales_by_voice_today?: number;
}

export interface VoiceSettings {
  on: boolean;
  at_once: boolean;
  keep_days: number;
  big_figure_kobo: number | null;
  big_figure_learnt_kobo: number;
  /** One line after closing when Taskiem has a question (§25.5). */
  remind_evening: boolean;
  /** Bring notes back on their day (§25.2): on by default. */
  bring_back?: boolean;
  /** A speech service is set up here: without one, no microphone (A4). */
  available?: boolean;
  /** This person may open Settings › Voice › Hearing › Languages. */
  can_languages?: boolean;
  /** The month's use: only for those who manage the business. */
  month?: VoiceMonth;
  /** Customers' voice notes (§35, V7): their own questions answered at
   * once, and the keeping time their notes are kept for. */
  customers?: CustomerVoiceSettings;
}

export interface VoiceMonth {
  seconds: number;
  commands: number;
  people: number;
  limit_minutes?: number;
}

/** The longest recording, on the phone, the web and the server (A3). */
export const VOICE_MAX_SECONDS = 60;

/** The microphone shows only when voice is on and can be heard here (A4). */
export const voiceMicShown = (
  s: Pick<VoiceSettings, "on" | "available"> | null | undefined,
) => !!s?.on && s.available === true;

export const VOICE_API = "/v1/voice/commands";

/** Answered by a tap, by voice or in words. */
export const answerable = (c: Pick<VoiceCommand, "state">) =>
  c.state === "unsorted" || c.state === "waiting";

/** States a command waits in for someone to sort it. */
export const TO_SORT = new Set(["held", "ready_to_pay", "unsorted", "waiting", "needs_photo"]);

/** Still being read: not yet anything to show. */
export const reading = (c: Pick<VoiceCommand, "state">) =>
  c.state === "received" || c.state === "heard";

/** Said twice, and nobody has said that is fine. */
export const saidTwice = (c: Pick<VoiceCommand, "twice" | "twice_seen">) =>
  c.twice && !c.twice_seen;

/** Waits for someone: a state to sort, or said twice. */
export const toSort = (
  c: Pick<VoiceCommand, "state" | "twice" | "twice_seen">,
) => TO_SORT.has(c.state) || saidTwice(c);
/** Whether one belongs in a tab of the Voice page: Questions, Notes or Everything. */
export const voiceInTab = (c: Pick<VoiceCommand, "state" | "twice" | "twice_seen">, tab: "to_sort" | "notes" | "all"): boolean =>
  tab === "all" || (tab === "notes" ? c.state === "note" : toSort(c));

/** What became of a command, in a few words. */
export function voiceStateWords(c: Pick<VoiceCommand, "state">): string {
  switch (c.state) {
    case "recorded":
      return "Recorded";
    case "held":
      return "Held: not sent yet";
    case "ready_to_pay":
      return "Ready to pay";
    case "answered":
      return "Answered";
    case "unsorted":
      return "Waiting for you";
    case "waiting":
      return "Waiting for your tap";
    case "nothing":
      return "Kept, nothing to do";
    case "note":
      return "Kept as a note";
    case "undone":
      return "Undone";
    case "sent":
      return "Sent";
    case "dont_send":
      return "Not sent";
    case "needs_photo":
      return "Waiting for the photo";
    default:
      return "Being read";
  }
}

/** What came of a command, said once something was done with it: its line,
 * and one undone says so first, so it never reads as recorded again. */
export function voiceDoneWords(
  c: Pick<VoiceCommand, "state" | "line">,
): string {
  if (c.state === "undone" && c.line && !/undone/i.test(c.line))
    return `Undone: ${c.line}`;
  // Nothing to do on a payment said: it is let go, not still ready.
  if (c.state === "nothing" && /^ready to /i.test(c.line))
    return `Let go, nothing was paid: ${c.line.split("\n")[0]?.replace(/^ready to /i, "")}`;
  return c.line || voiceStateWords(c);
}

/** A command's page title: what it waits for, or what became of it. */
export function voiceTitle(
  c: Pick<VoiceCommand, "state" | "reason" | "twice" | "twice_seen"> & {
    action?: string;
  },
): string {
  if (saidTwice(c) && !TO_SORT.has(c.state)) return "Said twice?";
  switch (c.state) {
    case "unsorted":
      return c.reason === "Nothing was heard"
        ? "I didn't catch that one"
        : "I have a question";
    case "note":
      return "Note";
    case "held":
      return c.action === "auto.run" ? "Run to check" : "Message to check";
    case "ready_to_pay":
      return "Ready to pay";
    case "waiting":
      return "Waiting for your tap";
    case "needs_photo":
      return "Delivered needs a photo";
    default:
      return voiceStateWords(c);
  }
}

/** What Taskiem's questions are: "2 to answer · 1 message · 1 to pay". */
export function voiceSortWords(by: VoiceList["to_sort_by"]): string {
  const n = (k: keyof NonNullable<VoiceList["to_sort_by"]>) => by?.[k] ?? 0;
  return [
    n("unsorted") > 0 && `${n("unsorted")} to answer`,
    n("held") > 0 && (n("held") === 1 ? "1 message" : `${n("held")} messages`),
    n("to_run") > 0 && `${n("to_run")} to run`,
    n("ready_to_pay") > 0 && `${n("ready_to_pay")} to pay`,
    n("waiting") > 0 && `${n("waiting")} waiting for a tap`,
    n("twice") > 0 && `${n("twice")} said twice?`,
  ]
    .filter(Boolean)
    .join(" · ");
}

/** A recording's length: 0:07, 1:02. */
export const voiceClock = (secs: number) =>
  `${Math.floor(secs / 60)}:${String(Math.max(0, Math.round(secs)) % 60).padStart(2, "0")}`;

/** The accounts or people a payment's question can be answered with by a
 * tap (never Continue in chat). */
export const voicePayChoices = (c: Pick<VoiceCommand, "state" | "action" | "choices">) =>
  c.state === "unsorted" && (c.action?.startsWith("pay.") || c.action === "bills.buy") ? (c.choices ?? []).filter((x) => x.value !== "continue") : [];

/** What a payment said still needs, or undefined. */
export const payAskOf = (c: Pick<VoiceCommand, "state" | "pay_ask">) => (c.state === "unsorted" ? c.pay_ask : undefined);

/** An account number or a phone as people read one out: 0123 456 784. */
export const groupedNumber = (d: string) => [d.slice(0, 4), d.slice(4, 7), d.slice(7)].filter(Boolean).join(" ");

/** "BAYO RICE MILLS" as people write it: Bayo Rice Mills. A name with
 * small letters already is left as it is. */
export const nameWritten = (n: string) => (n !== n.toUpperCase() ? n : n.toLowerCase().replace(/(^|[\s\-(])([^\s(])/g, (_, a: string, b: string) => a + b.toUpperCase()));

/** What a purchase's number is; undefined for an account's. */
export const buyNumberName = (category?: string) =>
  category ? (({ electricity: "meter number", tv: "smartcard number" } as Record<string, string>)[category] ?? "phone number") : undefined;

/** What is wrong with a number typed, before it is sent; undefined when
 * nothing is. */
export function numberProblem(d: string, category?: string): string | undefined {
  const what = buyNumberName(category);
  if (!what) return d.length === 10 ? undefined : `That is ${d.length} digits. Account numbers have 10.`;
  if (what === "phone number") return d.length === 11 ? undefined : `That is ${d.length} digits. Phone numbers have 11.`;
  return d.length >= 8 ? undefined : `That is ${d.length} digits. Type the whole ${what}.`;
}

/** What is wrong with an account typed for someone not saved ("0123456789
 * GTBank"), before it is sent; undefined when nothing is. A saved name
 * (@tunde) is one too. */
export function accountProblem(typed: string): string | undefined {
  const t = typed.trim();
  if (/^@\S/.test(t)) return undefined;
  const d = t.replace(/\b9\s?(?=psb|payment)/i, "").replace(/\D/g, "");
  if (!d) return "Type the account number and the bank, like 0123456789 GTBank.";
  if (d.length !== 10) return `That is ${d.length} digits. Account numbers have 10.`;
  return /\p{L}{2}/u.test(t) ? undefined : "Add the bank after the number, like 0123456789 GTBank.";
}

/** The question's title, the line under it and why, in words. */
export function payAskWords(a: PayAsk): { title: string; sub: string; why: string } {
  const amount = a.amount_kobo ? naira(a.amount_kobo) : "";
  const number = a.number ?? "";
  const bank = a.bank ?? "";
  if (a.need === "amount") return { title: `How much${a.category === "airtime" || a.category === "electricity" ? ` ${a.category}` : ""}?`, sub: "", why: "" };
  if (a.need === "bank") return { title: "Which bank?", sub: amount ? `${amount} to ${groupedNumber(number)}` : groupedNumber(number), why: "" };
  const what = buyNumberName(a.category);
  if (what) return { title: number ? `Check the ${what}` : `Which ${what}?`, sub: [amount, a.network, a.category === "tv" ? "TV" : a.category].filter(Boolean).join(" ").replace(/^[a-z]/, (l) => l.toUpperCase()), why: "" };
  const sub = [amount, bank].filter(Boolean).join(" · ");
  const n = number.length;
  switch (a.why) {
    case "digits":
      return { title: n === 9 ? "A digit is missing" : n < 10 ? "Some digits are missing" : "Check the number", sub, why: `I heard ${n} digits. Account numbers have 10.` };
    case "bank":
      return { title: "Check the number", sub, why: `This is not ${/^[AEIO]/.test(bank) ? "an" : "a"} ${bank} number. One digit may be wrong.` };
    case "none":
      return { title: "Check the number", sub, why: `${bank} has no account with this number. One digit may be wrong.` };
    default:
      return { title: "Which account number?", sub, why: "" };
  }
}

/** Whether what was said is a payment to go on with now: ready to pay, or
 * only asking for one thing (which account, how much, which bank, a number
 * misheard). */
export const voicePayOpens = (c: VoiceCommand) =>
  c.can_sort !== false && (c.parts ?? 1) === 1 && ((c.state === "ready_to_pay" && !!c.made_id) || voicePayChoices(c).length > 0 || !!payAskOf(c));

/** How long after it was said a payment may open its dialog by itself. */
export const VOICE_JUST_SAID_MS = 30_000;

/** Said after its hour: prepared again, not paid. */
export const voicePayRanOut = (c: Pick<VoiceCommand, "state" | "payment">) => c.state === "ready_to_pay" && c.payment?.ran_out === true;

/** What a just-read command shows in the quiet line: its line, or what
 * waits, with where to go. */
export function voiceNotice(c: VoiceCommand): {
  text: string;
  kind: "success" | "info";
  linkText: string;
} {
  if (c.state === "unsorted")
    return {
      text: c.words
        ? `A question about “${c.words}”`
        : "I didn't catch that one",
      kind: "info",
      linkText: "Answer",
    };
  if (c.state === "ready_to_pay" && c.line) {
    // Its first line: "Ready to pay ₦2,000 to Mum", "Ready to buy …".
    const [first = ""] = c.line.split("\n");
    return { text: /^ready to /i.test(first) ? first : `Ready to pay ${first}`, kind: "info", linkText: "Pay" };
  }
  if (toSort(c)) {
    const text = c.reason || voiceTitle(c);
    return {
      text: c.words ? `${text}: “${c.words}”` : text,
      kind: "info",
      linkText: "Check",
    };
  }
  if (c.state === "note")
    return {
      text: c.words ? `Kept as a note: ${c.words}` : c.line,
      kind: "success",
      linkText: "See it",
    };
  return {
    text: voiceDoneWords(c),
    kind: "success",
    linkText: "See it",
  };
}

/** Minutes used, rounded up, as the settings show them. */
export const voiceMinutes = (seconds: number) => Math.ceil(seconds / 60);

/** The page a command's record opens on, when there is one. */
export function voiceMadePath(
  c: Pick<VoiceCommand, "made_kind" | "made_id" | "state">,
): string | null {
  if (!c.made_id) return null;
  if (c.state === "ready_to_pay" || c.made_kind === "payment")
    return `/payments/${c.made_id}`;
  switch (c.made_kind) {
    case "school_payment":
      return "/schools/payments";
    case "sale":
    case "stock":
      return "/storefront/stock";
    case "invoice":
    case "debt":
      return `/invoices/${c.made_id}`;
    case "money":
    case "debt_payment":
      return `/money/transactions/${c.made_id}`;
    case "delivery_step":
      return `/trade-orders/${encodeURIComponent(c.made_id)}`;
  }
  return null;
}

/** What Undo puts back, in words: "Undo this sale". */
export function voiceUndoWords(c: Pick<VoiceCommand, "made_kind">): string {
  switch (c.made_kind) {
    case "sale":
      return "Undo this sale";
    case "money":
      return "Undo this money";
    case "debt":
      return "Undo this debt";
    case "debt_payment":
      return "Undo this payment";
    case "school_payment":
      return "Undo this cash payment";
    case "stock":
      return "Undo this stock change";
    case "invoice":
      return "Undo this invoice";
  }
  return "Undo";
}

/** What Undo does, said before it is done. */
export function voiceUndoBody(c: Pick<VoiceCommand, "made_kind">): string {
  switch (c.made_kind) {
    case "sale":
      return "The sale is marked undone: its stock goes back and its money comes out of the day's figures.";
    case "money":
      return "The money comes out of your figures. Its record stays, marked undone.";
    case "debt":
    case "invoice":
      return "It is made void: nothing is owed on it and nothing is sent.";
    case "debt_payment":
      return "The payment is taken off the debts it paid, and comes out of your figures.";
    case "stock":
      return "The stock is put back as it was, with a change of its own.";
    case "school_payment":
      return "The payment waiting to be approved is taken back: nothing is recorded and no receipt goes.";
  }
  return "What it recorded is put back.";
}

/** Where Fill it in opens: the page a command's kind of record is made on. */
export function voiceFillPath(c: Pick<VoiceCommand, "action">): string {
  const a = c.action ?? "";
  if (a.startsWith("sales.") || a.startsWith("stock."))
    return "/storefront/stock";
  if (a === "money.invoice" || a.startsWith("owe.")) return "/invoices/new";
  if (a.startsWith("pay.")) return "/payments";
  if (a.startsWith("money.")) return "/money/entries";
  return "/home";
}

/** The month's minutes in words: "42 of 300", or "42". */
export function voiceMonthWords(m: VoiceMonth): string {
  const used = voiceMinutes(m.seconds);
  return m.limit_minutes ? `${used} of ${m.limit_minutes}` : String(used);
}

/** The month's voice used up: recordings are kept to fill in by hand. */
export const voiceMonthOver = (m: VoiceMonth) =>
  !!m.limit_minutes && m.seconds >= m.limit_minutes * 60;

/** A day as notes say it: "Friday 11 December". */
export function voiceDayWords(day: string): string {
  const d = new Date(`${day}T12:00:00Z`);
  if (Number.isNaN(d.getTime())) return day;
  return d
    .toLocaleDateString("en-GB", {
      weekday: "long",
      day: "numeric",
      month: "long",
      timeZone: "UTC",
    })
    .replace(",", "");
}

/** What a note is about, in words: "Ada Obi · Friday 11 December". */
export const voiceAboutWords = (c: Pick<VoiceCommand, "links" | "about_on">) =>
  [
    ...(c.links ?? []).map((l) => l.name),
    c.about_on ? voiceDayWords(c.about_on) : "",
  ]
    .filter(Boolean)
    .join(" · ");

/** What a link is, under its name. */
export function voiceLinkWords(kind: string): string {
  switch (kind) {
    case "customer":
      return "Customer";
    case "product":
      return "Product";
    case "supplier":
      return "Supplier";
    case "staff":
      return "On the team";
  }
  return "";
}

/** The page of notes about one thing. */
export const voiceAboutPath = (l: Pick<VoiceLink, "kind" | "id" | "name">) =>
  `/voice/about?${new URLSearchParams({ about: `${l.kind}:${l.id}`, name: l.name })}`;

/** Notes back on their day, and on Mondays last week's notes (§25.2). */
export interface VoiceToday {
  back: VoiceCommand[];
  last_week?: {
    notes: number;
    about: Partial<Record<VoiceLink["kind"], number>>;
  };
}

const DAYS = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];
const MONTHS = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December",
];

/** When a note was said, as it comes back: "Your note on Tuesday · Ada
 * Obi", "Your note on 3 March", "Your note yesterday". */
export function voiceNoteOnWords(
  c: Pick<VoiceCommand, "said_at" | "links"> & {
    by?: VoiceCommand["by"];
  },
  now: Date = new Date(),
  /** Who reads it: a note somebody else said is by their name. */
  me?: string,
): string {
  const note =
    me && c.by && c.by.id !== me ? `${c.by.name || "Someone else"}’s note` : "Your note";
  const d = new Date(c.said_at);
  const day = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const ago = Math.round((day(now) - day(d)) / 86400000);
  const when =
    ago <= 0
      ? `${note} today`
      : ago === 1
        ? `${note} yesterday`
        : ago < 7
          ? `${note} on ${DAYS[d.getDay()]}`
          : `${note} on ${d.getDate()} ${MONTHS[d.getMonth()]}`;
  return [when, ...(c.links ?? []).map((l) => l.name)].join(" · ");
}

/** What last week's notes were about: "3 about customers · 2 about products". */
export function voiceWeekWords(
  about: NonNullable<VoiceToday["last_week"]>["about"],
): string {
  const kinds: [VoiceLink["kind"], string][] = [
    ["customer", "customers"],
    ["product", "products"],
    ["supplier", "suppliers"],
    ["staff", "staff"],
  ];
  const parts = kinds
    .filter(([k]) => (about?.[k] ?? 0) > 0)
    .map(([k, w]) => `${about[k] ?? 0} about ${w}`);
  return parts.length ? parts.join(" · ") : "Your notes, kept";
}

/** The words a note is made into something with, to be put as they
 * should be read: "Ada Obi owes ", "Tell Sam to …", "Remind me on
 * 1 January: …". With no name known, the place for one is left open
 * (voiceMakeLacks says so). Each is words the server makes one of. */
export function voiceMakeStart(
  what: "debt" | "task" | "reminder",
  note: Pick<VoiceCommand, "words" | "links" | "about_on">,
  now: Date = new Date(),
): string {
  const named = (kind: VoiceLink["kind"]) =>
    (note.links ?? []).find((l) => l.kind === kind)?.name ?? "";
  // "note" itself is not part of what to do.
  const words =
    note.words
      .replace(
        /^\s*(?:please\s+)?(?:make\s+a\s+note|take\s+note|note\s+am|note|remember|keep\s+this)\b(?:\s+(?:that|to\s+self))?[\s,.:-]*/i,
        "",
      )
      .trim() || note.words;
  if (what === "debt") return `${named("customer")} owes `;
  if (what === "task") return `Tell ${named("staff")} to ${words}`;
  // The day it is about, unless that has gone. No weekday: it would be
  // read as the day, and the date left in the words.
  const d = note.about_on ? new Date(`${note.about_on}T00:00:00`) : null;
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  return d && d > today
    ? `Remind me on ${d.getDate()} ${MONTHS[d.getMonth()]}: ${words}`
    : `Remind me to ${words}`;
}

/** The customers a note may be joined to: those found in the chats, then
 * those who owe whose name has the words, each name once. */
export function voiceJoinCustomers(
  chats: { id: string; name: string; sub: string }[],
  owing: { customer_id: string; name: string }[],
  words: string,
): { id: string; name: string; sub: string }[] {
  const q = words.trim().toLowerCase();
  if (!q) return [];
  const seen = new Set(chats.map((c) => c.name.trim().toLowerCase()));
  return [
    ...chats,
    ...owing
      .filter((d) => {
        const n = d.name.trim().toLowerCase();
        return d.customer_id && n.includes(q) && !seen.has(n);
      })
      .slice(0, 20)
      .map((d) => ({ id: d.customer_id, name: d.name, sub: "Owes you" })),
  ];
}

/** What the words still lack to make one: whose name, and where in them
 * it goes. */
export function voiceMakeLacks(
  words: string,
): { at: number; hint: string } | null {
  if (/^\s*owes\b/i.test(words))
    return { at: 0, hint: "Put who owes you first: “Bisi owes 3,000”." };
  if (/^\s*tell\s+to\b/i.test(words))
    return { at: 5, hint: "Put who does it after “Tell”: “Tell Sam to …”." };
  return null;
}

/** A quiet line after a recording was read (§8): what became of it, where
 * to see it, and Undo on one recorded. */
export interface VoiceLine {
  id: string;
  text: string;
  link?: { to: string; text: string };
  /** A command recorded that may be undone from the line. */
  undo?: Pick<VoiceCommand, "id" | "made_kind">;
  /** A rider's step: no Undo, Wrong one? tells the business (V6). */
  wrong?: { id: string; business: string; ref: string };
  /** Not sent, or the microphone: stays until closed. */
  error?: boolean;
  at: number;
}

/** At most this many quiet lines at once (as the phone). */
export const VOICE_LINES_MAX = 3;

/** The lines one recording read gives: one for it, or one for each of the
 * things said in it, up to three. */
export function voiceLinesFor(cs: VoiceCommand[], at: number): VoiceLine[] {
  const several = cs.length > 1;
  const shown =
    several && cs.length > VOICE_LINES_MAX
      ? cs.slice(0, VOICE_LINES_MAX - 1)
      : cs.slice(0, VOICE_LINES_MAX);
  const lines: VoiceLine[] = shown.map((c) => {
    const rider = riderLine(c);
    if (rider)
      return {
        ...rider,
        text: several
          ? `From one voice note, ${voicePartWords(c) || `${c.part ?? 1} of ${cs.length}`}: ${rider.text}`
          : rider.text,
        at,
      };
    const n = voiceNotice(c);
    return {
      id: c.id,
      text: several
        ? `From one voice note, ${voicePartWords(c) || `${c.part ?? 1} of ${cs.length}`}: ${n.text}`
        : n.text,
      link:
        c.answer?.see?.startsWith("school_") || c.answer?.see === "page"
        ? {
            to: voiceSeePath(c.answer.see, c.answer.see_query, c.words),
            text: c.answer.see === "school_results" ? "Check" : c.answer.see === "page" ? "Open" : "See",
          }
        : { to: `/voice/${c.id}`, text: n.linkText },
      undo:
        c.state === "recorded" && c.can_undo && c.can_sort !== false
          ? { id: c.id, made_kind: c.made_kind }
          : undefined,
      at,
    };
  });
  const first = cs[0];
  if (first && cs.length > shown.length)
    lines.push({
      id: `${first.id}:more`,
      text: `From one voice note: ${cs.length - shown.length} more things`,
      link: { to: `/voice/${voiceFirstOf(first)}`, text: "See them" },
      at,
    });
  return lines;
}

/** Where a rider's delivery opens, on its own or with the photo asked. */
export function riderDeliveryPath(
  c: Pick<VoiceCommand, "made_id" | "delivery" | "delivery_ref">,
  photo = false,
): string {
  const ref = c.delivery?.ref ?? c.delivery_ref;
  if (c.made_id)
    return `/trade-orders/${encodeURIComponent(c.made_id)}${photo ? "?photo=1" : ""}`;
  if (ref)
    return `/trade-orders?ref=${encodeURIComponent(ref)}${photo ? "&photo=1" : ""}`;
  return "/trade-orders";
}

/** A rider's step said by voice as a quiet line (V6, drawing 1): "TK-A1B2C3
 * delivered · Ngozi told", with Wrong one? and the delivery; a delivered
 * that waits for its photo, with Take the photo. Null for any other. */
export function riderLine(c: VoiceCommand): Omit<VoiceLine, "at"> | null {
  const d = c.delivery;
  if (c.state === "needs_photo")
    return {
      id: c.id,
      text: c.question || `${d?.ref ?? c.delivery_ref ?? "Delivered"} needs a photo: take it and it is done`,
      link: d?.short_kobo
        ? { to: riderDeliveryPath(c), text: "See it" }
        : { to: riderDeliveryPath(c, true), text: "Take the photo" },
    };
  if (!d || c.made_kind !== "delivery_step" || c.state !== "recorded") return null;
  return {
    id: c.id,
    text: c.line || [`${d.ref} ${d.step}`, d.told ? `${d.told} told` : ""].filter(Boolean).join(" · "),
    link: { to: riderDeliveryPath(c), text: "See it" },
    wrong:
      c.wrong && c.can_sort !== false
        ? { id: c.id, business: d.business, ref: d.ref }
        : undefined,
  };
}

/** The lines with these added: the same one replaced, the oldest that is
 * not a problem going first when there are too many. A line that says
 * something was not sent stays until it is closed. */
export function withVoiceLines(
  lines: VoiceLine[],
  add: VoiceLine[],
): VoiceLine[] {
  const out = [...lines.filter((l) => !add.some((a) => a.id === l.id)), ...add];
  while (out.length > VOICE_LINES_MAX) {
    const i = out.findIndex((l) => !l.error);
    if (i < 0) break;
    out.splice(i, 1);
  }
  return out;
}

/** The words of a held command's two buttons (VC5): a run of an
 * automation waits for Run, a message for Send. */
export function heldWords(c: Pick<VoiceCommand, "action">): { go: string; stop: string } {
  return c.action === "auto.run" ? { go: "Run", stop: "Don't run" } : { go: "Send", stop: "Don't send" };
}

/** A recording's file name when it is saved: when it was said (here), and
 * the ending its type is played by. A browser records webm, the app m4a. */
export function voiceFileName(saidAt: string, type: string): string {
  const d = new Date(saidAt);
  const two = (n: number) => String(n).padStart(2, "0");
  const ends: Record<string, string> = { "audio/webm": "webm", "audio/ogg": "ogg", "audio/mpeg": "mp3", "audio/wav": "wav" };
  const end = ends[type.replace(/;.*$/, "").trim().toLowerCase()] ?? "m4a";
  return `voice-${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}-${two(d.getHours())}${two(d.getMinutes())}.${end}`;
}
