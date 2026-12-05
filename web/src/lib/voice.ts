// Voice commands on the web (docs/spec/voice.md): what one is called, what
// became of it, and the words for what waits to be sorted. The phone has
// the same words (mobile/lib/voice/voice_list.dart, voice_command.dart).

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
  has_recording: boolean;
  twice: boolean;
  twice_seen: boolean;
  made_kind?: string;
  made_id?: string;
  action?: string;
}

export interface VoiceList {
  commands: VoiceCommand[];
  to_sort: number;
  to_sort_by?: Partial<Record<"held" | "ready_to_pay" | "unsorted" | "waiting" | "twice", number>>;
  sales_by_voice_today?: number;
}

export interface VoiceSettings {
  on: boolean;
  at_once: boolean;
  keep_days: number;
  big_figure_kobo: number | null;
  big_figure_learnt_kobo: number;
  month: { seconds: number; commands: number; people: number; limit_minutes?: number };
}

export const VOICE_API = "/v1/voice/commands";

/** States a command waits in for someone to sort it. */
export const TO_SORT = new Set(["held", "ready_to_pay", "unsorted", "waiting"]);

/** Still being read: not yet anything to show. */
export const reading = (c: Pick<VoiceCommand, "state">) => c.state === "received" || c.state === "heard";

/** Said twice, and nobody has said that is fine. */
export const saidTwice = (c: Pick<VoiceCommand, "twice" | "twice_seen">) => c.twice && !c.twice_seen;

/** Waits for someone: a state to sort, or said twice. */
export const toSort = (c: Pick<VoiceCommand, "state" | "twice" | "twice_seen">) => TO_SORT.has(c.state) || saidTwice(c);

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
      return "Not sorted yet";
    case "waiting":
      return "Waiting for your tap";
    case "nothing":
      return "Nothing to do";
    case "undone":
      return "Undone";
    case "sent":
      return "Sent";
    case "dont_send":
      return "Not sent";
    default:
      return "Being read";
  }
}

/** A command's page title: what it waits for, or what became of it. */
export function voiceTitle(c: Pick<VoiceCommand, "state" | "reason" | "twice" | "twice_seen">): string {
  if (saidTwice(c) && !TO_SORT.has(c.state)) return "Said twice?";
  switch (c.state) {
    case "unsorted":
      return c.reason === "Nothing was heard" ? "Nothing heard" : "Not understood";
    case "held":
      return "Message to check";
    case "ready_to_pay":
      return "Ready to pay";
    case "waiting":
      return "Waiting for your tap";
    default:
      return voiceStateWords(c);
  }
}

/** What waits to be sorted: "2 not understood · 1 message · 1 to pay". */
export function voiceSortWords(by: VoiceList["to_sort_by"]): string {
  const n = (k: keyof NonNullable<VoiceList["to_sort_by"]>) => by?.[k] ?? 0;
  return [
    n("unsorted") > 0 && `${n("unsorted")} not understood`,
    n("held") > 0 && (n("held") === 1 ? "1 message" : `${n("held")} messages`),
    n("ready_to_pay") > 0 && `${n("ready_to_pay")} to pay`,
    n("waiting") > 0 && `${n("waiting")} waiting for a tap`,
    n("twice") > 0 && `${n("twice")} said twice?`,
  ]
    .filter(Boolean)
    .join(" · ");
}

/** A recording's length: 0:07, 1:02. */
export const voiceClock = (secs: number) => `${Math.floor(secs / 60)}:${String(Math.max(0, Math.round(secs)) % 60).padStart(2, "0")}`;

/** What a just-read command shows in the quiet line: its line, or what
 * waits, with where to go. */
export function voiceNotice(c: VoiceCommand): { text: string; kind: "success" | "info"; linkText: string } {
  if (toSort(c)) {
    const text = c.reason || voiceTitle(c);
    return { text: c.words ? `${text}: “${c.words}”` : text, kind: "info", linkText: "Sort it" };
  }
  return { text: c.line || voiceStateWords(c), kind: "success", linkText: "See it" };
}

/** Minutes used, rounded up, as the settings show them. */
export const voiceMinutes = (seconds: number) => Math.ceil(seconds / 60);

/** The page a command's record opens on, when there is one. */
export function voiceMadePath(c: Pick<VoiceCommand, "made_kind" | "made_id" | "state">): string | null {
  if (!c.made_id) return null;
  if (c.state === "ready_to_pay" || c.made_kind === "payment") return `/payments/${c.made_id}`;
  switch (c.made_kind) {
    case "sale":
    case "stock":
      return "/storefront/stock";
    case "invoice":
    case "debt":
      return `/invoices/${c.made_id}`;
    case "money":
    case "debt_payment":
      return `/money/transactions/${c.made_id}`;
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
  }
  return "What it recorded is put back.";
}

/** Where Fill it in opens: the page a command's kind of record is made on. */
export function voiceFillPath(c: Pick<VoiceCommand, "action">): string {
  const a = c.action ?? "";
  if (a.startsWith("sales.") || a.startsWith("stock.")) return "/storefront/stock";
  if (a === "money.invoice" || a.startsWith("owe.")) return "/invoices/new";
  if (a.startsWith("pay.")) return "/payments";
  if (a.startsWith("money.")) return "/money/entries";
  return "/home";
}

/** The month's minutes in words: "42 of 300", or "42". */
export function voiceMonthWords(m: VoiceSettings["month"]): string {
  const used = voiceMinutes(m.seconds);
  return m.limit_minutes ? `${used} of ${m.limit_minutes}` : String(used);
}

/** The month's voice used up: recordings are kept to fill in by hand. */
export const voiceMonthOver = (m: VoiceSettings["month"]) => !!m.limit_minutes && m.seconds >= m.limit_minutes * 60;
