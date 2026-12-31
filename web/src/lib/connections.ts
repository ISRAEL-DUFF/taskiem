// Connecting by OAuth (decision 0034): what the Connections page reads
// from the URL when the provider sends the browser back, and which fields
// a linked connection is still missing.
import type { AuthField, ConnectorInfo } from "../api";

/** What the OAuth callback sent the browser back with: the new
 * connection's id, or what went wrong, in words for the person. */
export function linkResult(search: string): { linked?: string; error?: string } {
  const q = new URLSearchParams(search);
  const linked = q.get("linked");
  const error = q.get("error");
  if (linked) return { linked };
  if (error) return { error };
  return {};
}

/** The connector's auth fields a saved connection may still want: for one
 * linked by OAuth, the optional ones the token does not fill (Xenibase:
 * the secret key and data API URL); for any other, the optional secret
 * its webhook is checked with, which the service gives only once it has
 * the connection's address (Moniepoint POS). */
export function fieldsToComplete(c: ConnectorInfo | undefined): ConnectorInfo["auth"]["fields"] {
  if (!c?.auth.fields) return [];
  if (!c.auth.oauth2) return c.auth.fields.filter((f) => f.required === false && f.secret && !f.generate && f.key.startsWith("webhook_"));
  // A grant with a refresh token (Google) is complete as it is.
  if (Object.values(c.auth.oauth2.fields_from_token ?? {}).includes("refresh_token")) return [];
  const filled = filledFields(c);
  return c.auth.fields.filter((f) => f.required === false && !filled.has(f.key) && f.generate !== "webhook_token");
}

/** The button that opens them: "Set webhook secret", or "Add fields". */
export const completeLabel = (c: ConnectorInfo | undefined) => {
  const [f, ...more] = fieldsToComplete(c) ?? [];
  return !f || more.length > 0 || c?.auth.oauth2 ? "Add fields" : `Set ${f.label.charAt(0).toLowerCase()}${f.label.slice(1)}`;
};

/** The fields signing in, or Taskiem's app there, fills. */
function filledFields(c: ConnectorInfo | undefined): Set<string> {
  const o = c?.auth.oauth2;
  return new Set([...Object.keys(o?.fields_from_token ?? {}), ...Object.keys(o?.platform_client_fields ?? {}), ...(o?.linked_fields ?? [])]);
}

/** The fields of a connection made with a key that a person may change
 * later, the optional ones they left out included (Change the key). */
export function keyFields(c: ConnectorInfo | undefined): AuthField[] {
  const { main, more } = splitFields(c);
  return [...main, ...more];
}

/** Whether a service is connected only by signing in: what it is kept
 * with is Taskiem's or the service's own, never a person's to paste. */
export const signsInOnly = (c: ConnectorInfo | undefined): boolean => c?.auth.type === "oauth2";

/** Whether Taskiem can ask the service if the details are right, before
 * saving them and with Check. */
export const canCheck = (c: ConnectorInfo | undefined): boolean => !!c?.auth.test?.action;

/** Whether a saved connection's details were never checked: a pasted key
 * for a service Taskiem cannot ask (OPay). Signing in is its own check. */
export const unchecked = (c: ConnectorInfo | undefined, authType: string): boolean => !!c && needsConnection(c) && authType !== "oauth2" && !canCheck(c);

/** The active connections there already are to a service: another one
 * makes a choice every step that names none then waits for. */
export function alreadyConnected<T extends { connector: string; environment: string; status: string; platform?: string }>(conns: T[], connector: string, environment: string): T[] {
  return conns.filter((x) => x.connector === connector && x.environment === environment && x.status === "active" && !x.platform);
}

/** Whether a step using the connector needs a connection: not for one
 * without auth, like Taskiem's own notify ("Tell me"). As readiness
 * decides it on the server. */
export function needsConnection(c: ConnectorInfo): boolean {
  return c.auth.type !== "" && c.auth.type !== "none";
}

