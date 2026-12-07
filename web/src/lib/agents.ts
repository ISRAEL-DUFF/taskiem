// Stock with agents (docs/ecommerce.md): a delivery agent is a rider who
// holds some of the business's stock. The words for what they hold, what
// is on the way, and what was lost. The server keeps the counts.

export interface AgentHolding {
  rider_id: string;
  stock_item_id: string;
  item: string;
  unit?: string;
  count: number;
  on_way: number;
  lost: number;
}

export interface Agent {
  id: string;
  name: string;
  zones: string[];
  active: boolean;
  holdings: AgentHolding[];
}

export interface StockSending {
  id: string;
  rider_id: string;
  stock_item_id: string;
  item: string;
  unit?: string;
  quantity: number;
  arrived: number | null;
  status: "sent" | "asked" | "arrived" | "short";
  carrier?: string;
  waybill?: string;
  sent_by: string;
  sent_at: string;
  answered_at: string | null;
}

export interface AgentItem {
  stock_item_id: string;
  item: string;
  unit?: string;
  count: number;
  shelf: number;
}

export interface AgentsView {
  agents: Agent[];
  sendings: StockSending[];
  items: AgentItem[];
}

/** "20 packs" or "20": a quantity with its unit when it has one. */
export const quantityWords = (n: number, unit?: string) => (unit ? `${n} ${unit}${n === 1 ? "" : "s"}` : String(n));

/** What a rider holds of one item, in a line. */
export function holdingWords(h: AgentHolding): string {
  const parts = [`${quantityWords(h.count, h.unit)} with them`];
  if (h.on_way > 0) parts.push(`${h.on_way} on the way`);
  if (h.lost > 0) parts.push(`${h.lost} lost`);
  return parts.join(" · ");
}

/** A rider's row: where they deliver, and whether they hold anything. */
export function agentSub(a: Agent): string {
  const where = a.zones.length > 0 ? a.zones.join(", ") : "Any area";
  return a.holdings.length === 0 ? `${where} · Holds none of your stock` : where;
}

/** A sending on the way, in a line. */
export function sendingWords(s: StockSending, rider: string): string {
  const by = [s.carrier, s.waybill].filter(Boolean).join(", ");
  return `To ${rider || "a rider"}${by ? ` by ${by}` : ""}`;
}

/** The riders who hold stock first, then the rest, each by name. */
export function agentsFirst(list: Agent[]): Agent[] {
  const byName = (a: Agent, b: Agent) => a.name.localeCompare(b.name);
  return [...list.filter((a) => a.holdings.length > 0).sort(byName), ...list.filter((a) => a.holdings.length === 0).sort(byName)];
}

/** Why a quantity to send cannot be sent; "" when it can. */
export function sendProblem(quantity: string, item: AgentItem | undefined): string {
  if (!item) return "";
  const n = Number(quantity);
  if (quantity.trim() === "") return "";
  if (!Number.isInteger(n) || n < 1) return "How many is a whole number, 1 or more.";
  if (n > item.shelf) return `You have ${Math.max(item.shelf, 0)} of ${item.item} on your shelf.`;
  return "";
}
