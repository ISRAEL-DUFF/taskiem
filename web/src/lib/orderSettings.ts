// Orders settings on the web (docs/spec/busy-day.md, phase 3; the drawing's
// "7 · Orders settings"): auto-accept for each place, the stages the
// business uses and what it calls them, and its day. The page is
// pages/OrderSettings.tsx; the words it shows and what it sends are here,
// as pure helpers tested on their own.
import type { Hours } from "./storefront";

/** How the business works its orders (GET/PUT /v1/order-settings). */
export interface OrderSettings {
  working_on: boolean;
  working_name: string;
  /** A second named working step; empty or missing: none. */
  working2_name?: string;
  ready_on: boolean;
  ready_name: string;
  on_the_way_on: boolean;
  on_the_way_name: string;
  /** "22:00": when the business's day ends. */
  day_end: string;
  take_idle_minutes: number;
}

/** One of the business's places, with whether it accepts by itself. */
export interface OrderPlace {
  id: string;
  name: string;
  address?: string;
  pickup?: boolean;
  zones?: unknown[];
  main?: boolean;
  auto_accept?: boolean;
  /** Its customers see how long its orders usually take (phase 6). */
  show_wait?: boolean;
  /** Its own opening hours (phase 7); none, the shop's. */
  hours?: Hours;
}

export interface OrderSettingsView {
  settings: OrderSettings;
  stages?: { stage: string; name: string }[];
  places?: OrderPlace[];
  /** The shop's delivery areas, which a place may serve (phase 7). */
  zones?: string[];
  /** The places the caller works, when limited to some; absent, every place. */
  my_places?: string[];
}

/** Asked before the second step is no longer used: its unfinished orders
 * are shown in the next step the business uses. */
export function dropSecondStepAsk(s: OrderSettings): string {
  const to = s.ready_on ? s.ready_name || "Ready" : s.on_the_way_on ? s.on_the_way_name || "On the way" : s.working_name || "Preparing";
  return `Stop using ${s.working2_name}? Unfinished orders in ${s.working2_name} move to ${to}. Nobody is told.`;
}

export const SETTINGS_PATH = "/v1/order-settings";
export const placePath = (id: string) => `/v1/order-places/${encodeURIComponent(id)}`;

/** What an auto-accept row is called: with one place the row is the
 * business's own ("Main" is never shown); with several, each place's name. */
export function autoAcceptTitle(place: OrderPlace, count: number): string {
  if (count <= 1) return "Accept every order by itself";
  return place.name.trim() || "A place with no name";
}

/** The line under an auto-accept row. */
export function autoAcceptLine(on: boolean): string {
  return on ? "Customers and businesses" : "Every order waits for someone";
}

/** Asked before auto-accept is turned on: the orders waiting go too. */
export const AUTO_ACCEPT_ASK =
  "Turn on auto-accept? Orders waiting now are accepted too, and each customer is told and sent how to pay.";

/** What is said once an auto-accept switch has been saved. */
export function autoAcceptNotice(on: boolean, title: string, count: number): string {
  const what = on ? "Auto-accept on" : "Auto-accept off";
  return count > 1 ? `${what} for ${title}` : what;
}

/** What a Customers row is called: with one place the switch's own words;
 * with several, each place's name (busy-day.md phase 6). */
export function showWaitTitle(place: OrderPlace, count: number): string {
  if (count <= 1) return "Show how long orders usually take";
  return place.name.trim() || "A place with no name";
}

/** A Customers switch's name, unique beside the place's Auto-accept one. */
export function showWaitSwitchName(place: OrderPlace, count: number): string {
  const title = showWaitTitle(place, count);
  return count <= 1 ? title : `Show how long orders usually take at ${title}`;
}

/** The line under a Customers row. */
export function showWaitLine(on: boolean): string {
  return on ? "On: customers see how long orders usually take to be ready" : "Off: customers see the stage only";
}

/** What is said once a Customers switch has been saved. */
export function showWaitNotice(on: boolean, title: string, count: number): string {
  const what = on ? "Customers now see how long orders usually take" : "Customers now see the stage only";
  return count > 1 ? `${what} at ${title}` : what;
}

/** Whether some place accepts by itself (the queue's empty To accept). */
export function someAutoAccept(places: OrderPlace[] | undefined): boolean {
  return (places ?? []).some((p) => p.auto_accept === true);
}

/** The queue's empty line for a stage. */
export function emptyStageWords(stage: string | undefined, name: string | undefined, autoAccept: boolean): string {
  if (stage === "to_accept" && autoAccept) return "Nothing to accept. Auto-accept is on.";
  return name ? `Nothing in ${name} right now.` : "No orders here right now.";
}

