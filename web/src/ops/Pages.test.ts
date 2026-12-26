import { describe, expect, it } from "vitest";
import { tenantKind } from "./Pages";

describe("tenantKind", () => {
  it("names a person's money space a personal wallet, never a business", () => {
    expect(tenantKind("personal")).toBe("Personal wallet");
    expect(tenantKind("business")).toBe("Business");
    expect(tenantKind("workflows")).toBe("Workflows");
  });
});
