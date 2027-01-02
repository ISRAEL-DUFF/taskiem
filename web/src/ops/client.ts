// The operator console's client (api/ops.go): its own session cookie,
// scoped to /v1/ops; the CSRF header on every request; a passkey step-up
// on every write.

import type { TemplateView } from "../lib/whatsappTemplates";
import { ApiError } from "../api";
import { assertFrom, createFrom, type CreationJSON, type RequestJSON } from "../passkeys";
import type { Card, Image, Item, Storefront } from "../lib/storefront";
import type { Finding, Verification } from "../lib/trust";

/** While the console is locked, requests wait here and go on once it opens. */
let locked: { opened: Promise<boolean>; settle: (ok: boolean) => void } | null = null;
/** How the last lock ended: an answer to something sent before it did is not
 * a new one. */
let ended = { n: 0, ok: true };

function lock(email: string): Promise<boolean> {
  if (!locked) {
    let settle: (ok: boolean) => void = () => {};
    const opened = new Promise<boolean>((r) => (settle = r));
    locked = { opened, settle };
  }
  window.dispatchEvent(new CustomEvent("taskiem:ops-locked", { detail: email }));
  return locked.opened;
}

/** The console is open again, or (ok false) its person signed out instead. */
export function opsUnlocked(ok: boolean) {
  locked?.settle(ok);
  locked = null;
  ended = { n: ended.n + 1, ok };
  window.dispatchEvent(new Event("taskiem:ops-unlocked"));
}

/** Locks this session here and on the server. */
export async function opsLockNow() {
  if (locked) return;
  void lock("");
  await opsPost("/auth/lock").catch(() => {}); // offline: the server's own half hour ends it
}

export async function opsUnlock() {
  const { publicKey } = await opsPost<{ publicKey: RequestJSON }>("/auth/unlock/options");
  await opsPost("/auth/unlock", { step_up: { passkey: await assertFrom(publicKey) } });
  opsUnlocked(true);
}

/** Whether the session is open, which counts as using it. With show, one
 * that is locked shows so. */
export async function opsProbe(show: boolean): Promise<boolean> {
  try {
    const res = await fetch("/v1/ops/me", { credentials: "same-origin" });
    if (res.status === 423 && show) void lock("");
    if (res.status === 401) {
      opsUnlocked(false);
      window.dispatchEvent(new Event("taskiem:ops-unauthorised"));
    }
    return res.ok;
  } catch {
    return false;
  }
}

