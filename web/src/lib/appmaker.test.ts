import nodeCrypto from "node:crypto";
import { describe, expect, it } from "vitest";
import { commandLabel, commandNameFrom, formFields, formInput, handleFrom, homeChoices, problemsAt, problemTab, readPinKey, requestWords, tookWords, waitsWords, type AppDoc } from "./appmaker";

const doc: AppDoc = {
  app: "app/v1",
  handle: "gorro",
  name: "Gorro",
  about: "Savings",
  commands: [
    { name: "balance", about: "What you saved", answers_at_once: true },
    { name: "goal", about: "One goal", answers_at_once: true, input: { type: "object", properties: { goal: { type: "string", title: "Goal" } }, required: ["goal"] } },
    { name: "withdraw", about: "Take out" },
    { name: "branch", about: "Near you", workflow: "w1" },
  ],
};

describe("your app", () => {
  it("names things people type from their words", () => {
    expect(handleFrom("Gorro Savings Ltd.")).toBe("gorrosavingsltd");
    expect(commandNameFrom("Pay my school fees!")).toBe("pay-my-school-fees");
    expect(commandNameFrom("2 for 1")).toBe("for-1");
    expect(commandLabel({ name: "pay-fees" })).toBe("Pay fees");
  });
  it("offers as the home card only what reads and needs nothing", () => {
    const tools = [{ id: "w1", name: "Branch", command: "branch", reads: true }];
    expect(homeChoices(doc, tools).map((c) => c.name)).toEqual(["balance", "branch"]);
    expect(homeChoices(doc, []).map((c) => c.name)).toEqual(["balance"]);
  });
  it("keeps what a form says besides what the page shows", () => {
    const input = {
      type: "object",
      properties: { amount: { type: "integer", title: "How much", minimum: 100 }, day: { type: "string", format: "date", title: "Day" }, plan: { type: "string", title: "Plan", enum: ["A", "B"] } },
      required: ["amount"],
    };
    expect(formInput(formFields(input))).toEqual(input);
  });
  it("says a number is money, and takes it back, keeping its limits", () => {
    const [a] = formFields({ type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100 } } });
    if (!a) throw new Error("no field");
    expect(a.kind).toBe("number");
    const money = { type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100, "x-form": { unit: "naira" } } }, required: ["amount"] };
    expect(formInput([{ ...a, kind: "money", required: true }])).toEqual(money);
    const [b] = formFields(money);
    if (!b) throw new Error("no field");
    expect(b.kind).toBe("money");
    expect(formInput([b])).toEqual(money);
    expect(formInput([{ ...b, kind: "number", required: false }])).toEqual({ type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100 } } });
    expect(formInput([{ ...b, kind: "text", required: false }])).toEqual({ type: "object", properties: { amount: { type: "string", title: "How much" } } });
    expect(formInput([{ ...b, name: "", title: "Fee", kind: "money", raw: {} }])).toEqual({ type: "object", properties: { fee: { type: "number", title: "Fee", "x-form": { unit: "naira" } } }, required: ["fee"] });
  });
  it("names new fields, each its own, and drops what another kind had", () => {
    const [a] = formFields({ type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100 } } });
    if (!a) throw new Error("no field");
    const words = { ...a, kind: "text" as const };
    const more = { ...a, key: 99, name: "", title: "Amount", raw: {}, required: true };
    expect(formInput([words, more])).toEqual({
      type: "object",
      properties: { amount: { type: "string", title: "How much" }, amount_2: { type: "number", title: "Amount" } },
      required: ["amount_2"],
    });
    expect(formInput([])).toBeUndefined();
    // Not live yet: the name follows the words, so "Your PIN" put right is put right.
    expect(Object.keys(formInput([{ ...words, title: "Amount to save" }], false)?.properties ?? {})).toEqual(["amount_to_save"]);
    expect(Object.keys(formInput([{ ...words, title: "Amount to save" }])?.properties ?? {})).toEqual(["amount"]);
  });
  it("leads each problem to where it is mended", () => {
    const ps = [
      { path: "/commands/1/about", message: "a" },
      { path: "/commands/10/about", message: "b" },
    ];
    expect(problemsAt(ps, "/commands/1")).toHaveLength(1);
    expect(problemTab("/commands/1/about")).toBe("commands");
    expect(problemTab("/help/phone")).toBe("trust");
    expect(problemTab("/connection")).toBe("connection");
  });
  it("says things in words", () => {
    expect(tookWords(412)).toBe("0.4 seconds");
    expect(tookWords(2000)).toBe("2 seconds");
    expect(requestWords({ state: "done" })).toBe("Answered");
    expect(requestWords({ state: "done", trouble: "nonsense" })).toBe("Done, but its answer was not shown to them");
    expect(requestWords({ state: "trouble", trouble: "slow" })).toBe("Your system took too long");
    for (const state of ["needs", "waiting", "overdue", "paying"]) expect(requestWords({ state })).not.toBe(state);
    expect(waitsWords(["first", "protected"])).toBe("We look at this version because it is your first and its word looks like a well-known name.");
  });
});

describe("a company's public key", () => {
  it("is read from a PEM or a JWK, and the private half is refused", async () => {
    const { publicKey, privateKey } = nodeCrypto.generateKeyPairSync("ec", { namedCurve: "P-256" });
    const jwk = publicKey.export({ format: "jwk" });
    const want = { kty: "EC", crv: "P-256", x: jwk.x, y: jwk.y };
    expect(await readPinKey(publicKey.export({ format: "pem", type: "spki" }).toString())).toEqual(want);
    expect(await readPinKey(JSON.stringify(jwk))).toEqual(want);
    await expect(readPinKey(JSON.stringify(privateKey.export({ format: "jwk" })))).rejects.toThrow("private half");
    await expect(readPinKey(privateKey.export({ format: "pem", type: "pkcs8" }).toString())).rejects.toThrow("private half");
    await expect(readPinKey("hello")).rejects.toThrow("P-256");
  });
});
