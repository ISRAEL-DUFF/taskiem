// Reading a photo's text on the person's own device (I2; the app does the
// same with ML Kit, I1): Tesseract.js in a worker, its files served by
// Taskiem itself from /ocr/<versions> (web/scripts/ocr-assets.mjs; the
// folder is named by the exact versions, scripts/ocr-version.mjs, as the
// server keeps them a year without asking again), so the photo is sent
// nowhere to be read here; only one this cannot read goes on to
// Taskiem's AI (photoAI.ts). Only the words go to the readers
// (POST /v1/payments/read, /v1/payment-batches/read, /v1/me/saved/read)
// with from: "photo". Loaded only when someone asks for it.

/** e.g. "/ocr/7.0.0-core7.0.0-eng1.0.0", from the Vite config. */
export const ocrBase: string = __OCR_BASE__;
const base = ocrBase;

/** Reads the text in an image file, line by line. Swappable in tests. */
export type PhotoTextReader = (file: Blob) => Promise<string>;

/** Tesseract.js, loaded on first use and kept for the page's life. */
let worker: Promise<{ recognize: (f: Blob) => Promise<{ data: { text: string } }> }> | null = null;

const tesseract: PhotoTextReader = async (file) => {
  if (!worker) {
    worker = import("tesseract.js").then(({ createWorker }) =>
      createWorker("eng", 1, {
        workerPath: `${base}/worker.min.js`,
        corePath: base,
        langPath: base,
        gzip: true,
        workerBlobURL: false,
      }),
    );
    worker.catch(() => {
      worker = null;
    });
  }
  const w = await worker;
  const { data } = await w.recognize(file);
  return data.text;
};

let reader: PhotoTextReader = tesseract;

/** The short side a photo is read at, at most: a camera's full size is
 * slower to read and no clearer, and a screenshot stays as it is. */
export const READ_SIDE = 1200;

/** A photo made ready to be read here: no larger than READ_SIDE, and in
 * grey when asked; null when it is fine as it is, or cannot be drawn. */
async function readyToRead(photo: Blob, grey: boolean): Promise<Blob | null> {
  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(photo);
  } catch {
    return null;
  }
  try {
    const scale = Math.min(1, READ_SIDE / Math.min(bitmap.width, bitmap.height));
    if (scale === 1 && !grey) return null;
    const canvas = document.createElement("canvas");
    canvas.width = Math.max(1, Math.round(bitmap.width * scale));
    canvas.height = Math.max(1, Math.round(bitmap.height * scale));
    const g = canvas.getContext("2d");
    if (!g) return null;
    g.fillStyle = "#fff";
    g.fillRect(0, 0, canvas.width, canvas.height);
    g.imageSmoothingQuality = "high";
    g.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    if (grey) {
      // By hand: not every browser has a canvas filter.
      const px = g.getImageData(0, 0, canvas.width, canvas.height);
      const d = px.data;
      for (let i = 0; i < d.length; i += 4) d[i] = d[i + 1] = d[i + 2] = 0.299 * (d[i] ?? 0) + 0.587 * (d[i + 1] ?? 0) + 0.114 * (d[i + 2] ?? 0);
      g.putImageData(px, 0, 0);
    }
    return await new Promise<Blob | null>((ok) => canvas.toBlob(ok, "image/png"));
  } catch {
    return null;
  } finally {
    bitmap.close?.();
  }
}

/** Whether words hold ten digits together, as an account number is. */
const tenDigits = (words: string) => /(^|[^\d])\d(?:[ -]?\d){9}(?!\d)/m.test(words);

/** The text in a photo, read on this device: lines trimmed, blank ones
 * dropped. With no account number in it, it is read once more in grey,
 * which finds the words on a coloured sign or sticker. */
export async function readPhotoText(file: Blob): Promise<string> {
  const words = tidyLines(await reader((await readyToRead(file, false)) ?? file));
  if (tenDigits(words)) return words;
  const grey = await readyToRead(file, true);
  if (!grey) return words;
  const again = tidyLines(await reader(grey));
  return tenDigits(again) || !words ? again : words;
}

/** A photo's text as it is read on: lines trimmed, blank ones dropped. */
export function tidyLines(text: string): string {
  return text
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean)
    .join("\n");
}

/** A list where each person takes the same few lines, such as a name, then
 * a number, then a bank, with each person put on one line, as the list is
 * read. Words laid out any other way stay as they are. */
export function onePersonALine(words: string): string {
  const lines = tidyLines(words).split("\n");
  const numbers = lines.flatMap((l, i) => (/^[\d -]+$/.test(l) && l.replace(/\D/g, "").length === 10 ? [i] : []));
  const each = lines.length / numbers.length;
  if (numbers.length === 0 || !Number.isInteger(each) || each < 2 || each > 4) return words;
  const at = numbers[0] ?? 0;
  if (at >= each || numbers.some((n, i) => n !== at + i * each)) return words;
  // Another line with a whole account number in it is somebody of its own.
  if (lines.some((l, i) => !numbers.includes(i) && tenDigits(l))) return words;
  return numbers.map((_, i) => lines.slice(i * each, (i + 1) * each).join(", ")).join("\n");
}

/** For tests: read photos with this instead. */
export function setPhotoTextReader(r: PhotoTextReader | null) {
  reader = r ?? tesseract;
}

/** The words under a photo's button, where Taskiem's AI may read what this
 * device cannot (photoAI.ts aiOn); else [readHereOnly]. */
export const readOnDevice = "What this device can't read, Taskiem's AI may. The photo is not kept.";
export const readHereOnly = "Read on this device only. The photo is not sent or kept.";