export async function opsApi<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
  const sent = ended.n;
  const res = await fetch(`/v1/ops${path}`, {
    method,
    credentials: "same-origin",
    headers: { "Content-Type": "application/json", "X-Taskiem-Request": "1" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  let data: Record<string, unknown>;
  try {
    data = text ? (JSON.parse(text) as Record<string, unknown>) : {};
  } catch {
    data = { error: text };
  }
  if (!res.ok) {
    if (res.status === 423 && data.locked) {
      if (sent !== ended.n ? ended.ok : await lock(typeof data.email === "string" ? data.email : "")) return opsApi<T>(method, path, body);
      throw new ApiError(401, "You signed out.");
    }
    if (res.status === 401 && (!path.startsWith("/auth/") || path === "/auth/unlock/options")) {
      opsUnlocked(false); // there is nothing left to open: they sign in
      window.dispatchEvent(new Event("taskiem:ops-unauthorised"));
    }
    throw new ApiError(res.status, (data.error as string) ?? res.statusText, [], data);
  }
  return data as T;
}

export const opsGet = <T>(path: string) => opsApi<T>("GET", path);
export const opsPost = <T>(path: string, body?: unknown) => opsApi<T>("POST", path, body ?? {});

/** What a passkey is asked for when it is for many things at once: a digest of their ids, in the order sent (manyTarget in api/ops.go). */
export async function manyTarget(ids: string[]): Promise<string> {
  const sum = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(ids.join(",")));
  return Array.from(new Uint8Array(sum), (b) => b.toString(16).padStart(2, "0")).join("");
}

/** Sends a write with a passkey assertion bound to its operation and
 * target: the server refuses the write without it. */
export async function withStepUp<T>(operation: string, target: string, path: string, body: Record<string, unknown>): Promise<T> {
  const { publicKey } = await opsPost<{ publicKey: RequestJSON }>("/step-up/options", { operation, target });
  const passkey = await assertFrom(publicKey);
  return opsPost<T>(path, { ...body, step_up: { passkey } });
}

export async function opsPasskeySignIn() {
  const { publicKey } = await opsPost<{ publicKey: RequestJSON }>("/auth/passkey/options");
  await opsPost("/auth/passkey", { credential: await assertFrom(publicKey) });
  opsUnlocked(false); // a new session is open: a lock was the last one's
}

export async function opsEnrol(token: string, name: string) {
  const { publicKey } = await opsPost<{ publicKey: CreationJSON }>("/auth/enrol/options", { token });
  await opsPost("/auth/enrol", { token, name, credential: await createFrom(publicKey) });
  opsUnlocked(false);
}

/** A spare passkey, confirmed with one they have. */
export async function opsAddPasskey(name: string) {
  const { publicKey } = await withStepUp<{ publicKey: CreationJSON }>("ops.account.passkey.add", "self", "/account/passkeys/options", {});
  await opsPost("/account/passkeys", { name, credential: await createFrom(publicKey) });
}

// --- response shapes ---

export type OpsRole = "owner" | "support" | "finance" | "moderator" | "engineer" | "content" | "read_only";

export interface OpsMe {
  operator: { id: string; email: string; name: string; auth_method: string; expires_at: string; roles: OpsRole[] };
  reviewer: boolean;
  /** What their roles let them see and do (engine/ops/roles.go). */
  can: string[];
  /** An Owner nobody else could approve for (docs/operator-console.md#one-owner). */
  alone: boolean;
  /** How long the console goes unused before it locks. */
  lock_minutes: number;
}

/** One of Taskiem's staff (GET /staff). */
export interface OpsStaff {
  id: string;
  email: string;
  name: string;
  status: string;
  passkeys: number;
  sso: boolean;
  last_sign_in: string | null;
  roles: OpsRole[];
}

/** Something one operator asks for and another approves (api/ops_requests.go). */
export interface OpsRequest {
  id: string;
  kind: string;
  title: string;
  target: string;
  target_name: string;
  detail: Record<string, unknown>;
  reason: string;
  asked_by: string;
  asked_by_active: boolean;
  asked_at: string;
  expires_at: string;
  state: "waiting" | "approved" | "refused" | "withdrawn" | "lapsed";
  decided_by: string | null;
  decided_at: string | null;
  note: string;
  /** They asked for it: they can take it back, never decide it. */
  mine: boolean;
  /** It would change their own role: they have no part in deciding it. */
  about_you: boolean;
  /** Their role decides it. */
  decides: boolean;
  /** When it goes through by itself: an Owner alone asked for it. */
  goes_at: string | null;
  /** Why it could not be done, when it was last tried by itself. */
  fault: string;
  /** It went through with nobody else's approval. */
  alone: boolean;
  /** They joined, or were given a role, less than a day ago: from when they may approve. */
  approves_from?: string;
}

/** What asking answers: done at once, going through by itself, or waiting for someone. */
export interface OpsAsked {
  id: string;
  state: OpsRequest["state"];
  goes_at: string | null;
  /** What happened to an invited person's sign-in link. */
  link?: string;
  /** The link itself, for an Owner who is alone when it was not emailed. */
  link_url?: string;
  /** Where to tell someone their account is deleted, when Taskiem could not. */
  tell?: string;
}

export interface QueueItem {
  id: string;
  publisher: string;
  connector: string;
  version: string;
  state: string;
  licence: string;
  submitted_by: string;
  submitted_at: string;
  checks_passed: boolean;
  reviewed_by: string | null;
}

export interface CheckResult {
  name: string;
  pass: boolean;
  detail?: string;
}

export interface CaseResult {
  case: string;
  action: string;
  pass: boolean;
  problems?: string[];
}

export interface SubmissionDetail {
  submission: {
    id: string;
    publisher_tenant: string;
    publisher: string;
    connector: string;
    version: string;
    state: string;
    manifest: string;
    module_sha256: string;
    package_digest: string;
    key_id: string;
    licence: string;
    source_url: string | null;
    attestation: Record<string, unknown>;
    checks: {
      passed?: boolean;
      checks?: CheckResult[];
      conformance?: { results?: CaseResult[]; uncovered?: string[]; key_not_sent?: string[]; read_writes?: string[] };
    };
    submitted_by: string;
    submitted_at: string;
    reviewed_by: string | null;
    reviewed_at: string | null;
    review_note: string | null;
  };
  summary?: { name: string; description: string; hosts: string[]; actions: Record<string, string>; pii: string[]; triggers: string[] };
  lint: { level: string; path: string; message: string }[];
  checklist: { key: string; text: string }[];
  history: { event: string; actor: string; note: string | null; at: string }[];
}

export interface Publisher {
  tenant_id: string;
  slug: string;
  name: string;
  key_id: string;
  status: string;
  requested_at: string;
  verified_by: string | null;
  verified_at: string | null;
  status_note: string | null;
}

export interface Incident {
  id: string;
  kind: string;
  title: string;
  components: string[];
  starts_at?: string;
  ends_at?: string;
  created_at: string;
  status: string;
  impact: string;
  closed: boolean;
  updates: { status: string; impact: string; message: string; at: string; actor?: string }[];
}

export interface TenantRow {
  id: string;
  name: string;
  parent_id: string | null;
  status: string;
  created_at: string;
  plan: string | null;
  subscription_status: string | null;
  pool: string;
  /** business, workflows, personal (a person's own wallet on You) or group (a
   * people's group's wallet). */
  kind: string;
}

/** A business in the list, and what of it was searched for. */
export interface FoundRow extends TenantRow {
  found: "" | "name" | "id" | "page" | "website" | "website_claimed" | "whatsapp" | "account";
}

/** Things waiting, and since when the oldest has. */
export interface Waiting {
  count: number;
  oldest: string | null;
}

/** A business's subscription (api/ops_console.go). */
export interface OpsSubscription {
  plan: string;
  interval: string;
  status: string;
  period_start: string;
  period_end: string;
  trial_end: string | null;
  comp_until: string | null;
  past_due_since: string | null;
  cancel_at_period_end: boolean;
  pending_plan: string | null;
}

/** An invoice of Taskiem's to a business. */
export interface OpsBill {
  id: string;
  number: string;
  kind: string;
  plan: string;
  status: string;
  total_kobo: number;
  issued_at: string;
  due_at: string;
  paid_at: string | null;
}

/** How each part of a business is doing (api/ops_business.go). */
export interface BusinessCards {
  period: { now: Record<string, number>; before: Record<string, number> };
  selling: {
    page: {
      address: string;
      /** Where it is live; empty when it is not. */
      url: string;
      status: string;
      published_at: string | null;
      paused: string | null;
      reopen_at: string | null;
      catalogue_synced_at: string | null;
      catalogue_failed: boolean;
    } | null;
    fronts: string[];
    items: number;
    services: number;
    discount_codes: number;
    places: number;
    websites: { host: string; verified_at: string | null; failing_since: string | null }[];
    to_accept: Waiting;
  };
  money: {
    wallet: { mode: string; has_number: boolean; problem: boolean; tier: string | null; created_at: string } | null;
    bank_set_at: string | null;
    withdrawals_waiting: Waiting;
    withdrawals_failed: number;
    payments_unknown: Waiting;
    payments_failed: number;
    invoices_open: number;
    invoices_overdue: number;
    invoices_disputed: number;
  };
  schools: { pupils: number; classes: number; term: string | null; term_ends: string | null; behind: number } | null;
  automation: {
    workflows: number;
    live: number;
    runs: number;
    failed: number;
    to_check: Waiting;
    approvals: Waiting;
    connections: { service: string; status: string; count: number }[];
    refused: { reason: string; hits: number; last_at: string }[];
  };
  channels: {
    whatsapp: { status: string; own_app: boolean; since: string }[];
    sent: number;
    failed: number;
    staff_failed: number;
    /** Invoices, receipts and notices to people outside. */
    notices_failed: number;
    sites: number;
    sites_failing: number;
    email_addresses: number;
    email_addresses_stopped: number;
    ussd: number;
  };
  team: {
    owners: { id: string; name: string; status: string }[];
    /** With role "" the roles the business made itself. */
    roles: { role: string; count: number }[];
    invited: number;
    riders: number;
    last_seen: string | null;
  };
  /** null without the permission revenue.view. */
  bills: OpsBill[] | null;
}

/** Someone a search found: masked until opened (api/ops_accounts.go). */
export interface PersonFound {
  id: string;
  found: "id" | "phone" | "email" | "whatsapp" | "telegram";
  status: string;
  phone: string;
  email: string;
  created_at: string;
  businesses: number;
  owns: number;
}

/** A person's account, for staff who said why. */
export interface PersonAccount {
  /** Airtime and bills from their own wallet, for who may see them. */
  purchases?: OpsPurchase[];
  id: string;
  name: string;
  status: string;
  chats_suspended: boolean;
  email: string;
  email_confirmed: boolean;
  created_at: string;
  deleted_at: string | null;
  last_used_at: string;
  phone: { number: string; confirmed_at: string; last_signin_at: string | null } | null;
  /** The number a sign-in code finds them by, or empty. */
  phone_codes_to: string;
  /** Off: they refuse sign-in codes. */
  code_signin: boolean;
  /** Their number went to someone else who said it is new to them; deleted then unless they claim it. */
  set_aside_at: string | null;
  set_aside_until?: string;
  password: boolean;
  /** Whether a business they are in lets it sign them in. */
  password_works: boolean;
  passkey_only: boolean;
  passkeys: { count: number; last_used_at: string | null };
  authenticator: { on: boolean; locked_until: string | null };
  pin: { set_at: string; locked_until: string | null } | null;
  whatsapp: { number: string; since: string; last_at: string | null; dormant: boolean } | null;
  telegram: { since: string; last_at: string | null; dormant: boolean } | null;
  sessions: { how: string; device: string | null; since: string; last_at: string | null }[];
  codes: { what: string; via: string; at: string; expires_at: string; sends: number; failures: number; locked_until: string | null; used: boolean; stopped: boolean; went: boolean | null }[];
  /** The phones and browsers that take their notifications. */
  devices: OpsDevice[];
  /** The terms and privacy notices they were asked to agree to. */
  terms: OpsTerms[];
  /** An empty role is one the business made itself. */
  businesses: { id: string; name: string; status: string; roles: string[] }[];
  /** The status of their own money space, if they have one. */
  money_space: string | null;
  /** Someone asked Taskiem to delete it, and that is open. */
  delete_asked: boolean;
  /** A code to their phone asks whether the number is new to them (api/reissued.go). */
  number_asked: boolean;
  /** The lock that stands on it first, then the last that ended. */
  locks: AccountLock[];
  /** The newest first. */
  recoveries: AccountRecovery[];
  /** Recovering it waits for a second person. */
  recover_asked: boolean;
  /** Their own wallet's state, null without one: only for Finance. */
  wallet?: PersonWallet | null;
}

/** An account being given back to its person (api/ops_recovery.go). */
export interface AccountRecovery {
  id: string;
  person: string;
  /** The number they have now, masked. */
  number: string;
  keep_email: boolean;
  email_only: boolean;
  proofs: string[];
  note: string;
  asked_by: string;
  started_by: string;
  started_at: string;
  ends_at: string;
  confirmed_at: string | null;
  stopped_at: string | null;
  /** A staff member, "a contact", "the new number" or "lapsed". */
  stopped_by: string | null;
  stopped_why: string | null;
  done_at: string | null;
  pays_from: string | null;
  paid_at: string | null;
  problem: string | null;
}

/** Someone's account locked by staff (api/ops_locks.go). */
export interface AccountLock {
  id: string;
  person: string;
  /** Masked. */
  number: string | null;
  email: string;
  reason: string;
  locked_by: string;
  locked_at: string;
  ended_by: string | null;
  ended_why: string | null;
  ended_at: string | null;
  /** Theirs, whose payments out are on hold with it. */
  businesses: { id: string; name: string }[];
  /** Unlocking it waits for a second person. */
  asked: boolean;
}

/** How a person's own wallet is; never what is in it (api/ops_wallet.go). */
export interface PersonWallet {
  /** Their money space, which its hold is on. */
  space: string;
  status: string;
  mode: string;
  opened_at: string;
  tier: string | null;
  has_number: boolean;
  problem: string;
  read_back: WalletReadBack | null;
  withdrawals_waiting: Waiting;
  withdrawals_failed: number;
}

export interface WalletReadBack {
  last_ok_at: string | null;
  failures: number;
  fault: OpsFault | null;
  found: number;
  missed_on: string | null;
}

/** Payments out on hold (api/ops_holds.go). tenant is null for everyone's;
 * a person's has their id, and no name. */
export interface PayoutHold {
  id: string;
  tenant: string | null;
  name: string | null;
  person: string | null;
  scope: "wallets" | "all";
  reason: string;
  held_by: string;
  held_at: string;
  lifted_by: string | null;
  lifted_why: string | null;
  lifted_at: string | null;
  /** Turning them back on waits for a second person. */
  asked: boolean;
}

/** A business's wallet. */
export interface OpsWalletState {
  mode: string;
  opened_at: string;
  tier: string | null;
  has_number: boolean;
  bank: string | null;
  /** iswallet's code for why it gave no number; "OTHER" without one. */
  problem: string;
  bank_set: boolean;
  two_approvers: boolean;
  change_waiting: boolean;
  sweep: "off" | "weekly" | "above";
  sweep_day: string | null;
  sweep_time: string | null;
  read_back: WalletReadBack | null;
  withdrawals_waiting: Waiting;
  withdrawals_failed: number;
  withdrawals: { status: string; at: string; amount_kobo: number | null }[];
  trouble: { run_id: string; sweep: boolean; status: string; started_at: string; fault: OpsFault | null }[];
}

export interface WalletProblem {
  business: string;
  business_name: string;
  what: "no_number" | "not_read" | "failed" | "waiting";
  since: string;
}

interface JobHealth {
  stopped: boolean;
  idle_seconds: number;
  /** Its last round could not finish. */
  failing: boolean;
}

/** Whether money into wallets is recorded (GET /money/health). */
export interface MoneyHealth {
  /** null where Taskiem has no wallets. */
  iswallet: JobHealth | null;
  reading_back: JobHealth | null;
  wallets: { wallets: number; last_in_at: string | null; in_day: number; in_day_before: number; read_back: number; not_read: number };
  /** Payments out nobody knows the end of, by kind. */
  late: Record<string, number>;
}

/** One day of the records check, for all wallets or Paystack (api/ops_records.go). */
export interface OpsRecordsDay {
  day: string;
  source: "iswallet" | "paystack";
  looked: number;
  agree: number;
  differ: number;
  failed: number;
  waiting: number;
  kobo: number;
  their_in: number;
  their_in_kobo: number;
  our_in: number;
  our_in_kobo: number;
  their_out: number;
  their_out_kobo: number;
  our_out: number;
  our_out_kobo: number;
}

export interface OpsRecordsDifference {
  what: "not_here" | "not_there" | "amount";
  in: boolean;
  kobo: number;
  ours?: number;
  at: string;
  ref?: string;
  tenant?: string;
}

/** A wallet's day, or Paystack's, that does not agree or could not be looked at. */
export interface OpsRecordsWrong {
  day: string;
  source: OpsRecordsDay["source"];
  tenant_id: string | null;
  tenant_name: string | null;
  person: string | null;
  state: string;
  found: OpsRecordsDifference[];
  kobo: number;
  fault: "down" | "key" | "many" | "other" | null;
  checked_at: string | null;
  again: boolean;
}

/** Something wrong with money that a person puts right (api/ops_money.go). */
export interface MoneyAlarm {
  id: string;
  kind: "charged_twice" | "no_owner" | "closed_wallet" | "records_differ" | "app_untold" | "group_back" | "group_out";
  ref: string;
  business: string | null;
  business_name: string;
  amount_kobo: number | null;
  detail: Record<string, string>;
  at: string;
  return: MoneyReturn | null;
  returning: boolean;
}

/** Money staff sent back out of a wallet nobody holds. */
export interface MoneyReturn {
  id: string;
  how: "wallet" | "bank";
  bank: string | null;
  last4: string | null;
  account_name: string | null;
  amount_kobo: number;
  state: "sending" | "sent" | "paid" | "failed";
  error: string | null;
  /** A day has passed: staff may say what iswallet told them. */
  told: boolean;
  asked_by: string;
  approved_by: string;
  at: string;
}

/** What looking up an alarm's money found. */
export interface MoneyFound {
  whose: "business" | "person" | "closed_business" | "closed_person" | "nobody";
  business: string | null;
  business_name: string;
  holds_kobo: number | null;
  can: "record" | "return" | "pay_person" | "nothing";
  to: string;
  amount_kobo: number;
  says: string;
}

/** A background job, and how it goes (engine/jobwatch). */
export interface OpsJob {
  job: string;
  group: string;
  what: string;
  money: boolean;
  state: "running" | "stopped" | "off";
  last_ok_at: string;
  idle_seconds: number;
  late_seconds: number;
  /** For how many businesses it failed in the last round in which it did. */
  some_failed: number;
  some_at: string | null;
  off_at: string | null;
  error?: string;
  some_error?: string;
  off_by?: string | null;
  off_why?: string | null;
}

export interface OpsQueue {
  pool: string;
  queue: string;
  workers: number;
  waiting: number;
  working: number;
  oldest_seconds: number;
  state: "ok" | "behind" | "nobody";
}

export interface OpsJobs {
  jobs: OpsJob[];
  queues: OpsQueue[];
  clean_up: { on: boolean; runs: number; failing: number; oldest_seconds: number; behind: boolean };
  grafana_url: string;
}

/** Work that waits too long, of one kind (api/ops_stuck.go). */
export interface OpsStuckKind {
  kind: string;
  /** What waits, in words that follow a number. */
  one: string;
  more: string;
  alarm: "page" | "ticket" | "none";
  again: boolean;
  count: number;
  oldest_at: string | null;
  businesses: number;
  list: OpsStuckBusiness[];
}

export interface OpsStuckBusiness {
  tenant_id: string;
  /** Null: a person's own space. */
  business: string | null;
  count: number;
  oldest_at: string | null;
  services: string[];
  fault: OpsFault | null;
}

/** How a service that businesses connect answers. */
export interface OpsService {
  connector: string;
  name: string;
  state: "ok" | "look" | "failing" | "quiet";
  /** In the last hour. */
  ok: number;
  refused: number;
  failed: number;
  businesses: number;
  day_ok: number;
  day_refused: number;
  day_failed: number;
  last_ok_at: string | null;
  last_failed_at: string | null;
  failing_since: string | null;
  fault: string | null;
}

/** One of the server's own keys or models, never its value. */
export interface OpsPlatformKey {
  key: string;
  label: string;
  down: boolean;
  bad: boolean;
  warns: boolean;
  note?: string;
  checked_at: string;
  ok_at: string | null;
  bad_since: string | null;
  ends_at: string | null;
  error?: string;
}

/** One of the services that carry messages (api/ops_channels.go). */
export interface OpsChannel {
  channel: string;
  label: string;
  main: boolean;
  state: "ok" | "look" | "down" | "gone" | "off" | "quiet";
  since: string | null;
  sending: boolean;
  note?: string;
  balance?: number;
  currency?: string;
  balance_low: boolean;
  checked_at: string | null;
  ok_at: string | null;
  sent_at: string | null;
  came_at: string | null;
  off_at: string | null;
  error?: string;
  off_by?: string | null;
  off_why?: string | null;
}

/** A business's own WhatsApp number. */
export interface OpsWANumber {
  tenant_id: string;
  business: string;
  number: string;
  own_app: boolean;
  connected_at: string | null;
  checked_at: string | null;
  ok_at: string | null;
  error: string | null;
  quality: string | null;
  status: string | null;
  approved: number;
  templates: number;
  sent: number;
  stopped_at: string | null;
  stopped_by: string | null;
  stop_reason: string | null;
  asked: boolean;
}

export interface OpsTemplates {
  tracked: boolean;
  whatsapp: boolean;
  templates: TemplateView[];
}

/** A payment whose end nobody knows: a person's, or a business's (business). */
export interface StuckPayment {
  run: string;
  kind: "withdrawal" | "payment" | "purchase" | "bill" | "payout" | "many" | "other";
  state: "parked" | "unknown";
  amount_kobo: number;
  to: string;
  at: string;
  business?: string;
  business_name?: string;
  settling: boolean;
}

/** What its payment company says of one now. */
export interface StuckCheck {
  verdict: "paid" | "not_paid" | "on_its_way" | "no_answer";
  says: string;
  /** The payment company: iswallet, Paystack. */
  provider: string;
  settles: boolean;
  /** iswallet's records do not say: only what someone there tells us settles it. */
  needs_told: boolean;
}

/** What someone asked about their data (api/ops_data.go). */
export interface OpsDataRequest {
  id: number;
  kind: "delete" | "copy" | "correct" | "object" | "other";
  /** Where they wrote from; masked once closed. */
  contact: string;
  note: string;
  received_on: string;
  due_on: string;
  late: boolean;
  /** The account whose owner was written to, when, and when that wait ends. */
  person: string | null;
  warned_at: string | null;
  delete_from: string | null;
  closed_at: string | null;
  closed_by: string | null;
  outcome: "done" | "refused" | null;
  closing_note: string | null;
  /** Deleting the account was asked for, and waits in Requests. */
  deleting: boolean;
}

/** A failure's kind (api/ops_faults.go): never what it said. */
export interface OpsFault {
  class: string;
  http: number;
  connector: string;
  action: string;
  at: string | null;
}

export interface OpsRun {
  id: string;
  status: string;
  environment: string;
  started_at: string;
  ended_at: string | null;
  /** While queued: whose limit it waits for. */
  queue: string;
  last_at: string | null;
  fault: OpsFault | null;
  /** Since when it waits for someone's yes. */
  approval: string | null;
}

export interface OpsOrderDelivery {
  status: string;
  offered_at: string | null;
  expires_at: string | null;
  accepted_at: string | null;
  picked_up_at: string | null;
  arrived_at: string | null;
  delivered_at: string | null;
  finished_at: string | null;
  failed_at: string | null;
  why: string;
  fee_kobo: number | null;
  paid_how: string;
  proof: boolean;
}

/** An order by its number (api/ops_orders.go): nothing of its customer. */
export interface OpsOrder {
  reference: string;
  kind: string;
  status: string;
  stage: string;
  created_at: string;
  expires_at: string | null;
  decided_at: string | null;
  by_itself: boolean;
  completed_at: string | null;
  starts_at: string | null;
  returned_at: string | null;
  waitlist: boolean;
  price_changed: boolean;
  in_app: boolean;
  fulfilment: string;
  forgotten: boolean;
  payment: string;
  total_kobo: number;
  deposit_kobo: number | null;
  extra_kobo: number;
  paid_kobo: number;
  paid_at: string | null;
  has_link: boolean;
  refunded_at: string | null;
  part_refunded_kobo: number;
  refund_kobo: number;
  payments: { at: string; kobo: number; how: string; undone: boolean }[];
  refunds: { at: string; kobo: number; kind: "item" | "payment"; status: string; how: string; done_at: string | null }[];
  shares: { count: number; paid: number; late_count: number; late_kobo: number };
  deliveries: OpsOrderDelivery[];
  steps: { status: string; at: string; by: string }[];
  desk: {
    state: string;
    given: boolean;
    attempts: number;
    call_at: string | null;
    call_why: string;
    hold: string;
    delivery: string;
    retry_at: string | null;
    answered_at: string | null;
  } | null;
  trade: {
    ready_at: string | null;
    picked_up_at: string | null;
    delivered_at: string | null;
    receipt_at: string | null;
    short_at: string | null;
    cancel_asked_at: string | null;
    over_limit_at: string | null;
  } | null;
  messages: { channel: string; status: string; attempts: number; at: string; done_at: string | null; fault: OpsFault | null }[];
  run: OpsRun | null;
  run_gone: boolean;
}

export interface OpsRunStep {
  kind: string;
  connector: string;
  action: string;
  tries: number;
  state: string;
  at: string;
  due_at: string | null;
}

export interface OpsApprovalOpen {
  run_id: string;
  workflow_id: string;
  requested_at: string;
  timeout_at: string | null;
  required: number;
  yes: number;
  asked_at: string | null;
}

export interface OpsWorkflow {
  id: string;
  live: boolean;
  tool: boolean;
  made_at: string;
  starts: string[];
  runs: number;
  failed: number;
  stuck: number;
  last_run_at: string | null;
  next_fire_at: string | null;
}

export interface OpsConnection {
  id: string;
  service: string;
  environment: string;
  status: string;
  auth: string;
  ours: boolean;
  made_at: string;
  changed: number;
  asked_at: string | null;
}

/** A business's automation (api/ops_work.go): no names, no contents. */
export interface OpsWork {
  workflows: OpsWorkflow[];
  workflows_total: number;
  trouble: { id: string; workflow_id: string; status: string; started_at: string; fault: OpsFault | null }[];
  queued: number;
  queued_plan: number;
  approvals: OpsApprovalOpen[];
  polls: { service: string; polled_at: string | null; fault: OpsFault | null }[];
  refused: { kind: string; reason: string; hits: number; last_at: string }[];
  connections: OpsConnection[];
}

/** A business that owes customers money back. */
export interface OpsRefundsOwed {
  tenant_id: string;
  tenant_name: string;
  tenant_status: string;
  owed: number;
  kobo: number;
  oldest: string;
  orders: string[];
  asked_at: string | null;
}

/** A purchase of airtime, data, electricity or TV (api/ops_bills.go). */
export interface OpsPurchase {
  id: string;
  /** What its receipt shows. */
  reference: string;
  business: { id: string; name: string } | null;
  person: string | null;
  category: "airtime" | "data" | "electricity" | "tv";
  biller: string;
  product: string | null;
  prepaid: boolean;
  amount_kobo: number;
  status: string;
  /** Taskiem's own words; "other" when a provider's words say why. */
  why: string;
  at: string;
  ended_at: string | null;
  run_id: string | null;
  /** Nobody knows how it ended. */
  stuck: boolean;
  has_token: boolean;
  token_sent_again_at: string | null;
}

/** How a biller does; "theirs" are those the buyer's side stopped. */
export interface OpsBiller {
  category: string;
  biller: string;
  week: number;
  week_failed: number;
  week_theirs: number;
  day: number;
  day_failed: number;
  day_theirs: number;
  waiting: number;
  oldest: string | null;
  failing: boolean;
}

export interface OpsLinkBills {
  paid: number;
  late: number;
  unknown: number;
  unmatched: number;
  oldest: string | null;
}

/** Orders and invoices people paid from their wallets. */
export interface OpsWalletPays {
  paid: number;
  late: number;
  slow: number;
  unmatched: number;
  oldest: string | null;
}

/** A business whose riders' pay or cash stands still. */
export interface OpsRiderPay {
  tenant_id: string;
  tenant_name: string;
  tenant_status: string;
  stopped: number;
  stopped_kobo: number;
  unsure: number;
  slow: number;
  riders_late: number;
  cash_kobo: number;
  oldest: string;
  asked_at: string | null;
}

/** A support case (api/ops_cases.go). */
export interface OpsCase {
  id: number;
  subject: string;
  about: "orders" | "money" | "account" | "messages" | "workflows" | "billing" | "other";
  source: "staff" | "web" | "app" | "chat" | "whatsapp" | "telegram";
  person_id: string | null;
  person_name: string;
  /** Where someone with no account wrote from. */
  contact: string;
  tenant_id: string | null;
  tenant_name: string | null;
  /** open: we have to answer. waiting: they do. */
  state: "open" | "waiting" | "closed";
  assignee: string | null;
  assignee_email: string | null;
  opened_at: string;
  reply_due_at: string;
  replied_at: string | null;
  closed_at: string | null;
  late: boolean;
}

export interface OpsCaseFull extends OpsCase {
  entries: { id: string; at: string; kind: "message" | "reply" | "note" | "event"; by: string; text: string; sent_to: string[] | null }[];
}

/** Who handles an item of a review queue, and that it waited too long. */
export interface OpsHand {
  taken_by: string | null;
  taken_at: string | null;
  late: boolean;
}

/** What a business may not send for now (GET /v1/ops/contact-stops). */
export interface OpsContactStop {
  tenant_id: string;
  business: string;
  what: "offers" | "links";
  stopped_at: string;
  /** "system" when it stopped by itself. */
  stopped_by: string;
  reason: string;
}

/** How a business's chats and links go, in counts (GET /v1/ops/tenants/{id}/contact). */
export interface OpsContact {
  links: { active: number; asked: number; refused: number };
  chats: { customers: number; offers_yes: number; offers: number; offered_to: number; blocked_after: number; blocked: number; blocked_by_it: number };
  stops: OpsContactStop[];
}

/** An API key, never the key itself (POST /v1/ops/keys/find). */
export interface OpsKey {
  id: string;
  tenant_id: string;
  business: string;
  name: string;
  prefix: string;
  permissions: string[];
  environment: string | null;
  created_at: string;
  last_used_at: string | null;
  expires_at: string | null;
  revoked_at: string | null;
}

/** An email domain, or a way in, that may not sign up (GET /v1/ops/signups/stops). */
export interface OpsSignupStop {
  what: "way" | "domain";
  name: string;
  reason: string;
  by: string;
  at: string;
}

/** A visit a field agent recorded (GET /v1/ops/agents/{id}/visits). */
export interface OpsAgentVisit {
  id: string;
  tenant_id: string;
  business: string;
  at: string;
  note: string | null;
  lat: number | null;
  lng: number | null;
  removed_at: string | null;
  removed_by: string | null;
  reason: string | null;
}

/** A business's photo (GET /v1/ops/photos). */
export interface OpsPhoto {
  id: string;
  tenant_id: string;
  business: string;
  urls: Record<string, string>;
  moderation: "unreviewed" | "approved" | "rejected";
  reason: string | null;
  created_at: string;
}

/** Whether customers find a business in Discover, and why not. */
export interface OpsStanding {
  shown: boolean;
  why?: string;
  removed_note?: string;
  removed_by?: string;
  removed_at?: string;
  reporters: number;
}

export interface OpsNote {
  id: string;
  at: string;
  by: string;
  text: string;
  /** Whether who looks may take it away. */
  mine: boolean;
}

/** The account a data request is about: masked, with what stops it from being deleted. */
export interface DataAccount {
  id: string;
  status: string;
  name: string;
  phone: string;
  email: string;
  email_confirmed: boolean;
  created_at: string;
  last_used_at: string;
  businesses: string[];
  stops: string[];
}

/** What the page needs to change a plan, a trial or a limit (api/ops_plans.go). */
export interface PlanSide {
  billing: boolean;
  /** On a plan free until a day. */
  given: boolean;
  /** How many more days its trial may get; null when it is not on one. */
  trial_days: number | null;
  plans: { id: string; name: string; monthly_kobo: number; annual_kobo: number; public: boolean }[];
  limits: { key: string; what: string; now: number; lift: boolean }[];
  raises: { id: string; key: string; value: number; was: number; until: string; reason: string; raised_by: string; raised_at: string }[];
  /** What follows, and when; no plan: it ends. Free: back to its own plan, free with no end. */
  next: { plan: string; free: boolean; at: string } | null;
  /** What one person may raise alone: so many times as much, for so many days. */
  small: { times: number; days: number };
}

/** A business's page. A person's own money space has the row alone. */
export interface BusinessView {
  tenant: TenantRow;
  subscription?: OpsSubscription | null;
  limits?: { limits: Record<string, number | null>; overrides: Record<string, unknown>; usage: Record<string, unknown>; recent_hits: { limit: string; day: string; hits: number; last_at: string }[] };
  plans?: PlanSide;
  areas?: { area: string; name: string; enabled: boolean }[];
  verified?: boolean;
  verification?: OpsVerification;
  cards?: BusinessCards;
}

export interface AuditEntry {
  seq: number;
  actor_type: string;
  actor_id: string;
  action: string;
  target: string;
  detail: Record<string, unknown>;
  at: string;
}

/** A field agent, with what they have done (docs/agents.md). */
export interface OpsAgent {
  id: string;
  code: string;
  name: string;
  phone: string;
  region: string;
  status: "active" | "suspended" | "retired";
  checks: { id_type?: string; id_checked?: boolean; referee_name?: string; referee_phone?: string };
  registered_by: string;
  created_at: string;
  businesses: number;
  published: number;
  verified: number;
  live_sessions: number;
}

export interface OpsAgentBusiness {
  tenant_id: string;
  name: string;
  status: string;
  created_at: string;
  published: boolean;
  verified: boolean;
}

// --- storefront trust and safety (api/trust.go, docs/moderation.md) ---

/** A storefront review in the queue. */
export interface OpsStorefrontReview extends OpsHand {
  id: string;
  tenant_id: string;
  business: string;
  storefront_id: string;
  slug: string;
  page_status: string;
  kind: string;
  version: number | null;
  status: "pending" | "approved" | "rejected";
  findings: Finding[] | null;
  /** By kind: business {legal_name, address, cac_number, note}; appeal {message, page_status}; reports {reporters}; first_publish {verified, model_skipped}. */
  detail: Record<string, unknown> | null;
  created_by: string;
  created_at: string;
  decided_by: string | null;
  decision_note: string | null;
  decided_at: string | null;
  verified: boolean;
  agent_code: string | null;
  open_reports: number;
}

/** What a reviewer needs: the page, its published model, catalogue, photos, reports and verification. */
export interface OpsStorefrontReviewDetail {
  review: OpsStorefrontReview;
  storefront: Storefront;
  published?: { version: number; slug: string; card: Card; logo?: Image; map_link?: string } & Record<string, unknown>;
  items: Item[];
  photos: { id: string; urls: Image | null; moderation: string }[];
  reports: { id: string; reason: string; message: string; has_contact: boolean; status: string; created_at: string }[];
  /** A ratings review only: the ratings reported, with the business's reason. */
  ratings?: { id: string; business_stars: number | null; words: string; reason: string; reported_by: string; reported_at: string; review: string }[];
  verification: Verification;
}

/** A visitor's report of a page or form. */
export interface OpsReport extends OpsHand {
  id: string;
  tenant_id: string;
  business: string;
  kind: string;
  site_id: string;
  slug: string | null;
  reason: string;
  message: string;
  has_contact: boolean;
  status: "open" | "dismissed" | "actioned";
  created_at: string;
  handled_by: string | null;
  handled_at: string | null;
  reporters_on_site: number;
  agent_code: string | null;
  /** The hosted form a report is about, and the page's or form's state now. */
  form_title: string | null;
  form_public_id: string | null;
  site_status: string | null;
  /** Open reports people made from their chats with the same business. */
  chat_reports: number;
}

/** A hosted form as staff see it (GET /v1/ops/forms). */
export interface OpsForm {
  id: string;
  tenant_id: string;
  business: string;
  public_id: string;
  title: string;
  environment: string;
  status: string;
  suspended_reason: string | null;
  suspended_at: string | null;
  reporters: number;
  url: string;
}

export interface OpsVerified {
  level: string;
  method: string;
  by: string;
  at: string;
  removed_by: string | null;
  removed_at: string | null;
  reason: string | null;
}

/** A business's verification on its page in the console. */
export interface OpsVerification {
  phone: boolean;
  business: boolean;
  agent_onboarded: boolean;
  given: OpsVerified[];
  removed: OpsVerified[];
}

// --- people chats' safety (api/ops_people.go, api/lawful.go) ---

/** A closure whose day came and that could not be carried out. */
export interface ClosureWait {
  action_id: string;
  person_id: string;
  name: string;
  why: "owns_business" | "in_business" | "failed";
  since: string;
  businesses: string[];
}

export interface PeopleOverview {
  closures_waiting: ClosureWait[];
  open: { people_reports: number; customer_reports: number; held: number; appeals: number; lawful_requests: number };
  storage: { table: string; rows: number; bytes: number }[];
  storage_words: string;
}

export interface OpsPeopleReportRow extends OpsHand {
  id: string;
  reporter_id: string | null;
  detached: boolean;
  reported_id: string | null;
  reported_name: string;
  reported_gone: boolean;
  reported_suspended: boolean;
  reason: string;
  note: string;
  from_request: boolean;
  files: number;
  sealed: boolean;
  status: "open" | "reviewed";
  created_at: string;
  reviewed_by: string | null;
  reviewed_at: string | null;
  reports_against: number;
  /** A report from inside a group: of the group or of a member (group_member). */
  group_id: string | null;
  /** A member's report, still one after their account goes (reported_id null then). */
  group_member: boolean;
}

export interface OpsCustomerReportRow extends OpsHand {
  id: string;
  reporter_id: string | null;
  detached: boolean;
  tenant_id: string;
  business: string;
  reason: string;
  note: string;
  messages: number;
  status: "open" | "reviewed";
  created_at: string;
  reviewed_by: string | null;
  reviewed_at: string | null;
  /** The business it was made for, of one it is linked to. */
  from_business: string | null;
  /** Open public reports of the same business's page, forms and listing. */
  page_reports: number;
}

/** One message a report keeps, opened. */
export interface OpsReportMessage {
  id?: string;
  from_reporter: boolean;
  /** Who sent it, in a group's report (their own name). */
  sender_id?: string;
  sender?: string;
  kind: string;
  body: string;
  card?: Record<string, unknown>;
  location?: { lat: number; lng: number; label?: string };
  attachment?: { kind?: string; type?: string; size?: number; name?: string };
  deleted?: boolean;
  file?: boolean;
  file_left_out?: boolean;
  at: string;
}

export interface OpsPeopleReport {
  report: {
    id: string;
    reporter_id: string | null;
    reported_id: string | null;
    reported_name: string;
    reason: string;
    note: string;
    from_request: boolean;
    status: "open" | "reviewed";
    created_at: string;
    reviewed_by: string | null;
    reviewed_at: string | null;
    review_note: string | null;
    group_id: string | null;
    group_member: boolean;
  };
  messages: OpsReportMessage[];
  files: { message_id: string; type: string; size: number }[];
  sealed: boolean;
  /** A group's report: the group as the reporter saw it then. */
  group: { name: string; description: string; members: number; left?: boolean } | null;
}

export interface OpsCustomerReport {
  report: {
    id: string;
    reporter_id: string | null;
    tenant_id: string;
    business: string;
    reason: string;
    note: string;
    messages: { from_customer: boolean; kind: string; body: string; offer?: boolean; at: string }[] | null;
    status: "open" | "reviewed";
    created_at: string;
    reviewed_by: string | null;
    reviewed_at: string | null;
    review_note: string | null;
    /** The business it was made for, of one it is linked to. */
    from_business: string | null;
  };
}

export interface OpsHeldRow extends OpsHand {
  id: string;
  sender_id: string | null;
  sender_name: string;
  recipient_id: string | null;
  recipient_name: string;
  kind: string;
  reasons: string[];
  has_file: boolean;
  state: "held" | "released" | "confirmed";
  created_at: string;
  decided_by: string | null;
  decided_at: string | null;
  /** Held in a group: no member got it. */
  group_id: string | null;
}

export interface OpsHeld {
  held: OpsHeldRow & { file_type: string | null; file_size: number | null; decision_note: string | null; released_message: string | null };
  message: { body?: string; card?: Record<string, unknown>; location?: { lat: number; lng: number; label?: string }; name?: string };
}

export interface OpsVerdict {
  from_person: string;
  from_name: string;
  to_person: string | null;
  to_name: string;
  verdict: string;
  reasons: string[];
  at: string;
  group_id: string | null;
}

export interface OpsPersonAction {
  id: string;
  action: "warn" | "limit" | "suspend" | "close";
  reason: string;
  operator: string;
  report_id: string | null;
  until: string | null;
  lifted_at: string | null;
  lifted_by: string | null;
  lift_reason: string | null;
  closed_at: string | null;
  close_note: string | null;
  created_at: string;
  appeal_id: string | null;
  appeal_state: string | null;
  appeal_text: string | null;
  appeal_at: string | null;
}

export interface OpsPerson {
  person: {
    id: string;
    name: string;
    active: boolean;
    deleted: boolean;
    suspended: boolean;
    created_at: string;
    reports_against: number;
    held: number;
    verdicts_week: number;
    device_accounts: number;
    requests_waiting: number;
    requests_accepted: number;
    requests_refused: number;
  };
  actions: OpsPersonAction[];
  /** Their role in businesses, which a closure waits for. */
  in_business: "owns_business" | "in_business" | null;
  closures_waiting: ClosureWait[];
}

export interface OpsAppeal extends OpsHand {
  id: string;
  action_id: string;
  person_id: string;
  name: string;
  action: "warn" | "limit" | "suspend" | "close" | "group_link_off" | "group_close";
  action_reason: string;
  operator: string;
  until: string | null;
  text: string;
  state: "open" | "upheld" | "overturned";
  created_at: string;
  decided_by: string | null;
  decided_at: string | null;
  decision_note: string | null;
  /** An appeal of a group's closing, by one of its admins. */
  group_id: string | null;
}

/** What moderators did to a group (api/ops_people_groups.go). */
export interface OpsGroupAction extends Omit<OpsPersonAction, "action"> {
  action: "group_link_off" | "group_close";
}

/** GET /v1/ops/people/groups/{id}?why=: a group for moderators; never its name or messages. */
export interface OpsGroup {
  group: {
    id: string;
    created_at: string;
    created_by: string | null;
    creator_name: string;
    members: number;
    admins: number;
    link_on: boolean;
    last_message_at: string;
    closed_at: string | null;
    close_until: string | null;
    link_stopped_at: string | null;
    reports: number;
    held: number;
  } | null;
  gone: boolean;
  members: {
    person_id: string;
    name: string;
    role: "admin" | "member";
    how: string;
    joined_at: string;
    left_at: string | null;
    left_how: string | null;
    deleted: boolean;
    suspended: boolean;
  }[];
  reports: {
    id: string;
    reporter_id: string | null;
    reported_id: string | null;
    reported_name: string;
    reason: string;
    status: "open" | "reviewed";
    created_at: string;
    group_member: boolean;
  }[];
  actions: OpsGroupAction[];
}

export interface OpsLawfulRequest {
  id: string;
  authority: string;
  reference: string;
  legal_basis: string;
  person_id: string | null;
  person_name: string;
  from: string;
  to: string;
  with_person_id: string | null;
  files: boolean;
  scope_note: string;
  received_at: string;
  recorded_by: string;
  recorded_at: string;
  approved_by: string | null;
  approved_at: string | null;
  state: "recorded" | "approved" | "answered" | "refused";
  answered_by: string | null;
  answered_at: string | null;
  messages_given: number | null;
  refused_reason: string | null;
  told_at: string | null;
  not_told_reason: string | null;
  /** Group messages asked for: none, sent (their own) or seen (every one they could see). */
  groups: "none" | "sent" | "seen";
  /** When it is approved by itself: an Owner alone recorded it. */
  goes_at: string | null;
}

// Messages and addresses (docs/operator-console.md#messages-and-addresses).
export interface OpsUnsent { id: string; kind: string; channel: string; to_customer: boolean; attempts: number; at: string; fault: OpsFault | null }
export interface OpsUnsentKind { channel: string; count: number; last_at: string; fault: OpsFault | null }
export interface OpsOwnDomain { id: string; host: string; primary: boolean; verified_at: string | null; checked_at: string | null; failing_since: string | null; unverified_at: string | null; created_at: string }
export interface OpsFormState {
  id: string;
  public_id: string;
  status: string;
  environment: string;
  answers: number;
  opens_at: string | null;
  closes_at: string | null;
  full: boolean;
  guarded_since: string | null;
  guarded_until: string | null;
  suspended_at: string | null;
}
export interface OpsReach {
  unsent: OpsUnsent[];
  unsent_total: number;
  replies: OpsUnsentKind[];
  notes: OpsUnsentKind[];
  messages: { channel: string; status: string; count: number }[];
  page_address: { slug: string; status: string; edited_at: string; may_release: boolean } | null;
  domains: OpsOwnDomain[];
  sites: OpsOwnDomain[];
  forms: OpsFormState[];
  forms_total: number;
}
export interface OpsDomainCheck { checks: { type: string; name: string; purpose: string; ok: boolean; found: string[]; says: string }[]; proven: boolean; unsure: boolean; verified_at: string | null }
export interface OpsDevice { tenant_id: string | null; business: string | null; kind: string; platform: string | null; created_at: string; last_sent_at: string | null; last_ok_at: string | null; failing_since: string | null; signed_in: boolean }

// Sign-ups, and a school (docs/operator-console.md#sign-ups, #a-school).
export interface OpsSignupCount { way: string; outcome: string; week: number; month: number }
export interface OpsSignupTry { way: string; outcome: string; tries: number; last_at: string }
export interface OpsSignupCode { via: string; at: string; expires_at: string; sends: number; failures: number; locked_until: string | null; proven: boolean; went: boolean | null }
export interface OpsTerms { document: string; version: string; channel: string; asked_at: string; accepted_at: string | null; current: boolean }
export interface OpsSchool {
  setup: {
    classes: number;
    term: string | null;
    term_ends: string | null;
    term_over: boolean;
    fees: number;
    pupils: number;
    no_parent: number;
    enrolled: number;
    invoiced: number;
    accounts: boolean;
    results: boolean;
    teachers: number;
  };
  accounts: { status: string; retry: boolean; count: number; last_at: string; fault: OpsFault | null }[];
  close: { day: string; ran_at: string; reconciles: boolean; problems: number; unmatched: number } | null;
  claims: { count: number; oldest: string | null };
  pending: { count: number; oldest: string | null };
}

/** A bank account staff froze: nothing is paid to it. */
export interface OwnerReplacement {
  id: string;
  tenant: string;
  name: string;
  person: string;
  proofs: string[];
  note: string;
  asked_by: string;
  started_by: string;
  started_at: string;
  ends_at: string;
  stopped_at: string | null;
  stopped_by: string | null;
  stopped_why: string | null;
  done_at: string | null;
}

export interface OwnersSeen {
  owners: { person: string; active: boolean; locked: boolean; seen_at: string | null }[];
  replacements: OwnerReplacement[];
  /** No owner used Taskiem in the last 14 days. */
  quiet: boolean;
  asked: boolean;
}

export interface BusinessClosing {
  tenant: string;
  name: string;
  reason: string;
  closed_by: string;
  closed_at: string;
  remove_at: string;
  held: string | null;
  started_at: string | null;
  removed_at: string | null;
  reopened_at: string | null;
  reopened_by: string | null;
  reopened_why: string | null;
}

export interface FrozenAccount {
  id: string;
  last4: string;
  bank: string;
  tenant: string | null;
  name: string | null;
  person: string | null;
  reason: string;
  frozen_by: string;
  frozen_at: string;
  lifted_by: string | null;
  lifted_why: string | null;
  lifted_at: string | null;
  asked: boolean;
}

/** What some of what Taskiem pays for came to (api/ops_costs.go). */
export interface OpsCost {
  done: number;
  failed: number;
  /** Tokens of every kind, seconds, parts of texts, or templates. */
  units: number;
  output: number;
  naira: number;
  /** False when part of it has no price: naira is then without that part. */
  whole: boolean;
}

export type OpsCostKind = "ai" | "speech" | "sms" | "whatsapp" | "telegram" | "rate";

export interface OpsCostThing extends OpsCost {
  kind: OpsCostKind;
  item: string;
  /** A calling code; "" when not known, or it makes no difference. */
  country: string;
}

export interface OpsPrice {
  kind: OpsCostKind;
  item: string;
  /** "": any country. */
  country: string;
  from: string;
  currency: "NGN" | "USD";
  prices: Record<string, number>;
  by: string;
  at: string;
}

export interface OpsCosts {
  month: string;
  today: string;
  naira: number;
  whole: boolean;
  /** This month first. */
  months: { month: string; kinds: Record<string, number>; naira: number; whole: boolean }[];
  things: OpsCostThing[];
  codes: ({ way: OpsCostKind; country: string } & OpsCost)[];
  uses: ({ kind: string } & OpsCost)[];
  businesses: ({ tenant_id: string; name: string } & OpsCost)[];
  business_count: number;
  people: OpsCost;
  own: OpsCost;
  prices: OpsPrice[];
}

/** Something staff switched off for everyone (api/ops_switches.go). */
export interface OpsSwitch {
  id: string;
  what: "signup" | "publishing" | "ai" | "connector";
  name: string;
  label: string;
  reason: string;
  off_by: string;
  off_at: string;
  on_by: string | null;
  on_why: string | null;
  on_at: string | null;
  asked: boolean;
}

/** What everyone is told in the app (api/announcements.go). */
export interface OpsAnnouncement {
  id: string;
  title: string;
  words: string;
  link: string | null;
  audience: "owners" | "team" | "everyone";
  from: string;
  until: string;
  asked_by: string;
  approved_by: string;
  posted_at: string;
  stopped_at: string | null;
  stopped_by: string | null;
  stopped_why: string | null;
  people: number;
  closed: number;
  reached: number;
  businesses: number;
}

/** What Taskiem says in one language, and how much is reviewed (api/ops_translations.go). */
export interface OpsLanguage {
  tag: string;
  name: string;
  on: boolean;
  texts: number;
  reviewed: number;
  lists: number;
  lists_reviewed: number;
  changed: number;
}

export interface OpsTranslationLoad {
  id: string;
  language: string;
  reviewer: string;
  file: string;
  by: string;
  at: string;
  agreed: number;
  better: number;
  undone_at: string | null;
  undone_by: string | null;
  undone_why: string | null;
}

/** What a filled translation sheet says. */
export interface OpsSheetRead {
  agreed: number;
  better: number;
  empty: number;
  not_right: OpsSheetLine[];
  faults: OpsSheetLine[];
}

export interface OpsSheetLine {
  line: number;
  id: string;
  what: string;
}

/** A ready workflow, and how much it is used (api/ops_workflow_templates.go). */
export interface OpsWorkflowTemplate {
  id: string;
  title: string;
  summary: string;
  replaced_by?: string;
  workflows: number;
  live: number;
  businesses: number;
  lately: number;
  runs: number;
  failed: number;
  hidden: { reason: string; by: string; at: string } | null;
}

/** A version of the terms or the privacy notice (api/legal.go). */
export interface OpsLegalText {
  id: string;
  document: "terms" | "privacy";
  starts_on: string;
  words: string;
  asked_by: string;
  approved_by: string;
  published_at: string;
  withdrawn_at: string | null;
  withdrawn_by: string | null;
  withdrawn_why: string | null;
  people: number;
}

/** A public holiday (api/ops_holidays.go). */
export interface OpsHoliday {
  day: string;
  name: string;
  from: "known" | "staff" | "server";
  by: string | null;
}

/** A business's payouts or terminals that cannot be read (api/ops_payout_reads.go). */
export interface OpsPayoutRead {
  tenant: { id: string; name: string };
  connector: string;
  account: string;
  failures: number;
  last_ok_at: string | null;
  last_run_at: string | null;
  terminals: number;
  terminals_failing: number;
  fault: OpsFault | null;
  terminal_fault: OpsFault | null;
}

export interface OpsPayoutCompany {
  connector: string;
  read: number;
  failing: number;
  terminals: number;
  terminals_failing: number;
  last_ok_at: string | null;
}

/** Phones in use by the app's version (api/ops_app_versions.go); null is not known. */
export interface OpsAppVersion {
  version: string | null;
  android: number;
  ios: number;
  latest: string;
  old: boolean;
}

export interface OpsAppMinimum {
  version: string;
  was: string;
  reason: string;
  asked_by: string;
  approved_by: string;
  at: string;
}

/** What a partner may (api/ops_partners.go): 0 is no limit of its own. */
export interface PartnerMay {
  max_children: number;
  runs_per_day: number;
  runs_per_month: number;
  capabilities: string[];
}

export interface OpsPartnerRow extends PartnerMay {
  id: string;
  name: string;
  status: string;
  changed_by: string;
  changed_at: string;
  off_at: string | null;
  off_by: string | null;
  off_for: string | null;
  children: number;
  apps: number;
  runs_today: number;
  runs_month: number;
}

export interface OpsEmbedApp {
  id: string;
  name: string;
  status: "active" | "disabled";
  origins: string[];
  domains: string[];
  headless: boolean;
  white_label: boolean;
  created_at: string;
  people: number;
  last_used: string | null;
  off_at: string | null;
  off_by: string | null;
  off_for: string | null;
  was: string | null;
}

export interface OpsPartnerView {
  business: { id: string; name: string; status: string; kind: string; parent_id: string | null };
  partner: OpsPartnerRow | null;
  apps: OpsEmbedApp[];
  /** What waits for a second person: the partner's id, or an app's. */
  asked: string[];
  children: { id: string; name: string; status: string; created_at: string; runs_today: number; runs_month: number }[];
  has_more: boolean;
}

/** How a review queue went (api/ops_moderation_figures.go); times in minutes. */
export interface OpsQueueFigures {
  queue: string;
  came: number;
  decided: number;
  itself: number;
  typical: number;
  slow: number;
  in_time: number;
  outcomes: Record<string, number>;
  waiting: number;
  late: number;
  oldest: string | null;
}

export interface OpsModerationFigures {
  days: number;
  queues: OpsQueueFigures[];
  people: { who: string; decided: number; typical: number; in_time: number }[];
  checks: { what: string; verdict: string; count: number }[];
  actions: { action: string; count: number; lifted: number }[];
  not_all: boolean;
}

/** One who joined the waiting list, or wrote from the website (api/ops_website.go). */
export interface OpsWebsiteRow {
  id: number;
  at: string | null;
  said: { column: string; title: string; value: string }[];
  done: { note: string; by: string; at: string } | null;
}

export interface OpsSwitches {
  off: OpsSwitch[];
  past: OpsSwitch[];
  services: { connector: string; name: string; asked: boolean }[];
}

/** A business's plan, and what it owes for it (api/ops_invoices.go). */
export interface OpsPlanRow {
  tenant_id: string;
  name: string;
  suspended: boolean;
  plan: string;
  interval: string;
  status: string;
  period_end: string;
  trial_end: string | null;
  comp_until: string | null;
  past_due_since: string | null;
  ends: boolean;
  next_plan: string | null;
  credit_kobo: number;
  invoice_id: string | null;
  invoice: string | null;
  owed_kobo: number | null;
  due_at: string | null;
  paused_at: string | null;
  orders_stop_at: string | null;
}

export interface OpsPlanRows {
  billing: boolean;
  counts: { status: string; plan_id: string; plan: string; n: number; monthly_kobo: number }[];
  subscriptions: OpsPlanRow[];
  has_more: boolean;
}

/** One of Taskiem's invoices. begun: a plan it began to pay for, which nobody owes. */
export interface OpsInvoiceRow {
  id: string;
  tenant_id: string;
  name: string;
  number: string;
  kind: string;
  plan: string;
  status: string;
  begun: boolean;
  total_kobo: number;
  vat_kobo: number;
  issued_at: string;
  due_at: string;
  paid_at: string | null;
}

export interface OpsPaymentRow {
  id: string;
  tenant_id: string;
  name: string;
  invoice_id: string;
  invoice: string;
  provider: string;
  reference: string;
  method: string;
  status: string;
  asked_kobo: number;
  paid_kobo: number;
  currency: string;
  refunded_kobo: number;
  owed_kobo: number;
  /** How its last refund stands; null for none. */
  refund_state: OpsRefund["state"] | null;
  at: string;
}

export interface OpsRefund {
  id: string;
  amount_kobo: number;
  currency: string;
  way: "provider" | "hand";
  state: "sending" | "sent" | "done" | "failed" | "unknown";
  says: string;
  reason: string;
  asked_by: string;
  approved_by: string;
  at: string;
  ended_at: string | null;
}

export interface OpsPaymentView {
  payment: {
    id: string;
    provider: string;
    reference: string;
    method: string;
    status: string;
    channel: string;
    failure?: string;
    amount_kobo: number;
    currency: string;
    paid_kobo: number;
    /** What an invoice used of it. */
    applied_kobo: number;
    refunded_kobo: number;
    owed_kobo: number;
    created_at: string;
    verified_at?: string;
  };
  invoice: { id: string; number: string; status: string; total_kobo: number };
  tenant_id: string;
  name: string;
  closed: boolean;
  refunds: OpsRefund[];
  /** Sending it back waits in Requests. */
  asked: boolean;
  /** It is more than its invoice asks for, and may pay it. */
  can_count: boolean;
  /** Why only a person can send it back; empty when Taskiem can. */
  by_hand_only: string;
}

/** Some of a paid invoice given back: next is credit, note a credit note. */
export interface OpsCredit {
  id: string;
  way: "next" | "note";
  number: string;
  line: number | null;
  description: string;
  subtotal_kobo: number;
  vat_kobo: number;
  total_kobo: number;
  reason: string;
  asked_by: string;
  approved_by: string;
  at: string;
}

/** Papers together; what takes away is below zero. */
export interface OpsSaleSum {
  n: number;
  subtotal_kobo: number;
  vat_kobo: number;
  total_kobo: number;
}

export interface OpsSales {
  invoices: OpsSaleSum;
  cancelled: OpsSaleSum;
  notes: OpsSaleSum;
  all: OpsSaleSum;
}

/** What a payment company took and sent back; hand is sent back by hand. */
export interface OpsTakings {
  provider: string;
  currency: string;
  in: number;
  in_kobo: number;
  back: number;
  back_kobo: number;
}

export interface OpsFigures {
  issued: OpsSales;
  paid: OpsSales;
  takings: OpsTakings[];
}

export interface OpsMonth {
  month: string;
  ended: boolean;
  /** The last months nobody has closed, the oldest first. */
  open: string[];
  figures: OpsFigures;
  /** The newest first; that one stands. */
  closings: { figures: OpsFigures; note: string; by: string; at: string }[];
  /** Its figures are no longer what they were when it was closed. */
  changed: boolean;
  to_send_back: number;
  refunds_going: number;
  tax_number: boolean;
}

/** An email about a plan; to is how many addresses, null when nobody counted. */
export interface OpsBillingEmail {
  tenant_id: string;
  name: string;
  kind: string;
  subject: string | null;
  to: number | null;
  at: string;
}

export interface OpsInvoiceView {
  /** What was given back of it, and what still can be, before VAT. */
  given: {
    credits: OpsCredit[];
    left_kobo: number;
    /** Of each of its lines, in order. */
    lines: number[];
    /** Why it cannot be credit, or money; empty when it can. */
    no_credit: string;
    no_note: string;
    /** Why only a person can send money back; empty when Taskiem can. */
    by_hand_only: string;
    /** Giving some back waits in Requests. */
    asked: boolean;
  };
  /** Taskiem charges for plans here, so one can be cancelled. */
  billing: boolean;
  invoice: {
    id: string;
    number: string;
    kind: string;
    plan: string;
    interval: string;
    period_start: string;
    period_end: string;
    bill_to: { name?: string; email?: string };
    lines: { kind: string; description: string; quantity: number; unit_kobo: number; amount_kobo: number }[];
    meta?: { replaces?: string; issuer?: { name: string } };
    subtotal_kobo: number;
    vat_rate_bp: number;
    vat_kobo: number;
    total_kobo: number;
    status: string;
    issued_at: string;
    due_at: string;
    paid_at?: string;
  };
  begun: boolean;
  owed: boolean;
  closed: boolean;
  tenant_id: string;
  name: string;
  plan_status: string;
  paused_at: string | null;
  orders_stop_at: string | null;
  payments: { id: string; provider: string; reference: string; method: string; amount_kobo: number; status: string; channel: string; failure: string; at: string; verified_at: string | null }[];
  plans: { id: string; name: string; monthly_kobo: number; annual_kobo: number }[];
}

/** Who Taskiem's invoices are from. */
export interface OpsIssuer {
  name: string;
  address: string;
  tin: string;
  email: string;
  by: string;
  at: string;
}

/** How trials, parts of Taskiem and businesses go (api/ops_growth.go). */
export interface OpsTrialMonth {
  month: string;
  started: number;
  paid: number;
  on_trial: number;
  free: number;
}
export interface OpsUse {
  area: string;
  on: number;
  used: number;
  on_then: number | null;
  used_then: number | null;
}
export interface OpsGrowth {
  trials: OpsTrialMonth[];
  areas: OpsUse[];
  quiet: number;
  counted_at: string | null;
  late: boolean;
}
export interface OpsQuiet {
  id: string;
  name: string;
  plan: string | null;
  subscription_status: string | null;
  last_day: string;
  active_days: number;
  used: string[];
  case_open: boolean;
}
export interface OpsQuietRows {
  businesses: OpsQuiet[];
  has_more: boolean;
}
