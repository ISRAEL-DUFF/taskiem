import { expect, test } from "vitest";
import { codeState, sessionWords, signInStops, signsInWith } from "./account";
import type { PersonAccount } from "./client";

const now = Date.parse("2026-12-27T12:00:00Z");
const code = (over: Partial<PersonAccount["codes"][number]>): PersonAccount["codes"][number] => ({
  what: "sign_in", via: "sms", at: "2026-12-27T11:55:00Z", expires_at: "2026-12-27T12:05:00Z", sends: 1, failures: 0, locked_until: null, used: false, stopped: false, went: null, ...over,
});

test("what became of a code", () => {
  expect(codeState(code({}), now)).toBe("waiting");
  expect(codeState(code({ failures: 2 }), now)).toBe("waiting, tried wrong");
  expect(codeState(code({ expires_at: "2026-12-27T11:59:00Z" }), now)).toBe("ran out");
  expect(codeState(code({ went: false }), now)).toBe("could not be sent");
  expect(codeState(code({ stopped: true, failures: 5 }), now)).toMatch(/^stopped/);
  expect(codeState(code({ used: true, expires_at: "2026-12-27T11:59:00Z" }), now)).toBe("used");
  expect(codeState(code({ locked_until: "2026-12-27T13:00:00Z", used: true }), now)).toBe("locked, too many wrong tries");
  expect(codeState(code({ locked_until: "2026-12-27T11:00:00Z" }), now)).toBe("waiting");
});

test("how someone signs in", () => {
  const p = { status: "active", phone: { number: "2348030000001" }, phone_codes_to: "2348030000001", code_signin: true, password: true, password_works: true, passkey_only: false, passkeys: { count: 2 } } as PersonAccount;
  expect(signsInWith(p)).toBe("A code to their phone, a password or 2 passkeys");
  expect(signsInWith({ ...p, passkey_only: true, passkeys: { count: 1, last_used_at: null } })).toBe("A code to their phone or a passkey");
  expect(signsInWith({ ...p, phone: null, phone_codes_to: "", password_works: false, passkeys: { count: 0, last_used_at: null } })).toMatch(/^None of these/);
  expect(signsInWith({ ...p, phone: null, password_works: false, passkeys: { count: 0, last_used_at: null } })).toBe("A code to the number they chat from");
  expect(signInStops({ ...p, code_signin: false, password_works: false })).toHaveLength(2);
  expect(signInStops(p)).toEqual([]);
  expect(signsInWith({ ...p, status: "disabled" })).toMatch(/account is off/);
  expect(sessionWords({ how: "phone", device: "ios", since: "", last_at: null })).toBe("iPhone app, with a phone code");
});
