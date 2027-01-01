// A host typed for the list of addresses a workflow may call.

/** The host in what was typed or pasted: "https://Api.Shop.com/x" is api.shop.com. */
export const hostTyped = (typed: string): string =>
  typed
    .trim()
    .toLowerCase()
    .replace(/^[a-z]+:\/\//, "")
    .replace(/[/?#].*$/, "")
    .replace(/:\d+$/, "");

/** Why a host can never be called, or "": Taskiem calls public addresses
 * only, whatever the list says (engine/egress). The server decides. */
export function hostNever(host: string): string {
  const ip = /^(\d+)\.(\d+)\.\d+\.\d+$/.exec(host);
  const [a, b] = ip ? [Number(ip[1]), Number(ip[2])] : [-1, -1];
  const inside =
    (ip && (a === 0 || a === 10 || a === 127 || a >= 224 || (a === 100 && b >= 64 && b < 128) || (a === 169 && b === 254) || (a === 172 && b >= 16 && b < 32) || (a === 192 && b === 168))) ||
    /(^|\.)(localhost|local|internal|lan|intranet)$/.test(host);
  return inside ? `${host} is an address inside a network, not on the internet, so Taskiem can never call it. Ask whoever runs that system for its public address.` : "";
}
