// What the operator console says of sign-ups and of a school's set-up, in
// plain words (docs/operator-console.md#sign-ups, #a-school).

import { many } from "./business";
import type { OpsFault, OpsSchool, OpsSignupCode, OpsSignupCount, OpsTerms } from "./client";
import { when, type Time } from "./work";

const WAYS: Record<string, string> = {
  signup: "The website, by email",
  phone: "A code to their phone",
  app: "The phone app",
  whatsapp: "WhatsApp",
  telegram: "Telegram",
  slack: "Slack",
  agent: "A field agent",
};
export const SIGNUP_WAYS = Object.keys(WAYS);
export const signupWay = (way: string) => WAYS[way] ?? way;

const OUTCOMES: Record<string, string> = {
  created: "Signed up",
  linked: "Joined to the account they had",
  begun: "Began",
  exists: "Already had an account",
  bad_email: "Not a real email",
  bad_name: "A name that is too long, too short or has a link in it",
  bad_password: "A password that is too short, or their email",
  no_terms: "Did not agree to the terms",
  terms_changed: "The terms changed while the form was open",
  invalid: "Something filled in wrongly",
  blocked_domain: "A throwaway email, or a domain staff blocked",
  paused: "Staff paused this way in",
  honeypot: "Looked like a robot",
  rate_limited: "Too many tries in a day or an hour",
  busy: "Too many people signing up that hour",
  too_many_codes: "Asked for too many codes",
  code_not_sent: "The code could not be sent",
  code_wrong: "A wrong code",
  expired: "Took too long after the code",
  country: "A country Taskiem is not open in",
  declined: "Said no to the terms",
  cancelled: "Stopped it themselves",
  error: "A fault of Taskiem’s: tell an Engineer",
};
export const signupOutcome = (outcome: string) => OUTCOMES[outcome] ?? outcome.replaceAll("_", " ");

const DONE = new Set(["created", "linked"]);

/** Each way in: how many finished, and why others did not, most first. */
export function signupWays(list: OpsSignupCount[]) {
  const ways = [...new Set([...Object.keys(WAYS), ...list.map((x) => x.way)])];
  return ways
    .map((way) => {
      const of = list.filter((x) => x.way === way);
      const sum = (xs: OpsSignupCount[], k: "week" | "month") => xs.reduce((n, x) => n + x[k], 0);
      const done = of.filter((x) => DONE.has(x.outcome));
      return {
        way,
        week: sum(done, "week"),
        month: sum(done, "month"),
        begun: sum(
          of.filter((x) => x.outcome === "begun"),
          "month",
        ),
        not: of.filter((x) => !DONE.has(x.outcome) && x.outcome !== "begun").sort((a, b) => b.month - a.month),
        any: of.length > 0,
      };
    })
    .filter((x) => x.any);
}

/** How the last code to a number went. */
export function signupCodeWords(c: OpsSignupCode, now = Date.now(), time: Time = when): string {
  const sends = c.sends > 1 ? ` It was asked for ${c.sends} times.` : "";
  if (c.locked_until && Date.parse(c.locked_until) > now) return `Locked until ${time(c.locked_until)}, after too many wrong codes. They wait, then ask again.${sends}`;
  if (c.proven) return `They typed it right.${sends}`;
  if (c.went === false) return `It could not be sent. Have them check the number, and ask for it the other way (WhatsApp or SMS).${sends}`;
  const wrong = c.failures ? ` ${many(c.failures, "wrong try", "wrong tries")}.` : "";
  const over = Date.parse(c.expires_at) <= now ? "It ran out unused." : "It still works.";
  return `${c.went ? "It was handed on, which is not proof that it arrived." : "Nobody can say whether it was sent."} ${over}${wrong}${sends}`;
}

const CHANNELS: Record<string, string> = { web: "on the website", app: "in the phone app", whatsapp: "on WhatsApp", telegram: "on Telegram", slack: "in Slack", agent: "with a field agent", invite: "with an invitation" };

export function termsWords(t: OpsTerms, time: Time = when): string {
  const where = CHANNELS[t.channel] ?? t.channel;
  return t.accepted_at ? `Agreed ${time(t.accepted_at)}, ${where}` : `Asked ${time(t.asked_at)}, ${where}, and has not agreed`;
}

export interface Step {
  words: string;
  done: boolean;
  /** Not needed for a term to run. */
  extra?: boolean;
}

/** What a school does before a term runs, and which of it is missing. */
export function schoolSteps(s: OpsSchool["setup"]): Step[] {
  const parents = s.pupils - s.no_parent;
  return [
    { words: s.classes ? many(s.classes, "class", "classes") : "No classes", done: s.classes > 0 },
    { words: !s.term ? "No term is current" : s.term_over ? `${s.term} ended on ${s.term_ends}: they start the next one` : `${s.term}${s.term_ends ? `, until ${s.term_ends}` : ""}`, done: !!s.term && !s.term_over },
    { words: s.fees ? `${many(s.fees, "fee")} for the term` : "No fees for the term", done: s.fees > 0 },
    { words: s.pupils ? many(s.pupils, "pupil") : "No pupils", done: s.pupils > 0 },
    { words: s.pupils && s.no_parent ? `${many(s.no_parent, "pupil has", "pupils have")} no parent to write to` : s.pupils ? "Every pupil has a parent" : "No parents", done: parents > 0 && s.no_parent === 0 },
    { words: s.enrolled ? `${many(s.enrolled, "pupil")} in this term` : "Nobody is in this term yet", done: s.enrolled > 0 },
    { words: !s.enrolled ? "No term invoices" : s.invoiced < s.enrolled ? `${s.enrolled - s.invoiced} of ${s.enrolled} have no invoice for the term` : "Everyone has the term’s invoice", done: s.enrolled > 0 && s.invoiced >= s.enrolled },
    { words: s.accounts ? "Pupils’ account numbers: chosen where they come from" : "Not chosen where pupils’ account numbers come from", done: s.accounts, extra: true },
    { words: s.teachers ? `${s.teachers} of ${many(s.classes, "class", "classes")} with a teacher` : "No class has a teacher", done: s.classes > 0 && s.teachers >= s.classes, extra: true },
    { words: s.results ? "Results are set up" : "Results are not set up", done: s.results, extra: true },
  ];
}

/** Why a pupil's account number was not made, and who can do something. */
export function accountFault(f: OpsFault | null): string {
  const http = f?.http ? ` (it answered ${f.http})` : "";
  switch (f?.class) {
    case "credential":
      return `The payment company refused the school’s connection${http}: the owner connects it again.`;
    case "transient":
      return `The payment company did not answer, or was too busy${http}.`;
    case "data":
      return `The payment company refused what it was sent${http}: often a parent’s BVN, NIN, email or phone. The school’s own page says which.`;
    default:
      return `The payment company did not make it${http}. The school’s own page says why, in its words.`;
  }
}

/** What the last close of the day says. */
export function closeWords(c: OpsSchool["close"], time: Time = when): string {
  if (!c) return "No day has been closed yet: it closes by itself every night.";
  return `${c.day}, closed ${time(c.ran_at)}: ${c.reconciles ? "everything agrees" : `${many(c.problems, "thing does", "things do")} not agree`}`;
}
