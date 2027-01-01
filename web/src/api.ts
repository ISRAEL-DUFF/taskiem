// Thin client for the Taskiem REST API (api/server.go). The session is an
// HttpOnly cookie; every request carries the CSRF header the API requires.
// A field agent working in a business adds its session's header (below).

import {
  parseSession,
  sessionEnded,
  withAgentHeader,
  type AgentSession,
} from "./lib/agent";
import type { Trigger } from "@sdk/wd";
import { KEYED, NOT_ON_YOU, requestDone, requestKey, youMoneyOn, youPath } from "./lib/youMoney";

export interface Problem {
  path: string;
  message: string;
  /** In plain words, naming the step by its name (no-technical-steps N5). */
  plain?: string;
  /** Where it is put right: a web app path, or #step=<id> in the editor. */
  fix?: { label: string; path: string };
}

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public problems: Problem[] | string[] = [],
    public body: Record<string, unknown> = {},
  ) {
    super(message);
  }
}

// --- a field agent's session in a business (docs/agents.md) ---
//
// While an agent works in a business, every request but their own
// (/v1/agent/*, sign-in, /v1/me) carries X-Taskiem-Agent-Session, so the
// storefront and table pages work unchanged inside the session. The
// session is kept for the tab (sessionStorage) so a reload stays in it.

const AGENT_KEY = "taskiem.agent-session";
let agentSession: AgentSession | null = null;
const agentListeners = new Set<() => void>();
try {
  agentSession = parseSession(
    globalThis.sessionStorage?.getItem(AGENT_KEY) ?? null,
  );
} catch {
  // storage blocked: no session survives a reload
}

/** The business session the agent is working in, if any. */
export function currentAgentSession(): AgentSession | null {
  return agentSession;
}

/** Starts (or, with null, leaves) working in a business. */
export function setAgentSession(s: AgentSession | null) {
  agentSession = s;
  try {
    if (s) globalThis.sessionStorage?.setItem(AGENT_KEY, JSON.stringify(s));
    else globalThis.sessionStorage?.removeItem(AGENT_KEY);
  } catch {
    // storage blocked: kept in memory only
  }
  for (const fn of agentListeners) fn();
}

/** For useSyncExternalStore. */
export function subscribeAgentSession(fn: () => void): () => void {
  agentListeners.add(fn);
  return () => agentListeners.delete(fn);
}

function headersFor(
  path: string,
  headers: Record<string, string>,
): Record<string, string> {
  return withAgentHeader(
    path,
    { ...headers, "X-Taskiem-Request": "1" },
    agentSession?.id,
  );
}

/** A refusal saying the session ended: leave it, and tell the agent app. */
function noteEnded(status: number, body: Record<string, unknown>) {
  if (!agentSession || !sessionEnded(status, body)) return;
  const was = agentSession;
  setAgentSession(null);
  window.dispatchEvent(
    new CustomEvent("taskiem:agent-session-ended", { detail: was }),
  );
}

export async function api<T = unknown>(
  method: string,
  path: string,
  body?: unknown,
): Promise<T> {
  return request<T>(
    method,
    path,
    body === undefined ? undefined : JSON.stringify(body),
    { "Content-Type": "application/json" },
  );
}

// The server's clock, from its answers' Date header: a countdown follows
// the server's time, not the phone's (a phone set wrong by minutes would
// say a number is good when it is not). Seconds apart is the header's
// own rounding, and ignored.
let skewMs = 0;

function noteServerDate(date: string | null | undefined) {
  if (!date) return;
  const at = Date.parse(date);
  if (Number.isNaN(at)) return;
  const d = at - Date.now();
  skewMs = Math.abs(d) > 5_000 ? d : 0;
}

/** Now, by the server's clock as far as its answers tell. */
export const serverNow = () => Date.now() + skewMs;

/** POSTs a multipart form (file uploads); the browser sets its boundary. */
export function upload<T = unknown>(path: string, form: FormData, method: "POST" | "PUT" = "POST"): Promise<T> {
  return request<T>(method, path, form, {});
}

