import { describe, expect, it } from "vitest";
import { hostNever, hostTyped } from "./hosts";

describe("a host for the list of addresses a workflow may call", () => {
  it("reads the host out of a pasted address", () => {
    expect(["https://Api.Shop.com/v1?x=1", " api.shop.com:8443 ", "*.shop.com"].map(hostTyped)).toEqual(["api.shop.com", "api.shop.com", "*.shop.com"]);
  });
  it("says at once which can never be called", () => {
    for (const h of ["127.0.0.1", "10.0.0.5", "172.20.1.1", "192.168.1.10", "169.254.169.254", "localhost", "till.local", "db.internal"]) expect(hostNever(h)).toContain("can never call");
    for (const h of ["api.shop.com", "8.8.8.8", "172.32.0.1", "*.shop.com", "local.ng"]) expect(hostNever(h)).toBe("");
  });
});
