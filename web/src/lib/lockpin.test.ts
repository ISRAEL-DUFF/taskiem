import crypto from "node:crypto";
import { describe, expect, it } from "vitest";
import { lockPin, type PinKey } from "./lockpin";

/** What a company does with one: the Node on the developer page. */
function openPin(jwe: string, priv: crypto.KeyObject, request: string): string {
  const [head = "", , iv = "", body = "", tag = ""] = jwe.split(".");
  const h = JSON.parse(Buffer.from(head, "base64url").toString()) as { apv: string; epk: crypto.JsonWebKey };
  if (Buffer.from(h.apv, "base64url").toString() !== request) throw new Error("not for this request");
  const z = crypto.diffieHellman({ privateKey: priv, publicKey: crypto.createPublicKey({ key: h.epk, format: "jwk" }) });
  const n = (v: number) => {
    const b = Buffer.alloc(4);
    b.writeUInt32BE(v);
    return b;
  };
  const part = (s: string) => Buffer.concat([n(Buffer.byteLength(s)), Buffer.from(s)]);
  const key = crypto
    .createHash("sha256")
    .update(Buffer.concat([n(1), z, part("A256GCM"), n(0), part(request), n(256)]))
    .digest();
  const d = crypto.createDecipheriv("aes-256-gcm", key, Buffer.from(iv, "base64url"));
  d.setAAD(Buffer.from(head));
  d.setAuthTag(Buffer.from(tag, "base64url"));
  return (JSON.parse(Buffer.concat([d.update(Buffer.from(body, "base64url")), d.final()]).toString()) as { pin: string }).pin;
}

describe("a company's PIN", () => {
  it("opens at the company, for that request, and says nothing on the way", async () => {
    const { publicKey, privateKey } = crypto.generateKeyPairSync("ec", { namedCurve: "P-256" });
    const key = publicKey.export({ format: "jwk" }) as unknown as PinKey;
    const jwe = await lockPin("4821", key, "kid1", "req_a_2");
    expect(openPin(jwe, privateKey, "req_a_2")).toBe("4821");
    expect(() => openPin(jwe, privateKey, "req_a_3")).toThrow();
    // The shape the server asks for (engine/bizapps/pin.go).
    expect(jwe).toMatch(/^[\w-]+\.\.[\w-]{16}\.[\w-]+\.[\w-]{22}$/);
    expect(await lockPin("4821", key, "kid1", "req_a_2")).not.toBe(jwe);
  });
});