/** POSTs (or PUTs) a file as the raw request body, with its own Content-Type (storefront photos, a signature). */
export function uploadFile<T = unknown>(path: string, file: Blob, method: "POST" | "PUT" = "POST"): Promise<T> {
  return request<T>(method, path, file, {
    "Content-Type": file.type || "application/octet-stream",
  });
}

/** POSTs a multipart form (a photo with a step); the browser sets the boundary. */
export function postForm<T = unknown>(path: string, form: FormData): Promise<T> {
  return request<T>("POST", path, form, {});
}

/** PUTs a multipart form (the person's photo); the browser sets the boundary. */
export function putForm<T = unknown>(path: string, form: FormData): Promise<T> {
  return request<T>("PUT", path, form, {});
}

/** GETs a binary response (an image) with the session, as a Blob. */
export async function getBlob(asked: string): Promise<Blob> {
  const path = onYou(asked);
  const res = await fetch(path, {
    credentials: "same-origin",
    headers: headersFor(path, {}),
  });
  if (!res.ok) {
    const text = await res.text();
    let msg = text || res.statusText;
    try {
      const body = JSON.parse(text) as { error?: string };
      msg = body.error || msg;
      noteEnded(res.status, body);
    } catch {
      // not JSON: the text itself
    }
    if (res.status === 401)
      window.dispatchEvent(new Event("taskiem:unauthorised"));
    throw new ApiError(res.status, msg);
  }
  return res.blob();
}

/** The message for a request that never reached Taskiem. */
export const OFFLINE =
  "You're offline, or Taskiem can't be reached. Check your connection and try again.";

/** The refusal of a business's own thing asked on You (lib/youMoney.ts). */
const notOnYou = () => new ApiError(403, NOT_ON_YOU, [], { error: NOT_ON_YOU, code: "not_on_you" });

/** On You, a business money call goes to its /v1/me/ address. */
function onYou(path: string, body?: BodyInit): string {
  if (!youMoneyOn()) return path;
  let parsed: unknown;
  if (typeof body === "string" && path.startsWith("/v1/me/step-up/")) {
    try {
      parsed = JSON.parse(body);
    } catch {
      // not JSON: asked as it is
    }
  }
  const to = youPath(path, parsed);
  if (to === null) throw notOnYou();
  return to;
}

async function request<T>(
  method: string,
  asked: string,
  body: BodyInit | undefined,
  headers: Record<string, string>,
): Promise<T> {
  const path = onYou(asked, body);
  // Paying and buying on You: each request once, by its key (§5).
  const keyed = method === "POST" && KEYED.test(path) && !headers["Idempotency-Key"];
  if (keyed) headers = { ...headers, "Idempotency-Key": requestKey(path, typeof body === "string" ? body : "") };
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      credentials: "same-origin",
      headers: headersFor(path, headers),
      body,
    });
  } catch {
    throw new ApiError(0, OFFLINE);
  }
  noteServerDate(res.headers?.get?.("Date"));
  // Answered: the next request is a new one. Not after a 429 or a 5xx: it
  // may have been made, so asking again keeps its key (as walletPay.ts).
  if (keyed && res.status !== 429 && res.status < 500) requestDone(path);
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  let data: Record<string, unknown>;
  try {
    data = text ? (JSON.parse(text) as Record<string, unknown>) : {};
  } catch {
    data = { error: text };
  }
  if (!res.ok) {
    // A 401 that asks for another step is not this session ending: a
    // business's own sign-in first (single sign-on, a passkey, a second
    // proof), or a code or PIN that was wrong or ran out. Any other 401
    // outside signing in is (changing the phone number included).
    if (res.status === 401 && !path.startsWith("/v1/auth/") && !keepsSession(data, path))
      window.dispatchEvent(new Event("taskiem:unauthorised"));
    noteEnded(res.status, data);
    throw new ApiError(
      res.status,
      (data.error as string) ?? res.statusText,
      (data.problems as Problem[]) ?? [],
      data,
    );
  }
  // Publishing ends an onboarding on the server: the agent app checks.
  if (agentSession && method === "POST" && path === "/v1/storefront/publish") {
    window.dispatchEvent(
      new CustomEvent("taskiem:agent-published", { detail: agentSession }),
    );
  }
  return data as T;
}

