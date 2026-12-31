import { describe, expect, it } from "vitest";
import { ApiError } from "../api";
import { termsChanged, termsShown } from "./terms";

const terms = { url: "https://taskiem.test/terms", terms_version: "2027-01-15", privacy_version: "2026-10-01" };

describe("answering the terms", () => {
  it("sends the versions shown, and none when none were", () => {
    expect(termsShown(terms)).toEqual({ terms_version: "2027-01-15", privacy_version: "2026-10-01" });
    expect(termsShown(undefined)).toEqual({});
  });
  it("reads the new ones from a refusal, and only from that", () => {
    expect(termsChanged(new ApiError(409, "changed", [], { terms_changed: true, terms }))).toEqual(terms);
    expect(termsChanged(new ApiError(409, "that email already has an account"))).toBeUndefined();
    expect(termsChanged(new Error("offline"))).toBeUndefined();
  });
});
