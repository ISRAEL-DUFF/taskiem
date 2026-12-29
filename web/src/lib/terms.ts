import { ApiError, type TermsAsked } from "../api";

// An answer to the terms carries the versions that were on the screen; when
// others are in force by then, the server records nothing and answers with
// those to read (docs/onboarding.md#the-terms).

export const termsKey = (t: TermsAsked) => `${t.terms_version} ${t.privacy_version}`;

/** The versions shown, to send with the answer. */
export function termsShown(t?: TermsAsked) {
  return t ? { terms_version: t.terms_version, privacy_version: t.privacy_version } : {};
}

/** The terms in force now, when that is why an answer was refused. */
export function termsChanged(e: unknown): TermsAsked | undefined {
  return e instanceof ApiError && e.body.terms_changed === true ? (e.body.terms as TermsAsked) : undefined;
}