/** A 401 that asks for a step while the session goes on (§5.4, §5.5). */
export function keepsSession(body: Record<string, unknown>, path = ""): boolean {
  if (switchStep(body) || body.code_wrong || body.ticket_expired || body.tries_left !== undefined || body.password_wrong || body.passkey_wrong) return true;
  // A passkey refused as a fresh proof (deleting the account, a copy of its data), not the session.
  return (path === "/v1/me/delete" || path === "/v1/me/data-copy") && /passkey/i.test(String(body.error ?? ""));
}

/** What a business asks for before a switch into it (POST /v1/me/switch). */
export function switchStep(body: Record<string, unknown>): Lock | null {
  if (body.sso_required) return "sso_required";
  if (body.passkey_required) return "passkey_required";
  if (body.second_proof_required) return "second_proof_required";
  return null;
}

/** A part of Taskiem the business turned off answers 404 with area_off.
 * For a request that is only an extra on a page, that reads as `fallback`. */
export function whenOff<T>(p: Promise<T>, fallback: T): Promise<T> {
  return p.catch((e: unknown) => (e instanceof ApiError && e.status === 404 && e.body.area_off ? fallback : Promise.reject(e)));
}

/** A unit both an edit and a newer version changed (409 from saving a version). */
export interface MergeConflict {
  path: string;
  kind: "both_changed" | "changed_and_deleted" | "both_added";
  base?: unknown;
  ours?: unknown;
  theirs?: unknown;
}

export const get = <T>(path: string) => api<T>("GET", path);
export const post = <T>(path: string, body?: unknown) =>
  api<T>("POST", path, body ?? {});
export const put = <T>(path: string, body?: unknown) =>
  api<T>("PUT", path, body ?? {});
export const patch = <T>(path: string, body?: unknown) =>
  api<T>("PATCH", path, body ?? {});
export const del = <T>(path: string, body?: unknown) =>
  api<T>("DELETE", path, body);

/** A JSON write with headers of its own (a chat tool's mark). */
export const sendWith = <T>(method: string, path: string, body: unknown, headers: Record<string, string>) =>
  request<T>(method, path, JSON.stringify(body ?? {}), {
    "Content-Type": "application/json",
    ...headers,
  });

/** A POST with an Idempotency-Key header: retried with the same key, the
 * server makes or sends nothing more (invoices: creating and sending). */
export const postOnce = <T>(path: string, key: string, body?: unknown) =>
  request<T>("POST", path, JSON.stringify(body ?? {}), {
    "Content-Type": "application/json",
    "Idempotency-Key": key,
  });

// --- response shapes ---

/** Where a connector's live output departed from its declared schema. */
export interface DriftFinding {
  connector: string;
  version: string;
  action: string;
  path: string;
  kind: "type" | "enum" | "missing";
  expected: string;
  observed: string;
  first_seen: string;
  last_seen: string;
  occurrences: number;
  last_run_id?: string;
  acknowledged_at?: string;
  acknowledged_by?: string;
  acknowledged_by_name?: string;
}

/** A version of one of the tenant's own WebAssembly connectors. */
export interface TenantConnector {
  id: string;
  version: string;
  ref: string;
  digest: string;
  uploaded_by: string;
  uploaded_by_name?: string;
  /** The live workflows with a step on its major. */
  used_by: { id: string; name: string; environment: string }[];
  uploaded_at: string;
  disabled_at?: string;
  active: boolean;
}

/** The terms and privacy notice the deployment asks people to agree to. */
export interface TermsAsked {
  url: string;
  terms_version: string;
  privacy_version: string;
}

