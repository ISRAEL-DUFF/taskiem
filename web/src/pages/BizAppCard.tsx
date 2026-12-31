import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { ApiError, del, patch, post } from "../api";
import { SchemaForm } from "../forms/SchemaForm";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import {
  appAskStands,
  appCommands,
  appTellLine,
  appInside,
  appPath,
  appSeesWords,
  appsNamed,
  appOld,
  appOver,
  appStale,
  appStands,
  appTroubleWords,
  appTryAgain,
  findApp,
  isFigure,
  linkHost,
  readApps,
  type AppAnswer,
  type AppButton,
  type AppCard,
  type PersonApp,
} from "../lib/bizapps";
import { clock } from "../lib/linkchat";
import type { SuggestionGroup } from "../lib/mentions";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { toast } from "../toast";
import { ErrorBox, errorText, useAction } from "../ui";
import { VoiceTextarea } from "../voiceType";
import { AppAskSheet, AppCodeSheet, AppPinSheet, appCardOf, bringAccount, requestPath } from "./BizAppTurns";
import { SlipAct, SlipActs } from "./ChatBuySlip";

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

export type AppSheetOf = { k: "add"; app: PersonApp } | { k: "form" | "ask" | "pin" | "code"; card: AppCard } | { k: "report"; app: Pick<PersonApp, "handle" | "name"> };

export interface AppActs {
  /** What the server answered, for the conversation. */
  onSaid: (messages: TaskiemMessage[]) => void;
  /** Something changed: the cards are read again. */
  onChanged: () => void;
  onSheet: (s: AppSheetOf) => void;
}

