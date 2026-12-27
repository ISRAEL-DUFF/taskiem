import { expect, test } from "vitest";
import { entryBusiness } from "./Audit";
import type { AuditEntry } from "./client";

const entry = (action: string, target: string, detail: Record<string, unknown> = {}): AuditEntry => ({ seq: 1, actor_type: "", actor_id: "", action, target, detail, at: "" });

test("the business an entry is about", () => {
  expect(entryBusiness(entry("ops.tenant.suspend", "b1"))).toBe("b1");
  expect(entryBusiness(entry("ops.report.action", "r1", { tenant: "b2" }))).toBe("b2");
  expect(entryBusiness(entry("catalogue.revoke", "x/y@1", { publisher_tenant: "b3" }))).toBe("b3");
  expect(entryBusiness(entry("ops.request.ask", "b4", { kind: "business.suspend" }))).toBe("b4");
  expect(entryBusiness(entry("ops.request.ask", "ada@x.test", { kind: "staff.invite" }))).toBeNull();
  expect(entryBusiness(entry("operator.add", "ada@x.test"))).toBeNull();
});