/** The connector a connection was made with, by its id (connections name
 * the id, connectors their `id@major` ref). */
export function connectorOf(connectors: ConnectorInfo[] | undefined, id: string): ConnectorInfo | undefined {
  return connectors?.find((c) => c.id === id);
}

/**
 * The choices a connector offers (live, test), in order: its modes when
 * they are hosts (iswallet, Payrolla), else what its keys' starts say.
 * A host mode this Taskiem has no address for is not available.
 */
export function modesOf(c: ConnectorInfo | undefined): { mode: string; label: string; available: boolean }[] {
  if (c?.auth.modes?.length) return c.auth.modes.map((m) => ({ mode: m.mode, label: m.label, available: !!m.base_url }));
  const out: { mode: string; label: string; available: boolean }[] = [];
  for (const f of c?.auth.fields ?? []) {
    for (const p of f.prefixes ?? []) {
      if (p.mode && !out.some((m) => m.mode === p.mode)) out.push({ mode: p.mode, label: p.label ?? p.mode, available: true });
    }
  }
  return out;
}

/**
 * What is wrong with a pasted value, in plain words, as the server checks
 * it (connector.AuthField.CheckValue): a refused start, a key for the other
 * mode, or one that does not start as the field's do. "" when it looks right.
 */
export function keyProblem(f: AuthField, value: string, mode = ""): string {
  const v = value.trim();
  if (!v) return "";
  for (const r of f.refuse ?? []) if (v.startsWith(r.prefix)) return r.message;
  const prefixes = f.prefixes ?? [];
  if (prefixes.length === 0) return "";
  let other: (typeof prefixes)[number] | undefined;
  for (const p of prefixes) {
    if (!v.startsWith(p.prefix)) continue;
    if (!mode || !p.mode || p.mode === mode) return "";
    other = p;
  }
  const label = f.label.toLowerCase();
  if (other) {
    const want = (prefixes.find((p) => p.mode === mode)?.label ?? mode).toLowerCase();
    const got = (other.label ?? other.mode ?? "").toLowerCase();
    return `that is a ${got} ${label}, but you chose ${want}; copy the ${want} ${label} instead`;
  }
  const starts = prefixes.filter((p) => !mode || !p.mode || p.mode === mode).map((p) => p.prefix);
  return `that does not look like your ${label}: it starts with ${starts.join(" or ")}`;
}

/** Fields a connection can be saved without, which its service still needs
 * for something (Remita: one key for transfers, two for invoices; SFTP: a
 * password or a private key): shown with the required ones, and not said
 * to be optional. mobile/lib/chat/connect.dart keeps the same list. */
const SHOWN: Record<string, string[]> = {
  remita: ["secret_key", "merchant_id", "api_key"],
  sftp: ["password", "private_key", "host_key"],
  postgres: ["password"],
  mysql: ["password"],
  googlesheets: ["service_account_json"],
  gmail: ["service_account_json", "subject"],
};

/** Whether a field says "(optional)". */
export const saysOptional = (c: ConnectorInfo | undefined, f: AuthField): boolean => f.required === false && !(SHOWN[c?.id ?? ""] ?? []).includes(f.key);

/** Fields shown first (required) and under More options (optional). A
 * field the server makes (generate: webhook_token) is never shown: nobody
 * types it, and the server refuses one that is given. */
export function splitFields(c: ConnectorInfo | undefined): { main: AuthField[]; more: AuthField[] } {
  // An optional field that connecting in one step fills (Payrolla's
  // tokens, Taskiem's app, the company) is nobody's to type.
  const filled = filledFields(c);
  const fields = (c?.auth.fields ?? []).filter((f) => f.generate !== "webhook_token" && !(f.required === false && filled.has(f.key)));
  let main = fields.filter((f) => !saysOptional(c, f));
  let more = fields.filter((f) => saysOptional(c, f));
  // A connector whose key is optional only because it can be connected in
  // one step instead (Payrolla) still shows the key first.
  if (main.length === 0 && more.length > 0 && c?.auth.oauth2) [main, more] = [more.slice(0, 1), more.slice(1)];
  return { main, more };
}

