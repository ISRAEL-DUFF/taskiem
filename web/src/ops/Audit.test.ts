import { readdirSync, readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { entryBusiness, KINDS } from "./Audit";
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

test("whatever goes on the platform's record, one of the searches finds", () => {
  const dir = (p: string) => new URL(`../../../${p}/`, import.meta.url);
  const go = ["api", "engine/ops", "engine/moneywatch"]
    .flatMap((p) => readdirSync(dir(p)).filter((f) => f.endsWith(".go") && !f.endsWith("_test.go")).map((f) => readFileSync(new URL(f, dir(p)), "utf8")))
    .join("\n");
  const actions = [
    ...go.matchAll(/(?:ops\.|\W)Audit(?:Tx)?\([^"\n]*(?:"[a-z:-]+"(?:\+\w+)?, )?"([a-z_]+\.[a-z_.]+)"/g),
    ...go.matchAll(/personAuditTx\([^"\n]*"([a-z_.]+)"/g),
    ...go.matchAll(/taskiem_audit_append\(\$1, 'person', \$2, '([a-z_.]+)'[^\n]*\n\s*ops\.PlatformChain/g),
  ].map((m) => m[1] ?? "");
  expect(actions.length).toBeGreaterThan(40);
  for (const a of ["you.bank_account.change", "account.delete", "operator.sign_in", "money.alarm.close"]) expect(actions).toContain(a);
  // One that ends in a dot is written with what was done put after it.
  const begins = KINDS.flatMap((k) => k.action.split(",")).filter(Boolean);
  expect([...new Set(actions)].filter((a) => !begins.some((b) => a.startsWith(b) || (a.endsWith(".") && b.startsWith(a))))).toEqual([]);
});
