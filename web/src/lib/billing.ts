// Billing helpers for the Billing page (docs/billing.md): money in kobo,
// usage against plan limits, and downgrade blockers.

export interface Plan {
  id: string;
  name: string;
  tier: string;
  monthly_kobo: number;
  annual_kobo: number;
  limits: Record<string, number>;
  features: Record<string, boolean>;
  public: boolean;
}

export interface Subscription {
  plan: string;
  interval: "monthly" | "annual";
  status: "trial" | "active" | "past_due" | "degraded" | "cancelled" | "comped";
  period_start: string;
  period_end: string;
  trial_end?: string;
  comp_until?: string;
  past_due_since?: string;
  cancel_at_period_end: boolean;
  pending_plan?: string;
  pending_interval?: string;
  credit_kobo: number;
  billing_email?: string;
}

export interface InvoiceLine {
  kind: string;
  description: string;
  quantity: number;
  unit_kobo: number;
  amount_kobo: number;
}

export interface Invoice {
  id: string;
  number: string;
  kind: string;
  plan: string;
  interval: string;
  period_start: string;
  period_end: string;
  lines: InvoiceLine[];
  subtotal_kobo: number;
  vat_rate_bp: number;
  vat_kobo: number;
  total_kobo: number;
  status: string;
  issued_at: string;
  due_at: string;
  paid_at?: string;
}

export interface Blocker {
  limit: string;
  used: number;
  allowed: number;
  remove: string;
}

export interface Banner {
  level: "warning" | "error";
  message: string;
}

export interface Snapshot {
  day: string;
  runs_started: number;
  steps: number;
  active_workflows: number;
  running_runs: number;
  stored_runs: number;
  whatsapp_templates: number;
  whatsapp_overage: number;
  ai_tokens: number;
}

export interface BillingOverview {
  enabled: boolean;
  placeholder_prices: boolean;
  plan: Plan;
  subscription: Subscription | null;
  inherited: boolean;
  plans: Plan[];
  limits: Record<string, number>;
  usage: {
    runs_today: number;
    runs_this_month: number;
    running_runs: number;
    queued_runs: number;
    workflows: number;
    secrets: number;
    connections: number;
    ai_tokens_this_month: number;
    whatsapp_templates_this_month?: { sent: number; overage: number };
  };
  history: Snapshot[];
  subtenant_usage?: (Snapshot & { subtenants: number })[];
  invoices: Invoice[];
  /** Money Taskiem sent back, the newest first. */
  credit_notes?: { id: string; number: string; invoice: string; total_kobo: number; at: string }[];
  refunds?: { id: string; invoice: string; amount_kobo: number; currency: string; done: boolean; at: string }[];
  open_invoice?: Invoice;
  pending_plan?: Plan;
  banner?: Banner;
  vat_percent: number;
  providers: string[] | null;
  payment_method?: { provider: string; brand: string; last4: string; exp: string };
}

/** Kobo as naira: ₦12,500.00. */
export function naira(kobo: number): string {
  const neg = kobo < 0;
  const abs = Math.abs(Math.trunc(kobo));
  const whole = Math.floor(abs / 100).toLocaleString("en-NG");
  const frac = String(abs % 100).padStart(2, "0");
  return `${neg ? "-" : ""}₦${whole}.${frac}`;
}

export interface Meter {
  key: string;
  label: string;
  used: number;
  limit: number; // 0: no limit
  /** 0..1 of the limit, or null when there is none. */
  fraction: number | null;
  level: "ok" | "warn" | "full";
}

const meterDefs: [key: string, label: string, used: (u: BillingOverview["usage"]) => number][] = [
  ["max_running_runs", "Automatic jobs at work now", (u) => u.running_runs],
  ["max_workflows", "Workflows", (u) => u.workflows],
  ["max_queued_runs", "Automatic jobs waiting their turn", (u) => u.queued_runs],
  ["runs_per_month", "Automatic jobs this month", (u) => u.runs_this_month],
  ["ai_monthly_tokens", "Taskiem's AI help this month, in small pieces of words", (u) => u.ai_tokens_this_month],
  ["whatsapp_templates_monthly", "WhatsApp messages Taskiem started this month", (u) => u.whatsapp_templates_this_month?.sent ?? 0],
  ["max_secrets", "Secrets", (u) => u.secrets],
  ["max_connections", "Connections", (u) => u.connections],
];

/** Usage against the plan's limits, one meter per counted limit. */
export function meters(limits: Record<string, number>, usage: BillingOverview["usage"]): Meter[] {
  return meterDefs.map(([key, label, used]) => {
    const limit = limits[key] ?? 0;
    const n = used(usage);
    const fraction = limit > 0 ? Math.min(n / limit, 1) : null;
    const level = fraction === null ? "ok" : n >= limit ? "full" : fraction >= 0.8 ? "warn" : "ok";
    return { key, label, used: n, limit, fraction, level };
  });
}

/** Whether moving from one plan to another is an upgrade (paid now) or a
 * downgrade (at period end), as the server decides it. */
export function isUpgrade(tiers: string[], from: Plan, fromInterval: string, to: Plan, toInterval: string): boolean {
  if (from.id === to.id) return fromInterval === "monthly" && toInterval === "annual";
  const a = tiers.indexOf(from.tier);
  const b = tiers.indexOf(to.tier);
  if (a !== b) return b > a;
  return to.monthly_kobo > from.monthly_kobo;
}

// The order engine/billing.Tiers gives, cheapest first (shop came with S8).
export const tiers = ["internal", "shop", "starter", "growth", "business", "enterprise"];

export const featureNames: Record<string, string> = {
  sso: "Single sign-on",
  scim: "SCIM provisioning",
  custom_roles: "Custom roles",
  white_label: "White-label domains",
  byok: "Bring your own key",
  git: "Git integration",
  ai: "AI building",
  embedded: "Embedding and partner API",
  storefront_pay_on_order: "Payment when a customer orders",
  receive_money: "Receiving money with Taskiem",
};

export type PaymentStatus = "pending" | "success" | "failed" | "abandoned" | "mismatch";

/** What the page says of the payment a person comes back from; "late" is one
 * the bank has not answered for a while. */
export const paidWords: Record<PaymentStatus | "late", string> = {
  pending: "We are asking the bank about your payment. This can take a minute. Do not pay again.",
  late: "The bank has not told us about your payment yet. If money left your account, do not pay again: this page changes when the bank answers, and a transfer can take some minutes. If you did not pay, open Billing again and press Pay now.",
  success: "Paid. Thank you.",
  failed: "The payment did not go through, so nothing changed. You can try again.",
  abandoned: "The payment was not finished, so nothing was taken. You can try again.",
  mismatch: "The amount paid is not the amount on the bill, so your plan has not changed. Taskiem has a record of what you paid.",
};

export const statusText: Record<Subscription["status"], string> = {
  trial: "Trial",
  active: "Active",
  past_due: "Past due",
  degraded: "Unpaid: automations paused",
  cancelled: "Cancelled",
  comped: "Free, given by Taskiem",
};

/** The text of a 409 downgrade_blocked answer, one line per blocker. */
export function blockerLines(body: Record<string, unknown>): string[] {
  const b = body.blockers;
  if (!Array.isArray(b)) return [];
  return (b as Blocker[]).map((x) => x.remove);
}