/** A webhook address carrying the token Taskiem made for a connection just
 * saved (POST /v1/connections, webhooks): shown once, to paste into the
 * provider's dashboard. */
export interface ConnectionWebhook {
  trigger: string;
  title: string;
  url: string;
  where: string;
}

/**
 * Makes an RSA key pair in the browser for a provider that authenticates
 * with RSA (OPay Business, `generate: rsa_key_pair`): the private key as a
 * PKCS #8 PEM block, kept as the connection's value, and the public key as
 * a PEM block to paste into the provider's dashboard. OPay documents
 * 1024-bit keys.
 */
export async function generateRsaKeyPair(bits = 1024): Promise<{ privatePem: string; publicPem: string }> {
  const pair = await crypto.subtle.generateKey(
    { name: "RSASSA-PKCS1-v1_5", modulusLength: bits, publicExponent: new Uint8Array([1, 0, 1]), hash: "SHA-256" },
    true,
    ["sign", "verify"],
  );
  const priv = await crypto.subtle.exportKey("pkcs8", pair.privateKey);
  const pub = await crypto.subtle.exportKey("spki", pair.publicKey);
  return { privatePem: pemBlock("PRIVATE KEY", priv), publicPem: pemBlock("PUBLIC KEY", pub) };
}

function pemBlock(label: string, der: ArrayBuffer): string {
  let bin = "";
  for (const b of new Uint8Array(der)) bin += String.fromCharCode(b);
  const lines = btoa(bin).match(/.{1,64}/g) ?? [];
  return `-----BEGIN ${label}-----\n${lines.join("\n")}\n-----END ${label}-----\n`;
}

/** An address to set in a rail's dashboard so the money log hears a prod
 * connection's events without a workflow (GET /v1/connections,
 * money_log_webhooks; decision 0045). Never carries a secret: when the
 * address needs one, placeholder is the part to replace. */
export interface MoneyLogWebhook {
  trigger: string;
  title: string;
  url: string;
  events: string[];
  verification: string;
  placeholder?: string;
  where: string;
  poll_minutes?: number;
}

const EVENT_WORDS: Record<string, string> = {
  "payment.received": "payments received",
  "payment.returned": "payments returned",
  "payout.settled": "transfers that went through",
  "payout.failed": "transfers that failed",
  "payout.reversed": "transfers reversed",
  "settlement.paid": "payouts to your bank",
  "virtual_account.credited": "money into account numbers",
  "pos.sale": "POS sales",
  "pos.withdrawal": "Cash withdrawals at a terminal",
  "refund.pending": "refunds started",
  "refund.processed": "refunds paid out",
  "refund.failed": "refunds that failed",
};

/** The normalised events an address carries, in words: "payments
 * received and payments returned". */
export function eventsInWords(events: string[]): string {
  const words = events.map((e) => EVENT_WORDS[e] ?? e);
  if (words.length <= 1) return words.join("");
  return `${words.slice(0, -1).join(", ")} and ${words[words.length - 1]}`;
}

/** Whether Taskiem also asks the provider itself, so setting the address
 * up is optional. Empty when it does not. */
export function pollNote(minutes: number | undefined): string {
  if (!minutes) return "";
  return `Taskiem also checks every ${minutes === 1 ? "minute" : `${minutes} minutes`}, so this is optional; with it, money shows at once.`;
}

/** The connections whose page shows addresses for the money log: prod
 * connections of rails whose events it records. */
export function withMoneyLogWebhooks<T extends { environment: string; money_log_webhooks?: MoneyLogWebhook[] }>(conns: T[]): T[] {
  return conns.filter((c) => c.environment === "prod" && (c.money_log_webhooks?.length ?? 0) > 0);
}
