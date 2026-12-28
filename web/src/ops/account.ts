// A person's account in words (docs/operator-console.md#find-a-person).

import type { PersonAccount, PersonFound } from "./client";

/** Why a search found someone. */
export function foundPersonBy(found: string): string {
  switch (found) {
    case "phone":
      return "Their phone number";
    case "email":
      return "Their email";
    case "whatsapp":
      return "The WhatsApp number they chat with Taskiem from";
    case "telegram":
      return "The number of their Telegram account";
    default:
      return "Their id";
  }
}

/** What to call someone not opened yet: their number or email, masked. */
export const maskedName = (p: PersonFound) => p.phone || p.email || "No phone or email";

const CODES: Record<string, string> = {
  sign_in: "Sign-in code",
  pay_key: "Code for the payment PIN",
  pin: "Code for the chat PIN",
  change_new: "Code to a new number",
  change_old: "Code to change their number",
  delete: "Code to delete the account",
  chat_sign_in: "Sign-in code asked for in chat",
  whatsapp_link: "Code to connect WhatsApp",
  password_reset: "Link to a new password",
  email_confirm: "Link to confirm their email",
};

export const codeName = (what: string) => CODES[what] ?? what.replaceAll("_", " ");

const VIA: Record<string, string> = { whatsapp: "WhatsApp", sms: "SMS", email: "email", chat: "chat", telegram: "Telegram" };
export const viaName = (via: string) => VIA[via] ?? via;

/** What became of a code, at a time. */
export function codeState(c: PersonAccount["codes"][number], now = Date.now()): string {
  if (c.locked_until && Date.parse(c.locked_until) > now) return "locked, too many wrong tries";
  if (c.used) return "used";
  if (Date.parse(c.expires_at) <= now) return c.failures ? "ran out, after wrong tries" : "ran out";
  return c.failures ? "waiting, tried wrong" : "waiting";
}

/** The ways this account can sign in. */
export function signsInWith(p: PersonAccount): string {
  const ways = [
    p.phone && "a code to their phone",
    p.password && !p.passkey_only && "a password",
    p.passkeys.count > 0 && (p.passkeys.count === 1 ? "a passkey" : `${p.passkeys.count} passkeys`),
  ].filter((x): x is string => typeof x === "string");
  if (ways.length === 0) return "Nothing here: a business's single sign-on, or a chat app only";
  const last = ways.pop() ?? "";
  const all = ways.length === 0 ? last : `${ways.join(", ")} or ${last}`;
  return all.charAt(0).toUpperCase() + all.slice(1);
}

const HOW: Record<string, string> = { password: "with a password", passkey: "with a passkey", sso: "with single sign-on", chat: "from a chat", phone: "with a phone code", phone_held: "with a phone code, not finished" };

/** A device they are signed in on. */
export function sessionWords(s: PersonAccount["sessions"][number]): string {
  const on = s.device === "android" ? "Android app" : s.device === "ios" ? "iPhone app" : "Browser";
  return `${on}, ${HOW[s.how] ?? s.how}`;
}
