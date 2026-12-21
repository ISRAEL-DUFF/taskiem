import { beforeEach, describe, expect, it, vi } from "vitest";

const put = vi.fn();
const stepUpAssert = vi.fn();
vi.mock("../api", async () => {
  const real = await vi.importActual("../api");
  return { ...real, put: (...a: unknown[]) => put(...a) };
});
vi.mock("../passkeys", () => ({ stepUpAssert: (...a: unknown[]) => stepUpAssert(...a) }));

import { ApiError } from "../api";
import { asksOwnerMark, noMoneyAsk, noMoneyWords, putNoMoney, type NoMoneyMark } from "./noMoney";

const ledger: NoMoneyMark = { connector: "x_ledger", name: "Ledger", marked: false, holds: false, can_mark: true, hosts: ["ledger.example.com"], writes: ["post_entry"] };
const asked = () =>
  new ApiError(403, "Confirm with your passkey.", [], { code: "owner_marks", step_up: "required", methods: ["passkey"], operation: "connector.no_money", target: "t/x_ledger/abc/mark" });

describe("what the page says of a connector's mark", () => {
  it("says a connector not marked waits for an approval on each write", () => {
    expect(noMoneyWords(ledger)).toEqual({ state: "unmarked", says: "Each write waits for an approval, as a payment does. If it moves no money, an owner can say so." });
  });

  it("says a marked connector needs no approval, and that an owner still publishes", () => {
    const w = noMoneyWords({ ...ledger, marked: true, holds: true });
    expect(w.state).toBe("marked");
    expect(w.says).toContain("need no approval");
    expect(w.says).toContain("an owner still publishes");
  });

  it("says a connector that changed since it was marked waits again", () => {
    const w = noMoneyWords({ ...ledger, marked: true, holds: false });
    expect(w.state).toBe("changed");
    expect(w.says).toContain("until an owner marks it again");
  });

  it("gives the server's reason for one that is never marked", () => {
    const w = noMoneyWords({ ...ledger, can_mark: false, reason: "Ledger may reach a payment provider (api.korapay.com), so its writes always wait for an approval." });
    expect(w).toEqual({ state: "never", says: "Ledger may reach a payment provider (api.korapay.com), so its writes always wait for an approval." });
  });

  it("says a connector that only reads waits for nothing", () => {
    expect(noMoneyWords({ ...ledger, writes: [] }).says).toBe("It only reads, so nothing waits for an approval.");
  });

  it("asks the owner with what the word covers", () => {
    const ask = noMoneyAsk(ledger);
    expect(ask).toContain("Ledger moves no money");
    expect(ask).toContain("post_entry");
    expect(ask).toContain("ledger.example.com");
    expect(ask).toContain("will need your word again");
  });
});

describe("marking a connector", () => {
  beforeEach(() => {
    put.mockReset();
    stepUpAssert.mockReset();
  });

  it("asks the owner's passkey for what the server names, and sends the change again with it", async () => {
    put.mockRejectedValueOnce(asked()).mockResolvedValueOnce({ ...ledger, marked: true, holds: true });
    stepUpAssert.mockResolvedValue({ id: "cred" });
    const out = await putNoMoney("x_ledger", true);
    expect(stepUpAssert).toHaveBeenCalledWith("connector.no_money", "t/x_ledger/abc/mark");
    expect(put).toHaveBeenNthCalledWith(1, "/v1/connectors/x_ledger/no-money", { marked: true });
    expect(put).toHaveBeenNthCalledWith(2, "/v1/connectors/x_ledger/no-money", { marked: true, passkey: { id: "cred" } });
    expect(out.holds).toBe(true);
  });

  it("gives anyone else the refusal as it is, and asks for no passkey", async () => {
    const refused = new ApiError(403, "Only an owner says a connector moves no money, confirming with a passkey on the web or in the app.");
    put.mockRejectedValueOnce(refused);
    await expect(putNoMoney("x_ledger", true)).rejects.toBe(refused);
    expect(stepUpAssert).not.toHaveBeenCalled();
  });

  it("does not ask an owner with no passkey for one", async () => {
    const none = new ApiError(403, "Add a passkey under Account first: saying a connector moves no money needs one.", [], {
      code: "owner_marks",
      step_up: "required",
      methods: [],
      operation: "connector.no_money",
      target: "t/x_ledger/abc/mark",
    });
    expect(asksOwnerMark(none)).toBe(false);
    put.mockRejectedValueOnce(none);
    await expect(putNoMoney("x_ledger", true)).rejects.toBe(none);
    expect(stepUpAssert).not.toHaveBeenCalled();
  });

  it("leaves a refusal for another reason alone", () => {
    expect(asksOwnerMark(new ApiError(409, "reaches a payment provider", [], { code: "reaches_payment" }))).toBe(false);
    expect(asksOwnerMark(new Error("offline"))).toBe(false);
    expect(asksOwnerMark(asked())).toBe(true);
  });
});