/** What a business asks of this session before it opens (§5.4). */
export type Lock = "sso_required" | "passkey_required" | "second_proof_required";

/** The ways this person can prove a new device is theirs (never the PIN,
 * which pays and approves only). */
export interface ProofWays {
  passkey: boolean;
  email: boolean;
  /** The account's password (POST /v1/auth/second-proof/password). */
  password?: boolean;
}

/** One of the person's businesses, for the switcher. */
export interface Business {
  id: string;
  name: string;
  /** A business, or a workflows workspace; "personal" (a person's own
   * money space) is never listed, and left out here should one be. */
  kind?: "business" | "workflows" | "personal";
  /** The session is in it. */
  current?: boolean;
  locked?: boolean;
  lock?: Lock | null;
}

export interface Me {
  /** Null on the person's own side (You): a personal session. */
  tenant_id: string | null;
  /** A personal session: the person's own side, in no business. */
  personal?: boolean;
  /** Waiting for a second proof on a long unused number (Reissued.tsx):
   * nothing else is open, and nothing of the account is told. */
  held?: boolean;
  /** The person's businesses, each with what it asks first (the switcher). */
  businesses?: Business[];
  /** Whether this device must prove itself before a business opens. */
  second_proof?: { required: boolean; device_proved: boolean; ways: ProofWays };
  /** A business, or a workflows workspace (taskiem-for-everyone §18.2). */
  tenant_kind?: "business" | "workflows";
  /** Signed in only to answer invitations: no organisation yet. */
  invitations_only?: boolean;
  roles: string[];
  permissions: string[];
  user?: {
    id: string;
    email: string;
    name: string;
    email_verified?: boolean;
    email_placeholder?: boolean;
    /** Whether the person may sign in with a code or link sent to their chat. */
    chat_signin?: boolean;
    /** Whether the person signs in only with their passkey. */
    passkey_only?: boolean;
    /** The account's phone, as +234…; null when it has none. */
    phone?: string | null;
    /** The person's own photo (GET /v1/me/photo), shown on their own side only. */
    photo?: { url: string; updated_at: string } | null;
    /** In a business with no way to prove a new phone is theirs (a passkey,
     * an email or a password): asked to add one (SignInWay.tsx). */
    needs_sign_in_way?: boolean;
    /** No such way, on an account new to the apps: adding one is a step
     * before a business opens, not a reminder. */
    sign_in_way_step?: boolean;
  };
  /** Whether the member has an authenticator app enrolled for step-up. */
  totp?: boolean;
  /** How this session signed in. */
  auth_method?: "password" | "passkey" | "sso" | "chat" | "phone";
  /** An administrator who must add a passkey before anything else. */
  enrol_passkey?: boolean;
  /** Why the person is held to passkeys here: personal, deployment or business. */
  passkey_reason?: string;
  /** What the member proves themselves with to add or remove a passkey or
   * authenticator: a passkey or authenticator if they have one, else their
   * password. */
  factors?: { passkey: boolean; totp: boolean; password: boolean };
  /** A Taskiem field agent signed in as themselves: they land on the agent app. */
  field_agent?: boolean;
  /** Whether the business sees the technical parts (the Advanced switch, N0-5). */
  advanced?: boolean;
  /** The business's name, for the sidebar. */
  tenant_name?: string;
  /** Whether the business has the Schools area on (docs/schools.md). */
  schools?: boolean;
  /** Whether the person teaches a class or subject this session: Results, without the rest of Schools (docs/spec/school-results.md). */
  teaches?: boolean;
  /** The business delivers for other businesses (a rider): its chat has the Availability tool. */
  delivers?: boolean;
  /** Which parts of Taskiem the business uses, by area (docs/spec/business-areas.md). */
  areas?: Partial<Record<"storefront" | "orders" | "stock" | "money" | "links" | "schools" | "ecommerce", boolean>>;
  /** A gate session: the gate screen only; the server refuses the rest. */
  gate_only?: boolean;
  /** Decides approvals: by the permission, or by a business role a step may name. */
  decides?: boolean;
  /** A sales person's session: the order desk only; the server refuses the rest. */
  sales_only?: boolean;
  /** Terms the person has not answered yet: asked once (POST /v1/me/terms). */
  terms?: TermsAsked;
}

