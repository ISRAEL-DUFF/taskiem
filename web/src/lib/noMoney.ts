import { ApiError, put } from "../api";
import { stepUpAssert } from "../passkeys";

/**
 * An owner's word that a connector Taskiem did not make moves no money
 * (docs/governance.md, Connectors Taskiem did not make). Until it is given,
 * each write of the connector waits for an approval, as a payment does.
 * The word is for the connector's hosts and writes as they are: `holds` is
 * false once a new version changed either.
 */
export interface NoMoneyMark {
  connector: string;
  name: string;
  marked: boolean;
  holds: boolean;
  marked_at?: string;
  can_mark: boolean;
  reason?: string;
  hosts: string[];
  writes: string[];
}

/** What the page says of a connector's mark, and how it reads at a glance. */
export function noMoneyWords(m: NoMoneyMark): { state: "marked" | "changed" | "never" | "unmarked"; says: string } {
  if (!m.can_mark) return { state: "never", says: m.reason ?? `${m.name} may reach a payment provider, so its writes always wait for an approval.` };
  if (m.marked && m.holds) return { state: "marked", says: "Marked as moving no money. Its writes need no approval; an owner still publishes a workflow that uses them." };
  if (m.marked) return { state: "changed", says: "It changed since an owner marked it. Its writes wait for an approval again until an owner marks it again." };
  if (m.writes.length === 0) return { state: "unmarked", says: "It only reads, so nothing waits for an approval." };
  return { state: "unmarked", says: "Each write waits for an approval, as a payment does. If it moves no money, an owner can say so." };
}

/** What an owner is asked before the word is given: what it covers. */
export function noMoneyAsk(m: NoMoneyMark): string {
  const writes = m.writes.length ? m.writes.join(", ") : "none";
  const hosts = m.hosts.length ? m.hosts.join(", ") : "none";
  return `Say that ${m.name} moves no money? Its writes (${writes}) will then run with no approval. It reaches: ${hosts}. A new version with another host or another write will need your word again.`;
}

/** Whether a change of the mark was refused because an owner's passkey is wanted, and this person can give one. */
export function asksOwnerMark(e: unknown): e is ApiError {
  return (
    e instanceof ApiError &&
    e.status === 403 &&
    e.body.code === "owner_marks" &&
    e.body.step_up === "required" &&
    Array.isArray(e.body.methods) &&
    e.body.methods.includes("passkey") &&
    typeof e.body.operation === "string" &&
    typeof e.body.target === "string"
  );
}

/**
 * Marks a connector as moving no money, or takes the mark off. The server
 * names the passkey to ask for (403 `owner_marks`); the owner is asked, and
 * the change is sent again with it. Anyone else gets the refusal as it is.
 */
export async function putNoMoney(id: string, marked: boolean): Promise<NoMoneyMark> {
  const path = `/v1/connectors/${encodeURIComponent(id)}/no-money`;
  try {
    return await put<NoMoneyMark>(path, { marked });
  } catch (e) {
    if (!asksOwnerMark(e)) throw e;
    const passkey = await stepUpAssert(String(e.body.operation), String(e.body.target));
    return put<NoMoneyMark>(path, { marked, passkey });
  }
}
