import { describe, expect, it } from "vitest";
import { codesStuck } from "./account";
import type { OpsDevice, OpsOwnDomain, OpsFormState } from "./client";
import { deviceWords, domainWords, formIn, formWords, messageWords, sendFault } from "./reach";

const time = (s: string) => `at ${s}`;
const now = Date.parse("2026-12-28T12:00:00Z");

describe("messages and addresses", () => {
  it("says what a message was for, and why it was not sent", () => {
    expect(messageWords({ channel: "whatsapp", kind: "receipt" })).toBe("WhatsApp, a receipt");
    expect(sendFault({ class: "data", http: 400, connector: "sms", action: "", at: null }, "sms")).toMatch(/^The SMS company refused the message or the number \(it answered 400\)/);
    expect(sendFault(null, "email")).toBe("No reason was kept.");
  });

  it("says where a domain stands", () => {
    const d: OpsOwnDomain = { id: "1", host: "ada.ng", primary: true, verified_at: "v", checked_at: "c", failing_since: null, unverified_at: null, created_at: "m" };
    expect(domainWords(d, time)).toBe("Works, checked at c");
    expect(domainWords({ ...d, failing_since: "f" }, time)).toContain("missing since at f");
    expect(domainWords({ ...d, verified_at: null, unverified_at: "u" }, time)).toBe("Stopped at u: its proof was gone");
    expect(domainWords({ ...d, verified_at: null }, time)).toBe("Added at m, and never shown to be theirs");
  });

  it("says why a form takes no answers", () => {
    const f: OpsFormState = { id: "1", public_id: "p", status: "live", environment: "prod", answers: 0, opens_at: null, closes_at: null, full: false, guarded_since: null, guarded_until: null, suspended_at: null };
    expect(formWords(f, now)).toBe("Open");
    expect(formWords({ ...f, full: true }, now)).toContain("all the answers");
    expect(formWords({ ...f, closes_at: "2026-12-01T00:00:00Z" }, now, time)).toContain("as it was set to");
    expect(formWords({ ...f, opens_at: "2027-01-01T00:00:00Z" }, now, time)).toMatch(/^Opens/);
  });

  it("finds a form's id in its address", () => {
    expect(formIn("https://forms.taskiem.com/f/abcdef123456?x=1")).toBe("abcdef123456");
    expect(formIn("https://forms.taskiem.com/embed/f/abcdef123456/")).toBe("abcdef123456");
    expect(formIn("a form")).toBe("");
  });

  it("says which device, and whether it is reached", () => {
    const d: OpsDevice = { tenant_id: null, business: null, kind: "fcm", platform: "android", created_at: "m", last_sent_at: null, last_ok_at: "k", failing_since: null, signed_in: true };
    expect(deviceWords(d, time)).toBe("The app on Android: last reached at k");
    expect(deviceWords({ ...d, kind: "webpush", tenant_id: "t", business: "Ada", failing_since: "f" }, time)).toBe("A browser, for Ada: not reached since at f");
    expect(deviceWords({ ...d, signed_in: false }, time)).toContain("signed out");
  });

  it("offers to unlock codes only when they are stuck", () => {
    const c = { what: "sign_in", via: "sms", at: "2026-12-28T11:50:00Z", expires_at: "", sends: 1, failures: 0, locked_until: null, used: false, stopped: false, went: true };
    expect(codesStuck([c], now)).toBe(false);
    expect(codesStuck([{ ...c, locked_until: "2026-12-28T12:30:00Z" }], now)).toBe(true);
    expect(codesStuck([{ ...c, sends: 5 }], now)).toBe(true);
    expect(codesStuck([{ ...c, sends: 5, at: "2026-12-28T09:00:00Z" }], now)).toBe(false);
    expect(codesStuck([{ ...c, what: "pin", locked_until: "2026-12-28T12:30:00Z" }], now)).toBe(false);
  });
});