/** A tenant inviting the signed-in person (GET /v1/me/invitations). */
export interface Invitation {
  tenant_id: string;
  tenant: string;
  roles: string[];
  invited_at: string;
}

/** POST /v1/me/invitations/{tenant}/accept. From a personal session the
 * session moves into the business, unless its rules ask for a step first
 * (sign_in, with the ways a second proof can be given). */
export interface InvitationAccepted {
  tenant_id: string;
  roles: string[];
  personal?: boolean;
  sign_in?: Lock | "session_ended";
  ways?: ProofWays;
}

export interface WorkflowSummary {
  id: string;
  name: string;
  active_version: number | null;
  latest_version: number;
  created_at: string;
  key: string;
  /** Set when a Git-led repository holds this workflow: it is read-only here. */
  git_path: string | null;
  /** What starts it: the published version's trigger, else the latest draft's. */
  trigger?: Trigger | null;
  /** When its form was deleted; until it is published with one again. */
  form_deleted_at?: string | null;
  /** Whether its published version works in prod: stopped was taken out of it, until published again; not_promoted waits to be promoted. */
  prod?: "running" | "stopped" | "not_promoted";
  /** Runs started on each of the last 14 days, oldest first. */
  recent?: number[];
}

export interface VersionInfo {
  version: number;
  state: "draft" | "published" | "deprecated" | "archived";
  digest: string;
  created_by: string | null;
  created_at: string;
  published_by: string | null;
  published_at: string | null;
  git_commit: string | null;
  git_request: string | null;
  /** The AI build this version was saved from (the AI co-authored it). */
  ai_build?: string | null;
  /** What changed from the version before, in plain words. */
  changes?: string[];
}

export interface GitSync {
  id: string;
  commit: string;
  requested_by: string;
  status: "queued" | "running" | "deployed" | "unchanged" | "failed";
  report?: {
    commit?: string;
    error?: string;
    problems?: string[];
    tests?: { passed: number; failed: number; failures?: string[] };
    workflows?: {
      path: string;
      key: string;
      action: string;
      version?: number;
    }[];
  };
  requested_at: string;
  finished_at?: string;
}

export interface GitConnection {
  environment: string;
  provider: "github" | "gitlab" | "bitbucket";
  api_url: string;
  repo: string;
  branch: string;
  path: string;
  tests_path: string;
  mode: "platform_led" | "git_led";
  updated_at: string;
  webhook_url: string;
  last_sync?: GitSync;
}

/** A change to a Git-led connection waiting for a second person. */
export interface GitRequest {
  environment: string;
  repo: string;
  branch: string;
  mode: "platform_led" | "git_led";
  new_credentials: boolean;
  requested_by: string;
  requested_by_name: string;
  requested_at: string;
}

export interface RunSummary {
  id: string;
  workflow_id: string;
  workflow: string;
  version: number;
  environment: string;
  status: RunStatus;
  started_by: string | null;
  started_at: string;
  ended_at: string | null;
}

export type RunStatus =
  | "queued"
  | "running"
  | "waiting"
  | "needs_reconciliation"
  | "completed"
  | "failed"
  | "cancelled";

export interface RunEvent {
  seq: number;
  type: string;
  step_id?: string;
  attempt?: number;
  payload?: unknown;
  recorded_at: string;
  origin: string;
}

