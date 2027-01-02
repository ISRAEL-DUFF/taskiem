import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Link, Navigate, Route, Routes, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { ApiError, get, post } from "../api";
import { Icon } from "../icons";
import { appPath, appStands, appWaits, findApp, parseAppCard, readApps, type AppCard } from "../lib/bizapps";
import { ChatLook } from "../lib/look";
import { closeMiniApp, inTelegram, onTelegramBack, openOutside, readMiniApp, startMiniApp, telegramBack, tellTelegram } from "../lib/miniapp";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { holdYouMoney } from "../lib/youMoney";
import { applyTheme } from "../theme";
import { ErrorBox, PageHeader, Skeleton, useLoad } from "../ui";
import { NoVoice } from "../voice";
import { AppChatCard, AppMark, AppName, AppSheets, type AppSheetOf } from "./BizAppCard";
import { AgreementPage } from "./BizAppRepeat";
import { DiscoverAppPage, DiscoverAppsPage } from "./DiscoverApps";

// A person's apps inside Telegram (docs/spec/business-apps.md §6.7): what a
// card in the bot's chat cannot do with a button. A form, a company's PIN, a
// payment and an app's home open here, drawn by the same parts as the Taskiem
// chat. Telegram's signed data is the sign-in (api/telegram_pages.go): there
// is no session, and a PIN typed here is never a message in the chat.

/** The addresses of these pages (App.tsx). */
export const TELEGRAM_APPS = /^\/tg\/(apps|find(\/[a-z0-9]+)?|app\/[a-z0-9]+|plan\/[0-9a-f-]{36}|card\/[0-9a-f-]{36})\/?$/i;

function start() {
  if (inTelegram()) return;
  const m = readMiniApp(window.location.hash);
  if (!m.data) return;
  startMiniApp(m);
  holdYouMoney();
  applyTheme(m.dark ? "dark" : "light");
}

export function TelegramApps() {
  useState(start);
  const loc = useLocation();
  const [ended, setEnded] = useState(false);
  useEffect(() => {
    // What Telegram signed is kept in memory, not in the address.
    if (window.location.hash) window.history.replaceState(window.history.state, "", loc.pathname + loc.search);
    tellTelegram("web_app_ready");
    tellTelegram("web_app_expand");
    const end = () => setEnded(true);
    window.addEventListener("taskiem:unauthorised", end);
    return () => window.removeEventListener("taskiem:unauthorised", end);
    // Once, as the page opens.
  }, []);
  return (
    <main
      className="tg-page"
      data-testid="tg-page"
      onClick={(e) => {
        const a = e.target instanceof Element ? e.target.closest("a") : null;
        if (!a || a.target !== "_blank" || !a.href.startsWith("https://")) return;
        e.preventDefault();
        openOutside(a.href);
      }}
    >
      <ChatLook />
      <NoVoice />
      {!inTelegram() ? (
        <Said title="Open this in Telegram">This page opens from a button in Taskiem’s chat in Telegram.</Said>
      ) : ended ? (
        <Said title="Open it again from the chat">This page was open too long, or this Telegram is not joined to a Taskiem account now. Go back to the chat and press the button again.</Said>
      ) : (
        <Routes>
          <Route path="/tg/apps" element={<Apps />} />
          <Route path="/tg/find" element={<Inside><DiscoverAppsPage /></Inside>} />
          <Route path="/tg/find/:handle" element={<Inside><DiscoverAppPage /></Inside>} />
          <Route path="/tg/plan/:id" element={<Inside><AgreementPage /></Inside>} />
          <Route path="/tg/app/:handle" element={<OneApp />} />
          <Route path="/tg/card/:id" element={<OneCard />} />
        </Routes>
      )}
    </main>
  );
}

function Said({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="tg-said">
      <h1>{title}</h1>
      <p>{children}</p>
      {inTelegram() && <ToChat />}
    </div>
  );
}

const ToChat = () => (
  <button type="button" className="link tg-chat" onClick={closeMiniApp} data-testid="tg-close">
    Back to the chat
  </button>
);

