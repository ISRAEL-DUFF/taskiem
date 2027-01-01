import { describe, expect, it } from "vitest";
import { retitle, tableProblem, tablesToSave, tableTroubles, workflowID } from "./aitables";

describe("workflowID", () => {
  it("makes a short camel-case id from a name, or a sentence", () => {
    expect(workflowID("Leave request")).toBe("wf_leaveRequest");
    expect(workflowID("A leave request form for staff: name, start date")).toBe("wf_aLeaveRequestForm");
    expect(workflowID("PAYROLL run 2026")).toBe("wf_payrollRun2026");
    expect(workflowID("!!!")).toBe("wf_workflow");
    expect(workflowID("x".repeat(60)).length).toBe(43);
  });
});

describe("tables", () => {
  const leave = {
    name: "leave",
    title: "Leave",
    columns: [
      { name: "name", title: "Name", type: "text", required: true },
      { name: "start_date", title: "Start", type: "date", required: false },
    ],
  };
  it("checks a reviewed table as the server will", () => {
    expect(tableProblem(leave)).toBe("");
    expect(tableProblem({ ...leave, name: "Leave Days" })).toMatch(/table name/);
    expect(tableProblem({ ...leave, columns: [] })).toMatch(/at least one column/);
    expect(tableProblem({ ...leave, columns: [{ name: "id", title: "", type: "text", required: false }] })).toMatch(/already/);
    const name = { name: "name", title: "Name", type: "text", required: true };
    expect(tableProblem({ ...leave, columns: [name, name] })).toMatch(/twice/);
    expect(tableProblem({ ...leave, columns: [{ name: "days", title: "", type: "float", required: false }] })).toMatch(/unknown type/);
  });
  it("takes a column as a person types it, and keeps the names the draft's steps read", () => {
    const more = { ...leave, columns: [...leave.columns, { name: "", title: "", type: "phone", required: false, added: true }] };
    expect(tableProblem(more)).toBe("Give each column a name, or remove it.");
    const named = { ...more, columns: retitle(more, 2, "Phone No") };
    expect(named.columns[2]).toMatchObject({ name: "phone_no", title: "Phone No" });
    expect(tableProblem(named)).toBe("");
    expect(retitle(leave, 1, "First day")[1]).toMatchObject({ name: "start_date", title: "First day" });
    expect(tablesToSave([{ ...named, create: true }])[0]?.columns[2]).toEqual({ name: "phone_no", title: "Phone No", type: "phone", required: false });
  });
  it("sends only the ticked tables, without the tick", () => {
    const out = tablesToSave([{ ...leave, create: true }, { ...leave, name: "other", create: false }]);
    expect(out).toEqual([leave]);
  });
  it("shows the results that need the person", () => {
    expect(
      tableTroubles([
        { name: "a", status: "created" },
        { name: "b", status: "exists" },
        { name: "c", status: "failed", error: "x" },
        { name: "d", status: "skipped" },
      ]).map((r) => r.name),
    ).toEqual(["c", "d"]);
  });
});