/** One credential a connection takes, with what guides the person pasting it. */
export interface AuthField {
  key: string;
  label: string;
  secret?: boolean;
  required?: boolean;
  /** One line of plain help. */
  help?: string;
  /** Where it is in the provider's dashboard. */
  where?: string;
  /** The provider's page that shows it. */
  link?: string;
  /** What a right value starts with, per mode (live, test). */
  prefixes?: { prefix: string; mode?: string; label?: string }[];
  /** Wrong values, with what to tell the person. */
  refuse?: { prefix: string; message: string }[];
  /** The value spans lines (a PEM key): a text area. */
  multiline?: boolean;
  /** A value Taskiem makes for the person: rsa_key_pair makes a key pair in the browser, keeps the private key and shows the public key to paste at the provider; webhook_token is made by the server when the connection is saved, never typed, and shown once inside the webhook address (ConnectionWebhook). */
  generate?: "rsa_key_pair" | "webhook_token";
}

/** A capability (schemas/capabilities-v1.json) and the rails that can do it (GET /v1/capabilities). */
export interface CapabilityInfo {
  name: string;
  title: string;
  description?: string;
  input: JSONSchemaLike;
  output?: JSONSchemaLike;
  /** Connectors (id@major) that can do it. */
  rails: string[];
  /** A normalised payment event a capability_event trigger starts on (payout.failed): not a step's capability. */
  kind?: "event";
}

type JSONSchemaLike = {
  type?: string;
  properties?: Record<string, unknown>;
  required?: string[];
} & Record<string, unknown>;

export interface ConnectorInfo {
  ref: string;
  id: string;
  version: string;
  name: string;
  /** rail: moves money; product: runs a whole process itself; tool: anything else (decision 0044). */
  kind?: "rail" | "product" | "tool";
  category?: string;
  description?: string;
  /** A rail's capabilities (schemas/capabilities-v1.json), sorted. */
  capabilities?: string[];
  auth: {
    type: string;
    fields: AuthField[] | null;
    /** Live and test as separate hosts (connector/v1 rule 17); a mode without base_url is not set up on this Taskiem. */
    modes?: { mode: string; label: string; base_url?: string }[];
    /** The action that asks the service whether the details are right; absent when Taskiem cannot. */
    test?: { action: string } | null;
    /** Declared by a connector that connects by OAuth (docs/connector-sdk.md). */
    oauth2?: {
      authorize_url: string;
      token_url: string;
      revoke_url?: string;
      scopes: string[];
      pkce: boolean;
      fields_from_token?: Record<string, string>;
      platform_client_fields?: Record<string, string>;
      linked_fields?: string[];
    };
  };
  /** For a connector with `auth.oauth2`: whether it can be connected by OAuth on this platform. */
  oauth_linkable?: boolean;
  /** For a connector whose modes are hosts: the modes it can be connected in by OAuth here. */
  oauth_modes?: string[];
  actions: Record<
    string,
    { title: string; class: string; input?: JSONSchema; output?: JSONSchema }
  >;
  triggers: string[];
  /** The settings a trigger takes (config.options), as JSON Schema, for those that declare them. */
  trigger_options?: Record<string, JSONSchema>;
  /** The triggers' titles, and the events each hears, for those that say them. */
  trigger_titles?: Record<string, string>;
  trigger_events?: Record<string, string[]>;
}

export interface Approval {
  /** Why the person cannot decide it themselves (they asked for it). */
  not_yours?: string;
  /** Who asked for it: "Obi (operator)". */
  asked_by?: string;
  run_id: string;
  step_id: string;
  workflow: string;
  environment: string;
  role: string | null;
  required: number;
  approvals: number;
  /** 1-based level of a multi-level approval, and how many there are. */
  level: number;
  levels: number;
  step_up: "whatsapp_pin" | "totp" | "passkey" | null;
  policy: string | null;
  /** Set when a delegated role makes this approval the caller's. */
  on_behalf_of?: string;
  /** The step's name (its id when it has none). */
  step_name: string;
  /** Nobody else can decide it, so the caller may approve even what they made. */
  sole_approver: boolean;
  /** The subject names a bank account this business has never paid (prod only). */
  first_payment?: boolean;
  requested_at: string;
  timeout_at: string | null;
  subject: unknown;
}

