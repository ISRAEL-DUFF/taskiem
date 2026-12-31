import { describe, expect, it } from "vitest";
import { fixFor, needsToShow, saidBeforePublish, stepsText, type ReadyNeed } from "./readiness";
import { roleLabel, roleName } from "../forms/RolePicker";

const need = (n: Partial<ReadyNeed>): ReadyNeed => ({
  kind: "connection",
  name: "main",
  connector: "paystack",
  service: "Paystack",
  problem: "missing",
  environment: "prod",
  steps: [{ id: "pay", name: "Pay the supplier" }],
  blocking: true,
  message: "Connect Paystack.",
  ...n,
});

describe("readiness", () => {
  it("offers the fix each need takes", () => {
    expect(fixFor(need({}))).toEqual({ kind: "connect", connector: "paystack", environment: "prod", name: "main", service: "Paystack" });
    // A step that names no connection gets the default name.
    expect(fixFor(need({ name: "" }))).toMatchObject({ kind: "connect", name: "main" });
    expect(fixFor(need({ problem: "ambiguous" }))).toEqual({ kind: "choose_connection", connector: "paystack", service: "Paystack" });
    expect(fixFor(need({ kind: "variable", name: "payout_note", blocking: false }))).toEqual({ kind: "set_variable", environment: "prod", name: "payout_note" });
    expect(fixFor(need({ kind: "secret", name: "api_key" }))).toEqual({ kind: "set_secret", environment: "prod", name: "api_key" });
    expect(fixFor(need({ name: "data_tables", connector: "xenibase", service: "Xenibase" }))).toEqual({ kind: "make_table", name: "" });
    expect(fixFor(need({ kind: "table", name: "leave_requests" }))).toEqual({ kind: "make_table", name: "leave_requests" });
    expect(fixFor(need({ kind: "role", name: "credit_officer", problem: "nobody" }))).toEqual({ kind: "give_role", role: "credit_officer" });
    // A business's saved thing the workflow reads: saved on the Saved page.
    expect(fixFor(need({ kind: "saved", name: "price-list" }))).toEqual({ kind: "save_thing", name: "price-list" });
    // A name no saved thing can have: its message only.
    expect(fixFor(need({ kind: "saved", name: "x", problem: "invalid" }))).toEqual({ kind: "none" });
    // A feature the service turns on for the business: nothing to do here but ask.
    expect(fixFor(need({ problem: "support", blocking: false, capability: "collect_transfer" }))).toEqual({ kind: "ask_support", service: "Paystack" });
  });

  it("shows production first, and dev's gaps only when asked", () => {
    const shown = needsToShow([
      need({ kind: "variable", name: "note", blocking: false, environment: "dev" }),
      need({ environment: "dev", blocking: false }),
      need({}),
    ]);
    expect(shown).toHaveLength(1);
    expect(shown[0]?.environment).toBe("prod");
    expect(needsToShow([need({ kind: "variable", name: "note", blocking: false, environment: "dev" })], true)).toHaveLength(1);
  });

  it("says before a publish what it does or lacks, not what blocks it or who was given a role", () => {
    const said = saidBeforePublish([
      need({}),
      need({ kind: "variable", name: "shop_code", blocking: false }),
      need({ kind: "variable", name: "shop_code", blocking: false, environment: "dev" }),
      need({ kind: "role", name: "approver", problem: "nobody", blocking: false }),
      need({ kind: "approval", name: "pay", problem: "ignored_no", blocking: false }),
      need({ kind: "host", name: "api.example.com", problem: "not_allowed", blocking: false }),
      need({ connector: "africastalking", problem: "unsent", blocking: false }),
    ]);
    expect(said.map((n) => `${n.kind}/${n.environment}`)).toEqual(["variable/prod", "approval/prod", "host/prod", "connection/prod"]);
    expect(fixFor(need({ kind: "host", name: "api.example.com", problem: "not_allowed" }))).toEqual({ kind: "allow_host", host: "api.example.com" });
  });

  it("names the steps", () => {
    expect(stepsText(need({}))).toBe("Pay the supplier");
    expect(stepsText(need({ steps: [{ id: "a", name: "" }, { id: "b", name: "B" }, { id: "c", name: "C" }] }))).toBe("a and 2 more");
    expect(stepsText(need({ steps: [] }))).toBe("");
  });
});

describe("roles", () => {
  it("makes a role's name from words", () => {
    expect(roleName("Head of credit")).toBe("head_of_credit");
    expect(roleName("  Payroll  approver! ")).toBe("payroll_approver");
    expect(roleName("2nd signatory")).toBe("r_2nd_signatory");
  });
  it("labels roles in words, with who holds them", () => {
    expect(roleLabel({ name: "credit_officer", builtin: false, holders: 2 })).toBe("credit officer (2)");
    expect(roleLabel({ name: "credit_officer", builtin: false, holders: 0 })).toBe("credit officer (nobody yet)");
    expect(roleLabel({ name: "owner", builtin: true, holders: 1 })).toBe("Owner (the business's owners)");
  });
});

describe("capability needs", () => {
  it("offers to connect any rail that can, or to choose among several", () => {
    const base = { kind: "connection" as const, name: "", environment: "prod", steps: [], blocking: true, message: "", capability: "pay_bank", rails: ["paystack", "iswallet"] };
    expect(fixFor({ ...base, problem: "missing" })).toEqual({ kind: "connect_rail", rails: ["paystack", "iswallet"], environment: "prod", name: "main" });
    expect(fixFor({ ...base, problem: "cannot", name: "sheets" })).toEqual({ kind: "connect_rail", rails: ["paystack", "iswallet"], environment: "prod", name: "sheets" });
    expect(fixFor({ ...base, problem: "ambiguous" }).kind).toBe("choose_connection");
  });
});