/** Back, in Telegram's own bar; on the page where that bar has none. */
function Back({ on, go }: { on: boolean; go: () => void }) {
  const native = telegramBack();
  useEffect(() => {
    if (!native) return;
    tellTelegram("web_app_setup_back_button", { is_visible: on });
    if (on) return onTelegramBack(go);
  }, [on, go, native]);
  if (!on || native) return null;
  return (
    <button type="button" className="link tg-back" onClick={go}>
      Back
    </button>
  );
}

/** Whether a page before this one was one of ours. */
function useCameFrom() {
  const nav = useNavigate();
  const loc = useLocation();
  const go = useCallback(() => void nav(-1), [nav]);
  return { on: loc.key !== "default", go };
}

function Inside({ children }: { children: ReactNode }) {
  const from = useCameFrom();
  return (
    <>
      <Back {...from} />
      {children}
    </>
  );
}

/** /tg/apps: the person's apps, and finding more. */
function Apps() {
  const [q] = useSearchParams();
  return q.has("find") ? <Navigate to="/tg/find" replace /> : <YourApps />;
}

function YourApps() {
  const from = useCameFrom();
  const apps = useLoad(readApps, []);
  return (
    <>
      <Back {...from} />
      <PageHeader title="Your apps" description="Companies you use from your Taskiem chat." />
      <ErrorBox error={apps.error} />
      {!apps.data && !apps.error && <Skeleton rows={3} />}
      {apps.data?.length === 0 && <p className="hint">No apps yet. When a company gives you its word for Taskiem, type it after / in the chat, like /gorro.</p>}
      {!!apps.data?.length && (
        <ul className="items" aria-label="Your apps">
          {apps.data.map((a) => (
            <li key={a.handle} data-testid="tg-app" data-handle={a.handle}>
              <Link className="item" to={`/tg/app/${encodeURIComponent(a.handle)}`}>
                <AppMark name={a.name} colour={a.colour} size={40} />
                <span className="grow">
                  <span className="item-top">
                    <span className="title">
                      <AppName name={a.name} checked={!!a.checked_at} />
                    </span>
                  </span>
                  <span className="sub">{appStands(a) || appWaits(a) || a.about}</span>
                </span>
                <Icon name="chevron" className="go" />
              </Link>
            </li>
          ))}
        </ul>
      )}
      <Link className="tk-btn soft tg-find" to="/tg/find">
        Find more apps
      </Link>
    </>
  );
}

/** One card on the page; id is its message in the Taskiem chat, "" for the
 * app's home, which is in no chat. */
interface Shown {
  id: string;
  c: AppCard;
}

const shownOf = (m: TaskiemMessage | undefined): Shown | undefined => {
  const c = m?.kind === "app" ? parseAppCard(m.text) : null;
  return m && c ? { id: m.id, c } : undefined;
};
const readCard = async (id: string): Promise<Shown> => {
  const x = shownOf((await get<{ message: TaskiemMessage }>(`/v1/me/app-cards/${encodeURIComponent(id)}`)).message);
  if (!x) throw new Error("This card cannot be shown here.");
  return x;
};
const readHome = async (handle: string): Promise<Shown> => {
  try {
    return { id: "", c: (await get<{ card: AppCard }>(appPath(handle, "home"))).card };
  } catch (e) {
    if (!(e instanceof ApiError && (e.status === 404 || e.status === 409))) throw e;
    // Not theirs yet: what it is, and adding it.
    const app = await findApp(handle);
    return { id: "", c: { view: "add", handle: app.handle, name: app.name, colour: app.colour, app } };
  }
};

/** /tg/app/:handle: its home; with ?b=, what one of its buttons asks. */
function OneApp() {
  const { handle = "" } = useParams();
  const [q] = useSearchParams();
  const token = q.get("b");
  const h = handle.toLowerCase();
  return (
    <Cards
      key={`${h} ${token ?? ""}`}
      handle={h}
      first={async () => {
        if (!token) return readHome(h);
        const r = await post<{ messages: TaskiemMessage[] }>(`/v1/me/app-buttons/${encodeURIComponent(token)}`);
        const x = shownOf(r.messages.filter((m) => m.kind === "app").at(-1));
        if (!x) throw new Error("That button has nothing to show here.");
        return x;
      }}
    />
  );
}

