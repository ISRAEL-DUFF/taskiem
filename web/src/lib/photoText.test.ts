import { afterEach, describe, expect, it, vi } from "vitest";
import { createRequire } from "node:module";
import { ocrBase, onePersonALine, readPhotoText, setPhotoTextReader } from "./photoText";

describe("a photo's text", () => {
  afterEach(() => {
    setPhotoTextReader(null);
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("is read by the reader put in, its lines trimmed and blank ones dropped", async () => {
    const seen: Blob[] = [];
    setPhotoTextReader(async (f) => {
      seen.push(f);
      return "  Chidi Okeke \r\n\n 0123456789  \n   \nGTBank\n";
    });
    const photo = new Blob(["not a real photo"], { type: "image/png" });
    expect(await readPhotoText(photo)).toBe("Chidi Okeke\n0123456789\nGTBank");
    expect(seen).toEqual([photo]);
  });

  /** A browser that draws: a photo w by h, drawn as a PNG that says how. */
  const drawing = (w: number, h: number) => {
    vi.stubGlobal("createImageBitmap", async () => ({ width: w, height: h, close: () => {} }));
    let grey = false;
    const g = { fillRect() {}, drawImage() {}, getImageData: () => ({ data: new Uint8ClampedArray([200, 10, 10, 255]) }), putImageData: (p: { data: Uint8ClampedArray }) => (grey = p.data[0] === p.data[1]) };
    vi.stubGlobal("document", { createElement: () => {
      const c = { width: 0, height: 0, getContext: () => ((grey = false), g), toBlob: (ok: (b: Blob) => void) => ok(new Blob([], { type: `image/${grey ? "grey" : "colour"}-${c.width}x${c.height}` })) };
      return c;
    } });
  };

  it("is read from a smaller copy of a camera's photo, once when its account number is found", async () => {
    drawing(3000, 4000);
    const seen: string[] = [];
    setPhotoTextReader(async (f) => (seen.push(f.type), "GTBank\n0123 456 789"));
    expect(await readPhotoText(new Blob([], { type: "image/jpeg" }))).toBe("GTBank\n0123 456 789");
    expect(seen).toEqual(["image/colour-1200x1600"]);
  });

  it("is read again in grey when no account number was found, and those words kept only with one in them", async () => {
    drawing(1080, 2400);
    const seen: string[] = [];
    setPhotoTextReader(async (f) => (seen.push(f.type), f.type.includes("grey") ? "PAY HERE\n8123456789" : "~"));
    expect(await readPhotoText(new Blob([], { type: "image/png" }))).toBe("PAY HERE\n8123456789");
    // A screenshot is not made smaller.
    expect(seen).toEqual(["image/png", "image/grey-1080x2400"]);
    setPhotoTextReader(async (f) => (f.type.includes("grey") ? "H4ppy" : "Happy birthday"));
    expect(await readPhotoText(new Blob([], { type: "image/png" }))).toBe("Happy birthday");
  });

  it("is empty for a photo with no words", async () => {
    setPhotoTextReader(async () => " \n \n");
    expect(await readPhotoText(new Blob([]))).toBe("");
  });

  it("loads its files from a folder named by the exact Tesseract.js version, so a year's cache never serves an old worker", () => {
    const tesseract = (createRequire(import.meta.url)("tesseract.js/package.json") as { version: string }).version;
    expect(ocrBase).toMatch(/^\/ocr\/[0-9][0-9A-Za-z.+-]*$/);
    expect(ocrBase.startsWith(`/ocr/${tesseract}-core`)).toBe(true);
  });
});

describe("onePersonALine", () => {
  it("puts a person written on three lines on one", () => {
    expect(onePersonALine("Ada Obi\n0123456789\nGTBank\nMusa Ali\n0223456789\nZenith")).toBe("Ada Obi, 0123456789, GTBank\nMusa Ali, 0223456789, Zenith");
  });
  it("leaves any other layout as it is", () => {
    for (const w of ["Ada Obi 0123456789 GTB\nMusa Ali 0223456789 Zenith", "Pay these\nAda Obi\n0123456789\nGTBank\nMusa\n0223456789\nZenith", "Ada Obi"]) expect(onePersonALine(w)).toBe(w);
  });
});
