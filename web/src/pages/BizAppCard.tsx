import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { ApiError, del, getBlob, patch, post } from "../api";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import {
  appAskStands,
  appCloses,
  appDay,
  appCommands,
  appTellLine,
  appInside,
  appPath,
  appsAt,
  appsPage,
  appSeesWords,
  appsNamed,
  appOld,
  appOver,
  appPace,
  appPersonWords,
  appStale,
  appStands,
  appTroubleWords,
  appTryAgain,
  findApp,
  initials,
  isFigure,
  linkHost,
  readApps,
  type AppAnswer,
  type AppButton,
  type AppPersonOf,
  type AppCard,
  type AppPhotoOf,
  type AppProgress,
  type PersonApp,
} from "../lib/bizapps";
import { actsAcross, appIcon } from "../lib/appicon";
import { clock } from "../lib/linkchat";
import { useLookAgain } from "../lib/lookagain";
import { inTelegram } from "../lib/miniapp";
import type { SuggestionGroup } from "../lib/mentions";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { toast } from "../toast";
import { pageLink, youMoneyOn } from "../lib/youMoney";
import { ErrorBox, errorText, useAction } from "../ui";
import { VoiceTextarea } from "../voiceType";
import { AppFormSheet } from "./BizAppForm";
import { AddShopAppSheet, NotYours, useAppOwner } from "./BizAppInside";
import { AppPayCard } from "./BizAppPay";
import { AddMoneySheet, AgreeSheet, AppAgreeCard, type AgreeAsk } from "./BizAppRepeat";
import { AppAskSheet, AppCodeSheet, AppPinSheet, appCardOf, bringAccount, requestPath } from "./BizAppTurns";
import { SlipAct, SlipActs } from "./ChatBuySlip";
import { ShareCardSheet } from "./ForwardSheet";

// Business apps in the Taskiem chat on You (docs/spec/business-apps.md §9;
// the phone app's biz_app_card.dart draws the same). A company sends facts
// and Taskiem draws them: no company draws a screen of its own here.

/** An app's mark: the colour its company chose, its first letter on it. */
export function AppMark({ name, colour, size = 42 }: { name: string; colour: string; size?: number }) {
  return (
    <span className="ba-mark" data-colour={colour} style={{ width: size, height: size, fontSize: size * 0.46 }} aria-hidden="true">
      {(Array.from(name)[0] ?? "").toUpperCase()}
    </span>
  );
}

/** Its name with the small shield of a company Taskiem checked. */
export function AppName({ name, checked = true }: { name: string; checked?: boolean }) {
  return (
    <span className="ba-name">
      {name}
      {checked && (
        <>
          <Icon name="approvals" />
          <span className="sr-only">, checked by Taskiem</span>
        </>
      )}
    </span>
  );
}

/** "9:14 am", or with its day when that was not today. */
function whenWords(at: string): string {
  const d = new Date(at);
  return `${d.toDateString() === new Date().toDateString() ? "" : `${d.toLocaleDateString("en-GB", { day: "numeric", month: "short" })}, `}${clock(at)}`;
}

const said = (m: { messages: TaskiemMessage[] }) => m.messages;

export type AppSheetOf = { k: "add"; app: PersonApp } | { k: "form" | "ask" | "pin" | "code" | "full"; card: AppCard } | { k: "agree"; ask: AgreeAsk } | { k: "money" } | { k: "share"; name: string; token: string } | { k: "report"; app: Pick<PersonApp, "handle" | "name"> };

export interface AppActs {
  /** What the server answered, for the conversation. */
  onSaid: (messages: TaskiemMessage[]) => void;
  /** Something changed: the cards are read again. */
  onChanged: () => void;
  onSheet: (s: AppSheetOf) => void;
}

/** A photo of an answer: fetched by Taskiem, and left out when it cannot be.
 * [at]: where it is read from, when not an app's answer. */
export function AppPhoto({ p, at }: { p?: AppPhotoOf; at?: string }) {
  const [gone, setGone] = useState(false);
  const path = p?.token ? (at ?? appsAt("app-photos", p.token)) : "";
  // Inside Telegram a picture's own request cannot say who asks.
  const [read, setRead] = useState("");
  useEffect(() => {
    if (!path || !inTelegram()) return;
    let live = true;
    getBlob(path).then(
      (b) => {
        const f = new FileReader();
        f.onload = () => live && setRead(String(f.result));
        f.readAsDataURL(b);
      },
      () => live && setGone(true),
    );
    return () => {
      live = false;
    };
  }, [path]);
  if (!p?.token || gone || (inTelegram() && !read)) return null;
  return <img className="ba-photo" src={read || path} alt={p.words} loading="lazy" onError={() => setGone(true)} />;
}

