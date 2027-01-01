import { describe, expect, it } from "vitest";
import { passkeyProblem } from "./passkeys";

describe("passkeyProblem", () => {
  it("never shows the browser's own technical words", () => {
    const raw = "Resident credentials or empty 'allowCredentials' lists are not supported at this time.";
    const said = passkeyProblem(new DOMException(raw, "NotSupportedError"));
    expect((said as Error).message).not.toContain("allowCredentials");
    expect((said as Error).message).toMatch(/^[A-Z].*\.$/);
  });
});
