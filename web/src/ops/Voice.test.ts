import { describe, expect, it } from "vitest";
import { seconds, share } from "./Voice";

describe("the Voice page's figures", () => {
  it("says a time in seconds, and a dash for none", () => {
    expect(seconds(2600)).toBe("2.6 s");
    expect(seconds(0)).toBe("0.0 s");
    expect(seconds(null)).toBe("—");
  });
  it("says a share, never 0% of something that happened", () => {
    expect(share(0, 0)).toBe("—");
    expect(share(0, 500)).toBe("0%");
    expect(share(1, 500)).toBe("under 1%");
    expect(share(25, 500)).toBe("5%");
  });
});