export interface Delegation {
  id: string;
  from_user: string;
  from_email: string;
  to_user: string;
  to_email: string;
  roles: string[];
  starts_at: string;
  ends_at: string;
  reason: string;
  created_at: string;
  revoked_at: string | null;
}

export interface PublishRequest {
  workflow_id: string;
  workflow: string;
  version: number;
  requested_by: string;
  requested_at: string;
  status: string;
  /** What publishing it changes, in plain words, from what is live. */
  changes?: string[];
  requested_by_name?: string;
  /** You asked for it: you cannot publish it, and may take it back. */
  asked?: boolean;
  /** You wrote the version: you cannot publish it. */
  wrote?: boolean;
}

export interface PolicyVersion {
  name: string;
  version: number;
  document: unknown;
  state: "pending" | "active" | "superseded" | "rejected";
  created_by: string;
  created_at: string;
  decided_by: string | null;
  decided_at: string | null;
  created_by_name?: string;
  /** You saved it, so you cannot approve it. */
  yours?: boolean;
}

/** What saving a policy came to. */
export interface PolicySaved {
  name: string;
  version: number;
  state: "pending" | "active";
  /** The newest version already said exactly this: nothing was saved. */
  unchanged?: boolean;
  /** What a valid policy would still trip on, in words. */
  warnings?: string[];
}

export interface TriggerInfo {
  id: string;
  environment: string;
  type: string;
  version: number;
  path?: string;
  auth?: string;
  secret_name?: string;
  connector?: string;
  trigger?: string;
  cron?: string;
  timezone?: string;
  next_fire_at?: string;
  url?: string;
  /** A remotely registered trigger: the subscription Taskiem keeps at the provider (decision 0021). */
  remote?: RemoteSubscription;
  /** Taskiem also asks the provider every few minutes, so setting the address up there is optional. */
  polled?: boolean;
  poll_minutes?: number;
  /** How a service's events reach it: the address is pasted there, through Taskiem's own app, only by Taskiem asking, or given by the connection. */
  arrives?: "paste" | "app" | "asked" | "given";
  /** The part of url to replace with the connection's own secret. */
  placeholder?: string;
  /** What to do for the service's events to be taken. */
  verification?: string;
  /** The service's connections, when there is more than one; url is the first one's. */
  connections?: string[];
  /** The connector's name, for a connector event. */
  service?: string;
  /** An email trigger's address (decision 0038). */
  email?: string;
}

/** A mail provider's request to confirm forwarding to a workflow's address. */
export interface EmailConfirmation {
  provider: string;
  code?: string;
  link?: string;
  for?: string;
  received_at: string;
}

/** A message that arrived at a workflow's address: what came of it, not its content. */
export interface EmailMessage {
  id: string;
  sender_domain: string | null;
  size: number;
  attachments: number;
  status: "started" | "refused" | "confirmation";
  note: string | null;
  run_id: string | null;
  received_at: string;
}

/** A workflow's email address in one environment. */
export interface EmailEndpoint {
  id: string;
  environment: string;
  address: string;
  status: "live" | "closed" | "suspended";
  version: number;
  senders: string[];
  attachments: "keep" | "ignore";
  confirmation: EmailConfirmation | null;
  messages: EmailMessage[];
}

/** A provider subscription Taskiem created for a trigger (a Xenibase webhook). */
export interface RemoteSubscription {
  id: string;
  environment: string;
  connector: string;
  trigger: string;
  /** ok, pending, failed, failing, paused, broken, missing or removing */
  health: string;
  status_reason: string | null;
  last_error: string | null;
  checked_at: string | null;
  last_test_at: string | null;
}

// A JSON Schema as connector manifests and WD inputs use it.
export interface JSONSchema {
  type?: string | string[];
  title?: string;
  description?: string;
  properties?: Record<string, JSONSchema>;
  required?: string[];
  items?: JSONSchema;
  enum?: unknown[];
  default?: unknown;
  format?: string;
  minimum?: number;
  maximum?: number;
  $ref?: string;
}