/** The facts of an answer, without its head and buttons. */
export function AppFacts({ a, onButton, busy, inWords }: { a: AppAnswer; onButton?: (b: AppButton) => void; busy?: boolean; /** Its people as the business’s own people see them. */ inWords?: boolean }) {
  const [all, setAll] = useState(false);
  const rows = a.rows ?? [];
  const shown = all ? rows : rows.slice(0, 6);
  const home = a.type === "home";
  return (
    <>
      {!home && (a.title || a.state?.text) && (
        <div className="ba-title">
          <span className={a.title && isFigure(a.title) ? "ba-figure" : undefined}>{a.title}</span>
          {a.state?.text && <span className={`ba-state ${a.state.tone ?? ""}`}>{a.state.text}</span>}
        </div>
      )}
      {a.sub && <p className="ba-sub">{a.sub}</p>}
      {a.text && <p className="ba-says">{a.text}</p>}
      {!!a.tiles?.length && (
        <ul className="ba-tiles">
          {a.tiles.map((x, i) => (
            <li key={i}>
              <b>{x.value}</b>
              <span>{x.sub ? `${x.label} · ${x.sub}` : x.label}</span>
            </li>
          ))}
        </ul>
      )}
      {!!a.people?.length && (inWords ? <PeopleInWords all={a.people} /> : <People all={a.people} />)}
      {a.progress && <Progress p={a.progress} />}
      {a.terms && <Pairs pairs={[a.terms.get, a.terms.give].filter((x) => !!x)} big />}
      {!!a.pairs?.length && <Pairs pairs={a.pairs} />}
      {a.terms?.document && /^https:\/\//.test(a.terms.document.link) && (
        <p className="ba-sub">
          <a href={a.terms.document.link} target="_blank" rel="noopener noreferrer">
            {a.terms.document.label} <span className="ba-link-host">{linkHost(a.terms.document.link)}</span>
          </a>
        </p>
      )}
      {a.type === "list" && rows.length === 0 && <p className="ba-sub">{a.empty || "Nothing here yet."}</p>}
      {shown.length > 0 && (
        <ul className="ba-rows">
          {shown.map((x, i) => (
            <li key={i}>
              <span className="ba-row-words">
                <span className="ba-row-title">{x.title}</span>
                {x.sub && <span className="ba-row-sub">{x.sub}</span>}
              </span>
              <span className="ba-row-side">
                {x.value && <b>{x.value}</b>}
                {x.state?.text && <span className={`ba-row-sub ${x.state.tone ?? ""}`}>{x.state.text}</span>}
                {x.button && onButton && (
                  <SlipAct disabled={busy} what={`: ${x.title}`} onClick={() => x.button && onButton(x.button)}>
                    {x.button.label}
                  </SlipAct>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
      {shown.length < rows.length && (
        <button type="button" className="tk-slip-act" onClick={() => setAll(true)}>
          See all {rows.length}
        </button>
      )}
      {!!a.steps?.length && (
        <ol className="ba-steps">
          {a.steps.map((x, i) => (
            <li key={i} className={x.state === "done" || x.state === "now" ? x.state : "next"}>
              {x.state === "done" ? <Icon name="check" /> : x.state === "now" ? <Icon name="clock" /> : <i aria-hidden="true" />}
              <span>
                <span className="ba-row-title">{x.title}</span>
                <span className="sr-only">{x.state === "done" ? ", done" : x.state === "now" ? ", now" : ", next"}</span>
                {x.sub && <span className="ba-row-sub">{x.sub}</span>}
              </span>
            </li>
          ))}
        </ol>
      )}
    </>
  );
}

/** Who has done their part: faces in a row, or a line each when the company
 * says something of each. */
function People({ all }: { all: NonNullable<AppAnswer["people"]> }) {
  const mark = (state?: string) => (state === "done" ? <Icon name="check" /> : state === "no" ? <Icon name="close" /> : state ? <Icon name="clock" /> : null);
  const lines = all.some((x) => x.sub);
  return (
    <ul className={lines ? "ba-steps ba-people" : "ba-faces"}>
      {all.map((x, i) => (
        <li key={i} className={`${x.state ?? ""}${x.turn ? " turn" : ""}`} title={lines ? undefined : x.name}>
          {lines ? (
            <>
              {mark(x.state) ?? <i aria-hidden="true" />}
              <span>
                <span className="ba-row-title">{x.name}</span>
                {x.sub && <span className="ba-row-sub">{x.sub}</span>}
              </span>
            </>
          ) : (
            <>
              <b aria-hidden="true">{initials(x.name)}</b>
              {mark(x.state)}
              <span className="sr-only">{x.name}</span>
            </>
          )}
          {(x.turn || x.state) && <span className="sr-only">{[x.turn && "their turn", appPersonWords(x.state)].filter(Boolean).map((w) => `, ${w}`)}</span>}
        </li>
      ))}
    </ul>
  );
}

/** Its people, a row each: a face, the name, the business's own word. */
export function PeopleInWords({ all }: { all: AppPersonOf[] }) {
  return (
    <ul className="ta-people">
      {all.map((p, i) => (
        <li key={i} className={p.state}>
          <b aria-hidden="true">{initials(p.name)}</b>
          <span>
            {p.turn ? <strong>{p.name}</strong> : p.name}
            {(p.turn || p.sub) && <small>{[p.turn && "Their turn", p.sub].filter(Boolean).join(" · ")}</small>}
          </span>
          {p.word && <i>{p.word}</i>}
        </li>
      ))}
    </ul>
  );
}

export function Progress({ p }: { p: AppProgress }) {
  return (
    <div className="ba-progress">
      <span>
        {p.value} of {p.target}
      </span>
      <i aria-hidden="true">
        <i style={{ width: `${Math.min(100, Math.max(0, p.percent))}%` }} />
      </i>
    </div>
  );
}

export function Pairs({ pairs, big = false }: { pairs: { label: string; value: string }[]; big?: boolean }) {
  return (
    <dl className={`ba-pairs${big ? " big" : ""}`}>
      {pairs.map((p, i) => (
        <div key={i}>
          <dt>{p.label}</dt>
          <dd>{p.value}</dd>
        </div>
      ))}
    </dl>
  );
}

/** Two: the one that matters at the end, in green. More: in pairs, or on a
 * home card a row of icons, each with its word under it. */
export function AppButtons({ all: given, onButton, busy, first, home = false, icon, spent, off, what }: { all: AppButton[]; onButton: (b: AppButton, i: number) => void; busy?: boolean; /** Open, before the company's own. */ first?: { onClick: () => void; what?: string }; home?: boolean; /** The picture of one, when its words do not choose it. */ icon?: (i: number) => string | undefined; /** Used once already. */ spent?: (i: number) => boolean; /** Cannot be pressed here. */ off?: (i: number) => boolean; /** What they are about, to a screen reader. */ what?: string }) {
  // A card is shared into Taskiem's own chats: not from inside Telegram.
  const all = given.filter((b) => !(b.share && inTelegram()));
  const n = all.length + (first ? 1 : 0);
  if (n === 0) return null;
  const icons = home && n > 2;
  const act = (b: AppButton, i: number) => `tk-slip-act${!icons && n === 2 && !first && i === 0 ? " quiet" : ""}`;
  const about = what ? `: ${what}` : undefined;
  const said = (b: AppButton, i: number) => (
    <>
      {icons && <Icon name={b.call ? "phone" : (icon?.(i) ?? appIcon(b.label))} />}
      {b.link ? (
        <span>
          {b.label}
          <span className="ba-link-host">{linkHost(b.link)}</span>
        </span>
      ) : icons ? (
        <span>{b.label}</span>
      ) : (
        b.label
      )}
    </>
  );
  return (
    <div className={`tk-slip-acts${icons ? " ba-home" : n > 2 ? " ba-many" : n === 1 ? " ba-one" : ""}`} data-across={icons ? actsAcross([...(first ? ["Open"] : []), ...all.map((b) => (b.link ? `${b.label} ${linkHost(b.link)}` : b.label))]) : undefined}>
      {first && (
        <SlipAct quiet={!icons && n > 1} disabled={busy} what={first.what ? `: ${first.what}` : undefined} onClick={first.onClick} testid="app-open">
          {icons && <Icon name="eye" />}
          {icons ? <span>Open</span> : "Open"}
        </SlipAct>
      )}
      {all.map((b, i) =>
        b.call ? (
          <a key={i} className={act(b, i)} href={`tel:${b.call}`}>
            {said(b, i)}
            {about && <span className="sr-only">{about}</span>}
          </a>
        ) : b.link ? (
          <a key={i} className={act(b, i)} href={/^https:\/\//.test(b.link) ? b.link : undefined} target="_blank" rel="noopener noreferrer">
            {said(b, i)}
            {about && <span className="sr-only">{about}</span>}
          </a>
        ) : (
          <SlipAct key={i} quiet={!icons && n === 2 && !first && i === 0} disabled={busy || off?.(i)} spent={spent?.(i)} what={about} onClick={() => onButton(b, i)}>
            {said(b, i)}
          </SlipAct>
        ),
      )}
    </div>
  );
}

/** Whose answer it is. */
export function AppHead({ c, big = false, line, end }: { c: Pick<AppCard, "name" | "colour">; big?: boolean; line?: string; end?: ReactNode }) {
  return (
    <div className={`ba-head${big ? " big" : ""}`}>
      <AppMark name={c.name} colour={c.colour} size={big ? 42 : 26} />
      <span className="ba-head-words">
        <AppName name={c.name} />
        {line && <span className="ba-row-sub">{line}</span>}
      </span>
      {end}
    </div>
  );
}

export function AppChatCard(p: { card: AppCard; /** In no chat: looking asks the company again, so only when pressed. */ onLook?: () => Promise<void> } & AppActs) {
  const c = p.card;
  if (c.agree && (c.view === "agree" || (c.view === "repeat" && c.repeat))) return <AppAgreeCard c={c} g={c.agree} r={c.view === "repeat" ? c.repeat : undefined} onChanged={p.onChanged} onSheet={p.onSheet} />;
  return <AppCardOf {...p} />;
}

function AppCardOf({ card: c, onSaid, onChanged, onSheet, onLook }: { card: AppCard; /** In no chat: looking asks the company again, so only when pressed. */ onLook?: () => Promise<void> } & AppActs) {
  const [busy, setBusy] = useState(false);
  const [removed, setRemoved] = useState(false);
  // Said yes to, before the cards are read again: yes is not offered twice.
  const [chose, setChose] = useState("");
  const [muted, setMuted] = useState(false);
  // Remove it pressed on the card that says it closes: asked first.
  const [leaving, setLeaving] = useState(false);
  // An account number was shown for its payment: the money may come.
  const [number, setNumber] = useState(false);
  const moving = c.view === "waiting" && c.state === "working";
  const owner = useAppOwner();
  const pace = appPace(c, number);
  const box = useRef<HTMLElement>(null);
  useLookAgain(box, pace, !!onLook || (!pace && !(c.view === "pay" && c.state === "asked")), onChanged);
  const run = async (f: () => Promise<TaskiemMessage[]>): Promise<boolean> => {
    if (busy) return false;
    setBusy(true);
    try {
      const got = await f();
      onSaid(got);
      // Its PIN, or its code, is asked for as part of what they just did.
      const next = appCardOf(got);
      if (next?.view === "pin" || next?.view === "code") onSheet({ k: next.view, card: next });
      return true;
    } catch (e) {
      toast(errorText(e), "error");
      return false;
    } finally {
      setBusy(false);
    }
  };
  const ask = (handle: string, command: string, input: Record<string, unknown> = {}) => void run(() => post<{ messages: TaskiemMessage[] }>(appPath(handle, "commands", command), { input }).then(said));
  const press = (b: AppButton) =>
    b.token && b.share
      ? onSheet({ k: "share", name: c.name, token: b.token })
      : b.token && void run(() => post<{ messages: TaskiemMessage[] }>(appsAt("app-buttons", b.token ?? "")).then(said));
  const yes = async () => {
    if (await run(() => post<{ messages: TaskiemMessage[] }>(requestPath(c, "confirm")).then(said))) setChose("yes");
    onChanged();
  };
  const no = async () => {
    if (await run(() => post(requestPath(c, "cancel")).then(() => []))) setChose("no");
    onChanged();
  };
  const answer = async (value: string) => {
    if (await run(() => post<{ messages: TaskiemMessage[] }>(requestPath(c, "answer"), { value }).then(said))) setChose(value);
    onChanged();
  };
  // A yes or no the company asked for. Not answered: the card says so.
  const say = async (yes: boolean) => {
    if (await run(() => post<{ messages: TaskiemMessage[] }>(requestPath(c, "say"), { yes }).then(said))) setChose(yes ? "yes" : "no");
    onChanged();
  };
  const mute = (on: boolean) =>
    void run(async () => {
      await patch(appPath(c.handle), { reminders: !on });
      setMuted(on);
      return [];
    });
  const bring = async () => {
    if (await run(() => bringAccount(c.handle, c.request))) onChanged();
  };
  const remove = () =>
    run(async () => {
      await del(appPath(c.handle)).catch((e: unknown) => {
        // Removed already, from its page or another device.
        if (!(e instanceof ApiError && e.status === 404)) throw e;
      });
      setRemoved(true);
      onChanged();
      return [];
    });
  // What it is and asks to see now, not when the card was drawn.
  const add = () =>
    void run(async () => {
      const app = await findApp(c.handle);
      if (app.added) toast(`${app.name} is added already`);
      else onSheet({ k: "add", app });
      return [];
    });
  const open = (label = "Open") => !inTelegram() && (
    <Link className="tk-slip-act" to={appsPage(c.handle)}>
      {label}
      <span className="sr-only"> {c.name}</span>
    </Link>
  );
  const frame = (inside: ReactNode) => (
    <article ref={box} className="tk-approval tk-slip ba-card" aria-label={`${c.name}${c.title ? `, ${c.title}` : ""}`} data-testid="app-card" data-view={c.view} data-state={c.state}>
      {c.view !== "full" && <AppPhoto p={c.answer?.photo} />}
      {inside}
      {c.slow && c.view !== "pay" && (
        <p className="ba-closes" data-testid="app-slow">
          <Icon name="clock" />
          Slow to confirm payments right now
        </p>
      )}
      {appCloses(c) && (
        <p className="ba-closes">
          <Icon name="clock" />
          Closes on {appDay(c.closes_on ?? "")}
        </p>
      )}
    </article>
  );
  const h = c.help ?? {};
  const call = (quiet: boolean, words?: string) =>
    h.phone ? (
      <a className={`tk-slip-act${quiet ? " quiet" : ""}`} href={`tel:${h.phone}`}>
        {words ?? `Call ${c.name}`}
      </a>
    ) : h.email ? (
      <a className={`tk-slip-act${quiet ? " quiet" : ""}`} href={`mailto:${h.email}`}>
        {words ?? `Email ${c.name}`}
      </a>
    ) : null;

  // The longer answer: a screen of its own over the chat, never kept in it.
  const openFull = () =>
    void run(async () => {
      const { card } = await post<{ card: AppCard }>(requestPath(c, "open"));
      if (card.view === "full" || card.view === "answer") onSheet({ k: "full", card });
      else toast(card.sorry || (card.view === "trouble" ? appTroubleWords(card) : (card.words ?? "")), "error");
      return [];
    });
  const removeAsk = (keep?: () => void) => (
    <>
      <h3 className="ba-which">Remove {c.name}?</h3>
      <p className="ba-sub">
        What you have with {c.name} stays with {c.name}. Add it again to see it here.
      </p>
      <div className={`tk-slip-acts${keep ? "" : " ba-one"}`}>
        {keep && (
          <SlipAct quiet disabled={busy} what={`: ${c.name}`} onClick={keep}>
            Keep it
          </SlipAct>
        )}
        <SlipAct disabled={busy} what={c.name} onClick={() => void remove()}>
          Remove
        </SlipAct>
      </div>
    </>
  );

  // A step that is over (a question answered, a PIN or a code typed) is one
  // thin line, not a card.
  const past = ((): string => {
    switch (c.view) {
      case "ask": {
        if (c.state === "needs" && !chose) return "";
        const said = c.ask?.choices?.find((x) => x.value === chose)?.label ?? "Answered";
        return chose ? `${c.ask?.text ?? ""} ${said}` : appOver(c, `${c.ask?.text ?? ""} ${said}`);
      }
      case "pin":
        return c.state === "needs" ? "" : appOver(c, c.pin?.wrong ? "You tried your PIN again" : "You entered your PIN");
      case "code":
        return c.state === "needs" ? "" : c.state === "cancelled" ? "You did not bring an account" : c.state === "expired" ? "That code waited too long" : "You typed the code";
      case "link":
        return c.state === "needs" && !chose ? "" : c.state === "expired" ? "This waited too long. Ask again if you still want it." : c.state === "cancelled" || chose === "no" ? "Account not brought" : "You asked to bring your account";
      case "waiting":
        return c.until && !["waiting", "overdue", "cancelled"].includes(c.state ?? "") && !chose ? "It has answered this" : "";
      default:
        return "";
    }
  })();
  if (past)
    return (
      <p className="ba-past" role="status" data-testid="app-card" data-view={c.view} data-state={c.state}>
        <b>{c.name}</b> · {past}
      </p>
    );
  if (removed)
    return frame(
      <p className="ba-sub" role="status">
        {c.name} removed
      </p>,
    );
  switch (c.view) {
    case "answer":
    case "sorry": {
      const a = c.answer;
      // Its buttons went after 7 days; a link and a call still work.
      const buttons = (a?.buttons ?? c.buttons ?? []).filter((b) => !b.token || !appOld(c));
      return frame(
        <>
          <AppHead c={c} big={a?.type === "home"} line={a?.type === "home" ? a.title : undefined} end={a?.type === "home" ? open() : undefined} />
          {a ? <AppFacts a={a} onButton={appOld(c) ? undefined : press} busy={busy} /> : <p className="ba-says">{c.sorry}</p>}
          <AppButtons all={buttons} onButton={press} busy={busy} home={a?.type === "home"} first={a?.open && !appOld(c) ? { onClick: openFull, what: c.title } : undefined} />
          {a && appStale(c) && (
            <p className="ba-sub ba-from">
              From {whenWords(c.at ?? "")}
              <SlipAct quiet disabled={busy} what={c.title} onClick={() => ask(c.handle, c.command ?? "", c.values)} testid="app-refresh">
                {busy ? "Asking…" : "Refresh"}
              </SlipAct>
            </p>
          )}
        </>,
      );
    }
    case "told": {
      const a = c.answer ?? { type: "text", text: c.words };
      const t = c.tell ?? { kind: "" };
      const stands = !t.yes ? "" : chose && c.state === "asking" ? `You said ${(chose === "yes" ? t.yes : t.no) ?? ""}` : appAskStands(c);
      return frame(
        <>
          <AppHead c={c} line={appTellLine(t.kind)} />
          <AppFacts a={a} onButton={appOld(c) ? undefined : press} busy={busy} />
          {stands && (
            <p className="ba-sub" role="status">
              {stands}
            </p>
          )}
          {t.yes && !stands && (
            <SlipActs>
              <SlipAct quiet disabled={busy} what={`to ${c.name}`} onClick={() => void say(false)}>
                {t.no}
              </SlipAct>
              <SlipAct disabled={busy} what={`to ${c.name}`} onClick={() => void say(true)} testid="app-say-yes">
                {busy ? `Telling ${c.name}…` : t.yes}
              </SlipAct>
            </SlipActs>
          )}
          {t.yes && c.state === "unknown" && t.said !== undefined && (
            <div className="tk-slip-acts ba-one">
              <SlipAct disabled={busy} onClick={() => void say(!!t.said)}>
                {busy ? "Sending…" : "Send it again"}
              </SlipAct>
            </div>
          )}
          <AppButtons all={(a.buttons ?? []).filter((b) => !b.token || !appOld(c))} onButton={press} busy={busy} />
          {!inTelegram() && owner && <p className="ba-sub ba-from">
            <span role="status">{muted ? `${c.name} is muted` : `${c.name} sent you this`}</span>
            <SlipAct quiet disabled={busy} what={c.name} onClick={() => mute(!muted)} testid="app-mute">
              {muted ? "Undo" : "Mute"}
            </SlipAct>
          </p>}
        </>,
      );
    }
    case "form":
      return frame(
        <>
          <AppHead c={c} big line={c.title} />
          <p className="ba-sub">{c.note || "It needs a few details first."}</p>
          <div className="tk-slip-acts ba-one">
            <SlipAct onClick={() => onSheet({ k: "form", card: c })} testid="app-fill">
              Fill it in
            </SlipAct>
          </div>
        </>,
      );
    case "confirm":
      return frame(
        <>
          <AppHead c={c} big line={c.title} />
          {c.answer ? <AppFacts a={c.answer} /> : !!c.pairs?.length && <Pairs pairs={c.pairs} />}
          {c.state === "asking" && !chose ? (
            <SlipActs>
              <SlipAct quiet disabled={busy} what={`to ${c.title}`} onClick={() => void no()}>
                No
              </SlipAct>
              <SlipAct disabled={busy} what={`to ${c.title}`} onClick={() => void yes()} testid="app-yes">
                {busy ? `Asking ${c.name}…` : c.answer?.type === "terms" ? "Agree" : "Yes"}
              </SlipAct>
            </SlipActs>
          ) : (
            <p className="ba-sub" role="status">
              {c.state === "cancelled" || chose === "no" ? "You said no. Nothing was done." : c.state === "expired" ? "This waited too long, so nothing was done. Ask again if you still want it." : c.answer?.type === "terms" ? "You agreed" : "You said yes"}
            </p>
          )}
        </>,
      );
    case "pay":
      if (c.pay)
        return frame(
          <AppPayCard c={chose === "no" && c.state === "asked" ? { ...c, state: "declined" } : c} p={c.pay} busy={busy} onButton={press} onNumber={() => setNumber(true)} onNotNow={() => void no()} onChanged={onChanged} call={call} />,
        );
      return frame(<p className="ba-says">{c.words}</p>);
    case "ask": {
      const picks = c.ask?.choices ?? [];
      return frame(
        <>
          <AppHead c={c} big line={c.title} />
          <p className="ba-says">{c.ask?.text}</p>
          {picks.length > 0 ? (
            <ul className="ba-options">
              {picks.map((x) => (
                <li key={x.value}>
                  <button type="button" disabled={busy} onClick={() => void answer(x.value)} data-testid="app-choice">
                    <span className="ba-row-words">
                      <b>{x.label}</b>
                      {x.sub && <span className="ba-row-sub">{x.sub}</span>}
                    </span>
                    {x.note && <span className="ba-row-side ba-row-sub">{x.note}</span>}
                  </button>
                </li>
              ))}
            </ul>
          ) : (
            <div className="tk-slip-acts ba-one">
              <SlipAct onClick={() => onSheet({ k: "ask", card: c })}>Answer</SlipAct>
            </div>
          )}
        </>,
      );
    }
    case "pin":
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-note" role="status">
            <Icon name="lock" />
            {c.name} asks for your {c.name} PIN
          </p>
          <div className="tk-slip-acts ba-one">
            <SlipAct onClick={() => onSheet({ k: "pin", card: c })}>Enter it</SlipAct>
          </div>
        </>,
      );
    case "link":
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-says">{c.name} does not know this Taskiem account yet. If you have an account with {c.name}, bring it here.</p>
          <SlipActs>
            <SlipAct quiet disabled={busy} what={`: ${c.name}`} onClick={() => void no()}>
              Not now
            </SlipAct>
            <SlipAct disabled={busy} what={`: ${c.name}`} onClick={() => void bring()} testid="app-bring">
              {busy ? `Asking ${c.name}…` : "Bring my account"}
            </SlipAct>
          </SlipActs>
        </>,
      );
    case "code":
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-note" role="status">
            <Icon name="lock" />
            {c.code?.sent_to ? `${c.name} sent a code to ${c.code.sent_to}` : `${c.name} sent you a code`}
          </p>
          <div className="tk-slip-acts ba-one">
            <SlipAct onClick={() => onSheet({ k: "code", card: c })}>Type the code</SlipAct>
          </div>
        </>,
      );
    case "waiting":
      if (c.until)
        return frame(
          <>
            <AppHead c={c} line={c.title} />
            <p className="ba-note" role="status">
              <Icon name={c.state === "waiting" || c.state === "overdue" ? "clock" : "check"} />
              {c.state === "waiting" && chose !== "no"
                ? c.note
                : c.state === "cancelled" || chose === "no"
                  ? "You stopped this"
                  : `${c.name} has not answered yet. We still tell you when it does.`}
            </p>
            {(c.state === "waiting" || c.state === "overdue") && !chose && (
              <div className={`tk-slip-acts${c.state === "overdue" && (h.phone || h.email) ? "" : " ba-one"}`}>
                {c.state === "overdue" && call(true)}
                <SlipAct disabled={busy} onClick={() => void no()} testid="app-stop">
                  {busy ? `Asking ${c.name}…` : c.stop || "Stop waiting"}
                </SlipAct>
              </div>
            )}
          </>,
        );
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-note" role="status">
            <Icon name="clock" />
            {moving ? `${c.name} is working on it` : `${c.name} has answered this`}
          </p>
          {moving && onLook && (
            <div className="tk-slip-acts ba-one">
              <SlipAct disabled={busy} onClick={() => void run(() => onLook().then(() => []))} testid="app-look">
                {busy ? `Asking ${c.name}…` : "Look again"}
              </SlipAct>
            </div>
          )}
        </>,
      );
    case "unknown": {
      const settled = ["done", "sorry", "trouble"].includes(c.state ?? "");
      const failed = c.state === "trouble";
      if (c.state === "lost" || failed)
        return frame(
          <>
            <AppHead c={c} line={c.title} />
            <p className="ba-note">
              <Icon name="warn" />
              {failed
                ? `${c.name} did not finish this. Some of it may have been done: ask ${c.name} before you try again.`
                : `We never learned whether ${c.name} did this, and it is too long ago to ask here. Ask ${c.name} itself.`}
            </p>
            {(h.phone || h.email) && <div className="tk-slip-acts ba-one">{call(false)}</div>}
          </>,
        );
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-note">
            <Icon name={settled ? "check" : "clock"} />
            {settled ? `${c.name} has answered this` : `We do not know yet whether ${c.name} did this. Ask again: it is never done twice.`}
          </p>
          {!settled && (
            <div className="tk-slip-acts ba-one">
              <SlipAct disabled={busy} onClick={() => void yes()}>
                {busy ? "Asking…" : "Ask again"}
              </SlipAct>
            </div>
          )}
        </>,
      );
    }
    case "trouble": {
      const retry = appTryAgain(c);
      const unheard = c.trouble === "unheard";
      const when = c.last_at ? whenWords(c.last_at) : "";
      return frame(
        <>
          <AppHead c={c} line={unheard ? "Stopped by Taskiem" : undefined} />
          <p className="ba-note">
            <Icon name={unheard ? "lock" : "clock"} />
            <span>
              {appTroubleWords(c)}
              {c.last && when && ` What you see below is from ${when}.`}
            </span>
          </p>
          {c.last && <AppFacts a={c.last} />}
          {unheard && (
            <>
              <p className="ba-sub">What you have there stays with {c.name}. Talk to them about your money.</p>
              <Pairs pairs={c.pairs ?? []} />
            </>
          )}
          {(retry || unheard || h.phone || h.email) && (
            <div className={`tk-slip-acts${(retry || unheard) && (h.phone || h.email) ? "" : " ba-one"}`}>
              {unheard && (
                <Link className="tk-slip-act quiet" to={pageLink("/payments")}>
                  My receipts
                </Link>
              )}
              {call(retry)}
              {retry && (
                <SlipAct disabled={busy} onClick={() => ask(c.handle, c.command ?? "", c.values)}>
                  {busy ? "Trying…" : "Try again"}
                </SlipAct>
              )}
            </div>
          )}
        </>,
      );
    }
    case "pick": {
      const options = c.options ?? [];
      const many = new Set(options.map((o) => o.handle)).size > 1;
      return frame(
        <>
          {many ? <h3 className="ba-which">Which of these?</h3> : <AppHead c={c} big line="What would you like to do?" />}
          <ul className="ba-options">
            {options.map((o, i) => (
              <li key={i}>
                <button type="button" disabled={busy} onClick={() => ask(o.handle, o.command, o.values)} data-testid="app-option">
                  {many && <AppMark name={o.name} colour={o.colour} size={34} />}
                  <span>
                    <b>{o.title}</b>
                    <span className="ba-row-sub">{[many && o.name, o.about].filter(Boolean).join(" · ")}</span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </>,
      );
    }
    case "add":
      return frame(
        <>
          <AppHead c={c} big line={c.app?.about} />
          <p className="ba-sub">{youMoneyOn() ? `You have not added ${c.name}.` : `${c.name} is not added to ${c.app?.known_as?.name || "your business"} yet.`} Look at what it sees first.</p>
          <div className="tk-slip-acts ba-one">
            <SlipAct disabled={busy} onClick={add}>
              Add {c.name}
            </SlipAct>
          </div>
        </>,
      );
    case "not_yours":
      return frame(<NotYours c={c} />);
    case "remove":
      return frame(
        <>
          <AppHead c={c} big />
          {owner ? removeAsk() : <p className="ba-sub">Only an owner of the business can remove it.</p>}
        </>,
      );
    case "closing":
      return frame(
        <>
          <AppHead c={c} />
          {leaving ? (
            removeAsk(() => setLeaving(false))
          ) : (
            <>
              <h3 className="ba-which">
                {c.name} closes its app on {appDay(c.closes_on ?? "")}
              </h3>
              <p className="ba-sub">
                You can use it until then. What you have with {c.name} stays with {c.name}.
              </p>
              <div className={`tk-slip-acts${owner && (h.phone || h.email) ? "" : " ba-one"}`}>
                {owner && (
                  <SlipAct quiet disabled={busy} what={`: ${c.name}`} onClick={() => setLeaving(true)}>
                    Remove it
                  </SlipAct>
                )}
                {call(false, `Talk to ${c.name}`)}
              </div>
            </>
          )}
        </>,
      );
    case "staying":
      return frame(
        <>
          <AppHead c={c} />
          <p className="ba-says">{c.name} is not closing its app after all.</p>
        </>,
      );
    case "help":
      return frame(
        <>
          <AppHead c={c} big line={c.app?.company} />
          <p className="ba-sub">
            {c.name} runs this, so ask {c.name} about what you have there.
          </p>
          <Pairs
            pairs={[
              ...(h.phone ? [{ label: "Phone", value: h.phone }] : []),
              ...(h.email ? [{ label: "Email", value: h.email }] : []),
              ...(h.hours ? [{ label: "Open", value: h.hours }] : []),
            ]}
          />
          <div className="tk-slip-acts">
            {open("What it sees")}
            {call(false)}
          </div>
        </>,
      );
    default:
      return frame(
        <>
          <AppHead c={c} />
          <p className="ba-says">{c.words}</p>
        </>,
      );
  }
}

/** The sheet over the chat: Add, a command's form, or Report. */
export function AppSheets({ sheet, onSheet, onSaid, onChanged }: { sheet: AppSheetOf; onSheet: (s: AppSheetOf | undefined) => void; onSaid: (m: TaskiemMessage[]) => void; onChanged: () => void }) {
  const close = () => onSheet(undefined);
  if (sheet.k === "agree") return <AgreeSheet ask={sheet.ask} onClose={close} onDone={onChanged} />;
  if (sheet.k === "money") return <AddMoneySheet onClose={close} />;
  if (sheet.k === "share") return <ShareCardSheet card={{ type: "app", app: sheet.token }} sub={`${sheet.name} will not see your chats.`} onClose={close} />;
  if (sheet.k === "report") return <AppReportSheet app={sheet.app} onClose={close} />;
  if (sheet.k === "ask") return <AppAskSheet card={sheet.card} onClose={close} onSaid={onSaid} onChanged={onChanged} />;
  if (sheet.k === "code") return <AppCodeSheet card={sheet.card} onClose={close} onSaid={onSaid} onChanged={onChanged} />;
  if (sheet.k === "pin")
    return (
      <AppPinSheet
        card={sheet.card}
        onClose={close}
        onSaid={onSaid}
        onChanged={onChanged}
        onAsk={(command) =>
          void post<{ messages: TaskiemMessage[] }>(appPath(sheet.card.handle, "commands", command), { input: {} })
            .then(said)
            .then(onSaid, (e: unknown) => toast(errorText(e), "error"))
        }
      />
    );
  if (sheet.k === "full") return <AppFullSheet card={sheet.card} onClose={close} onSheet={onSheet} onSaid={onSaid} />;
  if (sheet.k !== "add") return <AppFormSheet card={sheet.card} onClose={close} onSaid={onSaid} />;
  const Add = youMoneyOn() ? AddAppSheet : AddShopAppSheet;
  return (
    <Add
      app={sheet.app}
      onClose={close}
      onReport={() => onSheet({ k: "report", app: sheet.app })}
      onAdded={(m) => {
        close();
        onSaid(m);
        onChanged();
      }}
    />
  );
}

/** A longer answer opened: its sections one under another. A button closes
 * it, and its answer is in the chat. */
function AppFullSheet({ card: c, onClose, onSheet, onSaid }: { card: AppCard; onClose: () => void; onSheet: (s: AppSheetOf) => void; onSaid: (m: TaskiemMessage[]) => void }) {
  const act = useAction();
  const f = c.full ?? { title: "", sections: c.answer ? [c.answer] : [], buttons: c.answer?.buttons };
  const press = (b: AppButton) => {
    if (b.token && b.share) return onSheet({ k: "share", name: c.name, token: b.token });
    if (b.token)
      void act.run(async () => {
        const got = await post<{ messages: TaskiemMessage[] }>(appsAt("app-buttons", b.token ?? "")).then(said);
        onSaid(got);
        const next = appCardOf(got);
        if (next?.view === "pin" || next?.view === "code") onSheet({ k: next.view, card: next });
        else onClose();
      }, false);
  };
  return (
    <Sheet title={c.name} sub={c.at ? whenWords(c.at) : undefined} lead={<AppMark name={c.name} colour={c.colour} size={46} />} onClose={onClose} testid="app-full">
      <div className="ba-full">
        {f.title && (
          <h2>
            {f.title}
            {f.sub && <span className="ba-row-sub">{f.sub}</span>}
          </h2>
        )}
        {f.sections.map((s, i) => (
          <section key={i}>
            <AppPhoto p={s.photo} />
            {s.title && <h3>{s.title}</h3>}
            <AppFacts a={{ ...s, title: undefined }} onButton={press} busy={act.busy} />
          </section>
        ))}
        <ErrorBox error={act.error} />
        <AppButtons all={f.buttons ?? []} onButton={press} busy={act.busy} />
      </div>
    </Sheet>
  );
}

/** What an app is, who runs it, what it sees and never sees. */
export function AppAbout({ app: a, reminders, onReminders }: { app: PersonApp; reminders: boolean; onReminders: (on: boolean) => void }) {
  const row = (icon: string, title: string, sub: string) => (
    <li>
      <Icon name={icon} />
      <span>
        <b>{title}</b>
        <span className="ba-row-sub">{sub}</span>
      </span>
    </li>
  );
  return (
    <ul className="ba-about">
      {row("approvals", a.checked_at ? "Checked by Taskiem" : "Who runs it", a.company)}
      {row("members", `What ${a.name} will see`, appSeesWords(a.asks))}
      {row("eye-off", `What ${a.name} never sees`, "Your chats, contacts and wallet balance, or anything you do with anyone else")}
      {a.slow && row("clock", "Slow to confirm payments right now", "You can still pay in it")}
      {a.closes_on && row("clock", `Closes on ${appDay(a.closes_on)}`, "You can use it until then")}
      {row("storefront", `${a.name} runs this, not Taskiem`, `What you have there is with ${a.name}`)}
      <li>
        <Icon name="bell" />
        <label>
          <span>
            <b>Messages from {a.name}</b>
            <span className="ba-row-sub">Reminders and news of what you have there, never offers unless you ask for them</span>
          </span>
          <input type="checkbox" role="switch" checked={reminders} onChange={(e) => onReminders(e.target.checked)} />
        </label>
      </li>
    </ul>
  );
}

export const addApp = (a: PersonApp, reminders: boolean) => post<{ messages: TaskiemMessage[] }>(appsAt("apps"), { handle: a.handle, sees: a.asks ?? [], reminders }).then(said);

export function AddAppSheet({ app: a, onClose, onReport, onAdded }: { app: PersonApp; onClose: () => void; onReport: () => void; onAdded: (m: TaskiemMessage[]) => void }) {
  const [reminders, setReminders] = useState(true);
  const act = useAction();
  // Paused, closed or stopped: said, and not offered.
  const stands = appStands(a);
  return (
    <Sheet
      title={`Add ${a.name}`}
      sub={a.about}
      lead={<AppMark name={a.name} colour={a.colour} size={46} />}
      onClose={onClose}
      testid="app-add"
      footer={
        stands ? undefined : <button type="button" className="tk-cta" disabled={act.busy} onClick={() => void act.run(async () => onAdded(await addApp(a, reminders)), false)} data-testid="app-add-go">
          {act.busy ? "Adding…" : `Add ${a.name}`}
        </button>
      }
    >
      <div className="ba-sheet">
        {stands && (
          <p className="ba-note" role="status">
            <Icon name="warn" />
            {stands}, so it cannot be added now.{a.note ? ` ${a.note}` : ""}
          </p>
        )}
        <AppAbout app={a} reminders={reminders} onReminders={setReminders} />
        <ErrorBox error={act.error} />
        <button type="button" className="link" onClick={onReport}>
          Report this app
        </button>
      </div>
    </Sheet>
  );
}

const REASONS: [string, string][] = [
  ["scam", "They are trying to cheat people"],
  ["impersonation", "They are pretending to be someone else"],
  ["prohibited", "They sell something not allowed"],
  ["offensive", "Rude or offensive"],
  ["other", "Something else"],
];

export function AppReportSheet({ app, onClose }: { app: Pick<PersonApp, "handle" | "name">; onClose: () => void }) {
  const [reason, setReason] = useState("");
  const [note, setNote] = useState("");
  const [done, setDone] = useState("");
  const act = useAction();
  const send = () =>
    void act.run(async () => {
      const r = await post<{ words: string }>(appPath(app.handle, "report"), { reason, ...(note.trim() ? { note: note.trim() } : {}) });
      setDone(r.words);
    }, false);
  return (
    <Sheet
      title={done ? "Report sent" : `Report ${app.name}`}
      onClose={onClose}
      testid="app-report"
      footer={
        done ? undefined : (
          <button type="button" className="tk-cta" disabled={!reason || act.busy} onClick={send} data-testid="app-report-send">
            {act.busy ? "Sending…" : "Send report"}
          </button>
        )
      }
    >
      {done ? (
        <div className="pc-done">
          <p role="status">{done}</p>
        </div>
      ) : (
        <div className="pc-check">
          <fieldset className="pc-choice">
            <legend>What is wrong?</legend>
            {REASONS.map(([k, words]) => (
              <label key={k} className="switch-line">
                <input type="radio" name="app-report-reason" checked={reason === k} onChange={() => setReason(k)} /> <span>{words}</span>
              </label>
            ))}
          </fieldset>
          <KitField label="Tell us more" hint="Optional">
            <VoiceTextarea rows={3} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />
          </KitField>
          <ErrorBox error={act.error} />
        </div>
      )}
    </Sheet>
  );
}

/** What "/" and a word finds among the person's apps, read as it is typed. */
export function useAppPicks(on: boolean) {
  const [mine, setMine] = useState<PersonApp[]>([]);
  const [found, setFound] = useState<Record<string, PersonApp | null>>({});
  const [typed, setTyped] = useState("");
  const read = useRef(false);
  const reload = useCallback(() => {
    if (!on) return;
    readApps().then(
      (a) => {
        setMine(a);
        setFound({});
        read.current = true;
      },
      () => undefined,
    );
  }, [on]);
  const word = on ? (/^\/([a-z][a-z0-9-]*)( \S*)?$/i.exec(typed)?.[1]?.toLowerCase() ?? "") : "";
  useEffect(() => {
    if (word && !read.current) reload();
  }, [word, reload]);
  // One not added is found by its whole word only.
  useEffect(() => {
    if (word.length < 3 || word in found || mine.some((a) => a.handle === word)) return;
    let live = true;
    const t = window.setTimeout(() => {
      findApp(word).then(
        (a) => live && setFound((f) => ({ ...f, [word]: a })),
        (e: unknown) => live && e instanceof ApiError && e.status === 404 && setFound((f) => ({ ...f, [word]: null })),
      );
    }, 250);
    return () => {
      live = false;
      window.clearTimeout(t);
    };
  }, [word, mine, found]);
  return {
    mine,
    typed: setTyped,
    reload,
    inside: (before: string) => appInside(before, mine),
    commands: (before: string): SuggestionGroup[] => {
      const a = appInside(before, mine);
      return a ? appCommands(a.app, a.rest) : [];
    },
    named: (q: string) => appsNamed(q, mine, found[q.toLowerCase()]),
    of: (handle: string) => mine.find((a) => a.handle === handle) ?? found[handle] ?? undefined,
  };
}
export type AppPicks = ReturnType<typeof useAppPicks>;
