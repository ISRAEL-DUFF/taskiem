// Taskiem's pages inside Telegram (docs/spec/business-apps.md §6.7;
// api/telegram_pages.go): opened by a button of the bot's chat, in
// Telegram's own window. Telegram signs who opened it; that is the whole
// sign-in, sent with every call, kept in memory only. This file is also the
// few things Telegram's window does for a page: its colours, its Back, its
// closing (https://docs.telegram-mini-apps.com/platform/methods).

let data = "";

/** What Telegram signed when it opened this page; "" on any other page. */
export const miniAppData = () => data;
/** Whether this is a page inside Telegram. */
export const inTelegram = () => data !== "";

/** Its own Back is in Telegram's bar from version 6.1. */
let version = 0;
export const telegramBack = () => version >= 6.1;

/** Reads what Telegram put after the # as it opened the page. */
export function readMiniApp(hash: string): { data: string; dark: boolean; version: number } {
  const q = new URLSearchParams(hash.replace(/^#/, ""));
  let dark = false;
  try {
    dark = isDark((JSON.parse(q.get("tgWebAppThemeParams") ?? "{}") as { bg_color?: string }).bg_color);
  } catch {
    // Not its colours: light.
  }
  return { data: q.get("tgWebAppData") ?? "", dark, version: Number.parseFloat(q.get("tgWebAppVersion") ?? "") || 0 };
}

/** Whether a colour ("#17212b") is a dark ground. */
export function isDark(colour?: string): boolean {
  const m = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(colour ?? "");
  if (!m) return false;
  const [r, g, b] = [m[1], m[2], m[3]].map((x) => Number.parseInt(x ?? "0", 16)) as [number, number, number];
  return 0.299 * r + 0.587 * g + 0.114 * b < 128;
}

/** From here on every call is this person's, as Telegram signed them. */
export function startMiniApp(m: { data: string; version: number }) {
  data = m.data;
  version = m.version;
}

interface TelegramWindow {
  TelegramWebviewProxy?: { postEvent?: (type: string, data: string) => void };
  Telegram?: { WebView?: { receiveEvent?: (type: string, data?: unknown) => void } };
  TelegramGameProxy?: { receiveEvent?: (type: string, data?: unknown) => void };
  TelegramGameProxy_receiveEvent?: (type: string, data?: unknown) => void;
}
const win = () => window as unknown as TelegramWindow;

/** Asks something of Telegram's window; nothing happens outside it. */
export function tellTelegram(type: string, about: Record<string, unknown> = {}) {
  const proxy = win().TelegramWebviewProxy;
  if (proxy?.postEvent) proxy.postEvent(type, JSON.stringify(about));
  else if (window.parent !== window) window.parent.postMessage(JSON.stringify({ eventType: type, eventData: about }), "https://web.telegram.org");
}

/** Back to the chat. */
export const closeMiniApp = () => tellTelegram("web_app_close");

/** A website, in the browser: Telegram's window on a phone opens none. */
export function openOutside(url: string) {
  if (win().TelegramWebviewProxy) tellTelegram("web_app_open_link", { url });
  else window.open(url, "_blank", "noopener,noreferrer");
}

/** Hears Back pressed in Telegram's bar. Returns how to stop. */
export function onTelegramBack(fn: () => void): () => void {
  const hear = (type: string) => {
    if (type === "back_button_pressed") fn();
  };
  const w = win();
  w.Telegram = { ...w.Telegram, WebView: { receiveEvent: hear } };
  w.TelegramGameProxy = { receiveEvent: hear };
  w.TelegramGameProxy_receiveEvent = hear;
  const onMessage = (e: MessageEvent) => {
    if (e.origin !== "https://web.telegram.org" || typeof e.data !== "string") return;
    try {
      hear((JSON.parse(e.data) as { eventType?: string }).eventType ?? "");
    } catch {
      // Not Telegram's words.
    }
  };
  window.addEventListener("message", onMessage);
  return () => {
    window.removeEventListener("message", onMessage);
    w.Telegram = { ...w.Telegram, WebView: undefined };
    w.TelegramGameProxy = undefined;
    w.TelegramGameProxy_receiveEvent = undefined;
  };
}
