import { brandFile } from "./brand";
// Line icons for the navigation, empty states and icon buttons (24-unit
// grid, drawn with currentColor). Decorative only: the link's or button's
// text, or its aria-label, is its accessible name.
const paths: Record<string, string> = {
  start: "M5 12l4 4L19 6",
  dashboard: "M4 13h6V4H4zm10 7h6V11h-6zM4 20h6v-4H4zm10-11h6V4h-6z",
  workflows: "M6 3v6m0 6v6M6 9a3 3 0 100 6 3 3 0 000-6zm12-6a3 3 0 100 6 3 3 0 000-6zm0 6v3a3 3 0 01-3 3H9",
  templates: "M4 5a1 1 0 011-1h5v16H5a1 1 0 01-1-1zm10-1h5a1 1 0 011 1v5h-6zm0 10h6v5a1 1 0 01-1 1h-5z",
  tables: "M4 5h16v14H4zM4 10h16M4 15h16M10 5v14",
  runs: "M8 5v14l11-7z",
  approvals: "M9 12l2 2 4-4M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6z",
  policies: "M4 6h16M4 12h10M4 18h7M17 15l2 2 3-3",
  connections: "M9 15l6-6M10 6l1-1a4 4 0 016 6l-1 1M14 18l-1 1a4 4 0 01-6-6l1-1",
  catalogue: "M3 7l9-4 9 4-9 4zm0 5l9 4 9-4M3 17l9 4 9-4",
  settings: "M12 9a3 3 0 100 6 3 3 0 000-6zm7.4 3a7.4 7.4 0 00-.1-1.2l2-1.6-2-3.4-2.4 1a7 7 0 00-2-1.2L14.5 3h-5l-.4 2.6a7 7 0 00-2 1.2l-2.4-1-2 3.4 2 1.6a7.4 7.4 0 000 2.4l-2 1.6 2 3.4 2.4-1a7 7 0 002 1.2l.4 2.6h5l.4-2.6a7 7 0 002-1.2l2.4 1 2-3.4-2-1.6c.1-.4.1-.8.1-1.2z",
  alerts: "M6 16V11a6 6 0 1112 0v5l2 2H4zm4 4a2 2 0 004 0",
  bell: "M6 16V11a6 6 0 1112 0v5l2 2H4zm4 4a2 2 0 004 0",
  audit: "M9 4h6l1 2h3v15H5V6h3zm0 8h6m-6 4h4",
  reports: "M5 20V10m7 10V4m7 16v-7",
  members: "M9 11a4 4 0 100-8 4 4 0 000 8zm-6 10a6 6 0 0112 0M17 11a3 3 0 100-6m4 16a5 5 0 00-4-5",
  billing: "M3 7a2 2 0 012-2h14a2 2 0 012 2v10a2 2 0 01-2 2H5a2 2 0 01-2-2zm0 3h18M7 15h4",
  keys: "M15 7a4 4 0 11-3.9 5H3v3h3v3h3v-3h2.1A4 4 0 0115 7zm1 3h.01",
  menu: "M4 6h16M4 12h16M4 18h16",
  close: "M6 6l12 12M18 6L6 18",
  filter: "M4 7h16M7 12h10M10 17h4",
  search: "M11 18a7 7 0 100-14 7 7 0 000 14zm9 2l-4.3-4.3",
  plus: "M12 5v14M5 12h14",
  forms: "M6 3h9l4 4v14H6zM14 3v5h5M9 12h7M9 16h5",
  inbox: "M4 13l2-8h12l2 8M4 13v6h16v-6M4 13h5l1 2h4l1-2h5",
  storefront: "M4 9l1.5-5h13L20 9M4 9v11h16V9M4 9a2.7 2.7 0 005.3 0 2.7 2.7 0 005.4 0A2.7 2.7 0 0020 9M10 20v-5h4v5",
  home: "M3 10.5L12 3l9 7.5V20a1 1 0 01-1 1h-5v-6H9v6H4a1 1 0 01-1-1z",
  schools: "M2 9l10-5 10 5-10 5zm4 2v5c0 1.7 2.7 3 6 3s6-1.3 6-3v-5M22 9v6",
  activity: "M3 12h4l3-8 4 16 3-8h4",
  orders: "M6 7h12l-1 13H7zM9 7a3 3 0 016 0",
  chevron: "M9 6l6 6-6 6",
  more: "M5 12h.01M12 12h.01M19 12h.01",
  sparkle: "M12 3v4M12 17v4M3 12h4M17 12h4M6 6l2.5 2.5M15.5 15.5L18 18M6 18l2.5-2.5M15.5 8.5L18 6",
  refund: "M9 14L4 9l5-5M4 9h10.5a5.5 5.5 0 010 11H11",
  lock: "M6 11h12v9H6zM8 11V8a4 4 0 018 0v3",
  eye: "M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12zm10 3a3 3 0 100-6 3 3 0 000 6z",
  "eye-off": "M3 3l18 18M10.6 5.1A10.7 10.7 0 0112 5c6.4 0 10 7 10 7a17.6 17.6 0 01-3.1 4M6.6 6.6C3.9 8.4 2 12 2 12s3.6 7 10 7a9.8 9.8 0 005.4-1.6M9.9 9.9a3 3 0 004.2 4.2",
  warn: "M12 4l9 16H3zM12 10v4M12 17v.5",
  fingerprint: "M6.5 7.5A7 7 0 0119 12v2M5 11.5V12c0 3 .7 5.5 2 7.5M9 21c-1-2-1.5-4.5-1.5-9a4.5 4.5 0 019 0v1.5M12 12v1.5c0 3 .7 5.5 2 7.5M16.5 16.5c0 1.5.3 3 .8 4",
  clock: "M12 7v5l3 2M12 21a9 9 0 100-18 9 9 0 000 18z",
  bolt: "M13 3L5 14h6l-1 7 8-11h-6z",
  invoices: "M6 3h12v18l-3-2-3 2-3-2-3 2zM9 8h6M9 12h6M9 16h3",
  money: "M3 6h18v12H3zM12 9a3 3 0 100 6 3 3 0 000-6zM6.5 9.5v.01M17.5 14.5v.01",
  // Money › Transactions: money going both ways.
  transactions: "M4 8h14M14 4l4 4-4 4M20 16H6M10 12l-4 4 4 4",
  info: "M12 21a9 9 0 100-18 9 9 0 000 18zM12 11v5M12 8v.01",
  calendar: "M4 6h16v14H4zM4 10h16M8 3v4M16 3v4M8 14h2M12 14h2M16 14h.01",
  // The message menu's: reply, copy, forward, delete.
  reply: "M9 17l-5-5 5-5M4 12h10a6 6 0 016 6v1",
  forward: "M15 7l5 5-5 5M20 12H10a6 6 0 00-6 6v1",
  copy: "M9 9h11v11H9zM15 9V4H4v11h5",
  trash: "M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3",
  back: "M15 6l-6 6 6 6",
  // The chat's: ticks (sent, delivered), the emoji panel, send, and "to the newest".
  tick: "M5 13l4 4L19 7",
  "tick-double": "M1.5 13l4 4L14 8M9.5 16.5l.5.5L20 7",
  emoji: "M12 21a9 9 0 100-18 9 9 0 000 18zM8.5 14a4.5 4.5 0 007 0M9 9.5v.01M15 9.5v.01",
  send: "M21 3L3 11l7 3 3 7zM10 14L21 3",
  down: "M6 9l6 6 6-6",
  "arrow-up": "M12 19V5M5 12l7-7 7 7",
  "money-in": "M17 7L7 17M16 17H7V8",
  "money-out": "M7 17L17 7M8 7h9v9",
  "arrow-right": "M5 12h14M13 5l7 7-7 7",
  package: "M4 8h16v11a2 2 0 01-2 2H6a2 2 0 01-2-2zM3 4h18v4H3zM10 12h4",
  star: "M12 3l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.4 2.9 1-6.1L3.2 9.5l6.1-.9z",
  image: "M4 5h16v14H4zM4 16l5-5 4 4 3-3 4 4M15 9h.01",
  link: "M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1",
  pin: "M9 3h6l-1 6 3 3H7l3-3zM12 12v9",
  place: "M12 21s-6.5-5.7-6.5-11a6.5 6.5 0 0113 0c0 5.3-6.5 11-6.5 11zM12 12.5a2.5 2.5 0 100-5 2.5 2.5 0 000 5z",
  mute: "M6 16V11a6 6 0 019-5.2M18 11v5l2 2H8M4 4l16 16",
  // The workflow builder's.
  chat: "M21 12a8 8 0 01-11.6 7.1L4 20l1.1-4.4A8 8 0 1121 12z",
  mail: "M3 5h18v14H3zM3 7l9 6 9-6",
  card: "M2 5h20v14H2zM2 10h20M6 15h4",
  split: "M4 12h6l4-6h6M10 12l4 6h6",
  retry: "M20 12a8 8 0 11-2.3-5.6M20 4v4h-4",
  archive: "M3 5h18v4H3zM5 9v10h14V9M10 13h4",
  unlink: "M9 15l6-6M7.5 12.5l-1.2 1.2a3.5 3.5 0 005 5l1.2-1.2M16.5 11.5l1.2-1.2a3.5 3.5 0 00-5-5l-1.2 1.2",
  loop: "M17 2l4 4-4 4M3 11V9a3 3 0 013-3h15M7 22l-4-4 4-4M21 13v2a3 3 0 01-3 3H3",
  code: "M8 7l-5 5 5 5M16 7l5 5-5 5",
  play: "M7 5l12 7-12 7z",
  pause: "M8 5v14M16 5v14",
  undo: "M9 14L4 9l5-5M4 9h10a6 6 0 010 12h-3",
  redo: "M15 14l5-5-5-5M20 9H10a6 6 0 000 12h3",
  fit: "M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5",
  tidy: "M3 4h7v6H3zM14 4h7v6h-7zM8.5 14h7v6h-7z",
  note: "M5 4h14v11l-5 5H5zM14 20v-5h5",
  pencil: "M4 20h4L19 9l-4-4L4 16z",
  check: "M5 12l5 5 9-10",
  minus: "M5 12h14",
  // The conversation's composer and its files.
  attach: "M20 11.5l-8.1 8.1a5 5 0 01-7.1-7.1l8.5-8.5a3.3 3.3 0 014.7 4.7l-8.5 8.5a1.7 1.7 0 01-2.4-2.4L15 7",
  camera: "M3 8h4l2-3h6l2 3h4v12H3zM12 10a4 4 0 100 8 4 4 0 000-8z",
  mic: "M12 3a3 3 0 00-3 3v6a3 3 0 006 0V6a3 3 0 00-3-3zM5 11a7 7 0 0014 0M12 18v3",
  file: "M6 3h9l4 4v14H6zM14 3v5h5",
  // Chat tools (chat-tools.md): a product, the tools button, stock, a price list.
  box: "M3 7l9-4 9 4-9 4zM3 7v10l9 4 9-4V7M12 11v10",
  grid: "M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z",
  bank: "M3 10l9-6 9 6M5 10v8M10 10v8M14 10v8M19 10v8M3 20h18",
  store: "M4 20V10l8-6 8 6v10zM9 20v-6h6v6",
  tag: "M20 12l-8 8-9-9V3h8zM7.5 7.5h.01",
  // The shop (docs/spec/mobile-app-look.md, "The shop"): saved, the bag, shared.
  heart: "M12 20s-7.5-4.6-7.5-10.2a4.3 4.3 0 0 1 7.5-2.9a4.3 4.3 0 0 1 7.5 2.9C19.5 15.4 12 20 12 20z",
  bag: "M6 8h12l-1 12H7zM9 8V7a3 3 0 0 1 6 0v1",
  // Delivery, beside Pickup's bag (the order review's switch).
  bike: "M2.5 16.5a3 3 0 106 0 3 3 0 10-6 0zM15.5 16.5a3 3 0 106 0 3 3 0 10-6 0zM5.5 16.5l4-7h5l4 7M9.5 9.5l-1-3h-2M14.5 9.5l1-3h2",
  share: "M12 15V4M8 8l4-4 4 4M5 13v6h14v-6",
  download: "M12 4v11M7 10l5 5 5-5M5 15v4h14v-4",
  // Buying bills (docs/spec/bills-airtime.md): airtime, data, TV.
  phone: "M8 3h8a1 1 0 011 1v16a1 1 0 01-1 1H8a1 1 0 01-1-1V4a1 1 0 011-1zM11 18h2",
  data: "M3 9a13 13 0 0118 0M6 12.5a8.5 8.5 0 0112 0M9 16a4 4 0 016 0M12 19.5h.01",
  tv: "M3 7h18v12H3zM8 3l4 4 4-4M9 22h6",
  // Paying together (docs/spec/pay-together.md): water, a repair.
  drop: "M12 3.5s6 6.4 6 10.5a6 6 0 01-12 0c0-4.1 6-10.5 6-10.5zM9.5 14.5a2.5 2.5 0 002 2.4",
  gift: "M4 11.5h16V20H4zM3 7.5h18v4H3zM12 7.5V20M12 7.5S10.6 3.5 8.2 3.5a2 2 0 00 0 4zM12 7.5s1.4-4 3.8-4a2 2 0 01 0 4z",
  bus: "M5 4.5h14V17H5zM5 11h14M8 17v2.5M16 17v2.5M8.2 14h.01M15.8 14h.01",
  wrench: "M14.5 6.5a4 4 0 015-1.2l-2.6 2.6 1.9 1.9 2.6-2.6a4 4 0 01-5.3 5L9 19.3a2 2 0 01-2.9-2.9l7.1-7.1a4 4 0 011.3-2.8z",
};

export function Icon({ name, className }: { name: string; className?: string }) {
  const d = paths[name];
  if (!d) return null;
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.7} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false" className={className}>
      <path d={d} />
    </svg>
  );
}

/** Taskiem's own mark, where it writes in a chat: as on its app and its
 * profile photo elsewhere. */
export function TaskiemMark() {
  return <img className="taskiem-mark" src={brandFile("mark.svg")} alt="" width={42} height={42} />;
}
