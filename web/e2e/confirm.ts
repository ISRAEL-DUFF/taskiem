import { execFileSync } from "node:child_process";

// A member an owner adds with a password confirms their email before they
// add a passkey or authenticator, or link a chat (F9: an address no one
// has confirmed could be someone else's). Tests stand in for the link in
// their inbox by marking the address confirmed in the e2e database.
export function confirmEmail(email: string): void {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1"), "-v", "ON_ERROR_STOP=1", "-q", "-v", `email=${email}`], {
    input: "UPDATE users SET email_verified_at = now() WHERE lower(email) = lower(:'email') AND email_verified_at IS NULL;\n",
    encoding: "utf8",
  });
}

// An argon2id hash of "correct horse battery", as the API keeps passwords.
const MEMBER_PASSWORD_HASH = "$argon2id$v=19$m=19456,t=2,p=1$dGFza2llbS1lMmUtc2FsdA$URFyCQyJSFpnM5dsbBBnqhrvicBBsxkwy3SX8NrCwrU";

// A business chooses no password for a member it adds: the member is made
// with none, and chooses theirs from a link sent to their mailbox, which
// also confirms the address (security audit AUTH-1). Tests stand in for
// that link: the member's password becomes "correct horse battery", chosen
// by them, on a confirmed email. Only an account with no password is
// touched.
export function chooseMemberPassword(email: string): void {
  const base = process.env.TASKIEM_TEST_DATABASE_URL;
  if (!base) throw new Error("set TASKIEM_TEST_DATABASE_URL");
  execFileSync("psql", [base.replace(/\/[^/?]*(\?.*)?$/, "/taskiem_e2e$1"), "-v", "ON_ERROR_STOP=1", "-q", "-v", `email=${email}`, "-v", `hash=${MEMBER_PASSWORD_HASH}`], {
    input:
      "UPDATE users SET password_hash = :'hash', password_chosen_at = now(), email_verified_at = COALESCE(email_verified_at, now()) " +
      "WHERE lower(email) = lower(:'email') AND password_hash IS NULL;\n",
    encoding: "utf8",
  });
}
