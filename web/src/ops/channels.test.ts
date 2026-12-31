import { describe, expect, test } from "vitest";
import { channelBadge, channelsToLookAt, channelSummary, channelWords, money, numberState } from "./channels";
import type { OpsChannel, OpsWANumber } from "./client";

const c = (over: Partial<OpsChannel>): OpsChannel => ({ channel: "whatsapp", label: "WhatsApp", main: true, state: "ok", since: null, sending: false, balance_low: false, checked_at: null, ok_at: null, sent_at: null, came_at: null, off_at: null, ...over });
const since = "2026-12-28T10:00:00Z";

describe("message channels", () => {
  test("the ones that are down come first, those most messages go by before others", () => {
    const list = [
      c({ channel: "telegram", main: false, state: "down", since }),
      c({ channel: "sms_termii", state: "look", balance_low: true }),
      c({}),
      c({ channel: "email", state: "gone", since }),
      c({ channel: "slack", main: false, state: "off" }),
    ];
    expect(channelsToLookAt(list).map((x) => x.channel)).toEqual(["email", "telegram", "sms_termii"]);
  });

  test("one line says it all", () => {
    expect(channelSummary([])).toBe("No channel has been checked here yet.");
    expect(channelSummary([c({}), c({ state: "off" })])).toBe("Every channel works.");
    expect(channelSummary([c({ state: "look", note: "its quality is low" })])).toBe("Every channel works, and 1 has something to look at.");
    expect(channelSummary([c({ state: "down" })])).toBe("WhatsApp is down.");
    expect(channelSummary([c({ state: "down" }), c({ label: "Email", state: "gone" })])).toBe("2 channels are down: WhatsApp, Email.");
  });

  test("what is wrong is said in words", () => {
    expect(channelWords(c({ state: "down", since }))).toMatch(/^It has not answered since /);
    expect(channelWords(c({ state: "down", since, sending: true }))).toContain("refused every message");
    expect(channelWords(c({ state: "gone", since }))).toContain("no longer set up on the server");
    expect(channelWords(c({ state: "look", balance_low: true }))).toContain("running out");
    expect(channelWords(c({ state: "look", note: "2 message templates are not submitted to Meta" }))).toBe("2 message templates are not submitted to Meta.");
    expect(channelBadge(c({ state: "gone" }))).toEqual({ text: "Not set up", tone: "danger" });
  });

  test("money left is in the provider's own money", () => {
    expect(money(c({ balance: 1785.5, currency: "NGN" }))).toBe("₦1,785.50");
    expect(money(c({ balance: 12, currency: "KES" }))).toBe("KES 12.00");
    expect(money(c({}))).toBe("");
  });

  test("a business's number says how Meta sees it", () => {
    const n = (over: Partial<OpsWANumber>): OpsWANumber => ({ tenant_id: "t", business: "B", number: "+234", own_app: false, connected_at: since, checked_at: since, ok_at: since, error: null, quality: "green", status: "CONNECTED", approved: 0, templates: 0, sent: 0, stopped_at: null, stopped_by: null, stop_reason: null, asked: false, ...over });
    expect(numberState(n({})).text).toBe("Working");
    expect(numberState(n({ checked_at: null, status: null })).text).toBe("Not checked yet");
    expect(numberState(n({ status: "RATE_LIMITED" }))).toEqual({ text: "Rate limited", tone: "danger" });
    expect(numberState(n({ quality: "RED" })).text).toBe("Poor quality");
    // Support is told that there is an error, not which.
    expect(numberState(n({ error: "" })).text).toBe("Does not work");
    expect(numberState(n({ stopped_at: since, error: "x" })).text).toBe("Switched off");
  });
});
