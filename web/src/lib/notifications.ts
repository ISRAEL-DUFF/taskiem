/**
 * Settings > Notifications (no-technical-steps N12; docs/alerts.md): one
 * row per group the server lists, with a chat and an email choice. The
 * server may list groups this page does not know yet; they are shown with
 * plain labels rather than breaking the page.
 */

export interface NotificationSetting {
  group: string;
  chat: boolean;
  email: boolean;
}

/** One choice in a row: its accessible name, and words shown beside the box. */
export interface Choice {
  label: string;
  caption?: string;
}

export interface GroupRow {
  setting: NotificationSetting;
  title: string;
  hint: string;
  chat: Choice;
  /** null: the group is never sent by email. */
  email: Choice | null;
}

interface Known {
  title: string;
  hint: string;
  chat?: Choice;
  email?: Choice | null;
}

const KNOWN: Record<string, Known> = {
  failures: { title: "Automatic jobs that fail", hint: "A job Taskiem does for you by itself failed, or needs a person to check something. Only owners are sent it." },
  setup: { title: "Things to put right", hint: "Something needs you before it works again, such as your web address or a service you connected. Only owners. Also what waits for your yes as the second person, and the answer to what you asked for." },
  finished: { title: "Jobs you started that finish", hint: "An automatic job you started yourself is done." },
  // Chat tools' diary lines (docs/spec/chat-tools.md §4); never by email.
  changes: {
    title: "Changes you make",
    hint: "A price, stock, a service or an order you change, told on your WhatsApp or Telegram with chat tools on. Changes made together come as one message.",
    chat: { label: "Changes you make (chat)", caption: "On your chat" },
    email: null,
  },
  // Listed only for people who can see invoices (docs/money-reports.md).
  money: {
    title: "Money summaries",
    hint: "Yesterday's money each morning from 08:00 on WhatsApp or Telegram, and last month's on the 1st by email. Owners get them unless they turn them off; anyone else who can see invoices can turn them on.",
    chat: { label: "Daily money summary (chat)", caption: "Daily money summary" },
    email: { label: "Monthly money email", caption: "Monthly money email" },
  },
};

/** A group's name as words: "late_payments" is "Late payments". */
export function groupTitle(group: string): string {
  const words = group.replace(/[_-]+/g, " ").trim();
  return words ? words.charAt(0).toUpperCase() + words.slice(1) : "Other";
}

/** The rows to show, in the server's order, unknown groups included. Failed
 * runs go to owners alone beyond the bell, so no one else is asked. */
export function groupRows(settings: readonly NotificationSetting[] | undefined, owner = true): GroupRow[] {
  return (settings ?? [])
    .filter((s) => s && typeof s.group === "string" && (owner || s.group !== "failures"))
    .map((s) => {
      const k = Object.hasOwn(KNOWN, s.group) ? KNOWN[s.group] : undefined;
      const title = k?.title ?? groupTitle(s.group);
      return {
        setting: { group: s.group, chat: !!s.chat, email: !!s.email },
        title,
        hint: k?.hint ?? "",
        chat: k?.chat ?? { label: `${title} on WhatsApp or Telegram` },
        email: k?.email === null ? null : (k?.email ?? { label: `${title} by email` }),
      };
    });
}
