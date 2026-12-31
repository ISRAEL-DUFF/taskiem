import { describe, expect, it } from "vitest";
import { faceClass, faceLetters, faceTint, titleClass } from "./face";

describe("a face with no photo", () => {
  it("has up to two letters", () => {
    expect(faceLetters("Bayo Rice Mills")).toBe("BR");
    expect(faceLetters("Sam")).toBe("SA");
    expect(faceLetters("tunde@demo.test")).toBe("TU");
    expect(faceLetters("A••• B•••")).toBe("AB");
    expect(faceLetters("Ọlá")).toBe("ỌL");
    expect(faceLetters("₦")).toBe("₦");
    expect(faceLetters("#")).toBe("#");
    expect(faceLetters("•••")).toBe("•");
    expect(faceLetters("")).toBe("");
  });

  it("keeps one of six colours for a name, however it is typed", () => {
    expect(faceTint("Ada Obi")).toBe(faceTint("  ada obi "));
    for (const n of ["Ada", "Bayo", "Kemi Alabi", "Mama Tunde's Market", "", "x".repeat(500)]) {
      expect(faceTint(n)).toBeGreaterThanOrEqual(0);
      expect(faceTint(n)).toBeLessThan(6);
    }
    // Worked out by hand: ("a" 97 * 31 + "b" 98) % 6.
    expect(faceTint("ab")).toBe(3105 % 6);
    expect(faceClass("ab", true)).toBe(`face f${3105 % 6} thing`);
  });
});

describe("a title's type", () => {
  it("is Inter's whole when DM Sans cannot write it", () => {
    expect(titleClass("Good morning, Ọlá")).toBe("title-plain");
    expect(titleClass("Good morning, Ada")).toBeUndefined();
    expect(titleClass(undefined)).toBeUndefined();
  });
});