/** The facts of an answer, without its head and buttons. */
export function AppFacts({ a, onButton, busy }: { a: AppAnswer; onButton?: (b: AppButton) => void; busy?: boolean }) {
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
      {!!a.pairs?.length && <Pairs pairs={a.pairs} />}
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

export function Pairs({ pairs }: { pairs: { label: string; value: string }[] }) {
  return (
    <dl className="ba-pairs">
      {pairs.map((p, i) => (
        <div key={i}>
          <dt>{p.label}</dt>
          <dd>{p.value}</dd>
        </div>
      ))}
    </dl>
  );
}

/** Two: the one that matters at the end, in green. More: in pairs. */
export function AppButtons({ all, onButton, busy }: { all: AppButton[]; onButton: (b: AppButton) => void; busy?: boolean }) {
  if (all.length === 0) return null;
  return (
    <div className={`tk-slip-acts${all.length > 2 ? " ba-many" : all.length === 1 ? " ba-one" : ""}`}>
      {all.map((b, i) =>
        b.call ? (
          <a key={i} className={`tk-slip-act${all.length === 2 && i === 0 ? " quiet" : ""}`} href={`tel:${b.call}`}>
            {b.label}
          </a>
        ) : b.link ? (
          <a key={i} className={`tk-slip-act${all.length === 2 && i === 0 ? " quiet" : ""}`} href={/^https:\/\//.test(b.link) ? b.link : undefined} target="_blank" rel="noopener noreferrer">
            <span>
              {b.label}
              <span className="ba-link-host">{linkHost(b.link)}</span>
            </span>
          </a>
        ) : (
          <SlipAct key={i} quiet={all.length === 2 && i === 0} disabled={busy} onClick={() => onButton(b)}>
            {b.label}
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

export function AppChatCard({ card: c, onSaid, onChanged, onSheet }: { card: AppCard } & AppActs) {
  const [busy, setBusy] = useState(false);
  const [removed, setRemoved] = useState(false);
  // Said yes to, before the cards are read again: yes is not offered twice.
  const [chose, setChose] = useState("");
  const [muted, setMuted] = useState(false);
  // A workflow on its way: looked at again every few seconds, for a while.
  const looks = useRef(0);
  const again = useRef(onChanged);
  again.current = onChanged;
  const moving = c.view === "waiting" && c.state === "working";
  useEffect(() => {
    if (!moving) return;
    let t = 0;
    const look = () => {
      t = window.setTimeout(() => {
        if (looks.current++ > 40) return;
        again.current();
        look();
      }, looks.current < 10 ? 4000 : 15000);
    };
    look();
    return () => window.clearTimeout(t);
  }, [moving]);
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
  const press = (b: AppButton) => b.token && void run(() => post<{ messages: TaskiemMessage[] }>(`/v1/me/app-buttons/${encodeURIComponent(b.token ?? "")}`).then(said));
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
  const open = (label = "Open") => (
    <Link className="tk-slip-act" to={`/you/apps/${encodeURIComponent(c.handle)}`}>
      {label}
      <span className="sr-only"> {c.name}</span>
    </Link>
  );
  const frame = (inside: ReactNode) => (
    <article className="tk-approval tk-slip ba-card" aria-label={`${c.name}${c.title ? `, ${c.title}` : ""}`} data-testid="app-card" data-view={c.view} data-state={c.state}>
      {inside}
    </article>
  );
  const h = c.help ?? {};
  const call = (quiet: boolean) =>
    h.phone ? (
      <a className={`tk-slip-act${quiet ? " quiet" : ""}`} href={`tel:${h.phone}`}>
        Call {c.name}
      </a>
    ) : h.email ? (
      <a className={`tk-slip-act${quiet ? " quiet" : ""}`} href={`mailto:${h.email}`}>
        Email {c.name}
      </a>
    ) : null;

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
          <AppButtons all={buttons} onButton={press} busy={busy} />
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
      const stands = !t.yes ? "" : chose ? `You said ${(chose === "yes" ? t.yes : t.no) ?? ""}` : appAskStands(c);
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
          {t.yes && c.state === "unknown" && !chose && t.said !== undefined && (
            <div className="tk-slip-acts ba-one">
              <SlipAct disabled={busy} onClick={() => void say(!!t.said)}>
                {busy ? "Sending…" : "Send it again"}
              </SlipAct>
            </div>
          )}
          <AppButtons all={(a.buttons ?? []).filter((b) => !b.token || !appOld(c))} onButton={press} busy={busy} />
          <p className="ba-sub ba-from">
            <span role="status">{muted ? `${c.name} is muted` : `${c.name} sent you this`}</span>
            <SlipAct quiet disabled={busy} what={c.name} onClick={() => mute(!muted)} testid="app-mute">
              {muted ? "Undo" : "Mute"}
            </SlipAct>
          </p>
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
                {busy ? `Asking ${c.name}…` : "Yes"}
              </SlipAct>
            </SlipActs>
          ) : (
            <p className="ba-sub" role="status">
              {c.state === "cancelled" || chose === "no" ? "You said no. Nothing was done." : c.state === "expired" ? "This waited too long, so nothing was done. Ask again if you still want it." : "You said yes"}
            </p>
          )}
        </>,
      );
    case "ask": {
      const open = c.state === "needs" && !chose;
      const picks = c.ask?.choices ?? [];
      return frame(
        <>
          <AppHead c={c} big line={c.title} />
          <p className="ba-says">{c.ask?.text}</p>
          {!open ? (
            <p className="ba-sub" role="status">
              {appOver(c, chose ? (picks.find((x) => x.value === chose)?.label ?? "Answered") : "Answered")}
            </p>
          ) : picks.length > 0 ? (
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
            {c.state === "needs" ? `${c.name} asks for your ${c.name} PIN` : appOver(c, c.pin?.wrong ? `You tried your ${c.name} PIN again` : `You entered your ${c.name} PIN`)}
          </p>
          {c.state === "needs" && (
            <div className="tk-slip-acts ba-one">
              <SlipAct onClick={() => onSheet({ k: "pin", card: c })}>Enter it</SlipAct>
            </div>
          )}
        </>,
      );
    case "link":
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-says">{c.name} does not know this Taskiem account yet. If you have an account with {c.name}, bring it here.</p>
          {c.state === "needs" ? (
            <SlipActs>
              <SlipAct quiet disabled={busy} what={`: ${c.name}`} onClick={() => void no()}>
                Not now
              </SlipAct>
              <SlipAct disabled={busy} what={`: ${c.name}`} onClick={() => void bring()} testid="app-bring">
                {busy ? `Asking ${c.name}…` : "Bring my account"}
              </SlipAct>
            </SlipActs>
          ) : (
            <p className="ba-sub" role="status">
              {c.state === "expired" ? "This waited too long. Ask again if you still want it." : "Done with"}
            </p>
          )}
        </>,
      );
    case "code":
      return frame(
        <>
          <AppHead c={c} line={c.title} />
          <p className="ba-note" role="status">
            <Icon name="lock" />
            {c.state === "needs" ? (c.code?.sent_to ? `${c.name} sent a code to ${c.code.sent_to}` : `${c.name} sent you a code`) : c.state === "cancelled" ? "You did not bring an account" : c.state === "expired" ? "That code waited too long" : "You typed the code"}
          </p>
          {c.state === "needs" && (
            <div className="tk-slip-acts ba-one">
              <SlipAct onClick={() => onSheet({ k: "code", card: c })}>Type the code</SlipAct>
            </div>
          )}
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
                  : c.state === "overdue"
                    ? `${c.name} has not answered yet. We still tell you when it does.`
                    : `${c.name} has answered this`}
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
            <Icon name={settled || chose ? "check" : "clock"} />
            {settled || chose ? `${c.name} has answered this` : `We do not know yet whether ${c.name} did this. Ask again: it is never done twice.`}
          </p>
          {!settled && !chose && (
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
      const when = c.last_at ? whenWords(c.last_at) : "";
      return frame(
        <>
          <AppHead c={c} />
          <p className="ba-note">
            <Icon name="clock" />
            <span>
              {appTroubleWords(c)}
              {c.last && when && ` What you see below is from ${when}.`}
            </span>
          </p>
          {c.last && <AppFacts a={c.last} />}
          {(retry || h.phone || h.email) && (
            <div className={`tk-slip-acts${retry && (h.phone || h.email) ? "" : " ba-one"}`}>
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
          <p className="ba-sub">You have not added {c.name}. Look at what it sees first.</p>
          <div className="tk-slip-acts ba-one">
            <SlipAct disabled={busy} onClick={add}>
              Add {c.name}
            </SlipAct>
          </div>
        </>,
      );
    case "remove":
      return frame(
        <>
          <AppHead c={c} big />
          <h3 className="ba-which">Remove {c.name}?</h3>
          <p className="ba-sub">
            What you have with {c.name} stays with {c.name}. Add it again to see it here.
          </p>
          <div className="tk-slip-acts ba-one">
            <SlipAct disabled={busy} what={c.name} onClick={() => void remove()}>
              Remove
            </SlipAct>
          </div>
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
  if (sheet.k !== "add") return <AppFormSheet card={sheet.card} onClose={close} onSaid={onSaid} />;
  return (
    <AddAppSheet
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

export const addApp = (a: PersonApp, reminders: boolean) => post<{ messages: TaskiemMessage[] }>("/v1/me/apps", { handle: a.handle, sees: a.asks ?? [], reminders }).then(said);

function AddAppSheet({ app: a, onClose, onReport, onAdded }: { app: PersonApp; onClose: () => void; onReport: () => void; onAdded: (m: TaskiemMessage[]) => void }) {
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

function AppFormSheet({ card: c, onClose, onSaid }: { card: AppCard; onClose: () => void; onSaid: (m: TaskiemMessage[]) => void }) {
  const [input, setInput] = useState<Record<string, unknown> | undefined>(c.values);
  const act = useAction();
  const missing = (c.form?.required ?? []).some((k) => input?.[k] === undefined || input[k] === "");
  const go = () =>
    void act.run(async () => {
      const r = await post<{ messages: TaskiemMessage[] }>(appPath(c.handle, "commands", c.command ?? ""), { input: input ?? {}, form: true });
      onSaid(r.messages);
      onClose();
    }, false);
  return (
    <Sheet
      title={c.title ?? c.name}
      sub={c.name}
      lead={<AppMark name={c.name} colour={c.colour} size={46} />}
      onClose={onClose}
      testid="app-form"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy || missing} onClick={go}>
          {act.busy ? `Asking ${c.name}…` : "Go on"}
        </button>
      }
    >
      <div className="ba-sheet tk-form-body">
        {c.note && <p className="ba-sub">{c.note}</p>}
        <SchemaForm schema={c.form} value={input} expressions={false} person onChange={setInput} />
        <ErrorBox error={act.error} />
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
