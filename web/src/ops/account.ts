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
  pay_key: "Code to turn on paying by fingerprint",
  pin: "Code for the chat PIN",
  change_new: "Code to a new number",
  change_old: "Code to change their number",
  delete: "Code to delete the account",
  chat_sign_in: "Sign-in code asked for in chat",
  whatsapp_link: "Code to connect WhatsApp",
  password_reset: "Link to a new password",
  chat_link: "Link to sign in from chat",
  second_proof: "Link to prove it is them",
  email_confirm: "Link to confirm their email",
};

export const codeName = (what: string) => CODES[what] ?? what.replaceAll("_", " ");

const VIA: Record<string, string> = { whatsapp: "WhatsApp", sms: "SMS", email: "email", chat: "chat", telegram: "Telegram", slack: "Slack", web: "the web chat" };
export const viaName = (via: string) => VIA[via] ?? via;

/** What became of a code, at a time. */
export function codeState(c: PersonAccount["codes"][number], now = Date.now()): string {
  if (c.locked_until && Date.parse(c.locked_until) > now) return "locked, too many wrong tries";
  if (c.used) return "used";
  if (c.stopped) return "stopped, too many wrong tries: they ask for a new one";
  if (c.went === false) return "could not be sent";
  if (Date.parse(c.expires_at) <= now) return c.failures ? "ran out, after wrong tries" : "ran out";
  return c.failures ? "waiting, tried wrong" : "waiting";
}

/** The ways this account can sign in now. */
export function signsInWith(p: PersonAccount): string {
  if (p.status !== "active") return "Nothing: the account is off";
  const ways = [
    p.phone_codes_to && p.code_signin && (p.phone ? "a code to their phone" : "a code to the number they chat from"),
    p.password_works && !p.passkey_only && "a password",
    p.passkeys.count > 0 && (p.passkeys.count === 1 ? "a passkey" : `${p.passkeys.count} passkeys`),
  ].filter((x): x is string => typeof x === "string" && x !== "");
  if (ways.length === 0) return "None of these: a business’s single sign-on, or a chat app only";
  const last = ways.pop() ?? "";
  const all = ways.length === 0 ? last : `${ways.join(", ")} or ${last}`;
  return all.charAt(0).toUpperCase() + all.slice(1);
}

/** What stops a way of signing in they might expect to work. */
export function signInStops(p: PersonAccount): string[] {
  if (p.status !== "active") return [];
  return [
    p.phone_codes_to && !p.code_signin && "They turned off signing in with a code: even a right one is refused.",
    p.password && p.passkey_only && "They have a password, and chose to sign in with a passkey only.",
    p.password && !p.passkey_only && !p.password_works && "Their password signs them in nowhere: each business they are in asks for single sign-on, or they are in none.",
  ].filter((x): x is string => typeof x === "string" && x !== "");
}

const HOW: Record<string, string> = { password: "with a password", passkey: "with a passkey", sso: "with single sign-on", chat: "from a chat", phone: "with a phone code", phone_held: "with a phone code" };

/** A device they are signed in on. */
export function sessionWords(s: PersonAccount["sessions"][number]): string {
  const on = s.device === "android" ? "Android app" : s.device === "ios" ? "iPhone app" : "Browser";
  return `${on}, ${HOW[s.how] ?? s.how}`;
}

const MOST: Record<string, number> = { sign_in: 5, chat_sign_in: 5, whatsapp_link: 3 };

/** Whether a sign-in code of theirs is locked, or was asked for too often this hour (taskiem_ops_codes_unlock). */
export const codesStuck = (codes: PersonAccount["codes"], now = Date.now()) =>
  codes.some((c) => c.what in MOST && ((c.locked_until !== null && Date.parse(c.locked_until) > now) || (c.sends >= (MOST[c.what] ?? 5) && Date.parse(c.at) > now - 3600_000)));