/** The times a day may end at, in order: from the evening into the night. */
export const DAY_ENDS = ["18:00", "19:00", "20:00", "21:00", "22:00", "23:00", "00:00", "01:00", "02:00", "03:00"];

/** "22:00" as people say it: "10pm", "Midnight", "1:30am". */
export function timeLabel(hhmm: string): string {
  const m = /^(\d{1,2}):(\d{2})$/.exec(hhmm.trim());
  if (!m) return hhmm;
  const h = Number(m[1]);
  const min = m[2] ?? "00";
  if (h > 23 || Number(min) > 59) return hhmm;
  if (h === 0 && min === "00") return "Midnight";
  if (h === 12 && min === "00") return "Midday";
  const h12 = h % 12 === 0 ? 12 : h % 12;
  return `${h12}${min === "00" ? "" : `:${min}`}${h < 12 ? "am" : "pm"}`;
}

/** The day's end choices, with the business's own time kept when it is
 * not one of them. */
export function dayEndOptions(current?: string): { value: string; label: string }[] {
  const list = [...DAY_ENDS];
  if (current && !list.includes(current)) list.unshift(current);
  return list.map((v) => ({ value: v, label: timeLabel(v) }));
}

/** How long an order someone is on stays theirs while idle. */
export const IDLE_MINUTES = [15, 30, 45, 60, 90, 120];

/** 90 → "1 hour 30 minutes". */
export function minutesLabel(n: number): string {
  const h = Math.floor(n / 60);
  const m = n % 60;
  const hours = h === 0 ? "" : h === 1 ? "1 hour" : `${h} hours`;
  const mins = m === 0 ? "" : m === 1 ? "1 minute" : `${m} minutes`;
  return [hours, mins].filter(Boolean).join(" ") || "0 minutes";
}

export function idleOptions(current?: number): { value: number; label: string }[] {
  const list = [...IDLE_MINUTES];
  if (current !== undefined && !list.includes(current)) {
    list.push(current);
    list.sort((a, b) => a - b);
  }
  return list.map((v) => ({ value: v, label: minutesLabel(v) }));
}

const FIELDS: (keyof OrderSettings)[] = [
  "working_on",
  "working_name",
  "working2_name",
  "ready_on",
  "ready_name",
  "on_the_way_on",
  "on_the_way_name",
  "day_end",
  "take_idle_minutes",
];

/** Only the fields that changed, to send with PUT /v1/order-settings (a
 * missing second step and an empty one are the same). */
export function changedFields(before: OrderSettings, after: Partial<OrderSettings>): Partial<OrderSettings> {
  const out: Partial<OrderSettings> = {};
  for (const k of FIELDS) {
    if (!(k in after)) continue;
    let was: unknown = before[k];
    let now: unknown = after[k];
    if (typeof now === "string") now = now.trim();
    if (k === "working2_name") {
      was = was ?? "";
      now = now ?? "";
    }
    if (was !== now) (out as Record<string, unknown>)[k] = now;
  }
  return out;
}

/** A stage's name as typed: 1 to 30 letters (the second step may be empty). */
export function nameOk(typed: string, mayBeEmpty = false): boolean {
  const n = [...typed.trim()].length;
  return (mayBeEmpty || n > 0) && n <= 30;
}

/** The stages the page lists, with their switch and name fields. */
export const STAGE_ROWS = [
  { on: "working_on", name: "working_name", fallback: "Preparing", line: "Accepted orders are worked on" },
  { on: "ready_on", name: "ready_name", fallback: "Ready", line: "Done and waiting to be picked up or sent" },
  { on: "on_the_way_on", name: "on_the_way_name", fallback: "On the way", line: "Out with a rider" },
] as const;

/** The line under a stage's row. */
export function stageLine(on: boolean, line: string): string {
  return on ? line : "Not used: orders skip it";
}

/** What is said once a setting is saved. */
export function savedNotice(changed: Partial<OrderSettings>, view: OrderSettings): string {
  const keys = Object.keys(changed);
  if (keys.length !== 1) return "Saved";
  switch (keys[0]) {
    case "working_on":
      return view.working_on ? `${view.working_name} is used` : `${view.working_name} is not used`;
    case "ready_on":
      return view.ready_on ? `${view.ready_name} is used` : `${view.ready_name} is not used`;
    case "on_the_way_on":
      return view.on_the_way_on ? `${view.on_the_way_name} is used` : `${view.on_the_way_name} is not used`;
    case "working2_name":
      return view.working2_name ? `Second step: ${view.working2_name}` : "No second step";
    case "day_end":
      return `The day ends at ${timeLabel(view.day_end)}`;
    case "take_idle_minutes":
      return `Orders are let go after ${minutesLabel(view.take_idle_minutes)}`;
    default:
      return "Name saved";
  }
}