/** /tg/card/:id: one card of the chat, as it stands now. */
function OneCard() {
  const { id = "" } = useParams();
  return <Cards key={id} first={() => readCard(id)} />;
}

/** Steps on the way to an answer: what comes next takes their place. */
const STEPS = new Set(["form", "confirm", "pin", "code", "ask", "link", "add"]);
/** The sheet a card is for, open as the card comes. */
const sheetFor = (c: AppCard): AppSheetOf | undefined => {
  if (c.view === "form") return { k: "form", card: c };
  if (c.view === "add") return c.app && !c.app.added ? { k: "add", app: c.app } : undefined;
  if (c.state !== "needs") return undefined;
  if (c.view === "pin" || c.view === "code") return { k: c.view, card: c };
  return c.view === "ask" && !c.ask?.choices?.length ? { k: "ask", card: c } : undefined;
};

function Cards({ first, handle }: { first: () => Promise<Shown>; handle?: string }) {
  const [all, show] = useState<Shown[]>([]);
  // What is shown by now, for what is answered before it is drawn.
  const now = useRef<Shown[]>([]);
  const setAll = useCallback((f: (was: Shown[]) => Shown[]) => {
    now.current = f(now.current);
    show(now.current);
  }, []);
  const [error, setError] = useState<unknown>();
  const [sheet, setSheet] = useState<AppSheetOf>();
  const from = useCameFrom();
  const nav = useNavigate();
  const top = all.at(-1);
  // Asked once: a button pressed twice would ask twice.
  const [asked] = useState(() => ({ yes: false }));
  const read = () => {
    setError(undefined);
    first().then((x) => setAll(() => [x]), setError);
  };
  useEffect(() => {
    if (asked.yes) return;
    asked.yes = true;
    read();
  }, []);
  const which = top ? `${all.length} ${top.id} ${top.c.view}` : "";
  useEffect(() => {
    if (top) setSheet(sheetFor(top.c));
    window.scrollTo(0, 0);
  }, [which]);
  const said = (messages: TaskiemMessage[]) => {
    const next = shownOf(messages.filter((m) => m.kind === "app").at(-1));
    if (next) setAll((was) => [...(STEPS.has(was.at(-1)?.c.view ?? "") ? was.slice(0, -1) : was).filter((x) => x.id !== next.id || !x.id), next]);
  };
  const again = () => {
    const at = now.current.at(-1);
    // Its home is in no chat: reading it asks the company again, so never by
    // itself, but to add it, which is over once it is theirs.
    if (!at || (!at.id && at.c.view !== "add")) return;
    look(at).catch(() => undefined);
  };
  const look = async (at: Shown) => {
    const x = await (at.id ? readCard(at.id) : readHome(at.c.handle));
    setAll((was) => was.map((y) => (y.id === x.id ? x : y)));
  };
  const back = useCallback(() => {
    setSheet(undefined);
    setAll((was) => was.slice(0, -1));
  }, [setAll]);
  const deep = all.length > 1;
  return (
    <>
      <Back on={deep || from.on} go={deep ? back : from.go} />
      <ErrorBox error={error} />
      {!!error && (
        <div className="toolbar">
          <button type="button" className="tk-btn soft" onClick={read}>
            Try again
          </button>
          {handle && (
            <button type="button" className="tk-btn soft" onClick={() => void nav("/tg/apps")}>
              Your apps
            </button>
          )}
        </div>
      )}
      {!top && !error && <Skeleton rows={4} label="Opening…" />}
      {top && (
        <>
          <h1 className="sr-only">{top.c.name}</h1>
          <AppChatCard key={which} card={top.c} onSaid={said} onChanged={again} onSheet={setSheet} onLook={top.id ? undefined : () => look(top)} />
          <ToChat />
        </>
      )}
      {sheet && <AppSheets sheet={sheet} onSheet={setSheet} onSaid={said} onChanged={again} />}
    </>
  );
}
