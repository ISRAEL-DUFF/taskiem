/** A blob as a data: address. Not a blob: one: the console's Content
 * Security Policy allows only data: images besides its own. */
export function dataURL(b: Blob, wrong = "The QR code could not be read."): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(String(r.result));
    r.onerror = () => reject(r.error ?? new Error(wrong));
    r.readAsDataURL(b);
  });
}
